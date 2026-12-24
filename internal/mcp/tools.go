package mcp

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func objSchema(props map[string]any, required ...string) map[string]any {
	s := map[string]any{
		"type":       "object",
		"properties": props,
	}
	if len(required) > 0 {
		s["required"] = required
	}
	return s
}

func strProp(desc string) map[string]any {
	return map[string]any{"type": "string", "description": desc}
}
func boolProp(desc string) map[string]any {
	return map[string]any{"type": "boolean", "description": desc}
}
func intProp(desc string) map[string]any {
	return map[string]any{"type": "integer", "description": desc}
}

// AllTools returns the complete 42-tool typed MCP catalog exposed by SleekLocal Press2App.
func AllTools() []ToolDef {
	return []ToolDef{
		{Name: "project_status", Description: "Free preflight tool returning full workspace health, active apps, connected WordPress/Bridge status, Expo SDK 58 version, compliance summary, AI Lock state, and live preview status in one call.", InputSchema: objSchema(map[string]any{})},
		{Name: "catalog_list", Description: "Inspect all 20 built-in starter kits, 45 visual block types, and 18 curated section presets in one call.", InputSchema: objSchema(map[string]any{})},
		{Name: "app_list", Description: "List all mobile app projects in SleekLocal Press2App.", InputSchema: objSchema(map[string]any{})},
		{Name: "app_get", Description: "Get full app.json schema and screens for a project slug.", InputSchema: objSchema(map[string]any{"slug": strProp("App slug")}, "slug")},
		{Name: "app_create", Description: "Create a new mobile app project from one of the 20 curated offline starter kits (or a saved custom kit via custom:<slug>).", InputSchema: objSchema(map[string]any{
			"slug":        strProp("Lowercase app slug"),
			"name":        strProp("Display name"),
			"starter_kit": strProp("blank-canvas | modern-shop | boutique-fashion | grocery-quick-add | news-magazine | business-services | restaurant-cafe | courses-lms | directory-listings | podcast-audio | salon-spa-booking | fitness-gym-club | events-tickets | travel-hotel-guide | community-club | nonprofit-charity | auto-motors | agency-portfolio | electronics-megastore | local-services-marketplace | custom:<template-slug>"),
			"source_mode": strProp("sample | press_local | wp_live"),
			"wp_url":      strProp("Optional WordPress URL (never include ck_/cs_ secrets)"),
		}, "name")},
		{Name: "wp_diagnose", Description: "Run the 1-Click Connection Doctor against a WordPress/WooCommerce URL.", InputSchema: objSchema(map[string]any{"url": strProp("WordPress site URL")}, "url")},
		{Name: "wp_discover_apis", Description: "Scan /wp-json/ into a Site Capability Map of plugins and routes.", InputSchema: objSchema(map[string]any{"url": strProp("WordPress site URL")}, "url")},
		{Name: "wp_fetch_preview", Description: "Fetch live public products, categories, and posts via Store API and WP REST.", InputSchema: objSchema(map[string]any{"url": strProp("WordPress site URL")}, "url")},
		{Name: "wp_legal_discover", Description: "Auto-detect live WordPress Privacy Policy, Terms, Refund, Shipping, Accessibility, and Imprint pages via /wp-json/wp/v2/pages.", InputSchema: objSchema(map[string]any{"url": strProp("WordPress site URL")}, "url")},
		{Name: "local_press_sites", Description: "Auto-detect local SleekLocal Press WordPress sites and live running status (read-only).", InputSchema: objSchema(map[string]any{})},
		{Name: "press_dual_status", Description: "Inspect Dual-Side Local AI Loop status: detects sibling SleekLocal Press installation, active local .test sites, MIT Bridge plugin state, and paired Press2App apps.", InputSchema: objSchema(map[string]any{})},
		{Name: "screen_list", Description: "List all screens in an app project.", InputSchema: objSchema(map[string]any{"slug": strProp("App slug")}, "slug")},
		{Name: "screen_add", Description: "Add a new screen to an unlocked app project (blocks reserved Expo Router names like _layout or +not-found).", InputSchema: objSchema(map[string]any{
			"slug":  strProp("App slug"),
			"id":    strProp("Screen ID (e.g. offers)"),
			"title": strProp("Screen title"),
			"kind":  strProp("tab | detail"),
		}, "slug", "title")},
		{Name: "block_add", Description: "Add any of the 45 visual blocks to an unlocked screen (auto-snapshots before edit). Supports optional props (including header_style, header logo_display/logo_url, hero_style, product_grid show_filter_sheet, product_detail show_size_guide/size_guide_slug, loyalty_card points_source, props.style, and props.spacing).", InputSchema: objSchema(map[string]any{
			"slug":      strProp("App slug"),
			"screen_id": strProp("Target screen ID"),
			"type":      strProp("One of 45 block types (header, hero_slider, quick_action_grid, listing_cards, bento_grid, category_strip, category_grid, product_grid, product_carousel, tabbed_feed, flash_sale_countdown, menu_list, pricing_tiers, loyalty_card, order_status_card, announcement_bar, stories_bar, promo_banner_grid, image_gallery, before_after, newsletter_card, brand_strip, stats_counter, reviews_carousel, video_spotlight, search_bar, cta_banner, posts_feed, feature_cards, booking_slots, team_grid, schedule_timeline, contact_form, faq_accordion, location_hours, trust_strip, legal_links, spacer_divider, web_embed, etc.)"),
			"title":     strProp("Block heading"),
			"position":  intProp("Optional 0-based index"),
			"props":     map[string]any{"type": "object", "description": "Optional block content (e.g. header: header_style standard|search|editorial, logo_display text|logo_text|logo_only, logo_url local-asset:|https://; hero_slider: hero_style card|full_bleed|split_promo; category_grid: columns 2|3, card_style photo_overlay|clean_tile, show_count, show_subcategories; image_gallery: layout grid_2|grid_3|strip, aspect square|portrait|wide, items[]; menu_list: show_photos, button_action quick_add|book, items[]; newsletter_card: incentive, button_label, card_style soft_tint|brand_gradient; order_status_card: show_on_home, label, preview_state processing|shipped|hidden; before_after: before_photo, after_photo, before_label, after_label, caption; product_grid/posts_feed: pagination_style infinite|load_more|numbered, per_page 4-40, show_filter_sheet bool; product_detail: show_size_guide bool, size_guide_slug; listing_cards: cpt_slug, limit, layout stack|compact; loyalty_card: sync_orders bool, points_source custom|orders|woo_points), props.style (bg_color, text_color, font_preset, font_size, text_align, radius, card_style), and props.spacing (preset, full_bleed, mt, mb, py, px)"},
		}, "slug", "screen_id", "type")},
		{Name: "block_update", Description: "Update a block's title, data binding, style preset, accent, visibility, tap action, or props (including header logo_display/logo_url, product_grid show_filter_sheet, product_detail show_size_guide/size_guide_slug, loyalty_card points_source, props.style, and props.spacing).", InputSchema: objSchema(map[string]any{
			"slug":         strProp("App slug"),
			"screen_id":    strProp("Screen ID"),
			"block_id":     strProp("Block ID"),
			"title":        strProp("New title"),
			"data_binding": strProp("Data binding (e.g. custom, woo:all, woo:featured, woo:on_sale, woo:newest, woo:orders, woo:categories, wp:latest_posts, wp:categories, wp:cpt)"),
			"style_preset": strProp("minimal | editorial | compact | elevated"),
			"accent":       strProp("Hex color (#RRGGBB)"),
			"visible":      boolProp("Show or hide block"),
			"action":       map[string]any{"type": "object", "description": "Optional tap action {type, target}"},
			"props":        map[string]any{"type": "object", "description": "Optional block props (including header logo_display/logo_url, product_grid/posts_feed pagination_style infinite|load_more|numbered & per_page & show_filter_sheet, product_detail show_size_guide & size_guide_slug, category_grid columns/card_style/show_count/show_subcategories, image_gallery layout/aspect/items, menu_list show_photos/button_action/items, newsletter_card incentive/button_label/card_style, order_status_card show_on_home/label/preview_state, before_after before_photo/after_photo/before_label/after_label/caption, listing_cards cpt_slug/limit/layout, loyalty_card sync_orders & points_source custom|orders|woo_points), props.style (bg_color, text_color, font_preset, font_size, text_align, radius, card_style), and props.spacing"},
		}, "slug", "screen_id", "block_id")},
		{Name: "block_reorder", Description: "Reorder blocks on an unlocked screen.", InputSchema: objSchema(map[string]any{
			"slug":      strProp("App slug"),
			"screen_id": strProp("Screen ID"),
			"block_ids": map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		}, "slug", "screen_id", "block_ids")},
		{Name: "block_delete", Description: "Delete a block from an unlocked screen (auto-snapshots first).", InputSchema: objSchema(map[string]any{
			"slug":      strProp("App slug"),
			"screen_id": strProp("Screen ID"),
			"block_id":  strProp("Block ID"),
		}, "slug", "screen_id", "block_id")},
		{Name: "preset_apply", Description: "Insert one of the 18 curated multi-block section presets onto an unlocked screen (auto-snapshots first). Call catalog_list to see valid preset IDs.", InputSchema: objSchema(map[string]any{
			"slug":      strProp("App slug"),
			"screen_id": strProp("Target screen ID (defaults to home)"),
			"preset_id": strProp("Section preset ID (e.g. flash-sale-product-row, categories-showcase, lookbook-gallery, menu-booking-pack, testimonials-strip, lead-newsletter-card)"),
		}, "slug", "preset_id")},
		{Name: "theme_update", Description: "Update brand colors (solid or gradient), surface mood, spacing density, theme mode, typography, corner radius, bottom tab navigation style/surface/labels, or slide-out drawer layout.", InputSchema: objSchema(map[string]any{
			"slug":                   strProp("App slug"),
			"primary_hex":            strProp("Primary hex color (e.g. #0284C7)"),
			"dark_hex":               strProp("Dark-mode accent hex color (e.g. #38BDF8)"),
			"mode":                   strProp("light | dark | system"),
			"font_preset":            strProp("Inter Clean | Editorial Serif | Geometric Sans"),
			"radius":                 strProp("sharp | soft | pill"),
			"color_style":            strProp("solid | gradient"),
			"gradient_end_hex":       strProp("Second gradient hex color (#RRGGBB) when color_style=gradient"),
			"gradient_angle":         intProp("Gradient angle in degrees (90, 135, or 180)"),
			"surface_mood":           strProp("clean | tinted | warm_paper | midnight"),
			"density":                strProp("compact | balanced | airy"),
			"navigation_mode":        strProp("tabs | tabs_drawer | drawer_only"),
			"tab_bar_style":          strProp("standard | floating_pill | active_pill | top_line | dot | center_action"),
			"tab_bar_surface":        strProp("auto | dark | brand"),
			"tab_bar_labels":         strProp("always | active_only | icons_only"),
			"drawer_enabled":         boolProp("Enable or disable slide-out navigation drawer"),
			"drawer_header_style":    strProp("brand | profile"),
			"drawer_logo_display":    strProp("logo_text | logo_only | text_only"),
			"drawer_logo_url":        strProp("Optional drawer logo URL (local-asset:... or https://...; empty string inherits header logo or app icon)"),
			"drawer_side":            strProp("left | right"),
			"drawer_style":           strProp("slide_over | floating_card | scale_reveal"),
			"drawer_show_categories": boolProp("Show live WordPress/WooCommerce categories section inside the drawer"),
		}, "slug")},
		{Name: "tabs_update", Description: "Update the app's bottom navigation tabs (up to 5 tabs: screen tabs or open_drawer / open_url action tabs; auto-snapshots first).", InputSchema: objSchema(map[string]any{
			"slug": strProp("App slug"),
			"bottom_tabs": map[string]any{
				"type":        "array",
				"description": "Array of 1-5 tabs: {screen_id, label, icon, action_type?: ''|'open_drawer'|'open_url', action_target?: string}",
				"items":       map[string]any{"type": "object"},
			},
		}, "slug", "bottom_tabs")},
		{Name: "system_screens_update", Description: "Update built-in System Screens (splash, welcome, auth, empty_states, offline, not_found) and Global Legal & Policy pages (privacy, terms, refunds, shipping, accessibility, imprint) via partial JSON merge (auto-snapshots first).", InputSchema: objSchema(map[string]any{
			"slug":           strProp("App slug"),
			"system_screens": map[string]any{"type": "object", "description": "Partial SystemScreensConfig JSON to merge (e.g. {splash:{...}, welcome:{...}, legal:{privacy:{mode:'wp_sync', wp_slug:'privacy-policy', public_url:'https://...'}}})"},
		}, "slug", "system_screens")},
		{Name: "template_list", Description: "List all saved reusable custom starter kits (My Kits).", InputSchema: objSchema(map[string]any{})},
		{Name: "template_save", Description: "Save an app project as a scrubbed reusable custom starter kit (strips private URLs, secrets, and local-asset refs).", InputSchema: objSchema(map[string]any{
			"app_slug":       strProp("Source app slug"),
			"name":           strProp("Custom kit name"),
			"description":    strProp("Short description"),
			"category":       strProp("Commerce | Services & Booking | Publishing & Media | Community & Lifestyle"),
			"overwrite_slug": strProp("Optional existing kit slug to update in place"),
		}, "app_slug", "name")},
		{Name: "template_export", Description: "Export a saved custom starter kit to a shareable .p2akit.json file (defaults to <HOME>\\exports\\kits\\<slug>.p2akit.json).", InputSchema: objSchema(map[string]any{
			"slug":        strProp("Custom kit slug"),
			"output_path": strProp("Optional output path ending in .p2akit.json"),
		}, "slug")},
		{Name: "media_list", Description: "List uploaded local-asset:<file> project images stored in an app.", InputSchema: objSchema(map[string]any{"slug": strProp("App slug")}, "slug")},
		{Name: "snapshot_list", Description: "List saved snapshots for an app.", InputSchema: objSchema(map[string]any{"slug": strProp("App slug")}, "slug")},
		{Name: "snapshot_create", Description: "Create a manual restorable snapshot of an app.", InputSchema: objSchema(map[string]any{
			"slug":  strProp("App slug"),
			"label": strProp("Snapshot label"),
		}, "slug")},
		{Name: "snapshot_restore", Description: "Restore an unlocked app to a previous snapshot.", InputSchema: objSchema(map[string]any{
			"slug":        strProp("App slug"),
			"snapshot_id": strProp("Snapshot ID"),
		}, "slug", "snapshot_id")},
		{Name: "app_lock", Description: "Inspect or enable AI Lock on an app project (omit locked to inspect; unlocking requires user action in UI/CLI).", InputSchema: objSchema(map[string]any{
			"slug":   strProp("App slug"),
			"locked": boolProp("Optional: omit to inspect lock status, or set true to lock the app"),
		}, "slug")},
		{Name: "app_screenshot", Description: "Capture a real PNG screenshot of an app screen for visual AI verification and return { path, width, height, size_bytes }.", InputSchema: objSchema(map[string]any{
			"slug":      strProp("App slug"),
			"screen_id": strProp("Optional screen ID (defaults to first screen / home)"),
			"theme":     strProp("Optional theme: light | dark"),
		}, "slug")},
		{Name: "app_logs", Description: "Return the last N lines of secret-redacted preview, daemon, or export logs for an app.", InputSchema: objSchema(map[string]any{
			"slug":   strProp("App slug"),
			"lines":  intProp("Optional max lines to return (default 40)"),
			"source": strProp("preview | audit | all"),
		}, "slug")},
		{Name: "preview_start", Description: "Start the on-demand Expo Go LAN QR preview session for an app inside a Windows Job Object.", InputSchema: objSchema(map[string]any{
			"slug":        strProp("App slug"),
			"clean_cache": boolProp("Optional: clear Metro/.expo cache without deleting node_modules"),
		}, "slug")},
		{Name: "preview_stop", Description: "Stop the active Expo Go preview session and terminate all child Node/Metro processes (returns to 0 MB Node RAM).", InputSchema: objSchema(map[string]any{})},
		{Name: "preview_status", Description: "Check live Expo Go LAN QR preview status, phase, exp:// URL, port, and recent redacted log lines.", InputSchema: objSchema(map[string]any{})},
		{Name: "export_expo", Description: "Export optimized React Native + Expo SDK 58 TypeScript project (Android R8/ProGuard shrinking, referenced-only studio photos, Live Layout Sync, 6 Legal routes, AGENTS.md + 4 skills, .well-known, store-ready icons, optional CI/EAS).", InputSchema: objSchema(map[string]any{
			"slug":        strProp("App slug"),
			"output_dir":  strProp("Optional target folder"),
			"include_ci":  boolProp("Include .github/workflows/build-mobile.yml"),
			"include_eas": boolProp("Include eas.json"),
		}, "slug")},
		{Name: "bridge_generate", Description: "Generate the free MIT sleeklocal-press2app-bridge.zip plugin (or install 1-click into a local SleekLocal Press site via press_slug).", InputSchema: objSchema(map[string]any{
			"output_path": strProp("Optional target file or folder path for sleeklocal-press2app-bridge.zip"),
			"press_slug":  strProp("Optional local SleekLocal Press site slug for 1-click local install"),
		})},
		{Name: "app_compliance_check", Description: "Audit an app (and optional exported directory) against all 22 2026 Apple App Store, Google Play, Global Legal/Privacy (GDPR/CCPA/DPDP/ATT/Age Gate), and Native Craft rules.", InputSchema: objSchema(map[string]any{
			"slug":       strProp("App slug"),
			"export_dir": strProp("Optional exported Expo directory to verify on disk"),
		}, "slug")},
		{Name: "secret_status", Description: "Check which optional BYOK AI providers are configured (strictly masked, never returns keys).", InputSchema: objSchema(map[string]any{})},
		{Name: "android_toolchain_status", Description: "Check offline local Android CLI toolchain readiness (JDK 17+, Android SDK API 37 + NDK r28 / portable <HOME>\\runtimes\\android-sdk, Node.js) with plain-English install hints.", InputSchema: objSchema(map[string]any{})},
		{Name: "android_build_status", Description: "Inspect live throttled offline local Android build status, phase, redacted Gradle logs, and output .apk/.aab artifact details.", InputSchema: objSchema(map[string]any{})},
		{Name: "cloud_account_status", Description: "Check whether the user is signed in to Expo Free Cloud Build (15 Android + 15 iOS builds/month, never exposes tokens).", InputSchema: objSchema(map[string]any{})},
		{Name: "cloud_build_status", Description: "Inspect current Expo Free Cloud Build phase, build dashboard URL, artifact download URL, and redacted logs.", InputSchema: objSchema(map[string]any{})},
	}
}

