//go:build windows

package cloudbuild

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestAccountStatusFastPathAndTokenRedaction(t *testing.T) {
	paths := config.NewPaths(t.TempDir())
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	mgr := NewManager(paths, nil, nil, nil)

	var spawned atomic.Int32
	secretToken := "expo_secret_super_private_token_1234567890"
	mgr.SetTestHooks(
		func(ctx context.Context, dir string, extraEnv []string, easArgs ...string) CommandResult {
			spawned.Add(1)
			// Verify EXPO_TOKEN is never passed as a CLI argument.
			for _, a := range easArgs {
				if strings.Contains(a, secretToken) {
					t.Fatalf("EXPO_TOKEN must NEVER be passed as a CLI argument")
				}
			}
			for _, kv := range extraEnv {
				if kv == "EXPO_TOKEN="+secretToken {
					return CommandResult{Stdout: "sleekmaker\n"}
				}
				if strings.HasPrefix(kv, "EXPO_TOKEN=") {
					return CommandResult{Stderr: "Unauthorized token " + strings.TrimPrefix(kv, "EXPO_TOKEN="), ExitCode: 1, Err: errors.New("exit 1")}
				}
			}
			return CommandResult{Stderr: "Not logged in", ExitCode: 1, Err: errors.New("exit 1")}
		},
		func() bool { return true },
		func() bool { return true },
		func() (string, bool) { return "", false },
		nil,
	)

	// 1. Fast path: not signed in, no token, force=false -> MUST NOT spawn npx/eas!
	st := mgr.AccountStatus(context.Background(), "", false)
	if st.Connected || spawned.Load() != 0 {
		t.Fatalf("expected fast-path disconnected with 0 spawns, got connected=%v spawns=%d", st.Connected, spawned.Load())
	}

	// 2. Token auth -> verifies via env and returns @sleekmaker.
	stTok := mgr.AccountStatus(context.Background(), secretToken, true)
	if !stTok.Connected || stTok.Username != "sleekmaker" || stTok.AuthMethod != "token" {
		t.Fatalf("expected token-connected @sleekmaker, got %+v", stTok)
	}

	// 3. Invalid token error must redact the secret completely.
	mgr.InvalidateAccountCache()
	stBad := mgr.AccountStatus(context.Background(), "other_bad_token_abc", true)
	if stBad.Connected {
		t.Fatalf("expected disconnected for rejected token")
	}
	if strings.Contains(stBad.Message, secretToken) || strings.Contains(stBad.Message, "other_bad_token_abc") {
		t.Fatalf("secret leaked in AccountStatus error message: %s", stBad.Message)
	}
}

