package ipc

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
)

// DefaultPipeNamePrefix is the base Windows Named Pipe prefix before per-user SID scoping.
const DefaultPipeNamePrefix = `\\.\pipe\sleeklocal-press2app-daemon`

// DefaultPipeName is scoped per current Windows user SID at startup so multiple Windows accounts
// or RDP sessions never collide on a machine-global pipe name.
var DefaultPipeName = ResolveUserPipeName()

// PipeNameForSID returns a deterministic, per-user-SID scoped Named Pipe path.
func PipeNameForSID(sid string) string {
	clean := strings.TrimSpace(sid)
	if clean == "" {
		return DefaultPipeNamePrefix
	}
	sum := sha256.Sum256([]byte(clean))
	return DefaultPipeNamePrefix + "-" + hex.EncodeToString(sum[:])[:8]
}

// Fixed typed RPC operations accepted over the Named Pipe.
// Arbitrary shell commands are NEVER accepted over IPC.
const (
	OpDaemonStatus       = "daemon.status"
	OpDaemonStop         = "daemon.stop"
	OpConfigThemeSet          = "config.theme.set"
	OpConfigGet               = "config.get"
	OpConfigCustomDevicesList = "config.custom_devices.list"
	OpConfigCustomDevicesSave = "config.custom_devices.save"
	OpSecretSet          = "secret.set"
	OpSecretStatus       = "secret.status"
	OpSecretDelete       = "secret.delete"
	OpAppList            = "app.list"
	OpAppGet             = "app.get"
	OpAppCreate          = "app.create"
	OpAppSave            = "app.save"
	OpAppDelete          = "app.delete"
	OpAppClone           = "app.clone"
	OpAppMetaUpdate      = "app.meta.update"
	OpAppLock            = "app.lock"
	OpStarterList        = "starter.list"
	OpScreenList         = "screen.list"
	OpScreenAdd          = "screen.add"
	OpScreenLock         = "screen.lock"
	OpBlockAdd           = "block.add"
	OpBlockUpdate        = "block.update"
	OpBlockReorder       = "block.reorder"
	OpBlockDelete        = "block.delete"
	OpThemeUpdate        = "theme.update"
	OpSnapshotList       = "snapshot.list"
	OpSnapshotCreate     = "snapshot.create"
	OpSnapshotRestore    = "snapshot.restore"
	OpSnapshotDelete     = "snapshot.delete"
	OpExportExpo         = "export.expo"
	OpWPDiagnose         = "wp.diagnose"
	OpWPDiscoverAPIs     = "wp.discover_apis"
	OpWPFetchPreview     = "wp.fetch_preview"
	OpLocalPressSites    = "press.local_sites"
	OpPressDualStatus    = "press.dual_status"
	OpPreviewQRStatus    = "preview.qr.status"
	OpPreviewQRStart     = "preview.qr.start"
	OpPreviewQRStop      = "preview.qr.stop"
	OpPreviewQRRestart   = "preview.qr.restart_clean"
	OpBridgeGenerate     = "bridge.generate"
	OpBridgeInstallLocal = "bridge.install_local"
	OpAppComplianceCheck = "app.compliance_check"
	OpAppIconSet         = "app.icon.set"
	OpAppIconGet         = "app.icon.get"
	OpAppIconClear       = "app.icon.clear"
	OpAppScreenshot      = "app.screenshot"
	OpAppScreenshotPack  = "app.screenshot_pack"
	OpAppLogs            = "app.logs"
	OpProjectStatus      = "project.status"
	OpAIChat             = "ai.chat"
	OpAIApplyPlan        = "ai.apply_plan"
	OpAICancel           = "ai.cancel"
	OpAIFixError         = "ai.fix_error"
	OpAITestConnection   = "ai.test_connection"
	OpAIOllamaModels     = "ai.ollama_models"
	OpMCPEditorsList     = "mcp.editors.list"
	OpMCPEditorConnect   = "mcp.editors.connect"
	OpUpdateCheck        = "update.check"
	OpUpdateChannelSet   = "update.channel.set"
	OpUpdateStage        = "update.stage"
	OpUpdateOpenRelease  = "update.open_release"
	OpAndroidToolchain   = "android.toolchain"
	OpAndroidBuildStart  = "android.build.start"
	OpAndroidBuildStatus = "android.build.status"
	OpAndroidBuildCancel = "android.build.cancel"
)

