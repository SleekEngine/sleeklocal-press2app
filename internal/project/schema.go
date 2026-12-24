package project

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/wpbridge"
)

// SchemaVersion is the app.json / screens/*.blocks.json schema version.
const SchemaVersion = 1

// TapAction defines the beginner-friendly 2-dropdown Simple Action ("When tapped -> Action -> Target").
type TapAction struct {
	Type   string `json:"type"`   // "none", "open_screen", "open_product", "open_post", "add_to_cart", "open_url", "submit_form"
	Target string `json:"target"` // screen_id, product_id, URL, etc.
}

// Block is a single visual mobile component on a screen.
type Block struct {
	ID          string         `json:"id"`
	Type        string         `json:"type"` // header, hero_slider, category_strip, product_grid, product_detail, cart_summary, checkout_handoff, search_bar, posts_feed, post_detail, profile_card, cta_banner, rich_text, image_gallery, contact_form, faq_accordion, feature_cards, web_embed, custom_tsx
	Title       string         `json:"title"`
	DataBinding string         `json:"data_binding"` // e.g. "woo:featured", "woo:categories", "wp:latest_posts", "custom"
	StylePreset string         `json:"style_preset"` // "minimal", "editorial", "compact", "elevated"
	Accent      string         `json:"accent"`       // hex color or "" to inherit app primary
	Visible     bool           `json:"visible"`
	Locked      bool           `json:"locked"`
	Action      TapAction      `json:"action"`
	Props       map[string]any `json:"props,omitempty"`
}

// Screen is stored on disk as screens/<id>.blocks.json and referenced by app.json.
type Screen struct {
	ID     string  `json:"id"`
	Title  string  `json:"title"`
	Icon   string  `json:"icon"` // home, shopping-bag, search, shopping-cart, user, newspaper, package, file-text, compass
	Kind   string  `json:"kind"` // "tab" or "detail"
	Locked bool    `json:"locked"`
	Blocks []Block `json:"blocks"`
}

// BottomTab maps a native mobile bottom tab to a Screen ID or quick action (drawer / URL).
type BottomTab struct {
	ScreenID     string `json:"screen_id"`
	Label        string `json:"label"`
	Icon         string `json:"icon"`
	ActionType   string `json:"action_type,omitempty"`   // ""/"screen" (default), "open_drawer", "open_url"
	ActionTarget string `json:"action_target,omitempty"` // https://, tel:, or mailto: when action_type == "open_url"
}

// DrawerNavItem represents a link inside the optional Slide-Out Navigation Drawer.
type DrawerNavItem struct {
	ID      string `json:"id"`
	Label   string `json:"label"`
	Icon    string `json:"icon"`
	Target  string `json:"target"`            // screen_id or route ("/account/orders", "/account/wishlist", "legal:privacy", etc.)
	Section string `json:"section,omitempty"` // "main" | "legal"
}

// SplashScreenConfig configures the Launch / Splash Screen (synced with publish.splash_bg).
type SplashScreenConfig struct {
	BgStyle        string `json:"bg_style,omitempty"`         // "solid" | "gradient"
	BgHex          string `json:"bg_hex,omitempty"`           // synced with publish.splash_bg
	GradientEndHex string `json:"gradient_end_hex,omitempty"` // 2nd gradient stop when bg_style == "gradient"
	LogoMode       string `json:"logo_mode,omitempty"`        // "auto" | "monogram" | "icon"
	Tagline        string `json:"tagline,omitempty"`          // optional short tagline
	Variant        string `json:"variant,omitempty"`          // "dark" | "light"
	Loader         string `json:"loader,omitempty"`           // "none" | "spinner" | "dots"
}

