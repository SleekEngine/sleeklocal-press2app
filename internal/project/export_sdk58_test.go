package project

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

// Regression test for // Verifies clean Expo SDK 58 pins, zero inert NativeWind/Tailwind, typed tokens & WORDPRESS_URL,
// expo-splash-screen plugin without deprecated top-level expo.splash, and web + linking deps.
func TestExportSDK58PinsCleanTypesAndNoLegacySplash(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "sdk58-clean",
		Name:       "SDK 58 Clean",
		StarterKit: "courses-lms",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(tmp, "expo-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:       "sdk58-clean",
		OutputDir:  outDir,
		IncludeCI:  true,
		IncludeEAS: false,
	}); err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}

	// 1. No inert nativewind/tailwindcss/global.css files or imports
	for _, removed := range []string{"tailwind.config.js", "global.css"} {
		if _, err := os.Stat(filepath.Join(outDir, removed)); err == nil {
			t.Fatalf("inert file %s should not be generated", removed)
		}
	}
	layoutRaw, _ := os.ReadFile(filepath.Join(outDir, "src", "app", "_layout.tsx"))
	if strings.Contains(string(layoutRaw), "global.css") {
		t.Fatal("_layout.tsx still imports global.css")
	}

	// 2. Explicit TS types in storeApi.ts and tokens.ts (zero TS2339 / TS2367)
	storeApiRaw, _ := os.ReadFile(filepath.Join(outDir, "src", "core", "api", "storeApi.ts"))
	if !strings.Contains(string(storeApiRaw), "export const WORDPRESS_URL: string =") {
		t.Fatal("WORDPRESS_URL must be typed as `: string`")
	}
	tokensRaw, _ := os.ReadFile(filepath.Join(outDir, "src", "theme", "tokens.ts"))
	if !strings.Contains(string(tokensRaw), `mode: "light" | "dark" | "system"`) ||
		!strings.Contains(string(tokensRaw), `radius: "sharp" | "soft" | "pill"`) {
		t.Fatal("ThemeTokens must declare explicit union types for mode and radius")
	}

	// 3. Exact SDK 58 dependency pins
	pkgRaw, _ := os.ReadFile(filepath.Join(outDir, "package.json"))
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(pkgRaw, &pkg); err != nil {
		t.Fatal(err)
	}
	wantDeps := map[string]string{
		"expo-linking":                   "~58.0.0",
		"expo-splash-screen":             "~58.0.0",
		"expo-web-browser":               "~58.1.0",
		"react-native-safe-area-context": "~5.11.1",
		"react-native-screens":           "~4.31.0",
		"react-native-web":               "^0.21.4",
		"react-dom":                      "19.3.0",
	}
	for k, want := range wantDeps {
		if pkg.Dependencies[k] != want {
			t.Fatalf("expected dependency %s=%q, got %q", k, want, pkg.Dependencies[k])
		}
	}
	if _, hasNW := pkg.Dependencies["nativewind"]; hasNW {
		t.Fatal("nativewind should not be in dependencies")
	}
	if _, hasTW := pkg.DevDependencies["tailwindcss"]; hasTW {
		t.Fatal("tailwindcss should not be in devDependencies")
	}

	// 4. app.json omits deprecated top-level expo.splash and includes expo-splash-screen plugin
	appRaw, _ := os.ReadFile(filepath.Join(outDir, "app.json"))
	var appParsed struct {
		Expo map[string]any `json:"expo"`
	}
	if err := json.Unmarshal(appRaw, &appParsed); err != nil {
		t.Fatal(err)
	}
	if _, hasSplash := appParsed.Expo["splash"]; hasSplash {
		t.Fatal("deprecated top-level expo.splash must not be emitted")
	}
	if !strings.Contains(string(appRaw), `"expo-splash-screen"`) {
		t.Fatal("expo-splash-screen plugin missing from app.json")
	}

	// 5. GitHub Actions workflow: valid syntax, no job-level secrets.EXPO_TOKEN, and omits eas-build when IncludeEAS=false
	wfRaw, _ := os.ReadFile(filepath.Join(outDir, ".github", "workflows", "build-mobile.yml"))
	wfTxt := string(wfRaw)
	if strings.Contains(wfTxt, "if: ${{ secrets.") {
		t.Fatal("job-level secrets.* in `if:` is invalid GitHub Actions syntax")
	}
	if strings.Contains(wfTxt, "eas-build:") {
		t.Fatal("eas-build job emitted when IncludeEAS=false")
	}

	// Now export with IncludeEAS=true and verify step-level env gate!
	outDirEAS := filepath.Join(tmp, "expo-out-eas")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:       "sdk58-clean",
		OutputDir:  outDirEAS,
		IncludeCI:  true,
		IncludeEAS: true,
	}); err != nil {
		t.Fatal(err)
	}
	wfEASRaw, _ := os.ReadFile(filepath.Join(outDirEAS, ".github", "workflows", "build-mobile.yml"))
	wfEASTxt := string(wfEASRaw)
	if strings.Contains(wfEASTxt, "if: ${{ secrets.") {
		t.Fatal("secrets.* in `if:` must never be emitted")
	}
	if !strings.Contains(wfEASTxt, "EXPO_TOKEN: ${{ secrets.EXPO_TOKEN }}") || !strings.Contains(wfEASTxt, "if: ${{ env.EXPO_TOKEN != '' }}") {
		t.Fatal("EAS workflow must gate on step-level env.EXPO_TOKEN != ''")
	}
}

