package project

import (
	"strings"
	"time"
)

// StarterKitMeta describes one of the 10 curated offline Starter Kits shown on Home & 2. Design.
type StarterKitMeta struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Category    string   `json:"category"`
	Group       string   `json:"group"` // "Commerce", "Publishing & Media", "Services & Directory"
	Featured    bool     `json:"featured"`
	Tagline     string   `json:"tagline"`
	AccentHex   string   `json:"accent_hex"`
	DarkHex     string   `json:"dark_hex"`
	Screens     int      `json:"screens"`
	Highlights  []string `json:"highlights"`
	Recommended string   `json:"recommended_for"`
}

// BuiltInStarterKits returns all 10 ultra-clean offline starter kits (<25 KB pure JSON definitions).
func BuiltInStarterKits() []StarterKitMeta {
	return []StarterKitMeta{
		{
			ID:          "modern-shop",
			Name:        "Modern Shop",
			Category:    "WooCommerce",
			Group:       "Commerce",
			Featured:    true,
			Tagline:     "Crisp catalog, quick-add cards, and hybrid checkout",
			AccentHex:   "#0284C7",
			DarkHex:     "#38BDF8",
			Screens:     7,
			Highlights:  []string{"Store API Grid", "Quick Add Cart", "Native Tabs"},
			Recommended: "General WooCommerce stores & tech/home brands",
		},
		{
			ID:          "boutique-fashion",
			Name:        "Boutique Fashion",
			Category:    "Apparel",
			Group:       "Commerce",
			Featured:    true,
			Tagline:     "Editorial lookbook hero and calm product cards",
			AccentHex:   "#0EA5E9",
			DarkHex:     "#38BDF8",
			Screens:     7,
			Highlights:  []string{"Editorial Hero", "Lookbook Feed", "Minimal Cards"},
			Recommended: "Apparel, jewelry, beauty & lifestyle boutiques",
		},
		{
			ID:          "grocery-quick-add",
			Name:        "Grocery Quick-Add",
			Category:    "Local Delivery",
			Group:       "Commerce",
			Featured:    true,
			Tagline:     "Fast aisle pills, compact quick-add rows, and express cart",
			AccentHex:   "#0284C7",
			DarkHex:     "#38BDF8",
			Screens:     7,
			Highlights:  []string{"Aisle Pills", "1-Tap Add", "Express Cart"},
			Recommended: "Local markets, bakeries, pharmacies & food delivery",
		},
		{
			ID:          "news-magazine",
			Name:        "News & Magazine",
			Category:    "WordPress Blog",
			Group:       "Publishing & Media",
			Featured:    true,
			Tagline:     "Distraction-free article reader and topic filters",
			AccentHex:   "#0284C7",
			DarkHex:     "#38BDF8",
			Screens:     5,
			Highlights:  []string{"WP Posts Feed", "Clean Reader", "Offline Cache"},
			Recommended: "Publishers, blogs, newsletters & local news sites",
		},
		{
			ID:          "business-services",
			Name:        "Business & Services",
			Category:    "Agency / Local",
			Group:       "Services & Directory",
			Featured:    true,
			Tagline:     "Service tiers, case studies, FAQ, and lead inquiry form",
			AccentHex:   "#0284C7",
			DarkHex:     "#38BDF8",
			Screens:     5,
			Highlights:  []string{"Service Cards", "Lead Form", "FAQ Accordion"},
			Recommended: "Studios, clinics, consultants & service businesses",
		},
		{
			ID:          "blank-canvas",
			Name:        "Blank Canvas",
			Category:    "Custom",
			Group:       "Services & Directory",
			Featured:    true,
			Tagline:     "Minimal Home screen ready for visual blocks or AI agents",
			AccentHex:   "#0284C7",
			DarkHex:     "#38BDF8",
			Screens:     2,
			Highlights:  []string{"Zero Clutter", "Fast Start", "AI-Ready"},
			Recommended: "Custom apps and AI-assisted layouts",
		},
		{
			ID:          "restaurant-cafe",
			Name:        "Restaurant & Cafe",
			Category:    "Food & Dining",
			Group:       "Commerce",
			Featured:    false,
			Tagline:     "Menu category pills, quick-add dishes, order notes, and hours/location info",
			AccentHex:   "#0284C7",
			DarkHex:     "#38BDF8",
			Screens:     7,
			Highlights:  []string{"Menu Pills", "Order Notes", "Hours & Pickup"},
			Recommended: "Cafes, bakeries, bistros & local restaurants",
		},
		{
			ID:          "courses-lms",
			Name:        "Courses & Membership (LMS)",
			Category:    "Courses & LMS",
			Group:       "Publishing & Media",
			Featured:    false,
			Tagline:     "Course grid, offline Gutenberg lesson reader with TTS, progress bar & member profile",
			AccentHex:   "#0284C7",
			DarkHex:     "#38BDF8",
			Screens:     5,
			Highlights:  []string{"Lesson Reader", "Progress Bar", "Audio TTS"},
			Recommended: "Online academies, LearnDash/LifterLMS & member portals",
		},
		{
			ID:          "directory-listings",
			Name:        "Directory & Listings",
			Category:    "Custom Content",
			Group:       "Services & Directory",
			Featured:    false,
			Tagline:     "Search + category filter pills, custom listing cards, detail specs & inquiry form",
			AccentHex:   "#0284C7",
			DarkHex:     "#38BDF8",
			Screens:     5,
			Highlights:  []string{"Custom Content", "Filter Pills", "Inquiry Form"},
			Recommended: "Real estate, job boards, local guides & service directories",
		},
		{
			ID:          "podcast-audio",
			Name:        "Podcast & Audio Show",
			Category:    "Podcast Audio",
			Group:       "Publishing & Media",
			Featured:    false,
			Tagline:     "Featured episode hero, episode list, native audio player bar & offline show notes",
			AccentHex:   "#0284C7",
			DarkHex:     "#38BDF8",
			Screens:     5,
			Highlights:  []string{"Podcast Audio", "Show Notes", "Offline Episodes"},
			Recommended: "Podcasters, radio shows, sermons & audio creators",
		},
	}
}

