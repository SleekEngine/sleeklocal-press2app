package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestPerBlockSpacingExportedInExpoBlockRenderer(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "spacing-shop",
		Name:       "Spacing Shop",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if len(proj.Screens) == 0 || len(proj.Screens[0].Blocks) < 2 {
		t.Fatalf("expected starter home screen with blocks")
	}

	// Set full-bleed roomy spacing on hero block and custom mt/mb/py/px on another block
	for i := range proj.Screens[0].Blocks {
		if proj.Screens[0].Blocks[i].Type == "hero_slider" {
			if proj.Screens[0].Blocks[i].Props == nil {
				proj.Screens[0].Blocks[i].Props = map[string]any{}
			}
			proj.Screens[0].Blocks[i].Props["spacing"] = map[string]any{
				"preset":     "roomy",
				"full_bleed": true,
				"mt":         12,
				"mb":         16,
				"py":         8,
				"px":         4,
			}
			break
		}
	}
	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save: %v", err)
	}

	outDir := filepath.Join(tmp, "expo-spacing")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      "spacing-shop",
		OutputDir: outDir,
	}); err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}

	schemaRaw, err := os.ReadFile(filepath.Join(outDir, "src", "config", "app-schema.json"))
	if err != nil {
		t.Fatalf("read app-schema.json: %v", err)
	}
	if !strings.Contains(string(schemaRaw), `"full_bleed": true`) || !strings.Contains(string(schemaRaw), `"preset": "roomy"`) {
		t.Fatalf("expected spacing props preserved in app-schema.json")
	}

	rendererRaw, err := os.ReadFile(filepath.Join(outDir, "src", "components", "BlockRenderer.tsx"))
	if err != nil {
		t.Fatalf("read BlockRenderer.tsx: %v", err)
	}
	rendererSrc := string(rendererRaw)
	for _, needle := range []string{
		"getBlockSpacingStyle",
		"isBlockFullBleed",
		"marginHorizontal = -screenHorizPad",
		"paddingVertical",
		"paddingHorizontal",
		"renderStaticBlockInner",
	} {
		if !strings.Contains(rendererSrc, needle) {
			t.Fatalf("expected BlockRenderer.tsx to contain %q", needle)
		}
	}
}

