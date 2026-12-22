//go:build windows

package supervisor

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

const (
	// NodeDownloadURL is the official Node.js LTS download link shown when host Node is absent.
	NodeDownloadURL = "https://nodejs.org/en/download"

	previewLogRingCap = 300
	previewLogTailMax = 40
)

var (
	ansiEscapeRe = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)
	expURLRe     = regexp.MustCompile(`exp://[0-9a-zA-Z._-]+:\d+(?:/[^\s"'<>]*)?`)
)

// PreviewExporter exports or hot-syncs a project into targetDir without wiping node_modules.
type PreviewExporter func(slug, targetDir string, hotSyncOnly bool) error

// PreviewCommandBuilder overrides the spawned Metro process in tests.
type PreviewCommandBuilder func(previewDir, metroCacheDir string, port int, cleanCache bool, env []string) ProcessSpec

// PreviewQRState describes the on-demand real-phone LAN QR preview session.
// During Tier 1 visual design, Running is false (0 MB Node/Metro RAM!).
type PreviewQRState struct {
	Running         bool     `json:"running"`
	Slug            string   `json:"slug,omitempty"`
	Phase           string   `json:"phase"` // "idle", "exporting", "installing", "starting_metro", "running", "error"
	Mode            string   `json:"mode"`  // mirrors Phase for backwards compatibility
	LANIP           string   `json:"lan_ip"`
	Port            int      `json:"port"`
	ExpoURL         string   `json:"expo_url"`
	NodeAvailable   bool     `json:"node_available"`
	NodeVersion     string   `json:"node_version,omitempty"`
	NodeDownloadURL string   `json:"node_download_url,omitempty"`
	PreviewDir      string   `json:"preview_dir,omitempty"`
	LogFile         string   `json:"log_file,omitempty"`
	Logs            []string `json:"logs"`
	LastError       string   `json:"last_error,omitempty"`
	Note            string   `json:"note"`
	PID             uint32   `json:"pid,omitempty"`
	StartedAt       string   `json:"started_at,omitempty"`
	HotSyncedAt     string   `json:"hot_synced_at,omitempty"`
}

// PreviewManager manages the optional on-demand real-phone preview lifecycle inside a dedicated Windows Job Object.
type PreviewManager struct {
	startMu     sync.Mutex // serializes Start/Stop transitions to prevent logFile/cancel leaks
	mu          sync.Mutex
	paths       config.Paths
	exporter    PreviewExporter
	cmdBuilder  PreviewCommandBuilder
	skipInstall bool

	sessionSeq   uint64
	sessionJob   *Job
	sessionDone  chan struct{}
	proc         *ManagedProcess
	cancel       context.CancelFunc
	logFile      *os.File
	logRing      []string
	hotSyncTimer *time.Timer
	state        PreviewQRState
}

// NewPreviewManager creates a preview manager that stays 100% idle (0 MB RAM) until requested.
func NewPreviewManager(paths config.Paths, exporter PreviewExporter) *PreviewManager {
	lanIP := DetectLANIP()
	nodeOK, nodeVer := detectNodeRuntime()
	return &PreviewManager{
		paths:    paths,
		exporter: exporter,
		logRing:  []string{},
		state: PreviewQRState{
			Running:         false,
			Phase:           "idle",
			Mode:            "idle",
			LANIP:           lanIP,
			Port:            8081,
			ExpoURL:         fmt.Sprintf("exp://%s:8081", lanIP),
			NodeAvailable:   nodeOK,
			NodeVersion:     nodeVer,
			NodeDownloadURL: NodeDownloadURL,
			Logs:            []string{},
			Note:            "Ready when you are. Click Start Live Phone Preview to test your app on a real iPhone or Android phone over Wi-Fi.",
		},
	}
}

// SetCommandBuilderForTest configures a custom child ProcessSpec for deterministic lifecycle tests.
func (pm *PreviewManager) SetCommandBuilderForTest(builder PreviewCommandBuilder, skipInstall bool) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	pm.cmdBuilder = builder
	pm.skipInstall = skipInstall
}

// Status returns the current QR preview state with recent redacted log tail.
func (pm *PreviewManager) Status() PreviewQRState {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	return pm.snapshotLocked()
}

