//go:build windows

package androidbuild

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/supervisor"
	"golang.org/x/sys/windows"
)

func TestParseJavaMajorVersion(t *testing.T) {
	cases := []struct {
		input string
		want  int
	}{
		{`openjdk version "17.0.12" 2024-07-16`, 17},
		{`java version "21.0.4" 2024-07-16 LTS`, 21},
		{`java version "1.8.0_402"`, 8},
		{`openjdk 17.0.9 2023-10-17`, 17},
		{`not java output`, 0},
	}
	for _, tc := range cases {
		got, _ := ParseJavaMajorVersion(tc.input)
		if got != tc.want {
			t.Fatalf("ParseJavaMajorVersion(%q) = %d, want %d", tc.input, got, tc.want)
		}
	}
}

func TestDetectToolchainPortableSDKAndJDKValidation(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs: %v", err)
	}

	// 1. Missing everything -> Ready=false with actionable hints (no Android Studio forced).
	emptyStatus := DetectToolchainWithDeps(paths, ToolchainProbeDeps{
		Getenv:   func(string) string { return "" },
		LookPath: func(string) (string, error) { return "", os.ErrNotExist },
	})
	if emptyStatus.Ready || emptyStatus.JavaReady || emptyStatus.AndroidSDKReady || emptyStatus.NodeReady {
		t.Fatalf("expected all missing, got %+v", emptyStatus)
	}
	if len(emptyStatus.Hints) < 3 {
		t.Fatalf("expected 3 actionable hints, got %v", emptyStatus.Hints)
	}

	// 2. Seed portable <HOME>\runtimes\android-sdk\ with all required components (incl. API 37 + NDK r28) + JDK 17 + Node.
	portableSDK := PortableAndroidSDKDir(paths)
	for _, rel := range []string{
		"platform-tools",
		filepath.Join("cmdline-tools", "latest"),
		filepath.Join("build-tools", "37.0.0"),
		filepath.Join("platforms", fmt.Sprintf("android-%d", CompileAndroidAPI)),
		filepath.Join("ndk", TargetAndroidNDK),
	} {
		if err := os.MkdirAll(filepath.Join(portableSDK, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	fakeJDK := filepath.Join(home, "jdk17")
	if err := os.MkdirAll(filepath.Join(fakeJDK, "bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(fakeJDK, "bin", "java.exe"), []byte("stub"), 0o755); err != nil {
		t.Fatal(err)
	}

	readyStatus := DetectToolchainWithDeps(paths, ToolchainProbeDeps{
		Getenv: func(k string) string {
			if k == "JAVA_HOME" {
				return fakeJDK
			}
			return ""
		},
		LookPath: func(name string) (string, error) {
			if name == "node" || name == "npm" {
				return `C:\Program Files\nodejs\` + name + `.exe`, nil
			}
			return "", os.ErrNotExist
		},
		RunCombined: func(exe string, args ...string) (string, error) {
			if strings.HasSuffix(strings.ToLower(exe), "java.exe") {
				return `openjdk version "17.0.12" 2024-07-16`, nil
			}
			return "v24.1.0", nil
		},
	})
	if !readyStatus.Ready || !readyStatus.JavaReady || !readyStatus.AndroidSDKReady || !readyStatus.NodeReady {
		t.Fatalf("expected fully ready portable toolchain, got %+v", readyStatus)
	}
	if !readyStatus.AndroidSDK.Portable || readyStatus.AndroidSDKRoot != portableSDK {
		t.Fatalf("expected portable SDK %s, got %+v", portableSDK, readyStatus.AndroidSDK)
	}
	if readyStatus.JavaMajor != 17 || readyStatus.AndroidSDK.BuildToolsVer != "37.0.0" || !readyStatus.AndroidSDK.HasPlatform37 || !readyStatus.AndroidSDK.HasNDK {
		t.Fatalf("unexpected versions: java=%d sdk=%+v", readyStatus.JavaMajor, readyStatus.AndroidSDK)
	}

	// 3. Outdated JDK 11 must fail JavaReady with status "outdated".
	oldJDKStatus := DetectToolchainWithDeps(paths, ToolchainProbeDeps{
		Getenv: func(k string) string {
			if k == "JAVA_HOME" {
				return fakeJDK
			}
			return ""
		},
		LookPath: func(name string) (string, error) {
			if name == "node" || name == "npm" {
				return `C:\Program Files\nodejs\` + name + `.exe`, nil
			}
			return "", os.ErrNotExist
		},
		RunCombined: func(exe string, args ...string) (string, error) {
			if strings.HasSuffix(strings.ToLower(exe), "java.exe") {
				return `openjdk version "11.0.24"`, nil
			}
			return "v24.1.0", nil
		},
	})
	if oldJDKStatus.Ready || oldJDKStatus.JavaReady {
		t.Fatalf("expected JDK 11 to fail readiness, got %+v", oldJDKStatus)
	}
}

func TestBuildManagerSuccessPriorityEnvRedactionAndArtifact(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs: %v", err)
	}

	bm := NewBuildManager(paths, func(ctx context.Context, slug, targetDir string) error {
		return os.MkdirAll(filepath.Join(targetDir, "android"), 0o755)
	})
	bm.SetTestHooks(&CommandOverrides{
		SkipInstall: true,
		PrebuildSpec: func(workspaceDir string, env []string) supervisor.ProcessSpec {
			return supervisor.ProcessSpec{
				ExePath: cmdExePath(),
				Args:    []string{"/d", "/s", "/c", "echo [prebuild] generated android project"},
				Dir:     workspaceDir,
				Env:     env,
			}
		},
		GradleSpec: func(workspaceDir, gradleTask string, env []string) supervisor.ProcessSpec {
			// Verify GRADLE_OPTS is set, emit secret to verify redaction, and create dummy debug APK artifact!
			apkDir := filepath.Join(workspaceDir, "android", "app", "build", "outputs", "apk", "debug")
			_ = os.MkdirAll(apkDir, 0o755)
			batPath := filepath.Join(workspaceDir, "fake-gradle.cmd")
			batContent := "@echo off\r\necho GRADLE_OPTS=%GRADLE_OPTS%\r\necho leak sk-secretkey1234567890abcdef\r\necho fake-apk-bytes>\"android\\app\\build\\outputs\\apk\\debug\\app-debug.apk\"\r\n"
			_ = os.WriteFile(batPath, []byte(batContent), 0o755)
			return supervisor.ProcessSpec{
				ExePath: cmdExePath(),
				Args:    []string{"/d", "/c", batPath},
				Dir:     workspaceDir,
				Env:     env,
			}
		},
	}, func(config.Paths) ToolchainStatus {
		return ToolchainStatus{Ready: true, JavaReady: true, AndroidSDKReady: true, NodeReady: true}
	})

	if _, err := bm.Start(BuildRequest{Slug: "nordic-shop", Format: "apk", Debug: true}); err != nil {
		t.Fatalf("Start: %v", err)
	}

	deadline := time.Now().Add(10 * time.Second)
	var st BuildState
	for time.Now().Before(deadline) {
		st = bm.Status()
		if !st.Running && (st.Phase == "succeeded" || st.Phase == "failed") {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if st.Phase != "succeeded" {
		t.Fatalf("expected succeeded build, got phase=%s err=%s logs=%v", st.Phase, st.LastError, st.Logs)
	}
	if st.GradleTask != "assembleDebug" || st.ArtifactName != "nordic-shop-debug.apk" || st.ArtifactSizeBytes == 0 {
		t.Fatalf("unexpected artifact metadata: %+v", st)
	}
	if _, err := os.Stat(st.ArtifactPath); err != nil {
		t.Fatalf("expected built artifact at %s: %v", st.ArtifactPath, err)
	}

	joined := strings.Join(st.Logs, "\n")
	if !strings.Contains(joined, "-Xmx1536m") || !strings.Contains(joined, "-Dorg.gradle.workers.max=1") {
		t.Fatalf("expected throttled GRADLE_OPTS in logs, got:\n%s", joined)
	}
	if strings.Contains(joined, "sk-secretkey1234567890abcdef") {
		t.Fatalf("secret leaked into build logs:\n%s", joined)
	}
	if !strings.Contains(joined, ipc.RedactedPlaceholder) {
		t.Fatalf("expected redaction placeholder in build logs:\n%s", joined)
	}

	diskLog, err := os.ReadFile(st.LogFile)
	if err != nil {
		t.Fatalf("expected build log file at %s: %v", st.LogFile, err)
	}
	if strings.Contains(string(diskLog), "sk-secretkey1234567890abcdef") {
		t.Fatalf("secret leaked into disk build log!")
	}
}

func TestBuildManagerBelowNormalPriorityAndRaceFreeCancel(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs: %v", err)
	}

	nodePath, nodeErr := exec.LookPath("node")
	bm := NewBuildManager(paths, func(ctx context.Context, slug, targetDir string) error {
		appDir := filepath.Join(targetDir, "android", "app")
		if err := os.MkdirAll(appDir, 0o755); err != nil {
			return err
		}
		sampleGradle := "android {\n signingConfigs {\n debug { }\n }\n buildTypes {\n release {\n signingConfig signingConfigs.debug\n }\n }\n}\n"
		return os.WriteFile(filepath.Join(appDir, "build.gradle"), []byte(sampleGradle), 0o644)
	})
	bm.SetTestHooks(&CommandOverrides{
		SkipInstall: true,
		PrebuildSpec: func(workspaceDir string, env []string) supervisor.ProcessSpec {
			return supervisor.ProcessSpec{
				ExePath: cmdExePath(),
				Args:    []string{"/d", "/s", "/c", "echo prebuild ok"},
				Dir:     workspaceDir,
				Env:     env,
			}
		},
		GradleSpec: func(workspaceDir, gradleTask string, env []string) supervisor.ProcessSpec {
			if nodeErr == nil {
				return supervisor.ProcessSpec{
					ExePath: nodePath,
					Args:    []string{"-e", `console.log("gradle-worker-running"); setInterval(() => {}, 1000);`},
					Dir:     workspaceDir,
					Env:     env,
				}
			}
			return supervisor.ProcessSpec{
				ExePath: cmdExePath(),
				Args:    []string{"/d", "/s", "/c", "echo gradle-worker-running & ping -n 30 127.0.0.1 >nul"},
				Dir:     workspaceDir,
				Env:     env,
			}
		},
	}, func(config.Paths) ToolchainStatus {
		return ToolchainStatus{Ready: true, JavaReady: true, AndroidSDKReady: true, NodeReady: true}
	})
	defer bm.Close()

	ksPath := filepath.Join(home, "cancel-test.keystore")
	if err := os.WriteFile(ksPath, []byte("test-ks"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := bm.Start(BuildRequest{
		Slug:   "cancel-test",
		Format: "aab",
		Debug:  false,
		Signing: &ReleaseSigningConfig{
			KeystorePath:  ksPath,
			KeyAlias:      "upload",
			StorePassword: "test-store-password",
			KeyPassword:   "test-key-password",
		},
	}); err != nil {
		t.Fatalf("Start: %v", err)
	}

	// Wait until Gradle worker process is live with a PID.
	deadline := time.Now().Add(8 * time.Second)
	var activePID uint32
	for time.Now().Before(deadline) {
		st := bm.Status()
		if st.Phase == "building_gradle" && st.PID > 0 {
			activePID = st.PID
			break
		}
		time.Sleep(40 * time.Millisecond)
	}
	if activePID == 0 {
		t.Fatalf("expected active Gradle worker PID, got state %+v", bm.Status())
	}

	// Verify the child process truly runs at BELOW_NORMAL_PRIORITY_CLASS (0x00004000)!
	hProc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, activePID)
	if err == nil {
		prio, pErr := windows.GetPriorityClass(hProc)
		_ = windows.CloseHandle(hProc)
		if pErr == nil && prio != windows.BELOW_NORMAL_PRIORITY_CLASS {
			t.Fatalf("expected BELOW_NORMAL_PRIORITY_CLASS (0x%X), got 0x%X", windows.BELOW_NORMAL_PRIORITY_CLASS, prio)
		}
	}

	// Cancel must kill the entire Job Object immediately with 0 orphaned processes.
	canceled := bm.Cancel()
	if canceled.Running || canceled.Phase != "canceled" || canceled.PID != 0 {
		t.Fatalf("expected canceled state with PID 0, got %+v", canceled)
	}
	time.Sleep(200 * time.Millisecond)
	if isPIDAlive(activePID) {
		t.Fatalf("orphaned child process PID %d survived BuildManager.Cancel()!", activePID)
	}
}

func isPIDAlive(pid uint32) bool {
	if pid == 0 {
		return false
	}
	out, err := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/NH").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), fmt.Sprintf("%d", pid))
}

// Mandatory Regression Test: Local Release APK and Play AAB builds MUST fail closed
// when no Release Keystore is configured (NEVER silently emit a debug-signed AAB/Release APK).
func TestAndroidReleaseRequiresKeystore(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	bm := NewBuildManager(paths, nil)
	bm.SetTestHooks(&CommandOverrides{SkipInstall: true}, func(config.Paths) ToolchainStatus {
		return ToolchainStatus{Ready: true, JavaReady: true, AndroidSDKReady: true, NodeReady: true}
	})

	// 1. Release APK without keystore -> MUST reject!
	if _, err := bm.Start(BuildRequest{Slug: "shop", Format: "apk", Debug: false}); err == nil {
		t.Fatal("local Release APK succeeded without Release Keystore")
	}
	// 2. Play AAB without keystore -> MUST reject!
	if _, err := bm.Start(BuildRequest{Slug: "shop", Format: "aab", Debug: false}); err == nil {
		t.Fatal("local Play AAB succeeded without Release Keystore")
	}
	// 3. Missing keystore path on disk -> MUST reject!
	if err := ValidateReleaseSigning(&ReleaseSigningConfig{
		KeystorePath:  filepath.Join(home, "nonexistent.keystore"),
		KeyAlias:      "upload",
		StorePassword: "store-pass-secret",
		KeyPassword:   "key-pass-secret",
	}); err == nil {
		t.Fatal("missing keystore file on disk was accepted")
	}
	// 4. Valid keystore patches signingConfigs.release to read SLEEK_* project properties and passes
	// secrets strictly via ORG_GRADLE_PROJECT_* env vars (never writing passwords to gradle.properties).
	ksFile := filepath.Join(home, "upload.keystore")
	if err := os.WriteFile(ksFile, []byte("fake-keystore-bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	androidDir := filepath.Join(home, "android")
	if err := os.MkdirAll(filepath.Join(androidDir, "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	sampleGradle := "android {\n signingConfigs {\n debug { }\n }\n buildTypes {\n release {\n signingConfig signingConfigs.debug\n }\n }\n}\n"
	if err := os.WriteFile(filepath.Join(androidDir, "app", "build.gradle"), []byte(sampleGradle), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := patchReleaseSigningGradle(androidDir); err != nil {
		t.Fatalf("patchReleaseSigningGradle: %v", err)
	}
	gradleAfter, _ := os.ReadFile(filepath.Join(androidDir, "app", "build.gradle"))
	if !strings.Contains(string(gradleAfter), "signingConfig signingConfigs.release") ||
		!strings.Contains(string(gradleAfter), "project.findProperty('SLEEK_STORE_FILE')") ||
		!strings.Contains(string(gradleAfter), "project.findProperty('SLEEK_STORE_PASSWORD')") {
		t.Fatalf("expected signingConfigs.release patched to read SLEEK_* properties in build.gradle, got:\n%s", string(gradleAfter))
	}
	if _, err := os.Stat(filepath.Join(androidDir, "gradle.properties")); err == nil {
		t.Fatal("gradle.properties must NOT be written with keystore passwords on disk")
	}
	gradleEnv := AppendReleaseSigningEnv([]string{"FOO=bar"}, &ReleaseSigningConfig{
		KeystorePath:  ksFile,
		KeyAlias:      "release-alias",
		StorePassword: "super-store-password",
		KeyPassword:   "super-key-password",
	})
	envMap := map[string]string{}
	for _, kv := range gradleEnv {
		if idx := strings.IndexByte(kv, '='); idx > 0 {
			envMap[kv[:idx]] = kv[idx+1:]
		}
	}
	if envMap["ORG_GRADLE_PROJECT_SLEEK_KEY_ALIAS"] != "release-alias" ||
		envMap["ORG_GRADLE_PROJECT_SLEEK_STORE_PASSWORD"] != "super-store-password" ||
		envMap["ORG_GRADLE_PROJECT_SLEEK_KEY_PASSWORD"] != "super-key-password" ||
		!strings.HasSuffix(envMap["ORG_GRADLE_PROJECT_SLEEK_STORE_FILE"], "upload.keystore") {
		t.Fatalf("expected ORG_GRADLE_PROJECT_SLEEK_* env vars, got: %#v", envMap)
	}

	// 5. patchReleaseSigningGradle MUST fail closed on missing or unpatchable build.gradle.
	emptyAndroidDir := filepath.Join(home, "missing-gradle-android")
	if err := os.MkdirAll(emptyAndroidDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := patchReleaseSigningGradle(emptyAndroidDir); err == nil {
		t.Fatal("expected patchReleaseSigningGradle to fail closed when build.gradle is missing")
	}
	brokenAndroidDir := filepath.Join(home, "broken-gradle-android")
	if err := os.MkdirAll(filepath.Join(brokenAndroidDir, "app"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(brokenAndroidDir, "app", "build.gradle"), []byte("android { }\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := patchReleaseSigningGradle(brokenAndroidDir); err == nil {
		t.Fatal("expected patchReleaseSigningGradle to fail closed when signingConfigs/release block is missing")
	}
}

func TestAndroidBuildWorkspaceDisambiguationNDKCheckAndPasswordScrub(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	// 1. Slugs sharing the first 10 characters MUST map to distinct short workspace directories.
	w1 := defaultBuildWorkspaceDir(home, "my-awesome-shop-one")
	w2 := defaultBuildWorkspaceDir(home, "my-awesome-shop-two")
	if w1 == w2 {
		t.Fatalf("expected distinct workspace directories for shared-prefix slugs, both mapped to %q", w1)
	}

	// 2. SDK missing android-37 or NDK r28 MUST be reported as incomplete.
	sdkDir := PortableAndroidSDKDir(paths)
	for _, rel := range []string{
		"platform-tools",
		filepath.Join("cmdline-tools", "latest"),
		filepath.Join("build-tools", "37.0.0"),
		filepath.Join("platforms", "android-36"),
	} {
		if err := os.MkdirAll(filepath.Join(sdkDir, rel), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	comp := inspectAndroidSDKDir(sdkDir, true)
	if comp.HasPlatform37 || comp.HasNDK || len(comp.Missing) < 2 {
		t.Fatalf("expected missing platforms/android-37 and ndk/%s, got %+v", TargetAndroidNDK, comp)
	}

	// 3. Literal active keystore/key passwords MUST be scrubbed from build logs even when short.
	bm := NewBuildManager(paths, nil)
	bm.mu.Lock()
	bm.activeSecrets = []string{"shortPass99", "keySecret77"}
	bm.appendLogLocked("Signing failed with shortPass99 and keySecret77")
	snap := bm.snapshotLocked()
	bm.mu.Unlock()
	joined := strings.Join(snap.Logs, "\n")
	if strings.Contains(joined, "shortPass99") || strings.Contains(joined, "keySecret77") {
		t.Fatalf("keystore/key password leaked into build log: %s", joined)
	}

	// 4. Traversal slugs MUST be rejected before joining ExportsDir / LogsDir paths.
	if _, err := bm.Start(BuildRequest{Slug: `..\..\evil`, Format: "apk", Debug: true}); err == nil {
		t.Fatal("expected BuildManager.Start to reject path-traversal slug")
	}
}
