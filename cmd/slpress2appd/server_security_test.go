//go:build windows

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/state"
)

// Regression test for // 1. Daemon treats requests from slpress2app.exe (MCP/CLI) as agent-originated on mutating/restore ops
// and forbids MCP unlock (locked:false without CLIUserConfirmed).
// 2. Startup sync prunes orphan SQLite rows whose app directory is missing on disk.
func TestDaemonCallerLockEnforcementAndOrphanPrune(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadOrCreateGlobalConfig(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	store, err := state.Open(paths.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// Seed an orphan SQLite row whose folder does not exist on disk -> startup sync must prune it!
	ctx := context.Background()
	if err := store.UpsertApp(ctx, state.AppRecord{
		Slug:       "ghost-app",
		Name:       "Ghost App",
		StarterKit: "modern-shop",
		SourceMode: "sample",
		BundleID:   "com.sleeklocal.ghostapp",
	}); err != nil {
		t.Fatal(err)
	}

	srv, err := newDaemonServer(config.HomeResolution{Home: home}, paths, cfg, store, false)
	if err != nil {
		t.Fatalf("newDaemonServer: %v", err)
	}
	defer srv.job.Close()

	if _, err := store.GetApp(ctx, "ghost-app"); err != state.ErrAppNotFound {
		t.Fatalf("expected orphan SQLite row to be pruned on startup, got %v", err)
	}

	// Simulate PID 100 = slpress2app.exe (MCP), PID 200 = slpress2app-desktop.exe (Studio)
	srv.callerExeResolver = func(pid uint32) string {
		switch pid {
		case 100:
			return "slpress2app.exe"
		case 200:
			return "slpress2app-desktop.exe"
		default:
			return ""
		}
	}

	// Create and lock an app from Studio (PID 200)
	createParams, _ := json.Marshal(ipc.AppCreateParams{
		Slug:       "guarded-app",
		Name:       "Guarded App",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpAppCreate, Params: createParams}); err != nil {
		t.Fatalf("app.create: %v", err)
	}
	lockParams, _ := json.Marshal(ipc.AppLockParams{Slug: "guarded-app", Locked: true})
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpAppLock, Params: lockParams}); err != nil {
		t.Fatalf("app.lock: %v", err)
	}

	// slpress2app.exe (PID 100) tries to unlock without CLIUserConfirmed -> MUST be blocked!
	unlockParams, _ := json.Marshal(ipc.AppLockParams{Slug: "guarded-app", Locked: false})
	if _, err := srv.handleRPC(ctx, 100, ipc.RPCRequest{Op: ipc.OpAppLock, Params: unlockParams}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED for MCP unlock, got %v", err)
	}

	// slpress2app.exe (PID 100) tries block.add with from_agent=false -> daemon forces FromAgent=true -> MUST be blocked!
	addBlkParams, _ := json.Marshal(ipc.BlockAddParams{
		Slug:      "guarded-app",
		ScreenID:  "home",
		Type:      "cta_banner",
		Title:     "Spoofed",
		FromAgent: false,
	})
	if _, err := srv.handleRPC(ctx, 100, ipc.RPCRequest{Op: ipc.OpBlockAdd, Params: addBlkParams}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED when slpress2app.exe omits from_agent, got %v", err)
	}

	// Studio (PID 200) CAN unlock cleanly
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpAppLock, Params: unlockParams}); err != nil {
		t.Fatalf("Studio unlock failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.AppsDir, "guarded-app", "app.json")); err != nil {
		t.Fatalf("expected app.json to exist: %v", err)
	}
}