// Logs returns the last n lines of ANSI-stripped, secret-redacted preview logs.
func (pm *PreviewManager) Logs(n int) []string {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if n <= 0 {
		n = previewLogTailMax
	}
	if len(pm.logRing) <= n {
		out := make([]string, len(pm.logRing))
		copy(out, pm.logRing)
		return out
	}
	out := make([]string, n)
	copy(out, pm.logRing[len(pm.logRing)-n:])
	return out
}

// Start launches an on-demand Expo Go LAN preview for slug inside an isolated Windows Job Object.
// If cleanCache is true, clears.metro-cache &.expo while preserving node_modules.
func (pm *PreviewManager) Start(slug string, cleanCache bool) PreviewQRState {
	pm.startMu.Lock()
	defer pm.startMu.Unlock()

	cleanSlug := strings.TrimSpace(slug)
	if err := config.ValidateSlug(cleanSlug); err != nil {
		lanIP := DetectLANIP()
		nodeOK, nodeVer := detectNodeRuntime()
		return PreviewQRState{
			Running:         false,
			Slug:            cleanSlug,
			Phase:           "error",
			Mode:            "error",
			LANIP:           lanIP,
			Port:            8081,
			ExpoURL:         fmt.Sprintf("exp://%s:8081", lanIP),
			NodeAvailable:   nodeOK,
			NodeVersion:     nodeVer,
			NodeDownloadURL: NodeDownloadURL,
			Logs:            []string{ipc.RedactString(err.Error())},
			LastError:       ipc.RedactString(err.Error()),
			Note:            "Select a valid app project before starting live phone preview.",
		}
	}

	// Stop any prior preview session cleanly before starting a new one.
	pm.stopUnlocked()

	lanIP := DetectLANIP()
	nodeOK, nodeVer := detectNodeRuntime()

	pm.mu.Lock()
	overrideActive := pm.cmdBuilder != nil
	pm.sessionSeq++
	seq := pm.sessionSeq
	pm.logRing = []string{}

	if !nodeOK && !overrideActive {
		pm.state = PreviewQRState{
			Running:         false,
			Slug:            cleanSlug,
			Phase:           "error",
			Mode:            "error",
			LANIP:           lanIP,
			Port:            8081,
			ExpoURL:         fmt.Sprintf("exp://%s:8081", lanIP),
			NodeAvailable:   false,
			NodeDownloadURL: NodeDownloadURL,
			Logs:            []string{"Node.js / npm was not detected on PATH."},
			LastError:       "Node.js LTS is required only for live Expo Go Wi-Fi phone preview (Design Mode works 100% without Node).",
			Note:            "Install official Node.js LTS, then click Start Live Phone Preview again.",
		}
		snap := pm.snapshotLocked()
		pm.mu.Unlock()
		return snap
	}

	port := findFreePort(8081, 8120)
	previewDir := filepath.Join(pm.paths.PreviewCacheDir, cleanSlug)
	metroCacheDir := filepath.Join(pm.paths.MetroCacheDir, cleanSlug)
	logPath := filepath.Join(pm.paths.LogsDir, fmt.Sprintf("preview-%s.log", cleanSlug))

	_ = os.MkdirAll(pm.paths.PreviewCacheDir, 0o700)
	_ = os.MkdirAll(metroCacheDir, 0o700)
	_ = os.MkdirAll(pm.paths.LogsDir, 0o700)

	lf, _ := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if pm.logFile != nil {
		_ = pm.logFile.Close()
	}
	pm.logFile = lf

	if pm.cancel != nil {
		pm.cancel()
	}
	ctx, cancel := context.WithCancel(context.Background())
	pm.cancel = cancel
	doneCh := make(chan struct{})
	pm.sessionDone = doneCh

	pm.state = PreviewQRState{
		Running:         true,
		Slug:            cleanSlug,
		Phase:           "exporting",
		Mode:            "exporting",
		LANIP:           lanIP,
		Port:            port,
		ExpoURL:         fmt.Sprintf("exp://%s:%d", lanIP, port),
		NodeAvailable:   nodeOK || overrideActive,
		NodeVersion:     nodeVer,
		NodeDownloadURL: NodeDownloadURL,
		PreviewDir:      previewDir,
		LogFile:         logPath,
		Logs:            []string{},
		Note:            fmt.Sprintf("Exporting %s into incremental preview cache...", cleanSlug),
		StartedAt:       time.Now().UTC().Format(time.RFC3339),
	}
	pm.appendLogLocked(fmt.Sprintf("[press2app] Starting Expo Go LAN preview for %q on port %d (clean_cache=%t)", cleanSlug, port, cleanCache))
	snap := pm.snapshotLocked()
	pm.mu.Unlock()

	go pm.runSession(ctx, seq, cleanSlug, previewDir, metroCacheDir, lanIP, port, cleanCache, doneCh)
	return snap
}

