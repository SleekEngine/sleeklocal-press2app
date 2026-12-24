package project

import (
	"strings"
	"time"
	"unicode"
)

// StarterKitMeta describes one of the 20 curated offline Starter Kits shown on Home & 2. Design.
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

// BuiltInStarterKits returns all 20 ultra-clean offline starter kits (Blank Canvas + 19 rich flagship niches).
func BuiltInStarterKits() []StarterKitMeta {
	kits := []StarterKitMeta{
		{
			ID:          "blank-canvas",
			Name:        "Blank Canvas",
			Category:    "Custom",
			Group:       "Services & Booking",
			Featured:    true,
			Tagline:     "Start from scratch with clean sections, your own brand colors, or AI",
			AccentHex:   "#2563EB",
			DarkHex:     "#60A5FA",
			Screens:     2,
			Highlights:  []string{"Zero Clutter", "Fast Start", "AI-Ready"},
			Recommended: "Custom apps and AI-assisted layouts",
		},
		{
			ID:          "modern-shop",
			Name:        "Modern Shop",
			Category:    "WooCommerce",
			Group:       "Commerce",
			Featured:    true,
			Tagline:     "Vibrant catalog, quick-add cards, categories, deals & native checkout",
			AccentHex:   "#2563EB",
			DarkHex:     "#60A5FA",
			Screens:     9,
			Highlights:  []string{"Store API Grid", "Categories Grid", "Order Tracker"},
			Recommended: "General WooCommerce stores, electronics & everyday brands",
		},
		{
			ID:          "boutique-fashion",
			Name:        "Boutique Fashion",
			Category:    "Apparel",
			Group:       "Commerce",
			Featured:    true,
			Tagline:     "Editorial lookbook hero, warm typography, and size variants",
			AccentHex:   "#BE123C",
			DarkHex:     "#FB7185",
			Screens:     8,
			Highlights:  []string{"Editorial Lookbook", "Size Guide", "Size Variants"},
			Recommended: "Apparel, jewelry, beauty & lifestyle boutiques",
		},
		{
			ID:          "grocery-quick-add",
			Name:        "Grocery Quick-Add",
			Category:    "Local Delivery",
			Group:       "Commerce",
			Featured:    true,
			Tagline:     "Fast aisle pills, compact quick-add rows, and express cart",
			AccentHex:   "#047857",
			DarkHex:     "#34D399",
			Screens:     8,
			Highlights:  []string{"Aisle Pills", "Weekly Deals", "Delivery Hours"},
			Recommended: "Local markets, bakeries, pharmacies & food delivery",
		},
		{
			ID:          "news-magazine",
			Name:        "News & Magazine",
			Category:    "WordPress Blog",
			Group:       "Publishing & Media",
			Featured:    true,
			Tagline:     "Warm editorial reader, topic filters, audio listen & bookmarks",
			AccentHex:   "#C2410C",
			DarkHex:     "#FB923C",
			Screens:     6,
			Highlights:  []string{"WP Posts Feed", "Daily Edition", "Offline Cache"},
			Recommended: "Publishers, blogs, newsletters & local news sites",
		},
		{
			ID:          "business-services",
			Name:        "Business & Clinic",
			Category:    "Agency / Local",
			Group:       "Services & Booking",
			Featured:    true,
			Tagline:     "Service tiers, specialist booking slots, hours, and direct inquiry",
			AccentHex:   "#0F766E",
			DarkHex:     "#2DD4BF",
			Screens:     6,
			Highlights:  []string{"Book Appointment", "Specialists", "Location & Hours"},
			Recommended: "Studios, clinics, consultants & service businesses",
		},
		{
			ID:          "restaurant-cafe",
			Name:        "Restaurant & Cafe",
			Category:    "Food & Dining",
			Group:       "Commerce",
			Featured:    false,
			Tagline:     "Menu list with dietary tags, quick-add dishes, table booking & hours",
			AccentHex:   "#B45309",
			DarkHex:     "#FBBF24",
			Screens:     8,
			Highlights:  []string{"Menu Price List", "Reserve a Table", "Kitchen Notes"},
			Recommended: "Cafes, bakeries, bistros & local restaurants",
		},
		{
			ID:          "courses-lms",
			Name:        "Courses & Academy",
			Category:    "Courses & LMS",
			Group:       "Publishing & Media",
			Featured:    false,
			Tagline:     "Course tracks, syllabus timeline, offline reader & member hub",
			AccentHex:   "#4F46E5",
			DarkHex:     "#818CF8",
			Screens:     6,
			Highlights:  []string{"Course Syllabus", "Lesson Reader", "Audio TTS"},
			Recommended: "Online academies, LearnDash/LifterLMS & member portals",
		},
		{
			ID:          "directory-listings",
			Name:        "Real Estate & Listings",
			Category:    "Property & Directory",
			Group:       "Services & Booking",
			Featured:    false,
			Tagline:     "Property search, virtual tours, agent profiles & viewing slots",
			AccentHex:   "#0369A1",
			DarkHex:     "#38BDF8",
			Screens:     6,
			Highlights:  []string{"Listing Cards", "Agent Profiles", "Tour Booking"},
			Recommended: "Real estate agencies, property portals & local directories",
		},
		{
			ID:          "podcast-audio",
			Name:        "Podcast & Audio Show",
			Category:    "Podcast Audio",
			Group:       "Publishing & Media",
			Featured:    false,
			Tagline:     "Dark studio flagship with episodes, hosts, supporter club & audio",
			AccentHex:   "#7C3AED",
			DarkHex:     "#A78BFA",
			Screens:     6,
			Highlights:  []string{"Podcast Audio", "Hosts & Club", "Offline Episodes"},
			Recommended: "Podcasters, radio shows, sermons & audio creators",
		},
	}
	return append(kits, extraStarterKitMetas()...)
}

// BuildFromStarterKit creates a complete, valid AppProject from one of the 20 curated offline Starter Kits.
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
			PrimaryHex:  "#2563EB",
			DarkHex:     "#60A5FA",
			Mode:        "light",
			FontPreset:  "Inter Clean",
			Radius:      "soft",
			TabBarStyle: "standard",
			ColorStyle:  "solid",
			SurfaceMood: "clean",
			Density:     "balanced",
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
		base.Theme.PrimaryHex = "#BE123C"
		base.Theme.DarkHex = "#FB7185"
		base.Theme.SurfaceMood = "warm_paper"
		base.Theme.Density = "airy"
		base.Theme.NavigationMode = "tabs_drawer"
		base.Theme.DrawerEnabled = true
		base.Theme.TabBarStyle = "dot"
		base.Publish.FreeShippingThreshold = 120
		base.Theme.DrawerItems = []DrawerNavItem{
			{ID: "drw-home", Label: "Home", Icon: "home", Target: "home", Section: "main"},
			{ID: "drw-shop", Label: "Catalog", Icon: "shopping-bag", Target: "shop", Section: "main"},
			{ID: "drw-lookbook", Label: "Lookbook", Icon: "sparkles", Target: "lookbook", Section: "main"},
			{ID: "drw-search", Label: "Search", Icon: "search", Target: "search", Section: "main"},
			{ID: "drw-cart", Label: "Bag", Icon: "shopping-cart", Target: "cart", Section: "main"},
			{ID: "drw-profile", Label: "Profile", Icon: "user", Target: "profile", Section: "main"},
		}
		base.Screens = commerceScreens(name, "boutique-fashion", "Autumn Capsule '26", "Effortless natural fabrics, tailored silhouettes, and instant mobile checkout.", "editorial", []string{"Linen Trench", "Merino Knit", "Leather Tote"})
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "shop", Label: "Catalog", Icon: "shopping-bag"},
			{ScreenID: "lookbook", Label: "Lookbook", Icon: "sparkles"},
			{ScreenID: "cart", Label: "Bag", Icon: "shopping-cart"},
			{ScreenID: "profile", Label: "Profile", Icon: "user"},
		}
	case "grocery-quick-add":
		base.Theme.PrimaryHex = "#047857"
		base.Theme.DarkHex = "#34D399"
		base.Theme.SurfaceMood = "tinted"
		base.Theme.Radius = "pill"
		base.Theme.Density = "compact"
		base.Theme.TabBarStyle = "active_pill"
		base.Theme.TabBarSurface = "brand"
		base.Publish.FreeShippingThreshold = 35
		base.Screens = commerceScreens(name, "grocery-quick-add", "Fresh Local Delivery in 25 Mins", "Tap any item to add straight to your basket — farm produce, warm sourdough & pantry staples.", "compact", []string{"Avocados", "Sourdough", "Olive Oil"})
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "shop", Label: "Aisles", Icon: "shopping-bag"},
			{ScreenID: "search", Label: "Search", Icon: "search"},
			{ScreenID: "cart", Label: "Basket", Icon: "shopping-cart"},
			{ScreenID: "profile", Label: "Profile", Icon: "user"},
		}
	case "news-magazine":
		base.Theme.PrimaryHex = "#C2410C"
		base.Theme.DarkHex = "#FB923C"
		base.Theme.SurfaceMood = "warm_paper"
		base.Theme.FontPreset = "Editorial Serif"
		base.Theme.Density = "airy"
		base.Theme.NavigationMode = "tabs_drawer"
		base.Theme.DrawerEnabled = true
		base.Theme.DrawerShowCategories = true
		base.Theme.TabBarStyle = "top_line"
		base.Screens = newsScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Today", Icon: "newspaper"},
			{ScreenID: "topics", Label: "Topics", Icon: "compass"},
			{ScreenID: "search", Label: "Search", Icon: "search"},
			{ScreenID: "profile", Label: "Saved", Icon: "user"},
		}
	case "business-services":
		base.Theme.PrimaryHex = "#0F766E"
		base.Theme.DarkHex = "#2DD4BF"
		base.Theme.SurfaceMood = "clean"
		base.Screens = businessScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "services", Label: "Services", Icon: "layers"},
			{ScreenID: "contact", Label: "Contact", Icon: "mail"},
			{ScreenID: "profile", Label: "About", Icon: "user"},
		}
	case "blank-canvas":
		base.Theme.PrimaryHex = "#2563EB"
		base.Theme.DarkHex = "#60A5FA"
		base.Screens = []Screen{
			{
				ID:    "home",
				Title: "Home",
				Icon:  "home",
				Kind:  "tab",
				Blocks: []Block{
					{ID: "blk-header", Type: "header", Title: name, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Ready to design"}},
					{ID: "blk-text", Type: "rich_text", Title: "Start Building", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"body": "Welcome to your new mobile app. Edit this text or add sections to showcase your website."}},
				},
			},
			{
				ID:    "profile",
				Title: "Profile",
				Icon:  "user",
				Kind:  "tab",
				Blocks: []Block{
					{ID: "blk-profile", Type: "profile_card", Title: "Account", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
					{ID: "blk-blank-legal", Type: "legal_links", Title: "Privacy & Terms", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				},
			},
		}
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "profile", Label: "Profile", Icon: "user"},
		}
	case "restaurant-cafe":
		base.Theme.PrimaryHex = "#B45309"
		base.Theme.DarkHex = "#FBBF24"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#9A3412"
		base.Theme.GradientAngle = 135
		base.Theme.SurfaceMood = "warm_paper"
		base.Theme.FontPreset = "Geometric Sans"
		base.Theme.Radius = "soft"
		base.Theme.TabBarStyle = "center_action"
		base.Screens = restaurantScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "shop", Label: "Menu", Icon: "shopping-bag"},
			{ScreenID: "cart", Label: "Order", Icon: "shopping-cart"},
			{ScreenID: "search", Label: "Search", Icon: "search"},
			{ScreenID: "profile", Label: "Info", Icon: "user"},
		}
	case "courses-lms":
		base.Theme.PrimaryHex = "#4F46E5"
		base.Theme.DarkHex = "#818CF8"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#6D28D9"
		base.Theme.GradientAngle = 135
		base.Theme.FontPreset = "Geometric Sans"
		base.Theme.TabBarStyle = "floating_pill"
		base.Screens = coursesLMSScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Learn", Icon: "home"},
			{ScreenID: "courses", Label: "Courses", Icon: "layers"},
			{ScreenID: "syllabus", Label: "Syllabus", Icon: "calendar"},
			{ScreenID: "search", Label: "Search", Icon: "search"},
			{ScreenID: "profile", Label: "Member", Icon: "user"},
		}
	case "directory-listings":
		base.Theme.PrimaryHex = "#0369A1"
		base.Theme.DarkHex = "#38BDF8"
		base.Theme.FontPreset = "Geometric Sans"
		base.Theme.Density = "airy"
		base.Theme.TabBarStyle = "floating_pill"
		base.Theme.TabBarSurface = "dark"
		base.Screens = directoryScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Explore", Icon: "compass"},
			{ScreenID: "listings", Label: "Listings", Icon: "layers"},
			{ScreenID: "contact", Label: "Inquire", Icon: "mail"},
			{ScreenID: "profile", Label: "Account", Icon: "user"},
		}
	case "podcast-audio":
		base.Theme.PrimaryHex = "#7C3AED"
		base.Theme.DarkHex = "#A78BFA"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#BE123C"
		base.Theme.GradientAngle = 135
		base.Theme.Mode = "dark"
		base.Theme.SurfaceMood = "midnight"
		base.Theme.FontPreset = "Inter Clean"
		base.Theme.TabBarStyle = "floating_pill"
		base.Screens = podcastScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Listen", Icon: "home"},
			{ScreenID: "episodes", Label: "Episodes", Icon: "newspaper"},
			{ScreenID: "supporters", Label: "Hosts", Icon: "star"},
			{ScreenID: "search", Label: "Search", Icon: "search"},
			{ScreenID: "profile", Label: "Library", Icon: "user"},
		}
	default:
		if !applyExtraStarterKit(&base, name, starterID) {
			base.StarterKit = "modern-shop"
			base.Theme.PrimaryHex = "#2563EB"
			base.Theme.DarkHex = "#60A5FA"
			base.Theme.ColorStyle = "gradient"
			base.Theme.GradientEndHex = "#7C3AED"
			base.Theme.GradientAngle = 135
			base.Theme.TabBarStyle = "active_pill"
			base.Screens = commerceScreens(name, "modern-shop", "Audio & Gear — Up to 35% Off", "Vibrant storefront with fast browsing, live deals, and seamless checkout.", "minimal", []string{"Sneakers", "Smartwatch", "Headphones"})
			base.BottomTabs = commerceTabs()
		}
	}
	base.Publish.IconAccentHex = base.Theme.PrimaryHex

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

