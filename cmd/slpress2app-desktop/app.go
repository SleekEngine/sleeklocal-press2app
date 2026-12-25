//go:build windows

// Package main implements slpress2app-desktop.exe — an ultra-light Wails v2 thin-client Studio window.
// CRITICAL INVARIANT: cmd/slpress2app-desktop MUST NEVER import modernc.org/sqlite or internal/state.
// Every action talks exclusively to slpress2appd over its verified Windows Named Pipe.
package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/supervisor"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"golang.org/x/sys/windows"
)

var Version = "0.1.0"

// UIResult is the uniform JSON envelope returned to the React frontend.
type UIResult struct {
	OK    bool          `json:"ok"`
	Data  any           `json:"data,omitempty"`
	Error *ipc.APIError `json:"error,omitempty"`
}

func okResult(data any) UIResult   { return UIResult{OK: true, Data: data} }
func errResult(err error) UIResult { return UIResult{OK: false, Error: ipc.AsAPIError(err)} }

// App is the Wails v2 thin-client controller bound to the WebView2 UI.
type App struct {
	ctx                   context.Context
	homeRes               config.HomeResolution
	paths                 config.Paths
	startedAt             time.Time
	benchReadyFile        string
	initialView           string
	initialTheme          string
	stagedMu              sync.Mutex
	lastVerifiedStagePath string
}

func NewApp(homeRes config.HomeResolution, paths config.Paths, startedAt time.Time, benchReadyFile, initialView, initialTheme string) *App {
	return &App{
		homeRes:        homeRes,
		paths:          paths,
		startedAt:      startedAt,
		benchReadyFile: benchReadyFile,
		initialView:    strings.TrimSpace(initialView),
		initialTheme:   strings.TrimSpace(initialTheme),
	}
}

func (a *App) isDarkTheme() bool {
	return strings.EqualFold(strings.TrimSpace(a.initialTheme), "dark")
}

func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
	go func() {
		time.Sleep(150 * time.Millisecond)
		ApplyWindowAppIcon("SleekLocal Press2App")
		ApplyFramelessWindowPolish("SleekLocal Press2App")
		SyncWindowThemeChrome("SleekLocal Press2App", a.isDarkTheme())
	}()
}

func (a *App) domReady(ctx context.Context) {
	ApplyFramelessWindowPolish("SleekLocal Press2App")
	SyncWindowThemeChrome("SleekLocal Press2App", a.isDarkTheme())
	go func() {
		time.Sleep(1800 * time.Millisecond)
		debug.FreeOSMemory()
	}()
}

func (a *App) shutdown(ctx context.Context) {
	// Ensure any active on-demand Expo QR preview process tree terminates cleanly on window close (0 MB Node RAM).
	var st struct {
		Running bool `json:"running"`
	}
	if err := a.callRPC(1500*time.Millisecond, ipc.OpPreviewQRStatus, nil, &st); err == nil && st.Running {
		var stopped any
		_ = a.callRPC(3*time.Second, ipc.OpPreviewQRStop, nil, &stopped)
	}
}

// SignalBenchViewReady writes benchReadyFile once the frontend has completed initial view hydration.
func (a *App) SignalBenchViewReady(view string) UIResult {
	if a.benchReadyFile != "" {
		payload := map[string]any{
			"pid":          os.Getpid(),
			"view":         view,
			"dom_ready_ms": time.Since(a.startedAt).Milliseconds(),
			"memory_mb":    supervisor.DesktopAndWebViewMemoryMB(),
			"webview_dir":  a.paths.WebViewDir,
			"ready_at":     time.Now().UTC().Format(time.RFC3339Nano),
		}
		if b, err := json.MarshalIndent(payload, "", " "); err == nil {
			_ = os.WriteFile(a.benchReadyFile, b, 0o600)
		}
	}
	return okResult(map[string]any{"signaled": true})
}

func findSiblingBinary(name string) string {
	if self, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(self), name)
		if fi, statErr := os.Stat(candidate); statErr == nil && !fi.IsDir() {
			return candidate
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return ""
}

var ensureDaemonMu sync.Mutex

