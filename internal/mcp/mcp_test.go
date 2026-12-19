package mcp

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

type stubCaller struct {
	fn func(op string, params any) (any, error)
}

func (s stubCaller) Call(ctx context.Context, op string, params any, out any) error {
	val, err := s.fn(op, params)
	if err != nil {
		return err
	}
	b, _ := json.Marshal(val)
	return json.Unmarshal(b, out)
}

func TestMCPSecretRedactionAndAILockEnforcement(t *testing.T) {
	var seenFromAgent bool
	srv := NewServer("0.1.0-alpha", stubCaller{
		fn: func(op string, params any) (any, error) {
			switch op {
			case ipc.OpAppGet:
				return map[string]any{
					"slug":            "demo",
					"api_key":         "sk-supersecret1234567890abcdef",
					"consumer_secret": "cs_0123456789abcdef0123456789abcdef01234567",
				}, nil
			case ipc.OpBlockUpdate:
				p := params.(ipc.BlockUpdateParams)
				seenFromAgent = p.FromAgent
				return nil, ipc.NewError(ipc.CodeProtectedScreenBlocked, "Screen is AI-Locked", "Unlock in Studio", false)
			default:
				return map[string]any{"ok": true}, nil
			}
		},
	})

	// 1. Initialize & tools/list
	initResp := srv.HandleRaw(context.Background(), []byte(`{"jsonrpc":"2.0","id":1,"method":"initialize","params":{}}`))
	if initResp == nil || initResp.Error != nil {
		t.Fatalf("initialize failed: %+v", initResp)
	}
	listResp := srv.HandleRaw(context.Background(), []byte(`{"jsonrpc":"2.0","id":2,"method":"tools/list"}`))
	if listResp == nil || listResp.Error != nil {
		t.Fatalf("tools/list failed: %+v", listResp)
	}

	// 2. Secret redaction check on app_get
	getResp := srv.HandleRaw(context.Background(), []byte(`{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"app_get","arguments":{"slug":"demo"}}}`))
	b, _ := json.Marshal(getResp)
	if strings.Contains(string(b), "sk-supersecret") || strings.Contains(string(b), "cs_012345") {
		t.Fatalf("secret leaked through MCP response: %s", string(b))
	}
	if !strings.Contains(string(b), ipc.RedactedPlaceholder) {
		t.Fatalf("expected redaction placeholder in MCP output: %s", string(b))
	}

	// 3. AI Lock check on block_update (must set FromAgent=true and return PROTECTED_SCREEN_BLOCKED)
	updResp := srv.HandleRaw(context.Background(), []byte(`{"jsonrpc":"2.0","id":4,"method":"tools/call","params":{"name":"block_update","arguments":{"slug":"demo","screen_id":"home","block_id":"b1","title":"X"}}}`))
	if !seenFromAgent {
		t.Fatal("expected block_update via MCP to mark FromAgent=true")
	}
	ub, _ := json.Marshal(updResp)
	if !strings.Contains(string(ub), ipc.CodeProtectedScreenBlocked) {
		t.Fatalf("expected PROTECTED_SCREEN_BLOCKED, got %s", string(ub))
	}

	// 4. AI agent cannot unlock app via app_lock(locked=false)
	unlockResp := srv.HandleRaw(context.Background(), []byte(`{"jsonrpc":"2.0","id":5,"method":"tools/call","params":{"name":"app_lock","arguments":{"slug":"demo","locked":false}}}`))
	ulb, _ := json.Marshal(unlockResp)
	if !strings.Contains(string(ulb), ipc.CodeProtectedAppBlocked) {
		t.Fatalf("expected PROTECTED_APP_BLOCKED when agent tries to unlock, got %s", string(ulb))
	}

	// 5. Bridge and compliance tools dispatch cleanly
	bridgeResp := srv.HandleRaw(context.Background(), []byte(`{"jsonrpc":"2.0","id":6,"method":"tools/call","params":{"name":"bridge_generate","arguments":{}}}`))
	if bridgeResp == nil || bridgeResp.Error != nil {
		t.Fatalf("bridge_generate failed: %+v", bridgeResp)
	}
	compResp := srv.HandleRaw(context.Background(), []byte(`{"jsonrpc":"2.0","id":7,"method":"tools/call","params":{"name":"app_compliance_check","arguments":{"slug":"demo"}}}`))
	if compResp == nil || compResp.Error != nil {
		t.Fatalf("app_compliance_check failed: %+v", compResp)
	}

	// 6. Full 31-tool catalog, 10 starter kits in app_create, and all tools dispatch cleanly.
	tools := AllTools()
	if len(tools) != 31 {
		t.Fatalf("expected 31 MCP tools, got %d", len(tools))
	}
	foundCreate := false
	for _, td := range tools {
		if td.Name == "app_create" {
			foundCreate = true
			rawSchema, _ := json.Marshal(td.InputSchema)
			for _, kit := range []string{"modern-shop", "boutique-fashion", "grocery-quick-add", "news-magazine", "business-services", "blank-canvas", "restaurant-cafe", "courses-lms", "directory-listings", "podcast-audio"} {
				if !strings.Contains(string(rawSchema), kit) {
					t.Fatalf("app_create schema missing starter kit %q", kit)
				}
			}
		}
	}
	if !foundCreate {
		t.Fatal("app_create tool not found")
	}

	newToolCalls := []struct {
		name string
		args string
	}{
		{"project_status", `{}`},
		{"app_screenshot", `{"slug":"demo","screen_id":"home","theme":"dark"}`},
		{"app_logs", `{"slug":"demo","lines":20}`},
		{"preview_start", `{"slug":"demo"}`},
		{"preview_status", `{}`},
		{"preview_stop", `{}`},
		{"press_dual_status", `{}`},
		{"android_toolchain_status", `{}`},
		{"android_build_status", `{}`},
	}
	for _, tc := range newToolCalls {
		req := `{"jsonrpc":"2.0","id":100,"method":"tools/call","params":{"name":"` + tc.name + `","arguments":` + tc.args + `}}`
		resp := srv.HandleRaw(context.Background(), []byte(req))
		if resp == nil || resp.Error != nil {
			t.Fatalf("tool %s failed: %+v", tc.name, resp)
		}
	}
}