// Regression test for // 1. Unexported projects MUST NOT default to pass on export-dependent compliance checks.
// 2. Structured JSON parsing prevents false 16 KB NDK pass from app version "1.28.0".
// 3. Missing delete-account.tsx route fails Apple 5.1.1(v) check.
func TestComplianceHonestPreExportAndStructuredParsing(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "honest-gate",
		Name:       "Honest Gate",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Unexported sample project MUST NOT report overall "pass"!
	preRep := CheckCompliance(proj, "")
	if preRep.OverallStatus == "pass" || preRep.WarnCount == 0 {
		t.Fatalf("unexported sample project must warn instead of passing all checks: %+v", preRep)
	}
	for _, c := range preRep.Checks {
		if c.ID == "play_web_delete_account_url" && c.Status != "warn" {
			t.Fatalf("play_web_delete_account_url must warn when no HTTPS WP URL is connected, got %+v", c)
		}
		if c.ID == "apple_5_1_1_v_delete_account" && c.Status != "warn" {
			t.Fatalf("unexported delete-account route must warn, got %+v", c)
		}
	}

	// Export project, then remove delete-account.tsx AND strip ndkVersion while setting version "1.28.0"
	outDir := filepath.Join(tmp, "honest-expo")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "honest-gate", OutputDir: outDir}); err != nil {
		t.Fatal(err)
	}
	_ = os.Remove(filepath.Join(outDir, "src", "app", "delete-account.tsx"))

	appJSONPath := filepath.Join(outDir, "app.json")
	rawApp, _ := os.ReadFile(appJSONPath)
	mutated := strings.ReplaceAll(string(rawApp), `"version": "1.0.0"`, `"version": "1.28.0"`)
	mutated = strings.ReplaceAll(mutated, fmt.Sprintf(`"ndkVersion": %q`, TargetAndroidNDK), `"ndkVersion": "26.1.10909125"`)
	_ = os.WriteFile(appJSONPath, []byte(mutated), 0o644)

	rep := CheckCompliance(proj, outDir)
	delFail, ndkFail := false, false
	for _, c := range rep.Checks {
		if c.ID == "apple_5_1_1_v_delete_account" && c.Status == "fail" {
			delFail = true
		}
		if c.ID == "play_2026_16kb_page_size" && c.Status == "fail" {
			ndkFail = true
		}
	}
	if !delFail {
		t.Fatal("missing src/app/delete-account.tsx did not fail Apple 5.1.1(v)")
	}
	if !ndkFail {
		t.Fatal("app version 1.28.0 tricked 16 KB NDK check into passing with NDK 26")
	}
}