func ensureDaemonRunning(workDir string) error {
	ensureDaemonMu.Lock()
	defer ensureDaemonMu.Unlock()

	if ipc.NamedPipeExists(ipc.DefaultPipeName) {
		var st ipc.DaemonStatusInfo
		ctx, cancel := context.WithTimeout(context.Background(), 1500*time.Millisecond)
		_, err := ipc.CallPipe(ctx, ipc.ClientOptions{
			PipeName:           ipc.DefaultPipeName,
			ExpectedServerPath: findSiblingBinary("slpress2appd.exe"),
			DialTimeout:        1200 * time.Millisecond,
		}, ipc.OpDaemonStatus, nil, &st)
		cancel()
		if err == nil && st.Running {
			return nil
		}
		if ipc.NamedPipeExists(ipc.DefaultPipeName) {
			return nil
		}
	}

	daemonExe := findSiblingBinary("slpress2appd.exe")
	if daemonExe == "" {
		return ipc.NewError(ipc.CodeRuntimeMissing, "A required Press2App background program file is missing.", "Keep all Press2App program files in the same folder or reinstall Press2App.", false)
	}
	cmd := exec.Command(daemonExe, "serve", "--tray")
	cmd.Dir = workDir
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW,
		HideWindow:    true,
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()

	var st ipc.DaemonStatusInfo
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		ctx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
		_, err := ipc.CallPipe(ctx, ipc.ClientOptions{
			PipeName:           ipc.DefaultPipeName,
			ExpectedServerPath: daemonExe,
			DialTimeout:        400 * time.Millisecond,
		}, ipc.OpDaemonStatus, nil, &st)
		cancel()
		if err == nil && st.Running {
			return nil
		}
		time.Sleep(120 * time.Millisecond)
	}
	return ipc.NewError(ipc.CodeDaemonUnreachable, "Press2App background helper did not start in time.", "Close and reopen SleekLocal Press2App.", true)
}

func (a *App) pipeOpts() ipc.ClientOptions {
	return ipc.ClientOptions{
		PipeName:           ipc.DefaultPipeName,
		ExpectedServerPath: findSiblingBinary("slpress2appd.exe"),
		DialTimeout:        3 * time.Second,
	}
}

func (a *App) callRPC(timeout time.Duration, op string, params any, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err := ipc.CallPipe(ctx, a.pipeOpts(), op, params, out)
	if err == nil {
		return nil
	}
	apiErr := ipc.AsAPIError(err)
	if apiErr.Code != ipc.CodeDaemonUnreachable || ipc.NamedPipeExists(ipc.DefaultPipeName) {
		return err
	}
	if startErr := ensureDaemonRunning(a.paths.Home); startErr != nil {
		return startErr
	}
	ctx2, cancel2 := context.WithTimeout(context.Background(), timeout)
	defer cancel2()
	_, err = ipc.CallPipe(ctx2, a.pipeOpts(), op, params, out)
	return err
}

// --- Window Controls ---

func (a *App) WindowMinimize() {
	if a.ctx != nil {
		runtime.WindowMinimise(a.ctx)
	}
}

func (a *App) WindowToggleMaximize() bool {
	if a.ctx == nil {
		return false
	}
	runtime.WindowToggleMaximise(a.ctx)
	return runtime.WindowIsMaximised(a.ctx)
}

func (a *App) WindowClose() {
	if a.ctx != nil {
		runtime.Quit(a.ctx)
	}
}

// --- App Info & Theme ---

func (a *App) GetAppInfo() UIResult {
	wvVer, _ := DetectWebView2Version()
	return okResult(map[string]any{
		"version":          Version,
		"home":             a.paths.Home,
		"home_source":      a.homeRes.Source,
		"webview_data_dir": a.paths.WebViewDir,
		"webview2_version": wvVer,
		"startup_ms":       time.Since(a.startedAt).Milliseconds(),
		"pid":              os.Getpid(),
		"initial_view":     a.initialView,
		"theme":            a.initialTheme,
		"memory_mb":        supervisor.DesktopAndWebViewMemoryMB(),
	})
}

func (a *App) GetDaemonStatus() UIResult {
	var st ipc.DaemonStatusInfo
	if err := a.callRPC(5*time.Second, ipc.OpDaemonStatus, nil, &st); err != nil {
		return errResult(err)
	}
	return okResult(st)
}

