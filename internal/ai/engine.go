package ai

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/project"
)

var (
	hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

// Engine orchestrates built-in BYOK AI Helper requests inside slpress2appd.
type Engine struct {
	projects   *project.Manager
	secrets    SecretReader
	httpClient *http.Client
	endpoints  ProviderEndpoints

	cancelMu sync.Mutex
	cancels  map[string]context.CancelFunc
}

// NewEngine creates a BYOK AI Engine wired to project.Manager and DPAPI SecretVault.
func NewEngine(projects *project.Manager, secrets SecretReader) *Engine {
	return &Engine{
		projects: projects,
		secrets:  secrets,
		httpClient: &http.Client{
			Timeout: 45 * time.Second,
		},
		endpoints: defaultEndpoints(),
		cancels:   map[string]context.CancelFunc{},
	}
}

// SetEndpointsForTest overrides provider API base URLs (used in httptest.Server unit tests).
func (e *Engine) SetEndpointsForTest(ep ProviderEndpoints) {
	if ep.GeminiBaseURL != "" {
		e.endpoints.GeminiBaseURL = ep.GeminiBaseURL
	}
	if ep.OpenAIBaseURL != "" {
		e.endpoints.OpenAIBaseURL = ep.OpenAIBaseURL
	}
	if ep.AnthropicBaseURL != "" {
		e.endpoints.AnthropicBaseURL = ep.AnthropicBaseURL
	}
	if ep.OllamaBaseURL != "" {
		e.endpoints.OllamaBaseURL = ep.OllamaBaseURL
	}
}

// Cancel terminates an in-flight AI request cleanly without racing against state mutations.
func (e *Engine) Cancel(requestID string) bool {
	e.cancelMu.Lock()
	cancel, ok := e.cancels[requestID]
	if ok {
		delete(e.cancels, requestID)
	}
	e.cancelMu.Unlock()
	if ok && cancel != nil {
		cancel()
		return true
	}
	return false
}

func (e *Engine) trackRequest(parent context.Context, reqID string) (string, context.Context, func()) {
	if strings.TrimSpace(reqID) == "" {
		reqID = "ai-" + randomHexBytes(4)
	}
	ctx, cancel := context.WithCancel(parent)
	e.cancelMu.Lock()
	if prev, exists := e.cancels[reqID]; exists && prev != nil {
		prev()
	}
	e.cancels[reqID] = cancel
	e.cancelMu.Unlock()
	cleanup := func() {
		e.cancelMu.Lock()
		delete(e.cancels, reqID)
		e.cancelMu.Unlock()
		cancel()
	}
	return reqID, ctx, cleanup
}

// Run executes a Plan or Build AI Helper request against a project.
func (e *Engine) Run(parentCtx context.Context, req ChatRequest) (ChatResponse, error) {
	prompt := strings.TrimSpace(req.Prompt)
	if prompt == "" {
		return ChatResponse{}, ipc.NewError(ipc.CodeInvalidArgument, "AI prompt cannot be empty.", "Describe the screen, block, or style change you want.", false)
	}
	if ipc.ContainsWooAdminSecret(prompt) {
		return ChatResponse{}, ipc.NewError(ipc.CodeSecretRejected, "WooCommerce ck_/cs_ admin keys are strictly prohibited in Press2App.", "Remove admin credentials from your prompt; Press2App uses public Store API.", false)
	}

	proj, err := e.projects.Load(req.Slug)
	if err != nil {
		return ChatResponse{}, err
	}

	mode := strings.ToLower(strings.TrimSpace(req.Mode))
	if mode != "plan" {
		mode = "build"
	}
	provider := normalizeProviderName(req.Provider)
	screenID := strings.TrimSpace(req.ScreenID)
	if screenID == "" && len(proj.Screens) > 0 {
		screenID = proj.Screens[0].ID
	}

	// Hard Go-side AI Lock pre-check in build mode BEFORE calling any external LLM!
	if mode == "build" {
		if err := project.CheckAgentWriteAllowed(proj, screenID, "", true); err != nil {
			return ChatResponse{}, err
		}
	}

	reqID, ctx, cleanup := e.trackRequest(parentCtx, req.RequestID)
	defer cleanup()

	sysPrompt := buildSystemPrompt(mode)
	userPrompt := buildUserContextPrompt(proj, screenID, prompt)

	rawText, usedModel, callErr := e.callProvider(ctx, provider, req.Model, sysPrompt, userPrompt)
	if callErr != nil {
		if errors.Is(callErr, context.Canceled) {
			return ChatResponse{
				RequestID: reqID,
				Provider:  provider,
				Model:     usedModel,
				Mode:      mode,
				Summary:   "Stopped AI request.",
				Cancelled: true,
			}, nil
		}
		if errors.Is(callErr, errProviderNotConfigured) {
			return e.handleUnconfiguredFallback(proj, reqID, provider, usedModel, mode, screenID, prompt)
		}
		return ChatResponse{}, callErr
	}

	if ctx.Err() != nil {
		return ChatResponse{
			RequestID: reqID,
			Provider:  provider,
			Model:     usedModel,
			Mode:      mode,
			Summary:   "Stopped AI request.",
			Cancelled: true,
		}, nil
	}

	cleanJSON := extractJSONBlock(rawText)
	if mode == "plan" {
		var plan AIPlan
		if err := json.Unmarshal([]byte(cleanJSON), &plan); err != nil {
			return ChatResponse{}, ipc.NewError(ipc.CodeInternalError, "AI returned invalid plan JSON: "+ipc.RedactString(err.Error()), "Retry or switch model.", true)
		}
		if len(plan.Ops) > 0 {
			if err := validatePatchOps(proj, plan.Ops, false); err != nil {
				return ChatResponse{}, err
			}
		}
		if strings.TrimSpace(plan.Summary) == "" {
			plan.Summary = fmt.Sprintf("Prepared %d planned step(s) for %s.", len(plan.Steps), proj.Name)
		}
		return ChatResponse{
			RequestID: reqID,
			Provider:  provider,
			Model:     usedModel,
			Mode:      "plan",
			Summary:   plan.Summary,
			Plan:      &plan,
		}, nil
	}

	// Build mode: parse structured patch operations, validate strictly in Go, snapshot, apply!
	var buildOut struct {
		Summary string    `json:"summary"`
		Ops     []PatchOp `json:"ops"`
	}
	if err := json.Unmarshal([]byte(cleanJSON), &buildOut); err != nil {
		return ChatResponse{}, ipc.NewError(ipc.CodeInternalError, "AI returned invalid patch JSON: "+ipc.RedactString(err.Error()), "Retry with a clearer prompt or try Plan mode first.", true)
	}
	if len(buildOut.Ops) == 0 {
		return ChatResponse{
			RequestID: reqID,
			Provider:  provider,
			Model:     usedModel,
			Mode:      "build",
			Summary:   nonEmptyStr(buildOut.Summary, "No structural changes were needed."),
			Project:   &proj,
		}, nil
	}

	// Ensure cancellation hasn't occurred before mutating disk state!
	if ctx.Err() != nil {
		return ChatResponse{
			RequestID: reqID,
			Provider:  provider,
			Model:     usedModel,
			Mode:      "build",
			Summary:   "Stopped AI request before modifying project.",
			Cancelled: true,
		}, nil
	}

	updated, snapID, changes, err := e.ApplyOps(proj.Slug, prompt, buildOut.Ops)
	if err != nil {
		return ChatResponse{}, err
	}
	return ChatResponse{
		RequestID:  reqID,
		Provider:   provider,
		Model:      usedModel,
		Mode:       "build",
		Summary:    nonEmptyStr(buildOut.Summary, fmt.Sprintf("Applied %d change(s).", len(changes))),
		Changes:    changes,
		SnapshotID: snapID,
		Project:    &updated,
	}, nil
}

// ApplyOps enforces Go-side AI Lock + Anti-Slop validation, creates a `before-ai:` snapshot, and applies all ops atomically under the per-slug mutex.
func (e *Engine) ApplyOps(slug, promptLabel string, ops []PatchOp) (project.AppProject, string, []AppliedChange, error) {
	if len(ops) == 0 {
		proj, err := e.projects.Load(slug)
		if err != nil {
			return project.AppProject{}, "", nil, err
		}
		return proj, "", nil, ipc.NewError(ipc.CodeInvalidArgument, "No patch operations to apply.", "", false)
	}

	var (
		saved   project.AppProject
		snapID  string
		changes []AppliedChange
	)
	err := e.projects.ApplyWithLock(slug, func(tx *project.LockedProjectTx) error {
		proj, err := tx.Load()
		if err != nil {
			return err
		}

		// 1. Validate EVERY operation (including hard Go-side AI Lock on app, resolved screen, AND block!) BEFORE touching disk.
		if err := validatePatchOps(proj, ops, true); err != nil {
			return err
		}

		// 2. Create automatic restorable snapshot BEFORE mutating.
		shortLabel := strings.TrimSpace(promptLabel)
		if len(shortLabel) > 36 {
			shortLabel = shortLabel[:36] + "..."
		}
		if shortLabel == "" {
			shortLabel = "AI build"
		}
		snapMeta, err := tx.CreateSnapshot("before-ai: "+shortLabel, true)
		if err != nil {
			return err
		}
		snapID = snapMeta.ID

		// 3. Apply all validated ops cleanly in-memory, then save once atomically.
		changes = make([]AppliedChange, 0, len(ops))
		for _, op := range ops {
			change, applyErr := applySingleOp(&proj, op)
			if applyErr != nil {
				return applyErr
			}
			changes = append(changes, change)
		}

		if err := tx.Save(proj); err != nil {
			return err
		}
		saved, err = tx.Load()
		return err
	})
	if err != nil {
		return project.AppProject{}, "", nil, err
	}
	return saved, snapID, changes, nil
}

// FixError diagnoses redacted Metro preview logs or Connection Doctor errors (hard-capped at 2 auto-retries).
func (e *Engine) FixError(ctx context.Context, req FixErrorRequest) (FixErrorResponse, error) {
	const maxRetries = 2
	attempt := req.Attempt
	if attempt <= 0 {
		attempt = 1
	}
	if attempt > maxRetries {
		return FixErrorResponse{
			Diagnosis:    "Auto-fix retry limit reached (2 of 2 attempts).",
			PlainCause:   "Automatic error fixing is capped at 2 retries to prevent infinite loops.",
			SuggestedFix: "Inspect the log tail manually, run Restart Clean, or check your WordPress URL in 1. Connect.",
			SafeAction:   "manual",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     false,
			CapReached:   true,
		}, nil
	}

	redactedLogs := ipc.RedactString(strings.TrimSpace(req.Logs))
	if len(redactedLogs) > 4000 {
		redactedLogs = redactedLogs[len(redactedLogs)-4000:]
	}
	provider := normalizeProviderName(req.Provider)

	// Try configured LLM first if available; gracefully fall back to deterministic local diagnostic analyzer!
	sysPrompt := `You diagnose Expo Go Metro preview, WordPress REST, and mobile build errors in plain English.
Return ONLY valid JSON:
{"diagnosis":"short headline","plain_cause":"1-2 calm sentences","suggested_fix":"actionable fix","safe_action":"restart_clean|install_node|check_wp_url|manual"}`
	userPrompt := fmt.Sprintf("Source: %s\nApp: %s\nRedacted logs:\n%s", req.Source, req.Slug, redactedLogs)

	raw, _, err := e.callProvider(ctx, provider, req.Model, sysPrompt, userPrompt)
	if err == nil {
		var parsed struct {
			Diagnosis    string `json:"diagnosis"`
			PlainCause   string `json:"plain_cause"`
			SuggestedFix string `json:"suggested_fix"`
			SafeAction   string `json:"safe_action"`
		}
		if json.Unmarshal([]byte(extractJSONBlock(raw)), &parsed) == nil && strings.TrimSpace(parsed.Diagnosis) != "" {
			return FixErrorResponse{
				Diagnosis:    ipc.RedactString(parsed.Diagnosis),
				PlainCause:   ipc.RedactString(parsed.PlainCause),
				SuggestedFix: ipc.RedactString(parsed.SuggestedFix),
				SafeAction:   normalizeSafeAction(parsed.SafeAction),
				RetryCount:   attempt,
				MaxRetries:   maxRetries,
				CanRetry:     attempt < maxRetries,
				Provider:     provider,
			}, nil
		}
	}

	// Deterministic offline diagnostic fallback so 1-Click Fix Error ALWAYS works even with 0 API keys!
	resp := offlineDiagnoseError(redactedLogs, req.Source, attempt, maxRetries)
	resp.Provider = provider
	resp.UsedFallback = true
	return resp, nil
}

func (e *Engine) handleUnconfiguredFallback(proj project.AppProject, reqID, provider, model, mode, screenID, prompt string) (ChatResponse, error) {
	setupHint := fmt.Sprintf("No %s key configured yet. Click Configure Key (DPAPI) above to add a free Gemini API key or start local Ollama.", provider)
	if provider == "ollama" {
		setupHint = fmt.Sprintf("Local Ollama was not reachable at %s. Start Ollama (`ollama serve`) or switch to Gemini with a free API key.", e.resolveOllamaURL())
	}

	ops, summary, matched := buildOfflineDeterministicOps(screenID, prompt)
	if !matched {
		return ChatResponse{
			RequestID:          reqID,
			Provider:           provider,
			Model:              model,
			Mode:               mode,
			Summary:            "Configure a BYOK provider key (or local Ollama) for open-ended AI prompts.",
			UsedFallback:       true,
			NeedsConfiguration: true,
			SetupHint:          setupHint,
		}, nil
	}

	if mode == "plan" {
		steps := make([]PlanStep, 0, len(ops))
		for _, op := range ops {
			steps = append(steps, PlanStep{
				Action:    op.Op,
				Target:    nonEmptyStr(op.ScreenID, "app_theme"),
				Rationale: summary,
			})
		}
		return ChatResponse{
			RequestID:    reqID,
			Provider:     provider,
			Model:        "offline-deterministic",
			Mode:         "plan",
			Summary:      summary + " (Offline quick action — add a free Gemini key or local Ollama for full LLM reasoning.)",
			Plan:         &AIPlan{Summary: summary, Steps: steps, Ops: ops},
			UsedFallback: true,
			SetupHint:    setupHint,
		}, nil
	}

	updated, snapID, changes, err := e.ApplyOps(proj.Slug, prompt, ops)
	if err != nil {
		return ChatResponse{}, err
	}
	return ChatResponse{
		RequestID:    reqID,
		Provider:     provider,
		Model:        "offline-deterministic",
		Mode:         "build",
		Summary:      summary,
		Changes:      changes,
		SnapshotID:   snapID,
		Project:      &updated,
		UsedFallback: true,
		SetupHint:    setupHint,
	}, nil
}

func buildOfflineDeterministicOps(screenID, prompt string) ([]PatchOp, string, bool) {
	lower := strings.ToLower(prompt)
	switch {
	case strings.Contains(lower, "flash sale") || strings.Contains(lower, "countdown"):
		return []PatchOp{{Op: "apply_preset", ScreenID: screenID, PresetID: "flash-sale-product-row"}}, "Added Flash Sale Countdown + Sale Picks product row.", true
	case strings.Contains(lower, "faq"):
		return []PatchOp{{Op: "add_block", ScreenID: screenID, BlockType: "faq_accordion", Title: "Frequently Asked Questions"}}, "Added FAQ Accordion block to " + screenID + ".", true
	case strings.Contains(lower, "promo") || strings.Contains(lower, "banner") || strings.Contains(lower, "offer"):
		return []PatchOp{{
			Op:          "add_block",
			ScreenID:    screenID,
			BlockType:   "cta_banner",
			Title:       "Weekend Flash Offer",
			StylePreset: "elevated",
			Props:       map[string]any{"subtitle": "Save 15% on mobile orders today.", "cta_label": "Shop Deal"},
			Action:      map[string]any{"type": "open_screen", "target": "shop"},
		}}, "Added Weekend Flash Offer promo banner to " + screenID + ".", true
	case strings.Contains(lower, "testimonial") || strings.Contains(lower, "review"):
		return []PatchOp{{Op: "apply_preset", ScreenID: screenID, PresetID: "testimonials-strip"}}, "Added Customer Testimonials strip to " + screenID + ".", true
	case strings.Contains(lower, "newsletter") || strings.Contains(lower, "lead") || strings.Contains(lower, "contact form"):
		return []PatchOp{{Op: "apply_preset", ScreenID: screenID, PresetID: "lead-newsletter-card"}}, "Added Lead / Newsletter capture card to " + screenID + ".", true
	case strings.Contains(lower, "dark mode") || strings.Contains(lower, "dark theme"):
		return []PatchOp{{Op: "update_theme", ThemeMode: "dark"}}, "Switched app default theme to Dark mode.", true
	case strings.Contains(lower, "light mode") || strings.Contains(lower, "light theme"):
		return []PatchOp{{Op: "update_theme", ThemeMode: "light"}}, "Switched app default theme to Light mode.", true
	case strings.Contains(lower, "pill") && strings.Contains(lower, "radius"):
		return []PatchOp{{Op: "update_theme", Radius: "pill"}}, "Updated card corners to Pill radius.", true
	default:
		return nil, "", false
	}
}

func resolveTargetScreenID(proj project.AppProject, op PatchOp) string {
	sid := strings.TrimSpace(op.ScreenID)
	if sid != "" {
		return sid
	}
	if op.BlockID != "" {
		for _, scr := range proj.Screens {
			for _, blk := range scr.Blocks {
				if blk.ID == op.BlockID {
					return scr.ID
				}
			}
		}
	}
	if len(proj.Screens) > 0 {
		return proj.Screens[0].ID
	}
	return ""
}

func validatePatchOps(proj project.AppProject, ops []PatchOp, enforceLock bool) error {
	validBlocks := map[string]bool{}
	for _, b := range project.BuiltInBlockCatalog() {
		validBlocks[b.Type] = true
	}
	validPresets := map[string]bool{}
	for _, p := range project.BuiltInSectionPresets() {
		validPresets[p.ID] = true
	}

	for i, op := range ops {
		targetScreenID := ""
		switch op.Op {
		case "add_block", "update_block", "delete_block", "reorder_blocks", "apply_preset":
			targetScreenID = resolveTargetScreenID(proj, op)
		default:
			targetScreenID = strings.TrimSpace(op.ScreenID)
		}

		if enforceLock {
			if err := project.CheckAgentWriteAllowed(proj, targetScreenID, op.BlockID, true); err != nil {
				return err
			}
			if op.Op == "reorder_blocks" && targetScreenID != "" {
				for _, scr := range proj.Screens {
					if scr.ID == targetScreenID {
						byID := map[string]project.Block{}
						for _, b := range scr.Blocks {
							byID[b.ID] = b
						}
						reordered := make([]project.Block, 0, len(scr.Blocks))
						seen := map[string]bool{}
						for _, id := range op.BlockIDs {
							if blk, ok := byID[id]; ok && !seen[id] {
								reordered = append(reordered, blk)
								seen[id] = true
							}
						}
						for _, b := range scr.Blocks {
							if !seen[b.ID] {
								reordered = append(reordered, b)
							}
						}
						if err := project.CheckReorderRespectsBlockLocks(scr.Blocks, reordered, scr.ID, true); err != nil {
							return err
						}
						break
					}
				}
			}
		}

		// Anti-slop secret guard across all text fields & props
		rawOp, _ := json.Marshal(op)
		if ipc.ContainsWooAdminSecret(string(rawOp)) {
			return ipc.NewError(ipc.CodeSecretRejected, "AI proposed a WooCommerce ck_/cs_ secret — blocked.", "Press2App uses Store API without admin secrets.", false)
		}

		switch op.Op {
		case "add_block":
			if !validBlocks[op.BlockType] {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d uses unknown block type %q.", i+1, op.BlockType), "Use a valid Press2App block type from the catalog.", false)
			}
			if op.Accent != "" && !hexColorRe.MatchString(op.Accent) {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d has invalid accent hex %q.", i+1, op.Accent), "Use 6-digit hex like #0284C7.", false)
			}
		case "update_block":
			if strings.TrimSpace(op.BlockID) == "" {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d update_block missing block_id.", i+1), "", false)
			}
			if op.Accent != "" && !hexColorRe.MatchString(op.Accent) {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d has invalid accent hex %q.", i+1, op.Accent), "Use 6-digit hex like #0284C7.", false)
			}
		case "delete_block":
			if strings.TrimSpace(op.BlockID) == "" {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d delete_block missing block_id.", i+1), "", false)
			}
		case "reorder_blocks":
			if len(op.BlockIDs) == 0 {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d reorder_blocks requires block_ids.", i+1), "", false)
			}
		case "add_screen":
			if strings.TrimSpace(op.ScreenTitle) == "" && strings.TrimSpace(op.Title) == "" {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d add_screen requires screen_title.", i+1), "", false)
			}
		case "update_theme":
			if op.PrimaryHex != "" && !hexColorRe.MatchString(op.PrimaryHex) {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid primary_hex %q.", i+1, op.PrimaryHex), "Use 6-digit hex like #0284C7.", false)
			}
			if op.DarkHex != "" && !hexColorRe.MatchString(op.DarkHex) {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid dark_hex %q.", i+1, op.DarkHex), "Use 6-digit hex like #38BDF8.", false)
			}
			if op.ThemeMode != "" && op.ThemeMode != "light" && op.ThemeMode != "dark" && op.ThemeMode != "system" {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid theme_mode %q.", i+1, op.ThemeMode), "Use light, dark, or system.", false)
			}
			if op.Radius != "" && op.Radius != "sharp" && op.Radius != "soft" && op.Radius != "pill" {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid radius %q.", i+1, op.Radius), "Use sharp, soft, or pill.", false)
			}
		case "toggle_module":
			if op.Enabled == nil {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d toggle_module requires enabled boolean.", i+1), "", false)
			}
		case "apply_preset":
			if !validPresets[op.PresetID] {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d unknown preset_id %q.", i+1, op.PresetID), "", false)
			}
		default:
			return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported AI patch op %q.", op.Op), "", false)
		}
	}
	return nil
}

func applySingleOp(proj *project.AppProject, op PatchOp) (AppliedChange, error) {
	findScreen := func(id string) int {
		for i, s := range proj.Screens {
			if s.ID == id {
				return i
			}
		}
		if len(proj.Screens) > 0 && id == "" {
			return 0
		}
		return -1
	}

	switch op.Op {
	case "add_block":
		sIdx := findScreen(op.ScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", op.ScreenID), "", false)
		}
		blk := project.DefaultBlockForType("blk-"+randomHexBytes(4), op.BlockType, op.Title)
		if op.StylePreset != "" {
			blk.StylePreset = op.StylePreset
		}
		if op.DataBinding != "" {
			blk.DataBinding = op.DataBinding
		}
		if op.Accent != "" {
			blk.Accent = op.Accent
		}
		if len(op.Action) > 0 {
			if t, ok := op.Action["type"].(string); ok {
				blk.Action.Type = t
			}
			if tgt, ok := op.Action["target"].(string); ok {
				blk.Action.Target = tgt
			}
		}
		if len(op.Props) > 0 {
			if blk.Props == nil {
				blk.Props = map[string]any{}
			}
			for k, v := range op.Props {
				blk.Props[k] = v
			}
		}
		blocks := proj.Screens[sIdx].Blocks
		if op.Position != nil && *op.Position >= 0 && *op.Position < len(blocks) {
			pos := *op.Position
			blocks = append(blocks[:pos], append([]project.Block{blk}, blocks[pos:]...)...)
		} else {
			blocks = append(blocks, blk)
		}
		proj.Screens[sIdx].Blocks = blocks
		return AppliedChange{Op: op.Op, Target: proj.Screens[sIdx].ID, Detail: fmt.Sprintf("Added %s (%s)", blk.Title, blk.Type)}, nil

	case "update_block":
		sIdx := findScreen(op.ScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", op.ScreenID), "", false)
		}
		for bi := range proj.Screens[sIdx].Blocks {
			if proj.Screens[sIdx].Blocks[bi].ID == op.BlockID {
				blk := proj.Screens[sIdx].Blocks[bi]
				if op.Title != "" {
					blk.Title = op.Title
				}
				if op.StylePreset != "" {
					blk.StylePreset = op.StylePreset
				}
				if op.DataBinding != "" {
					blk.DataBinding = op.DataBinding
				}
				if op.Accent != "" {
					blk.Accent = op.Accent
				}
				if len(op.Action) > 0 {
					if t, ok := op.Action["type"].(string); ok {
						blk.Action.Type = t
					}
					if tgt, ok := op.Action["target"].(string); ok {
						blk.Action.Target = tgt
					}
				}
				if len(op.Props) > 0 {
					if blk.Props == nil {
						blk.Props = map[string]any{}
					}
					for k, v := range op.Props {
						blk.Props[k] = v
					}
				}
				proj.Screens[sIdx].Blocks[bi] = blk
				return AppliedChange{Op: op.Op, Target: op.BlockID, Detail: fmt.Sprintf("Updated block %q", blk.Title)}, nil
			}
		}
		return AppliedChange{}, ipc.NewError(ipc.CodeBlockNotFound, fmt.Sprintf("Block %q not found.", op.BlockID), "", false)

	case "delete_block":
		sIdx := findScreen(op.ScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", op.ScreenID), "", false)
		}
		out := make([]project.Block, 0, len(proj.Screens[sIdx].Blocks))
		found := false
		for _, b := range proj.Screens[sIdx].Blocks {
			if b.ID == op.BlockID {
				found = true
				continue
			}
			out = append(out, b)
		}
		if !found {
			return AppliedChange{}, ipc.NewError(ipc.CodeBlockNotFound, fmt.Sprintf("Block %q not found.", op.BlockID), "", false)
		}
		proj.Screens[sIdx].Blocks = out
		return AppliedChange{Op: op.Op, Target: op.BlockID, Detail: fmt.Sprintf("Removed block %s from %s", op.BlockID, proj.Screens[sIdx].ID)}, nil

	case "reorder_blocks":
		sIdx := findScreen(op.ScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", op.ScreenID), "", false)
		}
		byID := map[string]project.Block{}
		for _, b := range proj.Screens[sIdx].Blocks {
			byID[b.ID] = b
		}
		reordered := make([]project.Block, 0, len(proj.Screens[sIdx].Blocks))
		seen := map[string]bool{}
		for _, id := range op.BlockIDs {
			if blk, ok := byID[id]; ok && !seen[id] {
				reordered = append(reordered, blk)
				seen[id] = true
			}
		}
		for _, b := range proj.Screens[sIdx].Blocks {
			if !seen[b.ID] {
				reordered = append(reordered, b)
			}
		}
		proj.Screens[sIdx].Blocks = reordered
		return AppliedChange{Op: op.Op, Target: proj.Screens[sIdx].ID, Detail: fmt.Sprintf("Reordered %d blocks", len(reordered))}, nil

	case "add_screen":
		title := nonEmptyStr(op.ScreenTitle, op.Title)
		sid := sanitizeID(nonEmptyStr(op.ScreenID, title))
		if sid == "" {
			sid = "screen_" + randomHexBytes(3)
		}
		for _, s := range proj.Screens {
			if s.ID == sid {
				sid = sid + "_" + randomHexBytes(2)
				break
			}
		}
		kind := op.ScreenKind
		if kind != "detail" {
			kind = "tab"
		}
		icon := nonEmptyStr(op.ScreenIcon, "layers")
		proj.Screens = append(proj.Screens, project.Screen{
			ID:     sid,
			Title:  title,
			Icon:   icon,
			Kind:   kind,
			Blocks: []project.Block{project.DefaultBlockForType("blk-"+randomHexBytes(4), "header", title)},
		})
		if kind == "tab" && len(proj.BottomTabs) < 5 {
			proj.BottomTabs = append(proj.BottomTabs, project.BottomTab{ScreenID: sid, Label: title, Icon: icon})
		}
		return AppliedChange{Op: op.Op, Target: sid, Detail: fmt.Sprintf("Added screen %q", title)}, nil

	case "update_theme":
		parts := []string{}
		if op.PrimaryHex != "" {
			proj.Theme.PrimaryHex = op.PrimaryHex
			proj.Publish.IconAccentHex = op.PrimaryHex
			parts = append(parts, "primary="+op.PrimaryHex)
		}
		if op.DarkHex != "" {
			proj.Theme.DarkHex = op.DarkHex
			parts = append(parts, "dark="+op.DarkHex)
		}
		if op.ThemeMode != "" {
			proj.Theme.Mode = op.ThemeMode
			parts = append(parts, "mode="+op.ThemeMode)
		}
		if op.FontPreset != "" {
			proj.Theme.FontPreset = op.FontPreset
			parts = append(parts, "font="+op.FontPreset)
		}
		if op.Radius != "" {
			proj.Theme.Radius = op.Radius
			parts = append(parts, "radius="+op.Radius)
		}
		return AppliedChange{Op: op.Op, Target: "theme", Detail: "Updated theme (" + strings.Join(parts, ", ") + ")"}, nil

	case "toggle_module":
		en := *op.Enabled
		switch strings.ToLower(strings.TrimSpace(op.Module)) {
		case "tts":
			proj.Publish.EnableTTS = en
		case "barcode":
			proj.Publish.EnableBarcode = en
		case "biometric":
			proj.Publish.EnableBiometric = en
		case "haptics":
			proj.Publish.EnableHaptics = en
		case "sharing":
			proj.Publish.EnableSharing = en
		case "push":
			proj.Publish.EnablePush = en
		case "audio":
			proj.Publish.EnableAudio = en
		case "flash_list":
			proj.Publish.EnableFlashList = en
		default:
			return AppliedChange{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown module %q.", op.Module), "", false)
		}
		return AppliedChange{Op: op.Op, Target: op.Module, Detail: fmt.Sprintf("Set %s=%t", op.Module, en)}, nil

	case "apply_preset":
		sIdx := findScreen(op.ScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", op.ScreenID), "", false)
		}
		for _, preset := range project.BuiltInSectionPresets() {
			if preset.ID == op.PresetID {
				for _, tpl := range preset.Blocks {
					b := tpl
					b.ID = "blk-" + randomHexBytes(4)
					b.Visible = true
					b.Locked = false
					proj.Screens[sIdx].Blocks = append(proj.Screens[sIdx].Blocks, b)
				}
				return AppliedChange{Op: op.Op, Target: proj.Screens[sIdx].ID, Detail: fmt.Sprintf("Inserted preset %q (%d blocks)", preset.Name, len(preset.Blocks))}, nil
			}
		}
		return AppliedChange{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Preset %q not found.", op.PresetID), "", false)
	}
	return AppliedChange{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported op %q.", op.Op), "", false)
}

func buildSystemPrompt(mode string) string {
	blockTypes := []string{}
	for _, b := range project.BuiltInBlockCatalog() {
		blockTypes = append(blockTypes, b.Type)
	}
	presetIDs := []string{}
	for _, p := range project.BuiltInSectionPresets() {
		presetIDs = append(presetIDs, p.ID)
	}
	common := fmt.Sprintf(`You are SleekLocal Press2App's built-in Native Mobile App Designer AI.
Valid block types: %s
Valid section presets: %s
Valid patch ops: add_block, update_block, delete_block, reorder_blocks, add_screen, update_theme, toggle_module, apply_preset.
Strict rules:
- NEVER include WooCommerce ck_/cs_ admin keys or secrets.
- Always use valid 6-digit hex colors (#RRGGBB).
- Respect locked apps/screens/blocks.
- Return ONLY raw JSON with no markdown fences.`, strings.Join(blockTypes, ", "), strings.Join(presetIDs, ", "))

	if mode == "plan" {
		return common + `
Output JSON schema:
{
  "summary": "1 concise sentence summarizing the plan",
  "steps": [{"action": "add_block|update_theme|...", "target": "screen_id or theme", "rationale": "short user-facing reason"}],
  "ops": [{"op": "add_block", "screen_id": "home", "block_type": "cta_banner", "title": "..."}]
}`
	}
	return common + `
Output JSON schema:
{
  "summary": "1 concise sentence describing what was changed",
  "ops": [
    {"op": "add_block", "screen_id": "home", "block_type": "cta_banner", "title": "...", "props": {"subtitle": "...", "cta_label": "..."}}
  ]
}`
}

func buildUserContextPrompt(proj project.AppProject, activeScreenID, userPrompt string) string {
	type blockBrief struct {
		ID     string `json:"id"`
		Type   string `json:"type"`
		Title  string `json:"title"`
		Locked bool   `json:"locked,omitempty"`
	}
	type screenBrief struct {
		ID     string       `json:"id"`
		Title  string       `json:"title"`
		Locked bool         `json:"locked,omitempty"`
		Blocks []blockBrief `json:"blocks"`
	}
	screens := make([]screenBrief, 0, len(proj.Screens))
	for _, s := range proj.Screens {
		blks := make([]blockBrief, 0, len(s.Blocks))
		for _, b := range s.Blocks {
			blks = append(blks, blockBrief{ID: b.ID, Type: b.Type, Title: b.Title, Locked: b.Locked})
		}
		screens = append(screens, screenBrief{ID: s.ID, Title: s.Title, Locked: s.Locked, Blocks: blks})
	}
	ctxObj := map[string]any{
		"app_name":         proj.Name,
		"starter_kit":      proj.StarterKit,
		"active_screen_id": activeScreenID,
		"theme":            proj.Theme,
		"screens":          screens,
	}
	b, _ := json.Marshal(ctxObj)
	return fmt.Sprintf("Current app context:\n%s\n\nUser request:\n%s", string(b), userPrompt)
}

func extractJSONBlock(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.IndexByte(s, '\n'); idx >= 0 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end >= 0 {
			s = s[:end]
		}
		s = strings.TrimSpace(s)
	}
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

func offlineDiagnoseError(logs, source string, attempt, maxRetries int) FixErrorResponse {
	lower := strings.ToLower(logs)
	switch {
	case strings.Contains(lower, "node.js") || strings.Contains(lower, "not recognized") || strings.Contains(lower, "enoent"):
		return FixErrorResponse{
			Diagnosis:    "Node.js or npm is missing on PATH",
			PlainCause:   "Live Expo Go QR preview needs Node.js LTS to run Metro bundler locally.",
			SuggestedFix: "Install official Node.js LTS from nodejs.org, restart Press2App, and click Start Live Phone Preview.",
			SafeAction:   "install_node",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     false,
		}
	case strings.Contains(lower, "eaddrinuse") || strings.Contains(lower, "metro") || strings.Contains(lower, "unable to resolve module") || strings.Contains(lower, "cache"):
		return FixErrorResponse{
			Diagnosis:    "Metro bundler cache or port conflict",
			PlainCause:   "Expo Metro hit a stale transform cache or busy port while bundling your preview.",
			SuggestedFix: "Click Restart Clean to clear .metro-cache without wiping node_modules and rebind a free port.",
			SafeAction:   "restart_clean",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     attempt < maxRetries,
		}
	case strings.Contains(lower, "cors") || strings.Contains(lower, "wp-json") || strings.Contains(lower, "404") || strings.Contains(lower, "connection refused") || source == "doctor":
		return FixErrorResponse{
			Diagnosis:    "WordPress REST / Store API unreachable",
			PlainCause:   "Your site did not respond cleanly to /wp-json/ or blocked cross-origin mobile requests.",
			SuggestedFix: "Verify the site URL in 1. Connect, enable Permalinks (Post name), or install the free MIT Press2App Bridge plugin.",
			SafeAction:   "check_wp_url",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     attempt < maxRetries,
		}
	default:
		return FixErrorResponse{
			Diagnosis:    "Preview bundler exited unexpectedly",
			PlainCause:   "Metro reported a runtime error during startup.",
			SuggestedFix: "Try Restart Clean (preserves node_modules) or configure a BYOK AI key for deep log analysis.",
			SafeAction:   "restart_clean",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     attempt < maxRetries,
		}
	}
}

func normalizeSafeAction(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "restart_clean", "install_node", "check_wp_url", "manual":
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return "manual"
	}
}

func nonEmptyStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return b
}

func sanitizeID(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteByte('_')
		}
	}
	return strings.Trim(b.String(), "_-")
}

func randomHexBytes(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
