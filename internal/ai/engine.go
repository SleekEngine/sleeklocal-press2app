package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/project"
)

type activeCancel struct {
	token  uint64
	cancel context.CancelFunc
}

type Engine struct {
	projects   *project.Manager
	secrets    SecretReader
	httpClient *http.Client
	endpoints  ProviderEndpoints

	cancelMu  sync.Mutex
	cancelSeq uint64
	cancels   map[string]activeCancel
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
		cancels:   map[string]activeCancel{},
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
	if ep.OpenRouterBaseURL != "" {
		e.endpoints.OpenRouterBaseURL = ep.OpenRouterBaseURL
	}
	if ep.DeepSeekBaseURL != "" {
		e.endpoints.DeepSeekBaseURL = ep.DeepSeekBaseURL
	}
	if ep.XAIBaseURL != "" {
		e.endpoints.XAIBaseURL = ep.XAIBaseURL
	}
	if ep.MistralBaseURL != "" {
		e.endpoints.MistralBaseURL = ep.MistralBaseURL
	}
	if ep.QwenIntlBaseURL != "" {
		e.endpoints.QwenIntlBaseURL = ep.QwenIntlBaseURL
	}
	if ep.QwenUSBaseURL != "" {
		e.endpoints.QwenUSBaseURL = ep.QwenUSBaseURL
	}
	if ep.QwenCNBaseURL != "" {
		e.endpoints.QwenCNBaseURL = ep.QwenCNBaseURL
	}
	if ep.OllamaBaseURL != "" {
		e.endpoints.OllamaBaseURL = ep.OllamaBaseURL
	}
	if ep.LMStudioBaseURL != "" {
		e.endpoints.LMStudioBaseURL = ep.LMStudioBaseURL
	}
}

// Cancel terminates an in-flight AI request cleanly without racing against state mutations.
func (e *Engine) Cancel(requestID string) bool {
	e.cancelMu.Lock()
	entry, ok := e.cancels[requestID]
	if ok {
		delete(e.cancels, requestID)
	}
	e.cancelMu.Unlock()
	if ok && entry.cancel != nil {
		entry.cancel()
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
	e.cancelSeq++
	myToken := e.cancelSeq
	if prev, exists := e.cancels[reqID]; exists && prev.cancel != nil {
		prev.cancel()
	}
	e.cancels[reqID] = activeCancel{token: myToken, cancel: cancel}
	e.cancelMu.Unlock()
	cleanup := func() {
		e.cancelMu.Lock()
		if cur, exists := e.cancels[reqID]; exists && cur.token == myToken {
			delete(e.cancels, reqID)
		}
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
		return ChatResponse{}, ipc.NewError(ipc.CodeSecretRejected, "WooCommerce admin API keys cannot be used in AI prompts.", "Remove admin credentials from your prompt — Press2App uses your safe public store feed.", false)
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

	rawText, usedModel, callErr := e.callProvider(ctx, provider, req.Model, req.ReasoningEffort, sysPrompt, userPrompt)
	if callErr != nil {
		if errors.Is(callErr, context.DeadlineExceeded) || errors.Is(ctx.Err(), context.DeadlineExceeded) {
			return ChatResponse{}, ipc.NewError(ipc.CodeNetworkError, "AI provider request timed out.", "Retry the request or choose a faster model.", true)
		}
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
			return e.handleUnconfiguredFallback(ctx, proj, reqID, provider, usedModel, mode, screenID, prompt)
		}
		return ChatResponse{}, callErr
	}

	if err := ctx.Err(); err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return ChatResponse{}, ipc.NewError(ipc.CodeNetworkError, "AI provider request timed out.", "Retry the request or choose a faster model.", true)
		}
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
			return ChatResponse{}, ipc.NewError(ipc.CodeInternalError, "The AI assistant returned an unreadable plan. Please try again.", "Try rephrasing your request or switching AI models.", true)
		}
		if len(plan.Ops) > 0 {
			if _, err := validatePatchOps(proj, plan.Ops, false); err != nil {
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
		return ChatResponse{}, ipc.NewError(ipc.CodeInternalError, "The AI assistant returned an unreadable set of changes. Please try again.", "Try a clearer prompt or use Preview Plan first.", true)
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

	updated, snapID, changes, err := e.applyOpsWithContext(ctx, proj.Slug, prompt, buildOut.Ops)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) {
			return ChatResponse{}, ipc.NewError(ipc.CodeNetworkError, "AI provider request timed out before applying changes.", "Retry the request.", true)
		}
		if errors.Is(err, context.Canceled) {
			return ChatResponse{
				RequestID: reqID,
				Provider:  provider,
				Model:     usedModel,
				Mode:      "build",
				Summary:   "Stopped AI request before modifying project.",
				Cancelled: true,
			}, nil
		}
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
	return e.applyOpsWithContext(context.Background(), slug, promptLabel, ops)
}