func (a *App) SetTheme(theme string) UIResult {
	norm, ok := config.NormalizeTheme(theme)
	if !ok {
		return errResult(ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported theme %q.", theme), "", false))
	}
	var res ipc.ConfigThemeResult
	if err := a.callRPC(5*time.Second, ipc.OpConfigThemeSet, ipc.ConfigThemeParams{Theme: norm}, &res); err != nil {
		return errResult(err)
	}
	a.initialTheme = res.Theme
	if res.Theme == "dark" || res.Theme == "light" {
		SyncWindowThemeChrome("SleekLocal Press2App", res.Theme == "dark")
	}
	return okResult(res)
}

func (a *App) ListCustomDevices() UIResult {
	var res []ipc.CustomDevice
	if err := a.callRPC(5*time.Second, ipc.OpConfigCustomDevicesList, nil, &res); err != nil {
		return errResult(err)
	}
	if res == nil {
		res = []ipc.CustomDevice{}
	}
	return okResult(res)
}

func (a *App) SaveCustomDevices(devices []ipc.CustomDevice) UIResult {
	var res []ipc.CustomDevice
	if err := a.callRPC(8*time.Second, ipc.OpConfigCustomDevicesSave, ipc.CustomDevicesSaveParams{Devices: devices}, &res); err != nil {
		return errResult(err)
	}
	if res == nil {
		res = []ipc.CustomDevice{}
	}
	return okResult(res)
}

func (a *App) SyncNativeTitlebar(pref, resolved string) UIResult {
	if a.ctx == nil {
		return okResult(map[string]any{"synced": false})
	}
	isDark := strings.ToLower(strings.TrimSpace(resolved)) == "dark"
	if isDark {
		runtime.WindowSetDarkTheme(a.ctx)
		runtime.WindowSetBackgroundColour(a.ctx, 8, 9, 12, 255)
	} else {
		runtime.WindowSetLightTheme(a.ctx)
		runtime.WindowSetBackgroundColour(a.ctx, 242, 244, 248, 255)
	}
	SyncWindowThemeChrome("SleekLocal Press2App", isDark)
	return okResult(map[string]any{"synced": true})
}

func (a *App) OpenFolder(path string) UIResult {
	opened, err := OpenLocalFolder(path)
	if err != nil {
		return errResult(err)
	}
	return okResult(map[string]any{"opened": opened})
}

func (a *App) OpenURL(rawURL string) UIResult {
	if err := OpenExternalTarget(rawURL); err != nil {
		return errResult(err)
	}
	return okResult(map[string]any{"opened": rawURL})
}

// --- Catalog, WordPress Bridge & Local SleekLocal Press Discovery ---

func (a *App) GetStarterCatalog() UIResult {
	var res any
	if err := a.callRPC(5*time.Second, ipc.OpStarterList, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) DiscoverLocalPressSites() UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpLocalPressSites, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) DiagnoseWordPress(url string) UIResult {
	var res any
	if err := a.callRPC(20*time.Second, ipc.OpWPDiagnose, ipc.WPURLParams{URL: url}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) FetchPreviewData(url string) UIResult {
	var res any
	if err := a.callRPC(20*time.Second, ipc.OpWPFetchPreview, ipc.WPURLParams{URL: url}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

// --- App CRUD, Snapshots, Locks & Export ---

func (a *App) ListApps() UIResult {
	var res []ipc.AppSummary
	if err := a.callRPC(10*time.Second, ipc.OpAppList, nil, &res); err != nil {
		return errResult(err)
	}
	if res == nil {
		res = []ipc.AppSummary{}
	}
	return okResult(res)
}

func (a *App) GetApp(slug string) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpAppGet, ipc.AppSlugParams{Slug: slug}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) CreateApp(p ipc.AppCreateParams) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAppCreate, p, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) SaveApp(payload map[string]any) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAppSave, payload, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) DeleteApp(slug string) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAppDelete, ipc.AppSlugParams{Slug: slug}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) CloneApp(sourceSlug, targetName string) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAppClone, ipc.AppCloneParams{SourceSlug: sourceSlug, TargetName: targetName}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) UpdateAppMeta(p ipc.AppMetaUpdateParams) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpAppMetaUpdate, p, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) SetAppLock(slug string, locked bool) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpAppLock, ipc.AppLockParams{Slug: slug, Locked: locked}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) SetScreenLock(slug, screenID string, locked bool) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpScreenLock, ipc.ScreenLockParams{Slug: slug, ScreenID: screenID, Locked: locked}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ListSnapshots(slug string) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpSnapshotList, ipc.AppSlugParams{Slug: slug}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) CreateSnapshot(slug, label string) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpSnapshotCreate, ipc.SnapshotCreateParams{Slug: slug, Label: label}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) RestoreSnapshot(slug, snapshotID string) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpSnapshotRestore, ipc.SnapshotRestoreParams{Slug: slug, SnapshotID: snapshotID}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ExportExpoProject(p ipc.ExportExpoParams) UIResult {
	var res any
	if err := a.callRPC(30*time.Second, ipc.OpExportExpo, p, &res); err != nil {
		return errResult(err)
	}
	go func() {
		debug.FreeOSMemory()
	}()
	return okResult(res)
}