// Regression test for syncDiskProjectsToDB prunes SQLite rows whose on-disk app.json is corrupt/unreadable.
func TestSyncPrunesCorruptDiskAppRow(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadOrCreateGlobalConfig(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	store, err := state.Open(paths.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	srv, err := newDaemonServer(config.HomeResolution{Home: home}, paths, cfg, store, false)
	if err != nil {
		t.Fatalf("newDaemonServer: %v", err)
	}
	defer srv.job.Close()

	ctx := context.Background()
	for _, slug := range []string{"healthy-app", "corrupt-app"} {
		createParams, _ := json.Marshal(ipc.AppCreateParams{
			Slug:       slug,
			Name:       slug,
			StarterKit: "modern-shop",
			SourceMode: "sample",
		})
		if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpAppCreate, Params: createParams}); err != nil {
			t.Fatalf("create %s: %v", slug, err)
		}
	}

	// Corrupt corrupt-app's app.json on disk while its row still exists in SQLite.
	corruptAppJSON := filepath.Join(paths.AppsDir, "corrupt-app", "app.json")
	if err := os.WriteFile(corruptAppJSON, []byte("{corrupt-json-truncated"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Re-run startup sync -> corrupt-app ghost row MUST be pruned while healthy-app stays intact.
	srv.syncDiskProjectsToDB(ctx)

	if _, err := store.GetApp(ctx, "corrupt-app"); err != state.ErrAppNotFound {
		t.Fatalf("expected corrupt app row to be pruned from state.db, got err=%v", err)
	}
	if _, err := store.GetApp(ctx, "healthy-app"); err != nil {
		t.Fatalf("expected healthy-app to remain intact in state.db, got %v", err)
	}
}

func TestFixPass5AllowlistLockAndStrictReleaseURL(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadOrCreateGlobalConfig(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	store, err := state.Open(paths.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	srv, err := newDaemonServer(config.HomeResolution{Home: home}, paths, cfg, store, false)
	if err != nil {
		t.Fatalf("newDaemonServer: %v", err)
	}
	defer srv.job.Close()

	ctx := context.Background()
	srv.callerExeResolver = func(pid uint32) string {
		switch pid {
		case 200:
			return "slpress2app-desktop.exe"
		case 300:
			return "python.exe"
		default:
			return ""
		}
	}

	createParams, _ := json.Marshal(ipc.AppCreateParams{Slug: "locked-app", Name: "Locked App", StarterKit: "modern-shop", SourceMode: "sample"})
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpAppCreate, Params: createParams}); err != nil {
		t.Fatal(err)
	}
	lockParams, _ := json.Marshal(ipc.AppLockParams{Slug: "locked-app", Locked: true})
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpAppLock, Params: lockParams}); err != nil {
		t.Fatal(err)
	}

	// Arbitrary external process (python.exe) MUST be blocked on block.add, meta update, icon clear, and spoofed unlock!
	addBlk, _ := json.Marshal(ipc.BlockAddParams{Slug: "locked-app", ScreenID: "home", Type: "cta_banner", Title: "Bypass", FromAgent: false})
	if _, err := srv.handleRPC(ctx, 300, ipc.RPCRequest{Op: ipc.OpBlockAdd, Params: addBlk}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected python.exe block.add to be blocked by allowlist AI Lock, got %v", err)
	}
	pinned := true
	metaParams, _ := json.Marshal(ipc.AppMetaUpdateParams{Slug: "locked-app", Pinned: &pinned})
	if _, err := srv.handleRPC(ctx, 300, ipc.RPCRequest{Op: ipc.OpAppMetaUpdate, Params: metaParams}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected python.exe app.meta.update to be blocked by AI Lock, got %v", err)
	}
	iconClear, _ := json.Marshal(ipc.AppSlugParams{Slug: "locked-app"})
	if _, err := srv.handleRPC(ctx, 300, ipc.RPCRequest{Op: ipc.OpAppIconClear, Params: iconClear}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected python.exe app.icon.clear to be blocked by AI Lock, got %v", err)
	}
	spoofUnlock, _ := json.Marshal(ipc.AppLockParams{Slug: "locked-app", Locked: false, CLIUserConfirmed: true})
	if _, err := srv.handleRPC(ctx, 300, ipc.RPCRequest{Op: ipc.OpAppLock, Params: spoofUnlock}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected python.exe spoofed cli_user_confirmed unlock to be blocked, got %v", err)
	}

	// Strict URL parsing on OpUpdateOpenRelease: reject lookalikes, traversal, and localhost by default.
	badURLs := []string{
		"http://localhost.attacker.tld/releases",
		"http://127.0.0.1.evil.com/x",
		"https://github.com/SleekEngine/sleeklocal-press2app-phish/releases",
		"https://github.com/SleekEngine/sleeklocal-press2app/../../OtherOrg/evil",
		"https://github.com/SleekEngine/sleeklocal-press2app/%2e%2e/OtherOrg/evil",
		"https://attacker@github.com/SleekEngine/sleeklocal-press2app/releases",
		"http://127.0.0.1:8787/releases",
		"http://localhost:8787/releases",
		"javascript:alert(1)",
	}
	for _, u := range badURLs {
		p, _ := json.Marshal(ipc.UpdateOpenReleaseParams{URL: u})
		if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpUpdateOpenRelease, Params: p}); err == nil {
			t.Fatalf("expected untrusted release URL %q to be rejected", u)
		}
	}
	goodProdParams, _ := json.Marshal(ipc.UpdateOpenReleaseParams{URL: "https://github.com/SleekEngine/sleeklocal-press2app/releases/tag/v0.1.0"})
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpUpdateOpenRelease, Params: goodProdParams}); err != nil {
		t.Fatalf("expected valid GitHub release URL to be accepted, got %v", err)
	}

	// Localhost release URLs are accepted ONLY when the explicit test-only flag is enabled.
	allowLocalhostReleaseURLInTest = true
	defer func() { allowLocalhostReleaseURLInTest = false }()
	for _, u := range []string{"http://127.0.0.1:8787/releases", "http://localhost:8787/releases"} {
		p, _ := json.Marshal(ipc.UpdateOpenReleaseParams{URL: u})
		if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpUpdateOpenRelease, Params: p}); err != nil {
			t.Fatalf("expected test-flagged localhost URL %q to be accepted, got %v", u, err)
		}
	}
}

