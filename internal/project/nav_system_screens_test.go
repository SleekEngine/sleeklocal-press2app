package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestNavigationAndSystemScreensExport(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	mgr.SetTemplatesDir(filepath.Join(tmp, "templates"))

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "craft-nav-shop",
		Name:       "Craft Nav Shop",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Configure center_action tab bar, slide-out drawer, and all 5 System Screens.
	proj.Theme.TabBarStyle = "center_action"
	proj.Theme.DrawerEnabled = true
	proj.Theme.DrawerShowThemeToggle = boolPtr(true)
	proj.Theme.DrawerItems = []DrawerNavItem{
		{ID: "d-home", Label: "Storefront", Icon: "home", Target: "home", Section: "main"},
		{ID: "d-orders", Label: "Track Orders", Icon: "package", Target: "/account/orders", Section: "main"},
		{ID: "d-privacy", Label: "Privacy Policy", Icon: "shield", Target: "legal:privacy", Section: "legal"},
	}
	proj.Publish.SplashBG = "#0F172A"
	proj.SystemScreens = &SystemScreensConfig{
		Splash: SplashScreenConfig{
			BgStyle:        "gradient",
			BgHex:          "#0F172A",
			GradientEndHex: "#2563EB",
			LogoMode:       "monogram",
			Tagline:        "Freshly roasted, delivered fast",
			Variant:        "dark",
			Loader:         "dots",
		},
		Welcome: WelcomeSlidesConfig{
			Enabled:   true,
			SkipLabel: "Skip Intro",
			CtaLabel:  "Start Browsing",
			Slides: []WelcomeSlide{
				{ID: "w1", Icon: "sparkles", Title: "Crafted Native Speed", Subtitle: "Zero lag browsing."},
				{ID: "w2", Icon: "shopping-bag", Title: "Instant Reorder", Subtitle: "Cart stays synced."},
			},
		},
		Auth: AuthScreenConfig{
			HeaderStyle:      "centered",
			ShowLogo:         boolPtr(true),
			Headline:         "Sign in to Craft Shop",
			Subtitle:         "Access saved items and faster checkout.",
			RegisterHeadline: "Join Craft Shop",
			RegisterSubtitle: "Create your account in seconds.",
			AllowGuestBrowse: boolPtr(true),
		},
		EmptyStates: EmptyStatesConfig{
			IllustrationStyle: "outlined",
			Cart:              EmptyStateCopy{Headline: "Bag is empty", Message: "Pick your favorites first.", CtaLabel: "Shop Now"},
			Search:            EmptyStateCopy{Headline: "No hits", Message: "Try another word.", CtaLabel: "Reset"},
			Orders:            EmptyStateCopy{Headline: "No past orders", Message: "Your orders appear here.", CtaLabel: "Browse"},
			Wishlist:          EmptyStateCopy{Headline: "No saved items", Message: "Tap Save on products.", CtaLabel: "Discover"},
		},
		OfflineNotFound: OfflineNotFoundConfig{
			OfflineHeadline:   "No Connection",
			OfflineMessage:    "Showing cached items until you reconnect.",
			OfflineRetryLabel: "Reconnect",
			NotFoundHeadline:  "Lost in the aisles",
			NotFoundMessage:   "That link could not be found.",
			NotFoundCtaLabel:  "Return Home",
		},
	}

	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// 1. Verify persistence round-trip via Load.
	reloaded, err := mgr.Load(proj.Slug)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if NormalizeThemeConfig(reloaded.Theme).TabBarStyle != "center_action" {
		t.Fatalf("expected center_action tab bar style, got %q", reloaded.Theme.TabBarStyle)
	}
	if !reloaded.Theme.DrawerEnabled || len(reloaded.Theme.DrawerItems) != 3 {
		t.Fatalf("expected drawer enabled with 3 items, got enabled=%v count=%d", reloaded.Theme.DrawerEnabled, len(reloaded.Theme.DrawerItems))
	}
	if reloaded.SystemScreens == nil || !reloaded.SystemScreens.Welcome.Enabled || reloaded.SystemScreens.Splash.Tagline != "Freshly roasted, delivered fast" {
		t.Fatalf("system_screens did not round-trip cleanly: %+v", reloaded.SystemScreens)
	}

	// 2. Verify "welcome" is reserved so user pages cannot collide with src/app/welcome.tsx.
	if !IsReservedScreenID("welcome") {
		t.Fatalf("expected IsReservedScreenID(\"welcome\") == true")
	}

	// 3. Export Expo SDK 58 project and verify every navigation and system-screen output file and parity detail.
	expDir := filepath.Join(tmp, "exports", "nav-system-out")
	res, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:       proj.Slug,
		OutputDir:  expDir,
		IncludeCI:  false,
		IncludeEAS: false,
	})
	if err != nil {
		t.Fatalf("ExportExpoProject failed: %v", err)
	}

	// Gradient splash must pull in expo-linear-gradient even when theme.color_style is solid!
	hasLinearGrad := false
	for _, dep := range res.Manifest.Dependencies {
		if dep.Name == "expo-linear-gradient" {
			hasLinearGrad = true
			break
		}
	}
	if !hasLinearGrad {
		t.Fatalf("expected expo-linear-gradient in manifest when splash bg_style == gradient")
	}

	readExported := func(rel string) string {
		t.Helper()
		b, rErr := os.ReadFile(filepath.Join(expDir, filepath.FromSlash(rel)))
		if rErr != nil {
			t.Fatalf("expected exported file %s: %v", rel, rErr)
		}
		return string(b)
	}

	// Verify app.json splash config
	appJSONRaw := readExported("app.json")
	if !strings.Contains(appJSONRaw, `"expo-splash-screen"`) || !strings.Contains(appJSONRaw, `"#0F172A"`) {
		t.Fatalf("app.json missing synced expo-splash-screen backgroundColor")
	}

	// Verify src/config/app-schema.json carries normalized system_screens & drawer config
	schemaRaw := readExported("src/config/app-schema.json")
	var pubCfg PublicAppConfig
	if err := json.Unmarshal([]byte(schemaRaw), &pubCfg); err != nil {
		t.Fatalf("invalid app-schema.json: %v", err)
	}
	if pubCfg.Theme.TabBarStyle != "center_action" || !pubCfg.Theme.DrawerEnabled {
		t.Fatalf("app-schema.json missing center_action / drawer_enabled: %+v", pubCfg.Theme)
	}
	if pubCfg.SystemScreens.Splash.Loader != "dots" || !pubCfg.SystemScreens.Welcome.Enabled || pubCfg.SystemScreens.OfflineNotFound.NotFoundHeadline != "Lost in the aisles" {
		t.Fatalf("app-schema.json missing expected system_screens config: %+v", pubCfg.SystemScreens)
	}

	// Verify center_action tab bar in tokens.ts & (tabs)/_layout.tsx
	tokensTS := readExported("src/theme/tokens.ts")
	if !strings.Contains(tokensTS, `tabBarStyle: "center_action"`) {
		t.Fatalf("tokens.ts missing tabBarStyle center_action")
	}
	tabsLayout := readExported("src/app/(tabs)/_layout.tsx")
	if !strings.Contains(tabsLayout, `tokens.tabBarStyle === "center_action"`) || !strings.Contains(tabsLayout, "marginTop: -22") {
		t.Fatalf("(tabs)/_layout.tsx missing center_action elevated tab pill")
	}

	// Verify AppDrawer.tsx, hamburger trigger in BlockRenderer.tsx, and DrawerProvider in _layout.tsx
	drawerTSX := readExported("src/core/components/AppDrawer.tsx")
	for _, needle := range []string{"export function DrawerProvider", "setThemeOverride", "Legal &amp; Policies", "WebBrowser.openBrowserAsync", "Linking.openURL", "javascript:"} {
		if !strings.Contains(drawerTSX, needle) {
			t.Fatalf("AppDrawer.tsx missing %q", needle)
		}
	}
	splashTSX := readExported("src/core/components/SplashTransitionOverlay.tsx")
	if !strings.Contains(splashTSX, "show_logo") || !strings.Contains(splashTSX, "assets/splash-icon.png") {
		t.Fatalf("SplashTransitionOverlay.tsx missing show_logo toggle or splash-icon.png asset")
	}
	blockRenderer := readExported("src/components/BlockRenderer.tsx")
	if !strings.Contains(blockRenderer, "useAppDrawer") || !strings.Contains(blockRenderer, `name="menu"`) || !strings.Contains(blockRenderer, "EmptyStateCard") {
		t.Fatalf("BlockRenderer.tsx missing drawer hamburger or EmptyStateCard wiring")
	}

	// Verify _layout.tsx wires expo-splash-screen, SplashTransitionOverlay, DrawerProvider, welcome redirect, and non-blocking bootstrap
	rootLayout := readExported("src/app/_layout.tsx")
	for _, needle := range []string{"SplashScreen.preventAutoHideAsync", "SplashTransitionOverlay", "DrawerProvider", "WELCOME_SEEN_KEY", `name="welcome"`, "void runBootstrap();"} {
		if !strings.Contains(rootLayout, needle) {
			t.Fatalf("src/app/_layout.tsx missing %q", needle)
		}
	}
	if strings.Contains(rootLayout, "await runBootstrap();") {
		t.Fatalf("src/app/_layout.tsx must not block cold-start splash on network runBootstrap()")
	}

	// Verify welcome.tsx & +not-found.tsx & EmptyStateCard.tsx & OfflineBanner.tsx & login/register
	welcomeTSX := readExported("src/app/welcome.tsx")
	for _, needle := range []string{"WELCOME_SEEN_KEY", "AsyncStorage.setItem", "pagingEnabled", "getItemLayout", "onScrollToIndexFailed"} {
		if !strings.Contains(welcomeTSX, needle) {
			t.Fatalf("src/app/welcome.tsx missing %q", needle)
		}
	}
	notFoundTSX := readExported("src/app/+not-found.tsx")
	if !strings.Contains(notFoundTSX, "not_found_headline") || !strings.Contains(notFoundTSX, `router.replace("/(tabs)/"`) {
		t.Fatalf("src/app/+not-found.tsx missing branded 404 UI")
	}
	offlineTSX := readExported("src/core/compliance/OfflineBanner.tsx")
	if !strings.Contains(offlineTSX, "offline_retry_label") || !strings.Contains(offlineTSX, "onRetry") {
		t.Fatalf("OfflineBanner.tsx missing customizable copy / retry handler")
	}
	loginTSX := readExported("src/app/account/login.tsx")
	registerTSX := readExported("src/app/account/register.tsx")
	if !strings.Contains(loginTSX, "Continue as Guest") || !strings.Contains(registerTSX, "allow_guest_browse") {
		t.Fatalf("account/login.tsx or register.tsx missing guest-browse / auth styling wiring")
	}
	ordersTSX := readExported("src/app/account/orders.tsx")
	wishlistTSX := readExported("src/app/account/wishlist.tsx")
	if !strings.Contains(ordersTSX, "EmptyStateCard") || !strings.Contains(wishlistTSX, "EmptyStateCard") {
		t.Fatalf("orders.tsx or wishlist.tsx missing EmptyStateCard wiring")
	}

	// 4. Verify custom template save/scrub & import validation strip dangerous/private URLs in system screen fields.
	reloaded.Source.WPURL = "https://private-client.example.org"
	reloaded.SystemScreens.Welcome.Slides[0].ImageURL = "https://private-client.example.org/wp-content/uploads/secret.jpg"
	tpl := ScrubProjectForTemplate(reloaded, "nav-craft-tpl", "Craft Nav Kit", "Test kit", "Commerce")
	if tpl.Theme.TabBarStyle != "center_action" || !tpl.Theme.DrawerEnabled {
		t.Fatalf("custom template lost navigation config: %+v", tpl.Theme)
	}
	if tpl.SystemScreens == nil || tpl.SystemScreens.Welcome.Slides[0].ImageURL != "" {
		t.Fatalf("custom template did not scrub private welcome slide image URL: %+v", tpl.SystemScreens)
	}
	tpl.Theme.DrawerItems = append(tpl.Theme.DrawerItems, DrawerNavItem{ID: "bad", Label: "XSS", Target: "javascript:alert(1)"})
	tpl.SystemScreens.Welcome.Slides[0].ImageURL = "data:text/html,<script>alert(1)</script>"
	if err := validateAndScrubTemplate(&tpl); err != nil {
		t.Fatalf("validateAndScrubTemplate: %v", err)
	}
	if tpl.Theme.DrawerItems[len(tpl.Theme.DrawerItems)-1].Target != "" {
		t.Fatalf("expected javascript: drawer target stripped on import, got %q", tpl.Theme.DrawerItems[len(tpl.Theme.DrawerItems)-1].Target)
	}
	if tpl.SystemScreens.Welcome.Slides[0].ImageURL != "" {
		t.Fatalf("expected data: welcome slide image stripped on import, got %q", tpl.SystemScreens.Welcome.Slides[0].ImageURL)
	}
}

