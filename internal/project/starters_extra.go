package project

// extraStarterKitMetas returns the 10 high-demand rich niche Starter Kits added to reach the 20-kit library.
func extraStarterKitMetas() []StarterKitMeta {
	return []StarterKitMeta{
		{
			ID:          "salon-spa-booking",
			Name:        "Beauty, Salon & Spa",
			Category:    "Salon & Spa",
			Group:       "Services & Booking",
			Featured:    true,
			Tagline:     "Treatment menu, senior stylists, live slot booking & loyalty stamp card",
			AccentHex:   "#BE185D",
			DarkHex:     "#FB7185",
			Screens:     6,
			Highlights:  []string{"Treatment Menu", "Time-Slot Booking", "Loyalty Pass"},
			Recommended: "Hair salons, day spas, medspas, nail studios & estheticians",
		},
		{
			ID:          "fitness-gym-club",
			Name:        "Fitness, Gym & Yoga",
			Category:    "Fitness & Club",
			Group:       "Services & Booking",
			Featured:    true,
			Tagline:     "Dark obsidian studio with live class timetable, coaches & member passes",
			AccentHex:   "#047857",
			DarkHex:     "#34D399",
			Screens:     6,
			Highlights:  []string{"Class Timetable", "Coach Roster", "Member Check-In"},
			Recommended: "Boutique gyms, yoga & pilates studios, CrossFit & trainers",
		},
		{
			ID:          "events-tickets",
			Name:        "Events & Ticketing",
			Category:    "Conferences",
			Group:       "Community & Lifestyle",
			Featured:    false,
			Tagline:     "Kickoff countdown, multi-track agenda, keynote speakers & VIP tickets",
			AccentHex:   "#4F46E5",
			DarkHex:     "#A78BFA",
			Screens:     6,
			Highlights:  []string{"Track Schedule", "Keynote Speakers", "Ticket Tiers"},
			Recommended: "Conferences, festivals, summits, meetups & concert venues",
		},
		{
			ID:          "travel-hotel-guide",
			Name:        "Travel & Boutique Stays",
			Category:    "Hospitality",
			Group:       "Community & Lifestyle",
			Featured:    false,
			Tagline:     "Coastal editorial suites, local experiences, concierge booking & maps",
			AccentHex:   "#0F766E",
			DarkHex:     "#2DD4BF",
			Screens:     6,
			Highlights:  []string{"Suites & Rates", "Experiences", "Concierge Hours"},
			Recommended: "Boutique hotels, resorts, eco-lodges & local travel guides",
		},
		{
			ID:          "community-club",
			Name:        "Community & Club",
			Category:    "Membership",
			Group:       "Community & Lifestyle",
			Featured:    false,
			Tagline:     "Member stories, discussion feed, upcoming meetups & digital member card",
			AccentHex:   "#2563EB",
			DarkHex:     "#60A5FA",
			Screens:     6,
			Highlights:  []string{"Member Feed", "Club Events", "Digital Pass"},
			Recommended: "Private clubs, alumni groups, creator hubs & neighborhood orgs",
		},
		{
			ID:          "nonprofit-charity",
			Name:        "Nonprofit & Charity",
			Category:    "Impact & Faith",
			Group:       "Community & Lifestyle",
			Featured:    false,
			Tagline:     "Impact counters, active causes, sponsorship tiers & volunteer sign-up",
			AccentHex:   "#B45309",
			DarkHex:     "#F59E0B",
			Screens:     6,
			Highlights:  []string{"Impact Stats", "Support Tiers", "Volunteer Form"},
			Recommended: "Nonprofits, charities, community foundations & faith groups",
		},
		{
			ID:          "auto-motors",
			Name:        "Auto & Car Rental",
			Category:    "Automotive",
			Group:       "Commerce",
			Featured:    false,
			Tagline:     "Midnight showroom, filterable fleet inventory, test drives & care plans",
			AccentHex:   "#B91C1C",
			DarkHex:     "#F87171",
			Screens:     6,
			Highlights:  []string{"Fleet Inventory", "Test Drive Slots", "Rental Plans"},
			Recommended: "Dealerships, luxury car rentals, EV showrooms & auto service",
		},
		{
			ID:          "agency-portfolio",
			Name:        "Agency & Portfolio",
			Category:    "Creative / SaaS",
			Group:       "Services & Booking",
			Featured:    false,
			Tagline:     "Swiss monochrome showcase with case studies, sprint pricing & discovery call",
			AccentHex:   "#6D28D9",
			DarkHex:     "#A78BFA",
			Screens:     6,
			Highlights:  []string{"Case Studies", "Retainer Tiers", "4-Step Process"},
			Recommended: "Design agencies, dev studios, SaaS teams & creative portfolios",
		},
		{
			ID:          "electronics-megastore",
			Name:        "Electronics & Mega Store",
			Category:    "Electronics",
			Group:       "Commerce",
			Featured:    true,
			Tagline:     "High-conversion tech deal hub with flash countdowns, category shortcuts & specs",
			AccentHex:   "#1D4ED8",
			DarkHex:     "#60A5FA",
			Screens:     8,
			Highlights:  []string{"Flash Deal Hub", "Quick Shortcuts", "Brand Showcase"},
			Recommended: "Electronics stores, gadget marketplaces, computer shops & multi-category retail",
		},
		{
			ID:          "local-services-marketplace",
			Name:        "Local Services & Marketplace",
			Category:    "Home & Pros",
			Group:       "Services & Booking",
			Featured:    true,
			Tagline:     "Verified local pros, transparent pricing cards, instant booking & trust guarantees",
			AccentHex:   "#0E7490",
			DarkHex:     "#38BDF8",
			Screens:     6,
			Highlights:  []string{"Verified Pros", "Service Cards", "Instant Booking"},
			Recommended: "Home services, handyman networks, cleaning teams & local service marketplaces",
		},
	}
}

// applyExtraStarterKit configures Theme, Screens, and BottomTabs for the 8 new rich niches.
// Returns true if starterID matched an extra niche kit.
func applyExtraStarterKit(base *AppProject, name, starterID string) bool {
	switch starterID {
	case "salon-spa-booking":
		base.Theme.PrimaryHex = "#BE185D"
		base.Theme.DarkHex = "#FB7185"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#E11D48"
		base.Theme.GradientAngle = 135
		base.Theme.SurfaceMood = "warm_paper"
		base.Theme.FontPreset = "Editorial Serif"
		base.Theme.Density = "airy"
		base.Theme.TabBarStyle = "dot"
		base.Screens = salonSpaScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "treatments", Label: "Menu", Icon: "layers"},
			{ScreenID: "book", Label: "Book", Icon: "calendar"},
			{ScreenID: "team", Label: "Team", Icon: "star"},
			{ScreenID: "profile", Label: "Account", Icon: "user"},
		}
		return true

	case "fitness-gym-club":
		base.Theme.PrimaryHex = "#047857"
		base.Theme.DarkHex = "#34D399"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#0E7490"
		base.Theme.GradientAngle = 135
		base.Theme.Mode = "dark"
		base.Theme.SurfaceMood = "midnight"
		base.Theme.FontPreset = "Geometric Sans"
		base.Theme.TabBarStyle = "center_action"
		base.Screens = fitnessGymScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "classes", Label: "Classes", Icon: "calendar"},
			{ScreenID: "plans", Label: "Join", Icon: "star"},
			{ScreenID: "trainers", Label: "Coaches", Icon: "compass"},
			{ScreenID: "profile", Label: "Member", Icon: "user"},
		}
		return true

	case "events-tickets":
		base.Theme.PrimaryHex = "#4F46E5"
		base.Theme.DarkHex = "#A78BFA"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#7C3AED"
		base.Theme.GradientAngle = 135
		base.Theme.SurfaceMood = "clean"
		base.Theme.FontPreset = "Inter Clean"
		base.Theme.TabBarStyle = "active_pill"
		base.Screens = eventsTicketsScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Discover", Icon: "compass"},
			{ScreenID: "schedule", Label: "Schedule", Icon: "calendar"},
			{ScreenID: "speakers", Label: "Speakers", Icon: "star"},
			{ScreenID: "tickets", Label: "Tickets", Icon: "tag"},
			{ScreenID: "profile", Label: "My Pass", Icon: "user"},
		}
		return true

	case "travel-hotel-guide":
		base.Theme.PrimaryHex = "#0F766E"
		base.Theme.DarkHex = "#2DD4BF"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#0369A1"
		base.Theme.GradientAngle = 135
		base.Theme.SurfaceMood = "warm_paper"
		base.Theme.FontPreset = "Editorial Serif"
		base.Theme.Density = "airy"
		base.Theme.NavigationMode = "tabs_drawer"
		base.Theme.DrawerEnabled = true
		base.Theme.TabBarStyle = "top_line"
		base.Screens = travelHotelScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Explore", Icon: "compass"},
			{ScreenID: "stays", Label: "Stays", Icon: "home"},
			{ScreenID: "experiences", Label: "Experiences", Icon: "star"},
			{ScreenID: "inquire", Label: "Inquire", Icon: "mail"},
			{ScreenID: "profile", Label: "Trips", Icon: "user"},
		}
		return true

	case "community-club":
		base.Theme.PrimaryHex = "#2563EB"
		base.Theme.DarkHex = "#60A5FA"
		base.Theme.SurfaceMood = "clean"
		base.Theme.FontPreset = "Inter Clean"
		base.Theme.TabBarStyle = "floating_pill"
		base.Screens = communityClubScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Feed", Icon: "newspaper"},
			{ScreenID: "groups", Label: "Groups", Icon: "compass"},
			{ScreenID: "events", Label: "Events", Icon: "calendar"},
			{ScreenID: "perks", Label: "Perks", Icon: "star"},
			{ScreenID: "profile", Label: "Profile", Icon: "user"},
		}
		return true

	case "nonprofit-charity":
		base.Theme.PrimaryHex = "#B45309"
		base.Theme.DarkHex = "#F59E0B"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#047857"
		base.Theme.GradientAngle = 135
		base.Theme.SurfaceMood = "warm_paper"
		base.Theme.FontPreset = "Editorial Serif"
		base.Theme.TabBarStyle = "standard"
		base.Screens = nonprofitCharityScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "causes", Label: "Causes", Icon: "heart"},
			{ScreenID: "events", Label: "Events", Icon: "calendar"},
			{ScreenID: "stories", Label: "Stories", Icon: "newspaper"},
			{ScreenID: "profile", Label: "About", Icon: "user"},
		}
		return true

	case "auto-motors":
		base.Theme.PrimaryHex = "#B91C1C"
		base.Theme.DarkHex = "#F87171"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#991B1B"
		base.Theme.GradientAngle = 135
		base.Theme.Mode = "dark"
		base.Theme.SurfaceMood = "midnight"
		base.Theme.FontPreset = "Geometric Sans"
		base.Theme.TabBarStyle = "center_action"
		base.Screens = autoMotorsScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Showroom", Icon: "home"},
			{ScreenID: "inventory", Label: "Fleet", Icon: "shopping-bag"},
			{ScreenID: "book", Label: "Drive", Icon: "calendar"},
			{ScreenID: "finance", Label: "Plans", Icon: "layers"},
			{ScreenID: "profile", Label: "Saved", Icon: "user"},
		}
		return true

	case "agency-portfolio":
		base.Theme.PrimaryHex = "#6D28D9"
		base.Theme.DarkHex = "#A78BFA"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#4338CA"
		base.Theme.GradientAngle = 135
		base.Theme.SurfaceMood = "clean"
		base.Theme.FontPreset = "Inter Clean"
		base.Theme.TabBarStyle = "dot"
		base.Theme.TabBarSurface = "dark"
		base.Screens = agencyPortfolioScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Work", Icon: "compass"},
			{ScreenID: "services", Label: "Services", Icon: "layers"},
			{ScreenID: "process", Label: "Process", Icon: "calendar"},
			{ScreenID: "contact", Label: "Contact", Icon: "mail"},
			{ScreenID: "profile", Label: "About", Icon: "user"},
		}
		return true

	case "electronics-megastore":
		base.Theme.PrimaryHex = "#1D4ED8"
		base.Theme.DarkHex = "#60A5FA"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#0369A1"
		base.Theme.GradientAngle = 135
		base.Theme.SurfaceMood = "tinted"
		base.Theme.FontPreset = "Inter Clean"
		base.Theme.Density = "compact"
		base.Theme.Radius = "soft"
		base.Theme.NavigationMode = "tabs_drawer"
		base.Theme.DrawerEnabled = true
		base.Theme.DrawerShowCategories = true
		base.Theme.TabBarStyle = "top_line"
		base.Screens = electronicsMegastoreScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Home", Icon: "home"},
			{ScreenID: "shop", Label: "Deals", Icon: "tag"},
			{ScreenID: "search", Label: "Search", Icon: "search"},
			{ScreenID: "cart", Label: "Cart", Icon: "shopping-cart"},
			{ScreenID: "profile", Label: "Account", Icon: "user"},
		}
		return true

	case "local-services-marketplace":
		base.Theme.PrimaryHex = "#0E7490"
		base.Theme.DarkHex = "#38BDF8"
		base.Theme.ColorStyle = "gradient"
		base.Theme.GradientEndHex = "#0369A1"
		base.Theme.GradientAngle = 135
		base.Theme.SurfaceMood = "clean"
		base.Theme.FontPreset = "Geometric Sans"
		base.Theme.Density = "balanced"
		base.Theme.Radius = "soft"
		base.Theme.TabBarStyle = "floating_pill"
		base.Theme.TabBarSurface = "brand"
		base.Screens = localServicesMarketplaceScreens(name)
		base.BottomTabs = []BottomTab{
			{ScreenID: "home", Label: "Explore", Icon: "compass"},
			{ScreenID: "services", Label: "Services", Icon: "layers"},
			{ScreenID: "book", Label: "Book", Icon: "calendar"},
			{ScreenID: "pros", Label: "Pros", Icon: "award"},
			{ScreenID: "profile", Label: "Account", Icon: "user"},
		}
		return true
	}
	return false
}