// RestartClean stops any active preview, clears Metro/.expo caches (keeping node_modules intact!), and restarts.
func (pm *PreviewManager) RestartClean(slug string) PreviewQRState {
	return pm.Start(slug, true)
}

// Stop terminates the entire preview Job Object process tree immediately, returning to 0 MB Node RAM.
func (pm *PreviewManager) Stop() PreviewQRState {
	pm.startMu.Lock()
	defer pm.startMu.Unlock()
	return pm.stopUnlocked()
}

func (pm *PreviewManager) stopUnlocked() PreviewQRState {
	pm.mu.Lock()
	pm.sessionSeq++
	if pm.hotSyncTimer != nil {
		pm.hotSyncTimer.Stop()
		pm.hotSyncTimer = nil
	}
	if pm.cancel != nil {
		pm.cancel()
		pm.cancel = nil
	}
	proc := pm.proc
	pm.proc = nil
	job := pm.sessionJob
	pm.sessionJob = nil
	doneCh := pm.sessionDone
	pm.sessionDone = nil
	lf := pm.logFile
	pm.logFile = nil

	pm.state.Running = false
	pm.state.Phase = "idle"
	pm.state.Mode = "idle"
	pm.state.PID = 0
	pm.state.LastError = ""
	pm.state.Note = "Phone preview stopped cleanly."
	pm.appendLogLocked("[press2app] Stopped live preview session (0 MB Node RAM).")
	snap := pm.snapshotLocked()
	pm.mu.Unlock()

	// Terminate child process AND close dedicated Job Object so Windows kills the entire process tree atomically.
	if proc != nil {
		_ = proc.Terminate()
	}
	if job != nil {
		_ = job.Close()
	}
	if doneCh != nil {
		select {
		case <-doneCh:
		case <-time.After(5 * time.Second):
		}
	}
	if lf != nil {
		_ = lf.Close()
	}
	return snap
}

// ScheduleHotSync triggers a debounced incremental sync of app.json + screens into preview-cache
// when the user edits a project whose preview session is actively running.
func (pm *PreviewManager) ScheduleHotSync(slug string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if !pm.state.Running || pm.state.Slug != slug || pm.exporter == nil {
		return
	}
	if pm.state.Phase != "running" && pm.state.Phase != "starting_metro" {
		return
	}
	if pm.hotSyncTimer != nil {
		pm.hotSyncTimer.Stop()
	}
	seq := pm.sessionSeq
	previewDir := pm.state.PreviewDir
	pm.hotSyncTimer = time.AfterFunc(320*time.Millisecond, func() {
		pm.mu.Lock()
		if pm.sessionSeq != seq || !pm.state.Running || pm.state.Slug != slug {
			pm.mu.Unlock()
			return
		}
		exp := pm.exporter
		pm.mu.Unlock()

		if err := exp(slug, previewDir, true); err != nil {
			pm.appendLog(seq, fmt.Sprintf("[press2app] Hot-sync warning: %v", err))
			return
		}
		pm.mu.Lock()
		if pm.sessionSeq == seq && pm.state.Running {
			pm.state.HotSyncedAt = time.Now().UTC().Format(time.RFC3339)
			pm.appendLogLocked(fmt.Sprintf("[press2app] Hot-synced visual edits for %q to live Expo preview.", slug))
		}
		pm.mu.Unlock()
	})
}