var allowedOps = map[string]struct{}{
	OpDaemonStatus:       {},
	OpDaemonStop:         {},
	OpConfigThemeSet:          {},
	OpConfigGet:               {},
	OpConfigCustomDevicesList: {},
	OpConfigCustomDevicesSave: {},
	OpSecretSet:          {},
	OpSecretStatus:       {},
	OpSecretDelete:       {},
	OpAppList:            {},
	OpAppGet:             {},
	OpAppCreate:          {},
	OpAppSave:            {},
	OpAppDelete:          {},
	OpAppClone:           {},
	OpAppMetaUpdate:      {},
	OpAppLock:            {},
	OpStarterList:        {},
	OpScreenList:         {},
	OpScreenAdd:          {},
	OpScreenLock:         {},
	OpBlockAdd:           {},
	OpBlockUpdate:        {},
	OpBlockReorder:       {},
	OpBlockDelete:        {},
	OpThemeUpdate:        {},
	OpSnapshotList:       {},
	OpSnapshotCreate:     {},
	OpSnapshotRestore:    {},
	OpSnapshotDelete:     {},
	OpExportExpo:         {},
	OpWPDiagnose:         {},
	OpWPDiscoverAPIs:     {},
	OpWPFetchPreview:     {},
	OpLocalPressSites:    {},
	OpPressDualStatus:    {},
	OpPreviewQRStatus:    {},
	OpPreviewQRStart:     {},
	OpPreviewQRStop:      {},
	OpPreviewQRRestart:   {},
	OpBridgeGenerate:     {},
	OpBridgeInstallLocal: {},
	OpAppComplianceCheck: {},
	OpAppIconSet:         {},
	OpAppIconGet:         {},
	OpAppIconClear:       {},
	OpAppScreenshot:      {},
	OpAppScreenshotPack:  {},
	OpAppLogs:            {},
	OpProjectStatus:      {},
	OpAIChat:             {},
	OpAIApplyPlan:        {},
	OpAICancel:           {},
	OpAIFixError:         {},
	OpAITestConnection:   {},
	OpAIOllamaModels:     {},
	OpMCPEditorsList:     {},
	OpMCPEditorConnect:   {},
	OpUpdateCheck:        {},
	OpUpdateChannelSet:   {},
	OpUpdateStage:        {},
	OpUpdateOpenRelease:  {},
	OpAndroidToolchain:   {},
	OpAndroidBuildStart:  {},
	OpAndroidBuildStatus: {},
	OpAndroidBuildCancel: {},
}

// IsAllowedOp checks if op is in the fixed typed RPC allowlist.
func IsAllowedOp(op string) bool {
	_, ok := allowedOps[op]
	return ok
}

// RPCRequest is the length-prefixed JSON request frame sent over the Named Pipe.
type RPCRequest struct {
	Op     string          `json:"op"`
	Params json.RawMessage `json:"params,omitempty"`
}

// RPCResponse is the length-prefixed JSON response frame returned over the Named Pipe.
type RPCResponse struct {
	OK    bool            `json:"ok"`
	Data  json.RawMessage `json:"data,omitempty"`
	Error *APIError       `json:"error,omitempty"`
}

// MarshalParams encodes an arbitrary struct into json.RawMessage.
func MarshalParams(v any) (json.RawMessage, error) {
	if v == nil {
		return nil, nil
	}
	b, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("marshal RPC params: %w", err)
	}
	return b, nil
}

// --- Shared RPC Parameter & Result DTOs ---

type DaemonStatusInfo struct {
	Running       bool    `json:"running"`
	PID           int     `json:"pid"`
	Version       string  `json:"version"`
	Home          string  `json:"home"`
	PipeName      string  `json:"pipe_name"`
	UptimeSeconds int64   `json:"uptime_seconds"`
	MemoryMB      float64 `json:"memory_mb"`
	AppsCount     int     `json:"apps_count"`
	Theme         string  `json:"theme"`
	UpdateChannel string  `json:"update_channel,omitempty"`
}

type ConfigThemeParams struct {
	Theme string `json:"theme"`
}

type ConfigThemeResult struct {
	Theme string `json:"theme"`
}

