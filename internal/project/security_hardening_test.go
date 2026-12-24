package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestGoogleServicesJSONValidationAndExportBlock(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "gs-sec-test",
		Name:       "GS Sec Test",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. UNC path rejected
	proj.Publish.GoogleServicesJSONPath = `\\attacker.example\share\google-services.json`
	if err := ValidateProject(&proj); err == nil {
		t.Fatal("expected UNC google_services_json_path to be rejected")
	}

	// 2. Non-.json extension rejected
	txtPath := filepath.Join(tmp, "secret.txt")
	if err := os.WriteFile(txtPath, []byte(`{"project_info":{"project_id":"demo"},"client":[{}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	proj.Publish.GoogleServicesJSONPath = txtPath
	if err := ValidateProject(&proj); err == nil {
		t.Fatal("expected non-.json google_services_json_path to be rejected")
	}

	// 3. Non-Firebase JSON rejected
	badJSON := filepath.Join(tmp, "not-firebase.json")
	if err := os.WriteFile(badJSON, []byte(`{"hello":"world"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	proj.Publish.GoogleServicesJSONPath = badJSON
	if err := ValidateProject(&proj); err == nil {
		t.Fatal("expected non-Firebase JSON to be rejected")
	}

	// 4. Oversized (> 256 KiB) JSON rejected
	bigJSON := filepath.Join(tmp, "oversized.json")
	bigContent := `{"project_info":{"project_id":"demo","pad":"` + strings.Repeat("a", 260*1024) + `"},"client":[{"client_info":{}}]}`
	if err := os.WriteFile(bigJSON, []byte(bigContent), 0o600); err != nil {
		t.Fatal(err)
	}
	proj.Publish.GoogleServicesJSONPath = bigJSON
	if err := ValidateProject(&proj); err == nil {
		t.Fatal("expected oversized google-services.json to be rejected")
	}

	// 5. PEM private key inside JSON rejected
	pemJSON := filepath.Join(tmp, "service-account.json")
	pemContent := `{"project_info":{"project_id":"demo"},"client":[{"key":"-----BEGIN PRIVATE KEY-----\nabc"}]}`
	if err := os.WriteFile(pemJSON, []byte(pemContent), 0o600); err != nil {
		t.Fatal(err)
	}
	proj.Publish.GoogleServicesJSONPath = pemJSON
	if err := ValidateProject(&proj); err == nil || ipc.AsAPIError(err).Code != ipc.CodeSecretRejected {
		t.Fatalf("expected PEM private key in google-services.json to be rejected with CodeSecretRejected, got %v", err)
	}

	// 6. Valid Firebase Android google-services.json passes validation and copies cleanly on export
	validJSON := filepath.Join(tmp, "google-services.json")
	validContent := `{"project_info":{"project_number":"123456","project_id":"demo-shop"},"client":[{"client_info":{"mobilesdk_app_id":"1:123:android:abc"}}]}`
	if err := os.WriteFile(validJSON, []byte(validContent), 0o600); err != nil {
		t.Fatal(err)
	}
	proj.Publish.GoogleServicesJSONPath = validJSON
	if err := ValidateProject(&proj); err != nil {
		t.Fatalf("expected valid Firebase google-services.json to pass, got %v", err)
	}
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(tmp, "out-expo")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: proj.Slug, OutputDir: outDir}); err != nil {
		t.Fatalf("ExportExpoProject with valid google-services.json failed: %v", err)
	}
	copied, err := os.ReadFile(filepath.Join(outDir, "google-services.json"))
	if err != nil || string(copied) != validContent {
		t.Fatalf("expected copied google-services.json to match valid fixture, err=%v", err)
	}
}

func TestURLSecretsBrandLogosAndTemplateScrubbingHardening(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "url-sec-test",
		Name:       "URL Sec Test",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. brand_logos dangerous URL rejected
	p1 := proj
	p1.Screens = append([]Screen(nil), proj.Screens...)
	p1.Screens[0].Blocks = append([]Block(nil), proj.Screens[0].Blocks...)
	p1.Screens[0].Blocks[0].Props = map[string]any{
		"brand_logos": map[string]any{"Nordic": "javascript:alert(1)"},
	}
	if err := ValidateProject(&p1); err == nil {
		t.Fatal("expected javascript: URL inside brand_logos map to be rejected")
	}

	// 2. cta_target / path / *_url / non-open_url action.target / ios_app_store_url rejected
	p2 := proj
	p2.Screens = append([]Screen(nil), proj.Screens...)
	p2.Screens[0].Blocks = append([]Block(nil), proj.Screens[0].Blocks...)
	p2.Screens[0].Blocks[0].Props = map[string]any{"cta_target": "javascript:evil()"}
	if err := ValidateProject(&p2); err == nil {
		t.Fatal("expected javascript: in cta_target to be rejected")
	}

	p3 := proj
	p3.Screens = append([]Screen(nil), proj.Screens...)
	p3.Screens[0].Blocks = append([]Block(nil), proj.Screens[0].Blocks...)
	p3.Screens[0].Blocks[0].Action = TapAction{Type: "open_screen", Target: "java\tscript:alert(1)"}
	if err := ValidateProject(&p3); err == nil {
		t.Fatal("expected control-char javascript: in non-open_url action.target to be rejected")
	}

	p4 := proj
	p4.Publish.IOSAppStoreURL = "javascript:alert(1)"
	if err := ValidateProject(&p4); err == nil {
		t.Fatal("expected javascript: in publish.ios_app_store_url to be rejected")
	}

	// 3. SupportChatURL userinfo & sensitive query params rejected
	p5 := proj
	p5.Publish.SupportChatURL = "https://user:pass@chat.example.com/widget"
	if err := ValidateProject(&p5); err == nil {
		t.Fatal("expected userinfo in support_chat_url to be rejected")
	}
	p6 := proj
	p6.Publish.SupportChatURL = "https://chat.example.com/widget?api_key=secret12345"
	if err := ValidateProject(&p6); err == nil {
		t.Fatal("expected sensitive query param in support_chat_url to be rejected")
	}

	// 4. Secret in block props rejected by ValidateProject and flagged by CheckCompliance
	p7 := proj
	p7.Screens = append([]Screen(nil), proj.Screens...)
	p7.Screens[0].Blocks = append([]Block(nil), proj.Screens[0].Blocks...)
	p7.Screens[0].Blocks[0].Props = map[string]any{"note": "gsk_abcdefghijklmnopqrstuvwxyz1234"}
	if err := ValidateProject(&p7); err == nil || ipc.AsAPIError(err).Code != ipc.CodeSecretRejected {
		t.Fatalf("expected secret in block props to be rejected with CodeSecretRejected, got %v", err)
	}
	rep := CheckCompliance(p7, "")
	secFailed := false
	for _, c := range rep.Checks {
		if c.ID == "security_build_hygiene" && c.Status == "fail" {
			secFailed = true
		}
	}
	if !secFailed {
		t.Fatal("expected CheckCompliance security_build_hygiene to fail when a secret is inside block props")
	}

	// 5. Template scrubbing strips control-char javascript:, media:, before_image_url private host, and SystemScreens Auth PII
	if got := scrubTemplateString("java\tscript:alert(1)", "", "", false); got != "" {
		t.Fatalf("expected control-char javascript: scrubbed to empty, got %q", got)
	}
	if got := scrubTemplateString("media:custom.jpg", "", "", true); got != "" {
		t.Fatalf("expected media: ref scrubbed to empty, got %q", got)
	}
	if got := scrubTemplateValue(map[string]any{
		"before_image_url": "https://private.shop.test/wp-content/a.jpg",
		"brand_logos":      map[string]any{"Acme": "https://private.shop.test/logo.png"},
	}, "", "https://private.shop.test", "private.shop.test").(map[string]any); got["before_image_url"] != "" || got["brand_logos"].(map[string]any)["Acme"] != "" {
		t.Fatalf("expected private before_image_url & brand_logos stripped, got %+v", got)
	}
}

func TestDeriveBundleIDReservedKeywordsAndIPs(t *testing.T) {
	cases := []struct {
		url  string
		slug string
		want string
	}{
		{"https://mystore.in", "my-store", "appin.mystore.app"},
		{"https://shop.new.class.com.", "my-store", "com.appclass.appnew.shop.app"},
		{"https://192.168.1.50/shop", "my-store", "com.sleeklocal.mystore"},
		{"https://[::1]/shop", "my-store", "com.sleeklocal.mystore"},
		{"https://shop.test.", "my-store", "com.sleeklocal.mystore"},
		{"https://_weird.example.org", "my-store", "org.example.weird.app"},
	}
	for _, tc := range cases {
		if got := DeriveBundleIDFromDomain(tc.url, tc.slug); got != tc.want {
			t.Fatalf("DeriveBundleIDFromDomain(%q, %q) = %q, want %q", tc.url, tc.slug, got, tc.want)
		}
	}
}

func TestAddBlockPositionLockAndSnapshotIDValidation(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "lock-pos-test",
		Name:       "Lock Pos Test",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}
	proj.Screens[0].Blocks[0].Locked = true
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}

	pos0 := 0
	if _, _, err := mgr.AddBlock(ipc.BlockAddParams{
		Slug:      proj.Slug,
		ScreenID:  proj.Screens[0].ID,
		Type:      "cta_banner",
		Title:     "Injected",
		Position:  &pos0,
		FromAgent: true,
	}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
		t.Fatalf("expected agent AddBlock at position 0 before locked block to fail with CodeProtectedScreenBlocked, got %v", err)
	}

	// Snapshot ID validation rejects empty & NTFS ADS colon
	for _, badID := range []string{"", "snap:stream", "../escape", "snap.json"} {
		if _, err := mgr.RestoreSnapshot(proj.Slug, badID); err == nil {
			t.Fatalf("expected RestoreSnapshot to reject invalid snapshotID %q", badID)
		}
		if err := mgr.DeleteSnapshot(proj.Slug, badID); err == nil {
			t.Fatalf("expected DeleteSnapshot to reject invalid snapshotID %q", badID)
		}
	}

	// DefaultBlockForType cart_summary binding
	cartBlk := DefaultBlockForType("blk-cart", "cart_summary", "")
	if cartBlk.DataBinding != "woo:cart" {
		t.Fatalf("expected DefaultBlockForType(cart_summary).DataBinding = woo:cart, got %q", cartBlk.DataBinding)
	}
}