func (pm *PreviewManager) runSession(ctx context.Context, seq uint64, slug, previewDir, metroCacheDir, lanIP string, port int, cleanCache bool, doneCh chan struct{}) {
	defer close(doneCh)
	// 1. Clean Metro caches without deleting node_modules if requested.
	if cleanCache {
		for _, p := range []string{
			filepath.Join(previewDir, ".metro-cache"),
			filepath.Join(previewDir, ".expo"),
			metroCacheDir,
		} {
			_ = os.RemoveAll(p)
		}
		_ = os.MkdirAll(metroCacheDir, 0o700)
		pm.appendLog(seq, "[press2app] Cleared Metro &.expo caches (preserved node_modules).")
	}

	// 2. Export incremental preview project before computing package.json SHA-256 stamp.
	if pm.exporter != nil {
		if err := pm.exporter(slug, previewDir, false); err != nil {
			pm.failSession(seq, fmt.Sprintf("Failed to export preview workspace: %v", err))
			return
		}
	} else {
		_ = os.MkdirAll(previewDir, 0o755)
	}
	if ctx.Err() != nil {
		return
	}

	newPkgHash := hashFileSHA256(filepath.Join(previewDir, "package.json"))
	nodeModulesDir := filepath.Join(previewDir, "node_modules")
	stampPath := filepath.Join(nodeModulesDir, ".press2app-pkg.sha256")
	expoPkgPath := filepath.Join(nodeModulesDir, "expo", "package.json")
	savedStampBytes, stampErr := os.ReadFile(stampPath)
	_, expoErr := os.Stat(expoPkgPath)
	needInstall := stampErr != nil || expoErr != nil || newPkgHash == "" || strings.TrimSpace(string(savedStampBytes)) != newPkgHash

	pm.mu.Lock()
	skipInstall := pm.skipInstall
	cmdBuilder := pm.cmdBuilder
	pm.mu.Unlock()

	// Create dedicated Windows Job Object for this preview session so Stop() kills every descendant process.
	sessionJob, err := NewJob()
	if err != nil {
		pm.failSession(seq, fmt.Sprintf("Failed to create Windows Job Object: %v", err))
		return
	}
	// Always close sessionJob (and release the run's logFile if still attached) when runSession exits.
	defer func() {
		var lfToClose *os.File
		pm.mu.Lock()
		if pm.sessionJob == sessionJob {
			pm.sessionJob = nil
		}
		if pm.sessionSeq == seq && pm.logFile != nil {
			lfToClose = pm.logFile
			pm.logFile = nil
		}
		pm.mu.Unlock()
		_ = sessionJob.Close()
		if lfToClose != nil {
			_ = lfToClose.Close()
		}
	}()
	pm.mu.Lock()
	if pm.sessionSeq != seq || ctx.Err() != nil {
		pm.mu.Unlock()
		return
	}
	pm.sessionJob = sessionJob
	pm.mu.Unlock()

	env := buildPreviewEnv(pm.paths.MetroCacheDir, metroCacheDir, lanIP)

	// 3. Install dependencies incrementally only if missing or package.json changed.
	if needInstall && !skipInstall {
		pm.setPhase(seq, "installing", "Installing Expo dependencies into reusable preview cache (one-time per dependency change)...")
		pm.appendLog(seq, "[press2app] Running npm install --no-audit --no-fund --prefer-offline...")
		if err := pm.runChildWait(ctx, seq, sessionJob, buildNPMInstallSpec(previewDir, env)); err != nil {
			if ctx.Err() != nil {
				return
			}
			pm.failSession(seq, fmt.Sprintf("npm install failed: %v", err))
			return
		}
		// Write install completion stamp ONLY after npm install exits 0 so partial/cancelled installs always self-heal.
		if newPkgHash != "" {
			_ = os.MkdirAll(nodeModulesDir, 0o755)
			_ = os.WriteFile(stampPath, []byte(newPkgHash+"\n"), 0o600)
		}
	} else if !skipInstall {
		pm.appendLog(seq, "[press2app] Reusing existing node_modules (package.json unchanged).")
	}

	if ctx.Err() != nil {
		return
	}

	// 4. Spawn Expo Metro bundler inside the Windows Job Object.
	pm.setPhase(seq, "starting_metro", fmt.Sprintf("Starting Expo Go Metro bundler on %s:%d...", lanIP, port))
	var spec ProcessSpec
	if cmdBuilder != nil {
		spec = cmdBuilder(previewDir, metroCacheDir, port, cleanCache, env)
	} else {
		spec = buildExpoStartSpec(previewDir, port, cleanCache, env)
	}

	rPipe, wPipe, err := os.Pipe()
	if err != nil {
		pm.failSession(seq, fmt.Sprintf("Failed to create preview log pipe: %v", err))
		return
	}
	spec.Stdout = wPipe
	spec.Stderr = wPipe

	mp, err := sessionJob.StartProcess(spec)
	_ = wPipe.Close()
	if err != nil {
		_ = rPipe.Close()
		pm.failSession(seq, fmt.Sprintf("Failed to start Expo Metro process: %v", err))
		return
	}

	pm.mu.Lock()
	if pm.sessionSeq != seq || ctx.Err() != nil {
		pm.mu.Unlock()
		_ = rPipe.Close()
		_ = mp.Terminate()
		_ = sessionJob.Close()
		return
	}
	pm.proc = mp
	pm.state.PID = mp.PID()
	pm.appendLogLocked(fmt.Sprintf("[press2app] Metro preview process started (PID %d, Job Object protected).", mp.PID()))
	pm.mu.Unlock()

	// Stream and parse stdout/stderr concurrently.
	streamDone := make(chan struct{})
	go func() {
		defer close(streamDone)
		defer rPipe.Close()
		pm.consumeStream(seq, rPipe)
	}()

	// Wait for process exit or context cancellation; bound stream drain so inherited descendants cannot hang.
	var waitErr error
	select {
	case <-ctx.Done():
		_ = mp.Terminate()
		drainStreamWithTimeout(streamDone, rPipe, 2*time.Second)
		return
	case waitErr = <-mp.WaitCh():
		drainStreamWithTimeout(streamDone, rPipe, 2*time.Second)
	}

	if ctx.Err() != nil {
		return
	}

	pm.mu.Lock()
	defer pm.mu.Unlock()
	if pm.sessionSeq != seq {
		return
	}
	pm.proc = nil
	pm.state.PID = 0
	pm.state.Running = false
	if waitErr != nil {
		errMsg := ipc.RedactString(waitErr.Error())
		pm.state.Phase = "error"
		pm.state.Mode = "error"
		pm.state.LastError = fmt.Sprintf("Phone preview stopped unexpectedly: %s", errMsg)
		pm.state.Note = "Preview stopped with an error. Check the technical logs below or try restarting."
		pm.appendLogLocked("[press2app] " + pm.state.LastError)
	} else {
		pm.state.Phase = "idle"
		pm.state.Mode = "idle"
		pm.state.Note = "Phone preview ended cleanly."
	}
}