// BuildFromStarterKit creates a complete, valid AppProject from one of the 6 curated offline Starter Kits.
func BuildFromStarterKit(slug, name, starterID, sourceMode, wpURL, pressSlug, bundleID string) AppProject {
	if strings.TrimSpace(starterID) == "" {
		starterID = "modern-shop"
	}
	if strings.TrimSpace(sourceMode) == "" {
		if strings.TrimSpace(wpURL) != "" {
			sourceMode = "wp_live"
		} else {
			sourceMode = "sample"
		}
	}
	if strings.TrimSpace(name) == "" {
		name = humanizeStarterName(slug, starterID)
	}
	if strings.TrimSpace(bundleID) == "" {
		bundleID = DeriveBundleIDFromDomain(wpURL, slug)
	}
	now := time.Now().UTC().Format(time.RFC3339)

	initials := makeInitials(name)
	base := AppProject{
		Schema:     SchemaVersion,
		Slug:       slug,
		Name:       name,
		StarterKit: starterID,
		Theme: ThemeConfig{
			PrimaryHex: "#0284C7",
			DarkHex:    "#38BDF8",
			Mode:       "light",
			FontPreset: "Inter Clean",
			Radius:     "soft",
		},
		Source: DataSourceConfig{
			Mode:      sourceMode,
			WPURL:     strings.TrimSpace(wpURL),
			PressSlug: strings.TrimSpace(pressSlug),
			SiteName:  name,
		},
		Publish: PublishConfig{
			BundleID:        bundleID,
			Version:         "1.0.0",
			BuildNumber:     1,
			SplashBG:        "#090E17",
			IconAccentHex:   "#0284C7",
			IconInitials:    initials,
			HybridCheckout:  true,
			OfflineCaching:  true,
			EnableTTS:       starterID == "news-magazine" || starterID == "courses-lms" || starterID == "podcast-audio",
			EnableBarcode:   false,
			EnableBiometric: false,
			EnableUGCReport: true,
			EnableHaptics:   false,
			EnableSharing:   false,
			EnablePush:      false,
			EnableAudio:     starterID == "podcast-audio",
			EnableFlashList: false,
		},
		CreatedAt: now,
		UpdatedAt: now,
	}

	switch starterID {
	case "boutique-fashion":
		base.Theme.FontPreset = "Editorial Serif"
		base.Theme.PrimaryHex = "#0EA5E9"
		base.Screens = commerceScreens(name, "Autumn Capsule '26", "Effortless natural fabrics, tailored silhouettes, and instant mobile checkout.", "editorial")
		base.BottomTabs = commerceTabs()
	case "grocery-quick-add":
		base.Theme.Radius = "pill"
		base.Screens = commerceScreens(name, "Fresh Local Delivery in 25 Mins", "Tap any item to add straight to your basket — farm produce, warm sourdough & pantry staples.", "compact")
		base.BottomTabs = commerceTabs()
	case "news-magazine":
		base.Theme.FontPreset = "Editorial Serif"
		base.Screens = newsScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Today", Icon: "newspaper"},
			{ScreenID: "topics", Label: "Topics", Icon: "compass"},
			{ScreenID: "search", Label: "Search", Icon: "search"},
			{ScreenID: "profile", Label: "Saved", Icon: "user"},
		}
	case "business-services":
		base.Screens = businessScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "services", Label: "Services", Icon: "layers"},
			{ScreenID: "contact", Label: "Contact", Icon: "mail"},
			{ScreenID: "profile", Label: "About", Icon: "user"},
		}
	case "blank-canvas":
		base.Screens = []Screen{
			{
				ID:    "home",
				Title: "Home",
				Icon:  "home",
				Kind:  "tab",
				Blocks: []Block{
					{ID: "blk-header", Type: "header", Title: name, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Ready to design"}},
					{ID: "blk-text", Type: "rich_text", Title: "Start Building", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"body": "Add visual blocks from the left rail or connect your WordPress URL in Step 1."}},
				},
			},
			{
				ID:    "profile",
				Title: "Profile",
				Icon:  "user",
				Kind:  "tab",
				Blocks: []Block{
					{ID: "blk-profile", Type: "profile_card", Title: "Account", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				},
			},
		}
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "profile", Label: "Profile", Icon: "user"},
		}
	case "restaurant-cafe":
		base.Theme.Radius = "soft"
		base.Screens = restaurantScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "shop", Label: "Menu", Icon: "shopping-bag"},
			{ScreenID: "search", Label: "Search", Icon: "search"},
			{ScreenID: "cart", Label: "Order", Icon: "shopping-cart"},
			{ScreenID: "profile", Label: "Info", Icon: "user"},
		}
	case "courses-lms":
		base.Theme.FontPreset = "Inter Clean"
		base.Screens = coursesLMSScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Learn", Icon: "home"},
			{ScreenID: "courses", Label: "Courses", Icon: "layers"},
			{ScreenID: "search", Label: "Search", Icon: "search"},
			{ScreenID: "profile", Label: "Member", Icon: "user"},
		}
	case "directory-listings":
		base.Theme.FontPreset = "Geometric Sans"
		base.Screens = directoryScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Explore", Icon: "compass"},
			{ScreenID: "listings", Label: "Listings", Icon: "layers"},
			{ScreenID: "contact", Label: "Inquire", Icon: "mail"},
			{ScreenID: "profile", Label: "Account", Icon: "user"},
		}
	case "podcast-audio":
		base.Theme.FontPreset = "Editorial Serif"
		base.Screens = podcastScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Listen", Icon: "home"},
			{ScreenID: "episodes", Label: "Episodes", Icon: "newspaper"},
			{ScreenID: "search", Label: "Search", Icon: "search"},
			{ScreenID: "profile", Label: "Library", Icon: "user"},
		}
	default:
		base.StarterKit = "modern-shop"
		base.Screens = commerceScreens(name, "Designed for Everyday Calm", "Native speed, offline browsing, and instant checkout.", "minimal")
		base.BottomTabs = commerceTabs()
	}

	return base
}