// Regression test for // - Theme.Mode="system" maps to userInterfaceStyle="automatic"
// - Hyphenated bundle_id is sanitized for Android/iOS reverse-DNS
// - src/config/app-schema.json omits last_exported_dir, Windows paths, press_slug, ios_team_id
// - Extra non-tab screens get href: null; deep link entitlements + aligned AASA routes emitted
func TestExportSanitizedSchemaSystemModeBundleIDAndDeepLinks(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "deep-shop",
		Name:       "Deep Shop",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://store.example.com",
		PressSlug:  "local-secret-slug",
		BundleID:   "com.my-shop.app-1",
	})
	if err != nil {
		t.Fatal(err)
	}
	proj.Theme.Mode = "system"
	proj.Publish.IOSTeamID = "TEAM999999"
	proj.Publish.LastExportedDir = `C:\Users\DeveloperName\secret-path`
	// Add a 6th tab screen that is not in BottomTabs
	proj.Screens = append(proj.Screens, Screen{
		ID:     "hidden_offers",
		Title:  "Hidden Offers",
		Icon:   "tag",
		Kind:   "tab",
		Blocks: []Block{DefaultBlockForType("blk-1", "header", "Offers")},
	})
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}

	outDir := filepath.Join(tmp, "deep-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "deep-shop", OutputDir: outDir}); err != nil {
		t.Fatal(err)
	}

	// Check app.json
	appRaw, _ := os.ReadFile(filepath.Join(outDir, "app.json"))
	appTxt := string(appRaw)
	if !strings.Contains(appTxt, `"userInterfaceStyle": "automatic"`) {
		t.Fatalf("system theme mode must map to automatic in app.json")
	}
	if strings.Contains(appTxt, "com.my-shop") {
		t.Fatalf("hyphenated bundle ID was not sanitized in app.json")
	}
	if !strings.Contains(appTxt, `"applinks:store.example.com"`) || !strings.Contains(appTxt, `"intentFilters"`) {
		t.Fatalf("deep link entitlements/intentFilters missing from app.json")
	}

	// Check src/config/app-schema.json omits all local/private developer fields
	schemaRaw, _ := os.ReadFile(filepath.Join(outDir, "src", "config", "app-schema.json"))
	schemaTxt := string(schemaRaw)
	for _, forbidden := range []string{"last_exported_dir", "DeveloperName", "press_slug", "local-secret-slug", "ios_team_id", "TEAM999999"} {
		if strings.Contains(schemaTxt, forbidden) {
			t.Fatalf("app-schema.json leaked private/local field %q", forbidden)
		}
	}

	// Check hidden route in (tabs)/_layout.tsx gets href: null
	tabsRaw, _ := os.ReadFile(filepath.Join(outDir, "src", "app", "(tabs)", "_layout.tsx"))
	if !strings.Contains(string(tabsRaw), `name="hidden_offers" options={{ href: null`) {
		t.Fatalf("non-tab screen must be declared with href: null in (tabs)/_layout.tsx")
	}

	// Check AASA omits non-existent /shop/* route
	aasaRaw, _ := os.ReadFile(filepath.Join(outDir, "server_files", ".well-known", "apple-app-site-association"))
	if strings.Contains(string(aasaRaw), "/shop/*") {
		t.Fatalf("AASA still lists non-existent /shop/* route")
	}
}

// Regression test: verifies full Woo/WP mobile runtime files, selective react-native-webview,
// AsyncStorage SDK 58 pin, data-src lazy-load priority, X-WP-TotalPages pagination, and WAF-safe POST /account/delete.
func TestExportMilestone45RuntimeAndSelectiveModules(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	// 1. Commerce kit (modern-shop) -> includes react-native-webview & full runtime routes
	if _, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "m45-shop",
		Name:       "M45 Shop",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://shop.example.com",
	}); err != nil {
		t.Fatal(err)
	}
	shopDir := filepath.Join(tmp, "m45-shop-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "m45-shop", OutputDir: shopDir}); err != nil {
		t.Fatal(err)
	}

	mustExist := []string{
		"src/core/utils/html.ts",
		"src/core/utils/gutenbergParser.ts",
		"src/core/utils/deepLinks.ts",
		"src/core/state/StoreContext.tsx",
		"src/core/components/CheckoutWebView.tsx",
		"src/core/components/CheckoutWebView.web.tsx",
		"src/app/checkout.tsx",
		"src/app/product/[id].tsx",
		"src/app/post/[id].tsx",
		"src/app/account/login.tsx",
		"src/app/account/register.tsx",
		"src/app/account/forgot-password.tsx",
		"src/app/account/orders.tsx",
		"src/app/account/order/[id].tsx",
		"src/app/account/addresses.tsx",
		"src/app/account/downloads.tsx",
		"src/app/account/wishlist.tsx",
	}
	for _, rel := range mustExist {
		if _, err := os.Stat(filepath.Join(shopDir, filepath.FromSlash(rel))); err != nil {
			t.Fatalf("missing runtime file %s: %v", rel, err)
		}
	}

	shopPkgRaw, _ := os.ReadFile(filepath.Join(shopDir, "package.json"))
	var shopPkg struct {
		Dependencies map[string]string `json:"dependencies"`
	}
	if err := json.Unmarshal(shopPkgRaw, &shopPkg); err != nil {
		t.Fatal(err)
	}
	if shopPkg.Dependencies["@react-native-async-storage/async-storage"] != "2.2.0" {
		t.Fatalf("expected async-storage 2.2.0, got %q", shopPkg.Dependencies["@react-native-async-storage/async-storage"])
	}
	if shopPkg.Dependencies["react-native-webview"] != "14.0.1" {
		t.Fatalf("expected react-native-webview 14.0.1 for commerce kit, got %q", shopPkg.Dependencies["react-native-webview"])
	}

	parserRaw, _ := os.ReadFile(filepath.Join(shopDir, "src", "core", "utils", "gutenbergParser.ts"))
	if strings.Index(string(parserRaw), `"data-src"`) < 0 || strings.Index(string(parserRaw), `"data-src"`) > strings.Index(string(parserRaw), `"src"`) {
		t.Fatal("gutenbergParser.ts must prioritize data-src BEFORE src")
	}

	apiRaw, _ := os.ReadFile(filepath.Join(shopDir, "src", "core", "api", "storeApi.ts"))
	for _, needle := range []string{"X-WP-TotalPages", "safeJson", "/wp-json/sleek/v1/account/delete", "/wp-json/sleek/v1/products/"} {
		if !strings.Contains(string(apiRaw), needle) {
			t.Fatalf("storeApi.ts missing %q", needle)
		}
	}

	// 2. Editorial kit (news-magazine) -> selectively OMITS react-native-webview!
	if _, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "m45-news",
		Name:       "M45 News",
		StarterKit: "news-magazine",
		SourceMode: "wp_live",
		WPURL:      "https://news.example.com",
	}); err != nil {
		t.Fatal(err)
	}
	newsDir := filepath.Join(tmp, "m45-news-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "m45-news", OutputDir: newsDir}); err != nil {
		t.Fatal(err)
	}
	newsPkgRaw, _ := os.ReadFile(filepath.Join(newsDir, "package.json"))
	if strings.Contains(string(newsPkgRaw), "react-native-webview") {
		t.Fatal("non-commerce news-magazine kit must selectively omit react-native-webview")
	}
}