func commerceScreens(appName, kitID, heroTitle, heroSub, style string, recentSearches []string) []Screen {
	if len(recentSearches) == 0 {
		recentSearches = []string{"Sneakers", "Smartwatch", "Headphones"}
	}

	// Kit-tailored flagship commerce blocks (announcement, stories, bento, promos, video, brands, reviews)
	announceMsg := "Free Express Delivery Over $75"
	announceCode := "SAVE20"
	heroPhoto := "commerceHero"
	headerSub := "Curated Tech & Everyday Gear"
	freeThreshold := 75
	shopTitle := "Shop"
	shopHeaderTitle := "Shop Catalog"
	shopHeaderSub := "Curated essentials & instant cart"
	shopRightBadge := "Cart"
	cartTitle := "Cart"
	cartHeaderTitle := "Your Cart"
	stories := []map[string]any{
		{"id": "s1", "label": "New Drops", "badge": "NEW", "headline": "AeroPulse Runners", "subtitle": "Featherweight responsive sneakers.", "cta_label": "Shop Footwear", "photo": "sneakers", "target": "shop", "color": "#2563EB"},
		{"id": "s2", "label": "Flash 30%", "badge": "DEAL", "headline": "NovaWatch Ultra", "subtitle": "10-day battery titanium GPS watch.", "cta_label": "View Deal", "photo": "smartwatch", "target": "shop", "color": "#7C3AED"},
		{"id": "s3", "label": "Audio Lab", "badge": "TOP", "headline": "Studio Sound", "subtitle": "42-hour wireless monitor headphones.", "cta_label": "Listen", "photo": "headphones", "target": "shop", "color": "#0284C7"},
		{"id": "s4", "label": "Desk Craft", "badge": "PRO", "headline": "CNC Mechanical", "subtitle": "Hot-swap tactile workspace tools.", "cta_label": "Explore", "photo": "keyboard", "target": "shop", "color": "#0D9488"},
	}
	bentoPrimary := map[string]any{"badge": "BESTSELLER", "title": "AeroPulse Runners", "meta": "$89 · Save 31%", "photo": "sneakers"}
	bentoSecondary := []map[string]any{
		{"badge": "WATCHES", "title": "NovaWatch Ultra", "meta": "$219", "photo": "smartwatch"},
		{"badge": "AUDIO", "title": "Studio Monitors", "meta": "$189", "photo": "headphones"},
	}
	promos := []map[string]any{
		{"badge": "BUNDLE", "title": "Desk Upgrade", "subtitle": "Save 20% on sets", "cta": "Shop", "photo": "keyboard"},
		{"badge": "CARRY", "title": "Tech Slings", "subtitle": "Weatherproof gear", "cta": "Explore", "photo": "sling"},
	}
	brands := []string{"AeroPulse", "NovaTech", "SoundLab", "Kova", "VoltPack"}
	reviews := []map[string]any{
		{"author": "Maya R.", "rating": 5, "text": "Orders sync straight to WooCommerce and arrive in two days.", "verified": false},
		{"author": "Daniel K.", "rating": 5, "text": "Super smooth scrolling and instant checkout on my phone.", "verified": false},
		{"author": "Priya S.", "rating": 5, "text": "Love the quick-add cart and live deal countdowns.", "verified": false},
	}

	switch kitID {
	case "boutique-fashion":
		announceMsg = "Complimentary Express Delivery Over $120"
		announceCode = "ATELIER15"
		heroPhoto = "fashionTrench"
		headerSub = "Copenhagen · Autumn '26"
		freeThreshold = 120
		shopTitle = "Catalog"
		shopHeaderTitle = "Atelier Catalog"
		shopHeaderSub = "Tailored pieces & seasonal edits"
		shopRightBadge = "Bag"
		cartTitle = "Bag"
		cartHeaderTitle = "Your Bag"
		stories = []map[string]any{
			{"id": "f1", "label": "Lookbook", "badge": "EDIT", "headline": "Autumn Capsule '26", "subtitle": "Structured Belgian linen & warm camel tones.", "cta_label": "View Lookbook", "photo": "fashionTrench", "target": "lookbook", "color": "#BE123C"},
			{"id": "f2", "label": "Knitwear", "badge": "COZY", "headline": "Extra-Fine Merino", "subtitle": "Ribbed crewneck silhouettes woven in oatmeal.", "cta_label": "Shop Knits", "photo": "fashionKnit", "target": "shop", "color": "#9F1239"},
			{"id": "f3", "label": "Leather", "badge": "NEW", "headline": "Structured Totes", "subtitle": "Vegetable-tanned everyday totes & slings.", "cta_label": "View Bags", "photo": "fashionTote", "target": "shop", "color": "#B45309"},
			{"id": "f4", "label": "Atelier", "badge": "CRAFT", "headline": "Natural Fabrics", "subtitle": "Breathable merino wool & organic cotton.", "cta_label": "Explore", "photo": "fashion", "target": "shop", "color": "#475569"},
		}
		bentoPrimary = map[string]any{"badge": "CAPSULE EDIT", "title": "Camel Linen Trench", "meta": "$168 · Tailored Fit", "photo": "fashionTrench"}
		bentoSecondary = []map[string]any{
			{"badge": "KNITWEAR", "title": "Merino Crewneck", "meta": "$94", "photo": "fashionKnit"},
			{"badge": "LEATHER", "title": "Pebbled Tote", "meta": "$142", "photo": "fashionTote"},
		}
		promos = []map[string]any{
			{"badge": "CAPSULE", "title": "Weekend Knits", "subtitle": "Save $30 on 2+ pieces", "cta": "Shop", "photo": "fashionKnit"},
			{"badge": "ACCESSORIES", "title": "Leather Totes", "subtitle": "Hand-stitched bags", "cta": "Explore", "photo": "fashionTote"},
		}
		brands = []string{"Atelier Nord", "Copenhagen Knit", "Studio Linen", "Sora Leather", "Kinfolk Edit"}
		reviews = []map[string]any{
			{"author": "Clara J.", "rating": 5, "text": "The Belgian linen trench drapes effortlessly right out of the box.", "verified": false},
			{"author": "Sofia M.", "rating": 5, "text": "Calm editorial shopping experience — feels like a luxury magazine.", "verified": false},
			{"author": "Hannah L.", "rating": 5, "text": "Sized true to fit and my exchange was handled in one tap.", "verified": false},
		}
	case "grocery-quick-add":
		announceMsg = "25-Min Express Delivery · Free Over $35"
		announceCode = "FRESH10"
		heroPhoto = "grocery"
		headerSub = "Local Organic Market"
		freeThreshold = 35
		shopTitle = "Aisles"
		shopHeaderTitle = "Market Aisles"
		shopHeaderSub = "Farm produce, warm sourdough & pantry staples"
		shopRightBadge = "Basket"
		cartTitle = "Basket"
		cartHeaderTitle = "Your Basket"
		stories = []map[string]any{
			{"id": "g1", "label": "Organic", "badge": "FRESH", "headline": "Morning Harvest", "subtitle": "Picked today from regional family farms.", "cta_label": "Shop Produce", "photo": "groceryProduce", "target": "shop", "color": "#047857"},
			{"id": "g2", "label": "Bakery", "badge": "WARM", "headline": "72h Sourdough", "subtitle": "Crusty country loaves baked at 5 AM.", "cta_label": "Order Bread", "photo": "groceryBakery", "target": "shop", "color": "#B45309"},
			{"id": "g3", "label": "Pantry", "badge": "ESTATE", "headline": "Cold-Pressed Oils", "subtitle": "Early harvest olive oil & pasture-raised eggs.", "cta_label": "Browse", "photo": "groceryPantry", "target": "shop", "color": "#0F766E"},
			{"id": "g4", "label": "Roastery", "badge": "ROAST", "headline": "Single-Origin", "subtitle": "Small-batch Colombian beans roasted weekly.", "cta_label": "See Deals", "photo": "pourover", "target": "deals", "color": "#047857"},
		}
		bentoPrimary = map[string]any{"badge": "25-MIN DELIVERY", "title": "Organic Avocados & Greens", "meta": "$24 · Harvest Box", "photo": "groceryProduce"}
		bentoSecondary = []map[string]any{
			{"badge": "BAKERY", "title": "Warm Sourdough", "meta": "$6.50", "photo": "groceryBakery"},
			{"badge": "PANTRY", "title": "Estate Olive Oil", "meta": "$14.50", "photo": "groceryPantry"},
		}
		promos = []map[string]any{
			{"badge": "PRODUCE", "title": "Organic Harvest", "subtitle": "Picked this morning", "cta": "Shop", "photo": "groceryProduce"},
			{"badge": "BAKERY", "title": "Warm Sourdough", "subtitle": "Stone-baked at 5 AM", "cta": "Explore", "photo": "groceryBakery"},
		}
		brands = []string{"Valley Farms", "Hearth Bakery", "SunPress Oil", "Meadow Dairy", "Roast Craft"}
		reviews = []map[string]any{
			{"author": "Elena P.", "rating": 5, "text": "Avocados and warm sourdough arrived in 22 minutes flat.", "verified": false},
			{"author": "Samir R.", "rating": 5, "text": "Quick-add buttons make weekly restocking effortless.", "verified": false},
			{"author": "Tessa W.", "rating": 5, "text": "Crisp cold-chain packaging and zero bruised produce.", "verified": false},
		}
	}

	// Build distinct, flagship opening home compositions for Modern Shop vs Boutique Fashion vs Grocery Quick-Add
	var homeBlocks []Block
	switch kitID {
	case "boutique-fashion":
		// Luxury Editorial: Centered Masthead -> Tall Full-Bleed Fashion Cover -> Category Strip -> Lookbook Bento -> Product Grid
		homeBlocks = []Block{
			{ID: "blk-home-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"header_style": "editorial", "subtitle": headerSub, "right_badge": "Bag"}},
			{ID: "blk-home-hero", Type: "hero_slider", Title: heroTitle, DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "lookbook"}, Props: map[string]any{"hero_style": "full_bleed", "subtitle": heroSub, "cta_label": "View Lookbook", "badge": "NEW SEASON", "photo": heroPhoto}},
			{ID: "blk-home-cats", Type: "category_strip", Title: "Shop by Edit", DataBinding: "woo:categories", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}},
			{ID: "blk-home-bento", Type: "bento_grid", Title: "Curated Capsule", DataBinding: "woo:featured", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"primary_tile": bentoPrimary, "secondary_tiles": bentoSecondary}},
			{ID: "blk-home-grid", Type: "product_grid", Title: "Atelier Arrivals", DataBinding: "woo:featured", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 6, "show_quick_add": true}},
			{ID: "blk-home-stories", Type: "stories_bar", Title: "Behind the Atelier", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"stories": stories}},
			{ID: "blk-home-promos", Type: "promo_banner_grid", Title: "Seasonal Edits", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"layout": "2-up", "banners": promos}},
			{ID: "blk-home-tabbed", Type: "tabbed_feed", Title: "Explore Collections", DataBinding: "woo:all", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}},
			{ID: "blk-home-brands", Type: "brand_strip", Title: "Partner Houses", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"brands": brands}},
			{ID: "blk-home-reviews", Type: "reviews_carousel", Title: "Client Notes", DataBinding: "woo:reviews", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": reviews}},
			{ID: "blk-home-trust", Type: "trust_strip", Title: "Atelier Care", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
				{"icon": "truck", "label": "Express Post", "sub": "Free over $120"},
				{"icon": "shield", "label": "30-Day Returns", "sub": "Free size swap"},
				{"icon": "lock", "label": "Secure Pay", "sub": "Encrypted checkout"},
			}}},
			{ID: "blk-home-cta", Type: "cta_banner", Title: "Private Client Access", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"subtitle": "Join for early capsule drops and complimentary tailoring.", "cta_label": "My Account"}},
		}
	case "grocery-quick-add":
		// Express Grocery: Promo Bar -> Search Header -> Aisle Pills -> 2-Up Promo Banners -> Quick-Add Product Grid -> Bento
		homeBlocks = []Block{
			{ID: "blk-home-announce", Type: "announcement_bar", Title: announceMsg, DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"message": announceMsg, "code": announceCode}},
			{ID: "blk-home-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"header_style": "search", "subtitle": "Delivering in 25 mins · " + headerSub, "right_badge": "Basket", "search_placeholder": "Search avocados, sourdough, coffee..."}},
			{ID: "blk-home-cats", Type: "category_strip", Title: "Shop by Aisle", DataBinding: "woo:categories", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}},
			{ID: "blk-home-promos", Type: "promo_banner_grid", Title: "Fresh Today", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"layout": "2-up", "banners": promos}},
			{ID: "blk-home-grid", Type: "product_grid", Title: "Quick-Add Staples", DataBinding: "woo:featured", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 6, "show_quick_add": true}},
			{ID: "blk-home-bento", Type: "bento_grid", Title: "Curated Market Boxes", DataBinding: "woo:featured", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"primary_tile": bentoPrimary, "secondary_tiles": bentoSecondary}},
			{ID: "blk-home-flash", Type: "flash_sale_countdown", Title: "Today's Harvest Drop", DataBinding: "woo:on_sale", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "deals"}, Props: map[string]any{"subtitle": "Save 20% on organic farm boxes before 6 PM", "badge": "FRESH DROP", "hours_remaining": 6, "cta_label": "Add Box"}},
			{ID: "blk-home-stories", Type: "stories_bar", Title: "Local Farms & Roasters", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"stories": stories}},
			{ID: "blk-home-brands", Type: "brand_strip", Title: "Partner Farms", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"brands": brands}},
			{ID: "blk-home-reviews", Type: "reviews_carousel", Title: "Neighbor Reviews", DataBinding: "woo:reviews", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": reviews}},
			{ID: "blk-home-trust", Type: "trust_strip", Title: "Freshness Promise", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
				{"icon": "truck", "label": "25-Min Drop", "sub": "Cold-chain pack"},
				{"icon": "shield", "label": "Fresh Guarantee", "sub": "Instant credit"},
				{"icon": "lock", "label": "Easy Reorder", "sub": "1-tap basket"},
			}}},
			{ID: "blk-home-cta", Type: "cta_banner", Title: "Weekly Basket Rewards", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"subtitle": "Earn free warm sourdough every 6th local delivery.", "cta_label": "View Rewards"}},
		}
	default:
		// Modern Flagship Store: Search Header -> Live Order Tracker -> 4-Col Quick Action Grid -> Split Promo Hero -> Flash Sale -> Bento -> Product Grid
		homeBlocks = []Block{
			{ID: "blk-home-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"header_style": "search", "subtitle": headerSub, "right_badge": "Cart", "search_placeholder": "Search sneakers, audio, smartwatches..."}},
			{ID: "blk-home-order-status", Type: "order_status_card", Title: "Active Delivery", DataBinding: "woo:orders", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"preview_state": "shipped", "label": "Order #4082"}},
			{ID: "blk-home-quick", Type: "quick_action_grid", Title: "Quick Actions", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{
				"columns": 4,
				"items": []map[string]string{
					{"label": "Categories", "icon": "grid", "target": "categories", "color": "#2563EB"},
					{"label": "Flash Deals", "icon": "tag", "target": "deals", "color": "#E11D48"},
					{"label": "Track Order", "icon": "truck", "target": "profile", "color": "#0D9488"},
					{"label": "Rewards", "icon": "gift", "target": "profile", "color": "#B45309"},
				},
			}},
			{ID: "blk-home-hero", Type: "hero_slider", Title: heroTitle, DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"hero_style": "split_promo", "subtitle": heroSub, "cta_label": "Shop Collection", "badge": "LIMITED DROP", "photo": "headphones"}},
			{ID: "blk-home-flash", Type: "flash_sale_countdown", Title: "Weekend Flash Drop", DataBinding: "woo:on_sale", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "deals"}, Props: map[string]any{"subtitle": "Up to 25% off curated essentials", "badge": "FLASH SALE", "hours_remaining": 11, "cta_label": "Shop Now"}},
			{ID: "blk-home-bento", Type: "bento_grid", Title: "Curated Collections", DataBinding: "woo:featured", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "categories"}, Props: map[string]any{"primary_tile": bentoPrimary, "secondary_tiles": bentoSecondary}},
			{ID: "blk-home-cats", Type: "category_strip", Title: "Browse Categories", DataBinding: "woo:categories", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "categories"}, Props: map[string]any{"layout_style": "photo_circles"}},
			{ID: "blk-home-grid", Type: "product_grid", Title: "Featured Products", DataBinding: "woo:featured", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 6, "show_quick_add": true}},
			{ID: "blk-home-promos", Type: "promo_banner_grid", Title: "Seasonal Offers", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "deals"}, Props: map[string]any{"layout": "2-up", "banners": promos}},
			{ID: "blk-home-stories", Type: "stories_bar", Title: "Featured Highlights", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"stories": stories}},
			{ID: "blk-home-tabbed", Type: "tabbed_feed", Title: "Shop by Collection", DataBinding: "woo:all", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}},
			{ID: "blk-home-brands", Type: "brand_strip", Title: "Featured Brands", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"brands": brands}},
			{ID: "blk-home-reviews", Type: "reviews_carousel", Title: "Customer Reviews", DataBinding: "woo:reviews", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": reviews}},
			{ID: "blk-home-trust", Type: "trust_strip", Title: "Store Guarantees", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
				{"icon": "truck", "label": "Fast Delivery", "sub": "Free over $75"},
				{"icon": "shield", "label": "30-Day Returns", "sub": "Easy exchanges"},
				{"icon": "lock", "label": "Secure Pay", "sub": "Encrypted checkout"},
			}}},
		}
	}

	shopTrustItems := []map[string]string{
		{"icon": "truck", "label": "Fast Shipping", "sub": "Free over $75"},
		{"icon": "shield", "label": "30-Day Returns", "sub": "Easy exchanges"},
		{"icon": "lock", "label": "Verified Pay", "sub": "Encrypted checkout"},
	}
	cartTrustItems := []map[string]string{
		{"icon": "lock", "label": "SSL Encrypted", "sub": "Safe checkout"},
		{"icon": "truck", "label": "Tracked Delivery", "sub": "Live updates"},
		{"icon": "shield", "label": "Easy Returns", "sub": "30-day window"},
	}
	profileFaqItems := []map[string]string{
		{"q": "Where can I track my order?", "a": "Order updates appear inside your Profile tab automatically."},
		{"q": "Are payments secure?", "a": "Yes — payments run directly through your store's verified checkout."},
		{"q": "How do returns work?", "a": "Start a hassle-free exchange or refund within 30 days of delivery."},
	}
	pdpTrust1 := "Free shipping on orders over $75"
	pdpTrust2 := "30-day easy returns · Secure checkout"
	if kitID == "boutique-fashion" {
		shopTrustItems = []map[string]string{
			{"icon": "truck", "label": "Express Post", "sub": "Free over $120"},
			{"icon": "shield", "label": "Free Size Swap", "sub": "30-day exchanges"},
			{"icon": "lock", "label": "Secure Pay", "sub": "Encrypted checkout"},
		}
		cartTrustItems = []map[string]string{
			{"icon": "lock", "label": "Encrypted Bag", "sub": "Safe checkout"},
			{"icon": "truck", "label": "Express Courier", "sub": "Free over $120"},
			{"icon": "shield", "label": "Easy Exchanges", "sub": "Free size swaps"},
		}
		pdpTrust1 = "Complimentary express post over $120"
		pdpTrust2 = "Free size swaps & returns within 30 days"
	} else if kitID == "grocery-quick-add" {
		shopTrustItems = []map[string]string{
			{"icon": "truck", "label": "25-Min Delivery", "sub": "Free over $35"},
			{"icon": "shield", "label": "Freshness Guarantee", "sub": "Instant credit"},
			{"icon": "lock", "label": "Cold-Chain Pack", "sub": "Chilled transit"},
		}
		cartTrustItems = []map[string]string{
			{"icon": "truck", "label": "25-Min Express", "sub": "Free over $35"},
			{"icon": "shield", "label": "Freshness Guarantee", "sub": "Instant credit for damaged produce"},
			{"icon": "lock", "label": "Safe Checkout", "sub": "Cards & wallets"},
		}
		profileFaqItems = []map[string]string{
			{"q": "Where can I track my delivery?", "a": "Live courier ETA updates appear automatically inside your Profile tab."},
			{"q": "How does the Freshness Guarantee work?", "a": "Report any bruised or damaged produce in 1 tap for an instant credit — no return needed."},
			{"q": "When is delivery free?", "a": "Local cold-chain delivery is free on every basket over $35."},
		}
		pdpTrust1 = "Free 25-min chilled delivery over $35"
		pdpTrust2 = "Freshness Guarantee · Instant credit for damaged produce"
	}

	screens := []Screen{
		{
			ID:     "home",
			Title:  "Home",
			Icon:   "home",
			Kind:   "tab",
			Blocks: homeBlocks,
		},
		{
			ID:    "shop",
			Title: shopTitle,
			Icon:  "shopping-bag",
			Kind:  "tab",
			Blocks: func() []Block {
				blocks := []Block{
					{ID: "blk-shop-header", Type: "header", Title: shopHeaderTitle, DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"subtitle": shopHeaderSub, "right_badge": shopRightBadge}},
					{ID: "blk-shop-cats", Type: "category_strip", Title: func() string {
						if kitID == "grocery-quick-add" {
							return "Filter by Aisle"
						}
						return "Filter by Category"
					}(), DataBinding: "woo:categories", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}},
					{ID: "blk-shop-promos", Type: "promo_banner_grid", Title: "Featured Collections", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: func() string {
						if kitID == "boutique-fashion" {
							return "lookbook"
						}
						return "deals"
					}()}, Props: map[string]any{"layout": "2-up", "banners": promos}},
				}
				if kitID == "grocery-quick-add" {
					blocks = append(blocks, Block{
						ID: "blk-shop-aisle-menu", Type: "menu_list", Title: "Express Quick-Add Aisles", DataBinding: "woo:all", StylePreset: "compact", Visible: true,
						Action: TapAction{Type: "add_to_cart", Target: "cart"}, Props: map[string]any{"show_photos": true, "button_action": "quick_add"},
					})
				} else {
					blocks = append(blocks, Block{
						ID: "blk-shop-grid", Type: "product_grid", Title: func() string {
							if kitID == "boutique-fashion" {
								return "All Pieces"
							}
							return "All Products"
						}(), DataBinding: "woo:all", StylePreset: style, Visible: true,
						Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 8, "show_quick_add": true},
					})
				}
				blocks = append(blocks, Block{
					ID: "blk-shop-trust", Type: "trust_strip", Title: "Shop With Confidence", DataBinding: "custom", StylePreset: style, Visible: true,
					Action: TapAction{Type: "none"}, Props: map[string]any{"items": shopTrustItems},
				})
				return blocks
			}(),
		},
		{
			ID:    "search",
			Title: "Search",
			Icon:  "search",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-search-bar", Type: "search_bar", Title: "Search products & collections...", DataBinding: "woo:search", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"enable_barcode": false, "recent_searches": recentSearches}},
				{ID: "blk-search-cats", Type: "category_strip", Title: "Popular Categories", DataBinding: "woo:categories", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}},
				{ID: "blk-search-trending", Type: "product_carousel", Title: "Trending Now", DataBinding: "woo:featured", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"limit": 6}},
				{ID: "blk-search-cta", Type: "cta_banner", Title: "Browse Full Collection", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": "Filter by category, compare prices, and add in one tap.", "cta_label": "Open " + shopTitle}},
			},
		},
		{
			ID:    "cart",
			Title: cartTitle,
			Icon:  "shopping-cart",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-cart-header", Type: "header", Title: cartHeaderTitle, DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-cart-items", Type: "cart_summary", Title: "Order Summary", DataBinding: "woo:cart", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"free_shipping_threshold": freeThreshold, "promo_placeholder": announceCode}},
				{ID: "blk-cart-checkout", Type: "checkout_handoff", Title: "Secure Checkout", DataBinding: "woo:checkout", StylePreset: style, Visible: true, Action: TapAction{Type: "open_url", Target: "/checkout"}, Props: map[string]any{"button_label": "Proceed to Checkout", "note": "Secure checkout with full card, wallet & coupon support."}},
				{ID: "blk-cart-upsell", Type: "product_carousel", Title: "Complete Your Order", DataBinding: "woo:featured", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"limit": 4, "exclude_cart_items": true}},
				{ID: "blk-cart-trust", Type: "trust_strip", Title: "Checkout Guarantees", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": cartTrustItems}},
			},
		},
		{
			ID:    "profile",
			Title: "Profile",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-profile-card", Type: "profile_card", Title: "Customer Account", DataBinding: "wp:account", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"enable_biometric": false, "show_reorder": true, "show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-profile-perks", Type: "cta_banner", Title: "Member Perks & Alerts", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": "Get instant order tracking, faster re-orders, and early access to seasonal drops.", "cta_label": "Explore " + shopTitle}},
				{ID: "blk-profile-faq", Type: "faq_accordion", Title: "Help & Delivery", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": profileFaqItems}},
				func() Block {
					if kitID == "grocery-quick-add" {
						return Block{ID: "blk-profile-loc", Type: "location_hours", Title: "Delivery Zones & Market Hours", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
							"status_label": "Delivering Now", "is_open": true, "address": "190 Harvest Row, Local Express Hub", "phone": "+1 (415) 555-0160",
							"hours": []map[string]string{{"day": "Daily Delivery", "time": "7:00 AM – 10:00 PM"}, {"day": "Curbside Pickup", "time": "8:00 AM – 9:00 PM"}},
						}}
					}
					return Block{ID: "blk-profile-loy", Type: "loyalty_card", Title: "Member Perks Pass", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
						"program_name": appName + " Rewards", "tier": "INSIDER", "points_label": "320 pts", "stamps_filled": 5, "stamps_total": 8, "reward_label": "3 more orders unlock free express shipping for life", "code": announceCode,
					}}
				}(),
				{ID: "blk-profile-legal", Type: "legal_links", Title: "Legal & Privacy", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		func() Screen {
			if kitID == "boutique-fashion" {
				return Screen{
					ID: "lookbook", Title: "Lookbook", Icon: "sparkles", Kind: "tab",
					Blocks: []Block{
						{ID: "blk-lb-hdr", Type: "header", Title: "Editorial Lookbook", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": "Autumn Capsule '26 · Copenhagen", "right_badge": "Catalog"}},
						{ID: "blk-lb-hero", Type: "hero_slider", Title: "Natural Linen & Tailored Silhouettes", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"badge": "LOOKBOOK EDIT", "subtitle": "Thoughtful everyday pieces designed to layer across seasons.", "cta_label": "Shop the Edit", "photo": "fashionTrench"}},
						{ID: "blk-lb-gallery", Type: "image_gallery", Title: "Seasonal Lookbook Gallery", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
							"layout": "grid_2",
							"aspect": "portrait",
							"items": []map[string]string{
								{"photo": "fashionTrench", "caption": "Structured Belgian Linen Trench"},
								{"photo": "fashionKnit", "caption": "Oatmeal Merino Ribbed Crewneck"},
								{"photo": "fashionTote", "caption": "Pebbled Cognac Leather Tote"},
								{"photo": "fashion", "caption": "Autumn Studio Capsule"},
							},
						}},
						{ID: "blk-lb-size", Type: "faq_accordion", Title: "Size & Fit Guide", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
							{"q": "How do your garments fit?", "a": "Tailored yet relaxed — take your usual size, or size down for a sharper shoulder."},
							{"q": "Are exchanges complimentary?", "a": "Yes — instant size exchanges ship free within 30 days."},
						}}},
					},
				}
			}
			if kitID == "grocery-quick-add" {
				return Screen{
					ID: "deals", Title: "Weekly Deals", Icon: "tag", Kind: "tab",
					Blocks: []Block{
						{ID: "blk-gd-hdr", Type: "header", Title: "Weekly Market Deals", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"subtitle": "Fresh harvest savings & fast reorder", "right_badge": "Basket"}},
						{ID: "blk-gd-flash", Type: "flash_sale_countdown", Title: "Fresh Harvest Box · 20% Off", DataBinding: "woo:on_sale", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"badge": "WEEKLY DROP", "subtitle": "Organic produce, warm sourdough & farm eggs", "hours_remaining": 18}},
						{ID: "blk-gd-loy", Type: "loyalty_card", Title: "Market Basket Rewards", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"program_name": appName + " Club", "tier": "LOCAL MEMBER", "points_label": "5 / 6 Orders", "stamps_filled": 5, "stamps_total": 6, "reward_label": "Next basket includes a free sourdough loaf", "code": "FRESH10"}},
						{ID: "blk-gd-loc", Type: "location_hours", Title: "Delivery Zones & Hours", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"status_label": "25-Min Express", "is_open": true, "address": "190 Harvest Row, Local Express Hub", "phone": "+1 (415) 555-0160", "hours": []map[string]string{{"day": "Daily Delivery", "time": "7:00 AM – 10:00 PM"}}}},
					},
				}
			}
			return Screen{
				ID: "deals", Title: "Deals & Drops", Icon: "tag", Kind: "tab",
				Blocks: []Block{
					{ID: "blk-ms-d-hdr", Type: "header", Title: "Deals & Collections", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"subtitle": "Limited drops & bundle savings", "right_badge": "Cart"}},
					{ID: "blk-ms-d-flash", Type: "flash_sale_countdown", Title: "48-Hour Flash Collection", DataBinding: "woo:on_sale", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"badge": "LIMITED DROP", "subtitle": "Save up to 31% on studio bestsellers", "hours_remaining": 14}},
					{ID: "blk-ms-d-bento", Type: "bento_grid", Title: "Curated Bundles", DataBinding: "woo:featured", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"primary_tile": bentoPrimary, "secondary_tiles": bentoSecondary}},
					{ID: "blk-ms-d-car", Type: "product_carousel", Title: "On Sale Now", DataBinding: "woo:on_sale", StylePreset: style, Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"mode": "on_sale", "limit": 6}},
				},
			}
		}(),
	}

	if kitID == "modern-shop" {
		screens = append(screens, Screen{
			ID:    "categories",
			Title: "Categories",
			Icon:  "grid",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-cat-hdr", Type: "header", Title: "Shop by Category", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"subtitle": "Browse departments & subcategories", "right_badge": "Cart"}},
				{ID: "blk-cat-grid", Type: "category_grid", Title: "All Departments", DataBinding: "woo:categories", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"columns": 2, "card_style": "photo_overlay", "show_count": true, "show_subcategories": true}},
				{ID: "blk-cat-promos", Type: "promo_banner_grid", Title: "Curated Highlights", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "open_screen", Target: "deals"}, Props: map[string]any{"layout": "2-up", "banners": promos}},
				{ID: "blk-cat-trust", Type: "trust_strip", Title: "Store Guarantees", DataBinding: "custom", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": shopTrustItems}},
			},
		})
	}

	screens = append(screens,
		Screen{
			ID:    "product_detail",
			Title: "Product Detail",
			Icon:  "package",
			Kind:  "detail",
			Blocks: []Block{
				{
					ID:          "blk-pdp-main",
					Type:        "product_detail",
					Title:       "Product Overview",
					DataBinding: "woo:product_current",
					StylePreset: style,
					Visible:     true,
					Action:      TapAction{Type: "none"},
					Props: map[string]any{
						"pdp_preset": func() string {
							if kitID == "boutique-fashion" {
								return "editorial"
							}
							if kitID == "grocery-quick-add" {
								return "compact"
							}
							return "classic"
						}(),
						"details_style":    "tabs",
						"show_buy_now":     true,
						"show_qty_stepper": true,
						"show_specs":       true,
						"show_reviews":     true,
						"show_related":     true,
						"show_recent":      true,
						"show_trust_bar":   true,
						"show_sku_stock":   true,
						"show_size_guide":  kitID == "boutique-fashion",
						"size_guide_slug":  "size-guide",
						"trust_item_1":     pdpTrust1,
						"trust_item_2":     pdpTrust2,
					},
				},
			},
		},
		Screen{
			ID:    "post_detail",
			Title: "Post Detail",
			Icon:  "file-text",
			Kind:  "detail",
			Blocks: []Block{
				{ID: "blk-post-main", Type: "post_detail", Title: "Article Reader", DataBinding: "wp:post_current", StylePreset: style, Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"enable_tts": false, "show_font_controls": true, "show_ugc_report": true}},
			},
		},
	)
	return screens
}