func (pm *PreviewManager) runChildWait(ctx context.Context, seq uint64, job *Job, spec ProcessSpec) error {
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
	pm.mu.Lock()
	if pm.sessionSeq == seq {
		pm.proc = mp
		pm.state.PID = mp.PID()
	}
	pm.mu.Unlock()

	done := make(chan struct{})
	go func() {
		defer close(done)
		defer rPipe.Close()
		pm.consumeStream(seq, rPipe)
	}()

	var waitErr error
	select {
	case <-ctx.Done():
		_ = mp.Terminate()
		drainStreamWithTimeout(done, rPipe, 2*time.Second)
		return ctx.Err()
	case waitErr = <-mp.WaitCh():
		drainStreamWithTimeout(done, rPipe, 2*time.Second)
	}
	return waitErr
}

func drainStreamWithTimeout(done <-chan struct{}, rPipe *os.File, timeout time.Duration) {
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

func (pm *PreviewManager) consumeStream(seq uint64, r io.Reader) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 16*1024), 512*1024)
	for scanner.Scan() {
		raw := scanner.Text()
		clean := strings.TrimRight(stripANSI(raw), "\r\n")
		if strings.TrimSpace(clean) == "" {
			continue
		}
		safe := ipc.RedactString(clean)
		pm.handleLogLine(seq, safe)
	}
}

func (pm *PreviewManager) handleLogLine(seq uint64, line string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if pm.sessionSeq != seq {
		return
	}
	pm.appendLogLocked(line)

	if match := expURLRe.FindString(line); match != "" {
		pm.state.ExpoURL = match
		pm.state.Phase = "running"
		pm.state.Mode = "running"
		pm.state.Note = fmt.Sprintf("Live on Wi-Fi! Scan the QR code with Expo Go on your iPhone or Android (%s).", match)
		return
	}
	lower := strings.ToLower(line)
	if pm.state.Phase == "starting_metro" &&
		(strings.Contains(lower, "metro waiting on") || strings.Contains(lower, "waiting on http://") || strings.Contains(lower, "logs for your project will appear")) {
		pm.state.Phase = "running"
		pm.state.Mode = "running"
		pm.state.Note = fmt.Sprintf("Live on Wi-Fi! Scan the QR code with Expo Go on your iPhone or Android (%s).", pm.state.ExpoURL)
	}
}