func salonSpaScreens(appName string) []Screen {
	return []Screen{
		{
			ID: "home", Title: "Home", Icon: "home", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-sal-hdr", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"header_style": "editorial", "subtitle": "BOTANICAL SALON & DAY SPA", "right_badge": "Book"}},
				{ID: "blk-sal-st", Type: "stories_bar", Title: "Rituals", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "treatments"}, Props: map[string]any{"stories": []map[string]any{
					{"id": "sa1", "label": "Facials", "badge": "GLOW", "headline": "Sculpting Botanical Facial", "subtitle": "75-min lymphatic massage & hydro-infusion.", "cta_label": "View Menu", "photo": "salon", "target": "treatments", "color": "#BE185D"},
					{"id": "sa2", "label": "Hair", "badge": "COLOR", "headline": "Gloss & Balayage", "subtitle": "Lived-in tone & bond repair treatment.", "cta_label": "Book Stylist", "photo": "fashion", "target": "book", "color": "#E11D48"},
					{"id": "sa3", "label": "Nails", "badge": "SPA", "headline": "Japanese Gel Ritual", "subtitle": "Cuticle therapy & sheer neutral finish.", "cta_label": "See Slots", "photo": "editorial", "target": "book", "color": "#DB2777"},
					{"id": "sa4", "label": "Bridal", "badge": "SUITE", "headline": "Private Bridal Lounge", "subtitle": "Custom trials & full-day styling team.", "cta_label": "Inquire", "photo": "clinic", "target": "team", "color": "#9D174D"},
				}}},
				{ID: "blk-sal-bento", Type: "bento_grid", Title: "Signature Packages", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "treatments"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "MOST LOVED", "title": "Rose Quartz Glow Suite", "meta": "$165 · 90 min", "photo": "salon"},
					"secondary_tiles": []map[string]any{
						{"badge": "HAIR", "title": "Silk Blowout & Mask", "meta": "$78 · 45 min", "photo": "fashion"},
						{"badge": "BODY", "title": "Warm Stone Massage", "meta": "$135 · 60 min", "photo": "editorial"},
					},
				}},
				{ID: "blk-sal-book", Type: "booking_slots", Title: "Instant Same-Week Slots", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "salon_booking"}, Props: map[string]any{
					"subtitle": "Pick your preferred day & time — zero booking fees",
					"service_label": "60-Min Ritual",
					"dates": []string{"Today", "Tomorrow", "Thu 14", "Fri 15", "Sat 16"},
					"slots": []string{"10:00 AM", "11:30 AM", "1:00 PM", "2:30 PM", "4:15 PM", "5:45 PM"},
					"button_label": "Reserve Slot",
				}},
				{ID: "blk-sal-cats", Type: "category_strip", Title: "Explore Treatments", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "treatments"}},
				{ID: "blk-sal-price", Type: "pricing_tiers", Title: "Treatment Menu Highlights", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"subtitle": "All sessions include herbal tea lounge & organic scalp ritual",
					"tiers": []map[string]any{
						{"name": "Botanical Facial", "price": "$125", "cycle": "/ 60 min", "badge": "SIGNATURE", "featured": false, "features": []string{"Double botanical cleanse & enzyme peel", "LED light therapy & custom serum", "Take-home travel mist"}, "cta_label": "Book Facial"},
						{"name": "Half-Day Spa Escape", "price": "$240", "cycle": "/ 2.5 hrs", "badge": "MOST POPULAR", "featured": true, "features": []string{"60-min aromatherapy massage", "Sculpting radiance facial", "Private steam suite & refreshments"}, "cta_label": "Reserve Escape"},
					},
				}},
				{ID: "blk-sal-team", Type: "team_grid", Title: "Senior Stylists & Estheticians", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Camille Laurent", "role": "Master Colorist", "meta": "5.0★ · 11 yrs", "initials": "CL"},
						{"name": "Sora Takahashi", "role": "Lead Esthetician", "meta": "4.9★ · 9 yrs", "initials": "ST"},
					},
				}},
				{ID: "blk-sal-ba", Type: "before_after", Title: "Signature Glow & Balayage Results", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"before_label": "Before", "after_label": "After", "before_photo": "editorial", "after_photo": "salon", "caption": "Drag slider to compare botanical gloss & sculpting radiance transformation.",
				}},
				{ID: "blk-sal-hero", Type: "hero_slider", Title: "Unhurried Botanical Self-Care", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"hero_style": "card", "badge": "SPRING RITUALS", "subtitle": "Reserve facials, signature cuts, and restorative spa suites in seconds.", "cta_label": "Reserve Appointment", "photo": "salon"}},
				{ID: "blk-sal-rev", Type: "reviews_carousel", Title: "Guest Reflections", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Naomi B.", "rating": 5, "text": "The Rose Quartz facial left my skin glowing for a full week.", "verified": false},
					{"author": "Elena G.", "rating": 5, "text": "Booking with Camille took ten seconds — calmest salon in the city.", "verified": false},
					{"author": "Tessa R.", "rating": 5, "text": "Love tracking my spa stamps right inside the app.", "verified": false},
				}}},
				{ID: "blk-sal-loy", Type: "loyalty_card", Title: "Glow Club Rewards", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"program_name": appName + " Stamp Card", "tier": "ROSE MEMBER", "points_label": "6 / 8 Visits", "stamps_filled": 6, "stamps_total": 8, "reward_label": "2 more visits for a complimentary Silk Blowout", "code": "GLOW15",
				}},
				{ID: "blk-sal-loc", Type: "location_hours", Title: "Sanctuary Location & Hours", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "118 Rosewater Lane, Suite B, Santa Barbara, CA", "phone": "+1 (805) 555-0148", "map_query": "118 Rosewater Lane Santa Barbara CA",
					"hours": []map[string]string{{"day": "Tue – Fri", "time": "9:00 AM – 7:30 PM"}, {"day": "Sat – Sun", "time": "9:30 AM – 6:00 PM"}},
				}},
			},
		},
		{
			ID: "treatments", Title: "Menu", Icon: "layers", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-sal-t-hdr", Type: "header", Title: "Treatment Menu", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"subtitle": "Hair, facials, nails & body care", "right_badge": "Book"}},
				{ID: "blk-sal-t-cats", Type: "category_strip", Title: "Categories", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-sal-t-menu", Type: "menu_list", Title: "Signature Treatments", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"show_photos":   true,
					"button_action": "book",
					"items": []map[string]string{
						{"title": "Sculpting Botanical Facial", "price": "$125", "tag": "60 min", "desc": "Lymphatic massage, enzyme polish & hydrating rose mask.", "photo": "salon"},
						{"title": "Lived-In Balayage & Gloss", "price": "$195", "tag": "90 min", "desc": "Hand-painted dimensional color with bond-repair ritual.", "photo": "fashionTrench"},
						{"title": "Japanese Builder Gel Manicure", "price": "$68", "tag": "45 min", "desc": "Detailed cuticle therapy, sheer tint & botanical hand oil.", "photo": "editorial"},
						{"title": "Warm Basalt Stone Massage", "price": "$135", "tag": "60 min", "desc": "Deep tension release with organic lavender & cedar oils.", "photo": "fashionKnit"},
					},
				}},
				{ID: "blk-sal-t-cta", Type: "cta_banner", Title: "Not Sure Which Ritual Fits?", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"subtitle": "Add a free 10-minute skin & hair consultation to any booking.", "cta_label": "Pick a Time"}},
			},
		},
		{
			ID: "book", Title: "Book", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-sal-b-hdr", Type: "header", Title: "Reserve Your Visit", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Instant confirmation · Free 24h reschedule"}},
				{ID: "blk-sal-b-slots", Type: "booking_slots", Title: "Choose Day & Time", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "salon_booking"}, Props: map[string]any{
					"subtitle": "Select your slot and we will hold your treatment suite", "service_label": "Salon & Spa", "dates": []string{"Today", "Tomorrow", "Thu 14", "Fri 15", "Sat 16"}, "slots": []string{"9:30 AM", "11:00 AM", "1:00 PM", "2:45 PM", "4:30 PM", "6:00 PM"}, "button_label": "Confirm Appointment",
				}},
				{ID: "blk-sal-b-trust", Type: "trust_strip", Title: "Sanctuary Care Promise", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "clock", "label": "Free 24h Reschedule", "sub": "Zero penalty"},
					{"icon": "star", "label": "Master Stylists", "sub": "4.9★ rated"},
					{"icon": "shield", "label": "100% Botanical", "sub": "Cruelty-free"},
				}}},
				{ID: "blk-sal-b-loc", Type: "location_hours", Title: "Sanctuary Directions", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "118 Rosewater Lane, Suite B, Santa Barbara, CA", "phone": "+1 (805) 555-0148",
					"hours": []map[string]string{{"day": "Tue – Fri", "time": "9:00 AM – 7:30 PM"}, {"day": "Sat – Sun", "time": "9:30 AM – 6:00 PM"}},
				}},
				{ID: "blk-sal-b-faq", Type: "faq_accordion", Title: "Before Your Visit", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "How early should I arrive?", "a": "Arrive 10 minutes early to enjoy our complimentary herbal tea lounge."},
					{"q": "Can I request a specific specialist?", "a": "Yes — note your preferred stylist or esthetician in the booking request."},
				}}},
			},
		},
		{
			ID: "team", Title: "Team", Icon: "star", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-sal-tm-hdr", Type: "header", Title: "Our Specialists", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"subtitle": "Artisans in skin, hair & holistic care", "right_badge": "Book"}},
				{ID: "blk-sal-tm-grid", Type: "team_grid", Title: "Meet the Team", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Camille Laurent", "role": "Master Colorist", "meta": "5.0★ · 11 yrs", "initials": "CL"},
						{"name": "Sora Takahashi", "role": "Lead Esthetician", "meta": "4.9★ · 9 yrs", "initials": "ST"},
						{"name": "Amara Okafor", "role": "Senior Stylist", "meta": "5.0★ · 8 yrs", "initials": "AO"},
						{"name": "Chloe Lind", "role": "Holistic Therapist", "meta": "4.9★ · 7 yrs", "initials": "CL"},
					},
				}},
				{ID: "blk-sal-tm-faq", Type: "faq_accordion", Title: "Booking Policies", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "What is your cancellation policy?", "a": "Reschedule or cancel free up to 24 hours before your appointment."},
					{"q": "Do you use cruelty-free products?", "a": "100% — every skincare and haircare line is botanical and cruelty-free."},
				}}},
			},
		},
		{
			ID: "profile", Title: "Account", Icon: "user", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-sal-prof", Type: "profile_card", Title: "Guest Profile", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-sal-p-loy", Type: "loyalty_card", Title: "My Glow Stamps", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"program_name": appName + " Stamp Card", "tier": "ROSE MEMBER", "points_label": "6 / 8 Visits", "stamps_filled": 6, "stamps_total": 8, "code": "GLOW15"}},
				{ID: "blk-sal-p-leg", Type: "legal_links", Title: "Legal & Privacy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "post_detail", Title: "Treatment Detail", Icon: "file-text", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-sal-det", Type: "post_detail", Title: "Treatment Guide", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"show_font_controls": true, "show_ugc_report": true}},
			},
		},
	}
}