func TestDaemonTemplateRPCRoundTrip(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadOrCreateGlobalConfig(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	store, err := state.Open(paths.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	srv, err := newDaemonServer(config.HomeResolution{Home: home}, paths, cfg, store, false)
	if err != nil {
		t.Fatalf("newDaemonServer: %v", err)
	}
	defer srv.job.Close()

	ctx := context.Background()
	createParams, _ := json.Marshal(ipc.AppCreateParams{
		Slug:       "kit-source",
		Name:       "Kit Source",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpAppCreate, Params: createParams}); err != nil {
		t.Fatalf("app.create: %v", err)
	}

	saveParams, _ := json.Marshal(ipc.TemplateSaveParams{
		AppSlug:     "kit-source",
		Name:        "My Studio Kit",
		Description: "Clean custom template",
		Category:    "Commerce",
	})
	if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpTemplateSave, Params: saveParams}); err != nil {
		t.Fatalf("template.save: %v", err)
	}

	if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpTemplateList}); err != nil {
		t.Fatalf("template.list: %v", err)
	}

	exportPath := filepath.Join(home, "exports", "my-studio-kit.p2akit.json")
	expParams, _ := json.Marshal(ipc.TemplateExportFileParams{Slug: "my-studio-kit", OutputPath: exportPath})
	if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpTemplateExportFile, Params: expParams}); err != nil {
		t.Fatalf("template.export_file: %v", err)
	}

	impParams, _ := json.Marshal(ipc.TemplateImportFileParams{SourcePath: exportPath})
	if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpTemplateImportFile, Params: impParams}); err != nil {
		t.Fatalf("template.import_file: %v", err)
	}

	delParams, _ := json.Marshal(ipc.TemplateDeleteParams{Slug: "my-studio-kit"})
	if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpTemplateDelete, Params: delParams}); err != nil {
		t.Fatalf("template.delete: %v", err)
	}
}

