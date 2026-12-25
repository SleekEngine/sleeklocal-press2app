// Package ai implements SleekLocal Press2App's built-in BYOK AI Helper orchestration engine.
// It runs strictly inside slpress2appd, reads API keys only from the Windows DPAPI SecretVault,
// never exposes plaintext keys, enforces hard Go-side AI Lock and Anti-Slop validation, and
// auto-creates restorable snapshots before any build mutation.
package ai

import "github.com/SleekEngine/sleeklocal-press2app/internal/project"

// SecretReader provides read-only daemon-internal access to DPAPI-encrypted provider credentials.
type SecretReader interface {
	GetSecret(provider string) (string, bool, error)
}

// ChatRequest invokes the built-in BYOK AI Helper in either "plan" or "build" mode.
type ChatRequest struct {
	RequestID       string `json:"request_id,omitempty"`
	Slug            string `json:"slug"`
	ScreenID        string `json:"screen_id,omitempty"`
	Provider        string `json:"provider"`                   // gemini, openai, anthropic, openrouter, deepseek, xai, mistral, qwen, ollama, lmstudio, custom
	Model           string `json:"model,omitempty"`            // optional override; uses provider default when empty
	ReasoningEffort string `json:"reasoning_effort,omitempty"` // optional: low, medium, high (defaults to balanced)
	Mode            string `json:"mode"`                       // "plan" or "build"
	Prompt          string `json:"prompt"`
}

// PlanStep describes a single human-readable planned edit before applying.
type PlanStep struct {
	Action    string `json:"action"`
	Target    string `json:"target"`
	Rationale string `json:"rationale"`
}

// AIPlan is the structured non-mutating output returned in "plan" mode.
type AIPlan struct {
	Summary string     `json:"summary"`
	Steps   []PlanStep `json:"steps"`
	Ops     []PatchOp  `json:"ops,omitempty"`
}

// PatchOp is a single validated structured mutation operation against an AppProject.
type PatchOp struct {
	Op          string         `json:"op"` // add_block, update_block, delete_block, reorder_blocks, add_screen, update_theme, toggle_module, apply_preset
	ScreenID    string         `json:"screen_id,omitempty"`
	BlockID     string         `json:"block_id,omitempty"`
	BlockType   string         `json:"block_type,omitempty"`
	Title       string         `json:"title,omitempty"`
	StylePreset string         `json:"style_preset,omitempty"`
	DataBinding string         `json:"data_binding,omitempty"`
	Accent      string         `json:"accent,omitempty"`
	Position    *int           `json:"position,omitempty"`
	BlockIDs    []string       `json:"block_ids,omitempty"`
	Props       map[string]any `json:"props,omitempty"`
	Action      map[string]any `json:"action,omitempty"`
	// add_screen fields
	ScreenTitle string `json:"screen_title,omitempty"`
	ScreenIcon  string `json:"screen_icon,omitempty"`
	ScreenKind  string `json:"screen_kind,omitempty"`
	// update_theme fields
	PrimaryHex           string `json:"primary_hex,omitempty"`
	DarkHex              string `json:"dark_hex,omitempty"`
	ThemeMode            string `json:"theme_mode,omitempty"`
	FontPreset           string `json:"font_preset,omitempty"`
	Radius               string `json:"radius,omitempty"`
	ColorStyle           string `json:"color_style,omitempty"`      // solid | gradient
	GradientEndHex       string `json:"gradient_end_hex,omitempty"` // #RRGGBB
	GradientAngle        *int   `json:"gradient_angle,omitempty"`   // 90 | 135 | 180
	SurfaceMood          string `json:"surface_mood,omitempty"`     // clean | tinted | warm_paper | midnight
	Density              string `json:"density,omitempty"`          // compact | balanced | airy
	NavigationMode       string `json:"navigation_mode,omitempty"`  // tabs | tabs_drawer | drawer_only
	TabBarStyle          string `json:"tab_bar_style,omitempty"`    // standard | floating_pill | active_pill | top_line | dot | center_action
	TabBarSurface        string `json:"tab_bar_surface,omitempty"`  // auto | dark | brand
	TabBarLabels         string `json:"tab_bar_labels,omitempty"`   // always | active_only | icons_only
	DrawerEnabled        *bool  `json:"drawer_enabled,omitempty"`
	DrawerHeaderStyle    string  `json:"drawer_header_style,omitempty"` // brand | profile
	DrawerLogoDisplay    string  `json:"drawer_logo_display,omitempty"` // logo_text | logo_only | text_only
	DrawerLogoURL        *string `json:"drawer_logo_url,omitempty"`     // optional local-asset: or https:// override
	DrawerSide           string  `json:"drawer_side,omitempty"`         // left | right
	DrawerStyle          string  `json:"drawer_style,omitempty"`        // slide_over | floating_card | scale_reveal
	DrawerShowCategories *bool   `json:"drawer_show_categories,omitempty"`
	// toggle_module fields
	Module  string `json:"module,omitempty"` // tts, barcode, biometric, haptics, sharing, push, audio, flash_list
	Enabled *bool  `json:"enabled,omitempty"`
	// apply_preset fields
	PresetID string `json:"preset_id,omitempty"`
}

