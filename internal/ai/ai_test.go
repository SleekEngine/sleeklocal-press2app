package ai

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/project"
)

type memSecrets map[string]string

func (m memSecrets) GetSecret(provider string) (string, bool, error) {
	v, ok := m[provider]
	return v, ok && v != "", nil
}

func newTestProjectManager(t *testing.T) (*project.Manager, project.AppProject) {
	t.Helper()
	dir := t.TempDir()
	mgr := project.NewManager(dir+"/apps", dir+"/exports")
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "test-shop",
		Name:       "Test Shop",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create app: %v", err)
	}
	return mgr, proj
}

func TestAIAllFourProvidersWithHTTPTestMocks(t *testing.T) {
	mgr, _ := newTestProjectManager(t)

	// 1. Gemini mock (Plan mode -> 0 mutations!)
	var sawGeminiKey string
	geminiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawGeminiKey = r.Header.Get("x-goog-api-key")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{{
				"content": map[string]any{
					"parts": []map[string]any{{
						"text": `{"summary":"Add a promo banner to Home","steps":[{"action":"add_block","target":"home","rationale":"Highlight weekend deal"}],"ops":[{"op":"add_block","screen_id":"home","block_type":"cta_banner","title":"Gemini Promo"}]}`,
					}},
				},
			}},
		})
	}))
	defer geminiSrv.Close()

	// 2. OpenAI mock (Build mode -> creates before-ai snapshot + mutates!)
	var sawOpenAIAuth string
	openaiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawOpenAIAuth = r.Header.Get("Authorization")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{
				"message": map[string]any{
					"content": `{"summary":"Added FAQ block","ops":[{"op":"add_block","screen_id":"home","block_type":"faq_accordion","title":"OpenAI FAQ"}]}`,
				},
			}},
		})
	}))
	defer openaiSrv.Close()

	// 3. Anthropic mock (Build mode -> updates theme!)
	var sawAnthropicKey string
	anthropicSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sawAnthropicKey = r.Header.Get("x-api-key")
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"content": []map[string]any{{
				"type": "text",
				"text": `{"summary":"Switched accent to Indigo","ops":[{"op":"update_theme","primary_hex":"#4F46E5","radius":"pill"}]}`,
			}},
		})
	}))
	defer anthropicSrv.Close()

	// 4. Local Ollama mock (/api/tags model discovery + /api/chat build!)
	ollamaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/tags" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": []map[string]any{{"name": "qwen2.5-coder:7b"}, {"name": "llama3.2:latest"}},
			})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"message": map[string]any{
				"content": `{"summary":"Added Flash Sale section","ops":[{"op":"apply_preset","screen_id":"home","preset_id":"flash-sale-product-row"}]}`,
			},
		})
	}))
	defer ollamaSrv.Close()

	eng := NewEngine(mgr, memSecrets{
		"gemini":    "AIzaSyMockGeminiKey1234567890",
		"openai":    "sk-mockopenaikey1234567890abcdef",
		"anthropic": "sk-ant-mockkey1234567890abcdef",
	})
	eng.SetEndpointsForTest(ProviderEndpoints{
		GeminiBaseURL:    geminiSrv.URL,
		OpenAIBaseURL:    openaiSrv.URL,
		AnthropicBaseURL: anthropicSrv.URL,
		OllamaBaseURL:    ollamaSrv.URL,
	})

	// Test Ollama live model discovery
	disc := eng.DiscoverOllamaModels(context.Background())
	if !disc.Reachable || len(disc.Models) != 2 || disc.Models[0] != "qwen2.5-coder:7b" {
		t.Fatalf("unexpected Ollama discovery: %+v", disc)
	}

	// Test Gemini Plan mode (must NOT mutate project!)
	before, _ := mgr.Load("test-shop")
	beforeCount := len(before.Screens[0].Blocks)
	planResp, err := eng.Run(context.Background(), ChatRequest{
		Slug:     "test-shop",
		ScreenID: "home",
		Provider: "gemini",
		Mode:     "plan",
		Prompt:   "Plan a promo banner",
	})
	if err != nil {
		t.Fatalf("Gemini plan failed: %v", err)
	}
	if sawGeminiKey != "AIzaSyMockGeminiKey1234567890" {
		t.Fatalf("expected Gemini header key, got %q", sawGeminiKey)
	}
	if planResp.Plan == nil || len(planResp.Plan.Steps) != 1 || len(planResp.Plan.Ops) != 1 {
		t.Fatalf("expected structured plan, got %+v", planResp)
	}
	afterPlan, _ := mgr.Load("test-shop")
	if len(afterPlan.Screens[0].Blocks) != beforeCount {
		t.Fatal("Plan mode illegally mutated the project!")
	}

	// Test OpenAI Build mode (must create before-ai snapshot + add block + be undoable!)
	openaiResp, err := eng.Run(context.Background(), ChatRequest{
		Slug:     "test-shop",
		ScreenID: "home",
		Provider: "openai",
		Mode:     "build",
		Prompt:   "Add an FAQ section",
	})
	if err != nil {
		t.Fatalf("OpenAI build failed: %v", err)
	}
	if sawOpenAIAuth != "Bearer sk-mockopenaikey1234567890abcdef" {
		t.Fatalf("unexpected OpenAI auth header: %q", sawOpenAIAuth)
	}
	if openaiResp.SnapshotID == "" || len(openaiResp.Changes) != 1 {
		t.Fatalf("expected snapshot + 1 change, got %+v", openaiResp)
	}
	afterOpenAI, _ := mgr.Load("test-shop")
	if len(afterOpenAI.Screens[0].Blocks) != beforeCount+1 {
		t.Fatalf("expected %d blocks after OpenAI build, got %d", beforeCount+1, len(afterOpenAI.Screens[0].Blocks))
	}

	// Test Anthropic Build mode (theme update)
	anthResp, err := eng.Run(context.Background(), ChatRequest{
		Slug:     "test-shop",
		ScreenID: "home",
		Provider: "anthropic",
		Mode:     "build",
		Prompt:   "Switch brand color to Indigo",
	})
	if err != nil {
		t.Fatalf("Anthropic build failed: %v", err)
	}
	if sawAnthropicKey != "sk-ant-mockkey1234567890abcdef" {
		t.Fatalf("unexpected Anthropic key header: %q", sawAnthropicKey)
	}
	if anthResp.Project == nil || anthResp.Project.Theme.PrimaryHex != "#4F46E5" || anthResp.Project.Theme.Radius != "pill" {
		t.Fatalf("expected Indigo + pill theme, got %+v", anthResp.Project)
	}

	// Test Ollama Build mode (preset insert)
	ollamaResp, err := eng.Run(context.Background(), ChatRequest{
		Slug:     "test-shop",
		ScreenID: "home",
		Provider: "ollama",
		Mode:     "build",
		Prompt:   "Add a flash sale section",
	})
	if err != nil {
		t.Fatalf("Ollama build failed: %v", err)
	}
	if ollamaResp.Model != "qwen2.5-coder:7b" || len(ollamaResp.Changes) != 1 {
		t.Fatalf("unexpected Ollama response: %+v", ollamaResp)
	}

	// Verify snapshot undo restores pre-OpenAI state cleanly
	restored, err := mgr.RestoreSnapshot("test-shop", openaiResp.SnapshotID)
	if err != nil {
		t.Fatalf("RestoreSnapshot: %v", err)
	}
	if len(restored.Screens[0].Blocks) != beforeCount {
		t.Fatalf("expected snapshot restore to revert to %d blocks, got %d", beforeCount, len(restored.Screens[0].Blocks))
	}
}