func (pm *PreviewManager) setPhase(seq uint64, phase, note string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if pm.sessionSeq != seq {
		return
	}
	pm.state.Phase = phase
	pm.state.Mode = phase
	pm.state.Note = note
}

func (pm *PreviewManager) failSession(seq uint64, msg string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if pm.sessionSeq != seq {
		return
	}
	safeMsg := ipc.RedactString(msg)
	pm.state.Running = false
	pm.state.Phase = "error"
	pm.state.Mode = "error"
	pm.state.LastError = safeMsg
	pm.state.Note = "Preview encountered an error. Inspect the log tail or click 1-Click Fix Error with AI."
	pm.appendLogLocked("[press2app] ERROR: " + safeMsg)
}

func (pm *PreviewManager) appendLog(seq uint64, line string) {
	pm.mu.Lock()
	defer pm.mu.Unlock()
	if pm.sessionSeq != seq {
		return
	}
	pm.appendLogLocked(line)
}

func (pm *PreviewManager) appendLogLocked(line string) {
	safe := ipc.RedactString(stripANSI(line))
	pm.logRing = append(pm.logRing, safe)
	if len(pm.logRing) > previewLogRingCap {
		pm.logRing = pm.logRing[len(pm.logRing)-previewLogRingCap:]
	}
	if pm.logFile != nil {
		_, _ = fmt.Fprintln(pm.logFile, safe)
	}
}

func (pm *PreviewManager) snapshotLocked() PreviewQRState {
	out := pm.state
	n := len(pm.logRing)
	if n > previewLogTailMax {
		out.Logs = append([]string(nil), pm.logRing[n-previewLogTailMax:]...)
	} else {
		out.Logs = append([]string(nil), pm.logRing...)
	}
	return out
}

func stripANSI(s string) string {
	return ansiEscapeRe.ReplaceAllString(s, "")
}