// AppliedChange records one verified change applied to the project for the collapsible activity feed.
type AppliedChange struct {
	Op     string `json:"op"`
	Target string `json:"target"`
	Detail string `json:"detail"`
}

// ChatResponse is the structured result returned to the Studio AI Helper tab.
type ChatResponse struct {
	RequestID          string              `json:"request_id,omitempty"`
	Provider           string              `json:"provider"`
	Model              string              `json:"model"`
	Mode               string              `json:"mode"` // "plan" or "build"
	Summary            string              `json:"summary"`
	Plan               *AIPlan             `json:"plan,omitempty"`
	Changes            []AppliedChange     `json:"changes,omitempty"`
	SnapshotID         string              `json:"snapshot_id,omitempty"`
	Project            *project.AppProject `json:"project,omitempty"`
	UsedFallback       bool                `json:"used_fallback,omitempty"`
	NeedsConfiguration bool                `json:"needs_configuration,omitempty"`
	SetupHint          string              `json:"setup_hint,omitempty"`
	Cancelled          bool                `json:"cancelled,omitempty"`
}

// ApplyPlanRequest executes a previously reviewed plan's ops atomically with pre-edit snapshot & AI Lock checks.
type ApplyPlanRequest struct {
	Slug  string    `json:"slug"`
	Label string    `json:"label,omitempty"`
	Ops   []PatchOp `json:"ops"`
}

// FixErrorRequest asks the AI engine to diagnose redacted Metro/Connection Doctor logs (hard-capped at 2 retries).
type FixErrorRequest struct {
	Slug     string `json:"slug"`
	Provider string `json:"provider,omitempty"`
	Model    string `json:"model,omitempty"`
	Source   string `json:"source"` // "metro", "doctor", "export"
	Logs     string `json:"logs"`
	Attempt  int    `json:"attempt"` // 1 or 2; >2 rejected cleanly
}

// FixErrorResponse returns a plain-English diagnosis and optional safe remediation action.
type FixErrorResponse struct {
	Diagnosis    string `json:"diagnosis"`
	PlainCause   string `json:"plain_cause"`
	SuggestedFix string `json:"suggested_fix"`
	SafeAction   string `json:"safe_action"` // "restart_clean", "install_node", "check_wp_url", "manual"
	RetryCount   int    `json:"retry_count"`
	MaxRetries   int    `json:"max_retries"`
	CanRetry     bool   `json:"can_retry"`
	Provider     string `json:"provider"`
	UsedFallback bool   `json:"used_fallback,omitempty"`
	CapReached   bool   `json:"cap_reached,omitempty"`
}

// TestConnectionRequest verifies a configured DPAPI provider key or local/custom endpoint.
type TestConnectionRequest struct {
	Provider string `json:"provider"`
	Model    string `json:"model,omitempty"`
}

// TestConnectionResponse reports live connectivity status without ever exposing secrets.
type TestConnectionResponse struct {
	Provider   string   `json:"provider"`
	OK         bool     `json:"ok"`
	Model      string   `json:"model,omitempty"`
	Models     []string `json:"models,omitempty"`
	LatencyMS  int64    `json:"latency_ms"`
	Message    string   `json:"message"`
	Configured bool     `json:"configured"`
}

// DiscoverModelsRequest queries live available models for any supported AI provider.
type DiscoverModelsRequest struct {
	Provider string `json:"provider"`
}

// DiscoverModelsResponse returns live discovered models plus verified active curated defaults.
type DiscoverModelsResponse struct {
	Provider      string   `json:"provider"`
	URL           string   `json:"url,omitempty"`
	DefaultModel  string   `json:"default_model"`
	Reachable     bool     `json:"reachable"`
	Configured    bool     `json:"configured"`
	Models        []string `json:"models"`
	CuratedModels []string `json:"curated_models,omitempty"`
	Message       string   `json:"message,omitempty"`
}

// OllamaModelsResponse returns discovered models from local Ollama GET /api/tags.
type OllamaModelsResponse struct {
	URL       string   `json:"url"`
	Reachable bool     `json:"reachable"`
	Models    []string `json:"models"`
	Message   string   `json:"message,omitempty"`
}