func commerceTabs() []BottomTab {
	return []BottomTab{
		{ScreenID: "home", Label: "Home", Icon: "home"},
		{ScreenID: "shop", Label: "Shop", Icon: "shopping-bag"},
		{ScreenID: "search", Label: "Search", Icon: "search"},
		{ScreenID: "cart", Label: "Cart", Icon: "shopping-cart"},
		{ScreenID: "profile", Label: "Profile", Icon: "user"},
	}
}

func commerceScreens(appName, heroTitle, heroSub, style string) []Screen {
	return []Screen{
		{
			ID:    "home",
			Title: "Home",
			Icon:  "home",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-home-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"subtitle": "Native Mobile Store", "right_badge": "Cart"}},
				{ID: "blk-home-hero", Type: "hero_slider", Title: heroTitle, DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": heroSub, "cta_label": "Shop Collection", "badge": "New Arrivals"}},
				{ID: "blk-home-flash", Type: "flash_sale_countdown", Title: "Weekend Flash Drop", DataBinding: "woo:on_sale", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": "Up to 25% off curated essentials", "badge": "FLASH SALE", "hours_remaining": 11, "cta_label": "Shop Now"}},
				{ID: "blk-home-cats", Type: "category_strip", Title: "Browse Categories", DataBinding: "woo:categories", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}},
				{ID: "blk-home-grid", Type: "product_grid", Title: "Featured Products", DataBinding: "woo:featured", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 4, "show_quick_add": true}},
				{ID: "blk-home-cta", Type: "cta_banner", Title: "Member Perks", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"subtitle": "Sign in once for instant re-orders & order alerts.", "cta_label": "My Account"}},
			},
		},
		{
			ID:    "shop",
			Title: "Shop",
			Icon:  "shopping-bag",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-shop-header", Type: "header", Title: "Shop Catalog", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-shop-cats", Type: "category_strip", Title: "Filter by Category", DataBinding: "woo:categories", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-shop-grid", Type: "product_grid", Title: "All Products", DataBinding: "woo:all", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 8, "show_quick_add": true}},
			},
		},
		{
			ID:    "search",
			Title: "Search",
			Icon:  "search",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-search-bar", Type: "search_bar", Title: "Search products & stories...", DataBinding: "woo:search", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"enable_barcode": false, "recent_searches": []string{"Keyboard", "Headphones", "Pour-Over"}}},
				{ID: "blk-search-cats", Type: "category_strip", Title: "Popular Topics", DataBinding: "woo:categories", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}},
			},
		},
		{
			ID:    "cart",
			Title: "Cart",
			Icon:  "shopping-cart",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-cart-header", Type: "header", Title: "Your Bag", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-cart-items", Type: "cart_summary", Title: "Order Summary", DataBinding: "woo:cart", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-cart-checkout", Type: "checkout_handoff", Title: "Secure Checkout", DataBinding: "woo:checkout", StylePreset: style, Visible: true, Action: TapAction{Type: "open_url", Target: "/checkout"}, Props: map[string]any{"button_label": "Proceed to Checkout", "note": "Secure checkout with full card, wallet & coupon support."}},
			},
		},
		{
			ID:    "profile",
			Title: "Profile",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-profile-card", Type: "profile_card", Title: "Customer Account", DataBinding: "wp:account", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"enable_biometric": false, "show_reorder": true, "show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-profile-faq", Type: "faq_accordion", Title: "Help & Shipping", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Where can I track my order?", "a": "Order updates appear inside your Profile tab automatically."},
					{"q": "Are payments secure?", "a": "Yes — payments run directly through your store's verified checkout."},
				}}},
			},
		},
		{
			ID:    "product_detail",
			Title: "Product Detail",
			Icon:  "package",
			Kind:  "detail",
			Blocks: []Block{
				{ID: "blk-pdp-main", Type: "product_detail", Title: "Product Overview", DataBinding: "woo:product_current", StylePreset: style, Visible: true, Action: TapAction{Type: "add_to_cart", Target: "cart"}, Props: map[string]any{"show_histogram": true, "show_variants": true, "show_wishlist": true}},
			},
		},
		{
			ID:    "post_detail",
			Title: "Post Detail",
			Icon:  "file-text",
			Kind:  "detail",
			Blocks: []Block{
				{ID: "blk-post-main", Type: "post_detail", Title: "Article Reader", DataBinding: "wp:post_current", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"enable_tts": false, "show_font_controls": true, "show_ugc_report": true}},
			},
		},
	}
}