func TestAIHardGoSideLockAntiSlopRetryCapAndCancel(t *testing.T) {
	mgr, proj := newTestProjectManager(t)

	// 1. Hard Go-side App AI Lock blocks Build even when AI proposes valid ops!
	proj.Locked = true
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}
	eng := NewEngine(mgr, memSecrets{})
	_, err := eng.Run(context.Background(), ChatRequest{
		Slug:     "test-shop",
		ScreenID: "home",
		Provider: "gemini",
		Mode:     "build",
		Prompt:   "Add an FAQ section",
	})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED, got %v", err)
	}

	// 2. Screen-level AI Lock blocks ApplyOps cleanly
	proj.Locked = false
	proj.Screens[0].Locked = true
	_ = mgr.Save(proj)
	_, _, _, err = eng.ApplyOps("test-shop", "test", []PatchOp{{Op: "add_block", ScreenID: "home", BlockType: "faq_accordion"}})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
		t.Fatalf("expected PROTECTED_SCREEN_BLOCKED, got %v", err)
	}

	// 3. Anti-Slop invalid hex & WooCommerce secret rejection
	proj.Screens[0].Locked = false
	_ = mgr.Save(proj)
	_, _, _, err = eng.ApplyOps("test-shop", "bad hex", []PatchOp{{Op: "update_theme", PrimaryHex: "not-a-hex"}})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeInvalidArgument {
		t.Fatalf("expected invalid hex rejection, got %v", err)
	}
	_, _, _, err = eng.ApplyOps("test-shop", "secret", []PatchOp{{Op: "add_block", ScreenID: "home", BlockType: "cta_banner", Title: "cs_0123456789abcdef0123456789abcdef01234567"}})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeSecretRejected {
		t.Fatalf("expected SECRET_REJECTED, got %v", err)
	}

	// 4. FixError hard retry cap at 2
	fix3, err := eng.FixError(context.Background(), FixErrorRequest{
		Slug:    "test-shop",
		Source:  "metro",
		Logs:    "Unable to resolve module foo",
		Attempt: 3,
	})
	if err != nil {
		t.Fatalf("FixError cap check failed: %v", err)
	}
	if !fix3.CapReached || fix3.CanRetry {
		t.Fatalf("expected CapReached=true CanRetry=false on attempt 3, got %+v", fix3)
	}

	// 5. Race-free Stop cancellation against a slow server
	slowSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(5 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer slowSrv.Close()

	engSlow := NewEngine(mgr, memSecrets{"gemini": "AIzaSySlowMockKey1234567890"})
	engSlow.SetEndpointsForTest(ProviderEndpoints{GeminiBaseURL: slowSrv.URL})

	go func() {
		time.Sleep(120 * time.Millisecond)
		engSlow.Cancel("req-cancel-1")
	}()

	res, err := engSlow.Run(context.Background(), ChatRequest{
		RequestID: "req-cancel-1",
		Slug:      "test-shop",
		ScreenID:  "home",
		Provider:  "gemini",
		Mode:      "build",
		Prompt:    "Refactor layout",
	})
	if err != nil {
		t.Fatalf("expected graceful cancellation without error, got %v", err)
	}
	if !res.Cancelled {
		t.Fatalf("expected Cancelled=true, got %+v", res)
	}

	// 6. Verify error redaction never leaks API keys
	errSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		_, _ = w.Write([]byte(`{"error":"bad key sk-secretleak1234567890abcdef"}`))
	}))
	defer errSrv.Close()
	engErr := NewEngine(mgr, memSecrets{"openai": "sk-secretleak1234567890abcdef"})
	engErr.SetEndpointsForTest(ProviderEndpoints{OpenAIBaseURL: errSrv.URL})
	_, err = engErr.Run(context.Background(), ChatRequest{
		Slug:     "test-shop",
		ScreenID: "home",
		Provider: "openai",
		Mode:     "plan",
		Prompt:   "Plan redesign",
	})
	if err == nil || strings.Contains(err.Error(), "sk-secretleak") {
		t.Fatalf("expected redacted error without secret leak, got %v", err)
	}
}