func fitnessGymScreens(appName string) []Screen {
	passCode := makeInitials(appName) + "-8842"
	checkInName := appName + " Check-In"
	return []Screen{
		{
			ID: "home", Title: "Home", Icon: "home", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-fit-hdr", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "classes"}, Props: map[string]any{"header_style": "standard", "subtitle": "Strength · Conditioning · Yoga", "right_badge": "Check In"}},
				{ID: "blk-fit-stats", Type: "stats_counter", Title: "Your Weekly Momentum", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"value": "14d", "label": "Streak", "sub": "Personal best"},
					{"value": "42", "label": "Classes", "sub": "Completed"},
					{"value": "1.8K", "label": "Members", "sub": "Active club"},
				}}},
				{ID: "blk-fit-sched", Type: "schedule_timeline", Title: "Today's Class Timetable", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "classes"}, Props: map[string]any{
					"subtitle": "Live spot counts · Tap any session to reserve",
					"items": []map[string]string{
						{"time": "06:30 AM", "title": "Metabolic Strength Circuit", "meta": "Coach Devon · Studio A · 4 spots left", "tag": "HIIT"},
						{"time": "08:00 AM", "title": "Power Vinyasa Flow", "meta": "Coach Priya · Heated Loft · Open", "tag": "YOGA"},
						{"time": "12:15 PM", "title": "Express Core & Kettlebell", "meta": "Coach Malik · 45 min", "tag": "STRENGTH"},
						{"time": "05:30 PM", "title": "Athletic Conditioning", "meta": "Coach Devon · Studio A · Waitlist", "tag": "FULL"},
					},
				}},
				{ID: "blk-fit-hero", Type: "hero_slider", Title: "Train Stronger Every Morning", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "classes"}, Props: map[string]any{"hero_style": "full_bleed", "badge": "LIVE STUDIO", "subtitle": "Small-group strength circuits, athletic mobility, and heated flow classes.", "cta_label": "Book Today's Class", "photo": "fitness"}},
				{ID: "blk-fit-book", Type: "booking_slots", Title: "Reserve a Class Spot", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "class_booking"}, Props: map[string]any{
					"subtitle": "Instant mat & rack reservation", "service_label": "Studio Class", "dates": []string{"Today", "Tomorrow", "Thu", "Fri", "Sat"}, "slots": []string{"6:30 AM", "8:00 AM", "12:15 PM", "5:30 PM", "7:00 PM"}, "button_label": "Lock In Spot",
				}},
				{ID: "blk-fit-vid", Type: "video_spotlight", Title: "Workout Preview: Kettlebell Flow", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "classes"}, Props: map[string]any{"badge": "PREVIEW", "duration": "2:15", "subtitle": "90-second form guide with Coach Malik", "photo": "fitness"}},
				{ID: "blk-fit-team", Type: "team_grid", Title: "Head Coaches", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "trainers"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Devon Brooks", "role": "Strength & HIIT", "meta": "CSCS · 10 yrs", "initials": "DB"},
						{"name": "Priya Nair", "role": "Vinyasa & Mobility", "meta": "E-RYT 500", "initials": "PN"},
					},
				}},
				{ID: "blk-fit-price", Type: "pricing_tiers", Title: "Membership Passes", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "plans"}, Props: map[string]any{
					"subtitle": "Pause or cancel anytime with zero lock-in",
					"tiers": []map[string]any{
						{"name": "8-Class Flex", "price": "$119", "cycle": "/month", "badge": "FLEXIBLE", "featured": false, "features": []string{"8 studio classes monthly", "Open recovery lounge", "App progress tracking"}, "cta_label": "Start Flex"},
						{"name": "Unlimited Club", "price": "$179", "cycle": "/month", "badge": "BEST VALUE", "featured": true, "features": []string{"Unlimited classes & open gym", "Sauna & cold plunge included", "2 guest passes every month"}, "cta_label": "Go Unlimited"},
					},
				}},
				{ID: "blk-fit-loy", Type: "loyalty_card", Title: "Member Check-In Pass", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"program_name": checkInName, "tier": "UNLIMITED MEMBER", "points_label": "14-Day Streak", "stamps_filled": 7, "stamps_total": 10, "reward_label": "3 more check-ins unlock a free recovery shake", "code": passCode,
				}},
				{ID: "blk-fit-faq", Type: "faq_accordion", Title: "Studio FAQ", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Do I need to bring a yoga mat?", "a": "Complimentary Manduka mats, towels, and filtered water are provided."},
					{"q": "How does waitlist auto-enroll work?", "a": "If a spot opens up to 2 hours before class, you are automatically confirmed."},
				}}},
			},
		},
		{
			ID: "classes", Title: "Classes", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-fit-c-hdr", Type: "header", Title: "Class Schedule", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Book up to 14 days ahead"}},
				{ID: "blk-fit-c-cats", Type: "category_strip", Title: "Disciplines", DataBinding: "wp:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-fit-c-sched", Type: "schedule_timeline", Title: "Full Daily Lineup", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"items": []map[string]string{
						{"time": "06:30 AM", "title": "Metabolic Strength Circuit", "meta": "Coach Devon · 50 min", "tag": "HIIT"},
						{"time": "08:00 AM", "title": "Power Vinyasa Flow", "meta": "Coach Priya · 60 min", "tag": "YOGA"},
						{"time": "12:15 PM", "title": "Express Kettlebell Core", "meta": "Coach Malik · 45 min", "tag": "STRENGTH"},
						{"time": "06:00 PM", "title": "Evening Restore & Stretch", "meta": "Coach Priya · 45 min", "tag": "RECOVERY"},
					},
				}},
				{ID: "blk-fit-c-book", Type: "booking_slots", Title: "Quick Spot Reservation", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "class_booking"}, Props: map[string]any{"dates": []string{"Today", "Tomorrow", "Thu", "Fri"}, "slots": []string{"6:30 AM", "8:00 AM", "12:15 PM", "6:00 PM"}, "button_label": "Reserve Class"}},
			},
		},
		{
			ID: "trainers", Title: "Coaches", Icon: "compass", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-fit-tr-hdr", Type: "header", Title: "Our Coaches", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Certified strength & movement specialists"}},
				{ID: "blk-fit-tr-grid", Type: "team_grid", Title: "Coaching Roster", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "classes"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Devon Brooks", "role": "Head of Strength", "meta": "CSCS · 10 yrs", "initials": "DB"},
						{"name": "Priya Nair", "role": "Lead Yoga Coach", "meta": "E-RYT 500", "initials": "PN"},
						{"name": "Malik Vance", "role": "Kettlebell & Core", "meta": "SFG II · 8 yrs", "initials": "MV"},
						{"name": "Hannah Lind", "role": "Mobility & Rehab", "meta": "DPT · 7 yrs", "initials": "HL"},
					},
				}},
				{ID: "blk-fit-tr-posts", Type: "posts_feed", Title: "Training & Recovery Guides", DataBinding: "wp:latest_posts", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID: "plans", Title: "Join", Icon: "star", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-fit-pl-hdr", Type: "header", Title: "Memberships", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Flexible passes & studio packs"}},
				{ID: "blk-fit-pl-tiers", Type: "pricing_tiers", Title: "Choose Your Pass", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "classes"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "10-Class Pack", "price": "$190", "cycle": "/ 6 mos", "badge": "DROP-IN", "featured": false, "features": []string{"Valid across all studio formats", "Shareable with 1 partner"}, "cta_label": "Get 10-Pack"},
						{"name": "Unlimited Club", "price": "$179", "cycle": "/month", "badge": "MOST POPULAR", "featured": true, "features": []string{"Unlimited classes + open gym", "Infrared sauna & cold plunge", "2 monthly guest passes"}, "cta_label": "Join Unlimited"},
					},
				}},
				{ID: "blk-fit-pl-loc", Type: "location_hours", Title: "Club Hours & Access", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "880 Foundry Way, Austin, TX", "phone": "+1 (512) 555-0174",
					"hours": []map[string]string{{"day": "Mon – Fri", "time": "5:30 AM – 9:30 PM"}, {"day": "Sat – Sun", "time": "7:00 AM – 7:00 PM"}},
				}},
			},
		},
		{
			ID: "profile", Title: "Member", Icon: "user", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-fit-prof", Type: "profile_card", Title: "Member Hub", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-fit-p-loy", Type: "loyalty_card", Title: "Digital Check-In Pass", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"program_name": checkInName, "tier": "UNLIMITED MEMBER", "points_label": "14-Day Streak", "stamps_filled": 7, "stamps_total": 10, "code": passCode}},
				{ID: "blk-fit-p-leg", Type: "legal_links", Title: "Waivers & Privacy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "post_detail", Title: "Class Detail", Icon: "file-text", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-fit-det", Type: "post_detail", Title: "Class & Workout Guide", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "classes"}},
			},
		},
	}
}

func eventsTicketsScreens(appName string) []Screen {
	return []Screen{
		{
			ID: "home", Title: "Discover", Icon: "compass", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-evt-flash", Type: "flash_sale_countdown", Title: "Early Bird Passes Closing Soon", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "tickets"}, Props: map[string]any{"badge": "SUMMIT KICKOFF", "subtitle": "Save $120 on All-Access & Workshop passes", "hours_remaining": 36, "cta_label": "Get Tickets"}},
				{ID: "blk-evt-hdr", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{"header_style": "standard", "subtitle": "Oct 16–18 · San Francisco", "right_badge": "My Pass"}},
				{ID: "blk-evt-hero", Type: "hero_slider", Title: "Design & Builders Summit '26", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "tickets"}, Props: map[string]any{"hero_style": "split_promo", "badge": "3 DAYS · 40 SPEAKERS", "subtitle": "Keynotes, hands-on workshops, and evening mixers synced live.", "cta_label": "Claim Pass", "photo": "events"}},
				{ID: "blk-evt-quick", Type: "quick_action_grid", Title: "Summit Shortcuts", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "schedule"}, Props: map[string]any{
					"columns": 4,
					"items": []map[string]string{
						{"label": "Agenda", "icon": "calendar", "target": "schedule", "color": "#4F46E5"},
						{"label": "Speakers", "icon": "star", "target": "speakers", "color": "#9333EA"},
						{"label": "Tickets", "icon": "tag", "target": "tickets", "color": "#E11D48"},
						{"label": "My Pass", "icon": "award", "target": "profile", "color": "#0D9488"},
					},
				}},
				{ID: "blk-evt-sched", Type: "schedule_timeline", Title: "Day 1 Featured Agenda", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "schedule"}, Props: map[string]any{
					"subtitle": "Live multi-track schedule · Offline cached",
					"items": []map[string]string{
						{"time": "09:00 AM", "title": "Badge Pickup & Espresso Bar", "meta": "Main Atrium · Pier 27", "tag": "CHECK-IN"},
						{"time": "10:00 AM", "title": "Keynote: Fast Local-First Craft", "meta": "Mainstage · Lena Morales", "tag": "KEYNOTE"},
						{"time": "01:30 PM", "title": "Design Systems Workshop", "meta": "Lab B · Interactive 90 min", "tag": "WORKSHOP"},
						{"time": "06:30 PM", "title": "Harbor Sunset Networking", "meta": "East Terrace", "tag": "SOCIAL"},
					},
				}},
				{ID: "blk-evt-bento", Type: "bento_grid", Title: "Summit Highlights", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "schedule"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "KEYNOTE", "title": "Opening Mainstage", "meta": "9:30 AM · Pier 27", "photo": "events"},
					"secondary_tiles": []map[string]any{
						{"badge": "WORKSHOP", "title": "Hands-On Labs", "meta": "12 Sessions", "photo": "courses"},
						{"badge": "MIXER", "title": "Rooftop Social", "meta": "7:00 PM", "photo": "community"},
					},
				}},
				{ID: "blk-evt-spk", Type: "team_grid", Title: "Keynote Speakers", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "speakers"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Lena Morales", "role": "VP Product, Northstar", "meta": "Opening Keynote", "initials": "LM"},
						{"name": "Kenji Sato", "role": "Principal Architect", "meta": "Systems Track", "initials": "KS"},
					},
				}},
				{ID: "blk-evt-tix", Type: "pricing_tiers", Title: "Conference Passes", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "tickets"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "General Summit", "price": "$299", "cycle": "/ 3 days", "badge": "EARLY BIRD", "featured": false, "features": []string{"All Mainstage keynotes", "Expo hall & evening mixers", "HD session recordings"}, "cta_label": "Reserve General"},
						{"name": "VIP All-Access", "price": "$549", "cycle": "/ 3 days", "badge": "MOST POPULAR", "featured": true, "features": []string{"Front-row keynote seating", "Hands-on Labs & speaker dinner", "Priority check-in lounge"}, "cta_label": "Get VIP Pass"},
					},
				}},
				{ID: "blk-evt-loc", Type: "location_hours", Title: "Venue & Check-In Hours", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Pier 27 Venue", "is_open": true, "address": "Pier 27, The Embarcadero, San Francisco, CA", "phone": "+1 (415) 555-0188",
					"hours": []map[string]string{{"day": "Day 1 – 2", "time": "8:30 AM – 8:00 PM"}, {"day": "Day 3", "time": "9:00 AM – 5:00 PM"}},
				}},
				{ID: "blk-evt-br", Type: "brand_strip", Title: "Summit Partners", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"brands": []string{"CloudEdge", "StudioKit", "PulseDB", "VeloUI", "CraftLab"}}},
				{ID: "blk-evt-faq", Type: "faq_accordion", Title: "Attendee FAQ", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Do I need a printed ticket?", "a": "No — show your digital My Pass badge directly inside this app at Pier 27."},
					{"q": "Are team group discounts available?", "a": "Groups of 4+ save 20% automatically on General and VIP passes."},
				}}},
			},
		},
		{
			ID: "schedule", Title: "Schedule", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-evt-sc-hdr", Type: "header", Title: "Full Agenda", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Keynotes, workshops & social mixers"}},
				{ID: "blk-evt-sc-cats", Type: "category_strip", Title: "Filter Track", DataBinding: "wp:categories", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-evt-sc-tl", Type: "schedule_timeline", Title: "All Sessions", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"items": []map[string]string{
						{"time": "09:00 AM", "title": "Registration & Morning Coffee", "meta": "Main Atrium", "tag": "CHECK-IN"},
						{"time": "10:00 AM", "title": "Keynote: Fast Local-First Craft", "meta": "Mainstage · Lena Morales", "tag": "KEYNOTE"},
						{"time": "11:30 AM", "title": "Mobile Performance at 60 FPS", "meta": "Hall B · Kenji Sato", "tag": "TECH"},
						{"time": "02:00 PM", "title": "Interactive Design Critique Lab", "meta": "Lab A · Small Group", "tag": "WORKSHOP"},
					},
				}},
			},
		},
		{
			ID: "speakers", Title: "Speakers", Icon: "star", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-evt-sp-hdr", Type: "header", Title: "Speakers", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "40 builders, designers & founders"}},
				{ID: "blk-evt-sp-grid", Type: "team_grid", Title: "Featured Lineup", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "schedule"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Lena Morales", "role": "VP Product, Northstar", "meta": "Day 1 Keynote", "initials": "LM"},
						{"name": "Kenji Sato", "role": "Principal Architect", "meta": "Systems Track", "initials": "KS"},
						{"name": "Aisha Patel", "role": "Design Director", "meta": "Workshop Lead", "initials": "AP"},
						{"name": "Tomas Weber", "role": "Founder, CraftLab", "meta": "Fireside Chat", "initials": "TW"},
					},
				}},
				{ID: "blk-evt-sp-posts", Type: "posts_feed", Title: "Speaker Interviews & Notes", DataBinding: "wp:latest_posts", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID: "tickets", Title: "Tickets", Icon: "tag", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-evt-tx-hdr", Type: "header", Title: "Tickets & Passes", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Instant digital badge delivery"}},
				{ID: "blk-evt-tx-tiers", Type: "pricing_tiers", Title: "Select Pass Tier", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "General Summit", "price": "$299", "cycle": "/ 3 days", "badge": "EARLY BIRD", "featured": false, "features": []string{"All Keynotes & Expo", "Evening Mixers", "Session Recordings"}, "cta_label": "Buy General"},
						{"name": "VIP All-Access", "price": "$549", "cycle": "/ 3 days", "badge": "POPULAR", "featured": true, "features": []string{"VIP Seating & Lounge", "All Hands-On Workshops", "Speaker Dinner Invite"}, "cta_label": "Buy VIP"},
					},
				}},
				{ID: "blk-evt-tx-form", Type: "contact_form", Title: "Group / Invoice Registration", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "group_tickets"}, Props: map[string]any{"button_label": "Request Group Quote", "fields": []string{"Name", "Email", "Team Size & Notes"}}},
			},
		},
		{
			ID: "profile", Title: "My Pass", Icon: "user", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-evt-loy", Type: "loyalty_card", Title: "Digital Summit Badge", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"program_name": "Summit VIP Pass", "tier": "CONFIRMED ATTENDEE", "points_label": "Pier 27 · Gate A", "stamps_filled": 3, "stamps_total": 5, "reward_label": "Scan at check-in desk for instant lanyard", "code": "SUMMIT-409"}},
				{ID: "blk-evt-prof", Type: "profile_card", Title: "Attendee Account", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-evt-leg", Type: "legal_links", Title: "Code of Conduct & Privacy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "post_detail", Title: "Session Detail", Icon: "file-text", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-evt-det", Type: "post_detail", Title: "Session Overview", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
	}
}

