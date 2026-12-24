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

	// 6. Full 42-tool catalog, all 20 starter kits in app_create, 39 blocks in block_add, canonical theme_update fields, and all tools dispatch cleanly.
	tools := AllTools()
	if len(tools) != 42 {
		t.Fatalf("expected 42 MCP tools, got %d", len(tools))
	}
	foundCreate := false
	foundBlockAdd := false
	foundThemeUpdate := false
	for _, td := range tools {
		rawSchema, _ := json.Marshal(td.InputSchema)
		switch td.Name {
		case "app_create":
			foundCreate = true
			for _, kit := range []string{
				"blank-canvas", "modern-shop", "boutique-fashion", "grocery-quick-add",
				"news-magazine", "business-services", "restaurant-cafe", "courses-lms",
				"directory-listings", "podcast-audio", "salon-spa-booking", "fitness-gym-club",
				"events-tickets", "travel-hotel-guide", "community-club", "nonprofit-charity",
				"auto-motors", "agency-portfolio", "electronics-megastore", "local-services-marketplace",
			} {
				if !strings.Contains(string(rawSchema), kit) {
					t.Fatalf("app_create schema missing starter kit %q", kit)
				}
			}
		case "block_add":
			foundBlockAdd = true
			for _, needle := range []string{"45", "category_grid", "image_gallery", "menu_list", "newsletter_card", "order_status_card", "before_after", "show_filter_sheet", "show_size_guide", "size_guide_slug", "points_source", "quick_action_grid", "listing_cards", "header_style", "hero_style", "pagination_style", "cpt_slug", "sync_orders"} {
				if !strings.Contains(string(rawSchema), needle) {
					t.Fatalf("block_add schema missing %q", needle)
				}
			}
		case "theme_update":
			foundThemeUpdate = true
			for _, needle := range []string{"warm_paper", "midnight", "floating_pill", "navigation_mode", "tab_bar_surface", "tab_bar_labels", "drawer_header_style", "drawer_logo_display", "drawer_logo_url", "drawer_side", "drawer_style", "drawer_show_categories"} {
				if !strings.Contains(string(rawSchema), needle) {
					t.Fatalf("theme_update schema missing %q", needle)
				}
			}
		}
	}
	if !foundCreate || !foundBlockAdd || !foundThemeUpdate {
		t.Fatalf("expected app_create, block_add, and theme_update tools in catalog")
	}

	newToolCalls := []struct {
		name string
		args string
	}{
		{"project_status", `{}`},
		{"catalog_list", `{}`},
		{"preset_apply", `{"slug":"demo","screen_id":"home","preset_id":"flash-sale-product-row"}`},
		{"tabs_update", `{"slug":"demo","bottom_tabs":[{"screen_id":"home","label":"Home","icon":"home"}]}`},
		{"system_screens_update", `{"slug":"demo","system_screens":{"splash":{"loader":"dots"}}}`},
		{"app_screenshot", `{"slug":"demo","screen_id":"home","theme":"dark"}`},
		{"app_logs", `{"slug":"demo","lines":20}`},
		{"preview_start", `{"slug":"demo"}`},
		{"preview_status", `{}`},
		{"preview_stop", `{}`},
		{"press_dual_status", `{}`},
		{"android_toolchain_status", `{}`},
		{"android_build_status", `{}`},
		{"cloud_account_status", `{}`},
		{"cloud_build_status", `{}`},
		{"wp_legal_discover", `{"url":"https://example.com"}`},
		{"template_list", `{}`},
		{"template_save", `{"app_slug":"demo","name":"My Kit"}`},
		{"template_export", `{"slug":"my-kit"}`},
		{"media_list", `{"slug":"demo"}`},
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
	if len(editors) != 9 {
		t.Fatalf("expected 9 editors, got %d", len(editors))
	}

	// Connect all 9 editors safely into isolated temp dirs
	for _, id := range []string{"antigravity", "claude-code", "claude-desktop", "cursor", "vscode", "windsurf", "kiro", "codex", "gemini-cli"} {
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

	// Re-detect must show all 9 connected!
	after := DetectEditors(home, appData)
	for _, e := range after {
		if !e.Connected {
			t.Fatalf("expected %s to report Connected=true after ConnectEditor", e.ID)
		}
	}
}

func TestMCPEditorJSONCBOMTrailingCommasAndNullDoc(t *testing.T) {
	home := t.TempDir()
	appData := filepath.Join(home, "AppData", "Roaming")

	// 1. VS Code config with UTF-8 BOM, // comments, /* block */ comments, trailing commas, and https:// inside strings.
	vsPath := filepath.Join(appData, "Code", "User", "mcp.json")
	if err := os.MkdirAll(filepath.Dir(vsPath), 0o700); err != nil {
		t.Fatal(err)
	}
	jsoncBody := "\xEF\xBB\xBF" + `{
  // Leading line comment
  "servers": {
    /* Existing remote server with https:// inside quotes */
    "docs-server": {
      "url": "https://docs.example.com/mcp", // inline comment
    },
  },
}
`
	if err := os.WriteFile(vsPath, []byte(jsoncBody), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := ConnectEditor("vscode", `C:\Tools\slpress2app.exe`, home, appData); err != nil {
		t.Fatalf("ConnectEditor(vscode) failed on JSONC+BOM config: %v", err)
	}
	rawVS, err := os.ReadFile(vsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(rawVS), "https://docs.example.com/mcp") {
		t.Fatalf("JSONC parser mangled https:// URL inside string: %s", string(rawVS))
	}
	if !strings.Contains(string(rawVS), "sleeklocal-press2app") {
		t.Fatalf("expected sleeklocal-press2app written to VS Code config: %s", string(rawVS))
	}

	// Verify DetectEditors parses JSONC with BOM and comments when checking connected status.
	jsoncConnected := "\xEF\xBB\xBF" + `{
  // Connected server comment
  "servers": {
    "sleeklocal-press2app": {
      "type": "stdio",
      "command": "C:\\Tools\\slpress2app.exe",
      "args": ["mcp",],
    },
  },
}`
	if err := os.WriteFile(vsPath, []byte(jsoncConnected), 0o600); err != nil {
		t.Fatal(err)
	}
	editors := DetectEditors(home, appData)
	vsConnected := false
	for _, ed := range editors {
		if ed.ID == "vscode" {
			vsConnected = ed.Connected
		}
	}
	if !vsConnected {
		t.Fatal("expected DetectEditors to recognize JSONC+BOM connected VS Code config")
	}

	// 2. JSON literal "null" in an existing config file must NOT panic.
	cursorPath := filepath.Join(home, ".cursor", "mcp.json")
	if err := os.MkdirAll(filepath.Dir(cursorPath), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(cursorPath, []byte("null\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	res, err := ConnectEditor("cursor", `C:\Tools\slpress2app.exe`, home, appData)
	if err != nil || !res.Connected {
		t.Fatalf("ConnectEditor(cursor) failed on JSON null file: res=%+v err=%v", res, err)
	}
}

func TestMCPAppLockInspectModeAndUnlockGuard(t *testing.T) {
	caller := stubCaller{
		fn: func(op string, params any) (any, error) {
			if op == ipc.OpAppGet {
				return map[string]any{"slug": "demo", "locked": true}, nil
			}
			if op == ipc.OpAppLock {
				return map[string]any{"slug": "demo", "locked": true}, nil
			}
			return map[string]any{"ok": true}, nil
		},
	}
	srv := NewServer("test", caller)

	// 1. Omitting `locked` inspects lock status cleanly without returning PROTECTED_APP_BLOCKED.
	inspectReq := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"app_lock","arguments":{"slug":"demo"}}}`
	inspectResp := srv.HandleRaw(context.Background(), []byte(inspectReq))
	if inspectResp == nil || inspectResp.Error != nil {
		t.Fatalf("expected inspect app_lock to succeed, got %+v", inspectResp)
	}
	b, _ := json.Marshal(inspectResp.Result)
	if strings.Contains(string(b), `"isError":true`) || !strings.Contains(string(b), `\"locked\":true`) {
		t.Fatalf("expected inspect app_lock result with locked:true, got %s", string(b))
	}

	// 2. Explicit locked:false MUST still be refused with PROTECTED_APP_BLOCKED.
	unlockReq := `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"app_lock","arguments":{"slug":"demo","locked":false}}}`
	unlockResp := srv.HandleRaw(context.Background(), []byte(unlockReq))
	ub, _ := json.Marshal(unlockResp.Result)
	if !strings.Contains(string(ub), `"isError":true`) || !strings.Contains(string(ub), ipc.CodeProtectedAppBlocked) {
		t.Fatalf("expected locked:false to return PROTECTED_APP_BLOCKED, got %s", string(ub))
	}

	// 3. Explicit locked:true succeeds and forwards OpAppLock.
	lockReq := `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"app_lock","arguments":{"slug":"demo","locked":true}}}`
	lockResp := srv.HandleRaw(context.Background(), []byte(lockReq))
	lb, _ := json.Marshal(lockResp.Result)
	if strings.Contains(string(lb), `"isError":true`) {
		t.Fatalf("expected locked:true to succeed, got %s", string(lb))
	}
}