// CustomDevice is a user-defined Studio preview viewport persisted in <HOME>\config.toml.
type CustomDevice struct {
	ID           string `toml:"id" json:"id"`
	Label        string `toml:"label" json:"label"`
	ShortLabel   string `toml:"short_label" json:"shortLabel"`
	Group        string `toml:"group" json:"group"`
	Width        int    `toml:"width" json:"width"`
	Height       int    `toml:"height" json:"height"`
	DPR          string `toml:"dpr" json:"dpr"`
	Unit         string `toml:"unit" json:"unit"`
	FrameStyle   string `toml:"frame_style" json:"frameStyle"`
	CornerRadius int    `toml:"corner_radius" json:"cornerRadius"`
	Tagline      string `toml:"tagline,omitempty" json:"tagline,omitempty"`
	Custom       bool   `toml:"custom" json:"custom"`
}

type CustomDevicesSaveParams struct {
	Devices []CustomDevice `json:"devices"`
}

type SecretSetParams struct {
	Provider string `json:"provider"` // e.g. "gemini", "openai", "anthropic", "ollama_url"
	Value    string `json:"value"`
}

type SecretDeleteParams struct {
	Provider string `json:"provider"`
}

type SecretStatusEntry struct {
	Provider   string `json:"provider"`
	Configured bool   `json:"configured"`
	Masked     string `json:"masked"`
	UpdatedAt  string `json:"updated_at,omitempty"`
}

type SecretStatusResult struct {
	EncryptedWithDPAPI bool                `json:"encrypted_with_dpapi"`
	Providers          []SecretStatusEntry `json:"providers"`
	Corrupted          bool                `json:"corrupted,omitempty"`
	Warning            string              `json:"warning,omitempty"`
}

type AppTag struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type AppSummary struct {
	Slug       string   `json:"slug"`
	Name       string   `json:"name"`
	StarterKit string   `json:"starter_kit"`
	SourceMode string   `json:"source_mode"` // "sample", "press_local", "wp_live"
	WPURL      string   `json:"wp_url"`
	BundleID   string   `json:"bundle_id"`
	PrimaryHex string   `json:"primary_hex"`
	Pinned     bool     `json:"pinned"`
	Locked     bool     `json:"locked"`
	Group      string   `json:"group,omitempty"`
	Tags       []AppTag `json:"tags,omitempty"`
	Screens    int      `json:"screens"`
	UpdatedAt  string   `json:"updated_at"`
	CreatedAt  string   `json:"created_at"`
}

type AppSlugParams struct {
	Slug string `json:"slug"`
}

type AppCreateParams struct {
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	StarterKit string `json:"starter_kit"`
	SourceMode string `json:"source_mode"`
	WPURL      string `json:"wp_url"`
	PressSlug  string `json:"press_slug,omitempty"`
	BundleID   string `json:"bundle_id,omitempty"`
}

type AppCloneParams struct {
	SourceSlug string `json:"source_slug"`
	TargetSlug string `json:"target_slug"`
	TargetName string `json:"target_name"`
}

type AppMetaUpdateParams struct {
	Slug   string    `json:"slug"`
	Name   *string   `json:"name,omitempty"`
	Pinned *bool     `json:"pinned,omitempty"`
	Group  *string   `json:"group,omitempty"`
	Tags   *[]AppTag `json:"tags,omitempty"`
}

type AppLockParams struct {
	Slug             string `json:"slug"`
	Locked           bool   `json:"locked"`
	CLIUserConfirmed bool   `json:"cli_user_confirmed,omitempty"`
}

type ScreenAddParams struct {
	Slug      string `json:"slug"`
	ID        string `json:"id"`
	Title     string `json:"title"`
	Icon      string `json:"icon"`
	Kind      string `json:"kind"` // "tab" or "detail"
	FromAgent bool   `json:"from_agent,omitempty"`
}

type ScreenLockParams struct {
	Slug     string `json:"slug"`
	ScreenID string `json:"screen_id"`
	Locked   bool   `json:"locked"`
}

type BlockAddParams struct {
	Slug      string         `json:"slug"`
	ScreenID  string         `json:"screen_id"`
	Type      string         `json:"type"`
	Title     string         `json:"title,omitempty"`
	Position  *int           `json:"position,omitempty"`
	Props     map[string]any `json:"props,omitempty"`
	FromAgent bool           `json:"from_agent,omitempty"`
}