func newsScreens(appName string) []Screen {
	return []Screen{
		{
			ID:    "home",
			Title: "Today",
			Icon:  "newspaper",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-news-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Daily Briefing"}},
				{ID: "blk-news-cats", Type: "category_strip", Title: "Sections", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "topics"}},
				{ID: "blk-news-feed", Type: "posts_feed", Title: "Latest Stories", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 6, "show_excerpt": true}},
			},
		},
		{
			ID:    "topics",
			Title: "Topics",
			Icon:  "compass",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-topics-header", Type: "header", Title: "Topics", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-topics-cats", Type: "category_strip", Title: "All Sections", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-topics-feed", Type: "posts_feed", Title: "Editor Picks", DataBinding: "wp:latest_posts", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID:    "search",
			Title: "Search",
			Icon:  "search",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-news-search", Type: "search_bar", Title: "Search articles...", DataBinding: "wp:search", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID:    "profile",
			Title: "Saved",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-news-profile", Type: "profile_card", Title: "Reader Profile", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-news-cta", Type: "cta_banner", Title: "Offline Reading Ready", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Articles stay cached locally for flights and commutes.", "cta_label": "Manage Cache"}},
			},
		},
		{
			ID:    "post_detail",
			Title: "Post Detail",
			Icon:  "file-text",
			Kind:  "detail",
			Blocks: []Block{
				{ID: "blk-news-reader", Type: "post_detail", Title: "Article Reader", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"enable_tts": true, "show_font_controls": true, "show_ugc_report": true}},
			},
		},
	}
}

