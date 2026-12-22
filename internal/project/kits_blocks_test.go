package project

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/wpbridge"
)

func TestBusinessBlocksSchemaAndExpoExport(t *testing.T) {
	businessTypes := []string{
		"pricing_tiers",
		"booking_slots",
		"team_grid",
		"location_hours",
		"stats_counter",
		"loyalty_card",
		"schedule_timeline",
		"legal_links",
		"quick_action_grid",
		"listing_cards",
	}

	catalog := BuiltInBlockCatalog()
	if len(catalog) != 39 {
		t.Fatalf("expected 39 total catalog blocks, got %d", len(catalog))
	}
	catMap := map[string]BlockCatalogItem{}
	allowedCats := map[string]bool{
		"Commerce":           true,
		"Conversion & Media": true,
		"Content & Forms":    true,
		"Layout":             true,
	}
	for _, c := range catalog {
		if !allowedCats[c.Category] {
			t.Fatalf("block %q uses unexpected category %q (must stay inside existing 4 categories)", c.Type, c.Category)
		}
		catMap[c.Type] = c
	}
	for _, bt := range businessTypes {
		if _, ok := catMap[bt]; !ok {
			t.Fatalf("missing business block %q in BuiltInBlockCatalog()", bt)
		}
		def := DefaultBlockForType("blk-"+bt, bt, "")
		if def.Type != bt || def.Title == "" || len(def.Props) == 0 {
			t.Fatalf("DefaultBlockForType(%s) returned incomplete defaults: %+v", bt, def)
		}
	}

	// Verify 8 new 1-click Section Presets (15 total)
	presets := BuiltInSectionPresets()
	if len(presets) != 15 {
		t.Fatalf("expected 15 section presets (7 + 8), got %d", len(presets))
	}
	presetIDs := map[string]bool{}
	for _, p := range presets {
		presetIDs[p.ID] = true
		if len(p.Blocks) == 0 {
			t.Fatalf("preset %q has zero blocks", p.ID)
		}
	}
	for _, want := range []string{
		"pricing-faq-bundle",
		"booking-location-bundle",
		"team-reviews-bundle",
		"impact-stats-cta",
		"event-agenda-speakers",
		"loyalty-referral-card",
		"legal-trust-footer",
		"video-story-spotlight",
	} {
		if !presetIDs[want] {
			t.Fatalf("missing section preset %q", want)
		}
	}

	// Export an app containing all 8 new blocks and verify BlockRenderer.tsx wires every single one cleanly
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "business-blocks-app",
		Name:       "Business Blocks Demo",
		StarterKit: "salon-spa-booking",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, bt := range businessTypes {
		proj.Screens[0].Blocks = append(proj.Screens[0].Blocks, DefaultBlockForType("blk-test-"+bt, bt, ""))
	}
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}
	outDir := filepath.Join(tmp, "business-blocks-expo")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "business-blocks-app", OutputDir: outDir}); err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}
	brBytes, err := os.ReadFile(filepath.Join(outDir, "src", "components", "BlockRenderer.tsx"))
	if err != nil {
		t.Fatalf("read BlockRenderer.tsx: %v", err)
	}
	br := string(brBytes)
	for _, needle := range []string{
		"PricingTiersBlock",
		"BookingSlotsBlock",
		"TeamGridBlock",
		"LocationHoursBlock",
		"StatsCounterBlock",
		"LoyaltyCardBlock",
		"ScheduleTimelineBlock",
		`block.type === "pricing_tiers"`,
		`block.type === "booking_slots"`,
		`block.type === "team_grid"`,
		`block.type === "location_hours"`,
		`block.type === "stats_counter"`,
		`block.type === "loyalty_card"`,
		`block.type === "schedule_timeline"`,
		`block.type === "legal_links"`,
		"openConsentPreferences",
		"gdprEnabled",
	} {
		if !strings.Contains(br, needle) {
			t.Fatalf("exported BlockRenderer.tsx missing %q", needle)
		}
	}
	if strings.Contains(br, "openConsentSheet") || strings.Contains(br, "guest@app.local") {
		t.Fatalf("exported BlockRenderer.tsx must not contain invalid openConsentSheet or fake guest@app.local")
	}
	// Ensure zero raw fmt.Sprintf artifacts like %!(EXTRA or %!s
	if strings.Contains(br, "%!(") || strings.Contains(br, "%!s") {
		t.Fatalf("exported BlockRenderer.tsx contains fmt.Sprintf formatting corruption")
	}
}