// Regression test for empty screen_id & reorder_blocks must never bypass screen/block AI Locks.
func TestApplyOpsEmptyScreenIDRespectsLocks(t *testing.T) {
	mgr, proj := newTestProjectManager(t)
	eng := NewEngine(mgr, memSecrets{})

	// 1. Lock screen 0 ("home") and try update_block / add_block with empty screen_id.
	proj.Screens[0].Locked = true
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}
	blkID := proj.Screens[0].Blocks[0].ID
	_, _, _, err := eng.ApplyOps("test-shop", "bypass-screen", []PatchOp{
		{Op: "update_block", ScreenID: "", BlockID: blkID, Title: "Pwned"},
	})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
		t.Fatalf("empty screen_id bypassed locked screen, got %v", err)
	}
	_, _, _, err = eng.ApplyOps("test-shop", "bypass-add", []PatchOp{
		{Op: "add_block", ScreenID: "", BlockType: "cta_banner", Title: "Sneaky"},
	})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
		t.Fatalf("empty screen_id add_block bypassed locked screen, got %v", err)
	}

	// 2. Unlock screen 0, lock only block 0 -> update_block, delete_block, and reorder_blocks must ALL be blocked!
	proj.Screens[0].Locked = false
	proj.Screens[0].Blocks[0].Locked = true
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}
	_, _, _, err = eng.ApplyOps("test-shop", "bypass-blk-update", []PatchOp{
		{Op: "update_block", ScreenID: "", BlockID: blkID, Title: "Pwned Block"},
	})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
		t.Fatalf("empty screen_id bypassed locked block update, got %v", err)
	}
	_, _, _, err = eng.ApplyOps("test-shop", "bypass-blk-delete", []PatchOp{
		{Op: "delete_block", ScreenID: "", BlockID: blkID},
	})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
		t.Fatalf("empty screen_id bypassed locked block delete, got %v", err)
	}
	if len(proj.Screens[0].Blocks) >= 2 {
		reversed := []string{proj.Screens[0].Blocks[1].ID, proj.Screens[0].Blocks[0].ID}
		_, _, _, err = eng.ApplyOps("test-shop", "bypass-reorder", []PatchOp{
			{Op: "reorder_blocks", ScreenID: "", BlockIDs: reversed},
		})
		if err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
			t.Fatalf("reorder_blocks moved a locked block, got %v", err)
		}
	}
}

// Regression test for Gemini model names are allowlisted and path-escaped.
func TestGeminiModelPathEscaped(t *testing.T) {
	badModels := []string{
		"../../v1beta/files?x=",
		"gemini/evil",
		"gemini?foo=bar",
		"gemini#frag",
		"gemini model",
	}
	for _, m := range badModels {
		if _, err := safeGeminiModelSegment(m); err == nil {
			t.Fatalf("accepted unsafe Gemini model name %q", m)
		}
	}
	if got, err := safeGeminiModelSegment("gemini-2.5-flash"); err != nil || got != "gemini-2.5-flash" {
		t.Fatalf("expected valid Gemini model to pass, got %q err=%v", got, err)
	}
}

// Regression test for TestConnection validates HTTP 200 response decodes as valid JSON.
func TestAITestConnectionRejectsTruncatedJSON(t *testing.T) {
	mgr, _ := newTestProjectManager(t)

	cases := []struct {
		name   string
		body   string
		wantOK bool
	}{
		{"truncated_json", `{"name":"Truncated"`, false},
		{"html_proxy_200", `<html><body>Captive Portal</body></html>`, false},
		{"empty_body_200", ``, false},
		{"valid_json", `{"name":"models/gemini-2.5-flash"}`, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(http.StatusOK)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			eng := NewEngine(mgr, memSecrets{"gemini": "AIzaSyTestConnKey1234567890"})
			eng.SetEndpointsForTest(ProviderEndpoints{GeminiBaseURL: srv.URL})
			resp := eng.TestConnection(context.Background(), TestConnectionRequest{
				Provider: "gemini",
				Model:    "gemini-2.5-flash",
			})
			if resp.OK != tc.wantOK {
				t.Fatalf(" regression (%s): got OK=%v (msg=%q), want OK=%v", tc.name, resp.OK, resp.Message, tc.wantOK)
			}
		})
	}
}

