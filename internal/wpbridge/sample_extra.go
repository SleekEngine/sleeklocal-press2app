package wpbridge

// samplePreviewExtra returns tailored offline sample datasets for the 8 new high-demand niche starter kits.
func samplePreviewExtra(starterKit string) (PreviewData, bool) {
	switch starterKit {
	case "salon-spa-booking":
		return PreviewData{
			SiteName:       "Maison Rose Spa",
			SiteURL:        "offline://sample-salon",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "facials", Name: "Facials", Count: 12, Icon: "sparkles"},
				{ID: "hair", Name: "Hair Studio", Count: 18, Icon: "scissors"},
				{ID: "nails", Name: "Nails", Count: 14, Icon: "heart"},
				{ID: "massage", Name: "Body & Spa", Count: 10, Icon: "sun"},
			},
			Products: []ProductItem{
				{ID: "sa1", Name: "Rosehip Glow Facial Oil", Price: "$58.00", Category: "Facials", Badge: "Bestseller", Rating: 4.9, InStock: true, ShortDesc: "Cold-pressed organic rosehip & squalane night elixir."},
				{ID: "sa2", Name: "Silk Bond Repair Mask", Price: "$44.00", Category: "Hair Studio", Badge: "Salon Pick", Rating: 4.9, InStock: true, ShortDesc: "Restorative botanical keratin treatment for glossy hair."},
			},
			Posts: []PostItem{
				{ID: "sap1", Title: "Spring Botanical Skincare Ritual: 4 Calm Steps", Excerpt: "How lymphatic facial massage and gentle enzymes restore natural radiance.", Category: "Facials", Date: "2026-12-15", Author: "Sora Takahashi", ReadTime: "3 min read"},
				{ID: "sap2", Title: "Preparing for Your Lived-In Balayage Appointment", Excerpt: "Colorist notes on gloss care, bond masks, and low-maintenance toning.", Category: "Hair Studio", Date: "2026-12-11", Author: "Camille Laurent", ReadTime: "4 min read"},
			},
		}, true

	case "fitness-gym-club":
		return PreviewData{
			SiteName:       "IronPulse Club",
			SiteURL:        "offline://sample-fitness",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "hiit", Name: "Strength & HIIT", Count: 22, Icon: "zap"},
				{ID: "yoga", Name: "Heated Yoga", Count: 18, Icon: "sun"},
				{ID: "mobility", Name: "Mobility", Count: 12, Icon: "compass"},
				{ID: "recovery", Name: "Recovery", Count: 8, Icon: "shield"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "fp1", Title: "Metabolic Strength: 4-Week Kettlebell Progression", Excerpt: "Build explosive power and core stability with 3 focused sessions per week.", Category: "Strength & HIIT", Date: "2026-12-16", Author: "Coach Devon", ReadTime: "4 min read"},
				{ID: "fp2", Title: "Contrast Therapy: Sauna + Cold Plunge Timing Guide", Excerpt: "Evidence-backed protocols for faster post-training recovery and better sleep.", Category: "Recovery", Date: "2026-12-12", Author: "Coach Priya", ReadTime: "3 min read"},
			},
		}, true

	case "events-tickets":
		return PreviewData{
			SiteName:       "Horizon Summit '26",
			SiteURL:        "offline://sample-events",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "keynotes", Name: "Keynotes", Count: 10, Icon: "star"},
				{ID: "workshops", Name: "Workshops", Count: 14, Icon: "layers"},
				{ID: "networking", Name: "Networking", Count: 8, Icon: "users"},
				{ID: "expo", Name: "Expo Hall", Count: 24, Icon: "compass"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "ep1", Title: "Opening Keynote Preview: Local-First Software Craft", Excerpt: "Lena Morales shares how fast native workflows are reshaping modern teams.", Category: "Keynotes", Date: "2026-12-16", Author: "Summit Editorial", ReadTime: "3 min read"},
				{ID: "ep2", Title: "Pier 27 Venue Map, Transit & Check-In Checklist", Excerpt: "Everything attendees need for smooth badge pickup and evening terrace mixers.", Category: "Networking", Date: "2026-12-12", Author: "Events Desk", ReadTime: "2 min read"},
			},
		}, true

	case "travel-hotel-guide":
		return PreviewData{
			SiteName:       "Casa Azure Coastal",
			SiteURL:        "offline://sample-travel",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "suites", Name: "Sea Suites", Count: 14, Icon: "home"},
				{ID: "dining", Name: "Dining", Count: 9, Icon: "coffee"},
				{ID: "charters", Name: "Boat Charters", Count: 6, Icon: "compass"},
				{ID: "wellness", Name: "Thermal Spa", Count: 8, Icon: "sparkles"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "tp1", Title: "Secret Coves by Wooden Riva: Half-Day Coast Itinerary", Excerpt: "Swim quiet turquoise grottos and stop for cliffside lemon pasta along the bay.", Category: "Boat Charters", Date: "2026-12-15", Author: "Concierge Desk", ReadTime: "4 min read"},
				{ID: "tp2", Title: "Golden Hour on the Travertine Terrace", Excerpt: "Seasonal coastal tasting menu paired with family-run hillside vineyards.", Category: "Dining", Date: "2026-12-10", Author: "Chef Matteo", ReadTime: "3 min read"},
			},
		}, true

	case "community-club":
		return PreviewData{
			SiteName:       "Oak Commons Club",
			SiteURL:        "offline://sample-community",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "trending", Name: "Trending", Count: 34, Icon: "sparkles"},
				{ID: "founders", Name: "Founders", Count: 28, Icon: "briefcase"},
				{ID: "design", Name: "Design", Count: 21, Icon: "layers"},
				{ID: "meetups", Name: "Meetups", Count: 15, Icon: "calendar"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "cp1", Title: "Weekly Ship Thread: Show What You Built This Week", Excerpt: "42 members shared new launches, prototypes, and candid feedback notes.", Category: "Trending", Date: "2026-12-16", Author: "Maya Lin", ReadTime: "3 min read"},
				{ID: "cp2", Title: "Recap: Thursday Evening Builders Mixer at Oak Lounge", Excerpt: "Photos, lightning talk takeaways, and warm intros from 140 attendees.", Category: "Meetups", Date: "2026-12-13", Author: "Omar Farooq", ReadTime: "4 min read"},
			},
		}, true

	case "nonprofit-charity":
		return PreviewData{
			SiteName:       "Harvest Hands Collective",
			SiteURL:        "offline://sample-nonprofit",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "food", Name: "Food Security", Count: 16, Icon: "heart"},
				{ID: "gardens", Name: "Youth Gardens", Count: 12, Icon: "leaf"},
				{ID: "volunteer", Name: "Volunteers", Count: 24, Icon: "users"},
				{ID: "reports", Name: "Impact Reports", Count: 8, Icon: "shield"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "npp1", Title: "48,000 Fresh Meals Delivered Across 12 Neighborhoods", Excerpt: "How local growers and 620 volunteers doubled weekly family harvest boxes.", Category: "Impact Reports", Date: "2026-12-15", Author: "Harvest Team", ReadTime: "4 min read"},
				{ID: "npp2", Title: "Inside Our New Eastside School Teaching Garden", Excerpt: "Third-graders planted heirloom tomatoes, basil, and pollinators this spring.", Category: "Youth Gardens", Date: "2026-12-10", Author: "Elena Cruz", ReadTime: "3 min read"},
			},
		}, true

	case "auto-motors":
		return PreviewData{
			SiteName:       "Apex Motors Showroom",
			SiteURL:        "offline://sample-auto",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "ev", Name: "Electric", Count: 18, Icon: "zap"},
				{ID: "suv", Name: "SUVs", Count: 24, Icon: "compass"},
				{ID: "sedan", Name: "Sedans", Count: 15, Icon: "layers"},
				{ID: "luxury", Name: "Luxury", Count: 11, Icon: "star"},
			},
			Products: []ProductItem{
				{ID: "au1", Name: "2026 Apex GT-E Dual Motor", Price: "$64,900", RegularPrice: "$68,500", Category: "Electric", Badge: "EV · 410 mi", Rating: 4.9, InStock: true, Gallery: []string{"auto", "autoInterior"}, ShortDesc: "0-60 in 3.1s, panoramic glass canopy & 160-point certified."},
				{ID: "au2", Name: "2026 Vanguard Touring AWD", Price: "$52,400", Category: "SUVs", Badge: "Certified", Rating: 4.9, InStock: true, Gallery: []string{"autoSuv", "autoInterior"}, ShortDesc: "Adaptive air suspension, 7-seat cabin & towing package."},
				{ID: "au3", Name: "2025 Solis Sport Sedan", Price: "$43,800", RegularPrice: "$46,200", Category: "Sedans", Badge: "Low Miles", Rating: 4.8, InStock: true, Gallery: []string{"autoInterior", "auto"}, ShortDesc: "8,200 miles, leather interior & 5-year powertrain warranty."},
				{ID: "au4", Name: "Weekend GT-E Rental Pass", Price: "$149.00", Category: "Luxury", Badge: "Per Day", Rating: 5.0, InStock: true, Gallery: []string{"autoSuv", "auto"}, ShortDesc: "250 miles/day included with doorstep concierge delivery."},
			},
			Posts: []PostItem{
				{ID: "aup1", Title: "EV Ownership Guide: Home Charging & Winter Range", Excerpt: "Real-world range benchmarks and Level-2 charger setup tips from our techs.", Category: "Electric", Date: "2026-12-14", Author: "Apex Garage", ReadTime: "4 min read"},
			},
		}, true

	case "agency-portfolio":
		return PreviewData{
			SiteName:       "Kova Digital Studio",
			SiteURL:        "offline://sample-agency",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "fintech", Name: "Fintech", Count: 14, Icon: "briefcase"},
				{ID: "saas", Name: "SaaS", Count: 19, Icon: "layers"},
				{ID: "mobile", Name: "Mobile Apps", Count: 16, Icon: "smartphone"},
				{ID: "systems", Name: "Design Systems", Count: 11, Icon: "compass"},
			},
			Products: []ProductItem{},
			Posts: []PostItem{
				{ID: "agp1", Title: "Case Study: Redesigning NordBank Mobile Core (+48% Activation)", Excerpt: "How a 6-week principal sprint cut onboarding friction in half and lifted retention.", Category: "Fintech", Date: "2026-12-16", Author: "Soren Lindqvist", ReadTime: "5 min read"},
				{ID: "agp2", Title: "Engineering Zero-Bloat Design Systems for Native Apps", Excerpt: "Semantic tokens, contrast verification, and sub-second screen transitions.", Category: "Design Systems", Date: "2026-12-11", Author: "Riya Kapoor", ReadTime: "4 min read"},
			},
		}, true

	case "electronics-megastore":
		return PreviewData{
			SiteName:       "VoltMart Electronics",
			SiteURL:        "offline://sample-electronics",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "audio", Name: "Audio", Count: 42, Icon: "headphones"},
				{ID: "watches", Name: "Wearables", Count: 28, Icon: "watch"},
				{ID: "keyboards", Name: "Workstations", Count: 36, Icon: "monitor"},
				{ID: "accessories", Name: "Accessories", Count: 64, Icon: "zap"},
			},
			Products: []ProductItem{
				{
					ID: "p2", Name: "Studio ANC Over-Ear Pro", Price: "$249.00", RegularPrice: "$319.00", Category: "Audio", Badge: "Save $70", Rating: 4.9, RatingCount: 112, InStock: true, StockStatus: "instock", StockQuantity: 6, SKU: "VM-ANC-249",
					Gallery:          []string{"headphones", "heroDesk", "commerceHero"},
					ShortDesc:        "Adaptive noise cancelling, 42-hour battery & lossless USB-C audio.",
					Description:      "Reference-grade wireless headphones with hybrid adaptive ANC, transparent ambient mode, and direct USB-C lossless DAC playback.\n• 40 mm custom titanium-diaphragm drivers\n• 42-hour battery life + 10-min quick charge\n• Foldable aluminum yoke with travel hard case",
					Specs:            []ProductSpec{{Label: "Weight", Value: "0.26 kg"}, {Label: "Battery", Value: "42 hours (ANC on)"}, {Label: "Connectivity", Value: "Bluetooth 5.4 + USB-C"}, {Label: "Warranty", Value: "2 Years"}},
					Attributes:       []ProductAttributeItem{{Name: "Color", Slug: "pa_color", Options: []string{"Graphite", "Silver", "Navy"}}},
					Reviews: []ProductReviewItem{
						{Reviewer: "Devon Reyes", Rating: 5, Date: "Dec 16, 2026", Verified: true, Text: "Noise cancellation blocks out cabin hum effortlessly and USB-C audio is crystal clear."},
						{Reviewer: "Sonia Patel", Rating: 5, Date: "Dec 06, 2026", Verified: true, Text: "Comfortable clamping force even with glasses on."},
					},
				},
				{ID: "p6", Name: "Titanium GPS Watch Ultra", Price: "$299.00", RegularPrice: "$349.00", Category: "Wearables", Badge: "Flagship", Rating: 4.9, RatingCount: 89, InStock: true, StockStatus: "instock", StockQuantity: 4, SKU: "VM-WT-299", Gallery: []string{"smartwatch", "commerceHero"}, ShortDesc: "Sapphire display, dual-band GPS & 10-day battery life.", Specs: []ProductSpec{{Label: "Case", Value: "45mm Grade-5 Titanium"}, {Label: "Battery", Value: "10 Days"}}, Attributes: []ProductAttributeItem{{Name: "Finish", Slug: "pa_color", Options: []string{"Titanium", "Black"}}}},
				{ID: "p1", Name: "CNC 75% Mechanical Keyboard", Price: "$159.00", RegularPrice: "$189.00", Category: "Workstations", Badge: "Hot-Swap", Rating: 4.9, RatingCount: 74, InStock: true, StockStatus: "instock", StockQuantity: 11, SKU: "VM-KB-159", Gallery: []string{"keyboard", "heroDesk"}, ShortDesc: "Gasket-mounted aluminum chassis with wireless tri-mode connectivity.", Specs: []ProductSpec{{Label: "Weight", Value: "1.18 kg"}, {Label: "Mount", Value: "Poron Gasket"}}, Attributes: []ProductAttributeItem{{Name: "Color", Slug: "pa_color", Options: []string{"Charcoal", "Silver"}}}},
				{ID: "p4", Name: "Weatherproof Tech Sling 6L", Price: "$79.00", RegularPrice: "$98.00", Category: "Accessories", Badge: "Bestseller", Rating: 4.8, RatingCount: 61, InStock: true, StockStatus: "instock", SKU: "VM-SL-079", Gallery: []string{"sling", "commerceHero"}, ShortDesc: "Padded tablet & charger organizer with magnetic Fidlock buckle.", Specs: []ProductSpec{{Label: "Capacity", Value: "6L"}, {Label: "Weight", Value: "0.39 kg"}}},
				{ID: "p7", Name: "Thunderbolt 4 12-in-1 Studio Dock", Price: "$189.00", RegularPrice: "$229.00", Category: "Workstations", Badge: "96W PD", Rating: 4.9, RatingCount: 53, InStock: true, StockStatus: "instock", StockQuantity: 15, SKU: "VM-DK-189", Gallery: []string{"heroDesk", "keyboard"}, ShortDesc: "Dual 4K 60Hz display output, 2.5GbE Ethernet & UHS-II SD reader.", Specs: []ProductSpec{{Label: "Power Delivery", Value: "96W Host Charging"}, {Label: "Ports", Value: "12 High-Speed Ports"}}},
				{ID: "p8", Name: "UltraSharp 27\" 4K USB-C Monitor", Price: "$449.00", RegularPrice: "$529.00", Category: "Workstations", Badge: "Save $80", Rating: 4.9, RatingCount: 67, InStock: true, StockStatus: "instock", StockQuantity: 5, SKU: "VM-MN-449", Gallery: []string{"commerceHero", "heroDesk"}, ShortDesc: "Factory-calibrated 99% DCI-P3 IPS panel with single-cable power.", Specs: []ProductSpec{{Label: "Resolution", Value: "3840 × 2160 (4K)"}, {Label: "Color", Value: "99% DCI-P3"}}},
				{ID: "e7", Name: "Compact 140W GaN USB-C Charger", Price: "$69.00", RegularPrice: "$89.00", Category: "Accessories", Badge: "Fast Charge", Rating: 4.8, RatingCount: 92, InStock: true, StockStatus: "instock", StockQuantity: 24, SKU: "VM-GN-069", Gallery: []string{"heroDesk", "sling"}, ShortDesc: "3-port PD 3.1 desktop brick powering laptops, tablets & earbuds simultaneously.", Specs: []ProductSpec{{Label: "Output", Value: "140W Max (3 Ports)"}, {Label: "Weight", Value: "0.24 kg"}}},
				{ID: "e8", Name: "Studio Monitor Compact Speaker Pair", Price: "$219.00", RegularPrice: "$259.00", Category: "Audio", Badge: "Top Rated", Rating: 4.9, RatingCount: 41, InStock: true, StockStatus: "instock", StockQuantity: 8, SKU: "VM-SP-219", Gallery: []string{"headphones", "heroDesk"}, ShortDesc: "Near-field woven-kevlar desktop monitors with optical & Bluetooth input.", Specs: []ProductSpec{{Label: "Power", Value: "60W Class-D RMS"}, {Label: "Inputs", Value: "USB-C, Optical, BT 5.3"}}},
			},
			Posts: []PostItem{
				{ID: "elp1", Title: "2026 ANC Headphones Lab Test: Comfort, Mic & Battery", Excerpt: "Side-by-side acoustic measurements across our top 5 wireless studio models.", Category: "Audio", Date: "2026-12-16", Author: "VoltMart Lab", ReadTime: "4 min read"},
				{ID: "elp2", Title: "Building a Minimal Dual-Monitor USB-C Desk Setup", Excerpt: "Single-cable power delivery, mechanical switches, and clean cable routing.", Category: "Workstations", Date: "2026-12-12", Author: "Alex Chen", ReadTime: "3 min read"},
			},
		}, true

	case "local-services-marketplace":
		return PreviewData{
			SiteName:       "HandyHub Local Pros",
			SiteURL:        "offline://sample-local-services",
			Live:           false,
			SourceLabel:    "Sample Preview",
			CurrencySymbol: "$",
			Categories: []CategoryItem{
				{ID: "cleaning", Name: "Cleaning", Count: 32, Icon: "sparkles"},
				{ID: "plumbing", Name: "Plumbing", Count: 19, Icon: "wrench"},
				{ID: "electrical", Name: "Electrical", Count: 24, Icon: "zap"},
				{ID: "hvac", Name: "AC & HVAC", Count: 15, Icon: "home"},
			},
			Products: []ProductItem{
				{ID: "ls1", Name: "3-Hr Deep Home Cleaning", Price: "$89.00", RegularPrice: "$115.00", Category: "Cleaning", Badge: "Most Booked", Rating: 4.9, InStock: true, Gallery: []string{"serviceCleaning"}, ShortDesc: "2-person vetted crew, eco supplies & kitchen/bath detail checklist."},
				{ID: "ls2", Name: "Licensed Electrician Visit", Price: "$75.00", Category: "Electrical", Badge: "Same Day", Rating: 4.9, InStock: true, Gallery: []string{"serviceTechnician"}, ShortDesc: "Smart switches, ceiling fans, outlet diagnostics & safety test."},
				{ID: "ls3", Name: "21-Point AC & HVAC Tune-Up", Price: "$95.00", RegularPrice: "$120.00", Category: "AC & HVAC", Badge: "Seasonal", Rating: 4.8, InStock: true, Gallery: []string{"serviceTechnician"}, ShortDesc: "Coil flush, refrigerant pressure check & new pleated filter."},
				{ID: "ls4", Name: "Emergency Leak & Drain Fix", Price: "$85.00", Category: "Plumbing", Badge: "2-Hr Arrival", Rating: 4.9, InStock: true, Gallery: []string{"clinic"}, ShortDesc: "Upfront flat diagnostic with 90-day workmanship guarantee."},
			},
			Posts: []PostItem{
				{ID: "lsp1", Title: "Seasonal Home Checklist: 5 Quick Preventive Fixes", Excerpt: "Save on utility bills with filter swaps, caulk seals, and smart thermostat calibration.", Category: "AC & HVAC", Date: "2026-12-15", Author: "HandyHub Pros", ReadTime: "3 min read"},
				{ID: "lsp2", Title: "What to Expect During Your First Deep Home Reset", Excerpt: "Our 42-point room checklist and eco-safe products explained.", Category: "Cleaning", Date: "2026-12-10", Author: "Nadia Okafor", ReadTime: "3 min read"},
			},
		}, true
	}
	return PreviewData{}, false
}