func (e *Engine) applyOpsWithContext(ctx context.Context, slug, promptLabel string, ops []PatchOp) (project.AppProject, string, []AppliedChange, error) {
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
		if ctx != nil {
			if cErr := ctx.Err(); cErr != nil {
				return cErr
			}
		}
		proj, err := tx.Load()
		if err != nil {
			return err
		}

		// 1. Validate EVERY operation (including hard Go-side AI Lock on app, resolved screen, AND block!) BEFORE touching disk.
		resolvedScreenIDs, err := validatePatchOps(proj, ops, true)
		if err != nil {
			return err
		}
		if ctx != nil {
			if cErr := ctx.Err(); cErr != nil {
				return cErr
			}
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

		// 3. Apply all validated ops cleanly in-memory using the exact resolved screen IDs, then save once atomically.
		changes = make([]AppliedChange, 0, len(ops))
		for i, op := range ops {
			change, applyErr := applySingleOp(&proj, op, resolvedScreenIDs[i])
			if applyErr != nil {
				return applyErr
			}
			changes = append(changes, change)
		}
		if ctx != nil {
			if cErr := ctx.Err(); cErr != nil {
				return cErr
			}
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
	if ctx != nil {
		if err := ctx.Err(); err != nil {
			return FixErrorResponse{}, err
		}
	}
	const maxRetries = 2
	attempt := req.Attempt
	if attempt <= 0 {
		attempt = 1
	}
	if attempt > maxRetries {
		return FixErrorResponse{
			Diagnosis:    "Auto-fix retry limit reached (2 of 2 attempts).",
			PlainCause:   "Automatic error fixing is capped at 2 retries to prevent infinite loops.",
			SuggestedFix: "Check the error details, click Refresh Preview, or check your WordPress URL in 1. Connect.",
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

	raw, _, err := e.callProvider(ctx, provider, req.Model, "low", sysPrompt, userPrompt)
	if err != nil && errors.Is(err, context.Canceled) {
		return FixErrorResponse{}, context.Canceled
	}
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

func (e *Engine) handleUnconfiguredFallback(ctx context.Context, proj project.AppProject, reqID, provider, model, mode, screenID, prompt string) (ChatResponse, error) {
	setupHint := fmt.Sprintf("No %s API key saved yet. Click API Key above to add one or switch to Free Offline AI (Ollama / LM Studio).", friendlyProviderTitle(provider))
	switch provider {
	case "ollama":
		setupHint = "Free Offline AI (Ollama) is not running right now. Start Ollama on your PC or choose another AI provider."
	case "lmstudio":
		setupHint = "Free Offline AI (LM Studio) local server is not running right now. Start the Developer Server in LM Studio (localhost:1234) or choose another AI provider."
	case "custom":
		setupHint = "Add your Custom AI Provider Base URL (and API Key if remote) above before sending prompts."
	}

	ops, summary, matched := buildOfflineDeterministicOps(screenID, prompt)
	if !matched {
		return ChatResponse{
			RequestID:          reqID,
			Provider:           provider,
			Model:              model,
			Mode:               mode,
			Summary:            "Add an AI API key (or start Free Offline AI) to run custom AI prompts.",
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

	updated, snapID, changes, err := e.applyOpsWithContext(ctx, proj.Slug, prompt, ops)
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return ChatResponse{
				RequestID: reqID,
				Provider:  provider,
				Model:     "offline-deterministic",
				Mode:      "build",
				Summary:   "Stopped AI request before modifying project.",
				Cancelled: true,
			}, nil
		}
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
	case strings.Contains(lower, "floating pill"):
		return []PatchOp{{Op: "update_theme", TabBarStyle: "floating_pill"}}, "Switched bottom navigation bar to Floating Pill style.", true
	case strings.Contains(lower, "drawer") && (strings.Contains(lower, "enable") || strings.Contains(lower, "add") || strings.Contains(lower, "turn on")):
		en := true
		return []PatchOp{{Op: "update_theme", NavigationMode: "tabs_drawer", DrawerEnabled: &en}}, "Enabled slide-out navigation drawer alongside bottom tabs.", true
	case strings.Contains(lower, "quick action"):
		return []PatchOp{{Op: "add_block", ScreenID: screenID, BlockType: "quick_action_grid", Title: "Quick Actions"}}, "Added 4-column Quick Action Grid to " + screenID + ".", true
	case strings.Contains(lower, "listing"):
		return []PatchOp{{Op: "add_block", ScreenID: screenID, BlockType: "listing_cards", Title: "Featured Listings"}}, "Added Featured Listing Cards to " + screenID + ".", true
	default:
		return nil, "", false
	}
}
