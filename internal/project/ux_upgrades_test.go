package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestExportTemplateFileDefaultExportsKitsPath(t *testing.T) {
	home := t.TempDir()
	mgr := NewManager(filepath.Join(home, "apps"), filepath.Join(home, "exports"))
	mgr.SetTemplatesDir(filepath.Join(home, "templates"))
	if _, err := mgr.Create(ipc.AppCreateParams{
		Name:       "Sunny Cafe",
		Slug:       "sunny-cafe",
		StarterKit: "restaurant-cafe",
		SourceMode: "sample",
	}); err != nil {
		t.Fatalf("create project: %v", err)
	}
	tpl, err := mgr.SaveAsTemplate(ipc.TemplateSaveParams{
		AppSlug:     "sunny-cafe",
		Name:        "Cafe Custom Kit",
		Description: "Reusable cafe starter",
		Category:    "Services & Booking",
	})
	if err != nil {
		t.Fatalf("save custom template: %v", err)
	}
	res, err := mgr.ExportTemplateFile(tpl.Slug, "")
	if err != nil {
		t.Fatalf("ExportTemplateFile with empty outputPath failed: %v", err)
	}
	expectedDir := filepath.Join(home, "exports", "kits")
	if filepath.Dir(res.OutputPath) != expectedDir {
		t.Fatalf("expected export dir %s, got %s", expectedDir, filepath.Dir(res.OutputPath))
	}
	if !strings.HasSuffix(res.OutputPath, ".p2akit.json") {
		t.Fatalf("expected .p2akit.json filename, got %s", res.OutputPath)
	}
	if fi, err := os.Stat(res.OutputPath); err != nil || fi.Size() == 0 {
		t.Fatalf("exported kit file missing or empty: %v", err)
	}
}

func TestComplianceRestaurantStarterAndPlainPlaceholderHints(t *testing.T) {
	home := t.TempDir()
	mgr := NewManager(filepath.Join(home, "apps"), filepath.Join(home, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Name:       "Sunny Cafe",
		Slug:       "sunny-cafe",
		StarterKit: "restaurant-cafe",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("create restaurant starter: %v", err)
	}
	report := CheckCompliance(proj, "")
	for _, chk := range report.Checks {
		if chk.ID == "apple_2_1_zero_placeholders" && chk.Status == "fail" {
			t.Fatalf("expected fresh restaurant-cafe starter to have 0 placeholder failures (fallback action present), got fail: %s", chk.Detail)
		}
	}

	// Inject a video_spotlight with no video_url AND no fallback action; verify ScreenID/BlockID + plain English hint.
	proj.Screens[0].Blocks = append(proj.Screens[0].Blocks, Block{
		ID:      "blk-empty-vid",
		Type:    "video_spotlight",
		Title:   "Kitchen Tour",
		Visible: true,
		Props:   map[string]any{"video_url": ""},
	})
	report2 := CheckCompliance(proj, "")
	found := false
	for _, chk := range report2.Checks {
		if chk.ID == "apple_2_1_zero_placeholders" {
			found = true
			if chk.Status != "fail" {
				t.Fatalf("expected apple_2_1_zero_placeholders fail for empty video without fallback action, got %s", chk.Status)
			}
			if chk.ScreenID != proj.Screens[0].ID || chk.BlockID != "blk-empty-vid" {
				t.Fatalf("expected ScreenID=%q BlockID=%q, got %q / %q", proj.Screens[0].ID, "blk-empty-vid", chk.ScreenID, chk.BlockID)
			}
			if strings.Contains(chk.Detail, "blk-empty-vid") {
				t.Fatalf("expected human-readable detail without raw block ID, got: %s", chk.Detail)
			}
		}
	}
	if !found {
		t.Fatalf("apple_2_1_zero_placeholders check not found")
	}
}

func TestExpoExportOptimizationsStyleAndLiveLayoutSync(t *testing.T) {
	home := t.TempDir()
	mgr := NewManager(filepath.Join(home, "apps"), filepath.Join(home, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Name:       "Sunny Cafe",
		Slug:       "sunny-cafe",
		StarterKit: "restaurant-cafe",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}
	if len(proj.Screens) > 0 && len(proj.Screens[0].Blocks) > 0 {
		if proj.Screens[0].Blocks[0].Props == nil {
			proj.Screens[0].Blocks[0].Props = map[string]any{}
		}
		proj.Screens[0].Blocks[0].Props["style"] = map[string]any{
			"bg_color":   "#1E293B",
			"text_color": "#FFFFFF",
			"radius":     "lg",
		}
		if err := mgr.Save(proj); err != nil {
			t.Fatalf("save styled project: %v", err)
		}
	}

	outDir := filepath.Join(home, "exports", "sunny-cafe")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      proj.Slug,
		OutputDir: outDir,
	}); err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}

	// 1. Verify R8/ProGuard shrinking flags in app.json
	appJSON, err := os.ReadFile(filepath.Join(outDir, "app.json"))
	if err != nil {
		t.Fatalf("read app.json: %v", err)
	}
	if !strings.Contains(string(appJSON), `"enableProguardInReleaseBuilds": true`) ||
		!strings.Contains(string(appJSON), `"enableShrinkResourcesInReleaseBuilds": true`) {
		t.Fatalf("app.json missing Android R8/ProGuard shrinking flags:\n%s", string(appJSON))
	}

	// 2. Verify Live Layout Sync wiring in bootstrap.ts and ScreenView.tsx
	bootstrapTS, err := os.ReadFile(filepath.Join(outDir, "src", "core", "api", "bootstrap.ts"))
	if err != nil {
		t.Fatalf("read bootstrap.ts: %v", err)
	}
	if !strings.Contains(string(bootstrapTS), "getCachedLiveScreenBlocks") ||
		!strings.Contains(string(bootstrapTS), "@sleek_live_layout_v1") {
		t.Fatalf("bootstrap.ts missing Live Layout Sync helpers")
	}
	screenViewTSX, err := os.ReadFile(filepath.Join(outDir, "src", "screens", "ScreenView.tsx"))
	if err != nil {
		t.Fatalf("read ScreenView.tsx: %v", err)
	}
	if !strings.Contains(string(screenViewTSX), "getCachedLiveScreenBlocks") ||
		!strings.Contains(string(screenViewTSX), "subscribeLiveLayout") {
		t.Fatalf("ScreenView.tsx missing Live Layout Sync subscription")
	}

	// 3. Verify per-block style helper in BlockRenderer.tsx
	blockRendererTSX, err := os.ReadFile(filepath.Join(outDir, "src", "components", "BlockRenderer.tsx"))
	if err != nil {
		t.Fatalf("read BlockRenderer.tsx: %v", err)
	}
	if !strings.Contains(string(blockRendererTSX), "getBlockCustomStyle") {
		t.Fatalf("BlockRenderer.tsx missing getBlockCustomStyle")
	}

	// 4. Verify referenced-only studio photos & minimal count
	studioEntries, err := os.ReadDir(filepath.Join(outDir, "assets", "studio"))
	if err != nil {
		t.Fatalf("read assets/studio: %v", err)
	}
	if len(studioEntries) == 0 || len(studioEntries) > 8 {
		t.Fatalf("expected minimal referenced studio photos (1..8), got %d", len(studioEntries))
	}
}
