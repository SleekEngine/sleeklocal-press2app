package project

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func mustReadExportedFile(t *testing.T, root string, rel ...string) string {
	t.Helper()
	p := filepath.Join(append([]string{root}, rel...)...)
	raw, err := os.ReadFile(p)
	if err != nil {
		t.Fatalf("read exported file %s: %v", p, err)
	}
	return string(raw)
}

func TestExportRuntimeHardeningAcrossDiverseKits(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	mgr.SetTemplatesDir(filepath.Join(tmp, "templates"))

	// Kit 1: modern-shop (commerce + live WordPress URL + floating pill + full blocks)
	shopProj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "shop-hardening",
		Name:       "Nordic Craft Shop",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://nordiccraft.example.org",
	})
	if err != nil {
		t.Fatalf("Create shop-hardening: %v", err)
	}
	shopProj.Source.SiteName = "Nordic Craft Store"
	shopProj.Source.BridgePluginReady = true
	shopProj.Theme.TabBarStyle = "floating_pill"
	if err := mgr.Save(shopProj); err != nil {
		t.Fatalf("Save shop-hardening: %v", err)
	}
	shopOut := filepath.Join(tmp, "out-shop")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      "shop-hardening",
		OutputDir: shopOut,
	}); err != nil {
		t.Fatalf("Export shop-hardening: %v", err)
	}

	// Kit 2: blank-canvas with drawer_only + empty bottom_tabs + no "home" screen id
	drawerProj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "drawer-only-app",
		Name:       "Minimal Drawer App",
		StarterKit: "blank-canvas",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create drawer-only-app: %v", err)
	}
	drawerProj.Theme.NavigationMode = "drawer_only"
	drawerProj.BottomTabs = nil
	if len(drawerProj.Screens) > 0 {
		drawerProj.Screens[0].ID = "landing"
	}
	if err := mgr.Save(drawerProj); err != nil {
		t.Fatalf("Save drawer-only-app: %v", err)
	}
	drawerOut := filepath.Join(tmp, "out-drawer")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      "drawer-only-app",
		OutputDir: drawerOut,
	}); err != nil {
		t.Fatalf("Export drawer-only-app: %v", err)
	}

	// Kit 3: salon-spa-booking with biometric + barcode + push + 18+ age gate + ATT + GDPR off
	salonProj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "salon-compliance-app",
		Name:       "Atelier Salon",
		StarterKit: "salon-spa-booking",
		SourceMode: "wp_live",
		WPURL:      "https://ateliersalon.example.org",
	})
	if err != nil {
		t.Fatalf("Create salon-compliance-app: %v", err)
	}
	salonProj.Source.BridgePluginReady = true
	salonProj.Publish.EnableBiometric = true
	salonProj.Publish.EnableBarcode = true
	salonProj.Publish.EnablePush = true
	salonProj.Publish.EASProjectID = "550e8400-e29b-41d4-a716-446655440000"
	salonProj.Publish.AudienceAgeRating = "restricted_18"
	salonProj.Publish.EnableCrossAppTracking = true
	salonProj.Publish.EnableGDPRConsent = false
	if err := mgr.Save(salonProj); err != nil {
		t.Fatalf("Save salon-compliance-app: %v", err)
	}
	salonOut := filepath.Join(tmp, "out-salon")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      "salon-compliance-app",
		OutputDir: salonOut,
	}); err != nil {
		t.Fatalf("Export salon-compliance-app: %v", err)
	}

	// Verify app-schema.json always emits source.site_name and drawer_only keeps valid (tabs)/index.tsx
	var shopSchema map[string]any
	if err := json.Unmarshal([]byte(mustReadExportedFile(t, shopOut, "src", "config", "app-schema.json")), &shopSchema); err != nil {
		t.Fatalf("unmarshal shop app-schema.json: %v", err)
	}
	srcMap, _ := shopSchema["source"].(map[string]any)
	if _, hasSiteName := srcMap["site_name"]; !hasSiteName {
		t.Fatal("app-schema.json must always include source.site_name")
	}

	if _, err := os.Stat(filepath.Join(drawerOut, "src", "app", "(tabs)", "index.tsx")); err != nil {
		t.Fatalf("drawer_only export with non-home initial screen must still generate src/app/(tabs)/index.tsx: %v", err)
	}
	drawerTabsLayout := mustReadExportedFile(t, drawerOut, "src", "app", "(tabs)", "_layout.tsx")
	if !strings.Contains(drawerTabsLayout, `name="index"`) {
		t.Fatal("drawer_only (tabs)/_layout.tsx must include index screen")
	}

	// AppDrawer must never reference user.email and must defer external browser open after closing modal.
	for _, outDir := range []string{shopOut, drawerOut, salonOut} {
		drawerTSX := mustReadExportedFile(t, outDir, "src", "core", "components", "AppDrawer.tsx")
		if strings.Contains(drawerTSX, "user.email") {
			t.Fatalf("%s AppDrawer.tsx still references invalid user.email property", outDir)
		}
		if !strings.Contains(drawerTSX, "setTimeout(") || !strings.Contains(drawerTSX, "resolveTabRoute(") {
			t.Fatalf("%s AppDrawer.tsx missing deferred external open or resolveTabRoute", outDir)
		}
		blockRenderer := mustReadExportedFile(t, outDir, "src", "components", "BlockRenderer.tsx")
		if strings.Contains(blockRenderer, "Add Video URL in Studio") {
			t.Fatalf("%s BlockRenderer.tsx must never contain placeholder 'Add Video URL in Studio'", outDir)
		}
	}

	// Checkout WebView security, origin allowlist, Android BackHandler, memoized source, GPC injection.
	checkoutTSX := mustReadExportedFile(t, shopOut, "src", "core", "components", "CheckoutWebView.tsx")
	for _, needle := range []string{
		`originWhitelist={["https://*", "http://*"]}`,
		"isSameStoreOrigin(",
		"BackHandler.addEventListener",
		"useMemo(",
		"globalPrivacyControl",
		"handleExternalCheckoutUrl(",
	} {
		if !strings.Contains(checkoutTSX, needle) {
			t.Fatalf("CheckoutWebView.tsx missing %q", needle)
		}
	}
	if strings.Contains(checkoutTSX, `originWhitelist={["*"]}`) {
		t.Fatal("CheckoutWebView.tsx must not use wildcard originWhitelist")
	}

	// Deep links & external intent scheme allowlist
	deepLinksTS := mustReadExportedFile(t, shopOut, "src", "core", "utils", "deepLinks.ts")
	for _, needle := range []string{
		"ALLOWED_EXTERNAL_SCHEMES",
		"export function resolveTabRoute(",
		"handleExternalCheckoutUrl(",
	} {
		if !strings.Contains(deepLinksTS, needle) {
			t.Fatalf("deepLinks.ts missing %q", needle)
		}
	}

	// StoreContext: single guest cart merge on login, session expiry subscription, push token re-sync, clearLocalUserData
	storeCtxTSX := mustReadExportedFile(t, shopOut, "src", "core", "state", "StoreContext.tsx")
	for _, needle := range []string{
		"onSessionExpired(",
		"res.cart_merged === false",
		"clearLocalUserData",
		"sleek_push_token_v1",
		"clearOfflineArticles()",
	} {
		if !strings.Contains(storeCtxTSX, needle) {
			t.Fatalf("StoreContext.tsx missing %q", needle)
		}
	}

	// Store API: refresh clears tokens on 400/401/403, /sleek/v1/comments, clean public fallback, 409 retry, Unicode attr key, safe bootstrap
	storeAPITS := mustReadExportedFile(t, shopOut, "src", "core", "api", "storeApi.ts")
	for _, needle := range []string{
		"clearStoredAuthTokens(true)",
		"export function onSessionExpired(",
		"/wp-json/sleek/v1/comments",
		"rest_no_route",
		"res.status === 409",
		"\\p{L}",
		"currency_prefix",
		"currency_suffix",
	} {
		if !strings.Contains(storeAPITS, needle) {
			t.Fatalf("storeApi.ts missing %q", needle)
		}
	}
	bootstrapTS := mustReadExportedFile(t, shopOut, "src", "core", "api", "bootstrap.ts")
	if !strings.Contains(bootstrapTS, "liveLayoutHydrationPromise") || !strings.Contains(bootstrapTS, "safeJson") {
		t.Fatal("bootstrap.ts missing singleton liveLayoutHydrationPromise or safeJson guard")
	}

	// Currency formatting & Gutenberg parser fixes
	htmlTS := mustReadExportedFile(t, shopOut, "src", "core", "utils", "html.ts")
	if !strings.Contains(htmlTS, "clampMinorUnit") || !strings.Contains(htmlTS, "suffix?: string") {
		t.Fatal("html.ts missing clampMinorUnit or currency prefix/suffix support")
	}
	gutenbergParserTS := mustReadExportedFile(t, shopOut, "src", "core", "utils", "gutenbergParser.ts")
	for _, needle := range []string{
		"flattenNestedGalleryFigures",
		"normalizeSafeHttpUrl",
		"wp-block-button__link",
	} {
		if !strings.Contains(gutenbergParserTS, needle) {
			t.Fatalf("gutenbergParser.ts missing %q", needle)
		}
	}
	gutenbergRendererTSX := mustReadExportedFile(t, shopOut, "src", "core", "components", "GutenbergRenderer.tsx")
	if !strings.Contains(gutenbergRendererTSX, "Linking.openURL") {
		t.Fatal("GutenbergRenderer.tsx buttons must open safe http/https URLs")
	}

	// BlockRenderer: lightweight props.style overrides, ListingCards absoluteFill, Reviews custom binding, ContactForm i18n, WebEmbed allowlist
	shopBlocks := mustReadExportedFile(t, shopOut, "src", "components", "BlockRenderer.tsx")
	for _, needle := range []string{
		"function resolveBlockVisualOverrides(",
		"StyleSheet.absoluteFill",
		`data_binding === "custom"`,
		"hasValidBookingUrl",
		"correo",
		"normalizeHex6",
		"total_fees",
		"decodeHtmlEntities",
		"AbortController",
	} {
		if !strings.Contains(shopBlocks, needle) {
			t.Fatalf("BlockRenderer.tsx missing %q", needle)
		}
	}

	// Root layout navigation readiness + DeleteAccount guest gate + clearLocalUserData
	rootLayout := mustReadExportedFile(t, shopOut, "src", "app", "_layout.tsx")
	if !strings.Contains(rootLayout, "useRootNavigationState") {
		t.Fatal("_layout.tsx must wait for rootNavigationState?.key before router.replace")
	}
	delRoute := mustReadExportedFile(t, shopOut, "src", "app", "delete-account.tsx")
	if !strings.Contains(delRoute, "clearLocalUserData") {
		t.Fatal("delete-account.tsx must call clearLocalUserData on deletion")
	}
	delComp := mustReadExportedFile(t, shopOut, "src", "core", "compliance", "DeleteAccountScreen.tsx")
	if !strings.Contains(delComp, "Sign In Required") {
		t.Fatal("DeleteAccountScreen.tsx must gate on logged-in state")
	}

	// Shop PDP, Post Detail, Offline Reader, and Order Re-order hardening
	pdpTSX := mustReadExportedFile(t, shopOut, "src", "app", "product", "[id].tsx")
	for _, needle := range []string{
		"resolveDeepLinkTargetAsync",
		"resolveTabRoute(\"cart\")",
		"Math.max(minQty, Math.min(maxQty, q))",
		"pair.value !== \"\"",
		"flashAddedConfirm()",
		"\"#059669\"",
		"name=\"check\"",
		"readPdpBlockConfig()",
		"GutenbergRenderer",
		"parseHtmlToGutenbergNodes",
		"@expo/vector-icons/Ionicons",
		"name={wished ? \"heart\" : \"heart-outline\"}",
		"\"#F43F5E\"",
		"<Stack.Screen options={headerOptions}",
		"fetchProductDetailExtra",
		"submitProductReview",
		"Write a Review",
		"KeyboardAvoidingView",
		"COLOR_SWATCH_MAP",
		"Buy Now",
		"router.push(\"/checkout\"",
		"copyToClipboard(",
		"recentProducts",
		"You May Also Like",
		"Recently Viewed",
	} {
		if !strings.Contains(pdpTSX, needle) {
			t.Fatalf("product/[id].tsx missing %q", needle)
		}
	}
	if strings.Contains(pdpTSX, "stripHtml(") {
		t.Fatal("product/[id].tsx must render rich descriptions via GutenbergRenderer, not stripHtml()")
	}
	if strings.Contains(pdpTSX, "Share.share(") {
		t.Fatal("product/[id].tsx must copy SKUs via copyToClipboard (expo-clipboard), never Share.share()")
	}

	// Verify Store API Bridge /detail, POST /reviews, and 24-item zero-plugin variation cap
	for _, needle := range []string{
		"/wp-json/sleek/v1/products/",
		"/detail",
		"/reviews",
		"fetchProductDetailExtra",
		"submitProductReview",
		".slice(0, 24)",
		"price_range",
	} {
		if !strings.Contains(storeAPITS, needle) {
			t.Fatalf("storeApi.ts missing %q", needle)
		}
	}

	// Verify selective expo-clipboard manifest inclusion (included on commerce, omitted on editorial news-magazine)
	shopPkg := mustReadExportedFile(t, shopOut, "package.json")
	if !strings.Contains(shopPkg, `"expo-clipboard"`) {
		t.Fatal("commerce export package.json must selectively include expo-clipboard")
	}
	shopClipboard := mustReadExportedFile(t, shopOut, "src", "core", "utils", "clipboard.ts")
	if !strings.Contains(shopClipboard, "Clipboard.setStringAsync") {
		t.Fatal("commerce export clipboard.ts must call Clipboard.setStringAsync")
	}
	newsPkg := mustReadExportedFile(t, drawerOut, "package.json")
	if strings.Contains(newsPkg, `"expo-clipboard"`) {
		t.Fatal("non-commerce news-magazine export package.json must omit expo-clipboard")
	}
	newsClipboard := mustReadExportedFile(t, drawerOut, "src", "core", "utils", "clipboard.ts")
	if strings.Contains(newsClipboard, `from "expo-clipboard"`) {
		t.Fatal("non-commerce clipboard.ts must not import expo-clipboard")
	}

	// Verify product_detail block props parity & clean Action (never bogus Target: "cart") in app-schema.json
	shopSchemaText := mustReadExportedFile(t, shopOut, "src", "config", "app-schema.json")
	for _, needle := range []string{
		`"pdp_preset"`,
		`"details_style"`,
		`"show_buy_now"`,
		`"show_qty_stepper"`,
		`"show_specs"`,
		`"show_reviews"`,
		`"show_related"`,
		`"show_recent"`,
		`"show_trust_bar"`,
		`"show_sku_stock"`,
		`"trust_item_1"`,
		`"trust_item_2"`,
	} {
		if !strings.Contains(shopSchemaText, needle) {
			t.Fatalf("app-schema.json missing PDP prop %q", needle)
		}
	}
	loadedShop, err := mgr.Load(shopProj.Slug)
	if err != nil {
		t.Fatalf("Load shop project: %v", err)
	}
	foundPDPBlock := false
	for _, scr := range loadedShop.Screens {
		for _, blk := range scr.Blocks {
			if blk.Type == "product_detail" {
				foundPDPBlock = true
				if blk.Action.Type != "none" || blk.Action.Target == "cart" {
					t.Fatalf("product_detail default action must be none (never Target=cart); got %+v", blk.Action)
				}
			}
		}
	}
	if !foundPDPBlock {
		t.Fatal("expected product_detail block in modern-shop starter kit")
	}
	blockRendererTSX := mustReadExportedFile(t, shopOut, "src", "components", "BlockRenderer.tsx")
	for _, needle := range []string{
		"function UnifiedProductCard(",
		"function ProductQuickAddButton(",
		"@expo/vector-icons/Ionicons",
		`name={wished ? "heart" : "heart-outline"}`,
		`"#059669"`,
		`name="check"`,
		`hideCheckoutCta={hasCheckoutHandoff}`,
		`!hideCheckoutCta`,
		// Commerce & editorial block parity assertions
		`layoutStyle === "photo_circles"`,
		`layoutStyle === "photo_cards"`,
		`categoryId: String(catId)`,
		"function HeroSliderBlock(",
		"function HeroScrimOverlay(",
		"function RichTextBlock(",
		"Explore →",
		"Biometric App Lock",
		"Buy Again",
		"hasLegalLinksBlock",
		"POPULAR SEARCHES",
		`gridViewMode === "list"`,
		"injectedJavaScript",
		".site-header",
		"evaluateLocalHoursOpen",
		"Booking Request",
		"Instant Booking Link",
		`wp:cpt_`,
		"#065F46",
		`st.text_size || st.font_size`,
		`lock: "lock"`,
		`clock: "clock"`,
		`copyToClipboard(code)`,
		`b.type === "search_bar"`,
		`/\b(cart|bag|order)\b/i`,
		`name="trash-2"`,
	} {
		if !strings.Contains(blockRendererTSX, needle) {
			t.Fatalf("BlockRenderer.tsx missing %q", needle)
		}
	}
	if strings.Contains(blockRendererTSX, "#bae6fd") {
		t.Fatal("BlockRenderer.tsx bento_grid must not contain hardcoded #bae6fd tint")
	}

	// Verify theme tokens, nav chrome, overlays, and account sub-screens parity
	themeTokensTS := mustReadExportedFile(t, shopOut, "src", "hooks", "useThemeTokens.ts")
	if !strings.Contains(themeTokensTS, `errorText: isDark ? "#F87171" : "#DC2626"`) {
		t.Fatal("useThemeTokens.ts missing dark-safe errorText token")
	}
	tabsLayoutTSX := mustReadExportedFile(t, shopOut, "src", "app", "(tabs)", "_layout.tsx")
	for _, needle := range []string{
		"width: 22",
		"borderWidth: 3",
		"#131C2E",
	} {
		if !strings.Contains(tabsLayoutTSX, needle) {
			t.Fatalf("(tabs)/_layout.tsx missing %q", needle)
		}
	}
	screenViewTSX := mustReadExportedFile(t, shopOut, "src", "screens", "ScreenView.tsx")
	if !strings.Contains(screenViewTSX, `accessibilityLabel="Go back"`) || !strings.Contains(screenViewTSX, "chevron-left") {
		t.Fatal("ScreenView.tsx must render back navigation bar for hidden secondary routes")
	}
	splashTSX := mustReadExportedFile(t, shopOut, "src", "core", "components", "SplashTransitionOverlay.tsx")
	for _, needle := range []string{
		`logoMode === "monogram"`,
		"Animated.loop(",
	} {
		if !strings.Contains(splashTSX, needle) {
			t.Fatalf("SplashTransitionOverlay.tsx missing %q", needle)
		}
	}
	drawerSalonTSX := mustReadExportedFile(t, salonOut, "src", "core", "components", "AppDrawer.tsx")
	if !strings.Contains(drawerSalonTSX, "fetchWordPressCategories") {
		t.Fatal("AppDrawer.tsx must support WordPress post categories for non-commerce apps")
	}
	offlineBannerTSX := mustReadExportedFile(t, shopOut, "src", "core", "compliance", "OfflineBanner.tsx")
	if !strings.Contains(offlineBannerTSX, "useSafeAreaInsets") {
		t.Fatal("OfflineBanner.tsx must use safe-area top inset")
	}
	supportFabTSX := mustReadExportedFile(t, shopOut, "src", "core", "components", "SupportFab.tsx")
	if !strings.Contains(supportFabTSX, "width: 52") {
		t.Fatal("SupportFab.tsx must render compact circular 52x52 action button")
	}
	loginTSX := mustReadExportedFile(t, shopOut, "src", "app", "account", "login.tsx")
	registerTSX := mustReadExportedFile(t, shopOut, "src", "app", "account", "register.tsx")
	if !strings.Contains(loginTSX, "eye-off") || !strings.Contains(registerTSX, "eye-off") {
		t.Fatal("login.tsx and register.tsx must include password visibility eye toggle")
	}
	ordersRouteTSX := mustReadExportedFile(t, shopOut, "src", "app", "account", "orders.tsx")
	if !strings.Contains(ordersRouteTSX, "Could Not Load Orders") || !strings.Contains(ordersRouteTSX, "Retry") {
		t.Fatal("orders.tsx must render distinct error state with Retry action")
	}
	addressesTSX := mustReadExportedFile(t, shopOut, "src", "app", "account", "addresses.tsx")
	if !strings.Contains(addressesTSX, "Same as Billing") {
		t.Fatal("addresses.tsx must include Same as Billing toggle")
	}
	downloadsTSX := mustReadExportedFile(t, shopOut, "src", "app", "account", "downloads.tsx")
	if !strings.Contains(downloadsTSX, "EmptyStateCard") {
		t.Fatal("downloads.tsx must render EmptyStateCard when empty")
	}
	wishlistTSX := mustReadExportedFile(t, shopOut, "src", "app", "account", "wishlist.tsx")
	if !strings.Contains(wishlistTSX, "Move to Cart") || !strings.Contains(wishlistTSX, "sleek_wishlist_cache_v1") {
		t.Fatal("wishlist.tsx must support Move to Cart and offline snapshot cache")
	}
	ageGateRouteTSX := mustReadExportedFile(t, salonOut, "src", "core", "compliance", "AgeGateModal.tsx")
	if !strings.Contains(ageGateRouteTSX, "Change Selection") {
		t.Fatal("AgeGateModal.tsx must allow undoing an accidental under-18 tap")
	}
	postDetailRouteTSX := mustReadExportedFile(t, shopOut, "src", "app", "post", "[id].tsx")
	if !strings.Contains(postDetailRouteTSX, "headerRight") || !strings.Contains(postDetailRouteTSX, "show_font_controls") {
		t.Fatal("post/[id].tsx must expose header bookmark/share actions and honor show_font_controls")
	}
	reportContentTSX := mustReadExportedFile(t, shopOut, "src", "app", "report-content.tsx")
	if !strings.Contains(reportContentTSX, "setTimeout(") {
		t.Fatal("report-content.tsx must allow confirmation card to remain visible before navigating back")
	}
	if strings.Contains(blockRendererTSX, "Share.share(") {
		t.Fatal("BlockRenderer.tsx must never use Share.share() for clipboard copy")
	}
	if strings.Contains(blockRendererTSX, `wished ? "Saved": "Save"`) {
		t.Fatal("BlockRenderer.tsx must use Ionicons hearts instead of raw Save/Saved text pills")
	}

	// Verify KeyboardAvoidingView across auth, addresses, comments, delete-account, report-content, and ScreenView
	for _, rel := range [][]string{
		{"src", "app", "account", "login.tsx"},
		{"src", "app", "account", "register.tsx"},
		{"src", "app", "account", "forgot-password.tsx"},
		{"src", "app", "account", "addresses.tsx"},
		{"src", "app", "post", "[id].tsx"},
		{"src", "core", "compliance", "DeleteAccountScreen.tsx"},
		{"src", "core", "compliance", "ReportCommentSheet.tsx"},
		{"src", "screens", "ScreenView.tsx"},
	} {
		txt := mustReadExportedFile(t, shopOut, rel...)
		if !strings.Contains(txt, "KeyboardAvoidingView") {
			t.Fatalf("%s must wrap inputs in KeyboardAvoidingView", strings.Join(rel, "/"))
		}
	}

	// Verify checkout double-header removal + native Order Receipt
	checkoutRouteTSX := mustReadExportedFile(t, shopOut, "src", "app", "checkout.tsx")
	for _, needle := range []string{
		"<Stack.Screen",
		"Track My Order",
		"Continue Shopping",
		`"#059669"`,
		`name="check"`,
	} {
		if !strings.Contains(checkoutRouteTSX, needle) {
			t.Fatalf("checkout.tsx missing %q", needle)
		}
	}
	if strings.Contains(checkoutRouteTSX, ">Secure Checkout<") {
		t.Fatal("checkout.tsx must not render a duplicate custom 'Secure Checkout' header beneath native Stack header")
	}

	// Verify WCAG AA pickContrastInk threshold, AccentSurface dark veil, and dark Stack header theming
	useThemeTS := mustReadExportedFile(t, shopOut, "src", "hooks", "useThemeTokens.ts")
	for _, needle := range []string{
		"onWhite >= 4.5",
		"computeGradientVeil",
		"gradientVeilAlpha",
		"surfaceInk",
	} {
		if !strings.Contains(useThemeTS, needle) {
			t.Fatalf("useThemeTokens.ts missing %q", needle)
		}
	}
	accentSurfaceTSX := mustReadExportedFile(t, shopOut, "src", "core", "components", "AccentSurface.tsx")
	if !strings.Contains(accentSurfaceTSX, "rgba(15, 23, 42, ") || !strings.Contains(accentSurfaceTSX, "tokens.gradientStart") {
		t.Fatal("AccentSurface.tsx must apply contrast-safe gradient stops and dark veil")
	}
	for _, needle := range []string{
		"headerStyle: { backgroundColor: tokens.bg }",
		"headerTintColor: tokens.text",
		"headerTitleStyle: { color: tokens.text",
	} {
		if !strings.Contains(rootLayout, needle) {
			t.Fatalf("_layout.tsx missing themed Stack header option %q", needle)
		}
	}

	// Verify offline sample product & post detail hydration
	if !strings.Contains(pdpTSX, "findSampleProduct(") {
		t.Fatal("product/[id].tsx must hydrate offline sample products via findSampleProduct()")
	}
	postTSX := mustReadExportedFile(t, shopOut, "src", "app", "post", "[id].tsx")
	if !strings.Contains(postTSX, "await hydrateOfflineArticles()") || !strings.Contains(postTSX, "resolveDeepLinkTargetAsync") || !strings.Contains(postTSX, "findSamplePost(") {
		t.Fatal("post/[id].tsx must await hydrateOfflineArticles, resolve slugs, and hydrate offline sample posts via findSamplePost()")
	}
	offlineReaderTS := mustReadExportedFile(t, shopOut, "src", "core", "storage", "offlineReader.ts")
	if !strings.Contains(offlineReaderTS, "hydrationPromise") {
		t.Fatal("offlineReader.ts must use a singleton hydrationPromise")
	}
	ordersTSX := mustReadExportedFile(t, shopOut, "src", "app", "account", "orders.tsx")
	if !strings.Contains(ordersTSX, "loadingMoreRef") {
		t.Fatal("account/orders.tsx must guard concurrent pagination via loadingMoreRef")
	}
	orderDetailTSX := mustReadExportedFile(t, shopOut, "src", "app", "account", "order", "[id].tsx")
	if !strings.Contains(orderDetailTSX, "item.variation_id > 0") || !strings.Contains(orderDetailTSX, "failedNames") || !strings.Contains(orderDetailTSX, "Alert.alert(") {
		t.Fatal("account/order/[id].tsx must isolate per-item reorder errors, guard variation meta, and confirm Cancel Order via Alert.alert()")
	}

	// Kit 3 checks: BiometricLockGate non-unmounting overlay + 30s grace, BarcodeScanner inline disclosure + openSettings,
	// Push Android channel + notification handler, AgeGate pre-hydration cover + Enter hidden on deny,
	// ConsentGate manual open on /legal, ATT mount trigger when GDPR is off.
	bioTSX := mustReadExportedFile(t, salonOut, "src", "core", "components", "BiometricLockGate.tsx")
	for _, needle := range []string{
		"StyleSheet.absoluteFill",
		"AppState.addEventListener",
		"30_000",
		"setUnlocked(false)",
	} {
		if !strings.Contains(bioTSX, needle) {
			t.Fatalf("BiometricLockGate.tsx missing %q", needle)
		}
	}
	scannerTSX := mustReadExportedFile(t, salonOut, "src", "core", "components", "BarcodeScannerModal.tsx")
	if !strings.Contains(scannerTSX, "<PermissionDisclosureModal") || !strings.Contains(scannerTSX, "inline") {
		t.Fatal("BarcodeScannerModal.tsx must render PermissionDisclosureModal with inline overlay (no nested Modal)")
	}
	if !strings.Contains(scannerTSX, "Linking.openSettings()") {
		t.Fatal("BarcodeScannerModal.tsx must offer Open Settings when camera permission is permanently denied")
	}
	disclosureTSX := mustReadExportedFile(t, salonOut, "src", "core", "compliance", "PermissionDisclosureModal.tsx")
	if !strings.Contains(disclosureTSX, "if (inline)") || !strings.Contains(disclosureTSX, "StyleSheet.absoluteFill") {
		t.Fatal("PermissionDisclosureModal.tsx must support inline overlay rendering without nested Modal")
	}
	pushTSX := mustReadExportedFile(t, salonOut, "src", "core", "utils", "push.tsx")
	for _, needle := range []string{
		"Notifications.setNotificationHandler(",
		"setNotificationChannelAsync(",
		"sleek_push_token_v1",
	} {
		if !strings.Contains(pushTSX, needle) {
			t.Fatalf("push.tsx missing %q", needle)
		}
	}
	ageGateTSX := mustReadExportedFile(t, salonOut, "src", "core", "compliance", "AgeGateModal.tsx")
	for _, needle := range []string{
		"onRequestClose={() => {}}",
		"if (!hydrated)",
		"StyleSheet.absoluteFill",
		"{denied ? (",
	} {
		if !strings.Contains(ageGateTSX, needle) {
			t.Fatalf("AgeGateModal.tsx missing %q", needle)
		}
	}
	consentGateTSX := mustReadExportedFile(t, salonOut, "src", "core", "compliance", "ConsentGate.tsx")
	if !strings.Contains(consentGateTSX, "!consentManualOpen") {
		t.Fatal("ConsentGate.tsx must allow manual reopening on /legal routes")
	}
	complianceCtxTSX := mustReadExportedFile(t, salonOut, "src", "core", "compliance", "ComplianceContext.tsx")
	if !strings.Contains(complianceCtxTSX, `!gdprEnabled && curAtt === "undetermined"`) || !strings.Contains(complianceCtxTSX, "consentManualOpen") {
		t.Fatal("ComplianceContext.tsx must trigger ATT on mount when GDPR is disabled and track consentManualOpen")
	}
	attGuardTS := mustReadExportedFile(t, salonOut, "src", "core", "compliance", "attGuard.ts")
	if !strings.Contains(attGuardTS, `"restricted"`) {
		t.Fatal("attGuard.ts must preserve restricted tracking status")
	}
	forceUpdateTSX := mustReadExportedFile(t, salonOut, "src", "core", "compliance", "ForceUpdateModal.tsx")
	if !strings.Contains(forceUpdateTSX, "onRequestClose={() => {}}") {
		t.Fatal("ForceUpdateModal.tsx must provide onRequestClose handler")
	}

	verifyExportedTypeScriptProjects(t, shopOut, drawerOut, salonOut)
}

