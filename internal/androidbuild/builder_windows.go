//go:build windows

package androidbuild

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/supervisor"
	"golang.org/x/sys/windows"
)

const (
	buildLogRingCap = 500
	buildLogTailMax = 100
)

var ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)

// ProjectExporter exports the app's Expo SDK 58 project into targetDir before prebuild/Gradle.
type ProjectExporter func(ctx context.Context, slug, targetDir string) error

// CommandOverrides lets unit tests substitute real child ProcessSpecs (while still running inside
// the genuine BELOW_NORMAL Windows Job Object and streaming real stdout/stderr logs).
type CommandOverrides struct {
	PrebuildSpec func(workspaceDir string, env []string) supervisor.ProcessSpec
	GradleSpec   func(workspaceDir, gradleTask string, env []string) supervisor.ProcessSpec
	SkipInstall  bool
}

// ReleaseSigningConfig holds Android release keystore signing parameters (passwords loaded from DPAPI vault; never logged).
type ReleaseSigningConfig struct {
	KeystorePath  string `json:"keystore_path"`
	KeyAlias      string `json:"key_alias"`
	StorePassword string `json:"-"`
	KeyPassword   string `json:"-"`
}

// BuildRequest configures a throttled local offline Android build.
type BuildRequest struct {
	Slug      string                `json:"slug"`
	Format    string                `json:"format"` // "apk" | "aab"
	Debug     bool                  `json:"debug"`
	ExportDir string                `json:"export_dir,omitempty"`
	Signing   *ReleaseSigningConfig `json:"-"`
}

// BuildState describes the live status, redacted log tail, and output artifact of a local Android build.
type BuildState struct {
	Running           bool     `json:"running"`
	Slug              string   `json:"slug,omitempty"`
	Format            string   `json:"format,omitempty"`
	Debug             bool     `json:"debug"`
	GradleTask        string   `json:"gradle_task,omitempty"`
	Phase             string   `json:"phase"` // "idle", "exporting", "prebuilding", "building_gradle", "succeeded", "failed", "canceled"
	WorkspaceDir      string   `json:"workspace_dir,omitempty"`
	OutputDir         string   `json:"output_dir,omitempty"`
	ArtifactPath      string   `json:"artifact_path,omitempty"`
	ArtifactName      string   `json:"artifact_name,omitempty"`
	ArtifactSizeBytes int64    `json:"artifact_size_bytes,omitempty"`
	LogFile           string   `json:"log_file,omitempty"`
	Logs              []string `json:"logs"`
	LastError         string   `json:"last_error,omitempty"`
	Note              string   `json:"note"`
	PID               uint32   `json:"pid,omitempty"`
	PriorityClass     string   `json:"priority_class"`
	GradleOpts        string   `json:"gradle_opts"`
	StartedAt         string   `json:"started_at,omitempty"`
	FinishedAt        string   `json:"finished_at,omitempty"`
}

// BuildManager supervises throttled offline local Android builds inside a dedicated Windows Job Object
// configured with BELOW_NORMAL_PRIORITY_CLASS and JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE.
type BuildManager struct {
	mu               sync.Mutex
	paths            config.Paths
	exporter         ProjectExporter
	toolchainDetect  func(config.Paths) ToolchainStatus
	commandOverrides *CommandOverrides

	buildSeq      uint64
	job           *supervisor.Job
	proc          *supervisor.ManagedProcess
	cancel        context.CancelFunc
	logFile       *os.File
	logRing       []string
	activeSecrets []string
	state         BuildState
}

// NewBuildManager creates an idle local Android build manager (0 MB overhead until a build starts).
func NewBuildManager(paths config.Paths, exporter ProjectExporter) *BuildManager {
	return &BuildManager{
		paths:           paths,
		exporter:        exporter,
		toolchainDetect: DetectToolchain,
		logRing:         []string{},
		state: BuildState{
			Running:       false,
			Phase:         "idle",
			Logs:          []string{},
			PriorityClass: "BELOW_NORMAL (0x00004000)",
			GradleOpts:    GradleOptsSafe,
			Note:          "Ready. Check your local Android tools or start an offline Android build.",
		},
	}
}

// SetTestHooks overrides command builders and toolchain detection in unit tests.
func (bm *BuildManager) SetTestHooks(overrides *CommandOverrides, detect func(config.Paths) ToolchainStatus) {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	bm.commandOverrides = overrides
	if detect != nil {
		bm.toolchainDetect = detect
	}
}