// Regression test for pure-JSON block catalog and mobile widgets:
// Verifies all 29 pure-JSON blocks across 4 categories, TabBarStyle + Cart tab badge,
// Free-Shipping Progress Bar, 4-Step Order Tracking Timeline, Floating Support FAB,
// and selective Biometric Lock Gate + Camera Barcode Scanner Modal wiring.
func TestFixPass3TwentyNineBlocksAndP0MobileWidgets(t *testing.T) {
	catalog := BuiltInBlockCatalog()
	if len(catalog) != 45 {
		t.Fatalf("expected 45 built-in blocks, got %d", len(catalog))
	}
	wantCats := map[string]int{"Commerce": 0, "Conversion & Media": 0, "Content & Forms": 0, "Layout": 0}
	for _, item := range catalog {
		if _, ok := wantCats[item.Category]; !ok {
			t.Fatalf("unexpected block category %q for %s", item.Category, item.Type)
		}
		wantCats[item.Category]++
		def := DefaultBlockForType("blk-"+item.Type, item.Type, "")
		if def.Type != item.Type || def.Title == "" {
			t.Fatalf("DefaultBlockForType(%s) returned invalid block: %+v", item.Type, def)
		}
	}
	for cat, cnt := range wantCats {
		if cnt == 0 {
			t.Fatalf("expected non-empty category %q", cat)
		}
	}

	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "fp3-widgets",
		Name:       "FP3 Widgets",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}
	proj.Theme.TabBarStyle = "floating_pill"
	proj.Publish.FreeShippingThreshold = 99
	proj.Publish.SupportWhatsApp = "+15551234567"
	proj.Publish.EnableBiometric = false
	proj.Publish.EnableBarcode = false
	// Add all 10 new blocks onto home screen to verify schema validation + export
	newTypes := []string{
		"announcement_bar", "product_carousel", "stories_bar", "tabbed_feed",
		"promo_banner_grid", "brand_strip", "reviews_carousel", "video_spotlight",
		"trust_strip", "spacer_divider",
	}
	for _, bt := range newTypes {
		proj.Screens[0].Blocks = append(proj.Screens[0].Blocks, DefaultBlockForType("blk-"+bt, bt, ""))
	}
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}

	// 1. Export with Biometric=false & Barcode=false -> selective omission verified
	offDir := filepath.Join(tmp, "fp3-off")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "fp3-widgets", OutputDir: offDir}); err != nil {
		t.Fatalf("ExportExpoProject(off): %v", err)
	}
	if _, err := os.Stat(filepath.Join(offDir, "src", "core", "components", "BiometricLockGate.tsx")); err == nil {
		t.Fatal("BiometricLockGate.tsx must NOT be emitted when EnableBiometric=false")
	}
	if _, err := os.Stat(filepath.Join(offDir, "src", "core", "components", "BarcodeScannerModal.tsx")); err == nil {
		t.Fatal("BarcodeScannerModal.tsx must NOT be emitted when EnableBarcode=false")
	}
	if _, err := os.Stat(filepath.Join(offDir, "src", "core", "components", "SupportFab.tsx")); err != nil {
		t.Fatalf("SupportFab.tsx missing: %v", err)
	}

	tokensRaw, _ := os.ReadFile(filepath.Join(offDir, "src", "theme", "tokens.ts"))
	if !strings.Contains(string(tokensRaw), `tabBarStyle: "floating_pill"`) {
		t.Fatalf("tokens.ts missing floating_pill tabBarStyle: %s", string(tokensRaw))
	}
	tabsRaw, _ := os.ReadFile(filepath.Join(offDir, "src", "app", "(tabs)", "_layout.tsx"))
	if (!strings.Contains(string(tabsRaw), "tabBarBadge: itemCount > 0 ? itemCount : undefined") && !strings.Contains(string(tabsRaw), "tabBarBadge: itemCount > 0 ? itemCount: undefined")) || !strings.Contains(string(tabsRaw), `tokens.tabBarStyle === "floating_pill"`) {
		t.Fatal("tabs _layout.tsx missing live Cart tab badge or TabBarStyle styling")
	}
	brRaw, _ := os.ReadFile(filepath.Join(offDir, "src", "components", "BlockRenderer.tsx"))
	for _, needle := range append(newTypes, "Free Shipping", "AnnouncementBarBlock", "ProductCarouselBlock", "StoriesBarBlock", "TabbedFeedBlock") {
		if !strings.Contains(string(brRaw), needle) {
			t.Fatalf("BlockRenderer.tsx missing %q", needle)
		}
	}
	orderRaw, _ := os.ReadFile(filepath.Join(offDir, "src", "app", "account", "order", "[id].tsx"))
	for _, step := range []string{"Placed", "Processing", "Shipped", "Delivered", "Order Tracking"} {
		if !strings.Contains(string(orderRaw), step) {
			t.Fatalf("order/[id].tsx missing 4-step timeline label %q", step)
		}
	}

	// 2. Enable Biometric + Barcode -> verify real wired modal & gate are emitted!
	proj.Publish.EnableBiometric = true
	proj.Publish.EnableBarcode = true
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}
	onDir := filepath.Join(tmp, "fp3-on")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "fp3-widgets", OutputDir: onDir}); err != nil {
		t.Fatalf("ExportExpoProject(on): %v", err)
	}
	bioRaw, err := os.ReadFile(filepath.Join(onDir, "src", "core", "components", "BiometricLockGate.tsx"))
	if err != nil || !strings.Contains(string(bioRaw), "expo-local-authentication") {
		t.Fatalf("BiometricLockGate.tsx missing or unwired: %v", err)
	}
	bcRaw, err := os.ReadFile(filepath.Join(onDir, "src", "core", "components", "BarcodeScannerModal.tsx"))
	if err != nil || !strings.Contains(string(bcRaw), "expo-camera") {
		t.Fatalf("BarcodeScannerModal.tsx missing or unwired: %v", err)
	}
	layoutOnRaw, _ := os.ReadFile(filepath.Join(onDir, "src", "app", "_layout.tsx"))
	if !strings.Contains(string(layoutOnRaw), "<BiometricLockGate>") {
		t.Fatal("_layout.tsx must wrap routes in <BiometricLockGate> when EnableBiometric=true")
	}
	brOnRaw, _ := os.ReadFile(filepath.Join(onDir, "src", "components", "BarcodeScannerModal.tsx"))
	_ = brOnRaw
	brRendererOn, _ := os.ReadFile(filepath.Join(onDir, "src", "components", "BlockRenderer.tsx"))
	if !strings.Contains(string(brRendererOn), "BarcodeScannerModal") || !strings.Contains(string(brRendererOn), "lookupBarcodeSKU") {
		t.Fatal("BlockRenderer.tsx must wire BarcodeScannerModal -> lookupBarcodeSKU when EnableBarcode=true")
	}
}

