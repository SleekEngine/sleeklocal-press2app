//go:build windows

package cloudbuild

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/supervisor"
	"golang.org/x/sys/windows"
)

const (
	cloudLogRingCap  = 250
	statusCacheTTL   = 60 * time.Second
	browserLoginWait = 4 * time.Minute
)

var (
	ansiRe    = regexp.MustCompile(`\x1b\[[0-9;?]*[ -/]*[@-~]|\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)
	expoURLRe = regexp.MustCompile(`https://(?:expo\.dev|auth\.expo\.dev)/[^\s"'<>]+`)
)

// ProjectExporter exports the app's Expo SDK 58 project (including eas.json) into targetDir.
type ProjectExporter func(slug, targetDir string) error

// ProjectIDGetter loads the saved EAS project ID (if any) for an app slug.
type ProjectIDGetter func(slug string) string

// ProjectIDSaver persists a newly linked EAS project ID back into the app's app.json.
type ProjectIDSaver func(slug, projectID string) error

// CommandResult captures stdout/stderr and exit error from an eas-cli invocation.
type CommandResult struct {
	Stdout   string
	Stderr   string
	ExitCode int
	Err      error
}

// CommandRunner executes an eas-cli command (overridable in unit tests).
type CommandRunner func(ctx context.Context, dir string, extraEnv []string, easArgs ...string) CommandResult

// AccountStatus describes the user's current Expo Cloud (EAS) connection status.
type AccountStatus struct {
	Connected       bool   `json:"connected"`
	Username        string `json:"username,omitempty"`
	AuthMethod      string `json:"auth_method"` // "browser", "token", "none"
	NodeReady       bool   `json:"node_ready"`
	EASAvailable    bool   `json:"eas_available"`
	HasSavedToken   bool   `json:"has_saved_token"`
	LoginInProgress bool   `json:"login_in_progress"`
	LoginURL        string `json:"login_url,omitempty"`
	LoginMessage    string `json:"login_message,omitempty"`
	LoginError      string `json:"login_error,omitempty"`
	Message         string `json:"message"`
}

// LoginStartResult is returned immediately when Browser OAuth sign-in begins.
type LoginStartResult struct {
	Started bool   `json:"started"`
	Message string `json:"message"`
}

// CloudBuildRequest configures a 1-click Expo EAS Cloud Build.
type CloudBuildRequest struct {
	Slug     string `json:"slug"`
	Platform string `json:"platform"` // "android" | "ios"
	Profile  string `json:"profile"`  // "preview" | "production"
}

// CloudBuildState captures live status, artifact download URL, and redacted logs for a Cloud Build.
type CloudBuildState struct {
	Active            bool     `json:"active"`
	Slug              string   `json:"slug,omitempty"`
	Platform          string   `json:"platform,omitempty"`
	Profile           string   `json:"profile,omitempty"`
	BuildID           string   `json:"build_id,omitempty"`
	Phase             string   `json:"phase"` // "idle", "exporting", "linking", "uploading", "in_queue", "in_progress", "finished", "errored", "canceled", "needs_signing_setup"
	BuildURL          string   `json:"build_url,omitempty"`
	ArtifactURL       string   `json:"artifact_url,omitempty"`
	EASProjectID      string   `json:"eas_project_id,omitempty"`
	ExportDir         string   `json:"export_dir,omitempty"`
	NeedsSigningSetup bool     `json:"needs_signing_setup"`
	ErrorMessage      string   `json:"error_message,omitempty"`
	Note              string   `json:"note"`
	Logs              []string `json:"logs"`
	StartedAt         string   `json:"started_at,omitempty"`
	UpdatedAt         string   `json:"updated_at,omitempty"`
}

// SigningSetupResult describes the result of opening the 1-time guided cloud signing window.
type SigningSetupResult struct {
	Opened    bool   `json:"opened"`
	ExportDir string `json:"export_dir"`
	Message   string `json:"message"`
}

// Manager coordinates zero-idle-RAM Expo EAS Cloud sign-in and 1-click cloud builds.
type Manager struct {
	mu              sync.Mutex
	paths           config.Paths
	exporter        ProjectExporter
	getProjectID    ProjectIDGetter
	saveProjectID   ProjectIDSaver
	runner          CommandRunner
	customRunner    bool
	nodeProbe       func() bool
	easGlobalProbe  func() bool
	sessionProbe    func() (string, bool)
	terminalStarter func(dir, platform, profile string, extraEnv []string) error

	loginInProgress bool
	loginCancel     context.CancelFunc
	loginURL        string
	loginMessage    string
	loginError      string

	cachedStatus   *AccountStatus
	cachedStatusAt time.Time

	buildSeq    uint64
	buildCancel context.CancelFunc
	state       CloudBuildState
	logs        []string
}

// NewManager creates an idle Cloud Build manager (0 MB Node RAM until an action is clicked).
func NewManager(paths config.Paths, exporter ProjectExporter, getProjectID ProjectIDGetter, saveProjectID ProjectIDSaver) *Manager {
	m := &Manager{
		paths:           paths,
		exporter:        exporter,
		getProjectID:    getProjectID,
		saveProjectID:   saveProjectID,
		nodeProbe:       defaultNodeProbe,
		easGlobalProbe:  defaultEASGlobalProbe,
		sessionProbe:    defaultExpoSessionProbe,
		terminalStarter: defaultOpenSigningTerminal,
		logs:            []string{},
		state: CloudBuildState{
			Active: false,
			Phase:  "idle",
			Note:   "Ready. Sign in to your free Expo account to build Android and iPhone apps in the cloud.",
			Logs:   []string{},
		},
	}
	m.runner = m.defaultRunEAS
	return m
}

// SetTestHooks overrides external command execution and environment probes in unit tests.
func (m *Manager) SetTestHooks(
	runner CommandRunner,
	nodeProbe func() bool,
	easGlobalProbe func() bool,
	sessionProbe func() (string, bool),
	terminalStarter func(dir, platform, profile string, extraEnv []string) error,
) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if runner != nil {
		m.runner = runner
		m.customRunner = true
	}
	if nodeProbe != nil {
		m.nodeProbe = nodeProbe
	}
	if easGlobalProbe != nil {
		m.easGlobalProbe = easGlobalProbe
	}
	if sessionProbe != nil {
		m.sessionProbe = sessionProbe
	}
	if terminalStarter != nil {
		m.terminalStarter = terminalStarter
	}
}