func TestAIFlexibleNavigationThemeAndSystemPromptSync(t *testing.T) {
	mgr, _ := newTestProjectManager(t)
	eng := NewEngine(mgr, memSecrets{})

	// 1. Verify system prompt reflects 45 blocks, canonical surface moods, 6 tab bar styles, and header/hero presets.
	sp := buildSystemPrompt("build")
	for _, needle := range []string{
		"45 total",
		"18 total",
		"category_grid",
		"image_gallery",
		"menu_list",
		"newsletter_card",
		"order_status_card",
		"before_after",
		"show_filter_sheet",
		"show_size_guide",
		"size_guide_slug",
		"points_source",
		"quick_action_grid",
		"listing_cards",
		"warm_paper",
		"midnight",
		"floating_pill",
		"active_pill",
		"top_line",
		"tabs_drawer",
		"drawer_show_categories",
		"header_style",
		"hero_style",
	} {
		if !strings.Contains(sp, needle) {
			t.Fatalf("AI system prompt missing %q", needle)
		}
	}

	// 2. Apply canonical mood + flexible menu + drawer options via ApplyOps.
	showCats := true
	drawerOn := true
	updated, _, _, err := eng.ApplyOps("test-shop", "nav-upgrade", []PatchOp{{
		Op:                   "update_theme",
		SurfaceMood:          "warm_paper",
		NavigationMode:       "tabs_drawer",
		TabBarStyle:          "floating_pill",
		TabBarSurface:        "dark",
		TabBarLabels:         "active_only",
		DrawerEnabled:        &drawerOn,
		DrawerHeaderStyle:    "profile",
		DrawerSide:           "right",
		DrawerStyle:          "scale_reveal",
		DrawerShowCategories: &showCats,
	}})
	if err != nil {
		t.Fatalf("ApplyOps flexible nav update failed: %v", err)
	}
	if updated.Theme.SurfaceMood != "warm_paper" ||
		updated.Theme.NavigationMode != "tabs_drawer" ||
		updated.Theme.TabBarStyle != "floating_pill" ||
		updated.Theme.TabBarSurface != "dark" ||
		updated.Theme.TabBarLabels != "active_only" ||
		!updated.Theme.DrawerEnabled ||
		updated.Theme.DrawerHeaderStyle != "profile" ||
		updated.Theme.DrawerSide != "right" ||
		updated.Theme.DrawerStyle != "scale_reveal" ||
		!updated.Theme.DrawerShowCategories {
		t.Fatalf("unexpected theme after AI update: %+v", updated.Theme)
	}

	// 3. Regression: drawer_enabled=false must demote tabs_drawer back to tabs!
	drawerOff := false
	demoted, _, _, err := eng.ApplyOps("test-shop", "disable-drawer", []PatchOp{{
		Op:            "update_theme",
		DrawerEnabled: &drawerOff,
	}})
	if err != nil {
		t.Fatalf("ApplyOps drawer_enabled=false failed: %v", err)
	}
	if demoted.Theme.DrawerEnabled || demoted.Theme.NavigationMode != "tabs" {
		t.Fatalf("expected drawer_enabled=false to demote tabs_drawer -> tabs, got %+v", demoted.Theme)
	}

	// 4. Legacy alias normalization (crisp -> clean, pill -> floating_pill) still succeeds cleanly.
	aliased, _, _, err := eng.ApplyOps("test-shop", "legacy-alias", []PatchOp{{
		Op:          "update_theme",
		SurfaceMood: "crisp",
		TabBarStyle: "pill",
	}})
	if err != nil {
		t.Fatalf("ApplyOps legacy alias failed: %v", err)
	}
	if aliased.Theme.SurfaceMood != "clean" || aliased.Theme.TabBarStyle != "floating_pill" {
		t.Fatalf("expected crisp->clean and pill->floating_pill, got %+v", aliased.Theme)
	}
}