func travelHotelScreens(appName string) []Screen {
	return []Screen{
		{
			ID: "home", Title: "Explore", Icon: "compass", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-trv-hdr", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "inquire"}, Props: map[string]any{"header_style": "editorial", "subtitle": "AMALFI & COASTAL SANCTUARY", "right_badge": "Book"}},
				{ID: "blk-trv-hero", Type: "hero_slider", Title: "Sunlit Coastal Boutique Stays", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "stays"}, Props: map[string]any{"hero_style": "full_bleed", "badge": "SEASONAL COLLECTION", "subtitle": "Handpicked cliffside suites, private cove charters, and effortless direct booking.", "cta_label": "Explore Suites", "photo": "travel"}},
				{ID: "blk-trv-listings", Type: "listing_cards", Title: "Featured Suites & Villas", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "stays"}, Props: map[string]any{
					"subtitle": "Direct booking includes sunset breakfast & 2 PM late checkout",
					"layout":   "stack",
					"items": []map[string]any{
						{"title": "Azure Infinity Villa", "price": "$420/nt", "badge": "PRIVATE POOL", "location": "Positano Cliffside · Sea Terrace", "specs": []string{"Private Pool", "Breakfast", "82 sqm"}, "photo": "travel"},
						{"title": "Garden Sea Suite", "price": "$290/nt", "badge": "BOUTIQUE", "location": "Lemon Grove Wing · Cove View", "specs": []string{"King Bed", "Balcony", "45 sqm"}, "photo": "realestate"},
					},
				}},
				{ID: "blk-trv-cats", Type: "category_strip", Title: "Amenities & Guides", DataBinding: "wp:categories", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "experiences"}},
				{ID: "blk-trv-st", Type: "stories_bar", Title: "Around the Cove", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "experiences"}, Props: map[string]any{"stories": []map[string]any{
					{"id": "t1", "label": "Suites", "badge": "SEA VIEW", "headline": "Terrace Infinity Suites", "subtitle": "Hand-carved travertine & panoramic sea decks.", "cta_label": "View Suites", "photo": "travel", "target": "stays", "color": "#0F766E"},
					{"id": "t2", "label": "Dining", "badge": "CHEF", "headline": "Cliffside Kitchen", "subtitle": "Line-caught seafood & organic hillside wines.", "cta_label": "Explore", "photo": "restaurant", "target": "experiences", "color": "#0284C7"},
					{"id": "t3", "label": "Spa", "badge": "CALM", "headline": "Thermal Grotto", "subtitle": "Saltwater plunge pools & botanical rituals.", "cta_label": "Discover", "photo": "salon", "target": "experiences", "color": "#0D9488"},
					{"id": "t4", "label": "Boats", "badge": "SAIL", "headline": "Private Cove Charter", "subtitle": "Half-day wooden Riva boat excursions.", "cta_label": "Inquire", "photo": "realestate", "target": "inquire", "color": "#0369A1"},
				}}},
				{ID: "blk-trv-bento", Type: "bento_grid", Title: "Curated Escapes", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "experiences"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "DINING", "title": "Cliffside Terrace Tasting", "meta": "Sunset Menu · 6 Courses", "photo": "restaurant"},
					"secondary_tiles": []map[string]any{
						{"badge": "WELLNESS", "title": "Coastal Spa", "meta": "Thermal Bath", "photo": "salon"},
						{"badge": "CHARTER", "title": "Wooden Riva", "meta": "Half-Day Sail", "photo": "travel"},
					},
				}},
				{ID: "blk-trv-feed", Type: "posts_feed", Title: "Local Experiences & Guides", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 3, "show_excerpt": true}},
				{ID: "blk-trv-book", Type: "booking_slots", Title: "Check-In & Concierge Inquiry", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "stay_inquiry"}, Props: map[string]any{
					"subtitle": "Pick arrival date & preferred check-in window", "service_label": "Concierge", "dates": []string{"Fri 15", "Sat 16", "Sun 17", "Mon 18", "Tue 19"}, "slots": []string{"1:00 PM", "3:00 PM", "5:00 PM"}, "button_label": "Request Availability",
				}},
				{ID: "blk-trv-rev", Type: "reviews_carousel", Title: "Guest Stories", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Claire & Theo", "rating": 5, "text": "Waking up to the turquoise terrace and fresh figs was pure magic.", "verified": false},
					{"author": "Julian M.", "rating": 5, "text": "The concierge booked our private boat tour right inside the app.", "verified": false},
				}}},
				{ID: "blk-trv-loc", Type: "location_hours", Title: "Concierge & Directions", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "24h Concierge", "is_open": true, "address": "Via del Mare 44, Positano Coast", "phone": "+39 089 555 0142",
					"hours": []map[string]string{{"day": "Front Desk", "time": "24 Hours Daily"}, {"day": "Terrace Dining", "time": "7:30 AM – 10:30 PM"}},
				}},
			},
		},
		{
			ID: "stays", Title: "Stays", Icon: "home", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-trv-s-hdr", Type: "header", Title: "Suites & Villas", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "inquire"}, Props: map[string]any{"subtitle": "14 sunlit rooms overlooking the bay", "right_badge": "Book"}},
				{ID: "blk-trv-s-tiers", Type: "pricing_tiers", Title: "Nightly Rates", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "inquire"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "Garden Sea Suite", "price": "$290", "cycle": "/night", "badge": "2 GUESTS", "featured": false, "features": []string{"45 sqm · King bed", "Sea-view balcony & breakfast"}, "cta_label": "Request Suite"},
						{"name": "Azure Infinity Villa", "price": "$420", "cycle": "/night", "badge": "PRIVATE POOL", "featured": true, "features": []string{"82 sqm · Private plunge pool", "Transfers & concierge dining"}, "cta_label": "Reserve Villa"},
					},
				}},
				{ID: "blk-trv-s-trust", Type: "trust_strip", Title: "Direct Stay Guarantees", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "star", "label": "Best Rate", "sub": "Direct perk"},
					{"icon": "clock", "label": "Late Checkout", "sub": "2:00 PM"},
					{"icon": "shield", "label": "Free Cancel", "sub": "Up to 7 days"},
				}}},
			},
		},
		{
			ID: "experiences", Title: "Experiences", Icon: "star", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-trv-e-hdr", Type: "header", Title: "Curated Experiences", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "inquire"}, Props: map[string]any{"subtitle": "Boat charters, vineyards & hidden beaches", "right_badge": "Book"}},
				{ID: "blk-trv-e-gal", Type: "image_gallery", Title: "Coastal Photo Journal", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"layout": "grid_2",
					"aspect": "wide",
					"items": []map[string]string{
						{"photo": "travel", "caption": "Positano Sea Terrace"},
						{"photo": "restaurantBowl", "caption": "Cliffside Harvest Kitchen"},
						{"photo": "salon", "caption": "Saltwater Thermal Grotto"},
						{"photo": "realestate", "caption": "Lemon Grove Courtyard"},
					},
				}},
				{ID: "blk-trv-e-feed", Type: "posts_feed", Title: "Island & Coastal Guides", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
				{ID: "blk-trv-e-cta", Type: "cta_banner", Title: "Plan a Private Excursion", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "inquire"}, Props: map[string]any{"subtitle": "Our concierge arranges wooden boat charters and vineyard transfers.", "cta_label": "Message Concierge"}},
			},
		},
		{
			ID: "inquire", Title: "Inquire", Icon: "mail", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-trv-i-hdr", Type: "header", Title: "Plan Your Stay", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Direct desk reply within 1 hour"}},
				{ID: "blk-trv-i-slots", Type: "booking_slots", Title: "Preferred Arrival Window", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "stay_inquiry"}, Props: map[string]any{"dates": []string{"Fri 15", "Sat 16", "Sun 17", "Mon 18"}, "slots": []string{"1:00 PM", "3:00 PM", "5:00 PM"}, "button_label": "Send Stay Request"}},
				{ID: "blk-trv-i-form", Type: "contact_form", Title: "Custom Transfers & Notes", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "concierge"}, Props: map[string]any{"button_label": "Message Concierge", "fields": []string{"Name", "Email", "Dates & Guest Count"}}},
			},
		},
		{
			ID: "profile", Title: "Trips", Icon: "user", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-trv-prof", Type: "profile_card", Title: "My Stays & Saved Guides", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-trv-p-loy", Type: "loyalty_card", Title: "Returning Guest Perks", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"program_name": appName + " Guest Club", "tier": "DIRECT GUEST", "points_label": "2 Stays", "stamps_filled": 2, "stamps_total": 5, "reward_label": "Direct bookings include sunset breakfast & 2 PM checkout", "code": "COASTAL10"}},
				{ID: "blk-trv-leg", Type: "legal_links", Title: "Guest Policies & Privacy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "post_detail", Title: "Stay Detail", Icon: "file-text", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-trv-det", Type: "post_detail", Title: "Experience Guide", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "inquire"}},
			},
		},
	}
}