func (a *App) GenerateBridgeZip(outputPath string) UIResult {
	var res any
	if err := a.callRPC(20*time.Second, ipc.OpBridgeGenerate, ipc.BridgeGenerateParams{OutputPath: outputPath}, &res); err != nil {
		return errResult(err)
	}
	go func() {
		debug.FreeOSMemory()
	}()
	return okResult(res)
}

func (a *App) InstallBridgeToLocalPress(pressSlug string) UIResult {
	var res any
	if err := a.callRPC(20*time.Second, ipc.OpBridgeInstallLocal, ipc.BridgeInstallLocalParams{PressSlug: pressSlug}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) CheckAppCompliance(slug, exportDir string) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAppComplianceCheck, ipc.ComplianceCheckParams{Slug: slug, ExportDir: exportDir}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

// --- Encrypted DPAPI BYOK Vault & On-Demand QR Preview ---

func (a *App) GetSecretStatus() UIResult {
	var res ipc.SecretStatusResult
	if err := a.callRPC(5*time.Second, ipc.OpSecretStatus, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) SetSecret(provider, value string) UIResult {
	var res ipc.SecretStatusResult
	if err := a.callRPC(10*time.Second, ipc.OpSecretSet, ipc.SecretSetParams{Provider: provider, Value: value}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) DeleteSecret(provider string) UIResult {
	var res ipc.SecretStatusResult
	if err := a.callRPC(10*time.Second, ipc.OpSecretDelete, ipc.SecretDeleteParams{Provider: provider}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) GetPreviewQRStatus() UIResult {
	var res any
	if err := a.callRPC(5*time.Second, ipc.OpPreviewQRStatus, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) StartPreviewQR(slug string) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpPreviewQRStart, ipc.PreviewQRStartParams{Slug: slug}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) StopPreviewQR() UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpPreviewQRStop, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

// --- GitHub Releases Updater (0-SQLite Thin-Client via Daemon IPC) ---

func (a *App) CheckForUpdates(force bool) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpUpdateCheck, ipc.UpdateCheckParams{Force: force}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) GetUpdateChannel() UIResult {
	var cfg config.GlobalConfig
	if err := a.callRPC(5*time.Second, ipc.OpConfigGet, nil, &cfg); err != nil {
		return errResult(err)
	}
	ch, ok := config.NormalizeUpdateChannel(cfg.UpdateChannel)
	if !ok {
		ch = "stable"
	}
	return okResult(ipc.UpdateChannelResult{Channel: ch})
}

func (a *App) SetUpdateChannel(channel string) UIResult {
	var res ipc.UpdateChannelResult
	if err := a.callRPC(5*time.Second, ipc.OpUpdateChannelSet, ipc.UpdateChannelSetParams{Channel: channel}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func isWithinDir(baseDir, candidate string) bool {
	absBase, err1 := filepath.Abs(baseDir)
	absCand, err2 := filepath.Abs(candidate)
	if err1 != nil || err2 != nil {
		return false
	}
	rel, err := filepath.Rel(filepath.Clean(absBase), filepath.Clean(absCand))
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return false
	}
	return true
}

func (a *App) validateStagedInstallerPath(stagedPath string) (string, error) {
	trimmed := strings.TrimSpace(stagedPath)
	if trimmed == "" || strings.ContainsAny(trimmed, "\r\n\x00") {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Staged installer path is empty.", "Download and verify an update first.", false)
	}
	cleanPath := filepath.Clean(trimmed)
	a.stagedMu.Lock()
	expected := a.lastVerifiedStagePath
	a.stagedMu.Unlock()
	if expected == "" || !strings.EqualFold(filepath.Clean(expected), cleanPath) {
		return "", ipc.NewError(ipc.CodeSignatureInvalid, "Please download and verify this update before installing it.", "Click Download & Verify Update first.", false)
	}
	updatesDir := filepath.Join(a.paths.TmpDir, "updates")
	if !isWithinDir(a.paths.TmpDownloads, cleanPath) && !isWithinDir(updatesDir, cleanPath) {
		return "", ipc.NewError(ipc.CodeSignatureInvalid, "Update file could not be verified safely.", "", false)
	}
	if !strings.HasSuffix(strings.ToLower(cleanPath), ".exe") {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Only verified .exe installers can be launched.", "", false)
	}
	resolved, err := filepath.EvalSymlinks(cleanPath)
	if err != nil {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "The verified update installer could not be found. Please download it again.", "", false)
	}
	resolvedDownloads := a.paths.TmpDownloads
	if rd, rErr := filepath.EvalSymlinks(a.paths.TmpDownloads); rErr == nil {
		resolvedDownloads = rd
	}
	resolvedUpdates := updatesDir
	if ru, rErr := filepath.EvalSymlinks(updatesDir); rErr == nil {
		resolvedUpdates = ru
	}
	if !isWithinDir(resolvedDownloads, resolved) && !isWithinDir(resolvedUpdates, resolved) {
		return "", ipc.NewError(ipc.CodeSignatureInvalid, "Update file could not be verified safely.", "", false)
	}
	fi, err := os.Stat(resolved)
	if err != nil || fi.IsDir() {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "The verified update file must be a valid Windows installer.", "", false)
	}
	return resolved, nil
}

func (a *App) StageUpdate(releaseBaseURL, assetName string) UIResult {
	var res map[string]any
	if err := a.callRPC(120*time.Second, ipc.OpUpdateStage, ipc.UpdateStageParams{
		ReleaseBaseURL: releaseBaseURL,
		AssetName:      assetName,
	}, &res); err != nil {
		return errResult(err)
	}
	if sp, ok := res["staged_path"].(string); ok && strings.TrimSpace(sp) != "" {
		a.stagedMu.Lock()
		a.lastVerifiedStagePath = filepath.Clean(sp)
		a.stagedMu.Unlock()
	}
	return okResult(res)
}

func (a *App) LaunchStagedInstaller(stagedPath string) UIResult {
	resolved, err := a.validateStagedInstallerPath(stagedPath)
	if err != nil {
		return errResult(err)
	}
	cmd := exec.Command(resolved)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP,
	}
	if err := cmd.Start(); err != nil {
		return errResult(err)
	}
	if cmd.Process != nil {
		_ = cmd.Process.Release()
	}
	return okResult(map[string]any{"launched": resolved})
}

// --- Live Preview Restart, BYOK AI Engine, MCP Editors, Custom Icons & Store Screenshots ---

func (a *App) RestartPreviewQRClean(slug string) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpPreviewQRRestart, ipc.AppSlugParams{Slug: slug}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) DeleteSnapshot(slug, snapshotID string) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpSnapshotDelete, ipc.SnapshotDeleteParams{
		Slug:       slug,
		SnapshotID: snapshotID,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) RunAIChat(payload map[string]any) UIResult {
	var res any
	if err := a.callRPC(60*time.Second, ipc.OpAIChat, payload, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ApplyAIPlan(payload map[string]any) UIResult {
	var res any
	if err := a.callRPC(20*time.Second, ipc.OpAIApplyPlan, payload, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) CancelAIRequest(requestID string) UIResult {
	var res any
	if err := a.callRPC(5*time.Second, ipc.OpAICancel, ipc.AICancelParams{RequestID: requestID}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) FixErrorWithAI(payload map[string]any) UIResult {
	var res any
	if err := a.callRPC(55*time.Second, ipc.OpAIFixError, payload, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) TestAIConnection(provider, model string) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAITestConnection, map[string]any{
		"provider": provider,
		"model":    model,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) DiscoverOllamaModels() UIResult {
	var res any
	if err := a.callRPC(8*time.Second, ipc.OpAIOllamaModels, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) DiscoverAIModels(provider string) UIResult {
	var res any
	if err := a.callRPC(12*time.Second, ipc.OpAIModels, map[string]any{
		"provider": provider,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ListMCPEditors() UIResult {
	var res any
	if err := a.callRPC(8*time.Second, ipc.OpMCPEditorsList, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ConnectMCPEditor(editorID string) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpMCPEditorConnect, ipc.MCPEditorConnectParams{EditorID: editorID}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) GetPressDualStatus() UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpPressDualStatus, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) PickAndSetCustomIcon(slug string) UIResult {
	if a.ctx == nil {
		return errResult(ipc.NewError(ipc.CodeInternalError, "App window is still loading. Please try again in a moment.", "", false))
	}
	picked, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select App Icon (.png or .jpg — 1024×1024 recommended)",
		Filters: []runtime.FileFilter{
			{DisplayName: "App Icon Images (*.png, *.jpg, *.jpeg)", Pattern: "*.png;*.jpg;*.jpeg"},
		},
	})
	if err != nil {
		return errResult(err)
	}
	if strings.TrimSpace(picked) == "" {
		return okResult(map[string]any{"cancelled": true})
	}
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAppIconSet, ipc.AppIconSetParams{
		Slug:       slug,
		SourcePath: picked,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) GetCustomIcon(slug string) UIResult {
	var res any
	if err := a.callRPC(8*time.Second, ipc.OpAppIconGet, ipc.AppSlugParams{Slug: slug}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ClearCustomIcon(slug string) UIResult {
	var res any
	if err := a.callRPC(8*time.Second, ipc.OpAppIconClear, ipc.AppSlugParams{Slug: slug}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) PickKeystoreFile() UIResult {
	if a.ctx == nil {
		return errResult(ipc.NewError(ipc.CodeInternalError, "App window is still loading. Please try again in a moment.", "", false))
	}
	picked, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Select Android Release Signing Keystore (.jks or .keystore)",
		Filters: []runtime.FileFilter{
			{DisplayName: "Android Keystore Files (*.jks, *.keystore)", Pattern: "*.jks;*.keystore"},
		},
	})
	if err != nil {
		return errResult(err)
	}
	if strings.TrimSpace(picked) == "" {
		return okResult(map[string]any{"cancelled": true, "path": ""})
	}
	cleanPath, vErr := config.ValidateLocalFilePath(picked, ".jks", ".keystore")
	if vErr != nil {
		return errResult(vErr)
	}
	return okResult(map[string]any{"cancelled": false, "path": cleanPath})
}

func (a *App) PickAndImportProjectMedia(slug string) UIResult {
	if a.ctx == nil {
		return errResult(ipc.NewError(ipc.CodeInternalError, "App window is still loading. Please try again in a moment.", "", false))
	}
	picked, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Choose Photo (.png, .jpg, or .webp — under 4 MB)",
		Filters: []runtime.FileFilter{
			{DisplayName: "Images (*.png, *.jpg, *.jpeg, *.webp)", Pattern: "*.png;*.jpg;*.jpeg;*.webp"},
		},
	})
	if err != nil {
		return errResult(err)
	}
	if strings.TrimSpace(picked) == "" {
		return okResult(map[string]any{"cancelled": true})
	}
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAppMediaImport, ipc.AppMediaImportParams{
		Slug:       slug,
		SourcePath: picked,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ListProjectMedia(slug string) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpAppMediaList, ipc.AppSlugParams{Slug: slug}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) DeleteProjectMedia(slug, filename string) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpAppMediaDelete, ipc.AppMediaDeleteParams{
		Slug:     slug,
		Filename: filename,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) FetchWordPressMedia(wpURL string) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpWPMediaList, ipc.WPURLParams{URL: wpURL}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) DiscoverWordPressLegalPages(wpURL string) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpWPLegalDiscover, ipc.WPURLParams{URL: wpURL}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) FetchWordPressLegalPagePreview(wpURL, wpSlug string, pageID int) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpWPLegalPreview, ipc.WPLegalPreviewParams{
		URL:    wpURL,
		Slug:   wpSlug,
		PageID: pageID,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) CaptureAppScreenshot(slug, screenID, theme string) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAppScreenshot, ipc.AppScreenshotParams{
		Slug:     slug,
		ScreenID: screenID,
		Theme:    theme,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ExportStoreScreenshots(slug, theme string) UIResult {
	var res any
	if err := a.callRPC(30*time.Second, ipc.OpAppScreenshotPack, ipc.AppScreenshotPackParams{
		Slug:  slug,
		Theme: theme,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

// validateVSCodeFolder rejects cmd.exe metacharacters, UNC paths, and non-directories.
func validateVSCodeFolder(folderPath string) (string, error) {
	target := strings.TrimSpace(folderPath)
	if target == "" {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Export folder path is empty.", "Export the project first.", false)
	}
	if strings.ContainsAny(target, "&|<>%^\r\n\x00") {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Export folder path contains unsupported special characters.", "Use a standard folder path without &, |, <, >, %, or ^.", false)
	}
	if strings.HasPrefix(target, `\\`) || strings.HasPrefix(target, `//`) {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Network drive paths are not supported for Open in VS Code.", "Export to a local folder on this PC.", false)
	}
	absPath, err := filepath.Abs(target)
	if err != nil {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid folder path: %v", err), "", false)
	}
	cleaned := filepath.Clean(absPath)
	fi, err := os.Stat(cleaned)
	if err != nil || !fi.IsDir() {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Export folder %q does not exist.", cleaned), "Export the project first.", false)
	}
	return cleaned, nil
}

// resolveVSCodeExe locates Code.exe directly and NEVER returns a.cmd/.bat shim.
func resolveVSCodeExe(lookPath func(string) (string, error), stat func(string) (os.FileInfo, error)) (string, error) {
	candidates := []string{}
	if localApp := strings.TrimSpace(os.Getenv("LOCALAPPDATA")); localApp != "" {
		candidates = append(candidates, filepath.Join(localApp, "Programs", "Microsoft VS Code", "Code.exe"))
	}
	if progFiles := strings.TrimSpace(os.Getenv("ProgramFiles")); progFiles != "" {
		candidates = append(candidates, filepath.Join(progFiles, "Microsoft VS Code", "Code.exe"))
	}
	if progFiles86 := strings.TrimSpace(os.Getenv("ProgramFiles(x86)")); progFiles86 != "" {
		candidates = append(candidates, filepath.Join(progFiles86, "Microsoft VS Code", "Code.exe"))
	}
	for _, c := range candidates {
		if fi, err := stat(c); err == nil && !fi.IsDir() && strings.HasSuffix(strings.ToLower(c), ".exe") {
			return c, nil
		}
	}
	// Resolve..\Code.exe relative to bin\code.cmd on PATH, never executing code.cmd itself!
	for _, shim := range []string{"code.cmd", "code"} {
		if p, err := lookPath(shim); err == nil && strings.TrimSpace(p) != "" {
			if strings.HasSuffix(strings.ToLower(p), ".exe") {
				if fi, stErr := stat(p); stErr == nil && !fi.IsDir() {
					return p, nil
				}
			}
			sibling := filepath.Clean(filepath.Join(filepath.Dir(p), "..", "Code.exe"))
			if fi, stErr := stat(sibling); stErr == nil && !fi.IsDir() {
				return sibling, nil
			}
		}
	}
	return "", ipc.NewError(ipc.CodeRuntimeMissing, "Visual Studio Code (Code.exe) was not detected.", "Install Visual Studio Code or use Open Export Folder.", false)
}

func (a *App) OpenInVSCode(folderPath string) UIResult {
	target, err := validateVSCodeFolder(folderPath)
	if err != nil {
		return errResult(err)
	}
	codeExe, err := resolveVSCodeExe(exec.LookPath, os.Stat)
	if err != nil {
		return errResult(err)
	}
	cmd := exec.Command(codeExe, target)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW,
		HideWindow:    true,
	}
	if err := cmd.Start(); err != nil {
		return errResult(err)
	}
	if cmd.Process != nil {
		_ = cmd.Process.Release()
	}
	return okResult(map[string]any{"opened": target, "editor": "vscode"})
}

// --- Throttled Offline Local Android CLI Builder (0-SQLite Thin-Client via Daemon IPC) ---

func (a *App) CheckAndroidToolchain() UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAndroidToolchain, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) StartAndroidBuild(slug, format string, debug bool) UIResult {
	var res any
	if err := a.callRPC(20*time.Second, ipc.OpAndroidBuildStart, ipc.AndroidBuildStartParams{
		Slug:   slug,
		Format: format,
		Debug:  debug,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) GetAndroidBuildStatus() UIResult {
	var res any
	if err := a.callRPC(8*time.Second, ipc.OpAndroidBuildStatus, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) CancelAndroidBuild() UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpAndroidBuildCancel, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

// --- Free Expo EAS Cloud Build (2-Click Browser Sign-In + 1-Click Android/iOS Cloud Builds) ---

func (a *App) GetCloudAccountStatus(force bool) UIResult {
	var res any
	if err := a.callRPC(35*time.Second, ipc.OpCloudAccountStatus, ipc.CloudAccountStatusParams{
		Force: force,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) StartCloudBrowserLogin() UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpCloudAccountLogin, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) LogoutCloudAccount() UIResult {
	var res any
	if err := a.callRPC(20*time.Second, ipc.OpCloudAccountLogout, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) StartCloudBuild(slug, platform, profile string) UIResult {
	var res any
	if err := a.callRPC(20*time.Second, ipc.OpCloudBuildStart, ipc.CloudBuildStartParams{
		Slug:     slug,
		Platform: platform,
		Profile:  profile,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) GetCloudBuildStatus() UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpCloudBuildStatus, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) RefreshCloudBuildStatus() UIResult {
	var res any
	if err := a.callRPC(30*time.Second, ipc.OpCloudBuildRefresh, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) CancelCloudBuild() UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpCloudBuildCancel, nil, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) OpenCloudSigningSetup(slug, platform, profile string) UIResult {
	var res any
	if err := a.callRPC(20*time.Second, ipc.OpCloudSigningSetup, ipc.CloudSigningSetupParams{
		Slug:     slug,
		Platform: platform,
		Profile:  profile,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

// --- Custom Starter Kits (My Kits — <HOME>/templates/<slug>.json & .p2akit.json) ---

func (a *App) SaveTemplate(p ipc.TemplateSaveParams) UIResult {
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpTemplateSave, p, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ListTemplates() UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpTemplateList, nil, &res); err != nil {
		return errResult(err)
	}
	if res == nil {
		return okResult([]any{})
	}
	return okResult(res)
}

func (a *App) DeleteTemplate(slug string) UIResult {
	var res any
	if err := a.callRPC(10*time.Second, ipc.OpTemplateDelete, ipc.TemplateDeleteParams{Slug: slug}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ExportTemplateFile(slug string) UIResult {
	cleanSlug := strings.TrimSpace(slug)
	if cleanSlug == "" {
		return errResult(ipc.NewError(ipc.CodeInvalidArgument, "Starter kit name is empty.", "", false))
	}
	// Write directly to the managed <HOME>/exports/kits/<slug>.p2akit.json folder instead of opening
	// a modal Win32 COM SaveFileDialog on the WebView2 UI thread, keeping exports deterministic and crash-free.
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpTemplateExportFile, ipc.TemplateExportFileParams{
		Slug:       cleanSlug,
		OutputPath: "",
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}

func (a *App) ImportTemplateFile() UIResult {
	if a.ctx == nil {
		return errResult(ipc.NewError(ipc.CodeInternalError, "App window is still loading. Please try again in a moment.", "", false))
	}
	picked, err := runtime.OpenFileDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "Import Starter Kit (.p2akit.json)",
		Filters: []runtime.FileFilter{
			{DisplayName: "Press2App Starter Kit (*.json)", Pattern: "*.json"},
		},
	})
	if err != nil {
		return errResult(err)
	}
	if strings.TrimSpace(picked) == "" {
		return okResult(map[string]any{"cancelled": true})
	}
	var res any
	if err := a.callRPC(15*time.Second, ipc.OpTemplateImportFile, ipc.TemplateImportFileParams{
		SourcePath: picked,
	}, &res); err != nil {
		return errResult(err)
	}
	return okResult(res)
}