// Mandatory Parity Unit Test:
// Verifies EVERY SINGLE ONE of the 29 BuiltInBlockCatalog() types has an explicit native renderer branch
// in export_runtime.go, with zero generic internal-type-name fallback and zero hardcoded /product/1 or /post/1 taps.
func TestAll29CatalogBlocksHaveNativeExportRenderers(t *testing.T) {
	catalog := BuiltInBlockCatalog()
	if len(catalog) != 45 {
		t.Fatalf("expected 45 catalog blocks, got %d", len(catalog))
	}
	rendered := buildBlockRendererTSX(FeatureFlags{
		HasCommerce:     true,
		HasWebEmbed:     true,
		EnableBarcode:   true,
		EnablePush:      true,
		EnableFlashList: true,
	})
	for _, item := range catalog {
		branch := `block.type === "` + item.Type + `"`
		if !strings.Contains(rendered, branch) {
			t.Fatalf(" parity failure: catalog block %q has no explicit native renderer branch (%s) in export_runtime.go", item.Type, branch)
		}
	}
	// Zero generic uppercase internal type name fallback
	if strings.Contains(rendered, `block.type.replace(/_/g, " ")`) {
		t.Fatal("BlockRenderer still contains generic internal block-type fallback")
	}
	// Zero hardcoded /product/1 or /post/1
	for _, bad := range []string{`router.push("/product/1"`, `router.push("/post/1"`} {
		if strings.Contains(rendered, bad) {
			t.Fatalf("BlockRenderer still hardcodes %s", bad)
		}
	}
	// Zero fabricated demo products or fake "Verified" reviews hardcoded inside BlockRenderer
	for _, fake := range []string{"Workspace Studio", "Studio Sound", "Morning Ritual", "Maya R."} {
		if strings.Contains(rendered, fake) {
			t.Fatalf("BlockRenderer still contains hardcoded demo text %q", fake)
		}
	}
}