func businessScreens(appName string) []Screen {
	return []Screen{
		{
			ID:    "home",
			Title: "Home",
			Icon:  "home",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-biz-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"subtitle": "Studio & Advisory", "right_badge": "Book"}},
				{ID: "blk-biz-hero", Type: "hero_slider", Title: "Built Around Your Clients", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"subtitle": "Book appointments, browse case studies, and message our team in one tap.", "cta_label": "Request a Call", "badge": "Open Now"}},
				{ID: "blk-biz-features", Type: "feature_cards", Title: "Core Services", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "services"}, Props: map[string]any{"items": []map[string]string{
					{"title": "Brand & Mobile Sprint", "meta": "$490 · 5 days", "desc": "Polished native layouts tailored to your WordPress site."},
					{"title": "API & Speed Audit", "meta": "$190 · 48 hrs", "desc": "Caching, REST API diagnostics, and launch readiness."},
				}}},
				{ID: "blk-biz-posts", Type: "posts_feed", Title: "Recent Case Studies", DataBinding: "wp:latest_posts", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID:    "services",
			Title: "Services",
			Icon:  "layers",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-srv-header", Type: "header", Title: "Services & Plans", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-srv-cards", Type: "feature_cards", Title: "Packages", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"items": []map[string]string{
					{"title": "Starter Launch", "meta": "$290", "desc": "WordPress connection, brand kit, and store asset prep."},
					{"title": "Full Studio Build", "meta": "$790", "desc": "Custom screens, hybrid checkout, and TestFlight setup."},
				}}},
				{ID: "blk-srv-faq", Type: "faq_accordion", Title: "Common Questions", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "How quickly can we launch?", "a": "Most WordPress-powered apps are preview-ready in under 30 minutes."},
					{"q": "Do we own the source code?", "a": "100% — clean React Native + Expo TypeScript with zero lock-in."},
				}}},
			},
		},
		{
			ID:    "contact",
			Title: "Contact",
			Icon:  "mail",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-cnt-header", Type: "header", Title: "Get in Touch", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-cnt-form", Type: "contact_form", Title: "Book a Consultation", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "contact"}, Props: map[string]any{"button_label": "Send Inquiry", "fields": []string{"Full Name", "Email", "Project Notes"}}},
			},
		},
		{
			ID:    "profile",
			Title: "About",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-abt-web", Type: "web_embed", Title: "About Our Team", DataBinding: "wp:page_url", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"path": "/about", "hide_chrome": true}},
			},
		},
		{
			ID:    "post_detail",
			Title: "Post Detail",
			Icon:  "file-text",
			Kind:  "detail",
			Blocks: []Block{
				{ID: "blk-biz-reader", Type: "post_detail", Title: "Case Study", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
	}
}

func restaurantScreens(appName string) []Screen {
	return []Screen{
		{
			ID:    "home",
			Title: "Home",
			Icon:  "home",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-rest-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"subtitle": "Fresh Kitchen & Espresso Bar", "right_badge": "Order"}},
				{ID: "blk-rest-hero", Type: "hero_slider", Title: "Seasonal Kitchen Menu", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": "Order ahead for table pickup or local delivery with zero wait.", "cta_label": "Browse Menu", "badge": "Open Now"}},
				{ID: "blk-rest-cats", Type: "category_strip", Title: "Menu Categories", DataBinding: "woo:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}},
				{ID: "blk-rest-dishes", Type: "product_grid", Title: "Chef Signatures", DataBinding: "woo:featured", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 4, "show_quick_add": true}},
				{ID: "blk-rest-hours", Type: "feature_cards", Title: "Hours & Location", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"items": []map[string]string{
					{"title": "Daily Kitchen Hours", "meta": "7:30 AM - 10:00 PM", "desc": "All-day brunch, specialty pour-over, and evening small plates."},
					{"title": "Pickup & Patio Seating", "meta": "214 Harbor Ave", "desc": "Order ahead in-app and skip the counter queue."},
				}}},
			},
		},
		{
			ID:    "shop",
			Title: "Menu",
			Icon:  "shopping-bag",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-menu-header", Type: "header", Title: "Full Menu", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-menu-cats", Type: "category_strip", Title: "Filter Courses", DataBinding: "woo:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-menu-grid", Type: "product_grid", Title: "Dishes & Drinks", DataBinding: "woo:all", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 8, "show_quick_add": true}},
			},
		},
		{
			ID:    "search",
			Title: "Search",
			Icon:  "search",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-rest-search", Type: "search_bar", Title: "Search dishes, coffee, allergens...", DataBinding: "woo:search", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"recent_searches": []string{"Pour-Over", "Sourdough", "Matcha"}}},
			},
		},
		{
			ID:    "cart",
			Title: "Order",
			Icon:  "shopping-cart",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-rest-cart-h", Type: "header", Title: "Your Order", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-rest-cart", Type: "cart_summary", Title: "Order Items & Kitchen Notes", DataBinding: "woo:cart", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"order_notes_enabled": true}},
				{ID: "blk-rest-checkout", Type: "checkout_handoff", Title: "Place Order", DataBinding: "woo:checkout", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_url", Target: "/checkout"}, Props: map[string]any{"button_label": "Complete Pickup Order", "note": "Physical food & beverage orders qualify for standard WooCommerce checkout."}},
			},
		},
		{
			ID:    "profile",
			Title: "Info",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-rest-profile", Type: "profile_card", Title: "Guest Account & Rewards", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_reorder": true, "show_delete_account": true}},
				{ID: "blk-rest-faq", Type: "faq_accordion", Title: "Dietary & Pickup FAQ", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Can I add allergy notes?", "a": "Yes — add dietary or preparation notes right before checkout."},
					{"q": "How long does pickup take?", "a": "Most orders are ready in 12-18 minutes."},
				}}},
			},
		},
		{
			ID:    "product_detail",
			Title: "Dish Detail",
			Icon:  "package",
			Kind:  "detail",
			Blocks: []Block{
				{ID: "blk-rest-pdp", Type: "product_detail", Title: "Dish Details", DataBinding: "woo:product_current", StylePreset: "compact", Visible: true, Action: TapAction{Type: "add_to_cart", Target: "cart"}, Props: map[string]any{"show_variants": true}},
			},
		},
		{
			ID:    "post_detail",
			Title: "Story Detail",
			Icon:  "file-text",
			Kind:  "detail",
			Blocks: []Block{
				{ID: "blk-rest-post", Type: "post_detail", Title: "Kitchen Notes", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_ugc_report": true}},
			},
		},
	}
}