func hashFileSHA256(path string) string {
	b, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func findFreePort(start, end int) int {
	for p := start; p <= end; p++ {
		ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", p))
		if err == nil {
			_ = ln.Close()
			return p
		}
	}
	return start
}

func detectNodeRuntime() (bool, string) {
	nodePath, err := exec.LookPath("node")
	if err != nil {
		return false, ""
	}
	if _, npmErr := exec.LookPath("npm"); npmErr != nil {
		return false, ""
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	out, err := exec.CommandContext(ctx, nodePath, "--version").Output()
	if err != nil {
		return true, ""
	}
	return true, strings.TrimSpace(string(out))
}

func buildPreviewEnv(expoCacheDir, metroCacheDir, lanIP string) []string {
	// Never set CI=1 or CI=true for live interactive Metro QR previews — CI mode disables
	// Metro file watching and breaks Hot-Sync Fast Refresh on connected phones.
	overrides := map[string]string{
		"NODE_OPTIONS":               "--max-old-space-size=1024",
		"EXPO_NO_TELEMETRY":          "1",
		"EXPO_CACHE_DIR":             expoCacheDir,
		"METRO_CACHE_DIR":            metroCacheDir,
		"BROWSER":                    "none",
		"FORCE_COLOR":                "0",
		"NO_COLOR":                   "1",
		"NPM_CONFIG_FUND":            "false",
		"NPM_CONFIG_AUDIT":           "false",
		"NPM_CONFIG_UPDATE_NOTIFIER": "false",
	}
	if strings.TrimSpace(lanIP) != "" && lanIP != "127.0.0.1" {
		overrides["REACT_NATIVE_PACKAGER_HOSTNAME"] = strings.TrimSpace(lanIP)
	}
	seen := map[string]bool{}
	var env []string
	for _, kv := range os.Environ() {
		idx := strings.IndexByte(kv, '=')
		if idx <= 0 {
			continue
		}
		k := strings.ToUpper(kv[:idx])
		if k == "CI" {
			continue
		}
		if val, ok := overrides[k]; ok {
			env = append(env, k+"="+val)
			seen[k] = true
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

func cmdExePath() string {
	if cs := os.Getenv("COMSPEC"); cs != "" {
		return cs
	}
	return `C:\Windows\System32\cmd.exe`
}

func buildNPMInstallSpec(previewDir string, env []string) ProcessSpec {
	return ProcessSpec{
		ExePath: cmdExePath(),
		Args:    []string{"/d", "/s", "/c", "npm.cmd install --no-audit --no-fund --prefer-offline"},
		Dir:     previewDir,
		Env:     env,
	}
}

func buildExpoStartSpec(previewDir string, port int, cleanCache bool, env []string) ProcessSpec {
	cmd := fmt.Sprintf("npx.cmd --yes expo start --lan --port %d", port)
	if cleanCache {
		cmd += " --clear"
	}
	return ProcessSpec{
		ExePath: cmdExePath(),
		Args:    []string{"/d", "/s", "/c", cmd},
		Dir:     previewDir,
		Env:     env,
	}
}

// IsVirtualInterfaceName reports whether a network adapter name belongs to a local hypervisor,
// container, or VPN tunnel (WSL2, Hyper-V, Docker, VirtualBox, VMware, Tailscale, WireGuard, etc.)
// that physical phones on the Wi-Fi LAN cannot reach.
func IsVirtualInterfaceName(name string) bool {
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return false
	}
	virtualTokens := []string{
		"vethernet",
		"wsl",
		"hyper-v",
		"docker",
		"virtualbox",
		"vbox",
		"vmware",
		"tailscale",
		"zerotier",
		"wireguard",
		"wg",
		"loopback",
		"pseudo",
		"bluetooth",
		"hamachi",
		"nordlynx",
		"radmin",
		"npcap",
		"isatap",
		"teredo",
		"default switch",
	}
	for _, tok := range virtualTokens {
		if strings.Contains(lower, tok) {
			return true
		}
	}
	return false
}

// DetectLANIP returns the best physical Wi-Fi/Ethernet private IPv4 address for local Expo Go QR testing.
// It prefers the OS default-route outbound IP (zero packets sent via UDP Dial) and filters virtual
// WSL2/Hyper-V/Docker/VPN adapters so phones on the local LAN can actually connect.
func DetectLANIP() string {
	// 1. Ask the OS routing table which local IPv4 address routes outbound traffic (no packet is transmitted).
	if conn, err := net.Dial("udp4", "1.1.1.1:80"); err == nil {
		localAddr, ok := conn.LocalAddr().(*net.UDPAddr)
		_ = conn.Close()
		if ok && localAddr != nil && localAddr.IP != nil {
			if v4 := localAddr.IP.To4(); v4 != nil && !v4.IsLoopback() && v4.IsPrivate() {
				// Confirm the chosen IP does not belong to a known virtual/VPN interface.
				if !ipBelongsToVirtualInterface(v4) {
					return v4.String()
				}
			}
		}
	}

	// 2. Fallback: scan active non-virtual interfaces, preferring 192.168.x.x / 10.x.x.x before 172.16-31.x.x.
	ifaces, err := net.Interfaces()
	if err != nil {
		return "127.0.0.1"
	}
	var secondaryCandidate string
	for _, iface := range ifaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if IsVirtualInterfaceName(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip == nil || ip.IsLoopback() {
				continue
			}
			v4 := ip.To4()
			if v4 == nil || !v4.IsPrivate() {
				continue
			}
			// Prefer standard home/office LAN ranges (192.168.* or 10.*) over 172.16-31.* (often virtual switches).
			if v4[0] == 192 && v4[1] == 168 || v4[0] == 10 {
				return v4.String()
			}
			if secondaryCandidate == "" {
				secondaryCandidate = v4.String()
			}
		}
	}
	if secondaryCandidate != "" {
		return secondaryCandidate
	}
	return "127.0.0.1"
}

func ipBelongsToVirtualInterface(target net.IP) bool {
	ifaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, iface := range ifaces {
		if !IsVirtualInterfaceName(iface.Name) {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, a := range addrs {
			var ip net.IP
			switch v := a.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}
			if ip != nil && ip.Equal(target) {
				return true
			}
		}
	}
	return false
}