// Mandatory Zero-Unused-Modules Unit Test:
// Exports all 3 test kits with optional capabilities enabled and verifies every optional npm package
// in package.json is genuinely imported in src/ and PermissionDisclosureModal is actively wired.
func TestExportedPackagesHaveZeroUnusedModules(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	cases := []struct {
		slug     string
		starter  string
		setup    func(*AppProject)
		optional []string
	}{
		{
			slug:    "kit-shop",
			starter: "modern-shop",
			setup: func(p *AppProject) {
				p.Publish.EnableHaptics = true
				p.Publish.EnableSharing = true
				p.Publish.EnablePush = true
				p.Publish.EnableFlashList = true
			},
			optional: []string{"expo-haptics", "expo-sharing", "expo-notifications", "@shopify/flash-list", "react-native-webview"},
		},
		{
			slug:    "kit-news",
			starter: "news-magazine",
			setup: func(p *AppProject) {
				p.Publish.EnableAudio = true
				p.Publish.EnableTTS = true
			},
			optional: []string{"expo-audio", "expo-speech"},
		},
		{
			slug:    "kit-lms",
			starter: "courses-lms",
			setup: func(p *AppProject) {
				p.Publish.EnableBiometric = true
				p.Publish.EnableBarcode = true
			},
			optional: []string{"expo-local-authentication", "expo-camera"},
		},
	}

	for _, tc := range cases {
		proj, err := mgr.Create(ipc.AppCreateParams{
			Slug:       tc.slug,
			Name:       tc.slug,
			StarterKit: tc.starter,
			SourceMode: "wp_live",
			WPURL:      "https://example.com",
		})
		if err != nil {
			t.Fatalf("Create %s: %v", tc.slug, err)
		}
		tc.setup(&proj)
		if err := mgr.Save(proj); err != nil {
			t.Fatalf("Save %s: %v", tc.slug, err)
		}
		outDir := filepath.Join(tmp, tc.slug+"-out")
		if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: tc.slug, OutputDir: outDir}); err != nil {
			t.Fatalf("Export %s: %v", tc.slug, err)
		}

		// Read package.json
		pkgRaw, err := os.ReadFile(filepath.Join(outDir, "package.json"))
		if err != nil {
			t.Fatal(err)
		}
		var pkg struct {
			Dependencies map[string]string `json:"dependencies"`
		}
		if err := json.Unmarshal(pkgRaw, &pkg); err != nil {
			t.Fatal(err)
		}

		// Concatenate all exported src/**/*.ts(x)
		var allSrc strings.Builder
		_ = filepath.WalkDir(filepath.Join(outDir, "src"), func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return nil
			}
			if strings.HasSuffix(p, ".ts") || strings.HasSuffix(p, ".tsx") {
				b, _ := os.ReadFile(p)
				allSrc.Write(b)
				allSrc.WriteByte('\n')
			}
			return nil
		})
		srcText := allSrc.String()

		// Every optional dependency in package.json MUST be imported in src/!
		allOptionalPkgs := []string{
			"expo-haptics", "expo-sharing", "expo-notifications", "expo-audio",
			"expo-speech", "expo-camera", "expo-local-authentication",
			"@shopify/flash-list", "react-native-webview", "react-native-reanimated",
		}
		for _, dep := range allOptionalPkgs {
			if _, present := pkg.Dependencies[dep]; present {
				if !strings.Contains(srcText, `"`+dep+`"`) && !strings.Contains(srcText, `'`+dep+`'`) {
					t.Fatalf(" failure (%s): package %q is in package.json but never imported in src/", tc.slug, dep)
				}
			}
		}
		for _, want := range tc.optional {
			if _, present := pkg.Dependencies[want]; !present {
				t.Fatalf(" failure (%s): expected %q in package.json", tc.slug, want)
			}
		}
		// storeApi.ts must NOT default includeAuth=true
		apiRaw, _ := os.ReadFile(filepath.Join(outDir, "src", "core", "api", "storeApi.ts"))
		if !strings.Contains(string(apiRaw), "includeAuth = false") {
			t.Fatalf(" failure (%s): storeHeaders must default includeAuth = false", tc.slug)
		}
	}
}