func coursesLMSScreens(appName string) []Screen {
	return []Screen{
		{
			ID:    "home",
			Title: "Learn",
			Icon:  "home",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-lms-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"subtitle": "Member Academy", "right_badge": "68% Done"}},
				{ID: "blk-lms-hero", Type: "hero_slider", Title: "Continue Module 4: Native Architecture", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "courses"}, Props: map[string]any{"subtitle": "14 of 20 lessons complete · Offline lesson reader & audio narration ready.", "cta_label": "Resume Lesson", "badge": "In Progress"}},
				{ID: "blk-lms-cats", Type: "category_strip", Title: "Learning Tracks", DataBinding: "wp:categories", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "courses"}},
				{ID: "blk-lms-courses", Type: "feature_cards", Title: "Active Courses & Progress", DataBinding: "wp:courses", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "courses"}, Props: map[string]any{"items": []map[string]string{
					{"title": "WordPress to Native Mastery", "meta": "68% Complete · 14/20 lessons", "desc": "Hands-on modules with offline reading and audio TTS playback."},
					{"title": "Store Launch Playbook", "meta": "25% Complete · 3/12 lessons", "desc": "App Store & Play Store compliance checklists and launch sprint."},
				}}},
				{ID: "blk-lms-lessons", Type: "posts_feed", Title: "Recent Lessons", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 4, "show_excerpt": true}},
			},
		},
		{
			ID:    "courses",
			Title: "Courses",
			Icon:  "layers",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-lms-c-header", Type: "header", Title: "Course Library", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-lms-c-cats", Type: "category_strip", Title: "Filter Tracks", DataBinding: "wp:categories", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-lms-c-feed", Type: "posts_feed", Title: "All Modules", DataBinding: "wp:latest_posts", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID:    "search",
			Title: "Search",
			Icon:  "search",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-lms-search", Type: "search_bar", Title: "Search courses & lessons...", DataBinding: "wp:search", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID:    "profile",
			Title: "Member",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-lms-profile", Type: "profile_card", Title: "Member Profile & Certificates", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-lms-faq", Type: "faq_accordion", Title: "Membership Help", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Can I download lessons for offline study?", "a": "Yes — opened lessons and diagrams stay cached automatically."},
					{"q": "How do I manage my membership?", "a": "Access your active membership tier and account settings right here."},
				}}},
			},
		},
		{
			ID:    "post_detail",
			Title: "Lesson Reader",
			Icon:  "file-text",
			Kind:  "detail",
			Blocks: []Block{
				{ID: "blk-lms-reader", Type: "post_detail", Title: "Lesson Reader", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"enable_tts": true, "show_font_controls": true, "show_ugc_report": true}},
			},
		},
	}
}