func TestFlexibleNavigationMenuAndDrawerExport(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	mgr.SetTemplatesDir(filepath.Join(tmp, "templates"))

	// 1. Legacy drawer_enabled syncs cleanly with navigation_mode
	legacyTheme := NormalizeThemeConfig(ThemeConfig{DrawerEnabled: true})
	if legacyTheme.NavigationMode != "tabs_drawer" || !legacyTheme.DrawerEnabled {
		t.Fatalf("expected legacy drawer_enabled -> tabs_drawer, got %+v", legacyTheme)
	}
	drawerOnly := NormalizeThemeConfig(ThemeConfig{NavigationMode: "drawer_only"})
	if drawerOnly.NavigationMode != "drawer_only" || !drawerOnly.DrawerEnabled {
		t.Fatalf("expected drawer_only to enable drawer, got %+v", drawerOnly)
	}
	tabsOnly := NormalizeThemeConfig(ThemeConfig{NavigationMode: "tabs", DrawerEnabled: false})
	if tabsOnly.NavigationMode != "tabs" || tabsOnly.DrawerEnabled {
		t.Fatalf("expected tabs mode to keep drawer disabled, got %+v", tabsOnly)
	}
	legacyPromote := NormalizeThemeConfig(ThemeConfig{NavigationMode: "tabs", DrawerEnabled: true})
	if legacyPromote.NavigationMode != "tabs_drawer" || !legacyPromote.DrawerEnabled {
		t.Fatalf("expected legacy drawer_enabled=true on tabs mode to promote to tabs_drawer, got %+v", legacyPromote)
	}

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "flex-nav-app",
		Name:       "Flex Nav App",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Reject dangerous URL schemes on bottom tab actions
	badProj := proj
	badProj.BottomTabs = append([]BottomTab{}, proj.BottomTabs...)
	badProj.BottomTabs = append(badProj.BottomTabs, BottomTab{
		ScreenID:     "home",
		Label:        "Bad",
		Icon:         "globe",
		ActionType:   "open_url",
		ActionTarget: "javascript:alert(1)",
	})
	if err := mgr.Save(badProj); err == nil {
		t.Fatalf("expected ValidateProject to reject javascript: action_target on bottom tab")
	}

	// Configure upgraded menu & drawer options
	proj.Theme.NavigationMode = "tabs_drawer"
	proj.Theme.TabBarStyle = "active_pill"
	proj.Theme.TabBarSurface = "dark"
	proj.Theme.TabBarLabels = "active_only"
	proj.Theme.DrawerHeaderStyle = "profile"
	proj.Theme.DrawerSide = "right"
	proj.Theme.DrawerShowCategories = true
	proj.BottomTabs = append(proj.BottomTabs[:3],
		BottomTab{ScreenID: "home", Label: "Call", Icon: "phone", ActionType: "open_url", ActionTarget: "tel:+15550199"},
		BottomTab{ScreenID: "home", Label: "Menu", Icon: "menu", ActionType: "open_drawer"},
	)

	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	expDir := filepath.Join(tmp, "exports", "flex-nav-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      proj.Slug,
		OutputDir: expDir,
	}); err != nil {
		t.Fatalf("ExportExpoProject failed: %v", err)
	}

	readFile := func(rel string) string {
		t.Helper()
		b, rErr := os.ReadFile(filepath.Join(expDir, filepath.FromSlash(rel)))
		if rErr != nil {
			t.Fatalf("missing exported %s: %v", rel, rErr)
		}
		return string(b)
	}

	tokensTS := readFile("src/theme/tokens.ts")
	for _, needle := range []string{
		`navigationMode: "tabs_drawer"`,
		`tabBarStyle: "active_pill"`,
		`tabBarSurface: "dark"`,
		`tabBarLabels: "active_only"`,
		`drawerHeaderStyle: "profile"`,
		`drawerSide: "right"`,
		`drawerShowCategories: true`,
	} {
		if !strings.Contains(tokensTS, needle) {
			t.Fatalf("tokens.ts missing %q", needle)
		}
	}

	tabsLayout := readFile("src/app/(tabs)/_layout.tsx")
	for _, needle := range []string{
		`styleMode === "active_pill"`,
		`styleMode === "dot"`,
		`tokens.navigationMode === "drawer_only"`,
		`tokens.tabBarSurface === "dark"`,
		`tokens.tabBarSurface === "brand"`,
		`tokens.tabBarLabels === "active_only"`,
		`openDrawer();`,
		`openSafeTabUrl("tel:+15550199")`,
		`name="nav-action-4"`,
		`name="nav-action-5"`,
	} {
		if !strings.Contains(tabsLayout, needle) {
			t.Fatalf("(tabs)/_layout.tsx missing %q", needle)
		}
	}

	// Verify virtual action tab route stubs exist on disk for Expo Router
	_ = readFile("src/app/(tabs)/nav-action-4.tsx")
	_ = readFile("src/app/(tabs)/nav-action-5.tsx")

	drawerTSX := readFile("src/core/components/AppDrawer.tsx")
	for _, needle := range []string{
		`tokens.drawerSide === "right"`,
		`row-reverse`,
		`tokens.drawerHeaderStyle === "profile"`,
		`Sign In / Create Account`,
		`tokens.drawerShowCategories`,
		`fetchStoreCategories`,
	} {
		if !strings.Contains(drawerTSX, needle) {
			t.Fatalf("AppDrawer.tsx missing %q", needle)
		}
	}

	// Verify template scrubbing clears private URLs in BottomTab.ActionTarget
	proj.Source.WPURL = "https://private-store.example.com"
	proj.BottomTabs[3].ActionTarget = "https://private-store.example.com/secret-link"
	tpl := ScrubProjectForTemplate(proj, "flex-nav-tpl", "Flex Nav Kit", "Desc", "Commerce")
	if strings.Contains(tpl.BottomTabs[3].ActionTarget, "private-store.example.com") {
		t.Fatalf("expected private host scrubbed from tab action_target, got %q", tpl.BottomTabs[3].ActionTarget)
	}

	// Verify exported .claude/settings.json denies both singular `app` and plural `apps` lock/delete CLI commands
	claudeSettings := readFile(".claude/settings.json")
	for _, needle := range []string{
		`Bash(*slpress2app* apps lock*)`,
		`Bash(*slpress2app* apps delete*)`,
		`Bash(*slpress2app.exe* apps delete*)`,
	} {
		if !strings.Contains(claudeSettings, needle) {
			t.Fatalf(".claude/settings.json missing deny rule %q", needle)
		}
	}
	agentsMD := readFile("AGENTS.md")
	for _, needle := range []string{"39 native blocks", "AppDrawer.tsx", "nav-action-*.tsx", "header_style", "hero_style"} {
		if !strings.Contains(agentsMD, needle) {
			t.Fatalf("AGENTS.md missing %q", needle)
		}
	}
}