func TestCloudBuildHappyPathAndArtifactQRRefresh(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	var savedProjectID string
	mgr := NewManager(
		paths,
		func(slug, targetDir string) error {
			if err := os.MkdirAll(targetDir, 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(targetDir, "app.json"), []byte(`{"expo":{"name":"Shop","slug":"shop"}}`), 0o600)
		},
		func(slug string) string { return savedProjectID },
		func(slug, id string) error {
			savedProjectID = id
			return nil
		},
	)

	var viewStep atomic.Int32
	mgr.SetTestHooks(
		func(ctx context.Context, dir string, extraEnv []string, easArgs ...string) CommandResult {
			if len(easArgs) == 0 {
				return CommandResult{ExitCode: 1, Err: errors.New("no args")}
			}
			switch easArgs[0] {
			case "init":
				// Simulate `eas init` writing extra.eas.projectId into app.json
				_ = os.WriteFile(filepath.Join(dir, "app.json"), []byte(`{"expo":{"name":"Shop","slug":"shop","extra":{"eas":{"projectId":"11111111-2222-3333-4444-555555555555"}}}}`), 0o600)
				return CommandResult{Stdout: "Linked project"}
			case "build":
				return CommandResult{
					Stdout: `[{"id":"bld-98765432","status":"IN_QUEUE","buildDetailsPageUrl":"https://expo.dev/accounts/demo/projects/shop/builds/bld-98765432"}]`,
				}
			case "build:view":
				step := viewStep.Add(1)
				if step == 1 {
					return CommandResult{Stdout: `{"id":"bld-98765432","status":"IN_PROGRESS"}`}
				}
				return CommandResult{
					Stdout: `{"id":"bld-98765432","status":"FINISHED","artifacts":{"buildUrl":"https://expo.dev/artifacts/eas/shop-release.apk"}}`,
				}
			default:
				return CommandResult{}
			}
		},
		func() bool { return true },
		func() bool { return true },
		func() (string, bool) { return "demo", true },
		nil,
	)

	st, err := mgr.StartBuild(CloudBuildRequest{Slug: "shop", Platform: "android", Profile: "preview"}, "")
	if err != nil {
		t.Fatalf("StartBuild failed: %v", err)
	}
	if !st.Active {
		t.Fatalf("expected Active=true right after StartBuild")
	}

	// Wait for background pipeline to finish submitting to Expo Cloud.
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		cur := mgr.Status()
		if cur.Phase == "in_queue" && cur.BuildID == "bld-98765432" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	cur := mgr.Status()
	if cur.Phase != "in_queue" || cur.BuildID != "bld-98765432" {
		t.Fatalf("expected in_queue with build_id bld-98765432, got %+v", cur)
	}
	if savedProjectID != "11111111-2222-3333-4444-555555555555" {
		t.Fatalf("expected EAS project ID to be persisted, got %q", savedProjectID)
	}

	// First RefreshStatus -> in_progress
	r1 := mgr.RefreshStatus(context.Background(), "")
	if r1.Phase != "in_progress" || !r1.Active {
		t.Fatalf("expected in_progress, got %+v", r1)
	}

	// Second RefreshStatus -> finished with ArtifactURL!
	r2 := mgr.RefreshStatus(context.Background(), "")
	if r2.Phase != "finished" || r2.Active {
		t.Fatalf("expected finished, got %+v", r2)
	}
	if r2.ArtifactURL != "https://expo.dev/artifacts/eas/shop-release.apk" {
		t.Fatalf("expected artifact URL, got %q", r2.ArtifactURL)
	}
}

func TestCloudBuildDetectsFirstTimeSigningSetupAndRedactsSecret(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	secretTok := "expo_live_top_secret_999888777"
	var openedDir, openedPlatform, openedProfile string
	mgr := NewManager(
		paths,
		func(slug, targetDir string) error {
			if err := os.MkdirAll(targetDir, 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(targetDir, "app.json"), []byte(`{"expo":{"name":"Shop"}}`), 0o600)
		},
		func(slug string) string { return "already-linked-id" },
		nil,
	)

	mgr.SetTestHooks(
		func(ctx context.Context, dir string, extraEnv []string, easArgs ...string) CommandResult {
			return CommandResult{
				Stderr:   "Error: Generating a new Keystore is not supported in --non-interactive mode (token=" + secretTok + ")",
				ExitCode: 1,
				Err:      errors.New("exit 1"),
			}
		},
		func() bool { return true },
		func() bool { return true },
		func() (string, bool) { return "demo", true },
		func(dir, platform, profile string, extraEnv []string) error {
			openedDir = dir
			openedPlatform = platform
			openedProfile = profile
			return nil
		},
	)

	if _, err := mgr.StartBuild(CloudBuildRequest{Slug: "shop", Platform: "android", Profile: "preview"}, secretTok); err != nil {
		t.Fatalf("StartBuild: %v", err)
	}

	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		cur := mgr.Status()
		if cur.Phase == "needs_signing_setup" {
			break
		}
		time.Sleep(25 * time.Millisecond)
	}
	cur := mgr.Status()
	if cur.Phase != "needs_signing_setup" || !cur.NeedsSigningSetup {
		t.Fatalf("expected needs_signing_setup, got %+v", cur)
	}
	if strings.Contains(cur.ErrorMessage, secretTok) || !strings.Contains(cur.ErrorMessage, ipc.RedactedPlaceholder) {
		t.Fatalf("expected EXPO_TOKEN to be redacted in ErrorMessage: %s", cur.ErrorMessage)
	}
	for _, l := range cur.Logs {
		if strings.Contains(l, secretTok) {
			t.Fatalf("EXPO_TOKEN leaked in CloudBuildState.Logs: %s", l)
		}
	}

	// OpenSigningSetup should invoke guided terminal cleanly.
	setupRes, err := mgr.OpenSigningSetup("shop", "android", "preview", secretTok)
	if err != nil {
		t.Fatalf("OpenSigningSetup: %v", err)
	}
	if !setupRes.Opened || openedPlatform != "android" || openedProfile != "preview" || openedDir == "" {
		t.Fatalf("unexpected OpenSigningSetup result: %+v (dir=%q plat=%q prof=%q)", setupRes, openedDir, openedPlatform, openedProfile)
	}
}