// DetectToolchain checks local JDK 17+, Android SDK API 36, and Node.js availability.
func (bm *BuildManager) DetectToolchain() ToolchainStatus {
	bm.mu.Lock()
	fn := bm.toolchainDetect
	paths := bm.paths
	bm.mu.Unlock()
	if fn == nil {
		fn = DetectToolchain
	}
	return fn(paths)
}

// Status returns a snapshot of the current build state with the latest ANSI-stripped, secret-redacted log tail.
func (bm *BuildManager) Status() BuildState {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	return bm.snapshotLocked()
}

// Start validates inputs and toolchain readiness, then starts an offline local Android build inside
// a dedicated BELOW_NORMAL Windows Job Object.
func (bm *BuildManager) Start(req BuildRequest) (BuildState, error) {
	slug := strings.TrimSpace(req.Slug)
	if err := config.ValidateSlug(slug); err != nil {
		return BuildState{}, err
	}
	format := strings.ToLower(strings.TrimSpace(req.Format))
	if format == "" {
		format = "apk"
	}
	if format != "apk" && format != "aab" {
		return BuildState{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported Android build format %q.", req.Format), "Use 'apk' or 'aab'.", false)
	}
	debugBuild := req.Debug
	gradleTask := ResolveGradleTask(format, debugBuild)
	if debugBuild {
		format = "apk"
	} else {
		// Block unsigned/debug-signed local Release APK & Play AAB builds when no Release Keystore is configured!
		if err := ValidateReleaseSigning(req.Signing); err != nil {
			return BuildState{}, err
		}
	}

	bm.mu.Lock()
	if bm.state.Running {
		activeSlug := bm.state.Slug
		bm.mu.Unlock()
		return BuildState{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("A local Android build is already running for %q.", activeSlug), "Wait for it to finish or click Cancel Build first.", true)
	}
	overrides := bm.commandOverrides
	bm.mu.Unlock()

	tc := bm.DetectToolchain()
	if !tc.Ready && overrides == nil {
		hint := strings.Join(tc.Hints, " ")
		if hint == "" {
			hint = "Install JDK 17+, Android SDK API 36, and Node.js LTS, or use Free Cloud Build."
		}
		return BuildState{}, ipc.NewError(ipc.CodeRuntimeMissing, tc.Summary, hint, false)
	}

	workspaceDir := strings.TrimSpace(req.ExportDir)
	if workspaceDir == "" {
		// Use a short, collision-free path (<HOME>\ab\<short>-<4hex>) so Windows CMake/Ninja
		// stays well under the 260-char MAX_PATH limit without colliding on shared prefixes.
		workspaceDir = defaultBuildWorkspaceDir(bm.paths.Home, slug)
	} else {
		validDir, vErr := config.ValidateExportDir(workspaceDir)
		if vErr != nil {
			return BuildState{}, vErr
		}
		workspaceDir = validDir
	}
	outputDir := filepath.Join(bm.paths.ExportsDir, slug+"-android-artifacts")
	logPath := filepath.Join(bm.paths.LogsDir, fmt.Sprintf("android-build-%s.log", slug))

	_ = os.MkdirAll(bm.paths.LogsDir, 0o700)
	_ = os.MkdirAll(bm.paths.CacheDir, 0o700)
	_ = os.MkdirAll(outputDir, 0o755)

	lf, _ := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)

	bm.mu.Lock()
	if bm.state.Running {
		bm.mu.Unlock()
		if lf != nil {
			_ = lf.Close()
		}
		return BuildState{}, ipc.NewError(ipc.CodeInvalidArgument, "A local Android build is already running.", "Cancel the active build first.", true)
	}
	if bm.logFile != nil {
		_ = bm.logFile.Close()
	}
	bm.logFile = lf
	bm.buildSeq++
	seq := bm.buildSeq
	bm.logRing = []string{}
	bm.activeSecrets = nil
	if req.Signing != nil {
		if s := strings.TrimSpace(req.Signing.StorePassword); s != "" {
			bm.activeSecrets = append(bm.activeSecrets, s)
		}
		if s := strings.TrimSpace(req.Signing.KeyPassword); s != "" {
			bm.activeSecrets = append(bm.activeSecrets, s)
		}
	}

	ctx, cancel := context.WithCancel(context.Background())
	bm.cancel = cancel
	bm.state = BuildState{
		Running:       true,
		Slug:          slug,
		Format:        format,
		Debug:         debugBuild,
		GradleTask:    gradleTask,
		Phase:         "exporting",
		WorkspaceDir:  workspaceDir,
		OutputDir:     outputDir,
		LogFile:       logPath,
		Logs:          []string{},
		PriorityClass: "BELOW_NORMAL (0x00004000)",
		GradleOpts:    GradleOptsSafe,
		Note:          fmt.Sprintf("Exporting %s into local Android build workspace...", slug),
		StartedAt:     time.Now().UTC().Format(time.RFC3339),
	}
	bm.appendLogLocked(fmt.Sprintf("[androidbuild] Starting throttled local Android build for %q (task=%s, format=%s, debug=%t)", slug, gradleTask, format, debugBuild))
	bm.appendLogLocked(fmt.Sprintf("[androidbuild] Safety caps: BELOW_NORMAL priority, GRADLE_OPTS=%q, NODE_OPTIONS=%q", GradleOptsSafe, NodeOptionsSafe))
	snap := bm.snapshotLocked()
	bm.mu.Unlock()

	go bm.runBuild(ctx, seq, slug, format, debugBuild, gradleTask, workspaceDir, outputDir, tc, req.Signing, overrides)
	return snap, nil
}