func newsScreens(appName string) []Screen {
	return []Screen{
		{
			ID:    "home",
			Title: "Today",
			Icon:  "newspaper",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-news-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"header_style": "editorial", "subtitle": "MORNING EDITION · DAILY BRIEFING", "right_badge": "Saved"}},
				{ID: "blk-news-cats", Type: "category_strip", Title: "Sections", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "topics"}},
				{ID: "blk-news-hero", Type: "hero_slider", Title: "Why Independent Publishers Are Launching Native Apps", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"hero_style": "card", "badge": "COVER STORY", "subtitle": "Direct reader habits, instant offline longreads, and calm typography without algorithm tax.", "cta_label": "Read Feature", "photo": "news"}},
				{ID: "blk-news-bento", Type: "bento_grid", Title: "Editor's Visual Picks", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "topics"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "DEEP DIVE", "title": "Future of Independent Media", "meta": "6 min read · Tech", "photo": "news"},
					"secondary_tiles": []map[string]any{
						{"badge": "DESIGN", "title": "Calm Interfaces", "meta": "4 min read", "photo": "editorial"},
						{"badge": "WORK", "title": "Studio Culture", "meta": "5 min read", "photo": "heroDesk"},
					},
				}},
				{ID: "blk-news-feed", Type: "posts_feed", Title: "Latest Stories", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 6, "show_excerpt": true}},
				{ID: "blk-news-stories", Type: "stories_bar", Title: "Quick Briefings", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "topics"}, Props: map[string]any{"stories": []map[string]any{
					{"id": "n1", "label": "Top Story", "badge": "LEAD", "headline": "Publishers Go Direct", "subtitle": "Why independent newsrooms are launching native mobile apps.", "cta_label": "Read Lead", "photo": "news", "target": "topics", "color": "#C2410C"},
					{"id": "n2", "label": "Climate", "badge": "ENERGY", "headline": "Solar Microgrids", "subtitle": "Coastal cities cut peak grid strain by 38%.", "cta_label": "Explore", "photo": "realestate", "target": "topics", "color": "#059669"},
					{"id": "n3", "label": "Design", "badge": "CRAFT", "headline": "Calm Small Screens", "subtitle": "Editorial typography & zero-clutter reading.", "cta_label": "Read", "photo": "editorial", "target": "topics", "color": "#B45309"},
					{"id": "n4", "label": "Audio", "badge": "LISTEN", "headline": "5-Min Briefing", "subtitle": "Listen hands-free to today's top stories.", "cta_label": "Listen", "photo": "podcast", "target": "topics", "color": "#7C3AED"},
				}}},
				{ID: "blk-news-video", Type: "video_spotlight", Title: "Evening Video Dispatch", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "edition"}, Props: map[string]any{"subtitle": "3-minute visual recap of today's headlines", "duration": "3:12", "photo": "news"}},
				{ID: "blk-news-bureaus", Type: "brand_strip", Title: "Desks & Bureaus", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "topics"}, Props: map[string]any{"brands": []string{"San Francisco", "London", "Tokyo", "Berlin", "Austin"}}},
				{ID: "blk-news-announce", Type: "announcement_bar", Title: "Morning Briefing Ready · Offline & Audio Enabled", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "edition"}, Props: map[string]any{"message": "Offline & Audio Narration Enabled on Every Article"}},
				{ID: "blk-news-cta", Type: "cta_banner", Title: "Listen on Your Commute", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"subtitle": "Every saved story caches offline with built-in audio narration.", "cta_label": "Saved Stories"}},
			},
		},
		{
			ID:    "topics",
			Title: "Topics",
			Icon:  "compass",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-topics-header", Type: "header", Title: "Topics", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Curated desks & longreads"}},
				{ID: "blk-topics-cats", Type: "category_strip", Title: "All Sections", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-topics-feed", Type: "posts_feed", Title: "Editor Picks", DataBinding: "wp:latest_posts", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
				{ID: "blk-topics-news", Type: "newsletter_card", Title: "Morning Briefing", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "submit_form", Target: "newsletter"}, Props: map[string]any{"incentive": "Delivered at 7 AM — top stories, zero noise.", "button_label": "Subscribe"}},
			},
		},
		{
			ID:    "search",
			Title: "Search",
			Icon:  "search",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-news-search", Type: "search_bar", Title: "Search articles & authors...", DataBinding: "wp:search", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
				{ID: "blk-news-s-cats", Type: "category_strip", Title: "Explore Sections", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "topics"}},
				{ID: "blk-news-s-trending", Type: "posts_feed", Title: "Trending Stories", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 3, "show_excerpt": false}},
				{ID: "blk-news-s-cta", Type: "cta_banner", Title: "Morning Briefing Ready", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "home"}, Props: map[string]any{"subtitle": "Read top stories offline with adjustable typography and audio narration.", "cta_label": "Read Today's Edition"}},
			},
		},
		{
			ID:    "profile",
			Title: "Saved",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-news-profile", Type: "profile_card", Title: "Reader Profile", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-news-profile-cta", Type: "cta_banner", Title: "Offline Reading Ready", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "home"}, Props: map[string]any{"subtitle": "Articles stay cached locally for flights and commutes.", "cta_label": "Open Today"}},
				{ID: "blk-news-faq", Type: "faq_accordion", Title: "Reader Help", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "How does offline reading work?", "a": "Stories you open or save stay cached on your device automatically."},
					{"q": "Can I listen to articles?", "a": "Yes — tap Listen inside any article for hands-free audio narration."},
				}}},
				{ID: "blk-news-legal", Type: "legal_links", Title: "Editorial & Privacy Policy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "edition", Title: "Edition & Audio", Icon: "sparkles", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-news-ed-hdr", Type: "header", Title: "Daily Edition & Briefings", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Morning audio dispatch & video recaps"}},
				{ID: "blk-news-ed-vid", Type: "video_spotlight", Title: "Evening Video Dispatch", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "topics"}, Props: map[string]any{"badge": "BREAKING", "duration": "3:12", "subtitle": "Today's top 3 headlines in 3 minutes", "photo": "news"}},
				{ID: "blk-news-ed-tl", Type: "schedule_timeline", Title: "Audio Briefing Schedule", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "home"}, Props: map[string]any{
					"items": []map[string]string{
						{"time": "06:30 AM", "title": "Morning 5-Minute Briefing", "meta": "Audio & offline transcript", "tag": "AUDIO"},
						{"time": "12:00 PM", "title": "Midday Markets & Tech Desk", "meta": "San Francisco & London bureaus", "tag": "LIVE"},
						{"time": "06:00 PM", "title": "Evening Longread Digest", "meta": "3 curated deep dives", "tag": "EDITION"},
					},
				}},
				{ID: "blk-news-ed-form", Type: "newsletter_card", Title: "Morning Briefing — Delivered at 7 AM", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "submit_form", Target: "newsletter"}, Props: map[string]any{"incentive": "One crisp editorial digest every morning — offline & audio ready.", "button_label": "Join Dispatch", "card_style": "soft_tint"}},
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
				{ID: "blk-biz-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"header_style": "standard", "subtitle": "Preventive Care & Studio", "right_badge": "Book"}},
				{ID: "blk-biz-hero", Type: "hero_slider", Title: "Calm, Unhurried Modern Care", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"hero_style": "split_promo", "subtitle": "Book appointments, browse care guides, and message our doctors in one tap.", "cta_label": "Book Visit", "badge": "SAME-WEEK SLOTS", "photo": "clinic"}},
				{ID: "blk-biz-trust", Type: "trust_strip", Title: "Practice Standards", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "star", "label": "4.9★ Rated", "sub": "400+ patients"},
					{"icon": "clock", "label": "Same-Week", "sub": "Flexible slots"},
					{"icon": "shield", "label": "Board Certified", "sub": "Direct care"},
				}}},
				{ID: "blk-biz-quick", Type: "quick_action_grid", Title: "Quick Patient Actions", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"columns": 4,
					"items": []map[string]string{
						{"label": "Book Visit", "icon": "calendar", "target": "book", "color": "#0D9488"},
						{"label": "Services", "icon": "layers", "target": "services", "color": "#0284C7"},
						{"label": "Specialists", "icon": "user", "target": "profile", "color": "#059669"},
						{"label": "Message", "icon": "message-circle", "target": "contact", "color": "#6366F1"},
					},
				}},
				{ID: "blk-biz-features", Type: "feature_cards", Title: "Core Services", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "services"}, Props: map[string]any{"items": []map[string]string{
					{"title": "Initial Consultation", "meta": "$140 · 45 min", "desc": "Comprehensive review, baseline diagnostics, and clear written care plan."},
					{"title": "Focused Care Sprint", "meta": "$390 · 3 visits", "desc": "Dedicated specialist follow-ups with priority messaging inside the app."},
					{"title": "Annual Wellness Plan", "meta": "$790 / yr", "desc": "Quarterly check-ins, preventive labs, and same-week scheduling."},
				}}},
				{ID: "blk-biz-bento", Type: "bento_grid", Title: "Inside Our Studio", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "services"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "WELLNESS", "title": "Calm Consultation Suites", "meta": "45-min visits · Mon–Sat", "photo": "clinic"},
					"secondary_tiles": []map[string]any{
						{"badge": "PLANS", "title": "Annual Care", "meta": "From $140", "photo": "editorial"},
						{"badge": "VIRTUAL", "title": "Video Check-Ins", "meta": "Same-day", "photo": "heroDesk"},
					},
				}},
				{ID: "blk-biz-video", Type: "video_spotlight", Title: "Tour Our Reception & Care Lounge", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"subtitle": "Walk through our daylight studio before your visit", "duration": "1:50", "photo": "clinic"}},
				{ID: "blk-biz-posts", Type: "posts_feed", Title: "Patient Guides & Stories", DataBinding: "wp:latest_posts", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
				{ID: "blk-biz-reviews", Type: "reviews_carousel", Title: "Client Testimonials", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Rachel T.", "rating": 5, "text": "The calmest, most thorough checkup I have ever had — zero waiting room rush.", "verified": false},
					{"author": "David M.", "rating": 5, "text": "Booking and messaging my care coordinator in the app saved hours.", "verified": false},
					{"author": "Ananya K.", "rating": 5, "text": "Clear written follow-up plan right on my phone after every visit.", "verified": false},
				}}},
				{ID: "blk-biz-cta", Type: "cta_banner", Title: "Ready for Your First Visit?", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"subtitle": "Send a quick note — our team replies within one business day.", "cta_label": "Book Now"}},
			},
		},
		{
			ID:    "services",
			Title: "Services",
			Icon:  "layers",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-srv-header", Type: "header", Title: "Services & Plans", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"subtitle": "Transparent care & advisory packages", "right_badge": "Book"}},
				{ID: "blk-srv-hero", Type: "hero_slider", Title: "Unhurried 1-on-1 Sessions", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"badge": "ACCEPTING CLIENTS", "subtitle": "Clear timelines, direct clinician access, and personalized follow-up plans.", "cta_label": "Request Slot", "photo": "clinic"}},
				{ID: "blk-srv-cards", Type: "feature_cards", Title: "Packages", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"items": []map[string]string{
					{"title": "Initial Consultation", "meta": "$140 · 45 min", "desc": "Comprehensive review, baseline diagnostics, and written action plan."},
					{"title": "Focused Care Sprint", "meta": "$390 · 3 visits", "desc": "Dedicated specialist follow-ups with priority messaging inside the app."},
					{"title": "Annual Wellness Plan", "meta": "$790 / yr", "desc": "Quarterly check-ins, preventive labs, and same-week scheduling."},
				}}},
				{ID: "blk-srv-faq", Type: "faq_accordion", Title: "Common Questions", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "How quickly can I book an appointment?", "a": "Most new clients are scheduled within the same week."},
					{"q": "Are virtual follow-ups available?", "a": "Yes — both in-person studio visits and video check-ins are included."},
				}}},
			},
		},
		{
			ID:    "contact",
			Title: "Contact",
			Icon:  "mail",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-cnt-header", Type: "header", Title: "Get in Touch", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Fast replies within 1 business day"}},
				{ID: "blk-cnt-form", Type: "contact_form", Title: "Book a Consultation", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "contact"}, Props: map[string]any{"button_label": "Send Inquiry", "fields": []string{"Full Name", "Email", "Preferred Day & Notes"}}},
				{ID: "blk-cnt-hours", Type: "location_hours", Title: "Locations & Clinic Hours", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "420 Market St, Suite 300, San Francisco, CA", "phone": "+1 (415) 555-0192",
					"hours": []map[string]string{{"day": "Mon – Fri", "time": "8:30 AM – 6:30 PM"}, {"day": "Saturday", "time": "9:00 AM – 4:00 PM"}},
				}},
				{ID: "blk-cnt-faq", Type: "faq_accordion", Title: "Before Your Visit", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Is parking available on-site?", "a": "Yes — two hours of complimentary garage validation at reception."},
					{"q": "Can I reschedule inside the app?", "a": "Send a quick note here at least 24 hours before your visit."},
				}}},
			},
		},
		{
			ID:    "profile",
			Title: "About",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-abt-header", Type: "header", Title: "About " + appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Dedicated to thoughtful care & craft"}},
				{ID: "blk-abt-hero", Type: "hero_slider", Title: "Meet Our Specialists", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"badge": "ESTABLISHED 2018", "subtitle": "A warm, modern practice focused on calm consultations and measurable outcomes.", "cta_label": "Book a Visit", "photo": "clinic"}},
				{ID: "blk-abt-trust", Type: "trust_strip", Title: "Why Clients Choose Us", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "star", "label": "4.9★ Rating", "sub": "400+ reviews"},
					{"icon": "clock", "label": "Same-Week", "sub": "Flexible slots"},
					{"icon": "shield", "label": "Board Certified", "sub": "Trusted team"},
				}}},
				{ID: "blk-abt-team", Type: "team_grid", Title: "Doctors & Care Leadership", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Dr. Elena Vance", "role": "Clinical Director", "meta": "MD · 14 yrs", "initials": "EV"},
						{"name": "Marcus Thorne", "role": "Lead Coordinator", "meta": "4.9★ · 9 yrs", "initials": "MT"},
					},
				}},
				{ID: "blk-abt-cta", Type: "cta_banner", Title: "Start With a Calm Conversation", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"subtitle": "Book an available slot directly or message our reception desk.", "cta_label": "Book Appointment"}},
				{ID: "blk-abt-profile", Type: "profile_card", Title: "Client Account", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_delete_account": true}},
				{ID: "blk-abt-legal", Type: "legal_links", Title: "Patient Privacy & Policies", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "book", Title: "Book Visit", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-biz-bk-hdr", Type: "header", Title: "Book Appointment", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Same-week clinic & video consultations"}},
				{ID: "blk-biz-bk-slots", Type: "booking_slots", Title: "Select Available Slot", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "clinic_booking"}, Props: map[string]any{
					"subtitle": "Pick a day and consultation window", "service_label": "45-Min Visit", "dates": []string{"Today", "Tomorrow", "Thu 14", "Fri 15", "Sat 16"}, "slots": []string{"9:00 AM", "10:30 AM", "1:00 PM", "2:30 PM", "4:00 PM"}, "button_label": "Confirm Appointment",
				}},
				{ID: "blk-biz-bk-team", Type: "team_grid", Title: "Choose Your Specialist", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Dr. Elena Vance", "role": "Preventive Care", "meta": "Next: Tomorrow", "initials": "EV"},
						{"name": "Dr. Samir Patel", "role": "Sports & Wellness", "meta": "Next: Today", "initials": "SP"},
					},
				}},
				{ID: "blk-biz-bk-loc", Type: "location_hours", Title: "Downtown Suite & Parking", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "420 Market St, Suite 300, San Francisco, CA", "phone": "+1 (415) 555-0192",
					"hours": []map[string]string{{"day": "Mon – Fri", "time": "8:30 AM – 6:30 PM"}, {"day": "Saturday", "time": "9:00 AM – 4:00 PM"}},
				}},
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
				{ID: "blk-rest-announce", Type: "announcement_bar", Title: "Order Ahead & Skip the Morning Queue", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"message": "Order Ahead · Hot Pickup in 15 Mins", "code": "WELCOME10"}},
				{ID: "blk-rest-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"header_style": "standard", "subtitle": "Wood-Fired Kitchen & Espresso", "right_badge": "Order"}},
				{ID: "blk-rest-stories", Type: "stories_bar", Title: "Fresh Out of the Oven", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"stories": []map[string]any{
					{"id": "r1", "label": "Wood-Fired", "badge": "HOT", "headline": "72h Sourdough Pizza", "subtitle": "Oak-fired at 480°C with San Marzano tomatoes.", "cta_label": "Order Pizza", "photo": "restaurant", "target": "shop", "color": "#B45309"},
					{"id": "r2", "label": "Espresso", "badge": "BREW", "headline": "Iced Citrus Espresso", "subtitle": "Single-origin espresso & warm flaky croissants.", "cta_label": "See Drinks", "photo": "restaurantEspresso", "target": "shop", "color": "#9A3412"},
					{"id": "r3", "label": "Bowls", "badge": "FRESH", "headline": "Burrata & Heirloom Bowl", "subtitle": "Creamy burrata, basil oil & charred sourdough.", "cta_label": "Order Bowl", "photo": "restaurantBowl", "target": "shop", "color": "#047857"},
					{"id": "r4", "label": "Bakery", "badge": "WARM", "headline": "Country Sourdough", "subtitle": "Stone-baked loaves & rosemary flatbread.", "cta_label": "Full Menu", "photo": "groceryBakery", "target": "shop", "color": "#B45309"},
				}}},
				{ID: "blk-rest-bento", Type: "bento_grid", Title: "Chef's Table Tonight", DataBinding: "woo:featured", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "CHEF PICK", "title": "Wood-Fired Margherita", "meta": "$16.50 · 72h Dough", "photo": "restaurant"},
					"secondary_tiles": []map[string]any{
						{"badge": "BOWLS", "title": "Burrata & Heirloom", "meta": "$14.00", "photo": "restaurantBowl"},
						{"badge": "ESPRESSO", "title": "Espresso & Croissant", "meta": "$5.75", "photo": "restaurantEspresso"},
					},
				}},
				{ID: "blk-rest-cats", Type: "category_strip", Title: "Menu Categories", DataBinding: "woo:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}},
				{ID: "blk-rest-dishes", Type: "product_grid", Title: "Chef Signatures", DataBinding: "woo:featured", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 6, "show_quick_add": true}},
				{ID: "blk-rest-promos", Type: "promo_banner_grid", Title: "Daily Specials", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"layout": "2-up", "banners": []map[string]any{
					{"badge": "MORNING", "title": "Espresso + Croissant", "subtitle": "Save 15% before 11 AM", "cta": "Order", "photo": "restaurantEspresso"},
					{"badge": "LUNCH", "title": "Harvest Bowl Duo", "subtitle": "2 bowls + flatbread $28", "cta": "Menu", "photo": "restaurantBowl"},
				}}},
				{ID: "blk-rest-hero", Type: "hero_slider", Title: "Reserve the Heated Patio", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "reserve"}, Props: map[string]any{"hero_style": "split_promo", "subtitle": "Evening wood-fired tasting tables & weekend brunch reservations.", "cta_label": "Reserve Table", "badge": "PATIO OPEN", "photo": "restaurant"}},
				{ID: "blk-rest-video", Type: "video_spotlight", Title: "Inside Our Wood-Fired Oven", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": "How we ferment our country sourdough for 72 hours", "duration": "1:40", "photo": "restaurant"}},
				{ID: "blk-rest-reviews", Type: "reviews_carousel", Title: "Guest Favorites", DataBinding: "woo:reviews", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Marco V.", "rating": 5, "text": "Best blistered sourdough crust in town — hot pickup took 12 minutes.", "verified": false},
					{"author": "Nina C.", "rating": 5, "text": "The citrus espresso tonic and warm croissant combo is unbeatable.", "verified": false},
					{"author": "Leo G.", "rating": 5, "text": "Super easy allergy notes and instant Apple Pay checkout.", "verified": false},
				}}},
				{ID: "blk-rest-hours", Type: "location_hours", Title: "Kitchen Hours & Patio", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "reserve"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "214 Harbor Ave, Waterfront District", "phone": "+1 (415) 555-0144",
					"hours": []map[string]string{{"day": "Daily Kitchen", "time": "7:30 AM – 10:00 PM"}, {"day": "Espresso Bar", "time": "7:00 AM – 6:00 PM"}},
				}},
			},
		},
		{
			ID:    "shop",
			Title: "Menu",
			Icon:  "shopping-bag",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-menu-header", Type: "header", Title: "Full Menu", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"subtitle": "Wood-fired kitchen, fresh bowls & espresso", "right_badge": "Order"}},
				{ID: "blk-menu-cats", Type: "category_strip", Title: "Filter Courses", DataBinding: "woo:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-menu-list", Type: "menu_list", Title: "Dishes & Espresso Bar", DataBinding: "woo:all", StylePreset: "compact", Visible: true, Action: TapAction{Type: "add_to_cart", Target: "cart"}, Props: map[string]any{"show_photos": true, "button_action": "quick_add"}},
				{ID: "blk-menu-notes", Type: "trust_strip", Title: "Kitchen Standards", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "clock", "label": "15 Min Pickup", "sub": "Baked to order"},
					{"icon": "star", "label": "72h Sourdough", "sub": "Fresh daily"},
					{"icon": "shield", "label": "Allergy Notes", "sub": "Handled safely"},
				}}},
			},
		},
		{
			ID:    "search",
			Title: "Search",
			Icon:  "search",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-rest-search", Type: "search_bar", Title: "Search dishes, coffee, allergens...", DataBinding: "woo:search", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"recent_searches": []string{"Margherita", "Burrata", "Espresso"}}},
				{ID: "blk-rest-s-cats", Type: "category_strip", Title: "Popular Courses", DataBinding: "woo:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}},
				{ID: "blk-rest-s-favs", Type: "product_carousel", Title: "Guest Favorites", DataBinding: "woo:featured", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"limit": 6}},
				{ID: "blk-rest-s-cta", Type: "cta_banner", Title: "Skip the Counter Queue", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": "Order wood-fired dishes and espresso ahead for hot counter pickup.", "cta_label": "Browse Full Menu"}},
			},
		},
		{
			ID:    "cart",
			Title: "Order",
			Icon:  "shopping-cart",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-rest-cart-h", Type: "header", Title: "Your Order", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-rest-cart", Type: "cart_summary", Title: "Order Items & Kitchen Notes", DataBinding: "woo:cart", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"order_notes_enabled": true, "free_shipping_threshold": 30, "promo_placeholder": "WELCOME10"}},
				{ID: "blk-rest-checkout", Type: "checkout_handoff", Title: "Place Order", DataBinding: "woo:checkout", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_url", Target: "/checkout"}, Props: map[string]any{"button_label": "Complete Pickup Order", "note": "Freshly prepared for hot counter pickup or local delivery."}},
				{ID: "blk-rest-upsell", Type: "product_carousel", Title: "Pair With Espresso or Bakery", DataBinding: "woo:featured", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"limit": 4, "exclude_cart_items": true}},
			},
		},
		{
			ID:    "profile",
			Title: "Info",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-rest-profile", Type: "profile_card", Title: "Guest Account & Rewards", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_reorder": true, "show_delete_account": true}},
				{ID: "blk-rest-p-hours", Type: "location_hours", Title: "Kitchen Hours & Patio", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "214 Harbor Ave, Waterfront District", "phone": "+1 (415) 555-0144",
					"hours": []map[string]string{{"day": "Daily Kitchen", "time": "7:30 AM – 10:00 PM"}, {"day": "Weekend Brunch", "time": "8:00 AM – 2:30 PM"}},
				}},
				{ID: "blk-rest-faq", Type: "faq_accordion", Title: "Dietary & Pickup FAQ", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Can I add allergy notes?", "a": "Yes — add dietary or preparation notes right before checkout."},
					{"q": "How long does pickup take?", "a": "Most orders are ready in 12-18 minutes."},
				}}},
				{ID: "blk-rest-legal", Type: "legal_links", Title: "Legal & Privacy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "reserve", Title: "Reserve Table", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-rest-res-hdr", Type: "header", Title: "Reserve a Table", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Dining room & heated Harbor Ave patio"}},
				{ID: "blk-rest-res-slots", Type: "booking_slots", Title: "Select Evening or Brunch Table", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "table_reservation"}, Props: map[string]any{
					"subtitle": "Instant table confirmation · Parties of 2–8", "service_label": "Table for 2–4", "dates": []string{"Tonight", "Tomorrow", "Fri 15", "Sat 16", "Sun 17"}, "slots": []string{"5:30 PM", "6:15 PM", "7:00 PM", "7:45 PM", "8:30 PM"}, "button_label": "Reserve Table",
				}},
				{ID: "blk-rest-res-loc", Type: "location_hours", Title: "Location & Patio Hours", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "214 Harbor Ave, Waterfront District", "phone": "+1 (415) 555-0144",
					"hours": []map[string]string{{"day": "Mon – Sun", "time": "7:30 AM – 10:00 PM"}},
				}},
				{ID: "blk-rest-res-diet", Type: "faq_accordion", Title: "Allergens & Dietary Guide", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Do you offer gluten-free or vegan dishes?", "a": "Yes — gluten-free crusts and plant-based bowls are prepared on dedicated surfaces."},
					{"q": "Is patio seating dog-friendly?", "a": "Well-behaved dogs are always welcome on our heated Harbor Ave patio."},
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
				{ID: "blk-lms-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"header_style": "standard", "subtitle": "Member Academy", "right_badge": "68% Done"}},
				{ID: "blk-lms-stats", Type: "stats_counter", Title: "Learning Progress", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"value": "14/20", "label": "Lessons", "sub": "Module 4"},
					{"value": "12d", "label": "Streak", "sub": "Daily study"},
					{"value": "3", "label": "Tracks", "sub": "Enrolled"},
				}}},
				{ID: "blk-lms-hero", Type: "hero_slider", Title: "Continue Module 4: Native Architecture", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "courses"}, Props: map[string]any{"hero_style": "split_promo", "subtitle": "Offline lesson reader & hands-free audio narration ready.", "cta_label": "Resume Lesson", "badge": "IN PROGRESS", "photo": "courses"}},
				{ID: "blk-lms-video", Type: "video_spotlight", Title: "Preview Lesson: Visual Hierarchy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "syllabus"}, Props: map[string]any{"subtitle": "Watch a 4-minute sample lesson from Module 4", "duration": "4:10", "photo": "courses"}},
				{ID: "blk-lms-cats", Type: "category_strip", Title: "Learning Tracks", DataBinding: "wp:categories", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "courses"}},
				{ID: "blk-lms-courses", Type: "feature_cards", Title: "Active Courses & Progress", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "courses"}, Props: map[string]any{"items": []map[string]string{
					{"title": "Product Design Foundations", "meta": "68% Complete · 14/20", "desc": "Hands-on modules with offline reading and listen-aloud audio."},
					{"title": "Responsive Systems Lab", "meta": "25% Complete · 3/12", "desc": "Component architecture, contrast checks, and layout workflows."},
					{"title": "Design Systems for Small Screens", "meta": "New Track · 10 lessons", "desc": "Typography scales, contrast checks, and crisp card layouts."},
				}}},
				{ID: "blk-lms-bento", Type: "bento_grid", Title: "Featured Workshops", DataBinding: "wp:latest_posts", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "courses"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "POPULAR", "title": "Calm Native Mobile Design", "meta": "12 lessons · 4.9★", "photo": "courses"},
					"secondary_tiles": []map[string]any{
						{"badge": "PROTOTYPE", "title": "Live WP Data", "meta": "8 lessons", "photo": "heroDesk"},
						{"badge": "SHIP", "title": "Store Playbook", "meta": "6 lessons", "photo": "editorial"},
					},
				}},
				{ID: "blk-lms-lessons", Type: "posts_feed", Title: "Recent Lessons", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 4, "show_excerpt": true}},
				{ID: "blk-lms-reviews", Type: "reviews_carousel", Title: "Student Outcomes", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Jordan P.", "rating": 5, "text": "Finished Module 4 on my flight using offline caching and audio mode.", "verified": false},
					{"author": "Mei L.", "rating": 5, "text": "Best practical design curriculum — shipped my first client app in a week.", "verified": false},
					{"author": "Carlos R.", "rating": 5, "text": "Clean checklists with zero fluff or outdated screenshots.", "verified": false},
				}}},
				{ID: "blk-lms-trust", Type: "trust_strip", Title: "Included With Membership", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "clock", "label": "Offline Study", "sub": "Cached locally"},
					{"icon": "star", "label": "Certificates", "sub": "Track progress"},
					{"icon": "shield", "label": "Audio Mode", "sub": "Listen anywhere"},
				}}},
			},
		},
		{
			ID:    "courses",
			Title: "Courses",
			Icon:  "layers",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-lms-c-header", Type: "header", Title: "Course Library", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "syllabus"}, Props: map[string]any{"subtitle": "Self-paced video & audio tracks", "right_badge": "Syllabus"}},
				{ID: "blk-lms-c-cats", Type: "category_strip", Title: "Filter Tracks", DataBinding: "wp:categories", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-lms-c-feed", Type: "posts_feed", Title: "All Modules", DataBinding: "wp:latest_posts", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
				{ID: "blk-lms-c-news", Type: "newsletter_card", Title: "New Lesson Drop Alerts", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "newsletter"}, Props: map[string]any{"incentive": "Get notified every Friday when fresh studio lessons & templates launch.", "button_label": "Notify Me"}},
			},
		},
		{
			ID:    "search",
			Title: "Search",
			Icon:  "search",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-lms-search", Type: "search_bar", Title: "Search courses & lessons...", DataBinding: "wp:search", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"recent_searches": []string{"UI Design", "WordPress", "Launch"}}},
				{ID: "blk-lms-s-cats", Type: "category_strip", Title: "Browse Learning Tracks", DataBinding: "wp:categories", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "courses"}},
				{ID: "blk-lms-s-news", Type: "newsletter_card", Title: "Weekly Study Digest", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "newsletter"}, Props: map[string]any{"incentive": "Receive curated lesson guides and new workshop openings.", "button_label": "Subscribe"}},
				{ID: "blk-lms-s-cta", Type: "cta_banner", Title: "Continue Where You Left Off", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "syllabus"}, Props: map[string]any{"subtitle": "All enrolled modules stay synced with offline reading & audio playback.", "cta_label": "View Syllabus"}},
			},
		},
		{
			ID:    "profile",
			Title: "Member",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-lms-profile", Type: "profile_card", Title: "Member Profile & Certificates", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-lms-p-cta", Type: "cta_banner", Title: "68% Through Your Current Track", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "courses"}, Props: map[string]any{"subtitle": "Finish the remaining 6 lessons to unlock your completion certificate.", "cta_label": "Resume Track"}},
				{ID: "blk-lms-faq", Type: "faq_accordion", Title: "Membership Help", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Can I download lessons for offline study?", "a": "Yes — opened lessons and diagrams stay cached automatically."},
					{"q": "How do I manage my membership?", "a": "Access your active membership tier and account settings right here."},
				}}},
				{ID: "blk-lms-legal", Type: "legal_links", Title: "Academy Terms & Privacy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "syllabus", Title: "Course Syllabus", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-lms-sy-hdr", Type: "header", Title: "Course Syllabus", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "6-week structured native mobile track"}},
				{ID: "blk-lms-sy-tl", Type: "schedule_timeline", Title: "Curriculum Modules", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "courses"}, Props: map[string]any{
					"items": []map[string]string{
						{"time": "Module 01", "title": "Foundations & Design Tokens", "meta": "4 lessons · 45 min total", "tag": "DONE"},
						{"time": "Module 02", "title": "WordPress & WooCommerce APIs", "meta": "5 lessons · 68 min total", "tag": "DONE"},
						{"time": "Module 03", "title": "Offline Storage & Audio Narration", "meta": "4 lessons · 52 min total", "tag": "ACTIVE"},
						{"time": "Module 04", "title": "App Store & Play Store Launch", "meta": "5 lessons · 60 min total", "tag": "NEXT"},
					},
				}},
				{ID: "blk-lms-sy-team", Type: "team_grid", Title: "Course Instructors", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Nadia Chen", "role": "Lead Mobile Designer", "meta": "12K+ students", "initials": "NC"},
						{"name": "Samir Rao", "role": "WP Architecture Coach", "meta": "4.9★ rated", "initials": "SR"},
					},
				}},
				{ID: "blk-lms-sy-tiers", Type: "pricing_tiers", Title: "Academy Plans", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "Self-Paced Track", "price": "$39", "cycle": "/month", "badge": "ESSENTIAL", "featured": false, "features": []string{"All video & offline lessons", "Listen-aloud audio"}, "cta_label": "Enroll Now"},
						{"name": "Pro Cohort + Mentorship", "price": "$89", "cycle": "/month", "badge": "POPULAR", "featured": true, "features": []string{"Weekly live office hours", "Verified completion certificate"}, "cta_label": "Join Cohort"},
					},
				}},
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
				{ID: "blk-dir-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"header_style": "search", "subtitle": "Austin, TX · Verified Homes", "right_badge": "Tour", "search_placeholder": "Search neighborhoods, zip, or beds..."}},
				{ID: "blk-dir-quick", Type: "quick_action_grid", Title: "Property Shortcuts", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "listings"}, Props: map[string]any{
					"columns": 4,
					"items": []map[string]string{
						{"label": "Buy Home", "icon": "home", "target": "listings", "color": "#0369A1"},
						{"label": "Rentals", "icon": "map-pin", "target": "listings", "color": "#0D9488"},
						{"label": "Open House", "icon": "calendar", "target": "contact", "color": "#4F46E5"},
						{"label": "Saved", "icon": "heart", "target": "profile", "color": "#E11D48"},
					},
				}},
				{ID: "blk-dir-listings", Type: "listing_cards", Title: "Featured Residences", DataBinding: "wp:cpt", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{
					"cpt_slug": "listings",
					"subtitle": "Architectural homes & open house tours",
					"layout":   "stack",
					"items": []map[string]any{
						{"title": "Cedar Ridge Modern Villa", "price": "$485,000", "badge": "JUST LISTED", "location": "Westlake Hills · Austin, TX", "specs": []string{"4 Beds", "3 Baths", "2,840 sqft"}, "photo": "realestate"},
						{"title": "Skyline Glass Penthouse", "price": "$690,000", "badge": "OPEN SUN", "location": "Downtown District · Private EV Bay", "specs": []string{"3 Beds", "2.5 Baths", "2,120 sqft"}, "photo": "serviceCleaning"},
					},
				}},
				{ID: "blk-dir-cats", Type: "category_strip", Title: "Property Types", DataBinding: "wp:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "listings"}},
				{ID: "blk-dir-bento", Type: "bento_grid", Title: "Signature Neighborhoods", DataBinding: "wp:cpt", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "listings"}, Props: map[string]any{
					"cpt_slug":     "listings",
					"primary_tile": map[string]any{"badge": "WATERFRONT", "title": "Coastal Teak Bungalow", "meta": "$540,000 · 3 Bd · 2 Ba", "photo": "realestate"},
					"secondary_tiles": []map[string]any{
						{"badge": "LOFT", "title": "Skyline Glass Loft", "meta": "$690,000", "photo": "serviceCleaning"},
						{"badge": "GARDEN", "title": "Teak Courtyard Home", "meta": "$540,000", "photo": "travel"},
					},
				}},
				{ID: "blk-dir-video", Type: "video_spotlight", Title: "3-Minute Walkthrough: Cedar Ridge", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "agents"}, Props: map[string]any{"subtitle": "Guided architectural tour of courtyard & living spaces", "duration": "3:20", "photo": "realestate"}},
				{ID: "blk-dir-feed", Type: "posts_feed", Title: "Neighborhood Market Guides", DataBinding: "wp:latest_posts", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 3, "show_excerpt": true}},
				{ID: "blk-dir-reviews", Type: "reviews_carousel", Title: "Recent Buyers & Sellers", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Marcus & Lin", "rating": 5, "text": "Booked a private tour right in the app and closed on our villa in 28 days.", "verified": false},
					{"author": "Hannah S.", "rating": 5, "text": "Live video walkthrough made relocating from Chicago stress-free.", "verified": false},
					{"author": "Owen B.", "rating": 5, "text": "Instant alerts beat every generic listing portal by a full day.", "verified": false},
				}}},
				{ID: "blk-dir-trust", Type: "trust_strip", Title: appName + " Brokerage", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "shield", "label": "Verified Homes", "sub": "Updated daily"},
					{"icon": "clock", "label": "2-Hr Reply", "sub": "Local advisors"},
					{"icon": "star", "label": "Video Tours", "sub": "Live 1-on-1"},
				}}},
				{ID: "blk-dir-cta", Type: "cta_banner", Title: "Schedule a Private Tour", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"subtitle": "Connect with a local advisor or request a home valuation.", "cta_label": "Book Tour"}},
			},
		},
		{
			ID:    "listings",
			Title: "Listings",
			Icon:  "layers",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-dir-l-header", Type: "header", Title: "All Listings", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"subtitle": "Verified homes & open houses", "right_badge": "Tour"}},
				{ID: "blk-dir-l-cats", Type: "category_strip", Title: "Filter by Type", DataBinding: "wp:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-dir-l-cards", Type: "listing_cards", Title: "Available Properties", DataBinding: "wp:cpt", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{
					"cpt_slug": "listings",
					"subtitle": "Tap the heart to save or book a private tour",
					"layout":   "stack",
					"items": []map[string]any{
						{"title": "Cedar Ridge Modern Villa", "price": "$485,000", "badge": "JUST LISTED", "location": "Westlake Hills · Austin, TX", "specs": []string{"4 Beds", "3 Baths", "2,840 sqft"}, "photo": "realestate"},
						{"title": "Skyline Glass Penthouse", "price": "$690,000", "badge": "OPEN SUN", "location": "Downtown District · Private EV Bay", "specs": []string{"3 Beds", "2.5 Baths", "2,120 sqft"}, "photo": "serviceCleaning"},
						{"title": "Riverside Garden Loft", "price": "$2,650/mo", "badge": "FOR RENT", "location": "South Congress · Private Courtyard", "specs": []string{"2 Beds", "2 Baths", "1,180 sqft"}, "photo": "travel"},
					},
				}},
			},
		},
		{
			ID:    "contact",
			Title: "Inquire",
			Icon:  "mail",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-dir-c-header", Type: "header", Title: "Schedule a Viewing", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Speak directly with a local advisor"}},
				{ID: "blk-dir-c-form", Type: "contact_form", Title: "Property Tour Inquiry", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "listing_inquiry"}, Props: map[string]any{"button_label": "Request Private Tour", "fields": []string{"Your Name", "Email", "Property Reference", "Preferred Day & Time"}}},
				{ID: "blk-dir-c-hours", Type: "location_hours", Title: "Flagship Brokerage & Hours", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Daily", "is_open": true, "address": "812 Congress Ave, Austin, TX", "phone": "+1 (512) 555-0182",
					"hours": []map[string]string{{"day": "Mon – Sun", "time": "9:00 AM – 7:00 PM"}},
				}},
				{ID: "blk-dir-c-faq", Type: "faq_accordion", Title: "Viewing FAQ", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Do you offer live video tours?", "a": "Yes — out-of-town buyers can book a 1-on-1 FaceTime or Zoom walkthrough."},
					{"q": "How fast do advisors reply?", "a": "A local listing agent confirms your viewing slot within 2 hours."},
				}}},
			},
		},
		{
			ID:    "profile",
			Title: "Account",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-dir-profile", Type: "profile_card", Title: "Saved Homes & Account", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-dir-p-cta", Type: "cta_banner", Title: "Thinking of Selling?", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"subtitle": "Request a complimentary neighborhood valuation from our agents.", "cta_label": "Request Valuation"}},
				{ID: "blk-dir-p-watch", Type: "feature_cards", Title: "Saved Alerts", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "listings"}, Props: map[string]any{"items": []map[string]string{
					{"title": "Harbor & Coastal Homes", "meta": "Instant Alerts", "desc": "Get notified the moment new architectural homes hit the market."},
					{"title": "Open House Weekend Digest", "meta": "Every Friday", "desc": "Curated weekend viewing schedule with directions and floor plans."},
				}}},
				{ID: "blk-dir-legal", Type: "legal_links", Title: "Brokerage & Privacy Disclosures", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "agents", Title: "Tours & Agents", Icon: "star", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-dir-ag-hdr", Type: "header", Title: "Virtual Tours & Advisors", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Local neighborhood specialists & buying FAQ"}},
				{ID: "blk-dir-ag-vid", Type: "video_spotlight", Title: "Virtual Walkthrough: Cedar Ridge Villa", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"badge": "3D TOUR", "duration": "3:20", "subtitle": "Guided room-by-room architectural tour", "photo": "realestate"}},
				{ID: "blk-dir-ag-team", Type: "team_grid", Title: "Licensed Advisors", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Maya Torres", "role": "Senior Listing Advisor", "meta": "4.9★ · 92 closed", "initials": "MT"},
						{"name": "Jordan Park", "role": "Buyer Specialist", "meta": "5.0★ · Relocation", "initials": "JP"},
					},
				}},
				{ID: "blk-dir-ag-faq", Type: "faq_accordion", Title: "Mortgage & Buying FAQ", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Can I get pre-approved before touring?", "a": "Yes — our advisors can connect you with local lenders for same-day pre-approval letters."},
					{"q": "Are HOA & property tax sheets included?", "a": "Every listing includes verified annual tax and HOA disclosures upon request."},
				}}},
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
				{ID: "blk-pod-header", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}, Props: map[string]any{"header_style": "standard", "subtitle": "Weekly Audio Show · Season 4", "right_badge": "New Ep"}},
				{ID: "blk-pod-hero", Type: "hero_slider", Title: "Ep. 48 — Building Calm Software in 2026", DataBinding: "wp:latest_posts", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}, Props: map[string]any{"hero_style": "full_bleed", "subtitle": "42 min · Built-in native audio player with offline caching and show notes.", "cta_label": "Play Episode", "badge": "NEW EPISODE", "photo": "podcast"}},
				{ID: "blk-pod-quick", Type: "quick_action_grid", Title: "Listener Shortcuts", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}, Props: map[string]any{
					"columns": 4,
					"items": []map[string]string{
						{"label": "Latest", "icon": "headphones", "target": "episodes", "color": "#7C3AED"},
						{"label": "Clips", "icon": "play-circle", "target": "episodes", "color": "#E11D48"},
						{"label": "Offline", "icon": "bookmark", "target": "profile", "color": "#0D9488"},
						{"label": "Club", "icon": "award", "target": "supporters", "color": "#F59E0B"},
					},
				}},
				{ID: "blk-pod-stories", Type: "stories_bar", Title: "Studio Clips", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}, Props: map[string]any{"stories": []map[string]any{
					{"id": "p1", "label": "Ep. 48", "badge": "NEW", "headline": "Calm Software 2026", "subtitle": "Why focused indie tools beat bloated cloud suites.", "cta_label": "Play Ep. 48", "photo": "podcast", "target": "episodes", "color": "#7C3AED"},
					{"id": "p2", "label": "Audio Lab", "badge": "GEAR", "headline": "Vocal Chain Setup", "subtitle": "Studio acoustics & crisp dynamic mic tips.", "cta_label": "Listen", "photo": "headphones", "target": "episodes", "color": "#E11D48"},
					{"id": "p3", "label": "Founders", "badge": "GUEST", "headline": "Direct Audiences", "subtitle": "How creators double retention on native apps.", "cta_label": "Episodes", "photo": "editorial", "target": "episodes", "color": "#6366F1"},
					{"id": "p4", "label": "Offline", "badge": "QUEUE", "headline": "Flight Ready", "subtitle": "Auto-cache episodes & transcripts on Wi-Fi.", "cta_label": "Library", "photo": "heroDesk", "target": "profile", "color": "#0D9488"},
				}}},
				{ID: "blk-pod-cats", Type: "category_strip", Title: "Seasons & Topics", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}},
				{ID: "blk-pod-feed", Type: "posts_feed", Title: "Latest Episodes", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 6, "show_excerpt": true}},
				{ID: "blk-pod-bento", Type: "bento_grid", Title: "Featured Series", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "SEASON 4", "title": "Independent Makers Series", "meta": "16 episodes · 4.9★", "photo": "podcast"},
					"secondary_tiles": []map[string]any{
						{"badge": "SOUND", "title": "Studio Craft", "meta": "Ep. 46", "photo": "headphones"},
						{"badge": "NOTES", "title": "Transcripts", "meta": "Offline", "photo": "editorial"},
					},
				}},
				{ID: "blk-pod-video", Type: "video_spotlight", Title: "Watch Studio Clip: Ep. 48 Highlight", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}, Props: map[string]any{"subtitle": "2-minute video excerpt from inside the studio", "duration": "2:40", "photo": "podcast"}},
				{ID: "blk-pod-features", Type: "brand_strip", Title: "Built-In Player Features", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"brands": []string{"Offline Queue", "1.5x Speed", "Chapters", "Show Notes", "Background Play"}}},
				{ID: "blk-pod-reviews", Type: "reviews_carousel", Title: "Listener Reviews", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Devon H.", "rating": 5, "text": "My Tuesday morning ritual — crisp show notes and zero ads.", "verified": false},
					{"author": "Sana K.", "rating": 5, "text": "Offline download works reliably on every subway commute.", "verified": false},
					{"author": "Liam T.", "rating": 5, "text": "Feels like a dedicated flagship podcast player.", "verified": false},
				}}},
				{ID: "blk-pod-cta", Type: "cta_banner", Title: "Offline Listening Queue", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"subtitle": "Save episodes & transcripts locally for flights and commutes.", "cta_label": "Saved Library"}},
			},
		},
		{
			ID:    "episodes",
			Title: "Episodes",
			Icon:  "newspaper",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-pod-e-header", Type: "header", Title: "Episode Archive", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "supporters"}, Props: map[string]any{"subtitle": "Full seasons, transcripts & chapters", "right_badge": "Hosts"}},
				{ID: "blk-pod-e-cats", Type: "category_strip", Title: "Filter by Season", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-pod-e-feed", Type: "posts_feed", Title: "All Episodes", DataBinding: "wp:latest_posts", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
				{ID: "blk-pod-e-news", Type: "newsletter_card", Title: "Tuesday Episode Drop Alerts", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "submit_form", Target: "newsletter"}, Props: map[string]any{"incentive": "Get show notes, guest links & bonus Q&A alerts every Tuesday.", "button_label": "Notify Me"}},
			},
		},
		{
			ID:    "search",
			Title: "Search",
			Icon:  "search",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-pod-search", Type: "search_bar", Title: "Search episodes, guests, show notes...", DataBinding: "wp:search", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"recent_searches": []string{"Season 4", "Interviews", "Audio Craft"}}},
				{ID: "blk-pod-s-cats", Type: "category_strip", Title: "Browse Topics", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}},
				{ID: "blk-pod-s-news", Type: "newsletter_card", Title: "Never Miss a New Episode", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "submit_form", Target: "newsletter"}, Props: map[string]any{"incentive": "Weekly episode highlights and searchable transcripts in your inbox.", "button_label": "Subscribe"}},
				{ID: "blk-pod-s-cta", Type: "cta_banner", Title: "Listen Offline Anytime", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}, Props: map[string]any{"subtitle": "Explore full episodes with synchronized transcripts and chapters.", "cta_label": "Browse Episodes"}},
			},
		},
		{
			ID:    "profile",
			Title: "Library",
			Icon:  "user",
			Kind:  "tab",
			Blocks: []Block{
				{ID: "blk-pod-profile", Type: "profile_card", Title: "Listener Library", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-pod-p-cta", Type: "cta_banner", Title: "New Episodes Every Tuesday", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "episodes"}, Props: map[string]any{"subtitle": "Enable alerts to cache fresh episodes and full show notes on Wi-Fi.", "cta_label": "Latest Episodes"}},
				{ID: "blk-pod-faq", Type: "faq_accordion", Title: "Listening FAQ", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Can I listen offline on flights?", "a": "Yes — saved episodes and show notes stay cached on your phone."},
					{"q": "How often do new episodes drop?", "a": "New episodes publish every Tuesday with full transcripts."},
				}}},
				{ID: "blk-pod-legal", Type: "legal_links", Title: "Listener Privacy & Terms", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_refunds": false}},
			},
		},
		{
			ID: "supporters", Title: "Hosts & Club", Icon: "star", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-pod-su-hdr", Type: "header", Title: "Hosts & Supporter Club", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Ad-free bonus episodes & guest Q&As"}},
				{ID: "blk-pod-su-team", Type: "team_grid", Title: "Hosts & Featured Guests", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Alex Rivera", "role": "Co-Host & Producer", "meta": "48 episodes", "initials": "AR"},
						{"name": "Priya Menon", "role": "Co-Host & Editor", "meta": "Show Notes", "initials": "PM"},
					},
				}},
				{ID: "blk-pod-su-tiers", Type: "pricing_tiers", Title: "Listener Supporter Tiers", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "Listener Club", "price": "$5", "cycle": "/month", "badge": "AD-FREE", "featured": false, "features": []string{"Ad-free RSS & app feed", "Full searchable transcripts"}, "cta_label": "Support Show"},
						{"name": "Backstage Patron", "price": "$12", "cycle": "/month", "badge": "POPULAR", "featured": true, "features": []string{"Monthly bonus Q&A episodes", "Submit guest questions directly"}, "cta_label": "Join Backstage"},
					},
				}},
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
			rs := []rune(p)
			if len(rs) > 0 {
				rs[0] = unicode.ToUpper(rs[0])
				parts[i] = string(rs)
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
	rawWords := strings.Fields(name)
	words := make([][]rune, 0, len(rawWords))
	for _, w := range rawWords {
		var clean []rune
		for _, r := range w {
			if unicode.IsLetter(r) || unicode.IsDigit(r) {
				clean = append(clean, unicode.ToUpper(r))
			}
		}
		if len(clean) > 0 {
			words = append(words, clean)
		}
	}
	if len(words) == 0 {
		return "PA"
	}
	if len(words) == 1 {
		if len(words[0]) >= 2 {
			return string(words[0][:2])
		}
		return string(words[0])
	}
	return string([]rune{words[0][0], words[1][0]})
}
