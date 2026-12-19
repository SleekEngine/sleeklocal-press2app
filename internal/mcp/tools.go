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

// AllTools returns the complete 31-tool typed MCP catalog exposed by SleekLocal Press2App.
func AllTools() []ToolDef {
	return []ToolDef{
		{Name: "project_status", Description: "Free preflight tool returning full workspace health, active apps, connected WordPress/Bridge status, Expo SDK 58 version, compliance summary, AI Lock state, and live preview status in one call.", InputSchema: objSchema(map[string]any{})},
		{Name: "app_list", Description: "List all mobile app projects in SleekLocal Press2App.", InputSchema: objSchema(map[string]any{})},
		{Name: "app_get", Description: "Get full app.json schema and screens for a project slug.", InputSchema: objSchema(map[string]any{"slug": strProp("App slug")}, "slug")},
		{Name: "app_create", Description: "Create a new mobile app project from one of the 10 curated offline starter kits.", InputSchema: objSchema(map[string]any{
			"slug":        strProp("Lowercase app slug"),
			"name":        strProp("Display name"),
			"starter_kit": strProp("modern-shop | boutique-fashion | grocery-quick-add | news-magazine | business-services | blank-canvas | restaurant-cafe | courses-lms | directory-listings | podcast-audio"),
			"source_mode": strProp("sample | press_local | wp_live"),
			"wp_url":      strProp("Optional WordPress URL (never include ck_/cs_ secrets)"),
		}, "name")},
		{Name: "wp_diagnose", Description: "Run the 1-Click Connection Doctor against a WordPress/WooCommerce URL.", InputSchema: objSchema(map[string]any{"url": strProp("WordPress site URL")}, "url")},
		{Name: "wp_discover_apis", Description: "Scan /wp-json/ into a Site Capability Map of plugins and routes.", InputSchema: objSchema(map[string]any{"url": strProp("WordPress site URL")}, "url")},
		{Name: "wp_fetch_preview", Description: "Fetch live public products, categories, and posts via Store API and WP REST.", InputSchema: objSchema(map[string]any{"url": strProp("WordPress site URL")}, "url")},
		{Name: "local_press_sites", Description: "Auto-detect local SleekLocal Press WordPress sites (read-only).", InputSchema: objSchema(map[string]any{})},
		{Name: "press_dual_status", Description: "Inspect Dual-Side Local AI Loop status: detects sibling SleekLocal Press installation, active local .test sites, MIT Bridge plugin state, and paired Press2App apps.", InputSchema: objSchema(map[string]any{})},
		{Name: "screen_list", Description: "List all screens in an app project.", InputSchema: objSchema(map[string]any{"slug": strProp("App slug")}, "slug")},
		{Name: "screen_add", Description: "Add a new screen to an unlocked app project.", InputSchema: objSchema(map[string]any{
			"slug":  strProp("App slug"),
			"id":    strProp("Screen ID (e.g. offers)"),
			"title": strProp("Screen title"),
			"kind":  strProp("tab | detail"),
		}, "slug", "title")},
		{Name: "block_add", Description: "Add a visual block to an unlocked screen (auto-snapshots before edit).", InputSchema: objSchema(map[string]any{
			"slug":      strProp("App slug"),
			"screen_id": strProp("Target screen ID"),
			"type":      strProp("Block type (hero_slider, bento_grid, flash_sale_countdown, product_grid, posts_feed, cta_banner, faq_accordion, contact_form, feature_cards, etc.)"),
			"title":     strProp("Block heading"),
			"position":  intProp("Optional 0-based index"),
		}, "slug", "screen_id", "type")},
		{Name: "block_update", Description: "Update a block's title, data binding, style preset, accent, or tap action.", InputSchema: objSchema(map[string]any{
			"slug":         strProp("App slug"),
			"screen_id":    strProp("Screen ID"),
			"block_id":     strProp("Block ID"),
			"title":        strProp("New title"),
			"data_binding": strProp("Data binding"),
			"style_preset": strProp("minimal | editorial | compact | elevated"),
			"accent":       strProp("Hex color (#RRGGBB)"),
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
		{Name: "theme_update", Description: "Update brand accent color, theme mode, font preset, or corner radius.", InputSchema: objSchema(map[string]any{
			"slug":        strProp("App slug"),
			"primary_hex": strProp("Primary hex color (e.g. #0284C7)"),
			"mode":        strProp("light | dark | system"),
			"font_preset": strProp("Inter Clean | Editorial Serif | Geometric Sans"),
			"radius":      strProp("sharp | soft | pill"),
		}, "slug")},
		{Name: "snapshot_list", Description: "List saved snapshots for an app.", InputSchema: objSchema(map[string]any{"slug": strProp("App slug")}, "slug")},
		{Name: "snapshot_create", Description: "Create a manual restorable snapshot of an app.", InputSchema: objSchema(map[string]any{
			"slug":  strProp("App slug"),
			"label": strProp("Snapshot label"),
		}, "slug")},
		{Name: "snapshot_restore", Description: "Restore an unlocked app to a previous snapshot.", InputSchema: objSchema(map[string]any{
			"slug":        strProp("App slug"),
			"snapshot_id": strProp("Snapshot ID"),
		}, "slug", "snapshot_id")},
		{Name: "app_lock", Description: "Inspect or enable AI Lock on an app project (unlocking requires user action in UI/CLI).", InputSchema: objSchema(map[string]any{
			"slug":   strProp("App slug"),
			"locked": boolProp("Set true to lock the app"),
		}, "slug", "locked")},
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
		{Name: "export_expo", Description: "Export clean React Native + Expo SDK 58 TypeScript project + AGENTS.md + .well-known + store-ready icons + optional CI/EAS.", InputSchema: objSchema(map[string]any{
			"slug":        strProp("App slug"),
			"output_dir":  strProp("Optional target folder"),
			"include_ci":  boolProp("Include .github/workflows/build-mobile.yml"),
			"include_eas": boolProp("Include eas.json"),
		}, "slug")},
		{Name: "bridge_generate", Description: "Generate the free MIT sleeklocal-press2app-bridge.zip plugin (or install 1-click into a local SleekLocal Press site via press_slug).", InputSchema: objSchema(map[string]any{
			"output_path": strProp("Optional target file or folder path for sleeklocal-press2app-bridge.zip"),
			"press_slug":  strProp("Optional local SleekLocal Press site slug for 1-click local install"),
		})},
		{Name: "app_compliance_check", Description: "Audit an app (and optional exported directory) for 16-point 2026 App Store/Play Store compliance and Native Fidelity anti-slop rules.", InputSchema: objSchema(map[string]any{
			"slug":       strProp("App slug"),
			"export_dir": strProp("Optional exported Expo directory to verify on disk"),
		}, "slug")},
		{Name: "secret_status", Description: "Check which optional BYOK AI providers are configured (strictly masked, never returns keys).", InputSchema: objSchema(map[string]any{})},
		{Name: "android_toolchain_status", Description: "Check offline local Android CLI toolchain readiness (JDK 17+, Android SDK API 36 / portable <HOME>\\runtimes\\android-sdk, Node.js) with plain-English install hints.", InputSchema: objSchema(map[string]any{})},
		{Name: "android_build_status", Description: "Inspect live throttled offline local Android build status, phase, redacted Gradle logs, and output .apk/.aab artifact details.", InputSchema: objSchema(map[string]any{})},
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
	case "theme_update":
		var p ipc.ThemeUpdateParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		p.FromAgent = true
		return s.call(ctx, ipc.OpThemeUpdate, p)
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
		var p ipc.AppLockParams
		if err := json.Unmarshal(rawArgs, &p); err != nil {
			return nil, err
		}
		if !p.Locked {
			return nil, ipc.NewError(
				ipc.CodeProtectedAppBlocked,
				"AI agents cannot disable AI Lock via MCP.",
				"Ask the user to unlock the app inside SleekLocal Press2App Studio or CLI.",
				false,
			)
		}
		return s.call(ctx, ipc.OpAppLock, p)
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