// Mandatory Hash-Protected Re-Export Test:
// Verifies re-exporting preserves customized user/AI files while updating untouched generated files.
func TestReExportPreservesCustomizedUserFiles(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "reexport-safe",
		Name:       "ReExport Safe",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://mystore.example.com",
	})
	if err != nil {
		t.Fatal(err)
	}
	if proj.Publish.BundleID != "com.example.mystore.app" {
		t.Fatalf(" failure: expected domain-derived bundle ID com.example.mystore.app, got %q", proj.Publish.BundleID)
	}

	outDir := filepath.Join(tmp, "reexport-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "reexport-safe", OutputDir: outDir}); err != nil {
		t.Fatal(err)
	}

	// Simulate user/AI customizing BlockRenderer.tsx
	brPath := filepath.Join(outDir, "src", "components", "BlockRenderer.tsx")
	origBR, err := os.ReadFile(brPath)
	if err != nil {
		t.Fatal(err)
	}
	customComment := "// USER_CUSTOM_EDIT_DO_NOT_OVERWRITE\n"
	if err := os.WriteFile(brPath, append([]byte(customComment), origBR...), 0o644); err != nil {
		t.Fatal(err)
	}

	// Change theme accent in Studio and re-export to the same folder
	proj.Theme.PrimaryHex = "#10B981"
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}
	res2, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "reexport-safe", OutputDir: outDir})
	if err != nil {
		t.Fatalf("second ExportExpoProject: %v", err)
	}

	// 1. Customized BlockRenderer.tsx MUST be preserved!
	afterBR, _ := os.ReadFile(brPath)
	if !strings.Contains(string(afterBR), "USER_CUSTOM_EDIT_DO_NOT_OVERWRITE") {
		t.Fatal("re-export overwrote user-customized BlockRenderer.tsx")
	}
	preservedFound := false
	for _, pf := range res2.PreservedFiles {
		if pf == "src/components/BlockRenderer.tsx" {
			preservedFound = true
		}
	}
	if !preservedFound {
		t.Fatalf("expected BlockRenderer.tsx in PreservedFiles, got %v", res2.PreservedFiles)
	}

	// 2. Untouched tokens.ts MUST be updated with the new accent color!
	tokensAfter, _ := os.ReadFile(filepath.Join(outDir, "src", "theme", "tokens.ts"))
	if !strings.Contains(string(tokensAfter), "#10B981") {
		t.Fatalf("expected untouched tokens.ts to update to #10B981, got %s", string(tokensAfter))
	}
}