func TestAIValidationParityBalancedJSONAndProviderSafety(t *testing.T) {
	mgr, proj := newTestProjectManager(t)
	eng := NewEngine(mgr, memSecrets{})

	// 1. Resolved screenID: update_block with empty screen_id targeting a block on screen 1 (NOT screen 0) MUST update screen 1.
	if len(proj.Screens) < 2 || len(proj.Screens[1].Blocks) == 0 {
		t.Fatalf("expected modern-shop starter kit to have at least 2 screens with blocks")
	}
	targetBlockID := proj.Screens[1].Blocks[0].ID
	updated, _, _, err := eng.ApplyOps("test-shop", "update screen 1 block", []PatchOp{
		{Op: "update_block", ScreenID: "", BlockID: targetBlockID, Title: "Updated On Screen 1"},
	})
	if err != nil {
		t.Fatalf("ApplyOps update_block on screen 1 failed: %v", err)
	}
	if updated.Screens[1].Blocks[0].Title != "Updated On Screen 1" {
		t.Fatalf("expected block on screen 1 updated, got %q", updated.Screens[1].Blocks[0].Title)
	}

	// 2. Plan & Apply validation parity: reserved screen IDs & unknown modules MUST be rejected in validatePatchOps.
	for _, reserved := range []string{"welcome", "legal", "index", "_layout", "+not-found"} {
		if _, err := validatePatchOps(updated, []PatchOp{{Op: "add_screen", ScreenID: reserved, ScreenTitle: reserved}}, false); err == nil {
			t.Fatalf("expected reserved screen ID %q to be rejected in Plan validation", reserved)
		}
	}
	en := true
	if _, err := validatePatchOps(updated, []PatchOp{{Op: "toggle_module", Module: "nonexistent_mod", Enabled: &en}}, false); err == nil {
		t.Fatal("expected unknown toggle_module to be rejected in Plan validation")
	}

	// 3. Balanced string-aware JSON extraction handles leading prose, stray braces, fences, and trailing prose.
	messy := "Sure! Note {draft}: here is your JSON:\n```json\n{\"summary\":\"Use {name} tag\",\"ops\":[]}\n```\nHope {this} helps!"
	extracted := extractJSONBlock(messy)
	var parsed map[string]any
	if err := json.Unmarshal([]byte(extracted), &parsed); err != nil {
		t.Fatalf("extractJSONBlock failed on messy output: got %q err=%v", extracted, err)
	}
	if parsed["summary"] != "Use {name} tag" {
		t.Fatalf("unexpected extracted summary: %+v", parsed)
	}

	// 4. OpenAI reasoning models omit temperature, Anthropic uses max_tokens=4096, Ollama skips embedding models & scrubs Basic-Auth.
	var sawOpenAIBody map[string]any
	openaiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&sawOpenAIBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"content":"{\"summary\":\"ok\",\"ops\":[]}"}}]}`))
	}))
	defer openaiSrv.Close()

	var sawAnthropicBody map[string]any
	anthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&sawAnthropicBody)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"content":[{"type":"text","text":"{\"summary\":\"ok\",\"ops\":[]}"}]}`))
	}))
	defer anthSrv.Close()

	var sawOllamaModel string
	ollamaSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/api/tags" {
			_, _ = w.Write([]byte(`{"models":[{"name":"nomic-embed-text:latest"},{"name":"bge-m3:latest"},{"name":"llama3.2:latest"}]}`))
			return
		}
		var reqBody map[string]any
		_ = json.NewDecoder(r.Body).Decode(&reqBody)
		sawOllamaModel, _ = reqBody["model"].(string)
		_, _ = w.Write([]byte(`{"message":{"content":"{\"summary\":\"ok\",\"ops\":[]}"}}`))
	}))
	defer ollamaSrv.Close()

	eng2 := NewEngine(mgr, memSecrets{
		"openai":    "sk-test-key-1234567890abcdef",
		"anthropic": "sk-ant-test-1234567890abcdef",
	})
	eng2.SetEndpointsForTest(ProviderEndpoints{
		OpenAIBaseURL:    openaiSrv.URL,
		AnthropicBaseURL: anthSrv.URL,
		OllamaBaseURL:    ollamaSrv.URL,
	})

	if _, err := eng2.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "openai", Model: "o3-mini", Mode: "plan", Prompt: "Check"}); err != nil {
		t.Fatalf("OpenAI o3-mini plan failed: %v", err)
	}
	if _, hasTemp := sawOpenAIBody["temperature"]; hasTemp {
		t.Fatalf("OpenAI reasoning model o3-mini must omit temperature, got %+v", sawOpenAIBody)
	}
	if _, err := eng2.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "anthropic", Mode: "plan", Prompt: "Check"}); err != nil {
		t.Fatalf("Anthropic plan failed: %v", err)
	}
	if mt, _ := sawAnthropicBody["max_tokens"].(float64); int(mt) != 4096 {
		t.Fatalf("expected Anthropic max_tokens=4096, got %v", sawAnthropicBody["max_tokens"])
	}
	if _, err := eng2.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "ollama", Mode: "plan", Prompt: "Check"}); err != nil {
		t.Fatalf("Ollama plan failed: %v", err)
	}
	if sawOllamaModel != "llama3.2:latest" {
		t.Fatalf("expected Ollama to skip embedding models and pick llama3.2:latest, got %q", sawOllamaModel)
	}

	// 5. Literal scrubbing of API key & Ollama Basic-Auth credentials.
	scrubbed := scrubProviderSecrets("failed calling http://alice:superSecret99@127.0.0.1:11434 with myCustomKey42", "myCustomKey42", "http://alice:superSecret99@127.0.0.1:11434")
	if strings.Contains(scrubbed, "superSecret99") || strings.Contains(scrubbed, "myCustomKey42") {
		t.Fatalf("provider secret leaked after scrubbing: %q", scrubbed)
	}
	if safeURL := sanitizeURLForDisplay("http://alice:superSecret99@127.0.0.1:11434"); strings.Contains(safeURL, "superSecret99") || strings.Contains(safeURL, "alice") {
		t.Fatalf("Ollama Basic-Auth leaked in sanitized URL: %q", safeURL)
	}

	// 6. Distinguish context.DeadlineExceeded (timeout error) from explicit user cancellation.
	timeoutSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case <-time.After(2 * time.Second):
		case <-r.Context().Done():
		}
	}))
	defer timeoutSrv.Close()
	engTimeout := NewEngine(mgr, memSecrets{"openai": "sk-test-timeout-1234567890"})
	engTimeout.SetEndpointsForTest(ProviderEndpoints{OpenAIBaseURL: timeoutSrv.URL})
	tCtx, tCancel := context.WithTimeout(context.Background(), 80*time.Millisecond)
	defer tCancel()
	tRes, tErr := engTimeout.Run(tCtx, ChatRequest{Slug: "test-shop", Provider: "openai", Mode: "plan", Prompt: "Timeout test"})
	if tErr == nil || tRes.Cancelled {
		t.Fatalf("expected timeout error (not Cancelled=true), got res=%+v err=%v", tRes, tErr)
	}
}

