package config

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/BurntSushi/toml"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

const (
	// EnvHomeOverride allows overriding home.toml for tests or portable runs.
	EnvHomeOverride = "SLPRESS2APP_HOME"
)

// PointerFilePathOverride lets tests redirect home.toml without touching %LOCALAPPDATA%.
var PointerFilePathOverride string

// HomePointer is stored in %LOCALAPPDATA%\SleekLocal\Press2App\home.toml.
type HomePointer struct {
	Home string `toml:"home" json:"home"`
}

// HomeResolution describes how SLPRESS2APP_HOME was resolved.
type HomeResolution struct {
	Home        string `json:"home"`
	Source      string `json:"source"`       // "home.toml", "env_override", or "default_auto"
	PointerFile string `json:"pointer_file"` // %LOCALAPPDATA%\SleekLocal\Press2App\home.toml
	PointerHome string `json:"pointer_home,omitempty"`
}

// DefaultPointerFilePath returns %LOCALAPPDATA%\SleekLocal\Press2App\home.toml.
func DefaultPointerFilePath() (string, error) {
	if PointerFilePathOverride != "" {
		return PointerFilePathOverride, nil
	}
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		var err error
		localAppData, err = os.UserConfigDir()
		if err != nil {
			return "", fmt.Errorf("resolve local app data dir: %w", err)
		}
	}
	return filepath.Join(localAppData, "SleekLocal", "Press2App", "home.toml"), nil
}