// Close cancels any active background login or cloud upload command when the daemon exits.
func (m *Manager) Close() {
	m.mu.Lock()
	loginCancel := m.loginCancel
	buildCancel := m.buildCancel
	m.loginCancel = nil
	m.buildCancel = nil
	m.loginInProgress = false
	m.mu.Unlock()
	if loginCancel != nil {
		loginCancel()
	}
	if buildCancel != nil {
		buildCancel()
	}
}

func defaultNodeProbe() bool {
	if p, err := exec.LookPath("node.exe"); err == nil && strings.TrimSpace(p) != "" {
		return true
	}
	if p, err := exec.LookPath("node"); err == nil && strings.TrimSpace(p) != "" {
		return true
	}
	return false
}

func defaultEASGlobalProbe() bool {
	if p, err := exec.LookPath("eas.cmd"); err == nil && strings.TrimSpace(p) != "" {
		return true
	}
	if p, err := exec.LookPath("eas"); err == nil && strings.TrimSpace(p) != "" {
		return true
	}
	return false
}

// defaultExpoSessionProbe performs a sub-millisecond read of %USERPROFILE%\.expo\state.json
// so Press2App never spawns Node/npx on an unsigned-in PC just to check account status.
func defaultExpoSessionProbe() (string, bool) {
	home, err := os.UserHomeDir()
	if err != nil || strings.TrimSpace(home) == "" {
		return "", false
	}
	raw, err := os.ReadFile(filepath.Join(home, ".expo", "state.json"))
	if err != nil || len(raw) == 0 {
		return "", false
	}
	var parsed struct {
		Auth struct {
			SessionSecret string `json:"sessionSecret"`
			Username      string `json:"username"`
		} `json:"auth"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return "", false
	}
	if strings.TrimSpace(parsed.Auth.SessionSecret) == "" {
		return "", false
	}
	return strings.TrimSpace(parsed.Auth.Username), true
}

func resolveEASInvocation(easArgs ...string) (string, []string, error) {
	if p, err := exec.LookPath("eas.cmd"); err == nil && strings.TrimSpace(p) != "" {
		return p, easArgs, nil
	}
	if p, err := exec.LookPath("eas"); err == nil && strings.TrimSpace(p) != "" {
		return p, easArgs, nil
	}
	npxPath, err := exec.LookPath("npx.cmd")
	if err != nil || strings.TrimSpace(npxPath) == "" {
		npxPath, err = exec.LookPath("npx")
		if err != nil || strings.TrimSpace(npxPath) == "" {
			return "", nil, ipc.NewError(
				ipc.CodeRuntimeMissing,
				"One-time free helper (Node.js) is required for Free Cloud Build.",
				"Install official Node.js LTS from nodejs.org and restart Press2App.",
				false,
			)
		}
	}
	args := append([]string{"--yes", "eas-cli@latest"}, easArgs...)
	return npxPath, args, nil
}

func buildChildEnv(extraEnv []string) []string {
	base := os.Environ()
	out := make([]string, 0, len(base)+len(extraEnv)+4)
	skip := map[string]bool{
		"EXPO_TOKEN":        true,
		"EAS_NO_VCS":        true,
		"EXPO_NO_TELEMETRY": true,
		"NO_COLOR":          true,
		"NODE_OPTIONS":      true,
	}
	for _, kv := range base {
		k, _, ok := strings.Cut(kv, "=")
		if ok && skip[strings.ToUpper(k)] {
			continue
		}
		out = append(out, kv)
	}
	out = append(out,
		"EAS_NO_VCS=1",
		"EXPO_NO_TELEMETRY=1",
		"NO_COLOR=1",
		"NODE_OPTIONS=--max-old-space-size=1024",
	)
	out = append(out, extraEnv...)
	return out
}

func cmdExePath() string {
	if p := strings.TrimSpace(os.Getenv("COMSPEC")); p != "" {
		return p
	}
	return `C:\Windows\System32\cmd.exe`
}

func runProcessInJob(ctx context.Context, dir, exe string, args, env []string, onLine func(string)) CommandResult {
	job, err := supervisor.NewJobWithPriority(windows.BELOW_NORMAL_PRIORITY_CLASS)
	if err != nil {
		return CommandResult{ExitCode: -1, Err: fmt.Errorf("create cloud build job object: %w", err)}
	}
	defer job.Close()

	rOut, wOut, err := os.Pipe()
	if err != nil {
		return CommandResult{ExitCode: -1, Err: err}
	}
	rErr, wErr, err := os.Pipe()
	if err != nil {
		_ = rOut.Close()
		_ = wOut.Close()
		return CommandResult{ExitCode: -1, Err: err}
	}

	spec := supervisor.ProcessSpec{
		ExePath:       exe,
		Args:          args,
		Dir:           strings.TrimSpace(dir),
		Env:           env,
		Stdout:        wOut,
		Stderr:        wErr,
		PriorityClass: windows.BELOW_NORMAL_PRIORITY_CLASS,
	}
	lowerExe := strings.ToLower(exe)
	if strings.HasSuffix(lowerExe, ".cmd") || strings.HasSuffix(lowerExe, ".bat") {
		spec.ExePath = cmdExePath()
		spec.Args = append([]string{"/d", "/c", exe}, args...)
	}

	mp, err := job.StartProcess(spec)
	_ = wOut.Close()
	_ = wErr.Close()
	if err != nil {
		_ = rOut.Close()
		_ = rErr.Close()
		return CommandResult{ExitCode: -1, Err: err}
	}

	var stdoutBuf, stderrBuf bytes.Buffer
	var wg sync.WaitGroup
	readPipe := func(r *os.File, target *bytes.Buffer) {
		defer wg.Done()
		defer r.Close()
		sc := bufio.NewScanner(r)
		sc.Buffer(make([]byte, 16*1024), 512*1024)
		for sc.Scan() {
			line := sc.Text()
			target.WriteString(line)
			target.WriteByte('\n')
			if onLine != nil {
				onLine(line)
			}
		}
		// Drain any trailing bytes without newline if scanner errored/stopped early.
		if rem, rErr := io.ReadAll(r); rErr == nil && len(rem) > 0 {
			target.Write(rem)
		}
	}
	wg.Add(2)
	go readPipe(rOut, &stdoutBuf)
	go readPipe(rErr, &stderrBuf)

	drainDone := make(chan struct{})
	go func() {
		wg.Wait()
		close(drainDone)
	}()

	var runErr error
	select {
	case <-ctx.Done():
		_ = mp.Terminate()
		_ = job.Close()
		runErr = ctx.Err()
	case runErr = <-mp.WaitCh():
		_ = job.Close()
	}

	select {
	case <-drainDone:
	case <-time.After(2 * time.Second):
		_ = rOut.Close()
		_ = rErr.Close()
		select {
		case <-drainDone:
		case <-time.After(250 * time.Millisecond):
		}
	}

	code := 0
	if runErr != nil {
		code = 1
	}
	return CommandResult{
		Stdout:   stdoutBuf.String(),
		Stderr:   stderrBuf.String(),
		ExitCode: code,
		Err:      runErr,
	}
}

func (m *Manager) defaultRunEAS(ctx context.Context, dir string, extraEnv []string, easArgs ...string) CommandResult {
	exe, args, err := resolveEASInvocation(easArgs...)
	if err != nil {
		return CommandResult{ExitCode: -1, Err: err}
	}
	return runProcessInJob(ctx, dir, exe, args, buildChildEnv(extraEnv), nil)
}

func scrubSecretText(text, expoToken string) string {
	cleaned := ansiRe.ReplaceAllString(text, "")
	if tok := strings.TrimSpace(expoToken); tok != "" {
		cleaned = strings.ReplaceAll(cleaned, tok, ipc.RedactedPlaceholder)
	}
	return ipc.RedactString(cleaned)
}

func parseWhoAmIUsername(stdout string) string {
	cleaned := ansiRe.ReplaceAllString(stdout, "")
	lines := strings.Split(cleaned, "\n")
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" {
			continue
		}
		lower := strings.ToLower(line)
		if strings.HasPrefix(lower, "not logged in") ||
			strings.HasPrefix(lower, "npm ") ||
			strings.HasPrefix(lower, "warning") ||
			strings.HasPrefix(lower, "logged in") ||
			strings.Contains(lower, "update available") ||
			strings.Contains(lower, "eas-cli") {
			continue
		}
		// Valid Expo username is a single token without spaces.
		if !strings.ContainsAny(line, " \t") && len(line) <= 80 {
			return strings.TrimPrefix(line, "@")
		}
	}
	return ""
}

// AccountStatus checks whether the user is signed in to Expo Cloud (via browser session or DPAPI token).
// When force is false and no local session or token exists, this returns in <1ms with 0 spawned processes.
func (m *Manager) AccountStatus(ctx context.Context, expoToken string, force bool) AccountStatus {
	m.mu.Lock()
	nodeReady := m.nodeProbe()
	easGlobal := m.easGlobalProbe()
	loginInProgress := m.loginInProgress
	loginURL := m.loginURL
	loginMsg := m.loginMessage
	loginErr := m.loginError
	cached := m.cachedStatus
	cachedAt := m.cachedStatusAt
	sessionProbe := m.sessionProbe
	runner := m.runner
	m.mu.Unlock()

	hasToken := strings.TrimSpace(expoToken) != ""
	if !nodeReady {
		return AccountStatus{
			Connected:       false,
			AuthMethod:      "none",
			NodeReady:       false,
			EASAvailable:    false,
			HasSavedToken:   hasToken,
			LoginInProgress: false,
			Message:         "Install Node.js LTS once to unlock Free Cloud Builds (15 Android + 15 iOS builds/month).",
		}
	}

	if !force && !loginInProgress && cached != nil && time.Since(cachedAt) < statusCacheTTL && cached.HasSavedToken == hasToken {
		out := *cached
		out.LoginInProgress = loginInProgress
		out.LoginURL = loginURL
		out.LoginMessage = loginMsg
		out.LoginError = loginErr
		return out
	}

	sessionUser, hasLocalSession := sessionProbe()
	if !force && !hasToken && !hasLocalSession {
		msg := "Connect your free Expo account in 2 clicks to build Android & iPhone apps in the cloud."
		if loginInProgress {
			msg = loginMsg
			if msg == "" {
				msg = "Waiting for Expo sign-in in your browser..."
			}
		} else if loginErr != "" {
			msg = loginErr
		}
		return AccountStatus{
			Connected:       false,
			AuthMethod:      "none",
			NodeReady:       true,
			EASAvailable:    easGlobal,
			HasSavedToken:   false,
			LoginInProgress: loginInProgress,
			LoginURL:        loginURL,
			LoginMessage:    loginMsg,
			LoginError:      loginErr,
			Message:         msg,
		}
	}

	// Fast-path when a local browser session exists and force verification wasn't explicitly requested:
	// avoids spawning npx on every tab click while keeping real username visible immediately.
	if !force && !hasToken && hasLocalSession && sessionUser != "" {
		st := AccountStatus{
			Connected:       true,
			Username:        sessionUser,
			AuthMethod:      "browser",
			NodeReady:       true,
			EASAvailable:    true,
			HasSavedToken:   false,
			LoginInProgress: loginInProgress,
			LoginURL:        loginURL,
			LoginMessage:    loginMsg,
			LoginError:      loginErr,
			Message:         fmt.Sprintf("Connected to Expo Cloud as @%s (15 Android + 15 iOS free builds/month).", sessionUser),
		}
		m.mu.Lock()
		cp := st
		m.cachedStatus = &cp
		m.cachedStatusAt = time.Now()
		m.mu.Unlock()
		return st
	}

	// Verify live via `eas whoami` (passing EXPO_TOKEN in child env ONLY, never CLI args).
	verifyCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	var extraEnv []string
	if hasToken {
		extraEnv = append(extraEnv, "EXPO_TOKEN="+strings.TrimSpace(expoToken))
	}
	res := runner(verifyCtx, "", extraEnv, "whoami")
	username := parseWhoAmIUsername(res.Stdout)
	if res.Err == nil && username != "" {
		method := "browser"
		if hasToken {
			method = "token"
		}
		st := AccountStatus{
			Connected:       true,
			Username:        username,
			AuthMethod:      method,
			NodeReady:       true,
			EASAvailable:    true,
			HasSavedToken:   hasToken,
			LoginInProgress: false,
			Message:         fmt.Sprintf("Connected to Expo Cloud as @%s (15 Android + 15 iOS free builds/month).", username),
		}
		m.mu.Lock()
		cp := st
		m.cachedStatus = &cp
		m.cachedStatusAt = time.Now()
		m.loginError = ""
		m.mu.Unlock()
		return st
	}

	errMsg := strings.TrimSpace(scrubSecretText(res.Stderr+"\n"+res.Stdout, expoToken))
	if hasToken {
		if errMsg == "" {
			errMsg = "Saved Expo Access Token was rejected by Expo. Check the token or use Browser Sign-In."
		} else if len(errMsg) > 220 {
			errMsg = errMsg[:220] + "..."
		}
	} else {
		errMsg = "Not signed in to Expo Cloud yet. Click Connect Free Expo Account to sign in with your browser."
	}

	st := AccountStatus{
		Connected:       false,
		AuthMethod:      "none",
		NodeReady:       true,
		EASAvailable:    easGlobal,
		HasSavedToken:   hasToken,
		LoginInProgress: loginInProgress,
		LoginURL:        loginURL,
		LoginMessage:    loginMsg,
		LoginError:      loginErr,
		Message:         errMsg,
	}
	m.mu.Lock()
	cp := st
	m.cachedStatus = &cp
	m.cachedStatusAt = time.Now()
	m.mu.Unlock()
	return st
}

// InvalidateAccountCache clears the cached status (e.g. after saving or deleting an Expo token).
func (m *Manager) InvalidateAccountCache() {
	m.mu.Lock()
	m.cachedStatus = nil
	m.cachedStatusAt = time.Time{}
	m.mu.Unlock()
}

// StartBrowserLogin launches `eas login --browser` in the background so the user can sign in with
// 2 clicks in their normal web browser (Google / GitHub / Email) without manually creating tokens.
func (m *Manager) StartBrowserLogin() (LoginStartResult, error) {
	m.mu.Lock()
	if !m.nodeProbe() {
		m.mu.Unlock()
		return LoginStartResult{}, ipc.NewError(
			ipc.CodeRuntimeMissing,
			"One-time free helper (Node.js) is required to connect your Expo Cloud account.",
			"Install official Node.js LTS from nodejs.org and try again.",
			false,
		)
	}
	if m.loginInProgress {
		msg := m.loginMessage
		if msg == "" {
			msg = "Expo sign-in is already open in your browser. Complete sign-in there and return here."
		}
		m.mu.Unlock()
		return LoginStartResult{Started: true, Message: msg}, nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), browserLoginWait)
	m.loginInProgress = true
	m.loginCancel = cancel
	m.loginURL = ""
	m.loginError = ""
	m.loginMessage = "Opening Expo sign-in in your browser... Sign in with Google, GitHub, or Email and click Approve."
	m.cachedStatus = nil
	runner := m.runner
	useDefaultRunner := !m.customRunner
	m.mu.Unlock()

	go func() {
		defer cancel()
		var res CommandResult
		if useDefaultRunner {
			res = m.runBrowserLoginStreaming(ctx)
		} else {
			res = runner(ctx, "", nil, "login", "--browser")
			if match := expoURLRe.FindString(res.Stdout + "\n" + res.Stderr); match != "" {
				m.mu.Lock()
				m.loginURL = match
				m.mu.Unlock()
			}
		}

		m.mu.Lock()
		m.loginInProgress = false
		m.loginCancel = nil
		m.cachedStatus = nil
		if res.Err != nil {
			combined := strings.TrimSpace(scrubSecretText(res.Stderr+"\n"+res.Stdout, ""))
			if errors.Is(ctx.Err(), context.DeadlineExceeded) {
				m.loginError = "Browser sign-in timed out after 4 minutes. Click Connect Free Expo Account to try again."
			} else if combined != "" {
				if len(combined) > 220 {
					combined = combined[:220] + "..."
				}
				m.loginError = combined
			} else {
				m.loginError = fmt.Sprintf("Expo browser sign-in did not complete: %v", res.Err)
			}
			m.loginMessage = ""
		} else {
			m.loginError = ""
			m.loginMessage = "Connected to Expo Cloud!"
		}
		m.mu.Unlock()
	}()

	return LoginStartResult{
		Started: true,
		Message: "Opening Expo sign-in in your browser... Sign in and return to Press2App.",
	}, nil
}

func (m *Manager) runBrowserLoginStreaming(ctx context.Context) CommandResult {
	exe, args, err := resolveEASInvocation("login", "--browser")
	if err != nil {
		return CommandResult{ExitCode: -1, Err: err}
	}
	return runProcessInJob(ctx, "", exe, args, buildChildEnv(nil), func(line string) {
		clean := ansiRe.ReplaceAllString(line, "")
		if u := expoURLRe.FindString(clean); u != "" {
			m.mu.Lock()
			if m.loginURL == "" {
				m.loginURL = u
				m.loginMessage = "Expo sign-in page is open in your browser. Click Approve and return here."
			}
			m.mu.Unlock()
		}
	})
}

// Logout signs out of the local Expo CLI session and clears cached status.
func (m *Manager) Logout(ctx context.Context) AccountStatus {
	m.mu.Lock()
	if m.loginCancel != nil {
		m.loginCancel()
		m.loginCancel = nil
	}
	m.loginInProgress = false
	m.loginURL = ""
	m.loginMessage = ""
	m.loginError = ""
	m.cachedStatus = nil
	runner := m.runner
	nodeProbe := m.nodeProbe
	easGlobalProbe := m.easGlobalProbe
	sessionProbe := m.sessionProbe
	m.mu.Unlock()

	nodeReady := nodeProbe()
	easGlobal := easGlobalProbe()
	_, hasSession := sessionProbe()

	if nodeReady && hasSession {
		logoutCtx, cancel := context.WithTimeout(ctx, 15*time.Second)
		defer cancel()
		_ = runner(logoutCtx, "", nil, "logout")
	}

	return AccountStatus{
		Connected:    false,
		AuthMethod:   "none",
		NodeReady:    nodeReady,
		EASAvailable: easGlobal,
		Message:      "Signed out of Expo Cloud.",
	}
}

// Status returns a snapshot of the current Cloud Build state.
func (m *Manager) Status() CloudBuildState {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.snapshotLocked()
}

func (m *Manager) snapshotLocked() CloudBuildState {
	cp := m.state
	cp.Logs = append([]string{}, m.logs...)
	return cp
}

func (m *Manager) appendLogLocked(line, expoToken string) {
	clean := strings.TrimSpace(scrubSecretText(line, expoToken))
	if clean == "" {
		return
	}
	m.logs = append(m.logs, clean)
	if len(m.logs) > cloudLogRingCap {
		m.logs = m.logs[len(m.logs)-cloudLogRingCap:]
	}
	m.state.UpdatedAt = time.Now().UTC().Format(time.RFC3339)
}

// CancelBuild cancels any in-flight cloud build export, linking, or upload immediately
// (terminating the underlying Job Object process tree) and marks the build canceled.
func (m *Manager) CancelBuild() CloudBuildState {
	m.mu.Lock()
	m.buildSeq++
	cancel := m.buildCancel
	m.buildCancel = nil
	if m.state.Active {
		m.state.Active = false
		m.state.Phase = "canceled"
		m.state.Note = "Cloud build canceled cleanly."
		m.appendLogLocked("Cloud build canceled by user.", "")
	}
	snap := m.snapshotLocked()
	m.mu.Unlock()
	if cancel != nil {
		cancel()
	}
	return snap
}

// StartBuild validates inputs, Node.js, and Expo authentication, then starts a non-blocking 1-click Expo EAS Cloud Build.
func (m *Manager) StartBuild(req CloudBuildRequest, expoToken string) (CloudBuildState, error) {
	slug := strings.TrimSpace(req.Slug)
	if err := config.ValidateSlug(slug); err != nil {
		return CloudBuildState{}, err
	}
	platform := strings.ToLower(strings.TrimSpace(req.Platform))
	if platform != "android" && platform != "ios" {
		return CloudBuildState{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported cloud build platform %q.", req.Platform), "Use 'android' or 'ios'.", false)
	}
	profile := strings.ToLower(strings.TrimSpace(req.Profile))
	if profile == "" {
		if platform == "android" {
			profile = "preview"
		} else {
			profile = "production"
		}
	}
	if profile != "preview" && profile != "production" {
		return CloudBuildState{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported cloud build profile %q.", req.Profile), "Use 'preview' or 'production'.", false)
	}

	m.mu.Lock()
	nodeProbe := m.nodeProbe
	sessionProbe := m.sessionProbe
	cachedConnected := m.cachedStatus != nil && m.cachedStatus.Connected
	m.mu.Unlock()

	if !nodeProbe() {
		return CloudBuildState{}, ipc.NewError(ipc.CodeRuntimeMissing, "Node.js is required for Free Cloud Build.", "Install Node.js LTS from nodejs.org and restart Press2App.", false)
	}
	hasToken := strings.TrimSpace(expoToken) != ""
	_, hasSession := sessionProbe()
	if !hasToken && !hasSession && !cachedConnected {
		return CloudBuildState{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			"Sign in to Expo Cloud before starting a Cloud Build.",
			"Click Connect Free Expo Account or save an Expo Access Token first.",
			false,
		)
	}
	m.mu.Lock()
	if m.state.Active && (m.state.Phase == "exporting" || m.state.Phase == "linking" || m.state.Phase == "uploading") {
		curSlug := m.state.Slug
		m.mu.Unlock()
		return CloudBuildState{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("A Cloud Build upload is already in progress for %q.", curSlug), "Wait a moment for the upload to finish.", true)
	}
	m.buildSeq++
	seq := m.buildSeq
	if m.buildCancel != nil {
		m.buildCancel()
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Minute)
	m.buildCancel = cancel
	exportDir := filepath.Join(m.paths.ExportsDir, slug+"-cloud")
	now := time.Now().UTC().Format(time.RFC3339)
	m.logs = []string{}
	m.state = CloudBuildState{
		Active:       true,
		Slug:         slug,
		Platform:     platform,
		Profile:      profile,
		Phase:        "exporting",
		ExportDir:    exportDir,
		EASProjectID: "",
		Note:         fmt.Sprintf("Preparing your %s app project for Expo Cloud...", humanPlatformLabel(platform, profile)),
		StartedAt:    now,
		UpdatedAt:    now,
	}
	m.appendLogLocked(fmt.Sprintf("Starting Free Expo Cloud Build (%s · %s) for %s...", platform, profile, slug), expoToken)
	snap := m.snapshotLocked()
	m.mu.Unlock()

	go m.runCloudBuildPipeline(ctx, seq, slug, platform, profile, exportDir, strings.TrimSpace(expoToken))
	return snap, nil
}

func humanPlatformLabel(platform, profile string) string {
	if platform == "ios" {
		return "iPhone (iOS)"
	}
	if profile == "production" {
		return "Google Play Android (.aab)"
	}
	return "Android Test App (.apk)"
}

func (m *Manager) isCurrentBuild(seq uint64) bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.buildSeq == seq
}

func (m *Manager) runCloudBuildPipeline(ctx context.Context, seq uint64, slug, platform, profile, exportDir, expoToken string) {
	var extraEnv []string
	if expoToken != "" {
		extraEnv = append(extraEnv, "EXPO_TOKEN="+expoToken)
	}

	failBuild := func(phase, msg, note string, needsSigning bool) {
		m.mu.Lock()
		defer m.mu.Unlock()
		if m.buildSeq != seq {
			return
		}
		m.state.Active = false
		m.state.Phase = phase
		m.state.NeedsSigningSetup = needsSigning
		m.state.ErrorMessage = scrubSecretText(msg, expoToken)
		m.state.Note = note
		m.appendLogLocked("ERROR: "+msg, expoToken)
	}

	// Step 1: Export clean Expo SDK 58 project (includes eas.json).
	if err := m.exporter(slug, exportDir); err != nil {
		failBuild("errored", fmt.Sprintf("Project export failed: %v", err), "Could not prepare project files for Cloud Build.", false)
		return
	}
	if !m.isCurrentBuild(seq) || ctx.Err() != nil {
		return
	}

	// Step 2: Ensure EAS Project ID is linked once and saved back into AppProject.
	projectID := ""
	if m.getProjectID != nil {
		projectID = strings.TrimSpace(m.getProjectID(slug))
	}
	if projectID == "" {
		m.mu.Lock()
		if m.buildSeq == seq {
			m.state.Phase = "linking"
			m.state.Note = "Linking your app with your free Expo Cloud account (1-time setup)..."
			m.appendLogLocked("Linking project with Expo Cloud (eas init --non-interactive --force)...", expoToken)
		}
		runner := m.runner
		m.mu.Unlock()

		initRes := runner(ctx, exportDir, extraEnv, "init", "--non-interactive", "--force")
		if initRes.Err != nil {
			detail := summarizeCLIErr(initRes.Stderr, initRes.Stdout, expoToken)
			if isNotLoggedInErr(detail) {
				failBuild("errored", "Your Expo Cloud session expired. Click Connect Free Expo Account and try again.", "Expo sign-in required.", false)
				return
			}
			failBuild("errored", fmt.Sprintf("Could not link app with Expo Cloud: %s", detail), "Expo project linking failed.", false)
			return
		}
		if id := readEASProjectIDFromExport(exportDir); id != "" {
			projectID = id
			if m.saveProjectID != nil {
				_ = m.saveProjectID(slug, projectID)
			}
			m.mu.Lock()
			if m.buildSeq == seq {
				m.state.EASProjectID = projectID
				m.appendLogLocked("Linked Expo Cloud Project ID: "+projectID, expoToken)
			}
			m.mu.Unlock()
		}
	} else {
		m.mu.Lock()
		if m.buildSeq == seq {
			m.state.EASProjectID = projectID
		}
		m.mu.Unlock()
	}

	if !m.isCurrentBuild(seq) || ctx.Err() != nil {
		return
	}

	// Step 3: Trigger non-blocking Cloud Build (`eas build --platform <p> --profile <prof> --non-interactive --no-wait --json`).
	m.mu.Lock()
	if m.buildSeq == seq {
		m.state.Phase = "uploading"
		m.state.Note = "Uploading your app code to Expo's free cloud servers..."
		m.appendLogLocked(fmt.Sprintf("Submitting build to Expo Cloud (platform=%s, profile=%s)...", platform, profile), expoToken)
	}
	runner := m.runner
	m.mu.Unlock()

	buildRes := runner(ctx, exportDir, extraEnv, "build", "--platform", platform, "--profile", profile, "--non-interactive", "--no-wait", "--json")
	if buildRes.Err != nil {
		detail := summarizeCLIErr(buildRes.Stderr, buildRes.Stdout, expoToken)
		if isSigningSetupRequiredErr(detail, platform) {
			note := "First-time cloud signing approval needed. Click 'Approve 1-Time Cloud Signing' below and press Enter once — every future build will be 1-click!"
			if platform == "ios" {
				note = "Apple requires a 1-time Apple ID login (with 2FA) to generate iOS signing certificates on Expo Cloud. Click 'Approve 1-Time Cloud Signing' below to complete it once."
			}
			failBuild("needs_signing_setup", detail, note, true)
			return
		}
		if isNotLoggedInErr(detail) {
			failBuild("errored", "Not signed in to Expo Cloud. Click Connect Free Expo Account first.", "Expo sign-in required.", false)
			return
		}
		failBuild("errored", detail, "Could not start the cloud build. Open Technical Logs for details or try again.", false)
		return
	}

	info, parseErr := parseEASBuildJSON(buildRes.Stdout)
	if parseErr != nil || info.ID == "" {
		detail := summarizeCLIErr(buildRes.Stderr, buildRes.Stdout, expoToken)
		if detail == "" && parseErr != nil {
			detail = parseErr.Error()
		}
		failBuild("errored", detail, "Your build was submitted, but live status could not be read. Check your Expo dashboard.", false)
		return
	}

	phase, active, note := mapEASStatus(info.Status, platform, profile)
	m.mu.Lock()
	if m.buildSeq == seq {
		m.state.BuildID = info.ID
		m.state.BuildURL = info.BuildURL
		m.state.ArtifactURL = info.ArtifactURL
		m.state.Phase = phase
		m.state.Active = active
		m.state.NeedsSigningSetup = false
		m.state.ErrorMessage = ""
		m.state.Note = note
		m.appendLogLocked(fmt.Sprintf("Queued on Expo Cloud! Build ID: %s (status: %s)", info.ID, info.Status), expoToken)
		if info.BuildURL != "" {
			m.appendLogLocked("Dashboard: "+info.BuildURL, expoToken)
		}
	}
	m.mu.Unlock()
}

// RefreshStatus polls `eas build:view <id> --json` for the current Cloud Build and returns the updated state.
func (m *Manager) RefreshStatus(ctx context.Context, expoToken string) CloudBuildState {
	m.mu.Lock()
	seq := m.buildSeq
	buildID := strings.TrimSpace(m.state.BuildID)
	exportDir := strings.TrimSpace(m.state.ExportDir)
	platform := m.state.Platform
	profile := m.state.Profile
	phase := m.state.Phase
	runner := m.runner
	if buildID == "" || phase == "idle" || phase == "finished" || phase == "canceled" {
		snap := m.snapshotLocked()
		m.mu.Unlock()
		return snap
	}
	m.mu.Unlock()

	var extraEnv []string
	if tok := strings.TrimSpace(expoToken); tok != "" {
		extraEnv = append(extraEnv, "EXPO_TOKEN="+tok)
	}
	pollCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()

	res := runner(pollCtx, exportDir, extraEnv, "build:view", buildID, "--json")
	if res.Err != nil {
		m.mu.Lock()
		if m.buildSeq == seq {
			m.appendLogLocked("Status check warning: "+summarizeCLIErr(res.Stderr, res.Stdout, expoToken), expoToken)
		}
		snap := m.snapshotLocked()
		m.mu.Unlock()
		return snap
	}

	info, err := parseEASBuildJSON(res.Stdout)
	if err != nil {
		m.mu.Lock()
		snap := m.snapshotLocked()
		m.mu.Unlock()
		return snap
	}

	newPhase, active, note := mapEASStatus(info.Status, platform, profile)
	m.mu.Lock()
	if m.buildSeq != seq {
		snap := m.snapshotLocked()
		m.mu.Unlock()
		return snap
	}
	prevPhase := m.state.Phase
	m.state.Phase = newPhase
	m.state.Active = active
	if info.BuildURL != "" {
		m.state.BuildURL = info.BuildURL
	}
	if info.ArtifactURL != "" {
		m.state.ArtifactURL = info.ArtifactURL
	}
	if info.ErrorMessage != "" {
		m.state.ErrorMessage = scrubSecretText(info.ErrorMessage, expoToken)
	}
	m.state.Note = note
	if newPhase != prevPhase {
		m.appendLogLocked(fmt.Sprintf("Cloud Build status changed: %s", newPhase), expoToken)
		if m.state.ArtifactURL != "" {
			m.appendLogLocked("Download ready: "+m.state.ArtifactURL, expoToken)
		}
	}
	snap := m.snapshotLocked()
	m.mu.Unlock()
	return snap
}

// OpenSigningSetup opens a single guided Windows console window so the user can press Enter once
// to approve Expo's 1-time cloud keystore (Android) or Apple ID 2FA (iOS).
func (m *Manager) OpenSigningSetup(slug, platform, profile, expoToken string) (SigningSetupResult, error) {
	cleanSlug := strings.TrimSpace(slug)
	if err := config.ValidateSlug(cleanSlug); err != nil {
		return SigningSetupResult{}, err
	}
	m.mu.Lock()
	nodeProbe := m.nodeProbe
	starter := m.terminalStarter
	m.mu.Unlock()
	if !nodeProbe() {
		return SigningSetupResult{}, ipc.NewError(ipc.CodeRuntimeMissing, "Node.js is required for Cloud Signing Setup.", "Install Node.js LTS from nodejs.org and restart Press2App.", false)
	}
	cleanPlatform := strings.ToLower(strings.TrimSpace(platform))
	if cleanPlatform != "android" && cleanPlatform != "ios" {
		cleanPlatform = "android"
	}
	cleanProfile := strings.ToLower(strings.TrimSpace(profile))
	if cleanProfile != "preview" && cleanProfile != "production" {
		if cleanPlatform == "android" {
			cleanProfile = "preview"
		} else {
			cleanProfile = "production"
		}
	}

	exportDir := filepath.Join(m.paths.ExportsDir, cleanSlug+"-cloud")
	if _, err := os.Stat(filepath.Join(exportDir, "app.json")); err != nil {
		if m.exporter != nil {
			if expErr := m.exporter(cleanSlug, exportDir); expErr != nil {
				return SigningSetupResult{}, expErr
			}
		}
	}

	var extraEnv []string
	if tok := strings.TrimSpace(expoToken); tok != "" {
		extraEnv = append(extraEnv, "EXPO_TOKEN="+tok)
	}

	if err := starter(exportDir, cleanPlatform, cleanProfile, extraEnv); err != nil {
		return SigningSetupResult{}, err
	}

	msg := "Opened 1-time cloud signing window. Press Enter once to approve Expo's cloud keystore, then come back and click Build again!"
	if cleanPlatform == "ios" {
		msg = "Opened 1-time Apple signing window. Sign in with your Apple Developer account once, then every future iOS build is 1-click!"
	}
	return SigningSetupResult{
		Opened:    true,
		ExportDir: exportDir,
		Message:   msg,
	}, nil
}

func defaultOpenSigningTerminal(dir, platform, profile string, extraEnv []string) error {
	// Strict allowlist — never interpolate arbitrary user strings into cmd.exe.
	if platform != "android" && platform != "ios" {
		return errors.New("invalid platform")
	}
	if profile != "preview" && profile != "production" {
		return errors.New("invalid profile")
	}
	easCmd := "npx --yes eas-cli@latest"
	if defaultEASGlobalProbe() {
		easCmd = "eas"
	}
	banner := "echo. && echo === SleekLocal Press2App: 1-Time Expo Cloud Signing Setup === && echo Press Y / Enter when prompted to let Expo manage your signing key securely. && echo."
	fullCmd := fmt.Sprintf("%s && %s build --platform %s --profile %s --no-wait", banner, easCmd, platform, profile)
	cmd := exec.Command("cmd.exe", "/k", fullCmd)
	cmd.Dir = dir
	cmd.Env = buildChildEnv(extraEnv)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.CREATE_NEW_CONSOLE,
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("open guided signing window: %w", err)
	}
	if cmd.Process != nil {
		_ = cmd.Process.Release()
	}
	return nil
}

type parsedBuildInfo struct {
	ID           string
	Status       string
	BuildURL     string
	ArtifactURL  string
	ErrorMessage string
}

type rawEASBuild struct {
	ID                  string `json:"id"`
	Status              string `json:"status"`
	BuildDetailsPageURL string `json:"buildDetailsPageUrl"`
	Project             struct {
		Slug         string `json:"slug"`
		OwnerAccount struct {
			Name string `json:"name"`
		} `json:"ownerAccount"`
	} `json:"project"`
	Artifacts struct {
		BuildURL              string `json:"buildUrl"`
		ApplicationArchiveURL string `json:"applicationArchiveUrl"`
	} `json:"artifacts"`
	Error *struct {
		Message string `json:"message"`
	} `json:"error"`
}

func parseEASBuildJSON(rawStdout string) (parsedBuildInfo, error) {
	cleaned := strings.TrimSpace(ansiRe.ReplaceAllString(rawStdout, ""))
	if cleaned == "" {
		return parsedBuildInfo{}, errors.New("empty eas JSON output")
	}
	// Strip any preamble warnings emitted before the JSON array or object.
	start := strings.IndexAny(cleaned, "[{")
	if start < 0 {
		return parsedBuildInfo{}, errors.New("no JSON payload found in eas output")
	}
	payload := cleaned[start:]

	var item rawEASBuild
	if strings.HasPrefix(payload, "[") {
		var list []rawEASBuild
		if err := json.Unmarshal([]byte(payload), &list); err != nil {
			return parsedBuildInfo{}, err
		}
		if len(list) == 0 {
			return parsedBuildInfo{}, errors.New("eas returned empty build array")
		}
		item = list[0]
	} else {
		if err := json.Unmarshal([]byte(payload), &item); err != nil {
			return parsedBuildInfo{}, err
		}
	}

	buildURL := strings.TrimSpace(item.BuildDetailsPageURL)
	if buildURL == "" && item.ID != "" && item.Project.OwnerAccount.Name != "" && item.Project.Slug != "" {
		buildURL = fmt.Sprintf("https://expo.dev/accounts/%s/projects/%s/builds/%s",
			item.Project.OwnerAccount.Name, item.Project.Slug, item.ID)
	}
	artifactURL := strings.TrimSpace(item.Artifacts.BuildURL)
	if artifactURL == "" {
		artifactURL = strings.TrimSpace(item.Artifacts.ApplicationArchiveURL)
	}
	errMsg := ""
	if item.Error != nil {
		errMsg = strings.TrimSpace(item.Error.Message)
	}
	return parsedBuildInfo{
		ID:           strings.TrimSpace(item.ID),
		Status:       strings.ToUpper(strings.TrimSpace(item.Status)),
		BuildURL:     buildURL,
		ArtifactURL:  artifactURL,
		ErrorMessage: errMsg,
	}, nil
}

func mapEASStatus(status, platform, profile string) (phase string, active bool, note string) {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "NEW", "IN_QUEUE", "PENDING_CANCEL":
		return "in_queue", true, fmt.Sprintf("Your %s is in Expo's free cloud build queue. You can keep working — we'll notify you as soon as the download link is ready.", humanPlatformLabel(platform, profile))
	case "IN_PROGRESS":
		return "in_progress", true, fmt.Sprintf("Expo's cloud servers are compiling your %s right now (0%% CPU on your PC)...", humanPlatformLabel(platform, profile))
	case "FINISHED":
		return "finished", false, fmt.Sprintf("Your %s is ready! Download it directly or scan the QR code with your phone.", humanPlatformLabel(platform, profile))
	case "CANCELED":
		return "canceled", false, "Cloud build was canceled on Expo."
	case "ERRORED":
		return "errored", false, "Expo Cloud reported a build error. Open the Expo build page to view detailed cloud logs."
	default:
		return "in_queue", true, "Build submitted to Expo Cloud. Checking status..."
	}
}

func readEASProjectIDFromExport(exportDir string) string {
	raw, err := os.ReadFile(filepath.Join(exportDir, "app.json"))
	if err != nil {
		return ""
	}
	var parsed struct {
		Expo struct {
			Extra struct {
				EAS struct {
					ProjectID string `json:"projectId"`
				} `json:"eas"`
			} `json:"extra"`
		} `json:"expo"`
	}
	if err := json.Unmarshal(raw, &parsed); err != nil {
		return ""
	}
	return strings.TrimSpace(parsed.Expo.Extra.EAS.ProjectID)
}

func isSigningSetupRequiredErr(detail, platform string) bool {
	low := strings.ToLower(detail)
	markers := []string{
		"generating a new keystore is not supported in --non-interactive",
		"credentials are not set up",
		"signing credentials",
		"cannot generate a new",
		"apple id",
		"distribution certificate",
		"provisioning profile",
		"interactive mode",
		"run this command in interactive",
	}
	for _, m := range markers {
		if strings.Contains(low, m) {
			return true
		}
	}
	return platform == "ios" && strings.Contains(low, "credentials")
}

func isNotLoggedInErr(detail string) bool {
	low := strings.ToLower(detail)
	return strings.Contains(low, "not logged in") ||
		strings.Contains(low, "please log in") ||
		strings.Contains(low, "unauthorized") ||
		strings.Contains(low, "invalid token")
}

func summarizeCLIErr(stderr, stdout, expoToken string) string {
	raw := strings.TrimSpace(stderr)
	if raw == "" {
		raw = strings.TrimSpace(stdout)
	}
	cleaned := strings.TrimSpace(scrubSecretText(raw, expoToken))
	if cleaned == "" {
		return "Expo Cloud command failed."
	}
	// Keep the most actionable non-empty lines.
	lines := strings.Split(cleaned, "\n")
	kept := make([]string, 0, 4)
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if t == "" {
			continue
		}
		kept = append(kept, t)
	}
	if len(kept) > 4 {
		kept = kept[len(kept)-4:]
	}
	out := strings.Join(kept, " ")
	if len(out) > 360 {
		out = out[:360] + "..."
	}
	return out
}