func verifyExportedTypeScriptProjects(t *testing.T, exportDirs ...string) {
	t.Helper()
	nodeBin, err := exec.LookPath("node")
	if err != nil {
		t.Log("node not found in PATH; skipping TypeScript compiler check")
		return
	}
	tsLib, err := filepath.Abs(filepath.Join("..", "..", "cmd", "slpress2app-desktop", "frontend", "node_modules", "typescript", "lib", "typescript.js"))
	if err != nil {
		t.Fatalf("resolve typescript.js path: %v", err)
	}
	if _, err := os.Stat(tsLib); err != nil {
		t.Logf("typescript.js not installed at %s; skipping TypeScript compiler check", tsLib)
		return
	}

	scriptPath := filepath.Join(t.TempDir(), "verify_ts.cjs")
	const verifyJS = `
const fs = require("fs");
const path = require("path");
const ts = require(process.argv[2]);
const roots = process.argv.slice(3);

function walk(dir, out = []) {
  for (const entry of fs.readdirSync(dir, { withFileTypes: true })) {
    const full = path.join(dir, entry.name);
    if (entry.isDirectory()) {
      if (entry.name === "node_modules" || entry.name === ".expo") continue;
      walk(full, out);
    } else if (entry.name.endsWith(".ts") || entry.name.endsWith(".tsx")) {
      out.push(full);
    }
  }
  return out;
}

const ambientStubs = [
  'declare var require: (id: string) => any;',
  'declare var process: { env: Record<string, string | undefined> };',
  'declare namespace React {',
  '  export type ReactNode = any;',
  '  export type ReactElement = any;',
  '  export type FC<P = {}> = (props: P) => any;',
  '  export type ComponentProps<T> = any;',
  '  export type ComponentRef<T> = any;',
  '  export type ComponentType<P = any> = any;',
  '  export type Dispatch<A> = (value: A) => void;',
  '  export type SetStateAction<S> = S | ((prev: S) => S);',
  '  export interface Context<T> { Provider: any; Consumer: any; }',
  '  export interface RefObject<T> { current: T | null; }',
  '  export const createElement: any;',
  '  export const Fragment: any;',
  '}',
  'declare module "react" {',
  '  export type ReactNode = React.ReactNode;',
  '  export type ReactElement = React.ReactElement;',
  '  export type FC<P = {}> = React.FC<P>;',
  '  export type ComponentProps<T> = React.ComponentProps<T>;',
  '  export type Dispatch<A> = React.Dispatch<A>;',
  '  export type SetStateAction<S> = React.SetStateAction<S>;',
  '  export function createContext<T>(v: T): React.Context<T>;',
  '  export function useContext<T>(c: React.Context<T>): T;',
  '  export function useState<S>(init: S | (() => S)): [S, Dispatch<SetStateAction<S>>];',
  '  export function useState<S = undefined>(): [S | undefined, Dispatch<SetStateAction<S | undefined>>];',
  '  export function useEffect(fn: () => void | (() => void), deps?: readonly any[]): void;',
  '  export function useCallback<T extends (...args: any[]) => any>(cb: T, deps: readonly any[]): T;',
  '  export function useMemo<T>(fn: () => T, deps: readonly any[]): T;',
  '  export function useRef<T>(init: T): { current: T };',
  '  export function useRef<T>(init: T | null): { current: T | null };',
  '  export function useRef<T = undefined>(): { current: T | undefined };',
  '  export const Fragment: any;',
  '  export default React;',
  '}',
  'declare namespace JSX {',
  '  interface IntrinsicAttributes { key?: string | number | null; }',
  '  interface ElementChildrenAttribute { children: {}; }',
  '  interface IntrinsicElements { [k: string]: any; }',
  '}',
  'declare module "react-native" {',
  '  export const ActivityIndicator: any; export const Alert: { alert: (title: string, message?: string, buttons?: any[], options?: any) => void }; export const Animated: any; export const AppState: any; export const BackHandler: any;',
  '  export class FlatList<ItemT = any> { props: any; constructor(props: any); scrollToIndex(p: any): void; scrollToOffset(p: any): void; }',
  '  export const KeyboardAvoidingView: any; export const Linking: any; export const Modal: any; export const PanResponder: { create: (cfg: any) => { panHandlers: Record<string, any> } };',
  '  export const Platform: { OS: "ios" | "android" | "web"; select: <T>(o: Record<string, T>) => T };',
  '  export const Pressable: any; export const RefreshControl: any;',
  '  export class ScrollView { props: any; constructor(props: any); scrollTo(p: any): void; }',
  '  export const Share: any; export const Switch: any; export const Text: any; export const TextInput: any; export const View: any;',
  '  export const StyleSheet: { create: <T>(s: T) => T; absoluteFill: any; hairlineWidth: number };',
  '  export function useColorScheme(): "light" | "dark" | null | undefined;',
  '  export function useWindowDimensions(): { width: number; height: number; scale: number; fontScale: number };',
  '  export type ColorValue = string;',
  '  export type AppStateStatus = "active" | "background" | "inactive" | "unknown" | "extension";',
  '  export type NativeScrollEvent = any;',
  '  export type NativeSyntheticEvent<T> = { nativeEvent: T };',
  '  export type TextStyle = any; export type ViewStyle = any; export type StyleProp<T> = T | T[] | null | undefined | false;',
  '}',
  'declare module "expo-router" {',
  '  export const Stack: any; export const Tabs: any;',
  '  export function useRouter(): { push: (p: any) => void; replace: (p: any) => void; back: () => void; canGoBack: () => boolean };',
  '  export function useLocalSearchParams<T = Record<string, string>>(): T;',
  '  export function usePathname(): string;',
  '  export function useRootNavigationState(): { key?: string } | undefined;',
  '}',
  'declare module "expo-splash-screen" {',
  '  export function preventAutoHideAsync(): Promise<boolean>;',
  '  export function hideAsync(): Promise<boolean>;',
  '}',
  'declare module "expo-image" { export const Image: any; export type ImageSource = any; }',
  'declare module "expo-status-bar" { export const StatusBar: any; }',
  'declare module "expo-web-browser" { export function openBrowserAsync(u: string): Promise<any>; }',
  'declare module "expo-linking" {',
  '  export function createURL(p: string): string; export function parse(u: string): any;',
  '  export function getInitialURL(): Promise<string | null>;',
  '  export function addEventListener(e: string, cb: (ev: { url: string }) => void): { remove: () => void };',
  '}',
  'declare module "expo-secure-store" {',
  '  export function getItemAsync(k: string): Promise<string | null>;',
  '  export function setItemAsync(k: string, v: string): Promise<void>;',
  '  export function deleteItemAsync(k: string): Promise<void>;',
  '}',
  'declare module "expo-constants" { const c: any; export default c; }',
  'declare module "expo-linear-gradient" { export const LinearGradient: any; }',
  'declare module "expo-local-authentication" {',
  '  export function hasHardwareAsync(): Promise<boolean>;',
  '  export function isEnrolledAsync(): Promise<boolean>;',
  '  export function authenticateAsync(o?: any): Promise<{ success: boolean; error?: string }>;',
  '}',
  'declare module "expo-camera" {',
  '  export const CameraView: any;',
  '  export type BarcodeScanningResult = { data: string; type: string };',
  '  export function useCameraPermissions(): [{ granted: boolean; canAskAgain?: boolean } | null, () => Promise<any>];',
  '}',
  'declare module "expo-notifications" {',
  '  export function setNotificationHandler(h: any): void;',
  '  export function setNotificationChannelAsync(id: string, o: any): Promise<any>;',
  '  export function getPermissionsAsync(): Promise<{ status: string }>;',
  '  export function requestPermissionsAsync(): Promise<{ status: string }>;',
  '  export function getExpoPushTokenAsync(o?: any): Promise<{ data: string }>;',
  '  export const AndroidImportance: Record<string, number>;',
  '}',
  'declare module "expo-speech" { export function speak(t: string, o?: any): void; export function stop(): Promise<void>; }',
  'declare module "expo-audio" { export function useAudioPlayer(s: any): any; export function useAudioPlayerStatus(p: any): any; }',
  'declare module "expo-haptics" { export function impactAsync(s?: any): Promise<void>; export const ImpactFeedbackStyle: Record<string, any>; }',
  'declare module "expo-sharing" { export function isAvailableAsync(): Promise<boolean>; export function shareAsync(u: string, o?: any): Promise<void>; }',
  'declare module "expo-clipboard" { export function setStringAsync(text: string): Promise<boolean>; export function getStringAsync(): Promise<string>; }',
  'declare module "expo-tracking-transparency" {',
  '  export function getTrackingPermissionsAsync(): Promise<{ status: string }>;',
  '  export function requestTrackingPermissionsAsync(): Promise<{ status: string }>;',
  '}',
  'declare module "@expo/vector-icons/Feather" { const F: any; export default F; }',
  'declare module "@expo/vector-icons/Ionicons" { const I: any; export default I; }',
  'declare module "@react-native-async-storage/async-storage" {',
  '  const AS: { getItem(k: string): Promise<string | null>; setItem(k: string, v: string): Promise<void>; removeItem(k: string): Promise<void>; multiRemove(keys: string[]): Promise<void>; };',
  '  export default AS;',
  '}',
  'declare module "react-native-webview" {',
  '  export class WebView { props: any; constructor(props: any); goBack(): void; reload(): void; }',
  '  export type WebViewMessageEvent = { nativeEvent: { data: string; url?: string } };',
  '  export type WebViewNavigation = { url: string; canGoBack?: boolean };',
  '}',
  'declare module "react-native-safe-area-context" {',
  '  export const SafeAreaProvider: any; export const SafeAreaView: any;',
  '  export function useSafeAreaInsets(): { top: number; bottom: number; left: number; right: number };',
  '}',
  'declare module "@shopify/flash-list" { export const FlashList: any; }',
].join("\n");

let totalFiles = 0;
let errors = [];
for (const root of roots) {
  const files = walk(path.join(root, "src"));
  totalFiles += files.length;
  const stub = path.join(root, "__ambient_verify.d.ts");
  fs.writeFileSync(stub, ambientStubs, "utf8");
  const program = ts.createProgram([...files, stub], {
    strict: true,
    noImplicitAny: false,
    noEmit: true,
    jsx: ts.JsxEmit.React,
    module: ts.ModuleKind.ESNext,
    moduleResolution: ts.ModuleResolutionKind.Bundler,
    target: ts.ScriptTarget.ES2022,
    resolveJsonModule: true,
    esModuleInterop: true,
    skipLibCheck: true,
    allowSyntheticDefaultImports: true,
    lib: ["lib.es2022.d.ts", "lib.dom.d.ts"],
  });
  for (const d of ts.getPreEmitDiagnostics(program)) {
    if (d.file && d.file.fileName.endsWith("__ambient_verify.d.ts")) continue;
    const msg = ts.flattenDiagnosticMessageText(d.messageText, "\n");
    const loc = d.file
      ? path.basename(root) + "/" + path.relative(root, d.file.fileName).replace(/\\/g, "/") + ":" + (d.file.getLineAndCharacterOfPosition(d.start).line + 1)
      : "<global>";
    errors.push("TS" + d.code + " " + loc + ": " + msg);
  }
  try { fs.unlinkSync(stub); } catch {}
}
console.log("VERIFIED_TS_FILES=" + totalFiles + " ERRORS=" + errors.length);
if (errors.length > 0) {
  for (const e of errors) console.error(e);
  process.exit(1);
}
`
	if err := os.WriteFile(scriptPath, []byte(verifyJS), 0o600); err != nil {
		t.Fatalf("write verify_ts.cjs: %v", err)
	}
	args := append([]string{scriptPath, tsLib}, exportDirs...)
	cmd := exec.Command(nodeBin, args...)
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("TypeScript strict verification failed:\n%s", string(out))
	}
	t.Log(strings.TrimSpace(string(out)))
}