// ValidateReleaseSigning verifies that a real Android release keystore, alias, and passwords are present
// before allowing local Release APK or Play AAB builds.
func ValidateReleaseSigning(cfg *ReleaseSigningConfig) error {
	if cfg == nil || strings.TrimSpace(cfg.KeystorePath) == "" || strings.TrimSpace(cfg.KeyAlias) == "" ||
		strings.TrimSpace(cfg.StorePassword) == "" || strings.TrimSpace(cfg.KeyPassword) == "" {
		return ipc.NewError(
			ipc.CodeInvalidArgument,
			"Release Android builds require a signing keystore file, key alias, and saved passwords.",
			"Set up your Release Keystore in 3. Publish → 2. Build & Download, use Android Test App (.apk), or build in the cloud.",
			false,
		)
	}
	if _, err := config.ValidateLocalFilePath(cfg.KeystorePath, ".jks", ".keystore"); err != nil {
		return ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Invalid Android release keystore file %q: %v", cfg.KeystorePath, err),
			"Select a local .jks or .keystore file in 3. Publish → 2. Build & Download.",
			false,
		)
	}
	return nil
}

// AppendReleaseSigningEnv injects Android release keystore properties strictly via Gradle's
// native ORG_GRADLE_PROJECT_* environment variables so keystore passwords are never written to disk.
func AppendReleaseSigningEnv(baseEnv []string, cfg *ReleaseSigningConfig) []string {
	if cfg == nil {
		return baseEnv
	}
	absKeystore, absErr := filepath.Abs(strings.TrimSpace(cfg.KeystorePath))
	if absErr != nil {
		absKeystore = strings.TrimSpace(cfg.KeystorePath)
	}
	signingVars := map[string]string{
		"ORG_GRADLE_PROJECT_SLEEK_STORE_FILE":     absKeystore,
		"ORG_GRADLE_PROJECT_SLEEK_KEY_ALIAS":      strings.TrimSpace(cfg.KeyAlias),
		"ORG_GRADLE_PROJECT_SLEEK_STORE_PASSWORD": cfg.StorePassword,
		"ORG_GRADLE_PROJECT_SLEEK_KEY_PASSWORD":   cfg.KeyPassword,
	}
	env := make([]string, 0, len(baseEnv)+len(signingVars))
	for _, kv := range baseEnv {
		idx := strings.IndexByte(kv, '=')
		if idx > 0 {
			if _, replace := signingVars[strings.ToUpper(kv[:idx])]; replace {
				continue
			}
		}
		env = append(env, kv)
	}
	for k, v := range signingVars {
		env = append(env, k+"="+v)
	}
	return env
}

