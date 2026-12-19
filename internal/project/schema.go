package project

import (
	"fmt"
	"strings"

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

// BottomTab maps a native mobile bottom tab to a Screen ID.
type BottomTab struct {
	ScreenID string `json:"screen_id"`
	Label    string `json:"label"`
	Icon     string `json:"icon"`
}

// ThemeConfig defines the visual personality of the generated native mobile app.
type ThemeConfig struct {
	PrimaryHex  string `json:"primary_hex"`             // Default Mint Cyan #0284C7
	DarkHex     string `json:"dark_hex"`                // Default Electric Sky #38BDF8
	Mode        string `json:"mode"`                    // "light", "dark", "system"
	FontPreset  string `json:"font_preset"`             // "Inter Clean", "Editorial Serif", "Geometric Sans"
	Radius      string `json:"radius"`                  // "sharp", "soft", "pill"
	TabBarStyle string `json:"tab_bar_style,omitempty"` // "standard", "floating_pill", "top_line"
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
	BottomTabs        []BottomTab      `json:"bottom_tabs"`
	Screens           []Screen         `json:"screens"`
	CreatedAt         string           `json:"created_at"`
	UpdatedAt         string           `json:"updated_at"`
	ExpectedUpdatedAt string           `json:"expected_updated_at,omitempty"`
}

// SnapshotMeta describes a saved project snapshot for 1-click Undo / Restore.
type SnapshotMeta struct {
	ID        string `json:"id"`
	AppSlug   string `json:"app_slug"`
	Label     string `json:"label"`
	Auto      bool   `json:"auto"`
	CreatedAt string `json:"created_at"`
	SizeBytes int64  `json:"size_bytes"`
}

// BlockCatalogItem describes a built-in draggable offline visual block.
type BlockCatalogItem struct {
	Type        string `json:"type"`
	Label       string `json:"label"`
	Category    string `json:"category"` // "Commerce", "Conversion & Media", "Content & Forms", "Layout"
	Description string `json:"description"`
	DefaultBind string `json:"default_bind"`
}

// BuiltInBlockCatalog returns all 29 pure-JSON offline visual blocks organized across 4 calm categories.
func BuiltInBlockCatalog() []BlockCatalogItem {
	return []BlockCatalogItem{
		// A. Commerce (10)
		{Type: "hero_slider", Label: "Hero Banner", Category: "Commerce", Description: "Editorial spotlight card with call-to-action", DefaultBind: "custom"},
		{Type: "bento_grid", Label: "Bento Collection Grid", Category: "Commerce", Description: "1 tall primary feature tile + 2 stacked tiles (3-across on Tablet/Fold)", DefaultBind: "woo:featured"},
		{Type: "category_strip", Label: "Category Strip", Category: "Commerce", Description: "Thumb-scrollable category filter pills", DefaultBind: "woo:categories"},
		{Type: "product_grid", Label: "Product Grid", Category: "Commerce", Description: "2-column native product cards with Quick Add", DefaultBind: "woo:featured"},
		{Type: "product_carousel", Label: "Product Carousel", Category: "Commerce", Description: "Horizontal swipeable product row (featured, newest, on sale, or recently viewed)", DefaultBind: "woo:featured"},
		{Type: "tabbed_feed", Label: "Tabbed Feed", Category: "Commerce", Description: "Inline category filter tabs switching live products or posts in place", DefaultBind: "woo:featured"},
		{Type: "flash_sale_countdown", Label: "Flash Sale Countdown", Category: "Commerce", Description: "Live countdown timer strip with promo badge and tap action", DefaultBind: "woo:on_sale"},
		{Type: "product_detail", Label: "Product Detail", Category: "Commerce", Description: "Gallery, price, description, and sticky Add to Cart", DefaultBind: "woo:product_current"},
		{Type: "cart_summary", Label: "Cart & Totals", Category: "Commerce", Description: "Line items, free-shipping bar, quantity stepper, and subtotal", DefaultBind: "woo:cart"},
		{Type: "checkout_handoff", Label: "Safe Checkout", Category: "Commerce", Description: "Hybrid authenticated WooCommerce checkout button", DefaultBind: "woo:checkout"},

		// B. Conversion & Media (8)
		{Type: "announcement_bar", Label: "Announcement Bar", Category: "Conversion & Media", Description: "Compact top promo or free-shipping ticker bar with optional code", DefaultBind: "custom"},
		{Type: "stories_bar", Label: "Stories Bar", Category: "Conversion & Media", Description: "Circular highlight bubbles opening a tap-through promo story modal", DefaultBind: "custom"},
		{Type: "promo_banner_grid", Label: "Promo Banner Grid", Category: "Conversion & Media", Description: "1-up or 2-up visual promo banner or self-hosted sponsor ad slot", DefaultBind: "custom"},
		{Type: "brand_strip", Label: "Brand Strip", Category: "Conversion & Media", Description: "Horizontal Shop by Brand or partner logo pill scroller", DefaultBind: "custom"},
		{Type: "reviews_carousel", Label: "Reviews Carousel", Category: "Conversion & Media", Description: "Horizontal customer review and star-rating cards (verified badges shown only from WooCommerce)", DefaultBind: "woo:reviews"},
		{Type: "video_spotlight", Label: "Video Spotlight", Category: "Conversion & Media", Description: "Poster thumbnail with play badge opening YouTube or hosted MP4 safely", DefaultBind: "custom"},
		{Type: "search_bar", Label: "Live Search", Category: "Conversion & Media", Description: "Instant product and post search bar with optional barcode scanner", DefaultBind: "woo:search"},
		{Type: "cta_banner", Label: "Promo / CTA Card", Category: "Conversion & Media", Description: "Focused announcement or offer banner", DefaultBind: "custom"},

		// C. Content & Forms (7)
		{Type: "posts_feed", Label: "Blog / News Feed", Category: "Content & Forms", Description: "WordPress articles feed with category badges", DefaultBind: "wp:latest_posts"},
		{Type: "post_detail", Label: "Article Reader", Category: "Content & Forms", Description: "Distraction-free native reading layout with TTS and offline save", DefaultBind: "wp:post_current"},
		{Type: "profile_card", Label: "Customer Profile", Category: "Content & Forms", Description: "Account card, saved orders, wishlist, and preferences", DefaultBind: "wp:account"},
		{Type: "rich_text", Label: "Rich Text", Category: "Content & Forms", Description: "Formatted heading and body copy", DefaultBind: "custom"},
		{Type: "feature_cards", Label: "Service / Feature Cards", Category: "Content & Forms", Description: "Structured service tiers or highlights", DefaultBind: "custom"},
		{Type: "contact_form", Label: "Contact / Lead Form", Category: "Content & Forms", Description: "Clean mobile inquiry form with instant confirmation", DefaultBind: "custom"},
		{Type: "faq_accordion", Label: "FAQ Accordion", Category: "Content & Forms", Description: "Expandable plain-English Q&A items", DefaultBind: "custom"},

		// D. Layout (4)
		{Type: "header", Label: "App Header", Category: "Layout", Description: "Clean mobile top bar with brand title and action button", DefaultBind: "custom"},
		{Type: "trust_strip", Label: "Trust Strip", Category: "Layout", Description: "Compact shipping, returns, support hours, or guarantee icon row", DefaultBind: "custom"},
		{Type: "spacer_divider", Label: "Spacer / Divider", Category: "Layout", Description: "Clean vertical breathing room (S / M / L) with optional hairline divider", DefaultBind: "custom"},
		{Type: "web_embed", Label: "Clean Web Page Block", Category: "Layout", Description: "Renders static Elementor/Divi pages without site header/footer", DefaultBind: "wp:page_url"},
	}
}

// SectionPresetMeta describes one of the 7 zero-bloat 1-click ready-made Section Presets.
type SectionPresetMeta struct {
	ID          string  `json:"id"`
	Name        string  `json:"name"`
	Category    string  `json:"category"`
	Description string  `json:"description"`
	Blocks      []Block `json:"blocks"`
}

// BuiltInSectionPresets returns 7 pure-JSON 1-click ready-made native sections for "+ Add Block -> Section Presets".
func BuiltInSectionPresets() []SectionPresetMeta {
	return []SectionPresetMeta{
		{
			ID:          "hero-trust-bar",
			Name:        "Hero + Trust Bar",
			Category:    "Conversion",
			Description: "Editorial spotlight hero paired with shipping, warranty, and native speed guarantees",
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
					Type:        "feature_cards",
					Title:       "Why Shop With Us",
					DataBinding: "custom",
					StylePreset: "compact",
					Visible:     true,
					Action:      TapAction{Type: "none"},
					Props: map[string]any{"items": []map[string]string{
						{"title": "Same-Day Dispatch", "meta": "Verified", "desc": "Orders placed before 2 PM ship the same business day."},
						{"title": "Direct Secure Checkout", "meta": "Encrypted", "desc": "100% authentic WooCommerce checkout with all local gateways."},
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
			Description: "Structured transparent service tiers paired with a direct consultation CTA",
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
			Name:        "FAQ + Contact Block",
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
			Name:        "Bento Collection Grid",
			Category:    "Featured Layout",
			Description: "Apple/Shop-style 1 tall primary feature tile paired with 2 stacked collection tiles (adapts to 3-across on Tablet/Fold)",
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
	}
}

// ValidateProject ensures project structure and security invariants (zero ck_/cs_ secrets).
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
	for i := range p.Screens {
		if strings.TrimSpace(p.Screens[i].ID) == "" {
			return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Screen #%d is missing an id.", i+1), "", false)
		}
		if IsReservedScreenID(p.Screens[i].ID) {
			return ipc.NewError(ipc.CodeInvalidArgument, "Screen names starting with '_' or '+' and reserved routes like '_layout' or 'index' cannot be used.", "Rename or remove the reserved screen.", false)
		}
		for _, b := range p.Screens[i].Blocks {
			if ipc.ContainsWooAdminSecret(b.Title) || ipc.ContainsWooAdminSecret(b.Action.Target) {
				return ipc.NewError(ipc.CodeSecretRejected, "Detected WooCommerce ck_/cs_ secret inside a block.", "Never place WooCommerce admin secrets inside app blocks.", false)
			}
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
			{"title": "WordPress Speed Audit", "meta": "$190 · 48 hrs", "desc": "REST API tuning and mobile caching setup."},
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
			"subtitle":  "Paste your YouTube or Vimeo link",
			"badge":     "VIDEO",
		}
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
	}
	return b
}