func communityClubScreens(appName string) []Screen {
	return []Screen{
		{
			ID: "home", Title: "Feed", Icon: "newspaper", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-com-hdr", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "perks"}, Props: map[string]any{"header_style": "search", "subtitle": "Builders & Creators Collective", "right_badge": "Pass", "search_placeholder": "Search discussions, chapters, or meetups..."}},
				{ID: "blk-com-st", Type: "stories_bar", Title: "Active Chapters", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "groups"}, Props: map[string]any{"stories": []map[string]any{
					{"id": "cm1", "label": "Founders", "badge": "LIVE", "headline": "Weekly Demo Thread", "subtitle": "Share what you shipped this week & get feedback.", "cta_label": "Open Feed", "photo": "community", "target": "groups", "color": "#2563EB"},
					{"id": "cm2", "label": "Design", "badge": "CRIT", "headline": "Friday UI Critique", "subtitle": "Drop a screen for calm peer review.", "cta_label": "Join Group", "photo": "agency", "target": "groups", "color": "#4F46E5"},
					{"id": "cm3", "label": "Meetups", "badge": "THU", "headline": "Oak Lounge Social", "subtitle": "Coffee, lightning talks & warm intros.", "cta_label": "See Events", "photo": "events", "target": "events", "color": "#0284C7"},
					{"id": "cm4", "label": "Perks", "badge": "VIP", "headline": "Partner Discounts", "subtitle": "Save on coworking, coffee & studio passes.", "cta_label": "View Perks", "photo": "pourover", "target": "perks", "color": "#0D9488"},
				}}},
				{ID: "blk-com-stats", Type: "stats_counter", Title: "Community Pulse", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"value": "4.8K", "label": "Members", "sub": "Verified"},
					{"value": "310", "label": "Weekly Posts", "sub": "Zero spam"},
					{"value": "24", "label": "Meetups", "sub": "This month"},
				}}},
				{ID: "blk-com-feed", Type: "posts_feed", Title: "Trending Discussions", DataBinding: "wp:latest_posts", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 4, "show_excerpt": true}},
				{ID: "blk-com-cats", Type: "category_strip", Title: "Topics", DataBinding: "wp:categories", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "groups"}},
				{ID: "blk-com-ev", Type: "schedule_timeline", Title: "Upcoming Club Events", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "events"}, Props: map[string]any{
					"items": []map[string]string{
						{"time": "Thu 6:30 PM", "title": "Oak Lounge Builders Mixer", "meta": "Downtown Clubhouse · 140 going", "tag": "IN-PERSON"},
						{"time": "Sat 10:00 AM", "title": "Coffee & Co-Working Morning", "meta": "Sunroom · Open tables", "tag": "CASUAL"},
						{"time": "Tue 12:00 PM", "title": "Founder AMA & Q&A", "meta": "Live Stream · Interactive", "tag": "ONLINE"},
					},
				}},
				{ID: "blk-com-loy", Type: "loyalty_card", Title: "Digital Member Card", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "perks"}, Props: map[string]any{
					"program_name": appName + " Pass", "tier": "FOUNDING MEMBER", "points_label": "Active 2026", "stamps_filled": 5, "stamps_total": 8, "reward_label": "Show at partner cafes & club doors", "code": makeInitials(appName) + "-2026",
				}},
				{ID: "blk-com-hero", Type: "hero_slider", Title: "Where Independent Makers Connect", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "groups"}, Props: map[string]any{"hero_style": "card", "badge": "MEMBER COLLECTIVE", "subtitle": "Thoughtful discussions, local chapter meetups, and member-only studio perks.", "cta_label": "Browse Discussions", "photo": "community"}},
				{ID: "blk-com-amb", Type: "team_grid", Title: "Chapter Ambassadors", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "groups"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Maya Lin", "role": "Design Chapter Host", "meta": "San Francisco", "initials": "ML"},
						{"name": "Omar Farooq", "role": "Founders Circle", "meta": "London", "initials": "OF"},
					},
				}},
				{ID: "blk-com-news", Type: "newsletter_card", Title: "Weekly Community Digest", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "newsletter"}, Props: map[string]any{"incentive": "Get top member discussions, open chapter meetups & perks every Monday.", "button_label": "Join Digest"}},
			},
		},
		{
			ID: "groups", Title: "Groups", Icon: "compass", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-com-g-hdr", Type: "header", Title: "Member Groups", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Join local chapters & topic circles"}},
				{ID: "blk-com-g-cards", Type: "feature_cards", Title: "Active Circles", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "home"}, Props: map[string]any{"items": []map[string]string{
					{"title": "Indie Builders & SaaS", "meta": "1.4K members", "desc": "Weekly demos, launch checklists, and transparent growth notes."},
					{"title": "Product & Craft Design", "meta": "980 members", "desc": "Calm UI critiques, typography systems, and portfolio reviews."},
					{"title": "Local Coffee Chapters", "meta": "18 cities", "desc": "Monthly morning meetups hosted by neighborhood ambassadors."},
				}}},
				{ID: "blk-com-g-feed", Type: "posts_feed", Title: "Recent Group Threads", DataBinding: "wp:latest_posts", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID: "events", Title: "Events", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-com-e-hdr", Type: "header", Title: "Club Events", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "RSVP in one tap"}},
				{ID: "blk-com-e-tl", Type: "schedule_timeline", Title: "This Week's Calendar", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"items": []map[string]string{
						{"time": "Thu 6:30 PM", "title": "Oak Lounge Builders Mixer", "meta": "Main Clubhouse · Drinks & talks", "tag": "RSVP"},
						{"time": "Sat 10:00 AM", "title": "Saturday Co-Work & Pour-Over", "meta": "Sunroom · Free for members", "tag": "OPEN"},
					},
				}},
				{ID: "blk-com-e-book", Type: "booking_slots", Title: "Reserve a Desk or Event Seat", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "rsvp"}, Props: map[string]any{"dates": []string{"Thu 14", "Fri 15", "Sat 16", "Tue 19"}, "slots": []string{"10:00 AM", "2:00 PM", "6:30 PM"}, "button_label": "Confirm RSVP"}},
			},
		},
		{
			ID: "perks", Title: "Perks", Icon: "star", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-com-pk-hdr", Type: "header", Title: "Member Perks", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Show your digital card at partner spots"}},
				{ID: "blk-com-pk-loy", Type: "loyalty_card", Title: "Digital Pass", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"program_name": appName + " Pass", "tier": "FOUNDING MEMBER", "points_label": "Active 2026", "stamps_filled": 5, "stamps_total": 8, "code": makeInitials(appName) + "-2026"}},
				{ID: "blk-com-pk-tiers", Type: "pricing_tiers", Title: "Membership Tiers", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "Digital Member", "price": "$19", "cycle": "/month", "badge": "ONLINE", "featured": false, "features": []string{"Full feed & topic circles", "Online AMAs & archive"}, "cta_label": "Join Digital"},
						{"name": "Clubhouse All-Access", "price": "$69", "cycle": "/month", "badge": "POPULAR", "featured": true, "features": []string{"Unlimited lounge co-working", "All local mixers & events", "Partner cafe & studio perks"}, "cta_label": "Join Clubhouse"},
					},
				}},
			},
		},
		{
			ID: "profile", Title: "Profile", Icon: "user", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-com-prof", Type: "profile_card", Title: "Member Profile", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-com-p-news", Type: "newsletter_card", Title: "Chapter & Meetup Alerts", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "newsletter"}, Props: map[string]any{"incentive": "Stay in the loop on local mixers and weekly demos.", "button_label": "Subscribe"}},
				{ID: "blk-com-p-leg", Type: "legal_links", Title: "Guidelines & Privacy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "post_detail", Title: "Post Detail", Icon: "file-text", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-com-det", Type: "post_detail", Title: "Discussion Thread", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_ugc_report": true}},
			},
		},
	}
}

func nonprofitCharityScreens(appName string) []Screen {
	return []Screen{
		{
			ID: "home", Title: "Home", Icon: "home", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-np-ann", Type: "announcement_bar", Title: "Spring Harvest Drive · 84% of Community Goal Reached", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "causes"}, Props: map[string]any{"message": "Spring Harvest Campaign · 84% Funded"}},
				{ID: "blk-np-hdr", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "causes"}, Props: map[string]any{"header_style": "editorial", "subtitle": "NEIGHBORHOOD IMPACT & CARE", "right_badge": "Support"}},
				{ID: "blk-np-hero", Type: "hero_slider", Title: "Nourishing Local Families Together", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "causes"}, Props: map[string]any{"hero_style": "full_bleed", "badge": "2026 IMPACT REPORT", "subtitle": "100% of neighborhood contributions fund fresh produce boxes, youth gardens, and volunteer kitchens.", "cta_label": "Explore Active Causes", "photo": "nonprofit"}},
				{ID: "blk-np-stats", Type: "stats_counter", Title: "Verified Annual Impact", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"value": "48K+", "label": "Meals Served", "sub": "Fresh local"},
					{"value": "19", "label": "Gardens", "sub": "Funded"},
					{"value": "620", "label": "Volunteers", "sub": "Active"},
				}}},
				{ID: "blk-np-bento", Type: "bento_grid", Title: "Featured Community Causes", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "causes"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "URGENT NEED", "title": "Weekend Produce Boxes", "meta": "84% funded · 400 families", "photo": "nonprofit"},
					"secondary_tiles": []map[string]any{
						{"badge": "YOUTH", "title": "School Gardens", "meta": "12 schools", "photo": "grocery"},
						{"badge": "VOLUNTEER", "title": "Saturday Packing", "meta": "18 spots", "photo": "community"},
					},
				}},
				{ID: "blk-np-tiers", Type: "pricing_tiers", Title: "Community Support Tiers", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "causes"}, Props: map[string]any{
					"subtitle": "Transparent allocation — audited annual reports published openly",
					"tiers": []map[string]any{
						{"name": "Family Harvest Box", "price": "$25", "cycle": "/month", "badge": "SUPPORTER", "featured": false, "features": []string{"Provides 1 weekly fresh produce box", "Quarterly field impact updates"}, "cta_label": "Sponsor a Box"},
						{"name": "Neighborhood Partner", "price": "$75", "cycle": "/month", "badge": "MOST IMPACTFUL", "featured": true, "features": []string{"Supports 3 local families monthly", "Funds youth garden seeds & tools", "Annual community dinner invite"}, "cta_label": "Become Partner"},
					},
				}},
				{ID: "blk-np-feed", Type: "posts_feed", Title: "Field Stories & Updates", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{"limit": 3, "show_excerpt": true}},
				{ID: "blk-np-sched", Type: "schedule_timeline", Title: "Upcoming Volunteer Drives", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "events"}, Props: map[string]any{
					"items": []map[string]string{
						{"time": "Sat 8:30 AM", "title": "Harvest Packing & Delivery", "meta": "Cedar St Barn · 18 spots open", "tag": "VOLUNTEER"},
						{"time": "Sun 10:00 AM", "title": "Community Garden Planting Day", "meta": "Eastside Beds · Family friendly", "tag": "OPEN"},
						{"time": "Wed 5:30 PM", "title": "Neighborhood Pantry Prep", "meta": "Community Hall", "tag": "WEEKLY"},
					},
				}},
				{ID: "blk-np-form", Type: "contact_form", Title: "Sign Up to Volunteer", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "volunteer"}, Props: map[string]any{"subtitle": "No experience required — join for 2 hours any weekend.", "button_label": "Join Volunteer Team", "fields": []string{"Name", "Email", "Availability"}}},
				{ID: "blk-np-loc", Type: "location_hours", Title: "Community Center & Pantry Hours", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Today", "is_open": true, "address": "305 Cedar Grove Ave, Portland, OR", "phone": "+1 (503) 555-0165",
					"hours": []map[string]string{{"day": "Tue – Sat", "time": "8:00 AM – 4:00 PM"}, {"day": "Sunday", "time": "10:00 AM – 2:00 PM"}},
				}},
				{ID: "blk-np-trust", Type: "trust_strip", Title: "Transparency & Governance", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "shield", "label": "501(c)(3) Verified", "sub": "Audited"},
					{"icon": "star", "label": "94% Direct", "sub": "To programs"},
					{"icon": "clock", "label": "Open Reports", "sub": "Published"},
				}}},
			},
		},
		{
			ID: "causes", Title: "Causes", Icon: "heart", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-np-c-hdr", Type: "header", Title: "Active Causes", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Direct neighborhood programs"}},
				{ID: "blk-np-c-tiers", Type: "pricing_tiers", Title: "Ways to Support", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "events"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "Family Harvest Box", "price": "$25", "cycle": "/month", "badge": "FRESH FOOD", "featured": false, "features": []string{"Weekly seasonal produce box", "Direct local farm sourcing"}, "cta_label": "Support Cause"},
						{"name": "Neighborhood Partner", "price": "$75", "cycle": "/month", "badge": "HIGH IMPACT", "featured": true, "features": []string{"3 families nourished monthly", "Youth garden education fund"}, "cta_label": "Partner Monthly"},
					},
				}},
				{ID: "blk-np-c-faq", Type: "faq_accordion", Title: "Transparency FAQ", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "How are funds allocated?", "a": "94% goes directly to food boxes, community gardens, and local families."},
					{"q": "Can I volunteer instead of donating?", "a": "Yes! Hands-on volunteers power every Saturday harvest packing shift."},
				}}},
			},
		},
		{
			ID: "events", Title: "Events", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-np-e-hdr", Type: "header", Title: "Volunteer Drives", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Bring friends & family"}},
				{ID: "blk-np-e-tl", Type: "schedule_timeline", Title: "Upcoming Shifts", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"items": []map[string]string{
						{"time": "Sat 8:30 AM", "title": "Harvest Box Packing", "meta": "Cedar St Barn · 18 spots", "tag": "OPEN"},
						{"time": "Sun 10:00 AM", "title": "Youth Garden Planting", "meta": "Eastside Beds · Tools provided", "tag": "FAMILY"},
					},
				}},
				{ID: "blk-np-e-slots", Type: "booking_slots", Title: "Reserve a Volunteer Shift", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "volunteer_shift"}, Props: map[string]any{"dates": []string{"Sat 16", "Sun 17", "Wed 20", "Sat 23"}, "slots": []string{"8:30 AM", "10:00 AM", "1:00 PM"}, "button_label": "Claim Shift"}},
			},
		},
		{
			ID: "stories", Title: "Stories", Icon: "newspaper", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-np-st-hdr", Type: "header", Title: "Field Stories", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Voices from our community"}},
				{ID: "blk-np-st-feed", Type: "posts_feed", Title: "Latest Updates", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
				{ID: "blk-np-st-news", Type: "newsletter_card", Title: "Monthly Field Report", DataBinding: "custom", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "submit_form", Target: "newsletter"}, Props: map[string]any{"incentive": "Receive transparent meal counts, garden photos & volunteer openings.", "button_label": "Subscribe"}},
			},
		},
		{
			ID: "profile", Title: "About", Icon: "user", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-np-prof", Type: "profile_card", Title: "Supporter Account", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-np-p-trust", Type: "trust_strip", Title: "Verified Impact", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "shield", "label": "501(c)(3) Verified", "sub": "Audited"},
					{"icon": "star", "label": "94% Direct", "sub": "To programs"},
					{"icon": "clock", "label": "Open Reports", "sub": "Published"},
				}}},
				{ID: "blk-np-leg", Type: "legal_links", Title: "Governance & Privacy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "post_detail", Title: "Story Detail", Icon: "file-text", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-np-det", Type: "post_detail", Title: "Impact Story", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
	}
}