// patchReleaseSigningGradle configures android/app/build.gradle signingConfigs.release to read
// SLEEK_* project properties supplied strictly in memory via ORG_GRADLE_PROJECT_* environment variables.
// Fails closed if build.gradle cannot be read or patched so a release build can never silently sign with debug keys.
func patchReleaseSigningGradle(androidDir string) error {
	appGradlePath := filepath.Join(androidDir, "app", "build.gradle")
	rawGradle, rErr := os.ReadFile(appGradlePath)
	if rErr != nil {
		return fmt.Errorf("read android/app/build.gradle for release signing: %w", rErr)
	}
	txt := string(rawGradle)
	if !strings.Contains(txt, "SLEEK_STORE_FILE") {
		releaseBlock := ` release {
            if (project.hasProperty('SLEEK_STORE_FILE')) {
                storeFile file(project.findProperty('SLEEK_STORE_FILE'))
                storePassword project.findProperty('SLEEK_STORE_PASSWORD')
                keyAlias project.findProperty('SLEEK_KEY_ALIAS')
                keyPassword project.findProperty('SLEEK_KEY_PASSWORD')
            }
        }
`
		idx := strings.Index(txt, "signingConfigs {")
		if idx < 0 {
			return fmt.Errorf("patch android/app/build.gradle release signing: signingConfigs block not found")
		}
		insertAt := idx + len("signingConfigs {")
		txt = txt[:insertAt] + "\n" + releaseBlock + txt[insertAt:]

		relIdx := strings.Index(txt, "buildTypes {")
		if relIdx < 0 {
			return fmt.Errorf("patch android/app/build.gradle release signing: buildTypes block not found")
		}
		sub := txt[relIdx:]
		r2 := strings.Index(sub, "release {")
		if r2 < 0 {
			return fmt.Errorf("patch android/app/build.gradle release signing: buildTypes.release block not found")
		}
		afterRel := sub[r2:]
		if !strings.Contains(afterRel, "signingConfig signingConfigs.release") {
			if !strings.Contains(afterRel, "signingConfig signingConfigs.debug") {
				return fmt.Errorf("patch android/app/build.gradle release signing: could not locate release signingConfig entry")
			}
			replaced := strings.Replace(afterRel, "signingConfig signingConfigs.debug", "signingConfig signingConfigs.release", 1)
			txt = txt[:relIdx+r2] + replaced
		}
		if wErr := os.WriteFile(appGradlePath, []byte(txt), 0o644); wErr != nil {
			return fmt.Errorf("patch android/app/build.gradle release signing: %w", wErr)
		}
	}
	return nil
}

func defaultBuildWorkspaceDir(homeDir, slug string) string {
	shortSlug := slug
	if len(shortSlug) > 8 {
		shortSlug = shortSlug[:8]
	}
	shortSlug = strings.TrimRight(shortSlug, "-")
	if shortSlug == "" {
		shortSlug = "app"
	}
	sum := sha256.Sum256([]byte(slug))
	return filepath.Join(homeDir, "ab", fmt.Sprintf("%s-%s", shortSlug, hex.EncodeToString(sum[:2])))
}