func TestCloudBuildAuthCheckCancelAndRefreshSeqGuard(t *testing.T) {
	paths := config.NewPaths(t.TempDir())
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	var exported atomic.Int32
	mgr := NewManager(
		paths,
		func(slug, targetDir string) error {
			exported.Add(1)
			if err := os.MkdirAll(targetDir, 0o755); err != nil {
				return err
			}
			return os.WriteFile(filepath.Join(targetDir, "app.json"), []byte(`{"expo":{"name":"Shop"}}`), 0o600)
		},
		func(slug string) string { return "proj-123" },
		nil,
	)

	// 1. StartBuild without Expo session or token MUST fail BEFORE calling exporter!
	mgr.SetTestHooks(
		func(ctx context.Context, dir string, extraEnv []string, easArgs ...string) CommandResult {
			return CommandResult{}
		},
		func() bool { return true },
		func() bool { return true },
		func() (string, bool) { return "", false },
		nil,
	)
	if _, err := mgr.StartBuild(CloudBuildRequest{Slug: "shop", Platform: "android", Profile: "preview"}, ""); err == nil {
		t.Fatal("expected StartBuild without Expo auth to fail")
	}
	if exported.Load() != 0 {
		t.Fatalf("expected exporter not called when Expo auth missing, called %d time(s)", exported.Load())
	}

	// 2. OpenSigningSetup MUST check nodeProbe() before opening terminal!
	mgr.SetTestHooks(nil, func() bool { return false }, nil, nil, nil)
	if _, err := mgr.OpenSigningSetup("shop", "android", "preview", ""); err == nil || ipc.AsAPIError(err).Code != ipc.CodeRuntimeMissing {
		t.Fatalf("expected RUNTIME_MISSING from OpenSigningSetup when Node is missing, got %v", err)
	}

	// 3. Slow RefreshStatus must NOT overwrite a newer CancelBuild() state (buildSeq guard).
	pollStarted := make(chan struct{})
	releasePoll := make(chan struct{})
	mgr.SetTestHooks(
		func(ctx context.Context, dir string, extraEnv []string, easArgs ...string) CommandResult {
			if len(easArgs) > 0 && easArgs[0] == "build" {
				return CommandResult{Stdout: `[{"id":"bld-slow-1","status":"IN_QUEUE"}]`}
			}
			if len(easArgs) > 0 && easArgs[0] == "build:view" {
				close(pollStarted)
				<-releasePoll
				return CommandResult{Stdout: `{"id":"bld-slow-1","status":"IN_PROGRESS"}`}
			}
			return CommandResult{}
		},
		func() bool { return true },
		func() bool { return true },
		func() (string, bool) { return "demo", true },
		nil,
	)
	if _, err := mgr.StartBuild(CloudBuildRequest{Slug: "shop", Platform: "android", Profile: "preview"}, ""); err != nil {
		t.Fatalf("StartBuild: %v", err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		if mgr.Status().BuildID == "bld-slow-1" {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	refreshDone := make(chan CloudBuildState, 1)
	go func() {
		refreshDone <- mgr.RefreshStatus(context.Background(), "")
	}()
	<-pollStarted
	canceled := mgr.CancelBuild()
	if canceled.Phase != "canceled" || canceled.Active {
		t.Fatalf("expected canceled state, got %+v", canceled)
	}
	close(releasePoll)
	afterRefresh := <-refreshDone
	if afterRefresh.Phase != "canceled" || mgr.Status().Phase != "canceled" {
		t.Fatalf("slow RefreshStatus overwrote canceled build: refresh=%+v cur=%+v", afterRefresh, mgr.Status())
	}

	// Traversal slugs MUST be rejected before joining ExportsDir paths.
	if _, err := mgr.StartBuild(CloudBuildRequest{Slug: `..\..\evil`, Platform: "android", Profile: "preview"}, ""); err == nil {
		t.Fatal("expected StartBuild to reject path-traversal slug")
	}
	if _, err := mgr.OpenSigningSetup(`..\evil`, "android", "preview", ""); err == nil {
		t.Fatal("expected OpenSigningSetup to reject path-traversal slug")
	}
}