func TestDaemonFailClosedAuthPreviewLockLogsAndAuditSQLite(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadOrCreateGlobalConfig(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	store, err := state.Open(paths.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	srv, err := newDaemonServer(config.HomeResolution{Home: home}, paths, cfg, store, false)
	if err != nil {
		t.Fatalf("newDaemonServer: %v", err)
	}
	defer srv.job.Close()

	// 1. Fail-closed caller auth: callerPID == 0 MUST be untrusted; production basename-only path MUST fail when callerExeResolver == nil.
	if srv.callerIsTrustedStudio(0) {
		t.Fatal("expected callerPID == 0 to be untrusted")
	}
	if !srv.callerIsTrustedStudio(uint32(os.Getpid())) {
		t.Fatal("expected in-process self PID to be trusted")
	}
	if srv.callerInSameInstallDir("slpress2app-desktop.exe") {
		t.Fatal("expected basename-only exe check to fail closed when callerExeResolver is nil")
	}

	ctx := context.Background()
	selfPID := uint32(os.Getpid())

	// Create and AI-Lock an app using trusted selfPID.
	createParams, _ := json.Marshal(ipc.AppCreateParams{Slug: "vault-app", Name: "Vault App", StarterKit: "modern-shop", SourceMode: "sample"})
	if _, err := srv.handleRPC(ctx, selfPID, ipc.RPCRequest{Op: ipc.OpAppCreate, Params: createParams}); err != nil {
		t.Fatal(err)
	}
	lockParams, _ := json.Marshal(ipc.AppLockParams{Slug: "vault-app", Locked: true})
	if _, err := srv.handleRPC(ctx, selfPID, ipc.RPCRequest{Op: ipc.OpAppLock, Params: lockParams}); err != nil {
		t.Fatal(err)
	}

	// 2. callerPID == 0 trying to unlock or start preview on AI-Locked app MUST be rejected!
	unlockParams, _ := json.Marshal(ipc.AppLockParams{Slug: "vault-app", Locked: false})
	if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpAppLock, Params: unlockParams}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED for callerPID=0 unlock, got %v", err)
	}
	prevStart, _ := json.Marshal(ipc.PreviewQRStartParams{Slug: "vault-app"})
	if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpPreviewQRStart, Params: prevStart}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED for untrusted preview.qr.start on locked app, got %v", err)
	}
	prevRestart, _ := json.Marshal(ipc.AppSlugParams{Slug: "vault-app"})
	if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpPreviewQRRestart, Params: prevRestart}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED for untrusted preview.qr.restart_clean on locked app, got %v", err)
	}

	// Traversal slug on OpPreviewQRStart MUST be rejected!
	badPrev, _ := json.Marshal(ipc.PreviewQRStartParams{Slug: "../escape"})
	if _, err := srv.handleRPC(ctx, selfPID, ipc.RPCRequest{Op: ipc.OpPreviewQRStart, Params: badPrev}); err == nil {
		t.Fatal("expected path-traversal slug on OpPreviewQRStart to be rejected")
	}

	// 3. Corrupt screen file on AI-Locked app: untrusted OpAppDelete MUST fail closed with CodeProtectedAppBlocked!
	screenPath := filepath.Join(paths.AppsDir, "vault-app", "screens", "home.blocks.json")
	origScreen, err := os.ReadFile(screenPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(screenPath, []byte("{corrupt"), 0o600); err != nil {
		t.Fatal(err)
	}
	delParams, _ := json.Marshal(ipc.AppSlugParams{Slug: "vault-app"})
	if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpAppDelete, Params: delParams}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected fail-closed PROTECTED_APP_BLOCKED when deleting corrupt-screen locked app, got %v", err)
	}
	if err := os.WriteFile(screenPath, origScreen, 0o600); err != nil {
		t.Fatal(err)
	}

	// 4. OpAppLogs rejects path traversal slug, bounds tail read on large log files, and reads SQLite audit_log for source="audit".
	badLogParams, _ := json.Marshal(ipc.AppLogsParams{Slug: `\..\..\Windows\WindowsUpdate`, Lines: 20})
	if _, err := srv.handleRPC(ctx, selfPID, ipc.RPCRequest{Op: ipc.OpAppLogs, Params: badLogParams}); err == nil {
		t.Fatal("expected traversal slug in OpAppLogs to be rejected")
	}
	bigLogPath := filepath.Join(paths.LogsDir, "preview-vault-app.log")
	var bigBuf strings.Builder
	for i := 0; i < 6000; i++ {
		fmt.Fprintf(&bigBuf, "padding-line-%05d %s\n", i, strings.Repeat("x", 60))
	}
	bigBuf.WriteString("final-tail-marker token=sk-proj-AbCdEfGhIjKlMnOpQrStUvWxYz012345\n")
	if err := os.WriteFile(bigLogPath, []byte(bigBuf.String()), 0o600); err != nil {
		t.Fatal(err)
	}
	logResAny, err := srv.handleRPC(ctx, selfPID, ipc.RPCRequest{
		Op:     ipc.OpAppLogs,
		Params: json.RawMessage(`{"slug":"vault-app","source":"preview","lines":5}`),
	})
	if err != nil {
		t.Fatalf("OpAppLogs preview failed: %v", err)
	}
	logMap := logResAny.(map[string]any)
	lines := logMap["lines"].([]string)
	if len(lines) != 5 || !strings.Contains(lines[len(lines)-1], "final-tail-marker") || strings.Contains(lines[len(lines)-1], "sk-proj-") {
		t.Fatalf("unexpected bounded redacted tail lines: %+v", lines)
	}

	auditResAny, err := srv.handleRPC(ctx, selfPID, ipc.RPCRequest{
		Op:     ipc.OpAppLogs,
		Params: json.RawMessage(`{"slug":"vault-app","source":"audit","lines":10}`),
	})
	if err != nil {
		t.Fatalf("OpAppLogs audit failed: %v", err)
	}
	auditLines := auditResAny.(map[string]any)["lines"].([]string)
	if len(auditLines) == 0 || !strings.Contains(strings.Join(auditLines, "\n"), "app.create") {
		t.Fatalf("expected SQLite audit_log entries from OpAppLogs source=audit, got %+v", auditLines)
	}

	// 5. syncDiskProjectsToDB ignores mismatched directory names.
	rogueDir := filepath.Join(paths.AppsDir, "renamed-rogue")
	if err := os.MkdirAll(filepath.Join(rogueDir, "screens"), 0o700); err != nil {
		t.Fatal(err)
	}
	manifestBytes, _ := os.ReadFile(filepath.Join(paths.AppsDir, "vault-app", "app.json"))
	_ = os.WriteFile(filepath.Join(rogueDir, "app.json"), manifestBytes, 0o600)
	_ = os.WriteFile(filepath.Join(rogueDir, "screens", "home.blocks.json"), origScreen, 0o600)
	srv.syncDiskProjectsToDB(ctx)
	if _, err := store.GetApp(ctx, "renamed-rogue"); err != state.ErrAppNotFound {
		t.Fatalf("expected mismatched directory renamed-rogue to be ignored by syncDiskProjectsToDB, got err=%v", err)
	}

	// 6. OpSnapshotDelete removes snapshot row from SQLite too.
	if err := store.RecordSnapshot(ctx, "snap-manual-1", "vault-app", "Manual", false, "", "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	snapFile := filepath.Join(paths.AppsDir, "vault-app", "snapshots", "snap-manual-1.json")
	if err := os.WriteFile(snapFile, []byte(`{"meta":{"id":"snap-manual-1"}}`), 0o600); err != nil {
		t.Fatal(err)
	}
	snapDelParams, _ := json.Marshal(ipc.SnapshotDeleteParams{Slug: "vault-app", SnapshotID: "snap-manual-1"})
	if _, err := srv.handleRPC(ctx, selfPID, ipc.RPCRequest{Op: ipc.OpSnapshotDelete, Params: snapDelParams}); err != nil {
		t.Fatalf("OpSnapshotDelete: %v", err)
	}
}