// DefaultSuggestedHome picks D:\SleekLocal-Press2App-Data when D:\ exists, else %LOCALAPPDATA%\SleekLocal\Press2App\data.
func DefaultSuggestedHome() string {
	if fi, err := os.Stat(`D:\`); err == nil && fi.IsDir() {
		return `D:\SleekLocal-Press2App-Data`
	}
	localAppData := os.Getenv("LOCALAPPDATA")
	if localAppData == "" {
		localAppData, _ = os.UserConfigDir()
	}
	if localAppData == "" {
		return filepath.Join(".", "SleekLocal-Press2App-Data")
	}
	return filepath.Join(localAppData, "SleekLocal", "Press2App", "data")
}

// ReadHomePointer reads %LOCALAPPDATA%\SleekLocal\Press2App\home.toml.
func ReadHomePointer() (HomePointer, string, error) {
	pPath, err := DefaultPointerFilePath()
	if err != nil {
		return HomePointer{}, "", err
	}
	var ptr HomePointer
	data, err := os.ReadFile(pPath)
	if err != nil {
		return HomePointer{}, pPath, err
	}
	if _, err := toml.Decode(string(data), &ptr); err != nil {
		return HomePointer{}, pPath, fmt.Errorf("parse %s: %w", pPath, err)
	}
	ptr.Home = strings.TrimSpace(ptr.Home)
	if ptr.Home == "" {
		return HomePointer{}, pPath, fmt.Errorf("%s has empty home path", pPath)
	}
	return ptr, pPath, nil
}

// ValidateHomePath verifies a portable home directory path is safe on Windows and cannot point
// at drive roots, system directories, user profile root folders, or unrelated non-empty folders.
func ValidateHomePath(raw string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ipc.NewError(
			ipc.CodeInvalidArgument,
			"Press2App home path cannot be empty.",
			"Provide a dedicated folder path such as D:\\SleekLocal-Press2App-Data.",
			false,
		)
	}
	for _, r := range trimmed {
		if r < 0x20 || r == 0x7f {
			return ipc.NewError(
				ipc.CodeInvalidArgument,
				fmt.Sprintf("Press2App home path %q contains unsupported control characters.", trimmed),
				"Choose a standard directory path without control characters.",
				false,
			)
		}
	}
	if strings.Contains(trimmed, ";") {
		return ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Press2App home path %q contains a semicolon (';'), which breaks Windows PATH handling.", trimmed),
			"Choose a directory path without ';'.",
			false,
		)
	}

	abs, err := filepath.Abs(trimmed)
	if err != nil {
		return ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Invalid Press2App home path %q: %v", trimmed, err),
			"Choose a dedicated folder path such as D:\\SleekLocal-Press2App-Data.",
			false,
		)
	}
	cleanAbs := filepath.Clean(abs)
	if filepath.Dir(cleanAbs) == cleanAbs {
		return ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Press2App home path %q cannot be a drive root.", cleanAbs),
			"Choose a dedicated subfolder such as D:\\SleekLocal-Press2App-Data.",
			false,
		)
	}

	norm := strings.ToLower(cleanAbs)
	// Reject OS directories and their descendants.
	protectedPrefixes := []string{}
	for _, envVar := range []string{"WINDIR", "SYSTEMROOT", "PROGRAMFILES", "PROGRAMFILES(X86)"} {
		if v := strings.TrimSpace(os.Getenv(envVar)); v != "" {
			protectedPrefixes = append(protectedPrefixes, strings.ToLower(filepath.Clean(v)))
		}
	}
	protectedPrefixes = append(protectedPrefixes, `c:\windows`, `c:\program files`, `c:\program files (x86)`)
	for _, prefix := range protectedPrefixes {
		if prefix == "" {
			continue
		}
		if norm == prefix || strings.HasPrefix(norm, prefix+`\`) {
			return ipc.NewError(
				ipc.CodeInvalidArgument,
				fmt.Sprintf("Press2App home path %q points inside a protected Windows system folder.", cleanAbs),
				"Choose a dedicated user data folder such as D:\\SleekLocal-Press2App-Data.",
				false,
			)
		}
	}

	// Reject direct user profile roots and well-known personal folders.
	protectedExact := []string{}
	if up := strings.TrimSpace(os.Getenv("USERPROFILE")); up != "" {
		cleanUP := strings.ToLower(filepath.Clean(up))
		protectedExact = append(protectedExact,
			cleanUP,
			filepath.Join(cleanUP, "desktop"),
			filepath.Join(cleanUP, "documents"),
			filepath.Join(cleanUP, "downloads"),
			filepath.Join(cleanUP, "pictures"),
			filepath.Join(cleanUP, "music"),
			filepath.Join(cleanUP, "videos"),
		)
	}
	if pd := strings.TrimSpace(os.Getenv("PROGRAMDATA")); pd != "" {
		protectedExact = append(protectedExact, strings.ToLower(filepath.Clean(pd)))
	}
	for _, exact := range protectedExact {
		if exact != "" && norm == exact {
			return ipc.NewError(
				ipc.CodeInvalidArgument,
				fmt.Sprintf("Press2App home path %q cannot be your user profile or a personal system folder (Desktop/Documents/Downloads).", cleanAbs),
				"Create a dedicated subfolder such as D:\\SleekLocal-Press2App-Data.",
				false,
			)
		}
	}

	// If the target already exists and is non-empty, require an existing Press2App config.toml marker
	// so we never adopt an unrelated personal or project directory.
	if fi, statErr := os.Stat(cleanAbs); statErr == nil {
		if !fi.IsDir() {
			return ipc.NewError(
				ipc.CodeInvalidArgument,
				fmt.Sprintf("Press2App home path %q is an existing file, not a directory.", cleanAbs),
				"Choose a dedicated folder path such as D:\\SleekLocal-Press2App-Data.",
				false,
			)
		}
		if entries, readErr := os.ReadDir(cleanAbs); readErr == nil && len(entries) > 0 {
			if _, cfgErr := os.Stat(filepath.Join(cleanAbs, "config.toml")); cfgErr != nil {
				return ipc.NewError(
					ipc.CodeInvalidArgument,
					fmt.Sprintf("Directory %q is not empty and does not look like an existing Press2App data folder (missing config.toml).", cleanAbs),
					"Choose an empty folder or a new subfolder such as D:\\SleekLocal-Press2App-Data.",
					false,
				)
			}
		}
	}

	return nil
}

// WriteHomePointer atomically writes %LOCALAPPDATA%\SleekLocal\Press2App\home.toml.
func WriteHomePointer(homeDir string) (string, error) {
	if err := ValidateHomePath(homeDir); err != nil {
		return "", err
	}
	absHome, err := filepath.Abs(strings.TrimSpace(homeDir))
	if err != nil {
		return "", fmt.Errorf("resolve absolute home path: %w", err)
	}
	pPath, err := DefaultPointerFilePath()
	if err != nil {
		return "", err
	}
	if err := os.MkdirAll(filepath.Dir(pPath), 0o700); err != nil {
		return "", fmt.Errorf("create pointer directory: %w", err)
	}
	var buf bytes.Buffer
	buf.WriteString("# SleekLocal Press2App data home pointer\n")
	if err := toml.NewEncoder(&buf).Encode(HomePointer{Home: absHome}); err != nil {
		return "", fmt.Errorf("encode home.toml: %w", err)
	}
	if err := WriteFileAtomic(pPath, buf.Bytes(), 0o600); err != nil {
		return "", fmt.Errorf("commit home.toml: %w", err)
	}
	return pPath, nil
}

// ResolveHome resolves the Press2App data home via SLPRESS2APP_HOME override or home.toml.
// If autoInit is true and home.toml does not exist, it initializes the suggested home path seamlessly.
func ResolveHome(autoInit bool) (HomeResolution, error) {
	ptr, pPath, ptrErr := ReadHomePointer()
	envOverride := strings.TrimSpace(os.Getenv(EnvHomeOverride))

	if envOverride != "" {
		if err := ValidateHomePath(envOverride); err != nil {
			return HomeResolution{}, err
		}
		absEnv, err := filepath.Abs(envOverride)
		if err != nil {
			return HomeResolution{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid SLPRESS2APP_HOME %q: %v", envOverride, err), "Provide a valid directory path.", false)
		}
		return HomeResolution{
			Home:        absEnv,
			Source:      "env_override",
			PointerFile: pPath,
			PointerHome: ptr.Home,
		}, nil
	}

	if ptrErr != nil {
		if errors.Is(ptrErr, os.ErrNotExist) {
			if autoInit {
				suggested := DefaultSuggestedHome()
				writtenPath, wErr := WriteHomePointer(suggested)
				if wErr == nil {
					return HomeResolution{
						Home:        suggested,
						Source:      "default_auto",
						PointerFile: writtenPath,
						PointerHome: suggested,
					}, nil
				}
			}
			return HomeResolution{}, ipc.NewError(
				ipc.CodeInitRequired,
				fmt.Sprintf("SleekLocal Press2App is not initialized (%s not found).", pPath),
				"Run `slpress2app init --home <path>` (prefer a non-C: drive such as D:\\SleekLocal-Press2App-Data).",
				false,
			)
		}
		return HomeResolution{}, ipc.NewError(ipc.CodeInternalError, fmt.Sprintf("Failed to read %s: %v", pPath, ptrErr), "Re-run `slpress2app init --home <path>`.", false)
	}

	if err := ValidateHomePath(ptr.Home); err != nil {
		return HomeResolution{}, err
	}
	absHome, err := filepath.Abs(ptr.Home)
	if err != nil {
		return HomeResolution{}, ipc.NewError(ipc.CodeInternalError, fmt.Sprintf("Invalid path in %s: %v", pPath, err), "Re-run `slpress2app init --home <path>`.", false)
	}
	return HomeResolution{
		Home:        absHome,
		Source:      "home.toml",
		PointerFile: pPath,
		PointerHome: absHome,
	}, nil
}

// Paths holds every Press2App directory anchored strictly inside <SLPRESS2APP_HOME>.
type Paths struct {
	Home            string `json:"home"`
	ConfigFile      string `json:"config_file"`
	SecretsFile     string `json:"secrets_file"`
	StateDB         string `json:"state_db"`
	CacheDir        string `json:"cache_dir"`
	MetroCacheDir   string `json:"metro_cache_dir"`
	PreviewCacheDir string `json:"preview_cache_dir"`
	TmpDir          string `json:"tmp_dir"`
	TmpDownloads    string `json:"tmp_downloads"`
	TmpScreenshots  string `json:"tmp_screenshots"`
	RuntimesDir     string `json:"runtimes_dir"`
	ServicesDir     string `json:"services_dir"`
	WebViewDir      string `json:"webview_dir"`
	LogsDir         string `json:"logs_dir"`
	AuditLog        string `json:"audit_log"`
	AppsDir         string `json:"apps_dir"`
	ExportsDir      string `json:"exports_dir"`
	TemplatesDir    string `json:"templates_dir"`
}

// NewPaths constructs all portable paths anchored inside home.
func NewPaths(home string) Paths {
	cleanHome := filepath.Clean(home)
	servicesDir := filepath.Join(cleanHome, "services")
	logsDir := filepath.Join(cleanHome, "logs")
	tmpDir := filepath.Join(cleanHome, "tmp")
	cacheDir := filepath.Join(cleanHome, "cache")
	return Paths{
		Home:            cleanHome,
		ConfigFile:      filepath.Join(cleanHome, "config.toml"),
		SecretsFile:     filepath.Join(cleanHome, "secrets.dpapi"),
		StateDB:         filepath.Join(cleanHome, "state.db"),
		CacheDir:        cacheDir,
		MetroCacheDir:   filepath.Join(cacheDir, "metro"),
		PreviewCacheDir: filepath.Join(cleanHome, "preview-cache"),
		TmpDir:          tmpDir,
		TmpDownloads:    filepath.Join(tmpDir, "downloads"),
		TmpScreenshots:  filepath.Join(tmpDir, "screenshots"),
		RuntimesDir:     filepath.Join(cleanHome, "runtimes"),
		ServicesDir:     servicesDir,
		WebViewDir:      filepath.Join(servicesDir, "webview"),
		LogsDir:         logsDir,
		AuditLog:        filepath.Join(logsDir, "audit.log"),
		AppsDir:         filepath.Join(cleanHome, "apps"),
		ExportsDir:      filepath.Join(cleanHome, "exports"),
		TemplatesDir:    filepath.Join(cleanHome, "templates"),
	}
}

// EnsureDirs creates the complete directory tree inside <SLPRESS2APP_HOME> and secures its ACL.
func (p Paths) EnsureDirs() error {
	dirs := []string{
		p.Home,
		p.CacheDir,
		p.MetroCacheDir,
		p.PreviewCacheDir,
		p.TmpDir,
		p.TmpDownloads,
		p.TmpScreenshots,
		p.RuntimesDir,
		p.ServicesDir,
		p.WebViewDir,
		p.LogsDir,
		p.AppsDir,
		p.ExportsDir,
		p.TemplatesDir,
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return fmt.Errorf("create dir %s: %w", d, err)
		}
	}
	if err := ProtectHomeACL(p.Home); err != nil {
		return fmt.Errorf("protect home ACL %s: %w", p.Home, err)
	}
	return nil
}

// GlobalConfig is persisted at <SLPRESS2APP_HOME>\config.toml.
type GlobalConfig struct {
	Theme          string             `toml:"theme" json:"theme"`                                           // "light", "dark", "system"
	UpdateChannel  string             `toml:"update_channel,omitempty" json:"update_channel"`               // "stable" or "beta"
	DefaultExpoDir string             `toml:"default_expo_dir,omitempty" json:"default_expo_dir,omitempty"` // optional export root
	ActiveAIHelper string             `toml:"active_ai_helper,omitempty" json:"active_ai_helper,omitempty"`
	CustomDevices  []ipc.CustomDevice `toml:"custom_devices,omitempty" json:"custom_devices,omitempty"`
}

// SanitizeCustomDevices validates and normalizes user-created Studio preview devices before persisting.
func SanitizeCustomDevices(in []ipc.CustomDevice) []ipc.CustomDevice {
	if len(in) == 0 {
		return []ipc.CustomDevice{}
	}
	out := make([]ipc.CustomDevice, 0, len(in))
	seen := map[string]bool{}
	for _, d := range in {
		if len(out) >= 50 {
			break
		}
		id := strings.TrimSpace(d.ID)
		label := strings.TrimSpace(d.Label)
		if id == "" || label == "" || seen[id] {
			continue
		}
		seen[id] = true
		w := d.Width
		if w < 280 {
			w = 280
		} else if w > 1200 {
			w = 1200
		}
		h := d.Height
		if h < 480 {
			h = 480
		} else if h > 1600 {
			h = 1600
		}
		fs := strings.TrimSpace(d.FrameStyle)
		switch fs {
		case "android-punch", "ios-island", "classic", "tablet-fold":
		default:
			fs = "android-punch"
		}
		unit := "dp"
		if fs == "ios-island" || fs == "classic" {
			unit = "pt"
		}
		shortLabel := strings.TrimSpace(d.ShortLabel)
		if shortLabel == "" {
			shortLabel = label
		}
		dpr := strings.TrimSpace(d.DPR)
		if dpr == "" {
			if w >= 700 {
				dpr = "2x"
			} else {
				dpr = "3x"
			}
		}
		cr := d.CornerRadius
		if cr <= 0 {
			switch fs {
			case "ios-island":
				cr = 38
			case "classic":
				cr = 22
			case "tablet-fold":
				cr = 20
			default:
				cr = 24
			}
		}
		tagline := strings.TrimSpace(d.Tagline)
		if tagline == "" {
			tagline = "Custom Device"
		}
		out = append(out, ipc.CustomDevice{
			ID:           id,
			Label:        label,
			ShortLabel:   shortLabel,
			Group:        "custom",
			Width:        w,
			Height:       h,
			DPR:          dpr,
			Unit:         unit,
			FrameStyle:   fs,
			CornerRadius: cr,
			Tagline:      tagline,
			Custom:       true,
		})
	}
	return out
}

// NormalizeTheme validates and normalizes a UI theme preference ("system", "light", or "dark").
func NormalizeTheme(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "system":
		return "system", true
	case "light":
		return "light", true
	case "dark":
		return "dark", true
	default:
		return "", false
	}
}

// NormalizeUpdateChannel validates and normalizes an update channel ("stable" or "beta").
func NormalizeUpdateChannel(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "stable":
		return "stable", true
	case "beta", "prerelease", "pre-release":
		return "beta", true
	default:
		return "", false
	}
}

// DefaultGlobalConfig returns calm defaults.
func DefaultGlobalConfig() GlobalConfig {
	return GlobalConfig{
		Theme:         "light",
		UpdateChannel: "stable",
	}
}

// LoadOrCreateGlobalConfig loads config.toml or writes defaults if absent.
func LoadOrCreateGlobalConfig(configPath string) (GlobalConfig, error) {
	cfg := DefaultGlobalConfig()
	data, err := os.ReadFile(configPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if writeErr := WriteGlobalConfig(configPath, cfg); writeErr != nil {
				return cfg, writeErr
			}
			return cfg, nil
		}
		return cfg, err
	}
	if _, err := toml.Decode(string(data), &cfg); err != nil {
		// Auto-quarantine corrupted config.toml and restore calm defaults instead of bricking startup.
		qPath := QuarantineCorruptFile(configPath)
		fmt.Fprintf(os.Stderr, "Warning: detected corrupted config.toml (%v); quarantined to %s and restored defaults.\n", err, qPath)
		defaults := DefaultGlobalConfig()
		if writeErr := WriteGlobalConfig(configPath, defaults); writeErr != nil {
			return defaults, writeErr
		}
		return defaults, nil
	}
	if norm, ok := NormalizeTheme(cfg.Theme); ok {
		cfg.Theme = norm
	} else {
		cfg.Theme = "light"
	}
	if ch, ok := NormalizeUpdateChannel(cfg.UpdateChannel); ok {
		cfg.UpdateChannel = ch
	} else {
		cfg.UpdateChannel = "stable"
	}
	cfg.CustomDevices = SanitizeCustomDevices(cfg.CustomDevices)
	return cfg, nil
}

// WriteGlobalConfig atomically writes <SLPRESS2APP_HOME>\config.toml.
func WriteGlobalConfig(configPath string, cfg GlobalConfig) error {
	if err := os.MkdirAll(filepath.Dir(configPath), 0o700); err != nil {
		return err
	}
	var buf bytes.Buffer
	buf.WriteString("# SleekLocal Press2App global configuration\n")
	if err := toml.NewEncoder(&buf).Encode(cfg); err != nil {
		return fmt.Errorf("encode config.toml: %w", err)
	}
	if err := WriteFileAtomic(configPath, buf.Bytes(), 0o600); err != nil {
		return fmt.Errorf("commit config.toml: %w", err)
	}
	return nil
}

// WriteFileAtomic writes data to a unique temporary file in the same directory, syncs and closes it,
// and atomically renames it into place with bounded retry for transient Windows sharing violations.
func WriteFileAtomic(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpPath := f.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()
	if perm != 0 {
		_ = f.Chmod(perm)
	}
	if _, err := f.Write(data); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	var renameErr error
	for attempt := 0; attempt < 12; attempt++ {
		renameErr = os.Rename(tmpPath, path)
		if renameErr == nil {
			cleanupTmp = false
			return nil
		}
		time.Sleep(time.Duration(10*(attempt+1)) * time.Millisecond)
	}
	return renameErr
}

// QuarantineCorruptFile renames a corrupted file to <path>.corrupt-<YYYYMMDD-HHMMSS> (best-effort with Windows retry).
func QuarantineCorruptFile(path string) string {
	ts := time.Now().UTC().Format("20060102-150405")
	dst := fmt.Sprintf("%s.corrupt-%s", path, ts)
	if _, err := os.Stat(dst); err == nil {
		dst = fmt.Sprintf("%s.corrupt-%s-%d", path, ts, time.Now().UnixNano()%100000)
	}
	for attempt := 0; attempt < 12; attempt++ {
		err := os.Rename(path, dst)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return dst
		}
		time.Sleep(time.Duration(10*(attempt+1)) * time.Millisecond)
	}
	return dst
}

func blockedSystemDirs() []string {
	dirs := []string{`c:\windows`, `c:\program files`, `c:\program files (x86)`, `c:\programdata`}
	for _, envKey := range []string{"SystemRoot", "WINDIR", "ProgramFiles", "ProgramFiles(x86)", "ProgramData"} {
		if v := strings.TrimSpace(os.Getenv(envKey)); v != "" {
			cleaned := strings.ToLower(filepath.Clean(v))
			dirs = append(dirs, cleaned)
		}
	}
	return dirs
}

func resolveExistingPrefixSymlinks(cleaned string) string {
	cur := cleaned
	var tail []string
	for {
		if resolved, err := filepath.EvalSymlinks(cur); err == nil {
			out := resolved
			for i := len(tail) - 1; i >= 0; i-- {
				out = filepath.Join(out, tail[i])
			}
			return filepath.Clean(out)
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return cleaned
		}
		tail = append(tail, filepath.Base(cur))
		cur = parent
	}
}

// ValidateExportDir ensures an export target is not a drive root, UNC/device path, symlink/junction to a protected path, or Windows system directory.
func ValidateExportDir(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	if strings.ContainsAny(trimmed, "\r\n\x00") {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Export path contains invalid control characters.", "Choose a normal local folder.", false)
	}
	if strings.HasPrefix(trimmed, `\\?\`) || strings.HasPrefix(trimmed, `\\.\`) ||
		strings.HasPrefix(trimmed, `\\`) || strings.HasPrefix(trimmed, `//`) {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Refusing device or UNC path %q as export folder.", trimmed), "Choose a standard local drive subfolder.", false)
	}
	absOut, err := filepath.Abs(trimmed)
	if err != nil {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid export path %q: %v", trimmed, err), "Provide a valid folder path.", false)
	}
	cleaned := filepath.Clean(absOut)
	resolved := resolveExistingPrefixSymlinks(cleaned)
	blocked := blockedSystemDirs()

	for _, candidate := range []string{cleaned, resolved} {
		if strings.HasPrefix(candidate, `\\`) || strings.HasPrefix(candidate, `//`) {
			return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Refusing UNC target %q as export folder.", cleaned), "Choose a local drive subfolder.", false)
		}
		vol := filepath.VolumeName(candidate)
		if vol != "" {
			rest := strings.TrimPrefix(candidate, vol)
			if rest == "" || rest == `\` || rest == `/` {
				return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Refusing drive root %q as export folder.", cleaned), "Pick a dedicated subfolder.", false)
			}
		}
		lower := strings.ToLower(candidate)
		for _, sysDir := range blocked {
			if lower == sysDir || strings.HasPrefix(lower, sysDir+`\`) {
				return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Refusing Windows system directory %q as export folder.", cleaned), "Pick a user-owned subfolder.", false)
			}
		}
	}
	return cleaned, nil
}

// ValidateLocalPathFormat rejects empty paths, ASCII control chars, UNC paths (\\, //),
// Windows device paths (\\?\, \\.\), and disallowed file extensions without touching the filesystem.
func ValidateLocalPathFormat(raw string, allowedExts ...string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "File path cannot be empty.", "Select a valid local file.", false)
	}
	for i := 0; i < len(trimmed); i++ {
		if trimmed[i] < 0x20 || trimmed[i] == 0x7f {
			return "", ipc.NewError(ipc.CodeInvalidArgument, "File path contains invalid control characters.", "Choose a standard local file path.", false)
		}
	}
	if strings.HasPrefix(trimmed, `\\?\`) || strings.HasPrefix(trimmed, `\\.\`) ||
		strings.HasPrefix(trimmed, `//?/`) || strings.HasPrefix(trimmed, `//./`) ||
		strings.HasPrefix(trimmed, `\\`) || strings.HasPrefix(trimmed, `//`) {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Network UNC or device paths are not allowed: %q.", trimmed), "Copy the file to a standard local folder on your PC first.", false)
	}
	if len(allowedExts) > 0 {
		ext := strings.ToLower(filepath.Ext(trimmed))
		matched := false
		for _, allowed := range allowedExts {
			if ext == strings.ToLower(strings.TrimSpace(allowed)) {
				matched = true
				break
			}
		}
		if !matched {
			return "", ipc.NewError(
				ipc.CodeInvalidArgument,
				fmt.Sprintf("Unsupported file extension %q (allowed: %s).", ext, strings.Join(allowedExts, ", ")),
				"Choose a file with one of the supported extensions.",
				false,
			)
		}
	}
	absPath, err := filepath.Abs(trimmed)
	if err != nil {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid file path %q: %v", trimmed, err), "Provide a valid local file path.", false)
	}
	cleaned := filepath.Clean(absPath)
	if strings.HasPrefix(cleaned, `\\`) || strings.HasPrefix(cleaned, `//`) {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Network UNC paths are not allowed: %q.", trimmed), "Copy the file to a standard local folder on your PC first.", false)
	}
	return cleaned, nil
}

// ValidateLocalFilePath validates that raw refers to an existing, non-symlink regular local file
// (never UNC, Windows device path, control chars, symlink, or directory) matching allowedExts when provided.
func ValidateLocalFilePath(raw string, allowedExts ...string) (string, error) {
	cleaned, err := ValidateLocalPathFormat(raw, allowedExts...)
	if err != nil {
		return "", err
	}
	fi, err := os.Lstat(cleaned)
	if err != nil {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Could not access local file %q: %v", raw, err), "Verify the file exists on your local drive.", false)
	}
	if fi.Mode()&os.ModeSymlink != 0 {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Symlinks are not allowed for file path %q.", raw), "Select a direct local file rather than a symbolic link.", false)
	}
	if fi.IsDir() || !fi.Mode().IsRegular() {
		return "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Path %q is not a regular file.", raw), "Select a regular file.", false)
	}
	return cleaned, nil
}