type BlockUpdateParams struct {
	Slug        string         `json:"slug"`
	ScreenID    string         `json:"screen_id"`
	BlockID     string         `json:"block_id"`
	Title       *string        `json:"title,omitempty"`
	DataBinding *string        `json:"data_binding,omitempty"`
	StylePreset *string        `json:"style_preset,omitempty"`
	Accent      *string        `json:"accent,omitempty"`
	Visible     *bool          `json:"visible,omitempty"`
	Locked      *bool          `json:"locked,omitempty"`
	Action      map[string]any `json:"action,omitempty"`
	Props       map[string]any `json:"props,omitempty"`
	FromAgent   bool           `json:"from_agent,omitempty"`
}

type BlockReorderParams struct {
	Slug      string   `json:"slug"`
	ScreenID  string   `json:"screen_id"`
	BlockIDs  []string `json:"block_ids"`
	FromAgent bool     `json:"from_agent,omitempty"`
}

type BlockDeleteParams struct {
	Slug      string `json:"slug"`
	ScreenID  string `json:"screen_id"`
	BlockID   string `json:"block_id"`
	FromAgent bool   `json:"from_agent,omitempty"`
}

type ThemeUpdateParams struct {
	Slug       string `json:"slug"`
	PrimaryHex string `json:"primary_hex,omitempty"`
	Mode       string `json:"mode,omitempty"` // "light", "dark", "system"
	FontPreset string `json:"font_preset,omitempty"`
	Radius     string `json:"radius,omitempty"`
	FromAgent  bool   `json:"from_agent,omitempty"`
}

type SnapshotCreateParams struct {
	Slug  string `json:"slug"`
	Label string `json:"label"`
	Auto  bool   `json:"auto,omitempty"`
}

type SnapshotRestoreParams struct {
	Slug       string `json:"slug"`
	SnapshotID string `json:"snapshot_id"`
	FromAgent  bool   `json:"from_agent,omitempty"`
}

type ExportExpoParams struct {
	Slug       string `json:"slug"`
	OutputDir  string `json:"output_dir,omitempty"`
	IncludeCI  bool   `json:"include_ci"`
	IncludeEAS bool   `json:"include_eas"`
}

type WPURLParams struct {
	URL string `json:"url"`
}

type PreviewQRStartParams struct {
	Slug       string `json:"slug"`
	CleanCache bool   `json:"clean_cache,omitempty"`
}

type SnapshotDeleteParams struct {
	Slug       string `json:"slug"`
	SnapshotID string `json:"snapshot_id"`
}

type AppIconSetParams struct {
	Slug       string `json:"slug"`
	SourcePath string `json:"source_path"`
}

type AppScreenshotParams struct {
	Slug     string `json:"slug"`
	ScreenID string `json:"screen_id,omitempty"`
	Theme    string `json:"theme,omitempty"` // "light" or "dark"
}

type AppScreenshotPackParams struct {
	Slug  string `json:"slug"`
	Theme string `json:"theme,omitempty"`
}

type AppLogsParams struct {
	Slug   string `json:"slug"`
	Lines  int    `json:"lines,omitempty"`
	Source string `json:"source,omitempty"` // "preview", "audit", "all"
}

type AICancelParams struct {
	RequestID string `json:"request_id"`
}

type MCPEditorConnectParams struct {
	EditorID string `json:"editor_id"`
}

type BridgeGenerateParams struct {
	OutputPath string `json:"output_path,omitempty"`
}

type BridgeInstallLocalParams struct {
	PressSlug string `json:"press_slug"`
}

type ComplianceCheckParams struct {
	Slug      string `json:"slug"`
	ExportDir string `json:"export_dir,omitempty"`
}

type UpdateCheckParams struct {
	Force      bool   `json:"force,omitempty"`
	Channel    string `json:"channel,omitempty"`
	APIBaseURL string `json:"api_base_url,omitempty"`
}

type UpdateChannelSetParams struct {
	Channel string `json:"channel"`
}

type UpdateChannelResult struct {
	Channel string `json:"channel"`
}

type UpdateStageParams struct {
	ReleaseBaseURL string `json:"release_base_url,omitempty"`
	AssetName      string `json:"asset_name,omitempty"`
}

type UpdateOpenReleaseParams struct {
	URL string `json:"url,omitempty"`
}

type AndroidBuildStartParams struct {
	Slug      string `json:"slug"`
	Format    string `json:"format,omitempty"` // "apk" | "aab"
	Debug     bool   `json:"debug,omitempty"`
	ExportDir string `json:"export_dir,omitempty"`
}