// Backward-compatibility & theme-export parity test:
// 1. Legacy v0.1.0 app.json without color_style/gradient_end_hex/gradient_angle/surface_mood/density
//    loads cleanly, defaults safely, and exports valid Expo SDK 58 theme tokens.
// 2. Updated gradient + surface mood + density + floating_pill settings persist and export faithfully.
func TestLegacyThemeMigrationAndGradientExportParity(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "legacy-theme",
		Name:       "Legacy Theme App",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}

	// Simulate an older saved v0.1.0 app.json lacking all new optional ThemeConfig keys.
	manifestPath := filepath.Join(tmp, "apps", "legacy-theme", "app.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["theme"] = map[string]any{
		"primary_hex": "#0284C7",
		"dark_hex":    "#38BDF8",
		"mode":        "light",
		"font_preset": "Inter Clean",
		"radius":      "soft",
	}
	legacyBytes, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(manifestPath, legacyBytes, 0o644); err != nil {
		t.Fatal(err)
	}

	loaded, err := mgr.Load("legacy-theme")
	if err != nil {
		t.Fatalf("Load legacy app.json failed: %v", err)
	}
	if loaded.Theme.PrimaryHex != "#0284C7" {
		t.Fatalf("legacy primary_hex lost: %q", loaded.Theme.PrimaryHex)
	}
	norm := NormalizeThemeConfig(loaded.Theme)
	if norm.ColorStyle != "solid" || norm.GradientAngle != 135 || norm.SurfaceMood != "clean" || norm.Density != "balanced" || norm.TabBarStyle != "standard" {
		t.Fatalf("unexpected legacy normalized defaults: %+v", norm)
	}

	legacyOut := filepath.Join(tmp, "legacy-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "legacy-theme", OutputDir: legacyOut}); err != nil {
		t.Fatalf("Export legacy project failed: %v", err)
	}
	legacyTokens, _ := os.ReadFile(filepath.Join(legacyOut, "src", "theme", "tokens.ts"))
	for _, want := range []string{`primary: "#0284C7"`, `colorStyle: "solid"`, `gradientAngle: 135`, `surfaceMood: "clean"`, `density: "balanced"`} {
		if !strings.Contains(string(legacyTokens), want) {
			t.Fatalf("legacy tokens.ts missing %s:\n%s", want, string(legacyTokens))
		}
	}

	// Upgrade theme to Gradient + Warm Paper + Airy density + Floating Pill tab bar, preserving blocks/content.
	origScreenCount := len(loaded.Screens)
	origHomeBlocks := len(loaded.Screens[0].Blocks)
	loaded.Theme.PrimaryHex = "#2563EB"
	loaded.Theme.DarkHex = "#60A5FA"
	loaded.Theme.ColorStyle = "gradient"
	loaded.Theme.GradientEndHex = "#7C3AED"
	loaded.Theme.GradientAngle = 135
	loaded.Theme.SurfaceMood = "warm_paper"
	loaded.Theme.Density = "airy"
	loaded.Theme.TabBarStyle = "floating_pill"
	if err := mgr.Save(loaded); err != nil {
		t.Fatalf("Save upgraded theme failed: %v", err)
	}

	reloaded, err := mgr.Load("legacy-theme")
	if err != nil {
		t.Fatalf("Reload upgraded project failed: %v", err)
	}
	if len(reloaded.Screens) != origScreenCount || len(reloaded.Screens[0].Blocks) != origHomeBlocks {
		t.Fatalf("theme update altered screen/block structure")
	}
	if reloaded.Theme.ColorStyle != "gradient" || reloaded.Theme.GradientEndHex != "#7C3AED" || reloaded.Theme.SurfaceMood != "warm_paper" || reloaded.Theme.Density != "airy" {
		t.Fatalf("upgraded theme fields did not persist: %+v", reloaded.Theme)
	}

	gradOut := filepath.Join(tmp, "grad-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "legacy-theme", OutputDir: gradOut}); err != nil {
		t.Fatalf("Export gradient project failed: %v", err)
	}
	gradTokens, _ := os.ReadFile(filepath.Join(gradOut, "src", "theme", "tokens.ts"))
	for _, want := range []string{`primary: "#2563EB"`, `colorStyle: "gradient"`, `gradientEnd: "#7C3AED"`, `gradientAngle: 135`, `surfaceMood: "warm_paper"`, `density: "airy"`, `tabBarStyle: "floating_pill"`} {
		if !strings.Contains(string(gradTokens), want) {
			t.Fatalf("gradient tokens.ts missing %s:\n%s", want, string(gradTokens))
		}
	}
	hookRaw, _ := os.ReadFile(filepath.Join(gradOut, "src", "hooks", "useThemeTokens.ts"))
	for _, want := range []string{"pickContrastInk", "contrastRatio", "accentInk", "spacing", "surfaceMood"} {
		if !strings.Contains(string(hookRaw), want) {
			t.Fatalf("useThemeTokens.ts missing %s", want)
		}
	}
	// Solid legacy project MUST NOT bundle expo-linear-gradient (0 bytes added when Solid).
	legacyPkgRaw, _ := os.ReadFile(filepath.Join(legacyOut, "package.json"))
	if strings.Contains(string(legacyPkgRaw), "expo-linear-gradient") {
		t.Fatalf("solid project should not include expo-linear-gradient in package.json")
	}
	legacyAccentRaw, _ := os.ReadFile(filepath.Join(legacyOut, "src", "core", "components", "AccentSurface.tsx"))
	if strings.Contains(string(legacyAccentRaw), "expo-linear-gradient") {
		t.Fatalf("solid AccentSurface.tsx should not import expo-linear-gradient")
	}
	// Gradient project MUST include expo-linear-gradient & wire LinearGradient + Linking tel:/mailto: handling.
	gradPkgRaw, _ := os.ReadFile(filepath.Join(gradOut, "package.json"))
	if !strings.Contains(string(gradPkgRaw), `"expo-linear-gradient"`) {
		t.Fatalf("gradient project missing expo-linear-gradient in package.json")
	}
	gradAccentRaw, _ := os.ReadFile(filepath.Join(gradOut, "src", "core", "components", "AccentSurface.tsx"))
	if !strings.Contains(string(gradAccentRaw), "LinearGradient") {
		t.Fatalf("gradient AccentSurface.tsx missing LinearGradient")
	}
	brRaw, _ := os.ReadFile(filepath.Join(gradOut, "src", "components", "BlockRenderer.tsx"))
	for _, want := range []string{"Linking.openURL", "AccentSurface", "tokens.accentInk", "tokens.spacing.sectionGap"} {
		if !strings.Contains(string(brRaw), want) {
			t.Fatalf("BlockRenderer.tsx missing %s", want)
		}
	}
	_ = proj
}
