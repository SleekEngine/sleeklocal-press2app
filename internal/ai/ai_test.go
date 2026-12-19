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