func TestCustomTemplateSaveScrubListExportImportCreateDelete(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	tplDir := filepath.Join(tmp, "templates")
	mgr.SetTemplatesDir(tplDir)

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "private-client-store",
		Name:       "Private Client Store",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://secret-client.example.com",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Populate private client fields, local-asset image, private WP URL, and custom spacing.
	proj.Publish.IOSTeamID = "TEAM999999"
	proj.Publish.SupportEmail = "private-owner@secret-client.example.com"
	proj.Publish.SupportPhone = "+15559990000"
	proj.Publish.AndroidKeystorePath = `C:\private\release.jks`
	proj.Publish.EnableHaptics = true
	proj.Screens[0].Locked = true
	proj.Screens[0].Blocks[0].Locked = true
	if proj.Screens[0].Blocks[0].Props == nil {
		proj.Screens[0].Blocks[0].Props = map[string]any{}
	}
	proj.Screens[0].Blocks[0].Props["image_url"] = "local-asset:hero-private.jpg"
	proj.Screens[0].Blocks[0].Props["api_key"] = "sk-should-be-dropped-1234567890"
	proj.Screens[0].Blocks[0].Props["spacing"] = map[string]any{"preset": "roomy", "full_bleed": true}
	proj.Screens[0].Blocks[0].Action = TapAction{Type: "open_url", Target: "https://secret-client.example.com/private-promo"}
	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// 1. Save as Custom Starter Kit
	meta, err := mgr.SaveAsTemplate(ipc.TemplateSaveParams{
		AppSlug:     "private-client-store",
		Name:        "Agency Flagship Kit",
		Description: "Reusable dark-ready boutique template",
		Category:    "Commerce",
	})
	if err != nil {
		t.Fatalf("SaveAsTemplate: %v", err)
	}
	if meta.Slug != "agency-flagship-kit" {
		t.Fatalf("expected slug agency-flagship-kit, got %q", meta.Slug)
	}

	// Verify file exists under <HOME>/templates/<slug>.json and contains ZERO private URLs or secrets.
	savedPath := filepath.Join(tplDir, meta.Slug+".json")
	rawBytes, err := os.ReadFile(savedPath)
	if err != nil {
		t.Fatalf("read saved template: %v", err)
	}
	rawStr := string(rawBytes)
	for _, leaked := range []string{
		"secret-client.example.com",
		"TEAM999999",
		"private-owner@",
		"+15559990000",
		"release.jks",
		"local-asset:",
		"sk-should-be-dropped",
	} {
		if strings.Contains(rawStr, leaked) {
			t.Fatalf("saved template leaked private data %q:\n%s", leaked, rawStr)
		}
	}

	// Verify spacing & safe publish toggles were preserved and locks were cleared.
	loadedTpl, err := mgr.LoadTemplate(meta.Slug)
	if err != nil {
		t.Fatalf("LoadTemplate: %v", err)
	}
	if !loadedTpl.PublishDefaults.EnableHaptics {
		t.Fatalf("expected safe publish toggle EnableHaptics preserved")
	}
	if loadedTpl.Screens[0].Locked || loadedTpl.Screens[0].Blocks[0].Locked {
		t.Fatalf("expected screen/block locks cleared in reusable template")
	}
	if loadedTpl.Screens[0].Blocks[0].Action.Target != "/private-promo" {
		t.Fatalf("expected private host stripped to path /private-promo, got %q", loadedTpl.Screens[0].Blocks[0].Action.Target)
	}

	// 2. List templates & verify OverwriteSlug updates in-place while preserving CreatedAt
	list, err := mgr.ListTemplates()
	if err != nil || len(list) != 1 || list[0].Slug != meta.Slug {
		t.Fatalf("ListTemplates unexpected: list=%+v err=%v", list, err)
	}
	updatedMeta, err := mgr.SaveAsTemplate(ipc.TemplateSaveParams{
		AppSlug:       "private-client-store",
		Name:          "Agency Flagship Kit v2",
		Description:   "Updated in place",
		Category:      "Commerce",
		OverwriteSlug: meta.Slug,
	})
	if err != nil {
		t.Fatalf("SaveAsTemplate(OverwriteSlug): %v", err)
	}
	if updatedMeta.Slug != meta.Slug || updatedMeta.Name != "Agency Flagship Kit v2" || updatedMeta.CreatedAt != meta.CreatedAt {
		t.Fatalf("overwrite mismatch: got=%+v origCreatedAt=%s", updatedMeta, meta.CreatedAt)
	}
	listAfterUpdate, err := mgr.ListTemplates()
	if err != nil || len(listAfterUpdate) != 1 {
		t.Fatalf("expected still 1 template after overwrite, got %+v err=%v", listAfterUpdate, err)
	}

	// 3. Create new app from custom:<slug>
	derived, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "new-brand-from-kit",
		Name:       "New Brand",
		StarterKit: "custom:" + meta.Slug,
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create from custom template: %v", err)
	}
	if derived.StarterKit != "custom:"+meta.Slug || len(derived.Screens) != len(proj.Screens) {
		t.Fatalf("derived app mismatch: starter=%q screens=%d", derived.StarterKit, len(derived.Screens))
	}
	if derived.Source.WPURL != "" {
		t.Fatalf("derived app must start with clean WPURL, got %q", derived.Source.WPURL)
	}

	// 4. Export to .p2akit.json and re-import under unique slug
	exportPath := filepath.Join(tmp, "shared", "agency-kit.p2akit.json")
	expRes, err := mgr.ExportTemplateFile(meta.Slug, exportPath)
	if err != nil {
		t.Fatalf("ExportTemplateFile: %v", err)
	}
	if expRes.SizeBytes == 0 || !strings.HasSuffix(expRes.OutputPath, ".p2akit.json") {
		t.Fatalf("unexpected export result: %+v", expRes)
	}
	imported, err := mgr.ImportTemplateFile(expRes.OutputPath)
	if err != nil {
		t.Fatalf("ImportTemplateFile: %v", err)
	}
	if imported.Slug == meta.Slug {
		t.Fatalf("expected re-import to pick unique slug, got duplicate %q", imported.Slug)
	}

	// 5. Reject importing a file containing WooCommerce ck_/cs_ secrets, and scrub dangerous URL schemes
	badKitPath := filepath.Join(tmp, "shared", "bad.p2akit.json")
	badPayload, _ := json.Marshal(loadedTpl)
	badPayload = []byte(strings.Replace(string(badPayload), loadedTpl.Name, "Bad ck_0123456789abcdef0123456789abcdef", 1))
	if err := os.WriteFile(badKitPath, badPayload, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ImportTemplateFile(badKitPath); err == nil || ipc.AsAPIError(err).Code != ipc.CodeSecretRejected {
		t.Fatalf("expected SECRET_REJECTED for tainted import, got %v", err)
	}

	// Dangerous URL schemes (javascript:, data:, file:) must be stripped during import & source_kit preserved.
	xssTpl := loadedTpl
	xssTpl.Slug = "podcast-niche-kit"
	xssTpl.SourceKit = "podcast-audio"
	xssTpl.Screens[0].Blocks[0].Action = TapAction{Type: "open_url", Target: "javascript:alert(1)"}
	xssTpl.Screens[0].Blocks[0].Props["image_url"] = "data:text/html,<script>alert(1)</script>"
	xssPath := filepath.Join(tmp, "shared", "xss.p2akit.json")
	xssRaw, _ := json.Marshal(xssTpl)
	if err := os.WriteFile(xssPath, xssRaw, 0o600); err != nil {
		t.Fatal(err)
	}
	xssMeta, err := mgr.ImportTemplateFile(xssPath)
	if err != nil {
		t.Fatalf("ImportTemplateFile(xss): %v", err)
	}
	if xssMeta.SourceKit != "podcast-audio" {
		t.Fatalf("expected SourceKit podcast-audio preserved, got %q", xssMeta.SourceKit)
	}
	xssLoaded, err := mgr.LoadTemplate(xssMeta.Slug)
	if err != nil {
		t.Fatalf("LoadTemplate(xss): %v", err)
	}
	if xssLoaded.Screens[0].Blocks[0].Action.Target != "" {
		t.Fatalf("expected javascript: action target stripped, got %q", xssLoaded.Screens[0].Blocks[0].Action.Target)
	}
	if gotImg, _ := xssLoaded.Screens[0].Blocks[0].Props["image_url"].(string); gotImg != "" {
		t.Fatalf("expected data: image_url stripped, got %q", gotImg)
	}
	if err := mgr.DeleteTemplate(xssMeta.Slug); err != nil {
		t.Fatalf("DeleteTemplate(xss): %v", err)
	}

	// 6. Delete templates
	if err := mgr.DeleteTemplate(meta.Slug); err != nil {
		t.Fatalf("DeleteTemplate: %v", err)
	}
	if err := mgr.DeleteTemplate(imported.Slug); err != nil {
		t.Fatalf("DeleteTemplate(imported): %v", err)
	}
	afterList, err := mgr.ListTemplates()
	if err != nil || len(afterList) != 0 {
		t.Fatalf("expected 0 templates after delete, got %+v err=%v", afterList, err)
	}
}

