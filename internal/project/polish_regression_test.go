package project

import (
	"encoding/json"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/wpbridge"
)

func TestCreateRejectsInvalidWordPressURL(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	for _, bad := range []string{"javascript:alert(1)", "ftp://example.com", "not-a-url"} {
		_, err := mgr.Create(ipc.AppCreateParams{
			Name:       "Bad URL Test",
			StarterKit: "modern-shop",
			SourceMode: "wp_live",
			WPURL:      bad,
		})
		if err == nil {
			t.Errorf("Create with invalid WPURL %q unexpectedly succeeded", bad)
		}
	}
}

func TestAddScreenRejectsExpoRouterReservedNames(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Name:       "Reserved Screen Guard",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	reserved := []string{"_layout", "+not-found", "_sitemap", "+html", "_anything", "+custom", "layout", "index"}
	for _, name := range reserved {
		if !IsReservedScreenID(name) {
			t.Errorf("IsReservedScreenID(%q) = false, want true", name)
		}
		_, err := mgr.AddScreen(ipc.ScreenAddParams{
			Slug:  proj.Slug,
			ID:    name,
			Title: name,
		})
		if err == nil {
			t.Errorf("AddScreen(%q) unexpectedly succeeded", name)
		}
	}

	// Non-reserved custom screen should succeed.
	updated, err := mgr.AddScreen(ipc.ScreenAddParams{
		Slug:  proj.Slug,
		ID:    "contact",
		Title: "Contact Us",
	})
	if err != nil {
		t.Fatalf("AddScreen(contact) failed: %v", err)
	}
	found := false
	for _, s := range updated.Screens {
		if s.ID == "contact" {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected contact screen to be added")
	}
}

func TestExportPreservesCustomPackageDependenciesIncludingBOM(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Name:       "Dep Preserve Store",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	outDir := filepath.Join(tmp, "out-expo")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: proj.Slug, OutputDir: outDir}); err != nil {
		t.Fatalf("first export failed: %v", err)
	}

	pkgPath := filepath.Join(outDir, "package.json")
	raw, err := os.ReadFile(pkgPath)
	if err != nil {
		t.Fatalf("read package.json: %v", err)
	}
	var pkg map[string]any
	if err := json.Unmarshal(raw, &pkg); err != nil {
		t.Fatalf("unmarshal package.json: %v", err)
	}
	deps := pkg["dependencies"].(map[string]any)
	deps["dayjs"] = "^1.11.13"
	pkg["dependencies"] = deps
	modified, err := json.MarshalIndent(pkg, "", "  ")
	if err != nil {
		t.Fatalf("marshal modified package.json: %v", err)
	}

	// Write with a UTF-8 BOM (as Windows PowerShell Set-Content -Encoding UTF8 produces).
	bomPayload := append([]byte{0xEF, 0xBB, 0xBF}, modified...)
	if err := os.WriteFile(pkgPath, bomPayload, 0o644); err != nil {
		t.Fatalf("write BOM package.json: %v", err)
	}

	// Re-export and verify dayjs is preserved AND expo-system-ui is present.
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: proj.Slug, OutputDir: outDir}); err != nil {
		t.Fatalf("re-export failed: %v", err)
	}
	raw2, err := os.ReadFile(pkgPath)
	if err != nil {
		t.Fatalf("read re-exported package.json: %v", err)
	}
	var pkg2 map[string]any
	if err := json.Unmarshal(raw2, &pkg2); err != nil {
		t.Fatalf("unmarshal re-exported package.json: %v", err)
	}
	deps2 := pkg2["dependencies"].(map[string]any)
	if deps2["dayjs"] != "^1.11.13" {
		t.Fatalf("custom dependency dayjs lost on re-export: got %v", deps2["dayjs"])
	}
	if _, ok := deps2["expo-system-ui"]; !ok {
		t.Fatalf("expected expo-system-ui dependency in exported package.json")
	}
}

func TestCheckComplianceRejectsDummySigningValues(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Name:       "Compliance Guard",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://store.example.com",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	proj.Publish.IOSTeamID = "ABCD123456"
	proj.Publish.AndroidSHA256Release = "AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99:AA:BB:CC:DD:EE:FF:00:11:22:33:44:55:66:77:88:99"
	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	rep := CheckCompliance(proj, "")
	if len(rep.Checks) != 16 {
		t.Fatalf("expected 16 compliance checks, got %d", len(rep.Checks))
	}
	for _, chk := range rep.Checks {
		if chk.ID == "deep_link_integrity" && chk.Status == "pass" {
			t.Fatalf("expected deep_link_integrity to flag dummy Team ID & SHA-256, got pass: %s", chk.Detail)
		}
	}

	// Also verify TEST123456 and repeating pairs are caught.
	if !isDummyAppleTeamID("TEST123456") {
		t.Errorf("expected TEST123456 to be detected as dummy Apple Team ID")
	}
	if !isDummySHA256Fingerprint("11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11:11") {
		t.Errorf("expected repeating 11:11 SHA-256 to be detected as dummy")
	}
}