func TestAll18StarterKitsRichCompletenessAndSampleData(t *testing.T) {
	kits := BuiltInStarterKits()
	if len(kits) != 20 {
		t.Fatalf("expected 20 starter kits, got %d", len(kits))
	}

	validGroups := map[string]int{
		"Commerce":              0,
		"Services & Booking":    0,
		"Publishing & Media":    0,
		"Community & Lifestyle": 0,
	}
	newNiches := map[string]bool{
		"salon-spa-booking":  true,
		"fitness-gym-club":   true,
		"events-tickets":     true,
		"travel-hotel-guide": true,
		"community-club":     true,
		"nonprofit-charity":  true,
		"auto-motors":                true,
		"agency-portfolio":           true,
		"electronics-megastore":      true,
		"local-services-marketplace": true,
	}

	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	openingSignatures := map[string]string{}

	for _, kit := range kits {
		if _, ok := validGroups[kit.Group]; !ok {
			t.Fatalf("starter kit %q has unexpected group %q", kit.ID, kit.Group)
		}
		validGroups[kit.Group]++

		proj, err := mgr.Create(ipc.AppCreateParams{
			Slug:       "kit-" + kit.ID,
			Name:       kit.Name,
			StarterKit: kit.ID,
			SourceMode: "sample",
		})
		if err != nil {
			t.Fatalf("Create(%s): %v", kit.ID, err)
		}
		if err := ValidateProject(&proj); err != nil {
			t.Fatalf("ValidateProject(%s): %v", kit.ID, err)
		}
		if len(proj.Screens) != kit.Screens {
			t.Fatalf("starter kit %q meta declares %d screens, built %d screens", kit.ID, kit.Screens, len(proj.Screens))
		}
		if kit.ID != "blank-canvas" {
			homeBlocks := len(proj.Screens[0].Blocks)
			if homeBlocks < 10 || homeBlocks > 15 {
				t.Fatalf("rich starter kit %q must have 10-15 Home sections, got %d", kit.ID, homeBlocks)
			}
			if len(proj.Screens) < 6 {
				t.Fatalf("rich starter kit %q must have >= 6 complete screens, got %d", kit.ID, len(proj.Screens))
			}
			// Verify every rich starter kit has a distinct opening composition (zero clone kits!)
			var sigParts []string
			for i := 0; i < 3 && i < len(proj.Screens[0].Blocks); i++ {
				b := proj.Screens[0].Blocks[i]
				part := b.Type
				if b.Type == "header" {
					if hs, ok := b.Props["header_style"].(string); ok && hs != "" {
						part += ":" + hs
					} else {
						part += ":standard"
					}
				}
				if b.Type == "hero_slider" {
					if hs, ok := b.Props["hero_style"].(string); ok && hs != "" {
						part += ":" + hs
					} else {
						part += ":card"
					}
				}
				sigParts = append(sigParts, part)
			}
			sig := strings.Join(sigParts, " -> ")
			if prevKit, dup := openingSignatures[sig]; dup {
				t.Fatalf("starter kits %q and %q share identical opening composition %q", prevKit, kit.ID, sig)
			}
			openingSignatures[sig] = kit.ID
		}

		// Verify offline sample data exists and is populated for all 8 new niches
		if newNiches[kit.ID] {
			sample := wpbridge.SamplePreviewData(kit.ID)
			if sample.SiteName == "ShopNova" || len(sample.Categories) < 3 {
				t.Fatalf("new niche %q missing tailored offline sample data in wpbridge: %+v", kit.ID, sample.SiteName)
			}
			if len(sample.Products) == 0 && len(sample.Posts) == 0 {
				t.Fatalf("new niche %q sample data has neither products nor posts", kit.ID)
			}
			delete(newNiches, kit.ID)
		}
	}

	if len(newNiches) > 0 {
		t.Fatalf("missing expected new niche kits: %v", newNiches)
	}
	for grp, cnt := range validGroups {
		if cnt == 0 {
			t.Fatalf("starter category group %q is empty", grp)
		}
	}

	// Verify all 8 niche studio preview JPEGs are embedded in studioPhotoFS,
	// and exporting a specific kit bundles ONLY its referenced studio images to keep app size small.
	for _, fname := range []string{
		"studio-salon.jpg",
		"studio-fitness.jpg",
		"studio-events.jpg",
		"studio-travel.jpg",
		"studio-community.jpg",
		"studio-nonprofit.jpg",
		"studio-auto.jpg",
		"studio-agency.jpg",
	} {
		raw, err := studioPhotoFS.ReadFile("assets/studio/" + fname)
		if err != nil || len(raw) == 0 {
			t.Fatalf("embedded studioPhotoFS missing %s: %v", fname, err)
		}
	}
	outDir := filepath.Join(tmp, "agency-expo")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "kit-agency-portfolio", OutputDir: outDir}); err != nil {
		t.Fatalf("ExportExpoProject(agency-portfolio): %v", err)
	}
	agencyImg := filepath.Join(outDir, "assets", "studio", "studio-agency.jpg")
	if fi, err := os.Stat(agencyImg); err != nil || fi.Size() == 0 {
		t.Fatalf("exported agency Expo project missing referenced studio-agency.jpg: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outDir, "assets", "studio", "studio-salon.jpg")); !os.IsNotExist(err) {
		t.Fatalf("expected unreferenced studio-salon.jpg to be excluded from agency Expo export")
	}
	spRaw, err := os.ReadFile(filepath.Join(outDir, "src", "core", "utils", "studioPhotos.ts"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(spRaw), `"agency-portfolio"`) {
		t.Fatalf("studioPhotos.ts missing referenced niche key agency-portfolio")
	}
	if strings.Contains(string(spRaw), `"salon-spa-booking"`) {
		t.Fatalf("studioPhotos.ts should exclude unreferenced niche key salon-spa-booking")
	}
}

func TestAll20StarterKitsComplianceUniqueIDsAndReachability(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	for _, kit := range BuiltInStarterKits() {
		proj, err := mgr.Create(ipc.AppCreateParams{
			Slug:       "comp-" + kit.ID,
			Name:       kit.Name,
			StarterKit: kit.ID,
			SourceMode: "sample",
		})
		if err != nil {
			t.Fatalf("Create(%s): %v", kit.ID, err)
		}

		// 1. Zero duplicate block IDs across all screens.
		seenIDs := map[string]string{}
		for _, scr := range proj.Screens {
			for _, blk := range scr.Blocks {
				if prev, dup := seenIDs[blk.ID]; dup {
					t.Fatalf("starter %q has duplicate block ID %q on %q and %q", kit.ID, blk.ID, prev, scr.ID)
				}
				seenIDs[blk.ID] = scr.ID
			}
		}

		// 2. Every non-detail screen is reachable via bottom_tabs, drawer_items, or a block/item open_screen action.
		reachable := map[string]bool{}
		for _, tab := range proj.BottomTabs {
			reachable[tab.ScreenID] = true
		}
		for _, di := range proj.Theme.DrawerItems {
			if tgt := strings.TrimSpace(di.Target); tgt != "" {
				reachable[tgt] = true
			}
		}
		for _, scr := range proj.Screens {
			for _, blk := range scr.Blocks {
				if blk.Action.Type == "open_screen" && blk.Action.Target != "" {
					reachable[blk.Action.Target] = true
				}
				for _, listKey := range []string{"items", "stories"} {
					if items, ok := blk.Props[listKey].([]map[string]string); ok {
						for _, it := range items {
							if tgt := strings.TrimSpace(it["target"]); tgt != "" {
								reachable[tgt] = true
							}
						}
					}
					if items, ok := blk.Props[listKey].([]map[string]any); ok {
						for _, m := range items {
							if tgt, ok := m["target"].(string); ok && strings.TrimSpace(tgt) != "" {
								reachable[strings.TrimSpace(tgt)] = true
							}
						}
					}
					if items, ok := blk.Props[listKey].([]any); ok {
						for _, raw := range items {
							if m, ok := raw.(map[string]any); ok {
								if tgt, ok := m["target"].(string); ok && strings.TrimSpace(tgt) != "" {
									reachable[strings.TrimSpace(tgt)] = true
								}
							}
						}
					}
				}
			}
		}
		for _, scr := range proj.Screens {
			if scr.Kind == "detail" {
				continue
			}
			if !reachable[scr.ID] {
				t.Errorf("starter %q has unreachable non-detail screen %q", kit.ID, scr.ID)
			}
		}

		// 3. Every starter passes Apple 2.1 (no dead video_spotlight) and Apple 5.1.1(v) (account deletion).
		rep := CheckCompliance(proj, "")
		for _, chk := range rep.Checks {
			if (chk.ID == "apple_2_1_complete" || chk.ID == "apple_5_1_1v_delete") && chk.Status != "pass" {
				t.Fatalf("starter %q failed %s: status=%s detail=%s", kit.ID, chk.ID, chk.Status, chk.Detail)
			}
		}
	}

	// 4. Rune-safe Unicode initials & humanizeStarterName never slice mid-rune.
	if got := makeInitials("東京カフェ"); got != "東京" {
		t.Fatalf("makeInitials(東京カフェ) = %q, want 東京", got)
	}
	if got := makeInitials("Éclair"); got != "ÉC" {
		t.Fatalf("makeInitials(Éclair) = %q, want ÉC", got)
	}
	if got := humanizeStarterName("éclair-café", ""); got != "Éclair Café" {
		t.Fatalf("humanizeStarterName(éclair-café) = %q, want Éclair Café", got)
	}
}

func TestHeaderAndDrawerBrandLogoExportAndTemplateScrub(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	mgr.SetTemplatesDir(filepath.Join(tmp, "templates"))

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "logo-demo",
		Name:       "Logo Demo Brand",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Configure Header Brand Logo and Drawer Brand Logo via UpdateTheme + header props.
	drawerLogo := "https://cdn.example.org/brand-logo.png"
	updated, err := mgr.UpdateTheme(ipc.ThemeUpdateParams{
		Slug:              proj.Slug,
		NavigationMode:    "tabs_drawer",
		DrawerLogoDisplay: "logo_only",
		DrawerLogoURL:     &drawerLogo,
	})
	if err != nil {
		t.Fatalf("UpdateTheme: %v", err)
	}
	if updated.Theme.DrawerLogoDisplay != "logo_only" || updated.Theme.DrawerLogoURL != drawerLogo {
		t.Fatalf("unexpected theme drawer logo fields: %+v", updated.Theme)
	}
	updated.Screens[0].Blocks[0].Props["logo_display"] = "logo_text"
	updated.Screens[0].Blocks[0].Props["logo_url"] = "https://cdn.example.org/header-logo.png"
	if err := mgr.Save(updated); err != nil {
		t.Fatalf("Save: %v", err)
	}

	// Export Expo project and verify theme.ts, BlockRenderer.tsx, and AppDrawer.tsx wire brand logos cleanly.
	outDir := filepath.Join(tmp, "logo-demo-expo")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: proj.Slug, OutputDir: outDir}); err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}
	themeTS, err := os.ReadFile(filepath.Join(outDir, "src", "theme", "tokens.ts"))
	if err != nil {
		t.Fatalf("read theme.ts: %v", err)
	}
	if !strings.Contains(string(themeTS), `drawerLogoDisplay: "logo_only"`) || !strings.Contains(string(themeTS), drawerLogo) {
		t.Fatalf("theme.ts missing drawer logo tokens: %s", string(themeTS))
	}
	brTSX, err := os.ReadFile(filepath.Join(outDir, "src", "components", "BlockRenderer.tsx"))
	if err != nil {
		t.Fatalf("read BlockRenderer.tsx: %v", err)
	}
	for _, needle := range []string{"APP_ICON_ASSET", "logo_display", "logo_only", "logo_text", `contentFit="contain"`} {
		if !strings.Contains(string(brTSX), needle) {
			t.Fatalf("BlockRenderer.tsx missing header logo marker %q", needle)
		}
	}
	drawerTSX, err := os.ReadFile(filepath.Join(outDir, "src", "core", "components", "AppDrawer.tsx"))
	if err != nil {
		t.Fatalf("read AppDrawer.tsx: %v", err)
	}
	for _, needle := range []string{"APP_ICON_ASSET", "drawerLogoDisplay", "drawerLogoUrl", "logo_only", "text_only", `contentFit="contain"`} {
		if !strings.Contains(string(drawerTSX), needle) {
			t.Fatalf("AppDrawer.tsx missing drawer logo marker %q", needle)
		}
	}

	// Verify template scrubbing strips private-host and local-asset drawer_logo_url cleanly.
	updated.Source.WPURL = "https://cdn.example.org"
	scrubbed := ScrubProjectForTemplate(updated, "logo-demo-kit", "Logo Demo Kit", "Test kit", "Commerce")
	if scrubbed.Theme.DrawerLogoURL != "" {
		t.Fatalf("ScrubProjectForTemplate must clear private-host theme.DrawerLogoURL, got %q", scrubbed.Theme.DrawerLogoURL)
	}
	updated.Theme.DrawerLogoURL = "local-asset:brand.png"
	scrubbedLocal := ScrubProjectForTemplate(updated, "logo-demo-kit", "Logo Demo Kit", "Test kit", "Commerce")
	if scrubbedLocal.Theme.DrawerLogoURL != "" {
		t.Fatalf("ScrubProjectForTemplate must clear local-asset theme.DrawerLogoURL, got %q", scrubbedLocal.Theme.DrawerLogoURL)
	}
}