func directoryScreens(appName string) []Screen {
	return []Screen{
		{
			ID:    "home",
			Title: "Explore",
			Icon:  "compass",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-dir-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"subtitle": "Curated Local Directory", "right_badge": "Submit"}},
				{ID: "blk-dir-search", Type: "search_bar", Title: "Search listings, neighborhoods, tags...", DataBinding: "wp:search", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"recent_searches": []string{"Coworking", "Studios", "Cafes"}}},
				{ID: "blk-dir-cats", Type: "category_strip", Title: "Categories", DataBinding: "wp:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "listings"}},
				{ID: "blk-dir-featured", Type: "feature_cards", Title: "Verified Featured Listings", DataBinding: "wp:cpt_listings", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "listings"}, Props: map[string]any{"items": []map[string]string{
					{"title": "Northside Creative Loft", "meta": "4.9 · Downtown · Open", "desc": "Daylight photography studio with fiber internet and acoustic booths."},
					{"title": "Harbor Co-Op Workspace", "meta": "4.8 · Waterfront · 24/7", "desc": "Quiet focus desks, meeting rooms, and artisan espresso bar."},
				}}},
				{ID: "blk-dir-cta", Type: "cta_banner", Title: "List Your Business", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"subtitle": "Syncs directly with WordPress CPT & ACF custom fields.", "cta_label": "Send Listing"}},
			},
		},
		{
			ID:    "listings",
			Title: "Listings",
			Icon:  "layers",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-dir-l-header", Type: "header", Title: "All Listings", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-dir-l-cats", Type: "category_strip", Title: "Filter by Type", DataBinding: "wp:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-dir-l-feed", Type: "posts_feed", Title: "Directory Feed", DataBinding: "wp:cpt_listings", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID:    "contact",
			Title: "Inquire",
			Icon:  "mail",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-dir-c-header", Type: "header", Title: "Listing Inquiry", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-dir-c-form", Type: "contact_form", Title: "Contact Listing Owner", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "listing_inquiry"}, Props: map[string]any{"button_label": "Send Inquiry", "fields": []string{"Your Name", "Email", "Listing Reference", "Message"}}},
			},
		},
		{
			ID:    "profile",
			Title: "Account",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-dir-profile", Type: "profile_card", Title: "Saved Listings & Account", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
			},
		},
		{
			ID:    "post_detail",
			Title: "Listing Detail",
			Icon:  "file-text",
			Kind:  "detail",
			Blocks: []Block{
				{ID: "blk-dir-detail", Type: "post_detail", Title: "Listing Specs & Overview", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"show_font_controls": true, "show_ugc_report": true}},
			},
		},
	}
}