func sha256FileHex(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

// Cancel immediately terminates the active build's Windows Job Object and all child java.exe / gradle / node.exe
// processes without deadlocking or leaving orphaned processes.
func (bm *BuildManager) Cancel() BuildState {
	bm.mu.Lock()
	wasRunning := bm.state.Running
	bm.buildSeq++
	if bm.cancel != nil {
		bm.cancel()
		bm.cancel = nil
	}
	proc := bm.proc
	bm.proc = nil
	job := bm.job
	bm.job = nil
	lf := bm.logFile
	bm.logFile = nil

	if wasRunning {
		bm.state.Running = false
		bm.state.Phase = "canceled"
		bm.state.PID = 0
		bm.state.FinishedAt = time.Now().UTC().Format(time.RFC3339)
		bm.state.Note = "Build canceled cleanly. All background build tasks were stopped."
		bm.appendLogLocked("[androidbuild] Build canceled by user; terminated Job Object process tree (0 orphaned processes).")
	}
	bm.activeSecrets = nil
	snap := bm.snapshotLocked()
	bm.mu.Unlock()

	// Terminate active process and close dedicated Windows Job Object outside lock (race-free!).
	if proc != nil {
		_ = proc.Terminate()
	}
	if job != nil {
		_ = job.Close()
	}
	if proc != nil {
		select {
		case <-proc.WaitCh():
		case <-time.After(2 * time.Second):
		}
	}
	if lf != nil {
		_ = lf.Close()
	}
	return snap
}

// Close cancels any active build and releases handles during daemon shutdown.
func (bm *BuildManager) Close() {
	_ = bm.Cancel()
}

// ResolveGradleTask maps (format, debug) to the exact Android Gradle task name.
func ResolveGradleTask(format string, debug bool) string {
	if debug {
		return "assembleDebug"
	}
	if strings.EqualFold(strings.TrimSpace(format), "aab") {
		return "bundleRelease"
	}
	return "assembleRelease"
}

// BuildAndroidEnv constructs the throttled, C-drive-clean environment passed to prebuild and Gradle.
func BuildAndroidEnv(paths config.Paths, tc ToolchainStatus) []string {
	gradleHome := filepath.Join(paths.CacheDir, "gradle")
	androidUserHome := filepath.Join(paths.CacheDir, "android")
	_ = os.MkdirAll(gradleHome, 0o700)
	_ = os.MkdirAll(androidUserHome, 0o700)

	overrides := map[string]string{
		"GRADLE_OPTS":                GradleOptsSafe,
		"NODE_OPTIONS":               NodeOptionsSafe,
		"ORG_GRADLE_DAEMON":          "false",
		"GRADLE_USER_HOME":           gradleHome,
		"ANDROID_USER_HOME":          androidUserHome,
		"CI":                         "1",
		"EXPO_NO_TELEMETRY":          "1",
		"NO_COLOR":                   "1",
		"FORCE_COLOR":                "0",
		"NPM_CONFIG_FUND":            "false",
		"NPM_CONFIG_AUDIT":           "false",
		"NPM_CONFIG_UPDATE_NOTIFIER": "false",
	}
	if strings.TrimSpace(tc.JavaHome) != "" {
		overrides["JAVA_HOME"] = tc.JavaHome
	}
	if strings.TrimSpace(tc.AndroidSDKRoot) != "" {
		overrides["ANDROID_HOME"] = tc.AndroidSDKRoot
		overrides["ANDROID_SDK_ROOT"] = tc.AndroidSDKRoot
	}

	seen := map[string]bool{}
	env := make([]string, 0, len(os.Environ())+len(overrides))
	for _, kv := range os.Environ() {
		idx := strings.IndexByte(kv, '=')
		if idx <= 0 {
			continue
		}
		upper := strings.ToUpper(kv[:idx])
		if val, ok := overrides[upper]; ok {
			env = append(env, upper+"="+val)
			seen[upper] = true
		} else {
			env = append(env, kv)
		}
	}
	for k, v := range overrides {
		if !seen[k] {
			env = append(env, k+"="+v)
		}
	}
	return env
}

func (bm *BuildManager) runBuild(
	ctx context.Context,
	seq uint64,
	slug, format string,
	debugBuild bool,
	gradleTask, workspaceDir, outputDir string,
	tc ToolchainStatus,
	signing *ReleaseSigningConfig,
	overrides *CommandOverrides,
) {
	// 1. Export clean Expo SDK 58 project into workspaceDir.
	if bm.exporter != nil {
		if err := bm.exporter(ctx, slug, workspaceDir); err != nil {
			if ctx.Err() != nil {
				return
			}
			bm.failBuild(seq, fmt.Sprintf("Failed to export Expo project: %v", err))
			return
		}
	} else {
		_ = os.MkdirAll(workspaceDir, 0o755)
	}
	if ctx.Err() != nil {
		return
	}

	// Create dedicated Windows Job Object with KILL_ON_JOB_CLOSE + BELOW_NORMAL_PRIORITY_CLASS.
	buildJob, err := supervisor.NewJobWithPriority(windows.BELOW_NORMAL_PRIORITY_CLASS)
	if err != nil {
		bm.failBuild(seq, fmt.Sprintf("Failed to create Windows Job Object: %v", err))
		return
	}
	bm.mu.Lock()
	runLogFile := bm.logFile
	if bm.buildSeq != seq || ctx.Err() != nil {
		bm.mu.Unlock()
		_ = buildJob.Close()
		return
	}
	bm.job = buildJob
	bm.mu.Unlock()

	defer func() {
		// Unconditionally close this run's buildJob regardless of bm.buildSeq so 0 Gradle/Java daemons survive.
		bm.mu.Lock()
		if bm.job == buildJob {
			bm.job = nil
		}
		if bm.buildSeq == seq {
			bm.proc = nil
			bm.activeSecrets = nil
		}
		var lfToClose *os.File
		if runLogFile != nil && bm.logFile == runLogFile {
			bm.logFile = nil
			lfToClose = runLogFile
		}
		bm.mu.Unlock()
		_ = buildJob.Close()
		if lfToClose != nil {
			_ = lfToClose.Close()
		}
	}()

	env := BuildAndroidEnv(bm.paths, tc)

	// 2. Prebuild phase: ensure fresh node_modules matching exported package.json + `expo prebuild --platform android`.
	bm.setPhase(seq, "prebuilding", "Preparing your Android app project for offline build...")
	skipInstall := overrides != nil && overrides.SkipInstall
	if !skipInstall {
		pkgHash := sha256FileHex(filepath.Join(workspaceDir, "package.json"))
		hashStampPath := filepath.Join(workspaceDir, ".p2a-pkg-hash")
		savedHashBytes, hErr := os.ReadFile(hashStampPath)
		_, nmErr := os.Stat(filepath.Join(workspaceDir, "node_modules"))
		needInstall := nmErr != nil || hErr != nil || pkgHash == "" || strings.TrimSpace(string(savedHashBytes)) != pkgHash
		if needInstall {
			bm.appendLog(seq, "[androidbuild] Running npm install --no-audit --no-fund --prefer-offline...")
			npmSpec := supervisor.ProcessSpec{
				ExePath:       cmdExePath(),
				Args:          []string{"/d", "/s", "/c", "npm.cmd install --no-audit --no-fund --prefer-offline"},
				Dir:           workspaceDir,
				Env:           env,
				PriorityClass: windows.BELOW_NORMAL_PRIORITY_CLASS,
			}
			if err := bm.runStepWait(ctx, seq, buildJob, npmSpec); err != nil {
				if ctx.Err() != nil {
					return
				}
				bm.failBuild(seq, fmt.Sprintf("npm install failed: %v", err))
				return
			}
			// Persist package.json SHA-256 ONLY after npm install succeeds so partial installs always re-run.
			if pkgHash != "" {
				_ = os.WriteFile(hashStampPath, []byte(pkgHash+"\n"), 0o600)
			}
		}
	}

	if ctx.Err() != nil {
		return
	}

	if overrides != nil && overrides.PrebuildSpec != nil {
		spec := overrides.PrebuildSpec(workspaceDir, env)
		spec.PriorityClass = windows.BELOW_NORMAL_PRIORITY_CLASS
		bm.appendLog(seq, "[androidbuild] Running Android prebuild step...")
		if err := bm.runStepWait(ctx, seq, buildJob, spec); err != nil {
			if ctx.Err() != nil {
				return
			}
			bm.failBuild(seq, fmt.Sprintf("Expo prebuild failed: %v", err))
			return
		}
	} else {
		bm.appendLog(seq, "[androidbuild] Running npx expo prebuild --platform android (CI=1)...")
		preEnv := append(append([]string{}, env...), "CI=1")
		preSpec := supervisor.ProcessSpec{
			ExePath:       cmdExePath(),
			Args:          []string{"/d", "/s", "/c", "npx.cmd --yes expo prebuild --platform android"},
			Dir:           workspaceDir,
			Env:           preEnv,
			PriorityClass: windows.BELOW_NORMAL_PRIORITY_CLASS,
		}
		if err := bm.runStepWait(ctx, seq, buildJob, preSpec); err != nil {
			if ctx.Err() != nil {
				return
			}
			bm.failBuild(seq, fmt.Sprintf("expo prebuild --platform android failed: %v", err))
			return
		}
	}

	if ctx.Err() != nil {
		return
	}

	// Ensure android/local.properties points to the detected Android SDK so Gradle never fails on missing sdk.dir.
	androidDir := filepath.Join(workspaceDir, "android")
	if tc.AndroidSDKRoot != "" && dirExists(androidDir) {
		escapedSDK := strings.ReplaceAll(tc.AndroidSDKRoot, `\`, `\\`)
		escapedSDK = strings.ReplaceAll(escapedSDK, ":", `\:`)
		if wErr := os.WriteFile(filepath.Join(androidDir, "local.properties"), []byte("sdk.dir="+escapedSDK+"\n"), 0o644); wErr != nil {
			bm.failBuild(seq, fmt.Sprintf("Failed to write android/local.properties: %v", wErr))
			return
		}
	}

	// Pass DPAPI-decrypted release keystore credentials strictly via ORG_GRADLE_PROJECT_* env vars
	// on the Gradle child process (never written to gradle.properties on disk).
	gradleEnv := env
	if !debugBuild && signing != nil && dirExists(androidDir) {
		if sErr := patchReleaseSigningGradle(androidDir); sErr != nil {
			bm.failBuild(seq, fmt.Sprintf("Failed to configure Android release signing: %v", sErr))
			return
		}
		gradleEnv = AppendReleaseSigningEnv(env, signing)
		bm.appendLog(seq, "[androidbuild] Configured Android release signingConfigs.release via ORG_GRADLE_PROJECT_* env vars (0 plaintext passwords on disk).")
	}

	// 3. Throttled Gradle build phase inside BELOW_NORMAL Job Object (`--max-workers=1 --no-daemon`).
	bm.setPhase(seq, "building_gradle", "Building your Android app file (low CPU priority so your PC stays smooth)...")
	var gradleSpec supervisor.ProcessSpec
	if overrides != nil && overrides.GradleSpec != nil {
		gradleSpec = overrides.GradleSpec(workspaceDir, gradleTask, gradleEnv)
		gradleSpec.PriorityClass = windows.BELOW_NORMAL_PRIORITY_CLASS
	} else {
		gradlew := filepath.Join(androidDir, "gradlew.bat")
		if _, stErr := os.Stat(gradlew); stErr != nil {
			bm.failBuild(seq, fmt.Sprintf("gradlew.bat not found in %s after prebuild.", androidDir))
			return
		}
		archFlag := "armeabi-v7a,arm64-v8a"
		if debugBuild {
			archFlag = "arm64-v8a"
		}
		cmdStr := fmt.Sprintf("gradlew.bat %s -PreactNativeArchitectures=%s --max-workers=1 --no-daemon --console=plain", gradleTask, archFlag)
		gradleSpec = supervisor.ProcessSpec{
			ExePath:       cmdExePath(),
			Args:          []string{"/d", "/s", "/c", cmdStr},
			Dir:           androidDir,
			Env:           gradleEnv,
			PriorityClass: windows.BELOW_NORMAL_PRIORITY_CLASS,
		}
	}
	bm.appendLog(seq, fmt.Sprintf("[androidbuild] Executing Gradle task %s (--max-workers=1 --no-daemon)...", gradleTask))
	if err := bm.runStepWait(ctx, seq, buildJob, gradleSpec); err != nil {
		if ctx.Err() != nil {
			return
		}
		bm.failBuild(seq, fmt.Sprintf("Gradle %s failed: %v", gradleTask, err))
		return
	}
	if ctx.Err() != nil {
		return
	}

	// 4. Locate built.apk or.aab artifact and copy to clean output folder.
	foundArtifact, findErr := findBuiltArtifact(workspaceDir, format, debugBuild)
	if findErr != nil {
		bm.failBuild(seq, fmt.Sprintf("Build finished, but the output .%s file was not found.", format))
		return
	}

	variant := "release"
	if debugBuild {
		variant = "debug"
	}
	artifactName := fmt.Sprintf("%s-%s.%s", slug, variant, format)
	destPath := filepath.Join(outputDir, artifactName)
	sizeBytes, copyErr := copyFileAtomic(foundArtifact, destPath)
	if copyErr != nil {
		bm.failBuild(seq, fmt.Sprintf("Failed to copy built artifact to %s: %v", destPath, copyErr))
		return
	}

	bm.mu.Lock()
	defer bm.mu.Unlock()
	if bm.buildSeq != seq {
		return
	}
	bm.state.Running = false
	bm.state.PID = 0
	bm.state.Phase = "succeeded"
	bm.state.ArtifactPath = destPath
	bm.state.ArtifactName = artifactName
	bm.state.ArtifactSizeBytes = sizeBytes
	bm.state.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	bm.state.Note = fmt.Sprintf("Built %s (%.2f MB) cleanly on this PC.", artifactName, float64(sizeBytes)/(1024*1024))
	bm.appendLogLocked(fmt.Sprintf("[androidbuild] SUCCESS: %s (%.2f MB) -> %s", artifactName, float64(sizeBytes)/(1024*1024), destPath))
}

func (bm *BuildManager) runStepWait(ctx context.Context, seq uint64, job *supervisor.Job, spec supervisor.ProcessSpec) error {
	rPipe, wPipe, err := os.Pipe()
	if err != nil {
		return err
	}
	spec.Stdout = wPipe
	spec.Stderr = wPipe
	mp, err := job.StartProcess(spec)
	_ = wPipe.Close()
	if err != nil {
		_ = rPipe.Close()
		return err
	}

	bm.mu.Lock()
	if bm.buildSeq != seq || ctx.Err() != nil {
		bm.mu.Unlock()
		_ = rPipe.Close()
		_ = mp.Terminate()
		return context.Canceled
	}
	bm.proc = mp
	bm.state.PID = mp.PID()
	bm.mu.Unlock()

	streamDone := make(chan struct{})
	go func() {
		defer close(streamDone)
		defer rPipe.Close()
		bm.consumeStream(seq, rPipe)
	}()

	var waitErr error
	select {
	case <-ctx.Done():
		_ = mp.Terminate()
		drainPipeWithTimeout(streamDone, rPipe, 2*time.Second)
		return ctx.Err()
	case waitErr = <-mp.WaitCh():
		drainPipeWithTimeout(streamDone, rPipe, 2*time.Second)
	}

	bm.mu.Lock()
	if bm.buildSeq == seq {
		bm.proc = nil
		bm.state.PID = 0
	}
	bm.mu.Unlock()
	return waitErr
}

func drainPipeWithTimeout(done <-chan struct{}, rPipe *os.File, timeout time.Duration) {
	select {
	case <-done:
	case <-time.After(timeout):
		_ = rPipe.Close()
		select {
		case <-done:
		case <-time.After(250 * time.Millisecond):
		}
	}
}

func (bm *BuildManager) consumeStream(seq uint64, r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 16*1024), 512*1024)
	for scanner.Scan() {
		clean := strings.TrimRight(stripANSI(scanner.Text()), "\r\n")
		if strings.TrimSpace(clean) == "" {
			continue
		}
		bm.appendLog(seq, clean)
	}
}

func (bm *BuildManager) setPhase(seq uint64, phase, note string) {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	if bm.buildSeq != seq {
		return
	}
	bm.state.Phase = phase
	bm.state.Note = note
}

func (bm *BuildManager) scrubSecretsLocked(line string) string {
	out := stripANSI(line)
	for _, sec := range bm.activeSecrets {
		if sec != "" {
			out = strings.ReplaceAll(out, sec, ipc.RedactedPlaceholder)
		}
	}
	return ipc.RedactString(out)
}

func (bm *BuildManager) failBuild(seq uint64, msg string) {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	if bm.buildSeq != seq {
		return
	}
	safe := bm.scrubSecretsLocked(msg)
	bm.state.Running = false
	bm.state.PID = 0
	bm.state.Phase = "failed"
	bm.state.LastError = safe
	bm.state.FinishedAt = time.Now().UTC().Format(time.RFC3339)
	bm.state.Note = "Offline Android build failed. Inspect Build & Export Logs or use Free Cloud Build."
	bm.appendLogLocked("[androidbuild] ERROR: " + safe)
}

func (bm *BuildManager) appendLog(seq uint64, line string) {
	bm.mu.Lock()
	defer bm.mu.Unlock()
	if bm.buildSeq != seq {
		return
	}
	bm.appendLogLocked(line)
}

func (bm *BuildManager) appendLogLocked(line string) {
	safe := bm.scrubSecretsLocked(line)
	bm.logRing = append(bm.logRing, safe)
	if len(bm.logRing) > buildLogRingCap {
		bm.logRing = bm.logRing[len(bm.logRing)-buildLogRingCap:]
	}
	if bm.logFile != nil {
		_, _ = fmt.Fprintln(bm.logFile, safe)
	}
}

func (bm *BuildManager) snapshotLocked() BuildState {
	out := bm.state
	n := len(bm.logRing)
	if n > buildLogTailMax {
		out.Logs = append([]string(nil), bm.logRing[n-buildLogTailMax:]...)
	} else {
		out.Logs = append([]string(nil), bm.logRing...)
	}
	return out
}

func findBuiltArtifact(workspaceDir, format string, debugBuild bool) (string, error) {
	ext := "." + strings.ToLower(format)
	var searchDirs []string
	if format == "aab" {
		searchDirs = []string{
			filepath.Join(workspaceDir, "android", "app", "build", "outputs", "bundle", "release"),
			filepath.Join(workspaceDir, "android", "app", "build", "outputs", "bundle"),
		}
	} else if debugBuild {
		searchDirs = []string{
			filepath.Join(workspaceDir, "android", "app", "build", "outputs", "apk", "debug"),
			filepath.Join(workspaceDir, "android", "app", "build", "outputs", "apk"),
		}
	} else {
		searchDirs = []string{
			filepath.Join(workspaceDir, "android", "app", "build", "outputs", "apk", "release"),
			filepath.Join(workspaceDir, "android", "app", "build", "outputs", "apk"),
		}
	}

	var bestPath string
	var bestMod time.Time
	for _, root := range searchDirs {
		if !dirExists(root) {
			continue
		}
		_ = filepath.WalkDir(root, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if strings.HasSuffix(strings.ToLower(d.Name()), ext) {
				if fi, stErr := d.Info(); stErr == nil {
					if bestPath == "" || fi.ModTime().After(bestMod) {
						bestPath = p
						bestMod = fi.ModTime()
					}
				}
			}
			return nil
		})
		if bestPath != "" {
			return bestPath, nil
		}
	}
	return "", fmt.Errorf("no %s artifact found under %s", ext, filepath.Join(workspaceDir, "android", "app", "build", "outputs"))
}

func copyFileAtomic(src, dst string) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return 0, err
	}
	in, err := os.Open(src)
	if err != nil {
		return 0, err
	}
	defer in.Close()

	tmp := dst + ".tmp"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return 0, err
	}
	n, copyErr := io.Copy(out, in)
	closeErr := out.Close()
	if copyErr != nil {
		_ = os.Remove(tmp)
		return 0, copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmp)
		return 0, closeErr
	}
	_ = os.Remove(dst)
	if err := os.Rename(tmp, dst); err != nil {
		_ = os.Remove(tmp)
		return 0, err
	}
	return n, nil
}

func stripANSI(s string) string {
	return ansiEscapeRe.ReplaceAllString(s, "")
}

func cmdExePath() string {
	if cs := os.Getenv("COMSPEC"); cs != "" {
		return cs
	}
	return `C:\Windows\System32\cmd.exe`
}