// WelcomeSlide defines one swipeable slide in the First-Launch Welcome / Onboarding flow.
type WelcomeSlide struct {
	ID       string `json:"id"`
	Icon     string `json:"icon,omitempty"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Photo    string `json:"photo,omitempty"`
	ImageURL string `json:"image_url,omitempty"`
}

// WelcomeSlidesConfig configures the optional first-launch Welcome / Onboarding Slides (src/app/welcome.tsx).
type WelcomeSlidesConfig struct {
	Enabled   bool           `json:"enabled"`
	SkipLabel string         `json:"skip_label,omitempty"`
	CtaLabel  string         `json:"cta_label,omitempty"`
	Slides    []WelcomeSlide `json:"slides,omitempty"`
}

// AuthScreenConfig configures Login / Sign-Up / Forgot Password screen styling.
type AuthScreenConfig struct {
	HeaderStyle      string `json:"header_style,omitempty"` // "minimal" | "branded" | "centered"
	ShowLogo         *bool  `json:"show_logo,omitempty"`
	Headline         string `json:"headline,omitempty"`
	Subtitle         string `json:"subtitle,omitempty"`
	RegisterHeadline string `json:"register_headline,omitempty"`
	RegisterSubtitle string `json:"register_subtitle,omitempty"`
	ResetHeadline    string `json:"reset_headline,omitempty"`
	ResetSubtitle    string `json:"reset_subtitle,omitempty"`
	ResetButton      string `json:"reset_button,omitempty"`
	AllowGuestBrowse *bool  `json:"allow_guest_browse,omitempty"`
}

// EmptyStateCopy configures customizable headline, message, and CTA for an empty screen state.
type EmptyStateCopy struct {
	Headline string `json:"headline,omitempty"`
	Message  string `json:"message,omitempty"`
	CtaLabel string `json:"cta_label,omitempty"`
}

// EmptyStatesConfig configures Empty Cart, No Search Results, Empty Orders, and Empty Wishlist states.
type EmptyStatesConfig struct {
	IllustrationStyle string         `json:"illustration_style,omitempty"` // "icon_badge" | "minimal" | "outlined"
	Cart              EmptyStateCopy `json:"cart,omitempty"`
	Search            EmptyStateCopy `json:"search,omitempty"`
	Orders            EmptyStateCopy `json:"orders,omitempty"`
	Wishlist          EmptyStateCopy `json:"wishlist,omitempty"`
}

// OfflineNotFoundConfig configures Offline mode copy and branded 404 Not Found screen (src/app/+not-found.tsx).
type OfflineNotFoundConfig struct {
	OfflineHeadline   string `json:"offline_headline,omitempty"`
	OfflineMessage    string `json:"offline_message,omitempty"`
	OfflineRetryLabel string `json:"offline_retry_label,omitempty"`
	NotFoundHeadline  string `json:"not_found_headline,omitempty"`
	NotFoundMessage   string `json:"not_found_message,omitempty"`
	NotFoundCtaLabel  string `json:"not_found_cta_label,omitempty"`
}

// LegalPolicyItem configures one native legal document route under src/app/legal/.
// Supports Mode A ("wp_sync": live WordPress page via wp/v2/pages) or Mode B ("native_draft": editable starter draft).
type LegalPolicyItem struct {
	Enabled   *bool  `json:"enabled,omitempty"`
	Mode      string `json:"mode,omitempty"`       // "wp_sync" | "native_draft"
	Title     string `json:"title,omitempty"`      // Display title
	WPSlug    string `json:"wp_slug,omitempty"`    // WordPress page slug (e.g. "privacy-policy", "terms", "refund_returns")
	WPPageID  int    `json:"wp_page_id,omitempty"` // Optional discovered WordPress page ID
	PublicURL string `json:"public_url,omitempty"` // Public HTTPS URL for App Store Connect / Google Play Console
	Body      string `json:"body,omitempty"`       // Editable native starter draft (not legal advice)
}

// LegalPoliciesConfig stores global legal pages, business contact info, and India DPDP Grievance Officer fields.
type LegalPoliciesConfig struct {
	CompanyName           string          `json:"company_name,omitempty"`
	ContactEmail          string          `json:"contact_email,omitempty"`
	GrievanceOfficerName  string          `json:"grievance_officer_name,omitempty"`
	GrievanceOfficerEmail string          `json:"grievance_officer_email,omitempty"`
	Privacy               LegalPolicyItem `json:"privacy,omitempty"`
	Terms                 LegalPolicyItem `json:"terms,omitempty"`
	Refunds               LegalPolicyItem `json:"refunds,omitempty"`
	Shipping              LegalPolicyItem `json:"shipping,omitempty"`
	Accessibility         LegalPolicyItem `json:"accessibility,omitempty"`
	Imprint               LegalPolicyItem `json:"imprint,omitempty"`
}

// SystemScreensConfig stores customizable system app screens (100% optional for backwards-compatible schema: 1 projects).
type SystemScreensConfig struct {
	Splash          SplashScreenConfig    `json:"splash,omitempty"`
	Welcome         WelcomeSlidesConfig   `json:"welcome,omitempty"`
	Auth            AuthScreenConfig      `json:"auth,omitempty"`
	EmptyStates     EmptyStatesConfig     `json:"empty_states,omitempty"`
	OfflineNotFound OfflineNotFoundConfig `json:"offline_not_found,omitempty"`
	Legal           LegalPoliciesConfig   `json:"legal,omitempty"`
}

// ThemeConfig defines the visual personality of the generated native mobile app.
type ThemeConfig struct {
	PrimaryHex            string          `json:"primary_hex"`                        // Default #2563EB (legacy #0284C7 preserved)
	DarkHex               string          `json:"dark_hex"`                           // Default #60A5FA (legacy #38BDF8 preserved)
	Mode                  string          `json:"mode"`                               // "light", "dark", "system"
	FontPreset            string          `json:"font_preset"`                        // "Inter Clean", "Editorial Serif", "Geometric Sans"
	Radius                string          `json:"radius"`                             // "sharp", "soft", "pill"
	NavigationMode        string          `json:"navigation_mode,omitempty"`          // "tabs" (default), "tabs_drawer", "drawer_only"
	TabBarStyle           string          `json:"tab_bar_style,omitempty"`            // "standard", "floating_pill", "active_pill", "top_line", "dot", "center_action"
	TabBarSurface         string          `json:"tab_bar_surface,omitempty"`          // "auto" (default), "dark", "brand"
	TabBarLabels          string          `json:"tab_bar_labels,omitempty"`           // "always" (default), "active_only", "icons_only"
	ColorStyle            string          `json:"color_style,omitempty"`              // "solid" (default), "gradient"
	GradientEndHex        string          `json:"gradient_end_hex,omitempty"`         // optional 2nd stop hex when color_style == "gradient"
	GradientAngle         int             `json:"gradient_angle,omitempty"`           // 135 (default), 90, 180
	SurfaceMood           string          `json:"surface_mood,omitempty"`             // "clean" (default), "warm_paper", "midnight", "tinted"
	Density               string          `json:"density,omitempty"`                  // "compact", "balanced" (default), "airy"
	DrawerEnabled         bool            `json:"drawer_enabled,omitempty"`           // optional Slide-Out Navigation Drawer
	DrawerHeaderStyle     string          `json:"drawer_header_style,omitempty"`      // "brand" (default), "profile"
	DrawerLogoDisplay     string          `json:"drawer_logo_display,omitempty"`      // "logo_text" (default), "logo_only", "text_only"
	DrawerLogoURL         string          `json:"drawer_logo_url,omitempty"`          // optional logo URL override (local-asset: or https://)
	DrawerSide            string          `json:"drawer_side,omitempty"`              // "left" (default), "right"
	DrawerStyle           string          `json:"drawer_style,omitempty"`             // "slide_over" (default), "floating_card", "scale_reveal"
	DrawerShowCategories  bool            `json:"drawer_show_categories,omitempty"`   // auto-include WordPress/WooCommerce categories in drawer
	DrawerShowThemeToggle *bool           `json:"drawer_show_theme_toggle,omitempty"` // default true when drawer_enabled
	DrawerItems           []DrawerNavItem `json:"drawer_items,omitempty"`             // configurable slide-out drawer links
}

// NormalizeThemeConfig fills safe defaults for optional ThemeConfig fields so legacy v0.1.0 projects
// load, preview, and export cleanly without modifying their chosen primary/dark colors.
func NormalizeThemeConfig(t ThemeConfig) ThemeConfig {
	t.PrimaryHex = strings.TrimSpace(t.PrimaryHex)
	if t.PrimaryHex == "" {
		t.PrimaryHex = "#2563EB"
	}
	t.DarkHex = strings.TrimSpace(t.DarkHex)
	if t.DarkHex == "" {
		t.DarkHex = "#60A5FA"
	}
	switch strings.ToLower(strings.TrimSpace(t.Mode)) {
	case "light", "dark", "system":
		t.Mode = strings.ToLower(strings.TrimSpace(t.Mode))
	default:
		t.Mode = "light"
	}
	if strings.TrimSpace(t.FontPreset) == "" {
		t.FontPreset = "Inter Clean"
	}
	switch strings.ToLower(strings.TrimSpace(t.Radius)) {
	case "sharp", "soft", "pill":
		t.Radius = strings.ToLower(strings.TrimSpace(t.Radius))
	default:
		t.Radius = "soft"
	}
	switch strings.ToLower(strings.TrimSpace(t.NavigationMode)) {
	case "drawer_only":
		t.NavigationMode = "drawer_only"
		t.DrawerEnabled = true
	case "tabs_drawer":
		t.NavigationMode = "tabs_drawer"
		t.DrawerEnabled = true
	case "tabs":
		if t.DrawerEnabled {
			t.NavigationMode = "tabs_drawer"
		} else {
			t.NavigationMode = "tabs"
		}
	default:
		if t.DrawerEnabled {
			t.NavigationMode = "tabs_drawer"
		} else {
			t.NavigationMode = "tabs"
		}
	}
	switch strings.ToLower(strings.TrimSpace(t.TabBarStyle)) {
	case "standard", "floating_pill", "active_pill", "top_line", "dot", "center_action":
		t.TabBarStyle = strings.ToLower(strings.TrimSpace(t.TabBarStyle))
	default:
		t.TabBarStyle = "standard"
	}
	switch strings.ToLower(strings.TrimSpace(t.TabBarSurface)) {
	case "auto", "dark", "brand":
		t.TabBarSurface = strings.ToLower(strings.TrimSpace(t.TabBarSurface))
	default:
		t.TabBarSurface = "auto"
	}
	switch strings.ToLower(strings.TrimSpace(t.TabBarLabels)) {
	case "always", "active_only", "icons_only":
		t.TabBarLabels = strings.ToLower(strings.TrimSpace(t.TabBarLabels))
	default:
		t.TabBarLabels = "always"
	}
	switch strings.ToLower(strings.TrimSpace(t.DrawerHeaderStyle)) {
	case "brand", "profile":
		t.DrawerHeaderStyle = strings.ToLower(strings.TrimSpace(t.DrawerHeaderStyle))
	default:
		t.DrawerHeaderStyle = "brand"
	}
	switch strings.ToLower(strings.TrimSpace(t.DrawerLogoDisplay)) {
	case "logo_text", "logo_only", "text_only":
		t.DrawerLogoDisplay = strings.ToLower(strings.TrimSpace(t.DrawerLogoDisplay))
	default:
		t.DrawerLogoDisplay = "logo_text"
	}
	t.DrawerLogoURL = strings.TrimSpace(t.DrawerLogoURL)
	switch strings.ToLower(strings.TrimSpace(t.DrawerSide)) {
	case "left", "right":
		t.DrawerSide = strings.ToLower(strings.TrimSpace(t.DrawerSide))
	default:
		t.DrawerSide = "left"
	}
	switch strings.ToLower(strings.TrimSpace(t.DrawerStyle)) {
	case "slide_over", "floating_card", "scale_reveal":
		t.DrawerStyle = strings.ToLower(strings.TrimSpace(t.DrawerStyle))
	default:
		t.DrawerStyle = "slide_over"
	}
	switch strings.ToLower(strings.TrimSpace(t.ColorStyle)) {
	case "solid", "gradient":
		t.ColorStyle = strings.ToLower(strings.TrimSpace(t.ColorStyle))
	default:
		t.ColorStyle = "solid"
	}
	t.GradientEndHex = strings.TrimSpace(t.GradientEndHex)
	if t.GradientAngle != 90 && t.GradientAngle != 135 && t.GradientAngle != 180 {
		t.GradientAngle = 135
	}
	switch strings.ToLower(strings.TrimSpace(t.SurfaceMood)) {
	case "clean", "warm_paper", "midnight", "tinted":
		t.SurfaceMood = strings.ToLower(strings.TrimSpace(t.SurfaceMood))
	default:
		t.SurfaceMood = "clean"
	}
	switch strings.ToLower(strings.TrimSpace(t.Density)) {
	case "compact", "balanced", "airy":
		t.Density = strings.ToLower(strings.TrimSpace(t.Density))
	default:
		t.Density = "balanced"
	}
	return t
}

func boolPtr(v bool) *bool { return &v }

// DefaultDrawerItems returns clean default Slide-Out Navigation Drawer links derived from the project's screens.
func DefaultDrawerItems(proj AppProject) []DrawerNavItem {
	items := []DrawerNavItem{}
	seen := map[string]bool{}
	for _, s := range proj.Screens {
		if s.Kind == "detail" || seen[s.ID] {
			continue
		}
		seen[s.ID] = true
		items = append(items, DrawerNavItem{
			ID:      "drw-" + s.ID,
			Label:   s.Title,
			Icon:    nonEmptyStr(s.Icon, "layers"),
			Target:  s.ID,
			Section: "main",
		})
	}
	items = append(items,
		DrawerNavItem{ID: "drw-orders", Label: "My Orders", Icon: "package", Target: "/account/orders", Section: "main"},
		DrawerNavItem{ID: "drw-wishlist", Label: "Saved & Wishlist", Icon: "heart", Target: "/account/wishlist", Section: "main"},
		DrawerNavItem{ID: "drw-privacy", Label: "Privacy Policy", Icon: "shield", Target: "legal:privacy", Section: "legal"},
		DrawerNavItem{ID: "drw-terms", Label: "Terms of Service", Icon: "file-text", Target: "legal:terms", Section: "legal"},
		DrawerNavItem{ID: "drw-refunds", Label: "Refund Policy", Icon: "rotate-ccw", Target: "legal:refunds", Section: "legal"},
		DrawerNavItem{ID: "drw-accessibility", Label: "Accessibility Statement", Icon: "info", Target: "legal:accessibility", Section: "legal"},
	)
	if proj.SystemScreens != nil {
		if proj.SystemScreens.Legal.Shipping.Enabled != nil && *proj.SystemScreens.Legal.Shipping.Enabled {
			items = append(items, DrawerNavItem{ID: "drw-shipping", Label: "Shipping Policy", Icon: "package", Target: "legal:shipping", Section: "legal"})
		}
		if proj.SystemScreens.Legal.Imprint.Enabled != nil && *proj.SystemScreens.Legal.Imprint.Enabled {
			items = append(items, DrawerNavItem{ID: "drw-imprint", Label: "Business Imprint", Icon: "file-text", Target: "legal:imprint", Section: "legal"})
		}
	}
	return items
}

// NormalizeAudienceAgeRating returns a canonical COPPA / Age Gate audience rating.
func NormalizeAudienceAgeRating(raw string) string {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "restricted_18", "18+", "18_plus":
		return "restricted_18"
	case "family_kids", "kids", "family":
		return "family_kids"
	default:
		return "general_13"
	}
}

func isPolicyEnabled(item LegalPolicyItem, defaultVal bool) bool {
	if item.Enabled == nil {
		return defaultVal
	}
	return *item.Enabled
}

func normalizeLegalPolicy(
	in LegalPolicyItem,
	mandatory bool,
	defaultEnabled bool,
	defaultTitle string,
	defaultSlug string,
	defaultBody string,
	httpsSiteBase string,
) LegalPolicyItem {
	out := in
	if mandatory {
		out.Enabled = boolPtr(true)
	} else if out.Enabled == nil {
		out.Enabled = boolPtr(defaultEnabled)
	}
	switch strings.ToLower(strings.TrimSpace(out.Mode)) {
	case "wp_sync", "native_draft":
		out.Mode = strings.ToLower(strings.TrimSpace(out.Mode))
	default:
		if httpsSiteBase != "" {
			out.Mode = "wp_sync"
		} else {
			out.Mode = "native_draft"
		}
	}
	out.Title = nonEmptyStr(out.Title, defaultTitle)
	out.WPSlug = strings.Trim(strings.TrimSpace(out.WPSlug), "/")
	if out.WPSlug == "" {
		out.WPSlug = defaultSlug
	}
	out.PublicURL = strings.TrimSpace(out.PublicURL)
	if out.PublicURL == "" && httpsSiteBase != "" && out.Mode == "wp_sync" {
		out.PublicURL = httpsSiteBase + "/" + out.WPSlug
	}
	if strings.TrimSpace(out.Body) == "" {
		out.Body = defaultBody
	}
	return out
}

func nonEmptyStr(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return strings.TrimSpace(v)
}

// NormalizeSystemScreensConfig returns a complete SystemScreensConfig with safe defaults synced to project identity & publish.splash_bg.
func NormalizeSystemScreensConfig(src *SystemScreensConfig, proj AppProject) SystemScreensConfig {
	var out SystemScreensConfig
	if src != nil {
		out = *src
	}
	theme := NormalizeThemeConfig(proj.Theme)
	appName := nonEmptyStr(proj.Name, "My App")

	// 1. Launch / Splash Screen
	switch strings.ToLower(strings.TrimSpace(out.Splash.BgStyle)) {
	case "solid", "gradient":
		out.Splash.BgStyle = strings.ToLower(strings.TrimSpace(out.Splash.BgStyle))
	default:
		out.Splash.BgStyle = "solid"
	}
	out.Splash.BgHex = nonEmptyStr(out.Splash.BgHex, nonEmptyStr(proj.Publish.SplashBG, "#090E17"))
	out.Splash.GradientEndHex = nonEmptyStr(out.Splash.GradientEndHex, theme.PrimaryHex)
	switch strings.ToLower(strings.TrimSpace(out.Splash.LogoMode)) {
	case "auto", "monogram", "icon":
		out.Splash.LogoMode = strings.ToLower(strings.TrimSpace(out.Splash.LogoMode))
	default:
		out.Splash.LogoMode = "auto"
	}
	switch strings.ToLower(strings.TrimSpace(out.Splash.Variant)) {
	case "light", "dark":
		out.Splash.Variant = strings.ToLower(strings.TrimSpace(out.Splash.Variant))
	default:
		if strings.EqualFold(out.Splash.BgHex, "#FFFFFF") || strings.EqualFold(out.Splash.BgHex, "#FAF8F5") {
			out.Splash.Variant = "light"
		} else {
			out.Splash.Variant = "dark"
		}
	}
	switch strings.ToLower(strings.TrimSpace(out.Splash.Loader)) {
	case "none", "spinner", "dots":
		out.Splash.Loader = strings.ToLower(strings.TrimSpace(out.Splash.Loader))
	default:
		out.Splash.Loader = "none"
	}

	// 2. First-Launch Welcome / Onboarding Slides
	out.Welcome.SkipLabel = nonEmptyStr(out.Welcome.SkipLabel, "Skip")
	out.Welcome.CtaLabel = nonEmptyStr(out.Welcome.CtaLabel, "Get Started")
	if len(out.Welcome.Slides) < 2 {
		out.Welcome.Slides = []WelcomeSlide{
			{
				ID:       "slide-1",
				Icon:     "sparkles",
				Title:    "Welcome to " + appName,
				Subtitle: "Fast, calm native browsing synced live with your store and stories.",
				Photo:    "heroDesk",
			},
			{
				ID:       "slide-2",
				Icon:     "shopping-bag",
				Title:    "Shop & Save Favorites",
				Subtitle: "Add to cart in one tap, save items for later, and check out securely.",
				Photo:    "keyboard",
			},
			{
				ID:       "slide-3",
				Icon:     "bell",
				Title:    "Stay in the Loop",
				Subtitle: "Track orders, read offline articles, and catch seasonal drops early.",
				Photo:    "headphones",
			},
		}
	} else if len(out.Welcome.Slides) > 4 {
		out.Welcome.Slides = out.Welcome.Slides[:4]
	}

	// 3. Login / Sign-Up / Forgot Password
	switch strings.ToLower(strings.TrimSpace(out.Auth.HeaderStyle)) {
	case "minimal", "branded", "centered":
		out.Auth.HeaderStyle = strings.ToLower(strings.TrimSpace(out.Auth.HeaderStyle))
	default:
		out.Auth.HeaderStyle = "branded"
	}
	if out.Auth.ShowLogo == nil {
		out.Auth.ShowLogo = boolPtr(true)
	}
	if out.Auth.AllowGuestBrowse == nil {
		out.Auth.AllowGuestBrowse = boolPtr(true)
	}
	out.Auth.Headline = nonEmptyStr(out.Auth.Headline, "Welcome back")
	out.Auth.Subtitle = nonEmptyStr(out.Auth.Subtitle, "Sign in to sync your cart, track orders, and manage saved items.")
	out.Auth.RegisterHeadline = nonEmptyStr(out.Auth.RegisterHeadline, "Create your account")
	out.Auth.RegisterSubtitle = nonEmptyStr(out.Auth.RegisterSubtitle, "Enjoy faster checkout, order tracking, and saved favorites.")
	out.Auth.ResetHeadline = nonEmptyStr(out.Auth.ResetHeadline, "Reset Password")
	out.Auth.ResetSubtitle = nonEmptyStr(out.Auth.ResetSubtitle, "Enter your account email to receive reset instructions.")
	out.Auth.ResetButton = nonEmptyStr(out.Auth.ResetButton, "Send Reset Link")

	// 4. Empty States
	switch strings.ToLower(strings.TrimSpace(out.EmptyStates.IllustrationStyle)) {
	case "icon_badge", "minimal", "outlined":
		out.EmptyStates.IllustrationStyle = strings.ToLower(strings.TrimSpace(out.EmptyStates.IllustrationStyle))
	default:
		out.EmptyStates.IllustrationStyle = "icon_badge"
	}
	out.EmptyStates.Cart.Headline = nonEmptyStr(out.EmptyStates.Cart.Headline, "Your cart is empty")
	out.EmptyStates.Cart.Message = nonEmptyStr(out.EmptyStates.Cart.Message, "Add products from the catalog to start checkout.")
	out.EmptyStates.Cart.CtaLabel = nonEmptyStr(out.EmptyStates.Cart.CtaLabel, "Browse Catalog")

	out.EmptyStates.Search.Headline = nonEmptyStr(out.EmptyStates.Search.Headline, "No matching results")
	out.EmptyStates.Search.Message = nonEmptyStr(out.EmptyStates.Search.Message, "Try a shorter keyword or browse popular categories.")
	out.EmptyStates.Search.CtaLabel = nonEmptyStr(out.EmptyStates.Search.CtaLabel, "Clear Search")

	out.EmptyStates.Orders.Headline = nonEmptyStr(out.EmptyStates.Orders.Headline, "No orders yet")
	out.EmptyStates.Orders.Message = nonEmptyStr(out.EmptyStates.Orders.Message, "Your completed purchases and live shipment tracking will appear here.")
	out.EmptyStates.Orders.CtaLabel = nonEmptyStr(out.EmptyStates.Orders.CtaLabel, "Start Shopping")

	out.EmptyStates.Wishlist.Headline = nonEmptyStr(out.EmptyStates.Wishlist.Headline, "Nothing saved yet")
	out.EmptyStates.Wishlist.Message = nonEmptyStr(out.EmptyStates.Wishlist.Message, "Tap the heart icon on any item to save it for later.")
	out.EmptyStates.Wishlist.CtaLabel = nonEmptyStr(out.EmptyStates.Wishlist.CtaLabel, "Explore Picks")

	// 5. Offline & 404 Not Found
	out.OfflineNotFound.OfflineHeadline = nonEmptyStr(out.OfflineNotFound.OfflineHeadline, "Offline Mode")
	out.OfflineNotFound.OfflineMessage = nonEmptyStr(out.OfflineNotFound.OfflineMessage, "Viewing cached products & articles. Reconnect to refresh.")
	out.OfflineNotFound.OfflineRetryLabel = nonEmptyStr(out.OfflineNotFound.OfflineRetryLabel, "Retry")
	out.OfflineNotFound.NotFoundHeadline = nonEmptyStr(out.OfflineNotFound.NotFoundHeadline, "Page not found")
	out.OfflineNotFound.NotFoundMessage = nonEmptyStr(out.OfflineNotFound.NotFoundMessage, "The page or link you opened isn't available in this app.")
	out.OfflineNotFound.NotFoundCtaLabel = nonEmptyStr(out.OfflineNotFound.NotFoundCtaLabel, "Back to Home")

	// 6. Native Legal Pages & Policies Hub
	httpsSiteBase := ""
	cleanWP := strings.TrimRight(strings.TrimSpace(proj.Source.WPURL), "/")
	if strings.HasPrefix(strings.ToLower(cleanWP), "https://") {
		httpsSiteBase = cleanWP
	}
	hasCommerce := false
	for _, scr := range proj.Screens {
		for _, blk := range scr.Blocks {
			if !blk.Visible {
				continue
			}
			switch blk.Type {
			case "product_grid", "product_detail", "cart_summary", "checkout_handoff", "flash_sale_countdown", "product_carousel":
				hasCommerce = true
			}
		}
	}
	company := nonEmptyStr(out.Legal.CompanyName, nonEmptyStr(proj.Source.SiteName, appName))
	contactEmail := nonEmptyStr(out.Legal.ContactEmail, strings.TrimSpace(proj.Publish.SupportEmail))
	contactLine := "our support team inside the app"
	if contactEmail != "" {
		contactLine = contactEmail
	}
	out.Legal.CompanyName = company
	out.Legal.ContactEmail = contactEmail
	out.Legal.GrievanceOfficerName = strings.TrimSpace(out.Legal.GrievanceOfficerName)
	out.Legal.GrievanceOfficerEmail = strings.TrimSpace(out.Legal.GrievanceOfficerEmail)

	out.Legal.Privacy = normalizeLegalPolicy(
		out.Legal.Privacy,
		true,
		true,
		"Privacy Policy",
		"privacy-policy",
		fmt.Sprintf("Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\n1. Who We Are\n%s operates this mobile application to deliver products, articles, and customer account services.\n\n2. Data We Collect\nWe collect only the information you provide directly, such as your name, email address, and order details when you sign in or place an order. Authentication tokens are encrypted on your device.\n\n3. How We Use Your Data\nYour information is used strictly for app functionality, order fulfillment, customer support, and optional notifications you opt into. We do not sell your personal information.\n\n4. Your Privacy Rights & Erasure\nYou may access, update, or permanently delete your account anytime from Profile -> Delete Account, or contact %s.", company, contactLine),
		httpsSiteBase,
	)
	out.Legal.Terms = normalizeLegalPolicy(
		out.Legal.Terms,
		false,
		true,
		"Terms of Service",
		"terms",
		fmt.Sprintf("Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\n1. Acceptance of Terms\nBy using the %s mobile app, you agree to these Terms of Service.\n\n2. Accounts & Acceptable Use\nYou are responsible for keeping your login credentials confidential and for activity under your account. Abusive or unlawful content may be reported and removed.\n\n3. Orders, Pricing & Availability\nPrices, stock availability, and promotions are synced live from our website and may change prior to checkout confirmation.\n\n4. Contact\nQuestions about these terms can be directed to %s.", company, contactLine),
		httpsSiteBase,
	)
	out.Legal.Refunds = normalizeLegalPolicy(
		out.Legal.Refunds,
		false,
		true,
		"Refund & Return Policy",
		"refund_returns",
		fmt.Sprintf("Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\n1. Eligibility for Returns & Cancellations\nUnused physical items purchased from %s may be returned within 30 days of delivery in original condition. Pending orders can be cancelled prior to shipment from My Orders.\n\n2. Digital Purchases & App Store Billing\nWhere digital content or subscriptions are billed through Apple In-App Purchase or Google Play Billing, refund requests are governed by Apple App Store or Google Play policies.\n\n3. How to Request a Refund\nContact %s with your order number to initiate a return or refund.", company, contactLine),
		httpsSiteBase,
	)
	out.Legal.Shipping = normalizeLegalPolicy(
		out.Legal.Shipping,
		false,
		hasCommerce,
		"Shipping & Delivery Policy",
		"shipping-policy",
		fmt.Sprintf("Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\n1. Processing Times\nOrders placed with %s are typically processed within 1–2 business days.\n\n2. Delivery Estimates & Tracking\nAvailable shipping methods and rates are calculated live at checkout. Tracking updates appear automatically inside My Orders once dispatched.\n\n3. Questions\nFor delivery assistance, contact %s.", company, contactLine),
		httpsSiteBase,
	)
	out.Legal.Accessibility = normalizeLegalPolicy(
		out.Legal.Accessibility,
		false,
		true,
		"Accessibility Statement",
		"accessibility",
		fmt.Sprintf("Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\n1. Our Commitment (EAA / WCAG 2.2 AA)\n%s is committed to making this mobile application accessible to everyone in line with WCAG 2.2 Level AA and the European Accessibility Act (EAA 2025).\n\n2. Built-in Accessibility Features\nThis app supports dynamic system text scaling, screen reader labels for interactive controls, high-contrast palettes, and touch targets sized at least 44×44 points.\n\n3. Accessibility Feedback\nIf you encounter any accessibility barrier, please contact %s so we can address it promptly.", company, contactLine),
		httpsSiteBase,
	)
	out.Legal.Imprint = normalizeLegalPolicy(
		out.Legal.Imprint,
		false,
		false,
		"Business Disclosure (Imprint)",
		"imprint",
		fmt.Sprintf("Starter Draft — Customize and review with legal counsel for your jurisdiction (not legal advice).\n\nProvider Information (Impressum / EU Commercial Disclosure)\nBusiness Name: %s\nContact: %s\nRegistered Address: [Add Street Address, City, Postal Code, Country]\nRegistration / VAT ID: [Add Company Registry & VAT Number if applicable]", company, contactLine),
		httpsSiteBase,
	)

	return out
}

// DataSourceConfig stores the connected WordPress / WooCommerce source (strictly zero ck_/cs_ secrets).
type DataSourceConfig struct {
	Mode              string   `json:"mode"` // "sample", "press_local", "wp_live"
	WPURL             string   `json:"wp_url"`
	PressSlug         string   `json:"press_slug,omitempty"`
	SiteName          string   `json:"site_name,omitempty"`
	WooStoreAPIReady  bool     `json:"woo_store_api_ready"`
	BridgePluginReady bool     `json:"bridge_plugin_ready"`
	BridgeVersion     string   `json:"bridge_version,omitempty"`
	DiscoveredPlugins []string `json:"discovered_plugins,omitempty"`
}

// PublishConfig holds app store identity, deep links, feature toggles, and build metadata.
type PublishConfig struct {
	BundleID               string  `json:"bundle_id"`
	Version                string  `json:"version"`
	BuildNumber            int     `json:"build_number"`
	SplashBG               string  `json:"splash_bg"`
	IconAccentHex          string  `json:"icon_accent_hex"`
	IconInitials           string  `json:"icon_initials"`
	CustomIconPath         string  `json:"custom_icon_path,omitempty"`
	HybridCheckout         bool    `json:"hybrid_checkout"`
	OfflineCaching         bool    `json:"offline_caching"`
	EnableTTS              bool    `json:"enable_tts"`
	EnableBarcode          bool    `json:"enable_barcode"`
	EnableBiometric        bool    `json:"enable_biometric"`
	EnableUGCReport        bool    `json:"enable_ugc_report"`
	EnableHaptics          bool    `json:"enable_haptics"`
	EnableSharing          bool    `json:"enable_sharing"`
	EnablePush             bool    `json:"enable_push"`
	EnableAudio            bool    `json:"enable_audio"`
	EnableFlashList        bool    `json:"enable_flash_list"`
	EnableGDPRConsent      bool    `json:"enable_gdpr_consent,omitempty"`
	EnableCCPAOptOut       bool    `json:"enable_ccpa_opt_out,omitempty"`
	EnableDPDPNotice       bool    `json:"enable_dpdp_notice,omitempty"`
	EnableCrossAppTracking bool    `json:"enable_cross_app_tracking,omitempty"`
	AudienceAgeRating      string  `json:"audience_age_rating,omitempty"` // "general_13" | "restricted_18" | "family_kids"
	IOSTeamID              string  `json:"ios_team_id,omitempty"`
	IOSAppStoreURL         string  `json:"ios_app_store_url,omitempty"`
	AndroidSHA256Debug     string  `json:"android_sha256_debug,omitempty"`
	AndroidSHA256Release   string  `json:"android_sha256_release,omitempty"`
	AndroidKeystorePath    string  `json:"android_keystore_path,omitempty"`
	AndroidKeyAlias        string  `json:"android_key_alias,omitempty"`
	EASProjectID           string  `json:"eas_project_id,omitempty"`
	GoogleServicesJSONPath string  `json:"google_services_json_path,omitempty"`
	FreeShippingThreshold  float64 `json:"free_shipping_threshold,omitempty"`
	SupportWhatsApp        string  `json:"support_whatsapp,omitempty"`
	SupportPhone           string  `json:"support_phone,omitempty"`
	SupportEmail           string  `json:"support_email,omitempty"`
	SupportChatURL         string  `json:"support_chat_url,omitempty"`
	LastExportedDir        string  `json:"last_exported_dir,omitempty"`
	LastExportedAt         string  `json:"last_exported_at,omitempty"`
}

// AppProject is the complete in-memory and API representation of a Press2App project.
type AppProject struct {
	Schema            int              `json:"schema"`
	Slug              string           `json:"slug"`
	Name              string           `json:"name"`
	StarterKit        string           `json:"starter_kit"`
	Pinned            bool             `json:"pinned"`
	Locked            bool             `json:"locked"`
	Group             string           `json:"group,omitempty"`
	Tags              []ipc.AppTag     `json:"tags,omitempty"`
	Theme             ThemeConfig      `json:"theme"`
	Source            DataSourceConfig `json:"source"`
	Publish           PublishConfig    `json:"publish"`
	BottomTabs        []BottomTab          `json:"bottom_tabs"`
	Screens           []Screen             `json:"screens"`
	SystemScreens     *SystemScreensConfig `json:"system_screens,omitempty"`
	CreatedAt         string               `json:"created_at"`
	UpdatedAt         string           `json:"updated_at"`
	ExpectedUpdatedAt string           `json:"expected_updated_at,omitempty"`
}

// SnapshotMeta describes a saved project snapshot for 1-click Undo / Restore.
type SnapshotMeta struct {
	ID          string `json:"id"`
	AppSlug     string `json:"app_slug"`
	Label       string `json:"label"`
	Auto        bool   `json:"auto"`
	CreatedAt   string `json:"created_at"`
	SizeBytes   int64  `json:"size_bytes"`
	ScreenCount int    `json:"screen_count,omitempty"`
	BlockCount  int    `json:"block_count,omitempty"`
}

// BlockCatalogItem describes a built-in draggable offline visual block.
type BlockCatalogItem struct {
	Type        string `json:"type"`
	Label       string `json:"label"`
	Category    string `json:"category"` // "Commerce", "Conversion & Media", "Content & Forms", "Layout"
	Description string `json:"description"`
	DefaultBind string `json:"default_bind"`
}

// BuiltInBlockCatalog returns all 45 pure-JSON offline visual blocks organized across 4 calm categories.
func BuiltInBlockCatalog() []BlockCatalogItem {
	return []BlockCatalogItem{
		// A. Commerce (15)
		{Type: "hero_slider", Label: "Top Spotlight Banner", Category: "Commerce", Description: "Spotlight banner card with customizable headline and button link", DefaultBind: "custom"},
		{Type: "bento_grid", Label: "Featured Showcase Grid", Category: "Commerce", Description: "1 main featured card + 2 stacked collection cards (3-across on tablets)", DefaultBind: "woo:featured"},
		{Type: "category_strip", Label: "Category Strip", Category: "Commerce", Description: "Thumb-scrollable category filter pills", DefaultBind: "woo:categories"},
		{Type: "category_grid", Label: "Category Grid", Category: "Commerce", Description: "2- or 3-column visual category photo cards with item counts and subcategory drill-down", DefaultBind: "woo:categories"},
		{Type: "product_grid", Label: "Product Grid", Category: "Commerce", Description: "2-column native product cards with Quick Add", DefaultBind: "woo:featured"},
		{Type: "product_carousel", Label: "Product Carousel", Category: "Commerce", Description: "Horizontal swipeable product row (featured, newest, on sale, or recently viewed)", DefaultBind: "woo:featured"},
		{Type: "tabbed_feed", Label: "Tabbed Feed", Category: "Commerce", Description: "Inline category filter tabs switching live products or posts in place", DefaultBind: "woo:featured"},
		{Type: "flash_sale_countdown", Label: "Flash Sale Countdown", Category: "Commerce", Description: "Live countdown timer strip with promo badge and tap action", DefaultBind: "woo:on_sale"},
		{Type: "menu_list", Label: "Menu & Service List", Category: "Commerce", Description: "Compact photo rows with dietary or duration pill, price, and Quick Add or Book button", DefaultBind: "custom"},
		{Type: "pricing_tiers", Label: "Pricing & Plan Tiers", Category: "Commerce", Description: "Structured plan or package cards with price, billing badge, feature bullets, and action button", DefaultBind: "custom"},
		{Type: "loyalty_card", Label: "Loyalty & Member Pass", Category: "Commerce", Description: "Branded digital member pass with stamp progress bar and copyable reward code", DefaultBind: "custom"},
		{Type: "order_status_card", Label: "Active Order Tracker", Category: "Commerce", Description: "Compact active order status banner on Home that hides automatically when empty", DefaultBind: "woo:orders"},
		{Type: "product_detail", Label: "Product Detail", Category: "Commerce", Description: "Gallery, price, description, and sticky Add to Cart", DefaultBind: "woo:product_current"},
		{Type: "cart_summary", Label: "Cart & Totals", Category: "Commerce", Description: "Line items, free-shipping bar, quantity stepper, and subtotal", DefaultBind: "woo:cart"},
		{Type: "checkout_handoff", Label: "Safe Checkout", Category: "Commerce", Description: "Secure WooCommerce checkout button", DefaultBind: "woo:checkout"},

		// B. Conversion & Media (12)
		{Type: "announcement_bar", Label: "Announcement Bar", Category: "Conversion & Media", Description: "Compact top promo or free-shipping ticker bar with optional code", DefaultBind: "custom"},
		{Type: "stories_bar", Label: "Stories Bar", Category: "Conversion & Media", Description: "Circular highlight bubbles opening a tap-through promo story modal", DefaultBind: "custom"},
		{Type: "promo_banner_grid", Label: "Promo Banner Grid", Category: "Conversion & Media", Description: "1 or 2 promo banners or sponsor cards", DefaultBind: "custom"},
		{Type: "image_gallery", Label: "Image Gallery & Lightbox", Category: "Conversion & Media", Description: "2-col, 3-col, or horizontal photo showcase opening a swipeable fullscreen lightbox", DefaultBind: "custom"},
		{Type: "before_after", Label: "Before & After Slider", Category: "Conversion & Media", Description: "Interactive draggable split-image comparison slider for transformations and portfolios", DefaultBind: "custom"},
		{Type: "newsletter_card", Label: "Newsletter Sign-Up", Category: "Conversion & Media", Description: "Compact 1-line email signup card with incentive copy and instant confirmation", DefaultBind: "custom"},
		{Type: "brand_strip", Label: "Brand Strip", Category: "Conversion & Media", Description: "Horizontal Shop by Brand or partner logo pill scroller", DefaultBind: "custom"},
		{Type: "stats_counter", Label: "Stats Counter", Category: "Conversion & Media", Description: "Crisp 3-column metrics strip for trust, impact, members, or progress", DefaultBind: "custom"},
		{Type: "reviews_carousel", Label: "Reviews Carousel", Category: "Conversion & Media", Description: "Horizontal customer review and star-rating cards (verified badges shown only from WooCommerce)", DefaultBind: "woo:reviews"},
		{Type: "video_spotlight", Label: "Video Spotlight", Category: "Conversion & Media", Description: "Poster thumbnail with play badge opening YouTube, Vimeo, or hosted video safely", DefaultBind: "custom"},
		{Type: "search_bar", Label: "Live Search", Category: "Conversion & Media", Description: "Instant product and post search bar with optional barcode scanner", DefaultBind: "woo:search"},
		{Type: "cta_banner", Label: "Promo Card", Category: "Conversion & Media", Description: "Focused announcement or offer banner", DefaultBind: "custom"},

		// C. Content & Forms (10)
		{Type: "posts_feed", Label: "Blog / News Feed", Category: "Content & Forms", Description: "WordPress articles feed with category badges", DefaultBind: "wp:latest_posts"},
		{Type: "post_detail", Label: "Article Reader", Category: "Content & Forms", Description: "Distraction-free reading layout with Read Aloud audio and offline save", DefaultBind: "wp:post_current"},
		{Type: "profile_card", Label: "Customer Profile", Category: "Content & Forms", Description: "Account card, saved orders, wishlist, and preferences", DefaultBind: "wp:account"},
		{Type: "rich_text", Label: "Text & Paragraph", Category: "Content & Forms", Description: "Formatted heading and body copy", DefaultBind: "custom"},
		{Type: "feature_cards", Label: "Service / Feature Cards", Category: "Content & Forms", Description: "Structured service tiers or highlights", DefaultBind: "custom"},
		{Type: "booking_slots", Label: "Booking & Time Slots", Category: "Content & Forms", Description: "Interactive date strip, time-slot pills, and instant booking confirmation", DefaultBind: "custom"},
		{Type: "team_grid", Label: "Team / Experts Grid", Category: "Content & Forms", Description: "2-column or scrollable cards for stylists, doctors, coaches, speakers, or agents", DefaultBind: "custom"},
		{Type: "schedule_timeline", Label: "Schedule / Timeline", Category: "Content & Forms", Description: "Chronological vertical agenda for classes, conferences, syllabi, or process steps", DefaultBind: "custom"},
		{Type: "listing_cards", Label: "Listing & Property Cards", Category: "Content & Forms", Description: "Photo cards with price badge, save heart, location, and 3 key details for homes, autos, hotels, or services", DefaultBind: "custom"},
		{Type: "contact_form", Label: "Contact / Lead Form", Category: "Content & Forms", Description: "Clean mobile inquiry form with instant confirmation", DefaultBind: "custom"},
		{Type: "faq_accordion", Label: "Questions & Answers (FAQ)", Category: "Content & Forms", Description: "Expandable plain-English Q&A items", DefaultBind: "custom"},

		// D. Layout (7)
		{Type: "header", Label: "App Header", Category: "Layout", Description: "Clean mobile top bar with Standard, Search Header, and Editorial Masthead presets", DefaultBind: "custom"},
		{Type: "quick_action_grid", Label: "Quick Action Grid", Category: "Layout", Description: "Compact 4-column icon shortcut tiles for top categories, services, or quick tasks", DefaultBind: "custom"},
		{Type: "location_hours", Label: "Location & Hours", Category: "Layout", Description: "Address card, Open/Closed badge, hours table, Tap-to-Call, and Open in Maps", DefaultBind: "custom"},
		{Type: "trust_strip", Label: "Trust Strip", Category: "Layout", Description: "Compact shipping, returns, support hours, or guarantee icon row", DefaultBind: "custom"},
		{Type: "legal_links", Label: "Legal & Privacy Links", Category: "Layout", Description: "Store-compliant links to Privacy Policy, Terms, Refunds, Cookie Settings, and Delete Account", DefaultBind: "custom"},
		{Type: "spacer_divider", Label: "Thin Line & Space", Category: "Layout", Description: "Clean vertical breathing room (S / M / L) with optional thin divider line", DefaultBind: "custom"},
		{Type: "web_embed", Label: "Embed a WordPress Page", Category: "Layout", Description: "Displays a WordPress page (Elementor, Divi, or Block Editor) without website header or footer", DefaultBind: "wp:page_url"},
	}
}

// SectionPresetMeta describes one of the 18 zero-bloat 1-click ready-made Section Presets.
type SectionPresetMeta struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Blocks      []Block `json:"blocks"`
}

// BuiltInSectionPresets returns 18 pure-JSON 1-click ready-made native sections for "+ Add Section -> Ready-Made Packs".
func BuiltInSectionPresets() []SectionPresetMeta {
	return []SectionPresetMeta{
		{
			ID:          "hero-trust-bar",
			Name:        "Hero + Trust Bar",
			Category:    "Conversion",
			Description: "Editorial spotlight hero paired with shipping, warranty, and secure checkout guarantees",
			Blocks: []Block{
				{
					Type:        "hero_slider",
					Title:       "Crafted for Everyday Speed",
					DataBinding: "custom",
					StylePreset: "elevated",
					Visible:     true,
					Action:      TapAction{Type: "open_screen", Target: "shop"},
					Props:       map[string]any{"subtitle": "Curated products & stories synced natively from WordPress.", "cta_label": "Explore Collection", "badge": "Featured"},
				},
				{
					Type:        "trust_strip",
					Title:       "Store Guarantees",
					DataBinding: "custom",
					StylePreset: "minimal",
					Visible:     true,
					Action:      TapAction{Type: "none"},
					Props: map[string]any{"items": []map[string]any{
						{"icon": "truck", "label": "Fast Shipping", "sub": "Same-day dispatch"},
						{"icon": "shield", "label": "2-Year Warranty", "sub": "Easy returns"},
						{"icon": "lock", "label": "Secure Checkout", "sub": "Encrypted pay"},
					}},
				},
			},
		},
		{
			ID:          "flash-sale-product-row",
			Name:        "Flash Sale + Product Row",
			Category:    "Commerce",
			Description: "Live countdown promo strip followed directly by a 2-column quick-add product grid",
			Blocks: []Block{
				{
					Type:        "flash_sale_countdown",
					Title:       "Limited Flash Drop",
					DataBinding: "woo:on_sale",
					StylePreset: "elevated",
					Visible:     true,
					Action:      TapAction{Type: "open_screen", Target: "shop"},
					Props:       map[string]any{"subtitle": "Save 20% on featured picks before midnight", "badge": "FLASH SALE", "hours_remaining": 12, "cta_label": "Shop Sale"},
				},
				{
					Type:        "product_grid",
					Title:       "Sale Picks",
					DataBinding: "woo:on_sale",
					StylePreset: "minimal",
					Visible:     true,
					Action:      TapAction{Type: "open_product", Target: "product_detail"},
					Props:       map[string]any{"columns": 2, "limit": 4, "show_quick_add": true},
				},
			},
		},
		{
			ID:          "pricing-service-tiers",
			Name:        "Pricing & Service Tiers",
			Category:    "Services",
			Description: "Structured transparent service tiers paired with a direct consultation button",
			Blocks: []Block{
				{
					Type:        "feature_cards",
					Title:       "Transparent Plans",
					DataBinding: "custom",
					StylePreset: "elevated",
					Visible:     true,
					Action:      TapAction{Type: "open_screen", Target: "contact"},
					Props: map[string]any{"items": []map[string]string{
						{"title": "Essential Package", "meta": "$290", "desc": "Fast onboarding, core setup, and priority support."},
						{"title": "Studio Pro Package", "meta": "$790", "desc": "End-to-end launch sprint with custom polish and review."},
					}},
				},
				{
					Type:        "cta_banner",
					Title:       "Need a Custom Scope?",
					DataBinding: "custom",
					StylePreset: "minimal",
					Visible:     true,
					Action:      TapAction{Type: "open_screen", Target: "contact"},
					Props:       map[string]any{"subtitle": "Book a 15-minute discovery call directly in-app.", "cta_label": "Request Quote"},
				},
			},
		},
		{
			ID:          "testimonials-strip",
			Name:        "Testimonials Strip",
			Category:    "Social Proof",
			Description: "Verified customer reviews and highlight ratings in calm native cards",
			Blocks: []Block{
				{
					Type:        "feature_cards",
					Title:       "Loved by Customers",
					DataBinding: "custom",
					StylePreset: "editorial",
					Visible:     true,
					Action:      TapAction{Type: "none"},
					Props: map[string]any{"items": []map[string]string{
						{"title": "Instant Checkout Experience", "meta": "5.0 / 5 · Maya R.", "desc": "Browsing offline and reordering took less than ten seconds."},
						{"title": "Clean & Fast Native Feel", "meta": "5.0 / 5 · Daniel K.", "desc": "Feels like a flagship app with zero lag on older phones."},
					}},
				},
			},
		},
		{
			ID:          "lead-newsletter-card",
			Name:        "Lead / Newsletter Card",
			Category:    "Growth",
			Description: "Focused value proposition banner paired with a zero-friction mobile capture form",
			Blocks: []Block{
				{
					Type:        "cta_banner",
					Title:       "Join the Weekly Dispatch",
					DataBinding: "custom",
					StylePreset: "minimal",
					Visible:     true,
					Action:      TapAction{Type: "none"},
					Props:       map[string]any{"subtitle": "Early drops, subscriber guides, and zero spam.", "cta_label": "Free Updates"},
				},
				{
					Type:        "contact_form",
					Title:       "Quick Sign-Up",
					DataBinding: "custom",
					StylePreset: "minimal",
					Visible:     true,
					Action:      TapAction{Type: "submit_form", Target: "newsletter"},
					Props:       map[string]any{"button_label": "Subscribe", "fields": []string{"First Name", "Email"}},
				},
			},
		},
		{
			ID:          "faq-contact-block",
			Name:        "FAQ + Contact Form",
			Category:    "Support",
			Description: "Plain-English accordion answers followed by a direct support inquiry form",
			Blocks: []Block{
				{
					Type:        "faq_accordion",
					Title:       "Frequently Asked Questions",
					DataBinding: "custom",
					StylePreset: "minimal",
					Visible:     true,
					Action:      TapAction{Type: "none"},
					Props: map[string]any{"items": []map[string]string{
						{"q": "How quickly does support reply?", "a": "Our team responds within one business day directly to your email."},
						{"q": "Can I manage my account in-app?", "a": "Yes — update details, view orders, or delete your account anytime from Profile."},
					}},
				},
				{
					Type:        "contact_form",
					Title:       "Still Have a Question?",
					DataBinding: "custom",
					StylePreset: "minimal",
					Visible:     true,
					Action:      TapAction{Type: "submit_form", Target: "support"},
					Props:       map[string]any{"button_label": "Send Message", "fields": []string{"Name", "Email", "Question"}},
				},
			},
		},
		{
			ID:          "bento-collection-grid",
			Name:        "Featured Showcase Grid",
			Category:    "Featured Layout",
			Description: "1 main featured card paired with 2 stacked collection cards (adapts to 3-across on tablets)",
			Blocks: []Block{
				{
					Type:        "bento_grid",
					Title:       "Curated Collections",
					DataBinding: "woo:featured",
					StylePreset: "elevated",
					Visible:     true,
					Action:      TapAction{Type: "open_screen", Target: "shop"},
					Props: map[string]any{
						"subtitle": "Featured drops & everyday essentials",
						"primary_tile": map[string]any{
							"badge": "FEATURED",
							"title": "Workspace Studio",
							"meta":  "12 items · New",
							"photo": "keyboard",
						},
						"secondary_tiles": []map[string]any{
							{"badge": "AUDIO", "title": "Studio Sound", "meta": "$189", "photo": "headphones"},
							{"badge": "CRAFT", "title": "Morning Ritual", "meta": "$64", "photo": "pourover"},
						},
					},
				},
			},
		},
		{
			ID:          "pricing-faq-bundle",
			Name:        "Pricing Tiers + FAQ",
			Category:    "Conversion",
			Description: "Structured plan comparison cards paired with plain-English billing FAQ answers",
			Blocks: []Block{
				DefaultBlockForType("", "pricing_tiers", "Membership & Plans"),
				DefaultBlockForType("", "faq_accordion", "Plan & Billing FAQ"),
			},
		},
		{
			ID:          "booking-location-bundle",
			Name:        "Booking Slots + Hours",
			Category:    "Services",
			Description: "Interactive date and time-slot selector followed by studio address, hours, and directions",
			Blocks: []Block{
				DefaultBlockForType("", "booking_slots", "Reserve a Time Slot"),
				DefaultBlockForType("", "location_hours", "Location & Opening Hours"),
			},
		},
		{
			ID:          "team-reviews-bundle",
			Name:        "Experts Grid + Reviews",
			Category:    "Social Proof",
			Description: "Meet-the-team cards paired with verified customer testimonial carousel",
			Blocks: []Block{
				DefaultBlockForType("", "team_grid", "Meet Our Specialists"),
				DefaultBlockForType("", "reviews_carousel", "Client Reviews"),
			},
		},
		{
			ID:          "impact-stats-cta",
			Name:        "Impact Stats + Promo Banner",
			Category:    "Growth",
			Description: "3-column highlight metrics strip paired with a focused promo banner",
			Blocks: []Block{
				DefaultBlockForType("", "stats_counter", "By the Numbers"),
				DefaultBlockForType("", "cta_banner", "Ready to Get Started?"),
			},
		},
		{
			ID:          "event-agenda-speakers",
			Name:        "Agenda + Speakers Grid",
			Category:    "Events",
			Description: "Chronological event or class schedule followed by featured speakers or instructors",
			Blocks: []Block{
				DefaultBlockForType("", "schedule_timeline", "Today's Schedule"),
				DefaultBlockForType("", "team_grid", "Featured Speakers"),
			},
		},
		{
			ID:          "loyalty-referral-card",
			Name:        "Loyalty Pass + Referral Banner",
			Category:    "Retention",
			Description: "Digital member stamp pass paired with a shareable perks banner",
			Blocks: []Block{
				DefaultBlockForType("", "loyalty_card", "Member Rewards Pass"),
				{
					Type:        "cta_banner",
					Title:       "Invite a Friend, Earn $15",
					DataBinding: "custom",
					StylePreset: "elevated",
					Visible:     true,
					Action:      TapAction{Type: "open_screen", Target: "profile"},
					Props:       map[string]any{"subtitle": "Share your member code to unlock bonus stamps and instant perks.", "cta_label": "Share Pass"},
				},
			},
		},
		{
			ID:          "legal-trust-footer",
			Name:        "Trust Strip + Legal Links",
			Category:    "Compliance",
			Description: "Store guarantee badges paired with Privacy Policy, Terms, Refunds, and Cookie Settings",
			Blocks: []Block{
				DefaultBlockForType("", "trust_strip", "Our Guarantees"),
				DefaultBlockForType("", "legal_links", "Legal & Privacy"),
			},
		},
		{
			ID:          "video-story-spotlight",
			Name:        "Video + Editorial Story",
			Category:    "Media",
			Description: "Poster video spotlight paired with a calm editorial summary card",
			Blocks: []Block{
				DefaultBlockForType("", "video_spotlight", "Featured Film & Walkthrough"),
				{
					Type:        "rich_text",
					Title:       "Behind the Craft",
					DataBinding: "custom",
					StylePreset: "editorial",
					Visible:     true,
					Action:      TapAction{Type: "none"},
					Props:       map[string]any{"subtitle": "EDITORIAL STORY", "body": "Discover the people, materials, and daily craft behind our studio in this short behind-the-scenes feature."},
				},
			},
		},
		{
			ID:          "categories-showcase",
			Name:        "Categories Showcase",
			Category:    "Commerce",
			Description: "Clean page header paired with a 2-column visual category photo grid and subcategory drill-down",
			Blocks: []Block{
				{
					Type:        "header",
					Title:       "Collections",
					DataBinding: "custom",
					StylePreset: "minimal",
					Visible:     true,
					Action:      TapAction{Type: "none"},
					Props:       map[string]any{"subtitle": "Browse by department"},
				},
				DefaultBlockForType("", "category_grid", "Shop by Category"),
			},
		},
		{
			ID:          "lookbook-gallery",
			Name:        "Lookbook & Gallery",
			Category:    "Media",
			Description: "Swipeable photo gallery with fullscreen lightbox paired with a focused promo card",
			Blocks: []Block{
				DefaultBlockForType("", "image_gallery", "Season Lookbook"),
				{
					Type:        "cta_banner",
					Title:       "Shop the Featured Edit",
					DataBinding: "custom",
					StylePreset: "elevated",
					Visible:     true,
					Action:      TapAction{Type: "open_screen", Target: "shop"},
					Props:       map[string]any{"subtitle": "Every look photographed in-studio and stocked for fast dispatch.", "cta_label": "Browse Catalog"},
				},
			},
		},
		{
			ID:          "menu-booking-pack",
			Name:        "Menu & Booking Pack",
			Category:    "Services",
			Description: "Compact photo menu or treatment price list paired with a 1-line newsletter signup card",
			Blocks: []Block{
				DefaultBlockForType("", "menu_list", "Signature Menu & Treatments"),
				DefaultBlockForType("", "newsletter_card", "Weekly Specials & Priority Slots"),
			},
		},
	}
}

func isDangerousURLScheme(raw string) bool {
	var b strings.Builder
	b.Grow(len(raw))
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if c <= 0x20 || c == 0x7f {
			continue
		}
		if c >= 'A' && c <= 'Z' {
			c += 'a' - 'A'
		}
		b.WriteByte(c)
	}
	norm := b.String()
	return strings.HasPrefix(norm, "javascript:") ||
		strings.HasPrefix(norm, "vbscript:") ||
		strings.HasPrefix(norm, "data:") ||
		strings.HasPrefix(norm, "file:")
}

func extractURLScheme(raw string) (string, bool) {
	trimmed := strings.TrimSpace(raw)
	for i := 0; i < len(trimmed); i++ {
		c := trimmed[i]
		if c == ':' {
			if i == 0 {
				return "", false
			}
			return strings.ToLower(trimmed[:i]), true
		}
		if c == '/' || c == '?' || c == '#' {
			return "", false
		}
		isAlpha := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')
		isDigit := c >= '0' && c <= '9'
		if i == 0 {
			if !isAlpha {
				return "", false
			}
		} else if !isAlpha && !isDigit && c != '+' && c != '-' && c != '.' {
			return "", false
		}
	}
	return "", false
}

// validateSafeURL rejects dangerous URL schemes (javascript:, vbscript:, data:, file:) and
// enforces scheme allowlists appropriate for media fields vs interactive link targets.
func validateSafeURL(raw, fieldLabel string, allowActionSchemes, allowLocalAsset bool) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if isDangerousURLScheme(trimmed) {
		return ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Unsupported or unsafe URL scheme in %s.", fieldLabel),
			"Use a safe https:// URL (or a valid local asset / relative route).",
			false,
		)
	}
	scheme, hasScheme := extractURLScheme(trimmed)
	if !hasScheme {
		return nil
	}
	switch scheme {
	case "http", "https":
		return nil
	case "local-asset", "media":
		if allowLocalAsset {
			return nil
		}
	case "tel", "mailto", "sms", "legal":
		if allowActionSchemes {
			return nil
		}
	}
	return ipc.NewError(
		ipc.CodeInvalidArgument,
		fmt.Sprintf("Unsupported URL scheme %q in %s.", scheme, fieldLabel),
		"Use an https:// URL or an allowed app link scheme.",
		false,
	)
}

func validateBlockPropsURLs(props map[string]any, ctxLabel string) error {
	if len(props) == 0 {
		return nil
	}
	for k, v := range props {
		if err := validatePropsValueURLs(k, v, ctxLabel+"."+k); err != nil {
			return err
		}
	}
	return nil
}

func validatePropsValueURLs(key string, val any, pathLabel string) error {
	kl := strings.ToLower(strings.TrimSpace(key))
	switch typed := val.(type) {
	case string:
		switch kl {
		case "image_url", "video_url", "poster_url", "avatar_url", "logo_url", "before_image_url", "after_image_url":
			return validateSafeURL(typed, pathLabel, false, true)
		case "booking_url", "embed_url", "url", "href", "link_url", "cta_url", "cta_target", "path", "action_target", "target":
			return validateSafeURL(typed, pathLabel, true, false)
		}
		if strings.HasSuffix(kl, "_url") {
			return validateSafeURL(typed, pathLabel, false, true)
		}
		return nil
	case map[string]any:
		if kl == "brand_logos" {
			for subK, subV := range typed {
				if strVal, ok := subV.(string); ok {
					if err := validateSafeURL(strVal, pathLabel+"."+subK, false, true); err != nil {
						return err
					}
				}
			}
			return nil
		}
		for subK, subV := range typed {
			if err := validatePropsValueURLs(subK, subV, pathLabel+"."+subK); err != nil {
				return err
			}
		}
		return nil
	case map[string]string:
		if kl == "brand_logos" {
			for subK, subV := range typed {
				if err := validateSafeURL(subV, pathLabel+"."+subK, false, true); err != nil {
					return err
				}
			}
			return nil
		}
		for subK, subV := range typed {
			if err := validatePropsValueURLs(subK, subV, pathLabel+"."+subK); err != nil {
				return err
			}
		}
		return nil
	case []any:
		for idx, item := range typed {
			if err := validatePropsValueURLs(kl, item, fmt.Sprintf("%s[%d]", pathLabel, idx)); err != nil {
				return err
			}
		}
		return nil
	case []map[string]any:
		for idx, item := range typed {
			if err := validatePropsValueURLs(kl, item, fmt.Sprintf("%s[%d]", pathLabel, idx)); err != nil {
				return err
			}
		}
		return nil
	case []map[string]string:
		for idx, item := range typed {
			if err := validatePropsValueURLs(kl, item, fmt.Sprintf("%s[%d]", pathLabel, idx)); err != nil {
				return err
			}
		}
		return nil
	default:
		return nil
	}
}

func containsAnySecretInAny(v any) bool {
	if v == nil {
		return false
	}
	switch typed := v.(type) {
	case string:
		return ipc.ContainsAnySecret(typed)
	case map[string]any:
		for _, sub := range typed {
			if containsAnySecretInAny(sub) {
				return true
			}
		}
		return false
	case map[string]string:
		for _, sub := range typed {
			if ipc.ContainsAnySecret(sub) {
				return true
			}
		}
		return false
	case []any:
		for _, item := range typed {
			if containsAnySecretInAny(item) {
				return true
			}
		}
		return false
	case []string:
		for _, item := range typed {
			if ipc.ContainsAnySecret(item) {
				return true
			}
		}
		return false
	default:
		raw, err := json.Marshal(v)
		if err != nil {
			return false
		}
		return ipc.ContainsAnySecret(string(raw))
	}
}

func projectContainsAnySecret(p AppProject) bool {
	if ipc.ContainsAnySecret(p.Name) || ipc.ContainsAnySecret(p.Source.WPURL) || ipc.ContainsAnySecret(p.Source.SiteName) {
		return true
	}
	if containsAnySecretInAny(p.Theme) || containsAnySecretInAny(p.BottomTabs) || containsAnySecretInAny(p.Publish) {
		return true
	}
	if p.SystemScreens != nil && containsAnySecretInAny(p.SystemScreens) {
		return true
	}
	for _, scr := range p.Screens {
		if ipc.ContainsAnySecret(scr.Title) {
			return true
		}
		for _, blk := range scr.Blocks {
			if ipc.ContainsAnySecret(blk.Title) || ipc.ContainsAnySecret(blk.Action.Target) || containsAnySecretInAny(blk.Props) {
				return true
			}
		}
	}
	return false
}

const maxGoogleServicesJSONBytes = 256 * 1024 // 256 KiB

// ValidateGoogleServicesJSONFile validates that rawPath points to a local, non-symlink Firebase
// Android google-services.json file (<= 256 KiB, valid project_info + client JSON, zero private keys).
func ValidateGoogleServicesJSONFile(rawPath string) ([]byte, error) {
	cleaned, err := config.ValidateLocalFilePath(rawPath, ".json")
	if err != nil {
		return nil, err
	}
	fi, err := os.Lstat(cleaned)
	if err != nil {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Could not read google-services.json: %v", err), "Choose a valid Firebase google-services.json file.", false)
	}
	if fi.Size() <= 0 || fi.Size() > maxGoogleServicesJSONBytes {
		return nil, ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("google-services.json must be non-empty and at most 256 KB (got %d bytes).", fi.Size()),
			"Download the standard Firebase Android google-services.json file.",
			false,
		)
	}
	rawBytes, err := os.ReadFile(cleaned)
	if err != nil {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Could not read google-services.json: %v", err), "", false)
	}
	rawText := string(rawBytes)
	if ipc.ContainsWooAdminSecret(rawText) || strings.Contains(rawText, "-----BEGIN ") {
		return nil, ipc.NewError(
			ipc.CodeSecretRejected,
			"google-services.json contains a private key or WooCommerce admin secret and was blocked.",
			"Use only the Firebase Android client config (google-services.json), never a service-account private key.",
			false,
		)
	}
	var obj map[string]any
	if err := json.Unmarshal(rawBytes, &obj); err != nil || obj == nil {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "google-services.json must be a valid JSON object.", "Download a fresh google-services.json from Firebase Console.", false)
	}
	projInfo, okInfo := obj["project_info"].(map[string]any)
	clients, okClients := obj["client"].([]any)
	if !okInfo || len(projInfo) == 0 || !okClients || len(clients) == 0 {
		return nil, ipc.NewError(
			ipc.CodeInvalidArgument,
			"google-services.json does not look like a valid Firebase Android config (missing project_info or client).",
			"Download google-services.json from Firebase Console → Project Settings → Your Android App.",
			false,
		)
	}
	return rawBytes, nil
}

func validateBlockActionAndProps(b Block, screenID string) error {
	if ipc.ContainsAnySecret(b.Title) || ipc.ContainsAnySecret(b.Action.Target) || containsAnySecretInAny(b.Props) {
		return ipc.NewError(ipc.CodeSecretRejected, "Detected a private API key, token, or WooCommerce secret inside a block.", "Never place private keys or admin credentials inside app blocks.", false)
	}
	if isDangerousURLScheme(b.Action.Target) {
		return ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Unsupported or unsafe URL scheme in screen %q block %q action.target.", screenID, b.ID),
			"Use a safe https:// URL or valid screen/product target.",
			false,
		)
	}
	if strings.EqualFold(strings.TrimSpace(b.Action.Type), "open_url") {
		if err := validateSafeURL(b.Action.Target, fmt.Sprintf("screen %q block %q action.target", screenID, b.ID), true, false); err != nil {
			return err
		}
	}
	return validateBlockPropsURLs(b.Props, fmt.Sprintf("screen %q block %q props", screenID, b.ID))
}

func validateSystemScreensURLs(sys *SystemScreensConfig) error {
	if sys == nil {
		return nil
	}
	for idx, slide := range sys.Welcome.Slides {
		if err := validateSafeURL(slide.ImageURL, fmt.Sprintf("system_screens.welcome.slides[%d].image_url", idx), false, true); err != nil {
			return err
		}
	}
	legalItems := []struct {
		name string
		item LegalPolicyItem
	}{
		{"privacy", sys.Legal.Privacy},
		{"terms", sys.Legal.Terms},
		{"refunds", sys.Legal.Refunds},
		{"shipping", sys.Legal.Shipping},
		{"accessibility", sys.Legal.Accessibility},
		{"imprint", sys.Legal.Imprint},
	}
	for _, entry := range legalItems {
		if err := validateSafeURL(entry.item.PublicURL, fmt.Sprintf("system_screens.legal.%s.public_url", entry.name), false, false); err != nil {
			return err
		}
	}
	return nil
}

// ValidateProject checks an AppProject for required fields, canonical screen/block IDs, safe URLs, and forbidden secrets.
func ValidateProject(p *AppProject) error {
	if p == nil {
		return ipc.NewError(ipc.CodeInvalidArgument, "Project payload is empty.", "", false)
	}
	if strings.TrimSpace(p.Name) == "" {
		return ipc.NewError(ipc.CodeInvalidArgument, "App name cannot be empty.", "Give your mobile app a short name.", false)
	}
	if ipc.ContainsWooAdminSecret(p.Source.WPURL) {
		return ipc.NewError(ipc.CodeSecretRejected, "WooCommerce Admin keys (ck_/cs_) cannot be saved in app settings.", "Use WooCommerce Store API (/wp-json/wc/store/v1/) instead.", false)
	}
	if strings.TrimSpace(p.Source.WPURL) != "" {
		normURL, urlErr := wpbridge.NormalizeSiteURL(p.Source.WPURL)
		if urlErr != nil {
			return urlErr
		}
		p.Source.WPURL = normURL
	}
	if len(p.Screens) == 0 {
		return ipc.NewError(ipc.CodeInvalidArgument, "An app must contain at least one screen.", "Add a Home screen before saving.", false)
	}
	seenScreens := make(map[string]bool, len(p.Screens))
	for i := range p.Screens {
		rawID := strings.TrimSpace(p.Screens[i].ID)
		if rawID == "" {
			return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Screen #%d is missing an id.", i+1), "", false)
		}
		if IsReservedScreenID(rawID) {
			return ipc.NewError(ipc.CodeInvalidArgument, "Screen names starting with '_' or '+' and reserved routes like '_layout' or 'index' cannot be used.", "Rename or remove the reserved screen.", false)
		}
		canonID := sanitizeScreenID(rawID)
		if canonID == "" || IsReservedScreenID(canonID) {
			return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Screen id %q is invalid or reserved.", rawID), "Choose a valid alphanumeric screen id.", false)
		}
		if seenScreens[canonID] {
			return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Duplicate screen id %q.", canonID), "Each screen must have a unique id.", false)
		}
		seenScreens[canonID] = true
		p.Screens[i].ID = canonID

		seenBlocks := make(map[string]bool, len(p.Screens[i].Blocks))
		for _, b := range p.Screens[i].Blocks {
			bid := strings.TrimSpace(b.ID)
			if bid != "" {
				if seenBlocks[bid] {
					return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Duplicate block id %q on screen %q.", bid, canonID), "Each block on a screen must have a unique id.", false)
				}
				seenBlocks[bid] = true
			}
			if err := validateBlockActionAndProps(b, canonID); err != nil {
				return err
			}
		}
	}
	for i := range p.BottomTabs {
		if ipc.ContainsWooAdminSecret(p.BottomTabs[i].Label) || ipc.ContainsWooAdminSecret(p.BottomTabs[i].ActionTarget) {
			return ipc.NewError(ipc.CodeSecretRejected, "Detected WooCommerce ck_/cs_ secret inside a navigation tab.", "Remove admin credentials from navigation tabs.", false)
		}
		at := strings.ToLower(strings.TrimSpace(p.BottomTabs[i].ActionType))
		switch at {
		case "", "screen":
			p.BottomTabs[i].ActionType = ""
		case "open_drawer":
			p.BottomTabs[i].ActionType = "open_drawer"
		case "open_url":
			p.BottomTabs[i].ActionType = "open_url"
			target := strings.TrimSpace(p.BottomTabs[i].ActionTarget)
			if err := validateSafeURL(target, fmt.Sprintf("bottom_tabs[%d].action_target", i), true, false); err != nil {
				return err
			}
			p.BottomTabs[i].ActionTarget = target
		default:
			p.BottomTabs[i].ActionType = ""
		}
	}
	p.Theme = NormalizeThemeConfig(p.Theme)
	if ipc.ContainsWooAdminSecret(p.Theme.DrawerLogoURL) {
		return ipc.NewError(ipc.CodeSecretRejected, "Detected WooCommerce ck_/cs_ secret inside drawer logo URL.", "Remove admin credentials from theme settings.", false)
	}
	if err := validateSafeURL(p.Theme.DrawerLogoURL, "theme.drawer_logo_url", false, true); err != nil {
		return err
	}
	for i, item := range p.Theme.DrawerItems {
		if ipc.ContainsWooAdminSecret(item.Label) || ipc.ContainsWooAdminSecret(item.Target) {
			return ipc.NewError(ipc.CodeSecretRejected, "Detected WooCommerce ck_/cs_ secret inside a navigation drawer item.", "Remove admin credentials from navigation items.", false)
		}
		if err := validateSafeURL(item.Target, fmt.Sprintf("theme.drawer_items[%d].target", i), true, false); err != nil {
			return err
		}
	}
	if err := validateSystemScreensURLs(p.SystemScreens); err != nil {
		return err
	}
	if err := validateSafeOptionalURL(p.Publish.SupportChatURL, "publish.support_chat_url"); err != nil {
		return err
	}
	if err := validateSafeOptionalURL(p.Publish.IOSAppStoreURL, "publish.ios_app_store_url"); err != nil {
		return err
	}
	if gsPath := strings.TrimSpace(p.Publish.GoogleServicesJSONPath); gsPath != "" {
		if _, err := ValidateGoogleServicesJSONFile(gsPath); err != nil {
			return err
		}
	}
	if projectContainsAnySecret(*p) {
		return ipc.NewError(ipc.CodeSecretRejected, "Detected a private API key, token, or WooCommerce admin secret in app settings.", "Remove private keys, tokens, and admin credentials before saving.", false)
	}
	return nil
}

// validateSafeOptionalURL validates an optional external http(s) URL (blocking javascript:/data:/vbscript:/file:,
// embedded userinfo credentials, and sensitive query-string credentials).
func validateSafeOptionalURL(raw, fieldLabel string) error {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return nil
	}
	if err := validateSafeURL(trimmed, fieldLabel, false, false); err != nil {
		return err
	}
	scheme, hasScheme := extractURLScheme(trimmed)
	if !hasScheme || (scheme != "http" && scheme != "https") {
		return ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("%s must start with https:// or http://.", fieldLabel),
			"Enter a full https:// URL (e.g. https://tawk.to/chat/...).",
			false,
		)
	}
	u, err := url.Parse(trimmed)
	if err != nil || u == nil || strings.TrimSpace(u.Hostname()) == "" {
		return ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("%s is not a valid URL.", fieldLabel),
			"Enter a full https:// URL.",
			false,
		)
	}
	if u.User != nil {
		return ipc.NewError(
			ipc.CodeSecretRejected,
			fmt.Sprintf("%s must not include embedded username/password credentials.", fieldLabel),
			"Remove user:pass@ credentials from the URL.",
			false,
		)
	}
	sensitiveQueryKeys := map[string]bool{
		"api_key": true, "apikey": true, "token": true, "secret": true,
		"password": true, "auth": true, "key": true,
		"consumer_key": true, "consumer_secret": true,
		"access_token": true, "refresh_token": true,
	}
	for qk := range u.Query() {
		if sensitiveQueryKeys[strings.ToLower(strings.TrimSpace(qk))] {
			return ipc.NewError(
				ipc.CodeSecretRejected,
				fmt.Sprintf("%s contains a sensitive query parameter (%s).", fieldLabel, qk),
				"Remove API keys, tokens, or secrets from the URL query string.",
				false,
			)
		}
	}
	return nil
}

// DefaultBlockForType returns a well-formed default visual block for a given type.
func DefaultBlockForType(id, blockType, title string) Block {
	if strings.TrimSpace(title) == "" {
		for _, item := range BuiltInBlockCatalog() {
			if item.Type == blockType {
				title = item.Label
				break
			}
		}
		if title == "" {
			title = "New Block"
		}
	}
	b := Block{
		ID:          id,
		Type:        blockType,
		Title:       title,
		DataBinding: "custom",
		StylePreset: "minimal",
		Visible:     true,
		Action:      TapAction{Type: "none"},
		Props:       map[string]any{},
	}
	switch blockType {
	case "cart_summary":
		b.DataBinding = "woo:cart"
	case "hero_slider":
		b.Props = map[string]any{"subtitle": "Curated native mobile experience synced from WordPress", "cta_label": "Explore Now", "badge": "Featured"}
		b.Action = TapAction{Type: "open_screen", Target: "shop"}
	case "bento_grid":
		b.DataBinding = "woo:featured"
		b.StylePreset = "elevated"
		b.Action = TapAction{Type: "open_screen", Target: "shop"}
		b.Props = map[string]any{
			"subtitle": "Featured collections & curated drops",
			"primary_tile": map[string]any{
				"badge": "FEATURED",
				"title": "Workspace Studio",
				"meta":  "12 items · New",
				"photo": "keyboard",
			},
			"secondary_tiles": []map[string]any{
				{"badge": "AUDIO", "title": "Studio Sound", "meta": "$189", "photo": "headphones"},
				{"badge": "CRAFT", "title": "Morning Ritual", "meta": "$64", "photo": "pourover"},
			},
		}
	case "flash_sale_countdown":
		b.DataBinding = "woo:on_sale"
		b.Props = map[string]any{"subtitle": "Extra 20% off studio essentials · Ends tonight", "badge": "FLASH SALE", "hours_remaining": 14, "cta_label": "Shop Deal"}
		b.Action = TapAction{Type: "open_screen", Target: "shop"}
	case "category_strip":
		b.DataBinding = "woo:categories"
		b.Action = TapAction{Type: "open_screen", Target: "shop"}
	case "category_grid":
		b.DataBinding = "woo:categories"
		b.Action = TapAction{Type: "open_screen", Target: "shop"}
		b.Props = map[string]any{
			"columns":            2,
			"card_style":         "photo_overlay",
			"show_count":         true,
			"show_subcategories": true,
		}
	case "image_gallery":
		b.DataBinding = "custom"
		b.StylePreset = "minimal"
		b.Props = map[string]any{
			"layout": "grid_2",
			"aspect": "square",
			"items": []map[string]any{
				{"photo": "hero-desk", "caption": "Studio Desk Collection"},
				{"photo": "keyboard", "caption": "Precision Tactile Craft"},
				{"photo": "headphones", "caption": "Acoustic Focus Series"},
				{"photo": "pourover", "caption": "Morning Ritual Pieces"},
			},
		}
	case "menu_list":
		b.DataBinding = "custom"
		b.StylePreset = "minimal"
		b.Props = map[string]any{
			"show_photos":   true,
			"button_action": "quick_add",
			"items": []map[string]any{
				{"title": "Signature Pour-Over Flight", "price": "$14", "tag": "15 min", "desc": "Three single-origin seasonal roasts brewed tableside.", "photo": "pourover"},
				{"title": "Artisan Sourdough Tartine", "price": "$16", "tag": "Vegan", "desc": "Whipped cashew ricotta, roasted figs, and thyme honey.", "photo": "restaurant"},
				{"title": "Botanical Scalp & Glow Ritual", "price": "$85", "tag": "45 min", "desc": "Deep steam infusion with cold-pressed rosemary oil.", "photo": "salon"},
			},
		}
	case "newsletter_card":
		b.DataBinding = "custom"
		b.StylePreset = "elevated"
		b.Action = TapAction{Type: "submit_form", Target: "newsletter"}
		b.Props = map[string]any{
			"incentive":    "Get 10% off your first order & early access to new drops.",
			"button_label": "Subscribe",
			"card_style":   "soft_tint",
		}
	case "order_status_card":
		b.DataBinding = "woo:orders"
		b.StylePreset = "elevated"
		b.Props = map[string]any{
			"show_on_home":  true,
			"label":         "Active Order",
			"preview_state": "processing",
		}
	case "before_after":
		b.DataBinding = "custom"
		b.StylePreset = "elevated"
		b.Props = map[string]any{
			"before_photo": "salon",
			"after_photo":  "editorial",
			"before_label": "Before",
			"after_label":  "After",
			"caption":      "Drag the handle left or right to compare results.",
		}
	case "product_grid":
		b.DataBinding = "woo:featured"
		b.Props = map[string]any{"columns": 2, "limit": 4, "show_quick_add": true}
		b.Action = TapAction{Type: "open_product", Target: "product_detail"}
	case "product_detail":
		b.DataBinding = "woo:product_current"
		b.Props = map[string]any{"show_histogram": true, "show_variants": true, "show_wishlist": true}
		b.Action = TapAction{Type: "add_to_cart", Target: "cart"}
	case "search_bar":
		b.DataBinding = "woo:search"
		b.Props = map[string]any{"enable_barcode": false, "recent_searches": []string{"Keyboard", "Headphones", "Pour-Over"}}
		b.Action = TapAction{Type: "open_product", Target: "product_detail"}
	case "posts_feed":
		b.DataBinding = "wp:latest_posts"
		b.Props = map[string]any{"limit": 4, "show_excerpt": true}
		b.Action = TapAction{Type: "open_post", Target: "post_detail"}
	case "post_detail":
		b.DataBinding = "wp:post_current"
		b.Props = map[string]any{"enable_tts": true, "show_font_controls": true, "show_ugc_report": true}
	case "profile_card":
		b.DataBinding = "wp:account"
		b.Props = map[string]any{"enable_biometric": false, "show_reorder": true, "show_offline_saved": true, "show_delete_account": true}
	case "cta_banner":
		b.Props = map[string]any{"subtitle": "Free shipping on orders over $75 · Fast local pickup", "cta_label": "View Offer"}
		b.Action = TapAction{Type: "open_screen", Target: "shop"}
	case "contact_form":
		b.Props = map[string]any{"button_label": "Send Inquiry", "fields": []string{"Name", "Email", "Message"}}
		b.Action = TapAction{Type: "submit_form", Target: "contact"}
	case "faq_accordion":
		b.Props = map[string]any{"items": []map[string]string{
			{"q": "How fast do orders ship?", "a": "Orders placed before 2 PM dispatch the same business day."},
			{"q": "Does the app work offline?", "a": "Yes — recently viewed products and articles stay cached on your phone."},
		}}
	case "feature_cards":
		b.Props = map[string]any{"items": []map[string]string{
			{"title": "Brand & Mobile Sprint", "meta": "$490 · 5 days", "desc": "Polished native layouts tailored to your brand."},
			{"title": "Site Speed Tune-Up", "meta": "$190 · 48 hrs", "desc": "Faster page loads, image optimization, and mobile caching."},
		}}
	case "rich_text":
		b.Props = map[string]any{"body": "Crafted with calm typography, thumb-friendly navigation, and instant offline caching."}
	case "web_embed":
		b.DataBinding = "wp:page_url"
		b.Props = map[string]any{"path": "/about", "hide_chrome": true}
	case "checkout_handoff":
		b.DataBinding = "woo:checkout"
		b.Props = map[string]any{"button_label": "Proceed to Secure Checkout", "note": "Secure checkout with full card, wallet & coupon support."}
		b.Action = TapAction{Type: "open_url", Target: "/checkout"}
	case "announcement_bar":
		b.Props = map[string]any{"message": "Free shipping over $75 · SAVE10", "code": "SAVE10", "dismissible": true}
		b.Action = TapAction{Type: "open_screen", Target: "shop"}
	case "product_carousel":
		b.DataBinding = "woo:featured"
		b.Props = map[string]any{"mode": "featured", "limit": 6, "hide_when_empty": true}
		b.Action = TapAction{Type: "open_product", Target: "product_detail"}
	case "stories_bar":
		b.Props = map[string]any{
			"stories": []map[string]any{
				{"id": "s1", "label": "New Drops", "badge": "NEW", "headline": "Winter Studio Collection", "subtitle": "Fresh tactile desk essentials.", "cta_label": "Shop Now", "target": "shop", "color": "#0284C7"},
				{"id": "s2", "label": "Flash Sale", "badge": "20% OFF", "headline": "48-Hour Studio Deals", "subtitle": "Save up to 20% on favorites.", "cta_label": "Shop Sale", "target": "shop", "color": "#E11D48"},
				{"id": "s3", "label": "Lookbook", "badge": "CURATED", "headline": "Calm Workspace Guide", "subtitle": "Minimal setups built for focus.", "cta_label": "Explore", "target": "shop", "color": "#0D9488"},
			},
		}
	case "tabbed_feed":
		b.DataBinding = "woo:featured"
		b.Props = map[string]any{"feed_kind": "products", "tabs": []string{"All", "Desk", "Audio", "Home"}, "limit": 4}
		b.Action = TapAction{Type: "open_product", Target: "product_detail"}
	case "promo_banner_grid":
		b.Props = map[string]any{
			"layout": "2-up",
			"banners": []map[string]any{
				{"badge": "LIMITED", "title": "Desk Essentials", "subtitle": "Up to 25% off", "cta": "Shop", "photo": "keyboard"},
				{"badge": "SPONSOR", "title": "Studio Audio", "subtitle": "Free 2-day shipping", "cta": "Explore", "photo": "headphones"},
			},
		}
		b.Action = TapAction{Type: "open_screen", Target: "shop"}
	case "brand_strip":
		b.Props = map[string]any{"brands": []string{"Nordic", "Kova", "Aether", "Loom", "Solis", "Vela"}}
		b.Action = TapAction{Type: "open_screen", Target: "shop"}
	case "reviews_carousel":
		b.DataBinding = "woo:reviews"
		b.Props = map[string]any{
			"style": "card",
			"limit": 6,
		}
	case "video_spotlight":
		b.Props = map[string]any{
			"video_url": "",
			"duration":  "1:45",
			"subtitle":  "Watch a quick behind-the-scenes walkthrough",
			"badge":     "VIDEO",
		}
		b.Action = TapAction{Type: "open_screen", Target: "home"}
	case "trust_strip":
		b.Props = map[string]any{
			"items": []map[string]any{
				{"icon": "truck", "label": "Free Shipping", "sub": "Over $75"},
				{"icon": "shield", "label": "30-Day Returns", "sub": "Hassle-free"},
				{"icon": "clock", "label": "Support 9-6", "sub": "Live chat"},
			},
		}
	case "spacer_divider":
		b.Props = map[string]any{"size": "md", "show_divider": true}
	case "pricing_tiers":
		b.StylePreset = "elevated"
		b.Props = map[string]any{
			"subtitle": "Transparent plans — cancel or switch anytime",
			"tiers": []map[string]any{
				{
					"name":      "Essential",
					"price":     "$29",
					"cycle":     "/month",
					"badge":     "STARTER",
					"featured":  false,
					"features":  []string{"Full mobile access", "Instant booking & updates", "Priority email support"},
					"cta_label": "Choose Essential",
				},
				{
					"name":      "Pro All-Access",
					"price":     "$59",
					"cycle":     "/month",
					"badge":     "MOST POPULAR",
					"featured":  true,
					"features":  []string{"Unlimited sessions & perks", "Guest pass included monthly", "VIP early access & concierge"},
					"cta_label": "Join Pro",
				},
			},
		}
	case "booking_slots":
		b.StylePreset = "elevated"
		b.Action = TapAction{Type: "submit_form", Target: "booking"}
		b.Props = map[string]any{
			"subtitle":      "Pick a day and available slot — instant confirmation",
			"service_label": "45-Min Session",
			"dates":         []string{"Today", "Tomorrow", "Thu 14", "Fri 15", "Sat 16"},
			"slots":         []string{"9:30 AM", "11:00 AM", "1:30 PM", "3:00 PM", "4:30 PM", "6:00 PM"},
			"button_label":  "Confirm Reservation",
			"booking_url":   "",
		}
	case "team_grid":
		b.Props = map[string]any{
			"layout": "grid",
			"members": []map[string]any{
				{"name": "Dr. Elena Vance", "role": "Lead Specialist", "meta": "4.9★ · 12 yrs", "initials": "EV"},
				{"name": "Marcus Thorne", "role": "Senior Director", "meta": "4.9★ · 9 yrs", "initials": "MT"},
				{"name": "Nadia Chen", "role": "Client Advisor", "meta": "5.0★ · 8 yrs", "initials": "NC"},
				{"name": "Jordan Park", "role": "Program Coach", "meta": "4.8★ · 7 yrs", "initials": "JP"},
			},
		}
	case "location_hours":
		b.Props = map[string]any{
			"status_label": "Open Now",
			"is_open":      true,
			"address":      "420 Market St, Suite 300, San Francisco, CA",
			"phone":        "+1 (415) 555-0192",
			"map_query":    "420 Market St San Francisco CA",
			"hours": []map[string]string{
				{"day": "Mon – Fri", "time": "8:30 AM – 7:00 PM"},
				{"day": "Saturday", "time": "9:00 AM – 5:00 PM"},
				{"day": "Sunday", "time": "10:00 AM – 3:00 PM"},
			},
		}
	case "stats_counter":
		b.StylePreset = "elevated"
		b.Props = map[string]any{
			"items": []map[string]string{
				{"value": "12K+", "label": "Members", "sub": "Active community"},
				{"value": "4.9★", "label": "Rating", "sub": "1,400+ reviews"},
				{"value": "24h", "label": "Response", "sub": "Direct support"},
			},
		}
	case "loyalty_card":
		b.StylePreset = "elevated"
		b.Props = map[string]any{
			"program_name":  "Studio Rewards Pass",
			"tier":          "GOLD MEMBER",
			"points_label":  "480 pts",
			"stamps_filled": 6,
			"stamps_total":  8,
			"reward_label":  "2 more visits until a complimentary reward",
			"code":          "VIP20",
			"cta_label":     "Copy Code",
		}
	case "schedule_timeline":
		b.Props = map[string]any{
			"subtitle": "Live chronological lineup",
			"items": []map[string]string{
				{"time": "09:00 AM", "title": "Opening Welcome & Check-In", "meta": "Main Hall · Coffee & badges", "tag": "LIVE"},
				{"time": "10:30 AM", "title": "Core Workshop & Guided Session", "meta": "Studio A · 60 min", "tag": "FEATURED"},
				{"time": "01:00 PM", "title": "Deep Dive & Live Q&A", "meta": "Room 204 · Interactive", "tag": "SESSION"},
				{"time": "03:30 PM", "title": "Closing Showcase & Networking", "meta": "Terrace Lounge", "tag": "SOCIAL"},
			},
		}
	case "legal_links":
		b.Props = map[string]any{
			"subtitle":              "Transparent privacy, terms, and account controls",
			"show_privacy":          true,
			"show_terms":            true,
			"show_refunds":          true,
			"show_accessibility":    true,
			"show_cookie_settings":  true,
			"show_delete_account":   true,
		}
	case "quick_action_grid":
		b.Action = TapAction{Type: "open_screen", Target: "shop"}
		b.Props = map[string]any{
			"columns": 4,
			"items": []map[string]string{
				{"label": "Flash Deals", "icon": "tag", "target": "shop"},
				{"label": "Track Order", "icon": "truck", "target": "profile"},
				{"label": "Rewards", "icon": "gift", "target": "profile"},
				{"label": "Support", "icon": "message-circle", "target": "contact"},
			},
		}
	case "listing_cards":
		b.StylePreset = "elevated"
		b.Action = TapAction{Type: "open_screen", Target: "contact"}
		b.Props = map[string]any{
			"subtitle": "Verified featured listings",
			"layout":   "stack",
			"items": []map[string]any{
				{
					"title":    "Skyline Glass Penthouse",
					"price":    "$1,280,000",
					"badge":    "FEATURED",
					"location": "Pacific Heights · San Francisco",
					"specs":    []string{"3 Beds", "2.5 Baths", "2,140 sqft"},
					"photo":    "realestate",
				},
				{
					"title":    "Sunlit Courtyard Residence",
					"price":    "$3,450/mo",
					"badge":    "NEW",
					"location": "Marina District · Available Now",
					"specs":    []string{"2 Beds", "2 Baths", "1,380 sqft"},
					"photo":    "travel",
				},
			},
		}
	}
	return b
}