func TestScrubProjectForTemplateClearsPrivateDrawerLegalAndVideoURLs(t *testing.T) {
	proj := BuildFromStarterKit("client-vault", "Client Vault", "modern-shop", "wp_live", "https://private-client.example.org", "", "")
	proj.Theme.DrawerEnabled = true
	proj.Theme.DrawerItems = []DrawerNavItem{
		{ID: "drw-home", Label: "Home", Icon: "home", Target: "home", Section: "main"},
		{ID: "drw-private", Label: "VIP Portal", Icon: "link", Target: "https://private-client.example.org/vip-portal", Section: "main"},
		{ID: "drw-public", Label: "Help Center", Icon: "info", Target: "https://help.publicdocs.example.com/guide", Section: "main"},
	}
	sys := NormalizeSystemScreensConfig(proj.SystemScreens, proj)
	sys.Legal.Privacy.PublicURL = "https://private-client.example.org/privacy-policy"
	proj.SystemScreens = &sys
	proj.Screens[0].Blocks = append(proj.Screens[0].Blocks, Block{
		ID:      "blk-vid",
		Type:    "video_spotlight",
		Title:   "Studio Tour",
		Visible: true,
		Props: map[string]any{
			"video_url": "https://private-client.example.org/wp-content/uploads/tour.mp4",
		},
	})

	tpl := ScrubProjectForTemplate(proj, "clean-client-kit", "Clean Client Kit", "Scrubbed kit", "Commerce")

	// Live project drawer slice must remain untouched.
	if proj.Theme.DrawerItems[1].Target != "https://private-client.example.org/vip-portal" {
		t.Fatalf("ScrubProjectForTemplate mutated live project DrawerItems: %+v", proj.Theme.DrawerItems)
	}
	if tpl.Theme.DrawerItems[0].Target != "home" {
		t.Fatalf("expected internal drawer target preserved, got %q", tpl.Theme.DrawerItems[0].Target)
	}
	if tpl.Theme.DrawerItems[1].Target != "" {
		t.Fatalf("expected private drawer URL scrubbed to empty string, got %q", tpl.Theme.DrawerItems[1].Target)
	}
	if tpl.Theme.DrawerItems[2].Target != "https://help.publicdocs.example.com/guide" {
		t.Fatalf("expected public drawer URL preserved, got %q", tpl.Theme.DrawerItems[2].Target)
	}
	if tpl.SystemScreens == nil || tpl.SystemScreens.Legal.Privacy.PublicURL != "" {
		t.Fatalf("expected private legal.privacy.public_url scrubbed to empty string, got %q", tpl.SystemScreens.Legal.Privacy.PublicURL)
	}
	lastBlk := tpl.Screens[0].Blocks[len(tpl.Screens[0].Blocks)-1]
	if gotVid, _ := lastBlk.Props["video_url"].(string); gotVid != "" {
		t.Fatalf("expected private video_url scrubbed to empty string, got %q", gotVid)
	}
}