func autoMotorsScreens(appName string) []Screen {
	return []Screen{
		{
			ID: "home", Title: "Showroom", Icon: "home", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-aut-hdr", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"header_style": "search", "subtitle": "Performance & EV Showroom", "right_badge": "Drive", "search_placeholder": "Search model, year, EV, AWD..."}},
				{ID: "blk-aut-cats", Type: "category_strip", Title: "Body Styles", DataBinding: "woo:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "inventory"}},
				{ID: "blk-aut-listings", Type: "listing_cards", Title: "Certified Showroom Fleet", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"subtitle": "160-point inspected electric & performance vehicles",
					"layout":   "stack",
					"items": []map[string]any{
						{"title": "2026 Apex GT-E Coupe", "price": "$64,900", "badge": "ELECTRIC", "location": "Bellevue Flagship · Ready for Delivery", "specs": []string{"410 mi Range", "Dual AWD", "2.9s 0-60"}, "photo": "auto"},
						{"title": "2026 Vanguard Touring SUV", "price": "$52,400", "badge": "AWD SUV", "location": "Certified Fleet · 7-Seat Cabin", "specs": []string{"Hybrid AWD", "7 Seats", "Air Ride"}, "photo": "autoSuv"},
						{"title": "2025 Solis Sport Sedan", "price": "$43,800", "badge": "LOW MILES", "location": "Perforated Leather Cockpit · 8,200 mi", "specs": []string{"Panoramic", "5-Yr Warranty", "AWD"}, "photo": "autoInterior"},
					},
				}},
				{ID: "blk-aut-stats", Type: "stats_counter", Title: "Certified Showroom Standards", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"value": "160-Pt", "label": "Inspected", "sub": "Every vehicle"},
					{"value": "5 Yr", "label": "Warranty", "sub": "Powertrain"},
					{"value": "4.9★", "label": "Drivers", "sub": "850+ reviews"},
				}}},
				{ID: "blk-aut-bento", Type: "bento_grid", Title: "Featured Collections", DataBinding: "woo:featured", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "inventory"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "ELECTRIC", "title": "2026 Apex GT-E Coupe", "meta": "$64,900 · 410 mi", "photo": "auto"},
					"secondary_tiles": []map[string]any{
						{"badge": "SUV", "title": "Vanguard AWD", "meta": "$52,400", "photo": "autoSuv"},
						{"badge": "COCKPIT", "title": "Solis Interior", "meta": "$43,800", "photo": "autoInterior"},
					},
				}},
				{ID: "blk-aut-grid", Type: "product_grid", Title: "Available Vehicles", DataBinding: "woo:featured", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"columns": 2, "limit": 4, "show_quick_add": false}},
				{ID: "blk-aut-book", Type: "booking_slots", Title: "Book Test Drive or Service Bay", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "test_drive"}, Props: map[string]any{
					"subtitle": "VIP test drives at our showroom or delivered to your office", "service_label": "Test Drive", "dates": []string{"Today", "Tomorrow", "Thu 14", "Fri 15", "Sat 16"}, "slots": []string{"10:00 AM", "11:30 AM", "2:00 PM", "4:00 PM", "5:30 PM"}, "button_label": "Reserve Drive",
				}},
				{ID: "blk-aut-price", Type: "pricing_tiers", Title: "Rental & Care Plans", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "finance"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "Weekend Escape Rental", "price": "$149", "cycle": "/day", "badge": "FLEX", "featured": false, "features": []string{"250 miles/day included", "Comprehensive coverage", "Contactless key pickup"}, "cta_label": "Reserve Rental"},
						{"name": "Monthly Subscription", "price": "$890", "cycle": "/month", "badge": "ALL-IN", "featured": true, "features": []string{"Swap models quarterly", "Maintenance & tires included", "Priority concierge support"}, "cta_label": "Explore Subscription"},
					},
				}},
				{ID: "blk-aut-loc", Type: "location_hours", Title: "Showroom & Service Hours", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "1450 Motorway Blvd, Bellevue, WA", "phone": "+1 (425) 555-0199",
					"hours": []map[string]string{{"day": "Mon – Sat", "time": "9:00 AM – 7:00 PM"}, {"day": "Sunday", "time": "10:00 AM – 5:00 PM"}},
				}},
				{ID: "blk-aut-rev", Type: "reviews_carousel", Title: "Driver Reviews", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Derek S.", "rating": 5, "text": "Booked my EV test drive in the app — keys were waiting when I pulled up.", "verified": false},
					{"author": "Priya V.", "rating": 5, "text": "Transparent pricing with zero dealership pressure.", "verified": false},
				}}},
			},
		},
		{
			ID: "inventory", Title: "Fleet", Icon: "shopping-bag", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-aut-i-hdr", Type: "header", Title: "Showroom Inventory", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"subtitle": "Filter by body style or powertrain", "right_badge": "Drive"}},
				{ID: "blk-aut-i-srch", Type: "search_bar", Title: "Search model, year, EV, AWD...", DataBinding: "woo:search", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"recent_searches": []string{"Apex GT-E", "SUV", "AWD"}}},
				{ID: "blk-aut-i-cats", Type: "category_strip", Title: "Body Types", DataBinding: "woo:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-aut-i-grid", Type: "product_grid", Title: "All Vehicles", DataBinding: "woo:all", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"columns": 2, "limit": 6, "show_quick_add": false}},
			},
		},
		{
			ID: "book", Title: "Drive", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-aut-b-hdr", Type: "header", Title: "Schedule Test Drive", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Showroom or home delivery test drive"}},
				{ID: "blk-aut-b-slots", Type: "booking_slots", Title: "Pick Your Slot", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "test_drive"}, Props: map[string]any{"dates": []string{"Today", "Tomorrow", "Thu 14", "Fri 15", "Sat 16"}, "slots": []string{"10:00 AM", "11:30 AM", "2:00 PM", "4:00 PM"}, "button_label": "Confirm Test Drive"}},
				{ID: "blk-aut-b-loc", Type: "location_hours", Title: "Showroom Directions", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "1450 Motorway Blvd, Bellevue, WA", "phone": "+1 (425) 555-0199",
					"hours": []map[string]string{{"day": "Mon – Sat", "time": "9:00 AM – 7:00 PM"}, {"day": "Sunday", "time": "10:00 AM – 5:00 PM"}},
				}},
			},
		},
		{
			ID: "finance", Title: "Plans", Icon: "layers", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-aut-f-hdr", Type: "header", Title: "Finance & Rental Plans", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Clear monthly options & trade-in"}},
				{ID: "blk-aut-f-tiers", Type: "pricing_tiers", Title: "Flexible Ownership & Rental", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "Weekend Rental", "price": "$149", "cycle": "/day", "badge": "SHORT-TERM", "featured": false, "features": []string{"250 miles/day", "Full insurance option"}, "cta_label": "Book Weekend"},
						{"name": "All-Inclusive Lease", "price": "$649", "cycle": "/month", "badge": "0% INTRO", "featured": true, "features": []string{"36-month warranty coverage", "Scheduled maintenance included"}, "cta_label": "Pre-Qualify"},
					},
				}},
				{ID: "blk-aut-f-ba", Type: "before_after", Title: "Ceramic Detailing Showcase", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"before_label": "Standard", "after_label": "Ceramic Pro", "before_photo": "auto", "after_photo": "autoSuv", "caption": "Complimentary 5-year ceramic paint protection on certified deliveries.",
				}},
				{ID: "blk-aut-f-form", Type: "contact_form", Title: "Trade-In Estimate", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "trade_in"}, Props: map[string]any{"button_label": "Get Trade-In Value", "fields": []string{"Name", "Email", "Year / Make / Mileage"}}},
			},
		},
		{
			ID: "profile", Title: "Saved", Icon: "user", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-aut-prof", Type: "profile_card", Title: "Garage & Saved Vehicles", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_offline_saved": true, "show_delete_account": true}},
				{ID: "blk-aut-p-loy", Type: "loyalty_card", Title: "Drivers Club Pass", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"program_name": appName + " Drivers Club", "tier": "VIP DRIVER", "points_label": "Complimentary Detailing", "stamps_filled": 3, "stamps_total": 5, "code": makeInitials(appName) + "-VIP"}},
				{ID: "blk-aut-p-faq", Type: "faq_accordion", Title: "Test Drive & Warranty FAQ", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Can I book a home-delivery test drive?", "a": "Yes — select any arrival window on the Drive tab and our concierge brings the vehicle to you."},
					{"q": "What does the 5-year warranty cover?", "a": "Every certified EV and AWD vehicle includes full powertrain and battery coverage."},
				}}},
				{ID: "blk-aut-leg", Type: "legal_links", Title: "Dealer Disclosures & Privacy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "product_detail", Title: "Vehicle Detail", Icon: "package", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-aut-det", Type: "product_detail", Title: "Vehicle Specs", DataBinding: "woo:product_current", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"show_wishlist": true}},
			},
		},
	}
}