func TestMCPEditorAutoConfigAndBackup(t *testing.T) {
	home := t.TempDir()
	appData := filepath.Join(home, "AppData", "Roaming")

	// Pre-seed existing JSON (Antigravity) and TOML (Codex) files to verify .bak creation and preservation!
	agPath := filepath.Join(home, ".gemini", "antigravity", "mcp_config.json")
	if err := os.MkdirAll(filepath.Dir(agPath), 0o700); err != nil {
		t.Fatal(err)
	}
	origAG := `{"mcpServers":{"existing-server":{"command":"other","args":["run"]}}}`
	if err := os.WriteFile(agPath, []byte(origAG), 0o600); err != nil {
		t.Fatal(err)
	}

	codexPath := filepath.Join(home, ".codex", "config.toml")
	if err := os.MkdirAll(filepath.Dir(codexPath), 0o700); err != nil {
		t.Fatal(err)
	}
	origCodex := "model = \"o3\"\n"
	if err := os.WriteFile(codexPath, []byte(origCodex), 0o600); err != nil {
		t.Fatal(err)
	}

	editors := DetectEditors(home, appData)
	if len(editors) != 6 {
		t.Fatalf("expected 6 editors, got %d", len(editors))
	}

	// Connect all 6 editors safely into isolated temp dirs
	for _, id := range []string{"antigravity", "claude-code", "cursor", "vscode", "windsurf", "codex"} {
		res, err := ConnectEditor(id, `C:\Tools\slpress2app.exe`, home, appData)
		if err != nil {
			t.Fatalf("ConnectEditor(%s): %v", id, err)
		}
		if !res.Connected {
			t.Fatalf("expected Connected=true for %s", id)
		}
	}

	// Verify .bak backup created for pre-existing Antigravity and Codex files and existing config preserved
	bakAG, err := os.ReadFile(agPath + ".bak")
	if err != nil || string(bakAG) != origAG {
		t.Fatalf("expected Antigravity .bak to match original content, got err=%v", err)
	}
	newAG, _ := os.ReadFile(agPath)
	if !strings.Contains(string(newAG), "existing-server") || !strings.Contains(string(newAG), "sleeklocal-press2app") {
		t.Fatalf("Antigravity config did not preserve existing server or add sleeklocal-press2app: %s", string(newAG))
	}

	bakCodex, err := os.ReadFile(codexPath + ".bak")
	if err != nil || string(bakCodex) != origCodex {
		t.Fatalf("expected Codex .bak to match original content, got err=%v", err)
	}
	newCodex, _ := os.ReadFile(codexPath)
	if !strings.Contains(string(newCodex), "sleeklocal-press2app") || !strings.Contains(string(newCodex), `model = "o3"`) {
		t.Fatalf("Codex config did not preserve model or add sleeklocal-press2app: %s", string(newCodex))
	}

	// Re-detect must show all 6 connected!
	after := DetectEditors(home, appData)
	for _, e := range after {
		if !e.Connected {
			t.Fatalf("expected %s to report Connected=true after ConnectEditor", e.ID)
		}
	}
}