func TestExportStoreScreenshotPackUsesCachedLiveCatalog(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Name:       "Artisan Roasters",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://roasters.example.com",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	liveData := wpbridge.PreviewData{
		SiteName: "Artisan Roasters",
		SiteURL:  "https://roasters.example.com",
		Live:     true,
		Products: []wpbridge.ProductItem{
			{ID: "1", Name: "Ethiopian Yirgacheffe", Price: "$22.00", Category: "Single Origin"},
			{ID: "2", Name: "Pour-Over Kettle", Price: "$68.00", Category: "Brew Gear"},
		},
		Categories: []wpbridge.CategoryItem{
			{ID: "10", Name: "Single Origin", Count: 6},
			{ID: "11", Name: "Brew Gear", Count: 4},
		},
	}
	if err := mgr.SavePreviewCache(proj.Slug, liveData); err != nil {
		t.Fatalf("SavePreviewCache failed: %v", err)
	}

	pack, err := mgr.ExportStoreScreenshotPack(proj.Slug, "dark")
	if err != nil {
		t.Fatalf("ExportStoreScreenshotPack failed: %v", err)
	}
	if pack.UsedSampleData {
		t.Fatalf("expected UsedSampleData=false when live catalog cache is populated")
	}
	if len(pack.Files) < 3 {
		t.Fatalf("expected at least 3 store PNGs, got %d", len(pack.Files))
	}
	formats := map[string]bool{}
	for _, f := range pack.Files {
		formats[f.Format] = true
		fh, err := os.Open(f.Path)
		if err != nil {
			t.Fatalf("open %s: %v", f.Path, err)
		}
		cfg, err := png.DecodeConfig(fh)
		_ = fh.Close()
		if err != nil {
			t.Fatalf("decode png config %s: %v", f.Path, err)
		}
		if cfg.Width != f.Width || cfg.Height != f.Height {
			t.Errorf("%s dimensions mismatch: png=%dx%d meta=%dx%d", f.Path, cfg.Width, cfg.Height, f.Width, f.Height)
		}
	}
	for _, reqFmt := range []string{"apple_6_9", "google_play_phone", "google_play_feature"} {
		if !formats[reqFmt] {
			t.Errorf("missing expected store screenshot format %q", reqFmt)
		}
	}
}

func TestExportRuntimeIncludesLatin1EntitiesAndTabBarInsets(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Name:       "Cafe Editorial",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	outDir := filepath.Join(tmp, "expo-app")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: proj.Slug, OutputDir: outDir}); err != nil {
		t.Fatalf("ExportExpoProject failed: %v", err)
	}

	tabsLayout, err := os.ReadFile(filepath.Join(outDir, "src", "app", "(tabs)", "_layout.tsx"))
	if err != nil {
		t.Fatalf("read tabs _layout.tsx: %v", err)
	}
	if !strings.Contains(string(tabsLayout), "useSafeAreaInsets") {
		t.Errorf("expected useSafeAreaInsets in (tabs)/_layout.tsx")
	}
	if !strings.Contains(string(tabsLayout), `contact: "mail"`) {
		t.Errorf("expected contact -> mail icon mapping in (tabs)/_layout.tsx")
	}

	htmlUtils, err := os.ReadFile(filepath.Join(outDir, "src", "core", "utils", "html.ts"))
	if err != nil {
		t.Fatalf("read html.ts: %v", err)
	}
	for _, ent := range []string{"eacute:", "iuml:", "ntilde:"} {
		if !strings.Contains(string(htmlUtils), ent) {
			t.Errorf("expected Latin-1 entity %q in src/utils/html.ts", ent)
		}
	}

	blockRenderer, err := os.ReadFile(filepath.Join(outDir, "src", "components", "BlockRenderer.tsx"))
	if err != nil {
		t.Fatalf("read BlockRenderer.tsx: %v", err)
	}
	if strings.Contains(string(blockRenderer), "WooCommerce Store API") {
		t.Errorf("BlockRenderer.tsx should not leak developer 'WooCommerce Store API' copy")
	}
}