func agencyPortfolioScreens(appName string) []Screen {
	return []Screen{
		{
			ID: "home", Title: "Work", Icon: "compass", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-ag-hdr", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"header_style": "standard", "subtitle": "Product Design & Engineering", "right_badge": "Book Call"}},
				{ID: "blk-ag-hero", Type: "hero_slider", Title: "Digital Products Engineered for Speed", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"hero_style": "split_promo", "badge": "Q2 SLOTS OPEN", "subtitle": "We partner with SaaS & commerce teams to design and ship flagship software.", "cta_label": "Book Call", "photo": "agency"}},
				{ID: "blk-ag-brands", Type: "brand_strip", Title: "Selected Clients", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"brands": []string{"Linearity", "NordBank", "Kova Health", "VeloCloud", "Solis AI"}}},
				{ID: "blk-ag-bento", Type: "bento_grid", Title: "Selected Case Studies", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "FINTECH · 2026", "title": "NordBank Mobile Core", "meta": "+48% activation · 6 weeks", "photo": "agency"},
					"secondary_tiles": []map[string]any{
						{"badge": "SAAS", "title": "VeloCloud Console", "meta": "Design System", "photo": "heroDesk"},
						{"badge": "COMMERCE", "title": "Atelier App", "meta": "3.2x Conversion", "photo": "fashion"},
					},
				}},
				{ID: "blk-ag-stats", Type: "stats_counter", Title: "Proven Delivery Metrics", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"value": "64+", "label": "Shipped", "sub": "Apps & SaaS"},
					{"value": "96%", "label": "Retention", "sub": "Repeat clients"},
					{"value": "3.4x", "label": "Avg ROI", "sub": "Launch lift"},
				}}},
				{ID: "blk-ag-tiers", Type: "pricing_tiers", Title: "Engagement Models", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{
					"subtitle": "Fixed-scope clarity with senior principals — zero handoff to juniors",
					"tiers": []map[string]any{
						{"name": "2-Week Product Sprint", "price": "$6,500", "cycle": "/ sprint", "badge": "FAST LAUNCH", "featured": false, "features": []string{"UX architecture & interactive prototype", "Production design tokens", "Async Loom reviews daily"}, "cta_label": "Book Sprint"},
						{"name": "Dedicated Studio Retainer", "price": "$11,500", "cycle": "/month", "badge": "MOST POPULAR", "featured": true, "features": []string{"Principal designer + full-stack engineer", "Continuous shipping & QA", "Weekly roadmap sync & Slack access"}, "cta_label": "Reserve Retainer"},
					},
				}},
				{ID: "blk-ag-proc", Type: "schedule_timeline", Title: "4-Step Delivery Process", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "process"}, Props: map[string]any{
					"items": []map[string]string{
						{"time": "Week 1", "title": "Discovery & Architecture", "meta": "User flows, metrics & technical scope", "tag": "ALIGN"},
						{"time": "Week 2", "title": "Visual Craft & Systems", "meta": "High-contrast UI, dark mode & components", "tag": "DESIGN"},
						{"time": "Week 3–4", "title": "Production Engineering", "meta": "Native build, API integration & speed tuning", "tag": "BUILD"},
						{"time": "Week 5", "title": "QA & Store Launch", "meta": "Compliance check, handoff & analytics", "tag": "SHIP"},
					},
				}},
				{ID: "blk-ag-team", Type: "team_grid", Title: "Studio Leadership", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "profile"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Soren Lindqvist", "role": "Design Partner", "meta": "Ex-Stripe · 12 yrs", "initials": "SL"},
						{"name": "Riya Kapoor", "role": "Engineering Partner", "meta": "Systems · 11 yrs", "initials": "RK"},
					},
				}},
				{ID: "blk-ag-rev", Type: "reviews_carousel", Title: "Client Perspectives", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Jonas K., CTO", "rating": 5, "text": "Shipped our mobile core in 5 weeks — cleaner than teams triple the size.", "verified": false},
					{"author": "Claire D., VP", "rating": 5, "text": "Rare studio that obsesses equally over visual craft and launch speed.", "verified": false},
				}}},
				{ID: "blk-ag-book", Type: "booking_slots", Title: "Book a 20-Min Discovery Call", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "discovery_call"}, Props: map[string]any{
					"subtitle": "Meet directly with Soren & Riya", "service_label": "Intro Call", "dates": []string{"Tomorrow", "Thu 14", "Fri 15", "Mon 18"}, "slots": []string{"9:00 AM", "11:00 AM", "2:00 PM", "4:00 PM"}, "button_label": "Book Call",
				}},
				{ID: "blk-ag-faq", Type: "faq_accordion", Title: "Working Together FAQ", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Do we own 100% of the code and Figma files?", "a": "Yes — full IP transfer, clean Git repos, and zero proprietary lock-in."},
					{"q": "How quickly can we kick off?", "a": "New sprint slots typically start within 5–10 business days."},
				}}},
			},
		},
		{
			ID: "services", Title: "Services", Icon: "layers", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-ag-s-hdr", Type: "header", Title: "Capabilities", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{"subtitle": "End-to-end design & engineering", "right_badge": "Book"}},
				{ID: "blk-ag-s-gal", Type: "image_gallery", Title: "Selected Visual Craft", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"layout": "grid_2",
					"aspect": "wide",
					"items": []map[string]string{
						{"photo": "agency", "caption": "NordBank Mobile Core"},
						{"photo": "heroDesk", "caption": "VeloCloud Design System"},
						{"photo": "fashionTrench", "caption": "Atelier Commerce Redesign"},
						{"photo": "editorial", "caption": "Editorial Typography Kit"},
					},
				}},
				{ID: "blk-ag-s-tiers", Type: "pricing_tiers", Title: "Packages & Retainers", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{
					"tiers": []map[string]any{
						{"name": "2-Week Product Sprint", "price": "$6,500", "cycle": "/ sprint", "badge": "FIXED SCOPE", "featured": false, "features": []string{"Interactive prototype & UI kit", "Engineering handoff specs"}, "cta_label": "Start Sprint"},
						{"name": "Dedicated Studio Retainer", "price": "$11,500", "cycle": "/month", "badge": "POPULAR", "featured": true, "features": []string{"Principal design + full-stack dev", "Weekly production releases"}, "cta_label": "Reserve Slot"},
					},
				}},
				{ID: "blk-ag-s-feed", Type: "posts_feed", Title: "Case Studies & Essays", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID: "process", Title: "Process", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-ag-p-hdr", Type: "header", Title: "How We Ship", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Calm, transparent weekly cadence"}},
				{ID: "blk-ag-p-tl", Type: "schedule_timeline", Title: "4-Step Delivery Process", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"items": []map[string]string{
						{"time": "Step 01", "title": "Audit & Scope Blueprint", "meta": "Clear goals, KPIs & architecture doc", "tag": "WEEK 1"},
						{"time": "Step 02", "title": "Design System & Flows", "meta": "Swiss typography, tokens & states", "tag": "WEEK 2"},
						{"time": "Step 03", "title": "Iterative Engineering", "meta": "Tested PRs & live preview builds", "tag": "WEEK 3–4"},
						{"time": "Step 04", "title": "Launch & Optimization", "meta": "Performance audit & clean handover", "tag": "WEEK 5"},
					},
				}},
				{ID: "blk-ag-p-stats", Type: "stats_counter", Title: "Studio Benchmarks", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"value": "64+", "label": "Products", "sub": "Launched"},
					{"value": "<1s", "label": "Load Target", "sub": "Web & Mobile"},
					{"value": "100%", "label": "Code Owned", "sub": "Zero lock-in"},
				}}},
			},
		},
		{
			ID: "contact", Title: "Contact", Icon: "mail", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-ag-c-hdr", Type: "header", Title: "Start a Project", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Direct reply from founders within 24h"}},
				{ID: "blk-ag-c-slots", Type: "booking_slots", Title: "Pick a Discovery Call Slot", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "discovery_call"}, Props: map[string]any{"dates": []string{"Tomorrow", "Thu 14", "Fri 15", "Mon 18"}, "slots": []string{"9:00 AM", "11:00 AM", "2:00 PM", "4:00 PM"}, "button_label": "Schedule Intro"}},
				{ID: "blk-ag-c-form", Type: "contact_form", Title: "Project Brief", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "project_brief"}, Props: map[string]any{"button_label": "Send Brief", "fields": []string{"Name", "Email", "Timeline & Goals"}}},
			},
		},
		{
			ID: "profile", Title: "About", Icon: "user", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-ag-a-hdr", Type: "header", Title: "About " + appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Zurich & San Francisco"}},
				{ID: "blk-ag-a-team", Type: "team_grid", Title: "Principals", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Soren Lindqvist", "role": "Design Partner", "meta": "Ex-Stripe · 12 yrs", "initials": "SL"},
						{"name": "Riya Kapoor", "role": "Engineering Partner", "meta": "Systems · 11 yrs", "initials": "RK"},
					},
				}},
				{ID: "blk-ag-a-loc", Type: "location_hours", Title: "Studio Offices", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "548 Mission St, Floor 6, San Francisco, CA", "phone": "+1 (415) 555-0133",
					"hours": []map[string]string{{"day": "Mon – Fri", "time": "9:00 AM – 6:00 PM PT"}},
				}},
				{ID: "blk-ag-a-profile", Type: "profile_card", Title: "Client Account", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"show_delete_account": true}},
				{ID: "blk-ag-a-leg", Type: "legal_links", Title: "Legal & Privacy", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "post_detail", Title: "Case Study Detail", Icon: "file-text", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-ag-det", Type: "post_detail", Title: "Case Study", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "contact"}},
			},
		},
	}
}

func electronicsMegastoreScreens(appName string) []Screen {
	return []Screen{
		{
			ID: "home", Title: "Home", Icon: "home", Kind: "tab",
			Blocks: []Block{
				// High-Conversion Tech Deal Hub: Search Header -> Flash Deal Countdown -> 4-Col Quick Actions -> 2-Up Deal Banners -> Quick-Add Grid
				{ID: "blk-el-hdr", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"header_style": "search", "subtitle": "Authorized Tech & Express Dispatch", "right_badge": "Cart", "search_placeholder": "Search headphones, laptops, watches..."}},
				{ID: "blk-el-flash", Type: "flash_sale_countdown", Title: "Mega Tech Flash Drop", DataBinding: "woo:on_sale", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": "Up to 40% off flagship audio, displays & keyboards", "badge": "MEGA DEAL", "hours_remaining": 9, "cta_label": "Grab Deals"}},
				{ID: "blk-el-quick", Type: "quick_action_grid", Title: "Shop by Department", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{
					"columns": 4,
					"items": []map[string]string{
						{"label": "Audio", "icon": "headphones", "target": "shop", "color": "#1D4ED8"},
						{"label": "Wearables", "icon": "star", "target": "shop", "color": "#0284C7"},
						{"label": "Workstations", "icon": "layers", "target": "shop", "color": "#7C3AED"},
						{"label": "Flash Deals", "icon": "tag", "target": "deals", "color": "#E11D48"},
					},
				}},
				{ID: "blk-el-promos", Type: "promo_banner_grid", Title: "Spotlight Bundles", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{
					"layout": "2-up",
					"banners": []map[string]any{
						{"badge": "FLAGSHIP ANC", "title": "Studio Audio", "subtitle": "Save $70 + Free Case", "cta": "Shop", "photo": "headphones"},
						{"badge": "DESK PRO", "title": "Mechanical Sets", "subtitle": "Hot-swap & aluminum", "cta": "Explore", "photo": "keyboard"},
					},
				}},
				{ID: "blk-el-grid", Type: "product_grid", Title: "Top Tech Bestsellers", DataBinding: "woo:featured", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 6, "show_quick_add": true}},
				{ID: "blk-el-bento", Type: "bento_grid", Title: "Flagship Showcase", DataBinding: "woo:featured", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{
					"primary_tile": map[string]any{"badge": "EDITOR PICK", "title": "Pro ANC Studio Over-Ear", "meta": "$249 · 42h Battery", "photo": "headphones"},
					"secondary_tiles": []map[string]any{
						{"badge": "WEARABLE", "title": "Titanium GPS Watch", "meta": "$299", "photo": "smartwatch"},
						{"badge": "INPUT", "title": "CNC 75% Keyboard", "meta": "$159", "photo": "keyboard"},
					},
				}},
				{ID: "blk-el-brands", Type: "brand_strip", Title: "Authorized Brands", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"brands": []string{"SoundLab", "NovaTech", "Keycraft", "VoltCore", "Aether", "Chrono"}}},
				{ID: "blk-el-tabbed", Type: "tabbed_feed", Title: "Browse Tech Catalog", DataBinding: "woo:all", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}},
				{ID: "blk-el-reviews", Type: "reviews_carousel", Title: "Verified Buyer Ratings", DataBinding: "woo:reviews", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Rohan D.", "rating": 5, "text": "Genuine sealed box arrived next morning with instant warranty registration.", "verified": false},
					{"author": "Hannah K.", "rating": 5, "text": "Filtering by department and comparing bundle deals on mobile is super fast.", "verified": false},
					{"author": "Devon M.", "rating": 5, "text": "Trade-in credit applied directly in cart with zero phone calls needed.", "verified": false},
				}}},
				{ID: "blk-el-trust", Type: "trust_strip", Title: "Buyer Protection", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "shield", "label": "2-Yr Warranty", "sub": "Official coverage"},
					{"icon": "truck", "label": "Next-Day Ship", "sub": "Insured dispatch"},
					{"icon": "lock", "label": "0% EMI / Pay", "sub": "Encrypted checkout"},
				}}},
				{ID: "blk-el-cta", Type: "cta_banner", Title: "Trade In & Save Up to $250", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "deals"}, Props: map[string]any{"subtitle": "Instant valuation on phones, laptops, and audio gear.", "cta_label": "Check Deals"}},
			},
		},
		{
			ID: "shop", Title: "Deals", Icon: "tag", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-el-s-hdr", Type: "header", Title: "All Tech & Deals", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "cart"}, Props: map[string]any{"subtitle": "Featured tech catalog & express dispatch", "right_badge": "Cart"}},
				{ID: "blk-el-s-cats", Type: "category_strip", Title: "Departments", DataBinding: "woo:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-el-s-grid", Type: "product_grid", Title: "Featured Hardware", DataBinding: "woo:all", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 8, "show_quick_add": true}},
			},
		},
		{
			ID: "search", Title: "Search", Icon: "search", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-el-q-hdr", Type: "header", Title: "Search Catalog", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Models, SKUs, brands & accessories"}},
				{ID: "blk-el-q-bar", Type: "search_bar", Title: "Search Electronics", DataBinding: "woo:search", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"placeholder": "Search ANC headphones, 75% keyboard...", "recent_searches": []string{"ANC Headphones", "Smartwatch", "Mechanical Keyboard", "USB-C Dock"}}},
				{ID: "blk-el-q-cats", Type: "category_strip", Title: "Browse Departments", DataBinding: "woo:categories", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"layout_style": "photo_cards"}},
				{ID: "blk-el-q-car", Type: "product_carousel", Title: "Trending Tech Picks", DataBinding: "woo:featured", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"limit": 6}},
				{ID: "blk-el-q-brands", Type: "brand_strip", Title: "Shop by Brand", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"brands": []string{"SoundLab", "NovaTech", "Keycraft", "VoltCore", "Aether", "Chrono"}}},
			},
		},
		{
			ID: "cart", Title: "Cart", Icon: "shopping-cart", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-el-c-hdr", Type: "header", Title: "Your Tech Bag", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Protected checkout & order tracking"}},
				{ID: "blk-el-c-sum", Type: "cart_summary", Title: "Order Summary", DataBinding: "woo:cart", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_url", Target: "/checkout"}, Props: map[string]any{"free_shipping_threshold": 75, "promo_placeholder": "VOLT15"}},
				{ID: "blk-el-c-chk", Type: "checkout_handoff", Title: "Express Checkout", DataBinding: "woo:checkout", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_url", Target: "/checkout"}, Props: map[string]any{"button_label": "Proceed to Checkout"}},
				{ID: "blk-el-c-upsell", Type: "product_carousel", Title: "Complete Your Setup", DataBinding: "woo:featured", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"limit": 4, "exclude_cart_items": true}},
				{ID: "blk-el-c-trust", Type: "trust_strip", Title: "Hardware Protection", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "shield", "label": "2-Yr Warranty", "sub": "Official coverage"},
					{"icon": "truck", "label": "Insured Ship", "sub": "Next-day dispatch"},
					{"icon": "lock", "label": "Secure Pay", "sub": "Cards & wallets"},
				}}},
			},
		},
		{
			ID: "profile", Title: "Account", Icon: "user", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-el-p-hdr", Type: "header", Title: "Member Account", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Orders, warranties & saved items"}},
				{ID: "blk-el-p-card", Type: "profile_card", Title: "Account", DataBinding: "wp:account", StylePreset: "compact", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-el-p-loy", Type: "loyalty_card", Title: appName + " Rewards", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "deals"}, Props: map[string]any{"program_name": appName + " Rewards", "tier": "PRO MEMBER", "points_label": "7 / 10 Orders", "stamps_filled": 7, "stamps_total": 10, "reward_label": "$30 Off Accessory — Earn 3% back on every hardware order", "code": "VOLT15"}},
				{ID: "blk-el-p-leg", Type: "legal_links", Title: "Warranty & Legal", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "deals", Title: "Weekly Drops", Icon: "zap", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-el-d-hdr", Type: "header", Title: "Weekly Tech Drops", DataBinding: "custom", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": "Limited-stock price drops"}},
				{ID: "blk-el-d-flash", Type: "flash_sale_countdown", Title: "48-Hour Clearance", DataBinding: "woo:on_sale", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}, Props: map[string]any{"subtitle": "Open-box certified & seasonal bundles", "badge": "CLEARANCE", "hours_remaining": 14, "cta_label": "View All"}},
				{ID: "blk-el-d-grid", Type: "product_grid", Title: "On Sale Right Now", DataBinding: "woo:on_sale", StylePreset: "compact", Visible: true, Action: TapAction{Type: "open_product", Target: "product_detail"}, Props: map[string]any{"columns": 2, "limit": 6, "show_quick_add": true}},
			},
		},
		{
			ID: "product_detail", Title: "Product Detail", Icon: "shopping-bag", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-el-pd", Type: "product_detail", Title: "Product Details", DataBinding: "woo:product_current", StylePreset: "compact", Visible: true, Action: TapAction{Type: "add_to_cart", Target: "cart"}},
			},
		},
		{
			ID: "post_detail", Title: "Buying Guide", Icon: "file-text", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-el-post", Type: "post_detail", Title: "Tech Buying Guide", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "shop"}},
			},
		},
	}
}