func TestManagerAgentPresetTabsAndSystemScreensUpdates(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "agent-ops-demo",
		Name:       "Agent Ops Demo",
		StarterKit: "boutique-fashion", // starts in tabs_drawer
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// 1. UpdateTheme with drawer_enabled=false must demote boutique-fashion from tabs_drawer -> tabs
	drawerOff := false
	showCats := true
	updated, err := mgr.UpdateTheme(ipc.ThemeUpdateParams{
		Slug:          proj.Slug,
		TabBarStyle:   "floating_pill",
		TabBarSurface: "brand",
		TabBarLabels:  "icons_only",
		DrawerEnabled: &drawerOff,
		FromAgent:     true,
	})
	if err != nil {
		t.Fatalf("UpdateTheme: %v", err)
	}
	if updated.Theme.DrawerEnabled || updated.Theme.NavigationMode != "tabs" || updated.Theme.TabBarStyle != "floating_pill" || updated.Theme.TabBarSurface != "brand" || updated.Theme.TabBarLabels != "icons_only" {
		t.Fatalf("unexpected theme after UpdateTheme: %+v", updated.Theme)
	}
	updated, err = mgr.UpdateTheme(ipc.ThemeUpdateParams{
		Slug:                 proj.Slug,
		NavigationMode:       "tabs_drawer",
		DrawerHeaderStyle:    "profile",
		DrawerSide:           "right",
		DrawerShowCategories: &showCats,
		FromAgent:            true,
	})
	if err != nil {
		t.Fatalf("UpdateTheme(drawer): %v", err)
	}
	if !updated.Theme.DrawerEnabled || updated.Theme.DrawerSide != "right" || updated.Theme.DrawerHeaderStyle != "profile" || !updated.Theme.DrawerShowCategories {
		t.Fatalf("unexpected drawer theme: %+v", updated.Theme)
	}

	// 2. ApplySectionPreset adds preset blocks with auto-snapshot
	beforeBlocks := len(updated.Screens[0].Blocks)
	withPreset, err := mgr.ApplySectionPreset(ipc.PresetApplyParams{
		Slug:      proj.Slug,
		ScreenID:  "home",
		PresetID:  "testimonials-strip",
		FromAgent: true,
	})
	if err != nil {
		t.Fatalf("ApplySectionPreset: %v", err)
	}
	if len(withPreset.Screens[0].Blocks) <= beforeBlocks {
		t.Fatalf("expected preset to append blocks, before=%d after=%d", beforeBlocks, len(withPreset.Screens[0].Blocks))
	}

	// 3. UpdateBottomTabs persists action tabs & rejects ck_/cs_ secrets
	withTabs, err := mgr.UpdateBottomTabs(ipc.TabsUpdateParams{
		Slug:       proj.Slug,
		BottomTabs: json.RawMessage(`[{"screen_id":"home","label":"Home","icon":"home"},{"screen_id":"nav_menu","label":"Menu","icon":"menu","action_type":"open_drawer"}]`),
		FromAgent:  true,
	})
	if err != nil {
		t.Fatalf("UpdateBottomTabs: %v", err)
	}
	if len(withTabs.BottomTabs) != 2 || withTabs.BottomTabs[1].ActionType != "open_drawer" {
		t.Fatalf("unexpected bottom tabs: %+v", withTabs.BottomTabs)
	}
	if _, err := mgr.UpdateBottomTabs(ipc.TabsUpdateParams{
		Slug:       proj.Slug,
		BottomTabs: json.RawMessage(`[{"screen_id":"home","label":"Home","icon":"home","action_type":"open_url","action_target":"https://x.com?k=ck_0123456789abcdef0123456789abcdef01234567"}]`),
		FromAgent:  true,
	}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeSecretRejected {
		t.Fatalf("expected SECRET_REJECTED on tab secret, got %v", err)
	}

	// 4. UpdateSystemScreens partial merge updates legal privacy + splash while preserving other defaults
	withSys, err := mgr.UpdateSystemScreens(ipc.SystemScreensUpdateParams{
		Slug:          proj.Slug,
		SystemScreens: json.RawMessage(`{"splash":{"bg_hex":"#111827","loader":"dots"},"legal":{"privacy":{"mode":"wp_sync","wp_slug":"privacy-policy","public_url":"https://shop.example.com/privacy-policy"}}}`),
		FromAgent:     true,
	})
	if err != nil {
		t.Fatalf("UpdateSystemScreens: %v", err)
	}
	if withSys.SystemScreens == nil || withSys.SystemScreens.Splash.BgHex != "#111827" || withSys.Publish.SplashBG != "#111827" || withSys.SystemScreens.Legal.Privacy.WPSlug != "privacy-policy" {
		t.Fatalf("unexpected system screens after merge: %+v", withSys.SystemScreens)
	}

	// 5. Locked app blocks all 3 new agent ops!
	if _, err := mgr.SetAppLock(proj.Slug, true); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ApplySectionPreset(ipc.PresetApplyParams{Slug: proj.Slug, ScreenID: "home", PresetID: "testimonials-strip", FromAgent: true}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED on locked preset_apply, got %v", err)
	}
	if _, err := mgr.UpdateBottomTabs(ipc.TabsUpdateParams{Slug: proj.Slug, BottomTabs: json.RawMessage(`[{"screen_id":"home","label":"Home","icon":"home"}]`), FromAgent: true}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED on locked tabs_update, got %v", err)
	}
	if _, err := mgr.UpdateSystemScreens(ipc.SystemScreensUpdateParams{Slug: proj.Slug, SystemScreens: json.RawMessage(`{"splash":{"loader":"spinner"}}`), FromAgent: true}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED on locked system_screens_update, got %v", err)
	}
}

func TestLiveListingsLoyaltyPaginationAndDrawerStylesExport(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	// 1. NormalizeThemeConfig handles all 3 DrawerStyle values and safely defaults unknown ones
	for _, tc := range []struct {
		in   string
		want string
	}{
		{"", "slide_over"},
		{"slide_over", "slide_over"},
		{"floating_card", "floating_card"},
		{"scale_reveal", "scale_reveal"},
		{"invalid_drawer", "slide_over"},
	} {
		got := NormalizeThemeConfig(ThemeConfig{DrawerStyle: tc.in}).DrawerStyle
		if got != tc.want {
			t.Fatalf("NormalizeThemeConfig(%q).DrawerStyle = %q, want %q", tc.in, got, tc.want)
		}
	}

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "live-sync-test",
		Name:       "Live Sync Test",
		StarterKit: "directory-listings",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	// Update theme via Manager UpdateTheme RPC with scale_reveal drawer style
	updated, err := mgr.UpdateTheme(ipc.ThemeUpdateParams{
		Slug:           proj.Slug,
		NavigationMode: "tabs_drawer",
		DrawerStyle:    "scale_reveal",
		DrawerSide:     "left",
	})
	if err != nil {
		t.Fatalf("UpdateTheme scale_reveal failed: %v", err)
	}
	if updated.Theme.DrawerStyle != "scale_reveal" {
		t.Fatalf("expected DrawerStyle=scale_reveal, got %q", updated.Theme.DrawerStyle)
	}

	// Configure numbered pagination on product_grid/posts_feed, live CPT listing_cards, and live order-synced loyalty_card
	updated.Screens[0].Blocks = append(updated.Screens[0].Blocks,
		Block{
			ID:          "blk-live-listings",
			Type:        "listing_cards",
			Title:       "Live Properties",
			DataBinding: "wp:cpt",
			StylePreset: "minimal",
			Visible:     true,
			Props:       map[string]any{"cpt_slug": "properties", "limit": 8, "layout": "stack"},
		},
		Block{
			ID:          "blk-live-loyalty",
			Type:        "loyalty_card",
			Title:       "VIP Stamps",
			DataBinding: "woo:orders",
			StylePreset: "minimal",
			Visible:     true,
			Props:       map[string]any{"sync_orders": true, "stamps_total": 6, "code": "VIPFREE"},
		},
		Block{
			ID:          "blk-numbered-posts",
			Type:        "posts_feed",
			Title:       "Latest Updates",
			DataBinding: "wp:latest_posts",
			StylePreset: "minimal",
			Visible:     true,
			Props:       map[string]any{"pagination_style": "numbered", "per_page": 6},
		},
	)
	if err := mgr.Save(updated); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	expDir := filepath.Join(tmp, "exports", "live-sync-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:       updated.Slug,
		OutputDir:  expDir,
		IncludeCI:  false,
		IncludeEAS: false,
	}); err != nil {
		t.Fatalf("ExportExpoProject failed: %v", err)
	}

	tokensBytes, err := os.ReadFile(filepath.Join(expDir, "src", "theme", "tokens.ts"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(tokensBytes), `drawerStyle: "scale_reveal"`) {
		t.Fatalf("expected drawerStyle: \"scale_reveal\" in tokens.ts")
	}

	drawerBytes, err := os.ReadFile(filepath.Join(expDir, "src", "core", "components", "AppDrawer.tsx"))
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{`isFloatingCard`, `isScaleReveal`, `BackHandler`, `contentTranslateX`, `contentScale`} {
		if !strings.Contains(string(drawerBytes), needle) {
			t.Fatalf("AppDrawer.tsx missing %q", needle)
		}
	}

	apiBytes, err := os.ReadFile(filepath.Join(expDir, "src", "core", "api", "storeApi.ts"))
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{`completed_orders_count?: number`, `export async function fetchWordPressCPTPage(`, `SAFE_CPT_SLUG_RE`} {
		if !strings.Contains(string(apiBytes), needle) {
			t.Fatalf("storeApi.ts missing %q", needle)
		}
	}

	rendererBytes, err := os.ReadFile(filepath.Join(expDir, "src", "components", "BlockRenderer.tsx"))
	if err != nil {
		t.Fatal(err)
	}
	for _, needle := range []string{
		`fetchWordPressCPTPage`,
		`completed_orders_count`,
		`renderPaginationFooter`,
		`paginationStyle === "load_more"`,
		`Page {page} of {totalPages}`,
		`Sign in to track your live order stamps`,
	} {
		if !strings.Contains(string(rendererBytes), needle) {
			t.Fatalf("BlockRenderer.tsx missing %q", needle)
		}
	}
}