func TestNewBlocksAndSelectiveExportZeroBloat(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	// 1. Validate SupportChatURL security guard (blocks javascript: and data:, accepts https://)
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "new-blocks-demo",
		Name:       "New Blocks Demo",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	proj.Publish.SupportChatURL = "javascript:alert(1)"
	if err := ValidateProject(&proj); err == nil {
		t.Fatal("ValidateProject must reject javascript: in SupportChatURL")
	}
	proj.Publish.SupportChatURL = "data:text/html,<script>alert(1)</script>"
	if err := ValidateProject(&proj); err == nil {
		t.Fatal("ValidateProject must reject data: in SupportChatURL")
	}
	proj.Publish.SupportChatURL = "https://tawk.to/chat/demo-store"
	if err := ValidateProject(&proj); err != nil {
		t.Fatalf("ValidateProject should accept valid https SupportChatURL: %v", err)
	}

	// 2. Add all 6 new blocks + enable filter sheet and size guide props
	newTypes := []string{
		"category_grid",
		"image_gallery",
		"menu_list",
		"newsletter_card",
		"order_status_card",
		"before_after",
	}
	for _, bt := range newTypes {
		proj.Screens[0].Blocks = append(proj.Screens[0].Blocks, DefaultBlockForType("blk-"+bt, bt, ""))
	}
	for si := range proj.Screens {
		for bi := range proj.Screens[si].Blocks {
			switch proj.Screens[si].Blocks[bi].Type {
			case "product_grid":
				if proj.Screens[si].Blocks[bi].Props == nil {
					proj.Screens[si].Blocks[bi].Props = map[string]any{}
				}
				proj.Screens[si].Blocks[bi].Props["show_filter_sheet"] = true
			case "product_detail":
				if proj.Screens[si].Blocks[bi].Props == nil {
					proj.Screens[si].Blocks[bi].Props = map[string]any{}
				}
				proj.Screens[si].Blocks[bi].Props["show_size_guide"] = true
				proj.Screens[si].Blocks[bi].Props["size_guide_slug"] = "size-guide"
			}
		}
	}
	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save: %v", err)
	}

	outDir := filepath.Join(tmp, "out-new-blocks")
	res, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "new-blocks-demo", OutputDir: outDir})
	if err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}

	// 3. Zero new native npm dependencies added (no reanimated/gesture-handler/maps/video)
	for _, d := range res.Manifest.Dependencies {
		switch d.Name {
		case "react-native-reanimated", "react-native-gesture-handler", "react-native-maps", "expo-video":
			t.Fatalf("unexpected heavy native dependency %q in manifest", d.Name)
		}
	}

	// 4. Verify exported runtime files include all 6 new blocks & new capabilities
	br := mustReadExportedFile(t, outDir, "src", "components", "BlockRenderer.tsx")
	for _, needle := range []string{
		"CategoryGridBlock",
		"ImageGalleryBlock",
		"MenuListBlock",
		"NewsletterCardBlock",
		"OrderStatusCardBlock",
		"BeforeAfterBlock",
		"PanResponder",
		"Filter Products",
		"fetchStoreCollectionData",
		"loyalty_points",
	} {
		if !strings.Contains(br, needle) {
			t.Fatalf("BlockRenderer.tsx missing %q", needle)
		}
	}

	pdp := mustReadExportedFile(t, outDir, "src", "app", "product", "[id].tsx")
	for _, needle := range []string{
		"show_size_guide",
		"size_guide_slug",
		"Size Guide",
		"Notify Me When Back in Stock",
		"Back in Stock Request",
	} {
		if !strings.Contains(pdp, needle) {
			t.Fatalf("product/[id].tsx missing %q", needle)
		}
	}

	wish := mustReadExportedFile(t, outDir, "src", "app", "account", "wishlist.tsx")
	if !strings.Contains(wish, "Share Wishlist") || !strings.Contains(wish, "shareContent") {
		t.Fatal("wishlist.tsx missing Share Wishlist integration")
	}

	fab := mustReadExportedFile(t, outDir, "src", "core", "components", "SupportFab.tsx")
	if !strings.Contains(fab, "Live Chat") || !strings.Contains(fab, "openBrowserAsync") {
		t.Fatal("SupportFab.tsx missing Live Chat WebBrowser integration")
	}

	appSchema := mustReadExportedFile(t, outDir, "src", "config", "app-schema.json")
	if !strings.Contains(appSchema, "https://tawk.to/chat/demo-store") {
		t.Fatal("app-schema.json missing sanitized support_chat_url")
	}

	// 5. Verify blank non-commerce kit without new blocks emits zero unused commerce/native packages
	blankProj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "blank-clean",
		Name:       "Blank Clean",
		StarterKit: "blank-canvas",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create(blank): %v", err)
	}
	blankManifest := ComputeExportManifest(blankProj)
	for _, d := range blankManifest.Dependencies {
		if d.Name == "react-native-webview" || d.Name == "expo-clipboard" || d.Name == "react-native-reanimated" {
			t.Fatalf("blank-canvas must not bundle unused dependency %q", d.Name)
		}
	}
}