func localServicesMarketplaceScreens(appName string) []Screen {
	return []Screen{
		{
			ID: "home", Title: "Explore", Icon: "compass", Kind: "tab",
			Blocks: []Block{
				// FluxStore Listing / UrbanCompany-Style Verified Pros: Search Header -> Card Hero -> 4-Col Service Shortcuts -> Verified Provider Listing Cards -> Booking Slots
				{ID: "blk-ls-hdr", Type: "header", Title: appName, DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"header_style": "search", "subtitle": "Background-Checked Local Pros", "right_badge": "Book", "search_placeholder": "Search cleaning, plumbing, AC repair..."}},
				{ID: "blk-ls-hero", Type: "hero_slider", Title: "Trusted Home Pros, Same-Day Arrival", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"hero_style": "card", "subtitle": "Upfront fixed pricing, insured specialists, and live arrival tracking across your city.", "cta_label": "Book a Pro", "badge": "100% INSURED", "photo": "serviceCleaning"}},
				{ID: "blk-ls-quick", Type: "quick_action_grid", Title: "Popular Home Services", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "services"}, Props: map[string]any{
					"columns": 4,
					"items": []map[string]string{
						{"label": "Cleaning", "icon": "sparkles", "target": "services", "color": "#0E7490"},
						{"label": "Plumbing", "icon": "settings", "target": "services", "color": "#2563EB"},
						{"label": "Electrical", "icon": "award", "target": "services", "color": "#B45309"},
						{"label": "Handyman", "icon": "home", "target": "book", "color": "#047857"},
					},
				}},
				{ID: "blk-ls-listings", Type: "listing_cards", Title: "Top-Rated Verified Pros", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"subtitle": "Fixed upfront quotes · Tap any provider to reserve",
					"items": []map[string]any{
						{"badge": "VERIFIED PRO", "price": "$89/visit", "title": "SparkleCraft Deep Home Reset", "location": "Central & Westside · 4.9★ (320 jobs)", "specs": []string{"3-Hr Crew", "Eco Supplies", "Same Day"}, "photo": "serviceCleaning"},
						{"badge": "LICENSED", "price": "$75/hr", "title": "VoltSafe Electrical & Smart Home", "location": "Metro Area · 4.9★ (215 jobs)", "specs": []string{"EV Chargers", "Smart Thermostats", "Insured"}, "photo": "serviceTechnician"},
						{"badge": "FAST DISPATCH", "price": "$95 flat", "title": "ArcticFlow AC & HVAC Tune-Up", "location": "All Zip Codes · 4.8★ (180 jobs)", "specs": []string{"21-Pt Check", "Filter Swap", "90-Day Guarantee"}, "photo": "serviceTechnician"},
					},
				}},
				{ID: "blk-ls-cats", Type: "category_strip", Title: "Browse Categories", DataBinding: "wp:categories", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "services"}},
				{ID: "blk-ls-book", Type: "booking_slots", Title: "Quick Arrival Windows", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "service_booking"}, Props: map[string]any{
					"subtitle": "Pick an arrival window — free reschedule up to 2h prior",
					"service_label": "Verified Pro Visit",
					"dates": []string{"Today", "Tomorrow", "Thu 14", "Fri 15", "Sat 16"},
					"slots": []string{"8:00 AM", "10:00 AM", "1:00 PM", "3:30 PM", "5:00 PM"},
					"button_label": "Confirm Arrival Window",
				}},
				{ID: "blk-ls-team", Type: "team_grid", Title: "Featured Local Specialists", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "pros"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Carlos Mendez", "role": "Master Electrician", "meta": "4.9★ · 410 jobs", "initials": "CM"},
						{"name": "Nadia Okafor", "role": "Home Care Lead", "meta": "5.0★ · 580 jobs", "initials": "NO"},
						{"name": "Tariq Hassan", "role": "HVAC & Plumbing", "meta": "4.9★ · 330 jobs", "initials": "TH"},
						{"name": "Elena Vance", "role": "Smart Home Tech", "meta": "5.0★ · 290 jobs", "initials": "EV"},
					},
				}},
				{ID: "blk-ls-price", Type: "pricing_tiers", Title: "Home Care Plans", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"subtitle": "Pay per visit or save 20% with seasonal maintenance",
					"tiers": []map[string]any{
						{"name": "On-Demand Visit", "price": "$79", "cycle": "/ booking", "badge": "FLEXIBLE", "featured": false, "features": []string{"Upfront flat-rate quote", "Background-checked pro", "30-day workmanship warranty"}, "cta_label": "Book Once"},
						{"name": "Home Shield Plus", "price": "$39", "cycle": "/ month", "badge": "BEST VALUE", "featured": true, "features": []string{"20% off every service booking", "Priority 2-hour emergency slots", "2 free seasonal tune-ups/year"}, "cta_label": "Join Plus"},
					},
				}},
				{ID: "blk-ls-reviews", Type: "reviews_carousel", Title: "Homeowner Reviews", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"reviews": []map[string]any{
					{"author": "Rachel T.", "rating": 5, "text": "Booked an electrician at 9 AM, Carlos arrived at 11 AM and fixed two circuits cleanly.", "verified": false},
					{"author": "Kevin B.", "rating": 5, "text": "Zero surprise fees — the quote in the app matched the final invoice to the penny.", "verified": false},
					{"author": "Amira S.", "rating": 5, "text": "The deep clean crew was spotless and punctual. We now book every two weeks.", "verified": false},
				}}},
				{ID: "blk-ls-trust", Type: "trust_strip", Title: appName + " Protection", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"icon": "shield", "label": "ID Verified", "sub": "Background check"},
					{"icon": "lock", "label": "Upfront Price", "sub": "No hidden fees"},
					{"icon": "clock", "label": "On-Time", "sub": "Same-day slots"},
				}}},
				{ID: "blk-ls-faq", Type: "faq_accordion", Title: "Booking Questions", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"items": []map[string]string{
					{"q": "Are all service pros background-checked?", "a": "Yes — every provider passes identity, license, and insurance verification before appearing in the app."},
					{"q": "Can I reschedule my booking?", "a": "Free rescheduling or cancellation anytime up to 2 hours before your arrival window."},
				}}},
			},
		},
		{
			ID: "services", Title: "Services", Icon: "layers", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-ls-s-hdr", Type: "header", Title: "All Home Services", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"subtitle": "Upfront quotes across 40+ local trades", "right_badge": "Book"}},
				{ID: "blk-ls-s-cats", Type: "category_strip", Title: "Filter Trade", DataBinding: "wp:categories", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-ls-s-menu", Type: "menu_list", Title: "Fixed-Price Service Packages", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"show_photos":   true,
					"button_action": "book",
					"items": []map[string]string{
						{"title": "3-Hr Deep Home Cleaning", "price": "$89", "tag": "3-Hr Crew", "desc": "2-person vetted crew, eco supplies & kitchen/bath detail checklist.", "photo": "serviceCleaning"},
						{"title": "Licensed Electrician Visit", "price": "$75", "tag": "Same Day", "desc": "Smart switches, ceiling fans, outlet diagnostics & safety test.", "photo": "serviceTechnician"},
						{"title": "21-Point AC & HVAC Tune-Up", "price": "$95", "tag": "Seasonal", "desc": "Coil flush, refrigerant check, thermostat test & pleated filter.", "photo": "serviceTechnician"},
						{"title": "Emergency Leak & Drain Fix", "price": "$85", "tag": "2-Hr Arrival", "desc": "Upfront flat diagnostic with 90-day workmanship guarantee.", "photo": "clinic"},
					},
				}},
			},
		},
		{
			ID: "book", Title: "Book", Icon: "calendar", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-ls-b-hdr", Type: "header", Title: "Schedule a Pro", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Instant confirmation · Pay after completion"}},
				{ID: "blk-ls-b-slots", Type: "booking_slots", Title: "Choose Arrival Window", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "submit_form", Target: "service_booking"}, Props: map[string]any{"dates": []string{"Today", "Tomorrow", "Thu 14", "Fri 15", "Sat 16"}, "slots": []string{"8:00 AM", "10:00 AM", "1:00 PM", "3:30 PM", "5:00 PM"}, "button_label": "Reserve Pro"}},
				{ID: "blk-ls-b-form", Type: "contact_form", Title: "Job Notes & Address", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "submit_form", Target: "job_notes"}, Props: map[string]any{"button_label": "Submit Request", "fields": []string{"Full Name", "Phone Number", "Address & Job Details"}}},
			},
		},
		{
			ID: "pros", Title: "Pros", Icon: "users", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-ls-pr-hdr", Type: "header", Title: "Verified Local Pros", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{"subtitle": "Licensed, insured & rated by neighbors"}},
				{ID: "blk-ls-pr-team", Type: "team_grid", Title: "Top-Rated Specialists", DataBinding: "custom", StylePreset: "elevated", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}, Props: map[string]any{
					"layout": "grid",
					"members": []map[string]any{
						{"name": "Carlos Mendez", "role": "Master Electrician", "meta": "4.9★ · 410 jobs", "initials": "CM"},
						{"name": "Nadia Okafor", "role": "Home Care Lead", "meta": "5.0★ · 580 jobs", "initials": "NO"},
						{"name": "Tariq Hassan", "role": "HVAC & Plumbing", "meta": "4.9★ · 330 jobs", "initials": "TH"},
						{"name": "Elena Vance", "role": "Smart Home Tech", "meta": "5.0★ · 290 jobs", "initials": "EV"},
					},
				}},
				{ID: "blk-ls-pr-feed", Type: "posts_feed", Title: "Home Maintenance Tips", DataBinding: "wp:latest_posts", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_post", Target: "post_detail"}},
			},
		},
		{
			ID: "profile", Title: "Account", Icon: "user", Kind: "tab",
			Blocks: []Block{
				{ID: "blk-ls-a-hdr", Type: "header", Title: "My Bookings & Pass", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{"subtitle": "Receipts, guarantees & saved addresses"}},
				{ID: "blk-ls-a-card", Type: "profile_card", Title: "Account", DataBinding: "wp:account", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
				{ID: "blk-ls-a-loc", Type: "location_hours", Title: "Dispatch Support Desk", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}, Props: map[string]any{
					"status_label": "Open Now", "is_open": true, "address": "Serving Greater Metro Area · 24/7 Emergency Line", "phone": "+1 (800) 555-0194",
					"hours": []map[string]string{{"day": "Daily Dispatch", "time": "7:00 AM – 9:00 PM"}},
				}},
				{ID: "blk-ls-a-leg", Type: "legal_links", Title: "Guarantee & Legal", DataBinding: "custom", StylePreset: "minimal", Visible: true, Action: TapAction{Type: "none"}},
			},
		},
		{
			ID: "post_detail", Title: "Home Guide", Icon: "file-text", Kind: "detail",
			Blocks: []Block{
				{ID: "blk-ls-det", Type: "post_detail", Title: "Homeowner Guide", DataBinding: "wp:post_current", StylePreset: "editorial", Visible: true, Action: TapAction{Type: "open_screen", Target: "book"}},
			},
		},
	}
}