func TestAIBatchLockBypassAndAddBlockPositionBlocked(t *testing.T) {
	mgr, proj := newTestProjectManager(t)
	eng := NewEngine(mgr, memSecrets{})

	if len(proj.Screens[0].Blocks) < 2 {
		t.Fatalf("expected at least 2 blocks on screen 0")
	}
	unlockedFirstID := proj.Screens[0].Blocks[0].ID
	lockedSecondID := proj.Screens[0].Blocks[1].ID
	proj.Screens[0].Blocks[1].Locked = true
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}

	// 1. Batch delete_block (unlocked block 0) + reorder_blocks must be blocked because locked block 1 shifts position!
	_, _, _, err := eng.ApplyOps("test-shop", "batch-shift-bypass", []PatchOp{
		{Op: "delete_block", ScreenID: proj.Screens[0].ID, BlockID: unlockedFirstID},
		{Op: "reorder_blocks", ScreenID: proj.Screens[0].ID, BlockIDs: []string{lockedSecondID}},
	})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
		t.Fatalf("expected batch delete_block+reorder_blocks shifting locked block to be blocked, got %v", err)
	}

	// 2. add_block at position 0 before locked block 1 must be blocked!
	posZero := 0
	_, _, _, err = eng.ApplyOps("test-shop", "insert-before-locked", []PatchOp{
		{Op: "add_block", ScreenID: proj.Screens[0].ID, BlockType: "cta_banner", Title: "Inserted", Position: &posZero},
	})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
		t.Fatalf("expected add_block at position 0 before locked block to be blocked, got %v", err)
	}

	// 3. Appending a block at the end (no position) AFTER locked block 1 must still succeed!
	if _, _, _, err := eng.ApplyOps("test-shop", "append-after-locked", []PatchOp{
		{Op: "add_block", ScreenID: proj.Screens[0].ID, BlockType: "cta_banner", Title: "Footer CTA"},
	}); err != nil {
		t.Fatalf("expected appending block after locked block to succeed, got %v", err)
	}
}