func (s *Server) dispatchTool(ctx context.Context, name string, rawArgs json.RawMessage) (any, error) {
	if len(rawArgs) == 0 {
		rawArgs = json.RawMessage("{}")
	}
	var out any

	switch name {
	case "project_status":
		return s.call(ctx, ipc.OpProjectStatus, nil)
	case "catalog_list":
		return s.call(ctx, ipc.OpStarterList, nil)
	case "app_list":
		return s.call(ctx, ipc.OpAppList, nil)
	case "app_get":
		var p ipc.AppSlugParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpAppGet, p)
	case "app_create":
		var p ipc.AppCreateParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpAppCreate, p)
	case "wp_diagnose":
		var p ipc.WPURLParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpWPDiagnose, p)
	case "wp_discover_apis":
		var p ipc.WPURLParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpWPDiscoverAPIs, p)
	case "wp_fetch_preview":
		var p ipc.WPURLParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpWPFetchPreview, p)
	case "wp_legal_discover":
		var p ipc.WPURLParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpWPLegalDiscover, p)
	case "local_press_sites":
		return s.call(ctx, ipc.OpLocalPressSites, nil)
	case "press_dual_status":
		return s.call(ctx, ipc.OpPressDualStatus, nil)
	case "screen_list":
		var p ipc.AppSlugParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpScreenList, p)
	case "screen_add":
		var p ipc.ScreenAddParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpScreenAdd, p)
	case "block_add":
		var p ipc.BlockAddParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpBlockAdd, p)
	case "block_update":
		var p ipc.BlockUpdateParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpBlockUpdate, p)
	case "block_reorder":
		var p ipc.BlockReorderParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpBlockReorder, p)
	case "block_delete":
		var p ipc.BlockDeleteParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpBlockDelete, p)
	case "preset_apply":
		var p ipc.PresetApplyParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpPresetApply, p)
	case "theme_update":
		var p ipc.ThemeUpdateParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpThemeUpdate, p)
	case "tabs_update":
		var p ipc.TabsUpdateParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpTabsUpdate, p)
	case "system_screens_update":
		var p ipc.SystemScreensUpdateParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpSystemScreensUpdate, p)
	case "template_list":
		return s.call(ctx, ipc.OpTemplateList, nil)
	case "template_save":
		var p ipc.TemplateSaveParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpTemplateSave, p)
	case "template_export":
		var p ipc.TemplateExportFileParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpTemplateExportFile, p)
	case "media_list":
		var p ipc.AppSlugParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpAppMediaList, p)
	case "snapshot_list":
		var p ipc.AppSlugParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpSnapshotList, p)
	case "snapshot_create":
		var p ipc.SnapshotCreateParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpSnapshotCreate, p)
	case "snapshot_restore":
		var p ipc.SnapshotRestoreParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpSnapshotRestore, p)
	case "app_lock":
		var p struct {
			Slug   string `json:"slug"`
			Locked *bool  `json:"locked"`
		}
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		if p.Locked == nil {
			res, err := s.call(ctx, ipc.OpAppGet, ipc.AppSlugParams{Slug: p.Slug})
			if err != nil {
				return nil, err
			}
			locked := false
			if m, ok := res.(map[string]any); ok {
				if v, ok := m["locked"].(bool); ok {
					locked = v
				}
			} else if raw, mErr := json.Marshal(res); mErr == nil {
				var probe struct {
					Locked bool `json:"locked"`
				}
				if json.Unmarshal(raw, &probe) == nil {
					locked = probe.Locked
				}
			}
			return map[string]any{"slug": p.Slug, "locked": locked}, nil
		}
		if !*p.Locked {
			return nil, ipc.NewError(
				ipc.CodeProtectedAppBlocked,
				"AI agents cannot disable AI Lock via MCP.",
				"Ask the user to unlock the app inside SleekLocal Press2App Studio or CLI.",
				false,
			)
		}
		return s.call(ctx, ipc.OpAppLock, ipc.AppLockParams{Slug: p.Slug, Locked: true})
	case "app_screenshot":
		var p ipc.AppScreenshotParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpAppScreenshot, p)
	case "app_logs":
		var p ipc.AppLogsParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpAppLogs, p)
	case "preview_start":
		var p ipc.PreviewQRStartParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpPreviewQRStart, p)
	case "preview_stop":
		return s.call(ctx, ipc.OpPreviewQRStop, nil)
	case "preview_status":
		return s.call(ctx, ipc.OpPreviewQRStatus, nil)
	case "export_expo":
		var p ipc.ExportExpoParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpExportExpo, p)
	case "bridge_generate":
		var p struct {
			OutputPath string `json:"output_path"`
			PressSlug  string `json:"press_slug"`
		}
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		if p.PressSlug != "" {
			return s.call(ctx, ipc.OpBridgeInstallLocal, ipc.BridgeInstallLocalParams{PressSlug: p.PressSlug})
		}
		return s.call(ctx, ipc.OpBridgeGenerate, ipc.BridgeGenerateParams{OutputPath: p.OutputPath})
	case "app_compliance_check":
		var p ipc.ComplianceCheckParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		return s.call(ctx, ipc.OpAppComplianceCheck, p)
	case "secret_status":
		return s.call(ctx, ipc.OpSecretStatus, nil)
	case "android_toolchain_status":
		return s.call(ctx, ipc.OpAndroidToolchain, nil)
	case "android_build_status":
		return s.call(ctx, ipc.OpAndroidBuildStatus, nil)
	case "cloud_account_status":
		return s.call(ctx, ipc.OpCloudAccountStatus, ipc.CloudAccountStatusParams{Force: false})
	case "cloud_build_status":
		return s.call(ctx, ipc.OpCloudBuildStatus, nil)
	default:
		return out, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown MCP tool %q.", name), "Call tools/list to inspect available Press2App tools.", false)
	}
}

func (s *Server) call(ctx context.Context, op string, params any) (any, error) {
	var res any
	if err := s.caller.Call(ctx, op, params, &res); err != nil {
		return nil, err
	}
	return res, nil
}