func podcastScreens(appName string) []Screen {
	return []Screen{
		{
			ID:    "home",
			Title: "Listen",
			Icon:  "home",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-pod-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}, Props: map[string]any{"subtitle": "Weekly Audio Show", "right_badge": "New Ep"}},
				{ID: "blk-pod-hero", Type: "hero_slider", Title: "Ep. 48 — Building Calm Software in 2026", DataBinding: "wp:latest_posts", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}, Props: map[string]any{"subtitle": "42 min · Built-in native audio player bar with offline episode caching and full show notes.", "cta_label": "Play Episode", "badge": "Featured Episode"}},
				{ID: "blk-pod-cats", Type: "category_strip", Title: "Seasons & Topics", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}},
				{ID: "blk-pod-feed", Type: "posts_feed", Title: "Latest Episodes", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 6, "show_excerpt": true}},
				{ID: "blk-pod-cta", Type: "cta_banner", Title: "Offline Listening Queue", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"subtitle": "Save episodes & transcripts locally for flights and commutes.", "cta_label": "Saved Library"}},
			},
		},
		{
			ID:    "episodes",
			Title: "Episodes",
			Icon:  "newspaper",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-pod-e-header", Type: "header", Title: "Episode Archive", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-pod-e-feed", Type: "posts_feed", Title: "All Episodes", DataBinding: "wp:latest_posts", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID:    "search",
			Title: "Search",
			Icon:  "search",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-pod-search", Type: "search_bar", Title: "Search episodes, guests, show notes...", DataBinding: "wp:search", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID:    "profile",
			Title: "Library",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-pod-profile", Type: "profile_card", Title: "Listener Library", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
			},
		},
		{
			ID:    "post_detail",
			Title: "Show Notes",
			Icon:  "file-text",
			Kind:  "detail",
			Blocks: []Block{
				{ID: "blk-pod-reader", Type: "post_detail", Title: "Episode Player & Show Notes", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"enable_tts": true, "enable_audio": true, "show_font_controls": true, "show_ugc_report": true}},
			},
		},
	}
}

func humanizeStarterName(slug, starterID string) string {
	if strings.TrimSpace(slug) != "" {
		parts := strings.FieldsFunc(slug, func(r rune) bool { return r == '-' || r == '_' })
		for i, p := range parts {
			if len(p) > 0 {
				parts[i] = strings.ToUpper(p[:1]) + p[1:]
			}
		}
		return strings.Join(parts, " ")
	}
	for _, k := range BuiltInStarterKits() {
		if k.ID == starterID {
			return k.Name
		}
	}
	return "My Mobile App"
}

func makeInitials(name string) string {
	words := strings.Fields(name)
	if len(words) == 0 {
		return "PA"
	}
	if len(words) == 1 {
		w := strings.ToUpper(words[0])
		if len(w) >= 2 {
			return w[:2]
		}
		return w
	}
	return strings.ToUpper(words[0][:1] + words[1][:1])
}