func TestAIAll11ProvidersOfficialModelsReasoningAndFallbacks(t *testing.T) {
	mgr, _ := newTestProjectManager(t)

	// Verify locked latest active defaults
	if DefaultGeminiModel != "gemini-helium" {
		t.Fatalf("expected DefaultGeminiModel=gemini-helium, got %q", DefaultGeminiModel)
	}
	if DefaultOpenAIModel != "gpt-6.2-sol" {
		t.Fatalf("expected DefaultOpenAIModel=gpt-6.2-sol, got %q", DefaultOpenAIModel)
	}
	if DefaultAnthropicModel != "claude-sonnet-5-6" {
		t.Fatalf("expected DefaultAnthropicModel=claude-sonnet-5-6, got %q", DefaultAnthropicModel)
	}
	if DefaultDeepSeekModel != "deepseek-flash" || DefaultXAIModel != "grok-4.6" || DefaultMistralModel != "mistral-medium-latest" || DefaultQwenModel != "qwen-plus" || DefaultOpenRouterModel != "openrouter/auto" {
		t.Fatalf("unexpected active provider default models")
	}

	// Verify <think>...</think> stripping even when thinking block contains braces!
	cleaned := extractJSONBlock("<think>Maybe try {\"wrong\":true} first...</think>\n```json\n{\"summary\":\"Clean\",\"ops\":[]}\n```")
	if cleaned != `{"summary":"Clean","ops":[]}` {
		t.Fatalf("extractJSONBlock failed to strip <think> tag: got %q", cleaned)
	}

	// Verify Custom Provider URL security validation (HTTPS required remotely, loopback http allowed, metadata blocked)
	if _, err := ValidateCustomProviderURL("https://api.groq.com/openai/v1/chat/completions"); err != nil {
		t.Fatalf("expected valid https custom URL, got %v", err)
	}
	if got, err := ValidateCustomProviderURL("http://127.0.0.1:1234/v1/"); err != nil || got != "http://127.0.0.1:1234/v1" {
		t.Fatalf("expected valid localhost custom URL, got (%q, %v)", got, err)
	}
	for _, bad := range []string{
		"http://api.example.com/v1",
		"http://169.254.169.254/latest/meta-data",
		"https://metadata.google.internal/v1",
		"https://user:pass@api.example.com/v1",
		"ftp://api.example.com/v1",
	} {
		if _, err := ValidateCustomProviderURL(bad); err == nil {
			t.Fatalf("expected ValidateCustomProviderURL(%q) to fail, but succeeded", bad)
		}
	}

	// 1. Gemini Helium: verify thinkingConfig.thinkingLevel, omitted temperature, thought-part skipping, and live /v1beta/models discovery
	var sawGeminiBody map[string]any
	geminiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/v1beta/models") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"models": []map[string]any{
					{"name": "models/gemini-helium", "supportedGenerationMethods": []string{"generateContent"}},
					{"name": "models/gemini-4-neon", "supportedGenerationMethods": []string{"generateContent"}},
					{"name": "models/text-embedding-004", "supportedGenerationMethods": []string{"embedContent"}},
				},
			})
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&sawGeminiBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"candidates": []map[string]any{{
				"content": map[string]any{
					"parts": []map[string]any{
						{"text": `{"fake":"thought"}`, "thought": true},
						{"text": `{"summary":"Gemini Helium Plan","steps":[{"action":"update_theme","target":"theme","rationale":"Clean"}],"ops":[]}`},
					},
				},
			}},
		})
	}))
	defer geminiSrv.Close()

	// 2. OpenAI GPT-6.2-Sol: verify max_completion_tokens, reasoning_effort, omitted temperature!
	var sawOpenAIBody map[string]any
	openaiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/models") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"id": "gpt-6.2-sol"}, {"id": "gpt-6-luna"}, {"id": "text-embedding-3-large"}},
			})
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&sawOpenAIBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": `{"summary":"GPT-6 Sol Plan","steps":[],"ops":[]}`}}},
		})
	}))
	defer openaiSrv.Close()

	// 3. Anthropic Claude 5.6: verify omitted temperature & output_config.effort!
	var sawAnthBody map[string]any
	anthSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && r.URL.Path == "/v1/models" {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"id": "claude-sonnet-5-6"}, {"id": "claude-haiku-5-5"}},
			})
			return
		}
		_ = json.NewDecoder(r.Body).Decode(&sawAnthBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"stop_reason": "end_turn",
			"content": []map[string]any{
				{"type": "thinking", "text": `{"ignore":"thinking"}`},
				{"type": "text", "text": `{"summary":"Claude 5.6 Plan","steps":[],"ops":[]}`},
			},
		})
	}))
	defer anthSrv.Close()

	// 4. OpenRouter + DeepSeek + xAI + Mistral + Qwen (US region) + LM Studio (400 retry fallback!) + Custom
	var sawORHeaders http.Header
	var sawORBody, sawDSBody, sawXAIBody, sawMistralBody, sawQwenBody map[string]any
	openRouterSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		sawORHeaders = r.Header.Clone()
		_ = json.NewDecoder(r.Body).Decode(&sawORBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": `{"summary":"OR Plan","steps":[],"ops":[]}`}}},
		})
	}))
	defer openRouterSrv.Close()

	deepseekSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewDecoder(r.Body).Decode(&sawDSBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": `{"summary":"DS Plan","steps":[],"ops":[]}`}}},
		})
	}))
	defer deepseekSrv.Close()

	xaiSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewDecoder(r.Body).Decode(&sawXAIBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": `{"summary":"xAI Plan","steps":[],"ops":[]}`}}},
		})
	}))
	defer xaiSrv.Close()

	mistralSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewDecoder(r.Body).Decode(&sawMistralBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": `{"summary":"Mistral Plan","steps":[],"ops":[]}`}}},
		})
	}))
	defer mistralSrv.Close()

	qwenUSSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewDecoder(r.Body).Decode(&sawQwenBody)
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": `<think>checking layout</think>{"summary":"Qwen US Plan","steps":[],"ops":[]}`}}},
		})
	}))
	defer qwenUSSrv.Close()

	// LM Studio mock: rejects response_format with 400 on first call, succeeds on relaxed retry!
	lmAttempts := 0
	lmSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/models") {
			_ = json.NewEncoder(w).Encode(map[string]any{
				"data": []map[string]any{{"id": "qwen3-8b-instruct"}, {"id": "nomic-embed-text"}},
			})
			return
		}
		lmAttempts++
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if _, hasRF := body["response_format"]; hasRF {
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":"response_format not supported"}`))
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": `{"summary":"LM Studio Fallback Plan","steps":[],"ops":[]}`}}},
		})
	}))
	defer lmSrv.Close()

	// Custom OpenAI-compatible mock on loopback
	customSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]any{"content": `{"summary":"Custom Provider Plan","steps":[],"ops":[]}`}}},
		})
	}))
	defer customSrv.Close()

	eng := NewEngine(mgr, memSecrets{
		"gemini":       "AIzaSyMockGeminiKey1234567890",
		"openai":       "sk-mockopenaikey1234567890abcdef",
		"anthropic":    "sk-ant-mockkey1234567890abcdef",
		"openrouter":   "sk-or-v1-mock1234567890abcdef1234",
		"deepseek":     "sk-ds-mock1234567890abcdef123456",
		"xai":          "xai-mock1234567890abcdef12345678",
		"mistral":      "mistral-mock-key-1234567890abcdef",
		"qwen":         "sk-qwen-mock1234567890abcdef1234",
		"qwen_region":  "us",
		"custom_url":   customSrv.URL + "/v1",
		"custom_model": "my-local-model",
	})
	eng.SetEndpointsForTest(ProviderEndpoints{
		GeminiBaseURL:     geminiSrv.URL,
		OpenAIBaseURL:     openaiSrv.URL,
		AnthropicBaseURL:  anthSrv.URL,
		OpenRouterBaseURL: openRouterSrv.URL,
		DeepSeekBaseURL:   deepseekSrv.URL,
		XAIBaseURL:        xaiSrv.URL,
		MistralBaseURL:    mistralSrv.URL,
		QwenUSBaseURL:     qwenUSSrv.URL,
		LMStudioBaseURL:   lmSrv.URL + "/v1",
	})

	// Test live DiscoverModels filtering out embedding models
	gDisc := eng.DiscoverModels(context.Background(), "gemini")
	if !gDisc.Reachable || gDisc.DefaultModel != "gemini-helium" {
		t.Fatalf("unexpected Gemini DiscoverModels: %+v", gDisc)
	}
	for _, m := range gDisc.Models {
		if strings.Contains(m, "embedding") {
			t.Fatalf("DiscoverModels should filter out embedding models, found %q", m)
		}
	}
	lmDisc := eng.DiscoverModels(context.Background(), "lmstudio")
	if !lmDisc.Reachable || lmDisc.DefaultModel != "qwen3-8b-instruct" || len(lmDisc.Models) != 1 {
		t.Fatalf("unexpected LM Studio DiscoverModels: %+v", lmDisc)
	}

	// Execute Plan calls across all providers and assert official parameter contracts!
	if res, err := eng.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "gemini", ReasoningEffort: "high", Mode: "plan", Prompt: "Plan"}); err != nil || res.Model != "gemini-helium" || res.Summary != "Gemini Helium Plan" {
		t.Fatalf("Gemini Helium failed: res=%+v err=%v", res, err)
	}
	genCfg, _ := sawGeminiBody["generationConfig"].(map[string]any)
	if _, hasTemp := genCfg["temperature"]; hasTemp {
		t.Fatalf("Gemini Helium must omit temperature, got %+v", genCfg)
	}
	if tc, _ := genCfg["thinkingConfig"].(map[string]any); tc["thinkingLevel"] != "HIGH" {
		t.Fatalf("expected Gemini thinkingLevel=HIGH, got %+v", genCfg)
	}

	if res, err := eng.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "openai", ReasoningEffort: "medium", Mode: "plan", Prompt: "Plan"}); err != nil || res.Model != "gpt-6.2-sol" {
		t.Fatalf("OpenAI gpt-6.2-sol failed: res=%+v err=%v", res, err)
	}
	if _, hasTemp := sawOpenAIBody["temperature"]; hasTemp {
		t.Fatalf("OpenAI gpt-6.2-sol must omit temperature, got %+v", sawOpenAIBody)
	}
	if sawOpenAIBody["reasoning_effort"] != "medium" || sawOpenAIBody["max_completion_tokens"] == nil {
		t.Fatalf("expected OpenAI reasoning_effort=medium and max_completion_tokens, got %+v", sawOpenAIBody)
	}

	if res, err := eng.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "anthropic", ReasoningEffort: "low", Mode: "plan", Prompt: "Plan"}); err != nil || res.Model != "claude-sonnet-5-6" {
		t.Fatalf("Anthropic claude-sonnet-5-6 failed: res=%+v err=%v", res, err)
	}
	if _, hasTemp := sawAnthBody["temperature"]; hasTemp {
		t.Fatalf("Anthropic Claude 5.6 must omit temperature, got %+v", sawAnthBody)
	}
	if oc, _ := sawAnthBody["output_config"].(map[string]any); oc["effort"] != "low" {
		t.Fatalf("expected Anthropic output_config.effort=low, got %+v", sawAnthBody)
	}

	if _, err := eng.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "openrouter", Mode: "plan", Prompt: "Plan"}); err != nil {
		t.Fatalf("OpenRouter failed: %v", err)
	}
	if sawORHeaders.Get("X-Title") != OpenRouterTitle || sawORHeaders.Get("HTTP-Referer") != OpenRouterReferer {
		t.Fatalf("missing OpenRouter attribution headers: %+v", sawORHeaders)
	}

	if _, err := eng.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "deepseek", ReasoningEffort: "high", Mode: "plan", Prompt: "Plan"}); err != nil {
		t.Fatalf("DeepSeek failed: %v", err)
	}
	if _, hasTemp := sawDSBody["temperature"]; hasTemp || sawDSBody["reasoning_effort"] != "high" {
		t.Fatalf("unexpected DeepSeek payload: %+v", sawDSBody)
	}

	if _, err := eng.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "xai", ReasoningEffort: "medium", Mode: "plan", Prompt: "Plan"}); err != nil {
		t.Fatalf("xAI failed: %v", err)
	}
	if sawXAIBody["model"] != "grok-4.6" || sawXAIBody["reasoning_effort"] != "medium" {
		t.Fatalf("unexpected xAI payload: %+v", sawXAIBody)
	}

	if _, err := eng.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "mistral", Mode: "plan", Prompt: "Plan"}); err != nil {
		t.Fatalf("Mistral failed: %v", err)
	}
	if sawMistralBody["model"] != "mistral-medium-latest" || sawMistralBody["reasoning_effort"] != "medium" {
		t.Fatalf("unexpected Mistral payload: %+v", sawMistralBody)
	}

	if res, err := eng.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "qwen", ReasoningEffort: "medium", Mode: "plan", Prompt: "Plan"}); err != nil || res.Summary != "Qwen US Plan" {
		t.Fatalf("Qwen US region failed: res=%+v err=%v", res, err)
	}
	if sawQwenBody["enable_thinking"] != false {
		t.Fatalf("expected Qwen enable_thinking=false on balanced json_object, got %+v", sawQwenBody)
	}

	if res, err := eng.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "lmstudio", Mode: "plan", Prompt: "Plan"}); err != nil || lmAttempts != 2 || res.Summary != "LM Studio Fallback Plan" {
		t.Fatalf("LM Studio 400 fallback failed: attempts=%d res=%+v err=%v", lmAttempts, res, err)
	}

	if res, err := eng.Run(context.Background(), ChatRequest{Slug: "test-shop", Provider: "custom", Mode: "plan", Prompt: "Plan"}); err != nil || res.Model != "my-local-model" || res.Summary != "Custom Provider Plan" {
		t.Fatalf("Custom provider failed: res=%+v err=%v", res, err)
	}
}
