package project

import "fmt"

func buildAgentsMD(proj AppProject, flags FeatureFlags) string {
	return fmt.Sprintf(`# AGENTS.md — %s (SleekLocal Press2App Expo SDK 58 Project)

> Canonical instructions for all AI coding agents (Antigravity, Claude Code, Cursor, Codex, Windsurf).
> Official Expo SDK 58 documentation: %s

## 1. Pinned Platform Baseline
- **Expo SDK:** `+"`~58.1.4`"+` (React Native `+"`0.88.2`"+`, React `+"`19.3.0`"+`, TypeScript `+"`~6.0.3`"+` — matching current App Store/Play Store Expo Go).
- **Direct Dependencies:** Keep `+"`expo-constants`"+` as a direct dependency in `+"`package.json`"+`.
- **Directory Contract:**
  - `+"`src/app/`"+`: Routes ONLY (`+"`_layout.tsx`"+`, `+"`(tabs)/*.tsx`"+`, `+"`nav-action-*.tsx`"+`, `+"`product/[id].tsx`"+`, `+"`post/[id].tsx`"+`, `+"`welcome.tsx`"+`, `+"`+not-found.tsx`"+`, `+"`legal/*.tsx`"+`). Keep screen logic in `+"`src/screens/`"+`.
  - `+"`src/core/`"+`: Generated Press2App runtime (`+"`api/`"+`, `+"`components/`"+` including all 45 native blocks & `+"`AppDrawer.tsx`"+`, `+"`storage/`"+`, `+"`compliance/`"+`, `+"`utils/`"+`). Prefer extending via `+"`src/hooks/`"+` and `+"`src/app/custom/`"+` so re-exports preserve custom code.
  - `+"`src/theme/`"+`: Locked brand theme (`+"`%s`"+`), radius (`+"`%s`"+`), typography (`+"`%s`"+`), flexible navigation (`+"`navigation_mode`"+`, 6 `+"`tab_bar_style`"+` presets, `+"`tab_bar_surface`"+`, `+"`tab_bar_labels`"+`, slide-out drawer with `+"`drawer_logo_display`"+`/`+"`drawer_logo_url`"+`), plus optional static gradients via `+"`AccentSurface.tsx`"+`. Per-block overrides live in `+"`block.props.style`"+`, `+"`block.props.spacing`"+`, `+"`header_style`"+`, header `+"`logo_display`"+`/`+"`logo_url`"+`, and `+"`hero_style`"+`.
  - `+"`assets/studio/`"+`: Only studio photos referenced by this app are bundled (unused starter images are excluded to minimize binary size).
  - `+"`server_files/.well-known/`"+`: Universal Links (`+"`apple-app-site-association`"+`) & Android App Links (`+"`assetlinks.json`"+`).

## 2. WordPress, Live Layout Sync & Security Contract
- **WordPress Site:** `+"`%s`"+`
- **Zero Embedded Secrets:** NEVER embed WooCommerce `+"`ck_`"+`/`+"`cs_`"+` admin keys or payment secrets in source code, `+"`app.json`"+`, or `+"`.env`"+`.
- **Auth Vault:** Store HS256 JWT access & rotating refresh tokens strictly in `+"`expo-secure-store`"+` (never AsyncStorage).
- **Store API:** Use `+"`src/core/api/storeApi.ts`"+` (`+"`Nonce`"+` + `+"`Cart-Token`"+` + `+"`utm_source: Mobile App`"+`).
- **Bootstrap & Zero-Cost Live Layout Sync:** `+"`GET /wp-json/sleek/v1/bootstrap`"+` (`+"`src/core/api/bootstrap.ts`"+`) uses ETag + `+"`304`"+` caching and supports live `+"`ota_layout`"+` overrides cached in AsyncStorage (`+"`getCachedLiveScreenBlocks`"+` in `+"`ScreenView.tsx`"+`) so banners and section layouts update on customer phones without App Store resubmission.

## 3. Native Mobile Fidelity, Size Optimization & Golden Rules
- Use `+"`Pressable`"+` (NEVER `+"`TouchableOpacity`"+`), `+"`useWindowDimensions()`"+` (NEVER static `+"`Dimensions.get()`"+`), `+"`expo-image`"+` with `+"`recyclingKey`"+`, `+"`process.env.EXPO_OS`"+`, `+"`borderCurve: 'continuous'`"+`, and `+"`fontVariant: ['tabular-nums']`"+`.
- **Android Release Shrinking:** Keep `+"`enableProguardInReleaseBuilds: true`"+` and `+"`enableShrinkResourcesInReleaseBuilds: true`"+` inside `+"`expo-build-properties`"+` in `+"`app.json`"+`.
- **Banned Packages:** NEVER install `+"`expo-av`"+`. Only keep optional native modules when enabled (`+"`tts=%t`"+`, `+"`barcode=%t`"+`, `+"`biometric=%t`"+`).
- **Navigation One-Way Doors:** Keep `+"`Stack.Protected`"+` in `+"`src/app/_layout.tsx`"+` so Android hardware back never re-enters Login or completed Checkout.
- **Compliance (22-Point Store & Global Legal):** Preserve `+"`DeleteAccountScreen.tsx`"+` (10s countdown + re-auth), `+"`ReportCommentSheet.tsx`"+`, `+"`OfflineBanner.tsx`"+`, `+"`ForceUpdateModal.tsx`"+`, `+"`ConsentGate.tsx`"+`, `+"`AgeGateModal.tsx`"+`, the 6 native `+"`src/app/legal/*.tsx`"+` routes, and `+"`.easignore`"+`.
- **Visual Polish:** Keep 1 locked accent hue (`+"`%s`"+`) and 0 decorative emoji in UI chrome.
`, proj.Name, TargetExpoDocsURL, nonEmpty(proj.Theme.PrimaryHex, "#0284C7"), nonEmpty(proj.Theme.Radius, "soft"),
		nonEmpty(proj.Theme.FontPreset, "Inter Clean"), nonEmpty(proj.Source.WPURL, "offline://sample"),
		flags.EnableTTS, flags.EnableBarcode, flags.EnableBiometric, nonEmpty(proj.Theme.PrimaryHex, "#0284C7"))
}

func buildClaudeSettingsJSON() string {
	return `{
  "enabledPlugins": {
    "expo@claude-plugins-official": true
  },
  "permissions": {
    "deny": [
      "Bash(*slpress2app* apps lock*)",
      "Bash(*slpress2app* apps delete*)",
      "Bash(*slpress2app* app lock*)",
      "Bash(*slpress2app* app delete*)",
      "Bash(*slpress2app* snapshot restore*)",
      "Bash(*slpress2app.exe* apps lock*)",
      "Bash(*slpress2app.exe* apps delete*)",
      "Bash(*slpress2app.exe* app lock*)",
      "Bash(*slpress2app.exe* app delete*)",
      "Bash(*slpress2app.exe* snapshot restore*)",
      "Bash(*slpress2app.cmd* apps lock*)",
      "Bash(*slpress2app.cmd* apps delete*)",
      "Bash(*slpress2app.cmd* app lock*)",
      "Bash(*slpress2app.cmd* app delete*)",
      "Bash(*slpress2app.cmd* snapshot restore*)"
    ]
  }
}
`
}

type skillBundle struct {
	name      string
	skillMD   string
	openAIYML string
}

func buildPress2AppSkills(proj AppProject) []skillBundle {
	return []skillBundle{
		{
			name: "press2app-overview",
			skillMD: fmt.Sprintf(`---
name: press2app-overview
description: Understand the SleekLocal Press2App Expo SDK 58 project layout, visual schema, custom extension points, and selective dependency rules before editing screens.
---

# Press2App Project Overview

- App: **%s** (`+"`%s`"+`)
- Expo SDK: **58.1.4** (React Native 0.88.2, React 19.3.0)
- Docs: %s

## Folder Boundaries
- `+"`src/app/`"+` — Expo Router routes only. Do not place heavy business logic here.
- `+"`src/screens/`"+` — Screen containers rendered by routes.
- `+"`src/core/`"+` — Managed runtime generated by Press2App.
- `+"`src/hooks/`"+` & `+"`src/app/custom/`"+` — Safe custom extension zones preserved across re-exports.
- `+"`src/config/app-schema.json`"+` — Canonical visual schema (45 native blocks including `+"`category_grid`"+`, `+"`image_gallery`"+`, `+"`menu_list`"+`, `+"`newsletter_card`"+`, `+"`order_status_card`"+`, `+"`before_after`"+`, live-synced `+"`listing_cards`"+` & `+"`loyalty_card`"+` (`+"`points_source`"+`), `+"`product_grid`"+` (`+"`show_filter_sheet`"+` & `+"`pagination_style`"+`), `+"`product_detail`"+` (`+"`show_size_guide`"+` & `+"`size_guide_slug`"+`), `+"`header_style`"+`/brand `+"`logo_display`"+`/`+"`logo_url`"+`/`+"`hero_style`"+` presets, 6 bottom tab styles, slide-out drawer styles `+"`slide_over`"+`|`+"`floating_card`"+`|`+"`scale_reveal`"+` & `+"`drawer_logo_display`"+`/`+"`drawer_logo_url`"+`, optional `+"`support_chat_url`"+`, and system/legal screens).

## UI Fidelity Rules
1. Use `+"`Pressable`"+`, `+"`useWindowDimensions()`"+`, `+"`expo-image`"+`, `+"`borderCurve: 'continuous'`"+`, and `+"`tabular-nums`"+`.
2. Keep 1 locked brand accent hue (`+"`%s`"+`) and 0 UI-chrome emoji.
3. Preserve the 4-state screen model: loading skeleton, empty state, recoverable error, and content.
`, proj.Name, proj.Slug, TargetExpoDocsURL, nonEmpty(proj.Theme.PrimaryHex, "#0284C7")),
			openAIYML: `name: press2app-overview
description: Project layout, Expo SDK 58 baseline, and custom extension rules for SleekLocal Press2App exports.
instructions_file: SKILL.md
`,
		},
		{
			name: "press2app-wordpress-data",
			skillMD: `---
name: press2app-wordpress-data
description: Integrate WordPress Core REST, WooCommerce Store API (Nonce + Cart-Token), and SleekLocal Press2App Bridge endpoints safely with zero embedded admin keys.
---

# Press2App WordPress & WooCommerce Data Contract

## Strict Security Rules
- **Zero Admin Keys:** Never embed WooCommerce ` + "`ck_`" + `/` + "`cs_`" + ` consumer keys or secret keys in client code.
- **Zero Query-String Auth:** Never send JWT or cookies in URL query parameters. Always use ` + "`Authorization: Bearer <jwt>`" + `.
- **Hardware Vault:** Store access and rotating refresh tokens exclusively in ` + "`expo-secure-store`" + `.

## Endpoints
- Posts & Custom Post Types (no N+1 media calls): ` + "`GET /wp-json/wp/v2/posts?_embed=wp:featuredmedia,author,wp:term`" + ` and ` + "`GET /wp-json/wp/v2/<cpt_slug>?_embed=...`" + ` via ` + "`fetchWordPressCPTPage`" + ` (strict slug validation for ` + "`listing_cards`" + `).
- Store API Catalog, Filters & Cart: ` + "`/wp-json/wc/store/v1/products`" + `, ` + "`/wp-json/wc/store/v1/products/collection-data`" + `, ` + "`/wp-json/wc/store/v1/cart`" + ` (forward ` + "`Nonce`" + ` and ` + "`Cart-Token`" + ` headers).
- Extended Product Detail & Reviews: ` + "`GET /wp-json/sleek/v1/products/{id}/detail`" + ` (SKU, specs table, tags, rating counts, upsells, HTML descriptions) and ` + "`POST /wp-json/sleek/v1/products/{id}/reviews`" + ` (rate-limited text + 1-5 star rating submission).
- Account Profile & Live Loyalty Points: ` + "`GET /wp-json/sleek/v1/account/profile`" + ` includes HPOS-safe ` + "`completed_orders_count`" + ` plus optional read-only ` + "`loyalty_points`" + ` / ` + "`loyalty_points_label`" + ` (auto-detects WooCommerce Points & Rewards or TeraWallet when active) used by ` + "`loyalty_card`" + ` blocks.
- Contact, Newsletter & Back-in-Stock Alerts: ` + "`POST /wp-json/sleek/v1/contact`" + ` persists leads into WordPress ` + "`Press2App Inquiries`" + ` and fires ` + "`sleek_newsletter_subscribe`" + ` (from ` + "`newsletter_card`" + `) and ` + "`sleek_back_in_stock_request`" + ` (from out-of-stock PDP Notify Me) PHP hooks.
- Bridge Bootstrap & Live Layout Sync (ETag + 304 + AsyncStorage): ` + "`GET /wp-json/sleek/v1/bootstrap`" + ` (returns ` + "`ota_layout`" + ` consumed by ` + "`ScreenView.tsx`" + ` for instant layout updates with no store resubmission).
- Live Legal Pages Sync: ` + "`GET /wp-json/wp/v2/pages?slug=<slug>`" + ` rendered natively via ` + "`LegalDocumentScreen.tsx`" + ` + ` + "`GutenbergRenderer`" + `.
- Auth: ` + "`POST /wp-json/sleek/v1/auth/{login,register,refresh,logout}`" + `
- Authenticated Comments: ` + "`POST /wp-json/sleek/v1/comments`" + ` (Bearer JWT, rate-limited; guest fallback uses public ` + "`/wp-json/wp/v2/comments`" + ` without Bridge auth headers).
- Headerless Checkout: ` + "`POST /wp-json/sleek/v1/checkout/session`" + ` (60s single-use 256-bit handoff token + ` + "`utm_source: Mobile App`" + `).
- Barcode SKU Lookup: ` + "`GET /wp-json/sleek/v1/barcode/{sku}`" + `
`,
			openAIYML: `name: press2app-wordpress-data
description: Safe WordPress REST, WooCommerce Store API, and SleekLocal Bridge data integration rules.
instructions_file: SKILL.md
`,
		},
		{
			name: "press2app-content-rendering",
			skillMD: `---
name: press2app-content-rendering
description: Render WordPress Gutenberg blocks natively, manage offline article & image caching, and maintain the optional 3,000-char multilingual TTS audio player.
---

# Press2App Native Content Rendering

## Gutenberg Renderer (` + "`src/core/components/GutenbergRenderer.tsx`" + `)
- Renders 18+ core WordPress blocks natively (headings, paragraphs, images, 2-column gallery, quotes, lists, vertically stacked columns, buttons, groups, details/accordion, code blocks, sticky-header horizontal tables, and dark/light embeds).
- Supports ` + "`A- / A+`" + ` reader font scaling with continuous corner curves (` + "`borderCurve: 'continuous'`" + `).
- For complex third-party shortcodes, isolate them behind an Expo ` + "`'use dom'`" + ` component with serializable props rather than replacing the whole screen with a WebView.

## Optional Multilingual TTS (` + "`ArticleTTSPlayer.tsx`" + `)
- Only emitted when TTS is enabled (` + "`expo-speech`" + `).
- Splits prose at ` + "`<= 3,000`" + ` characters on multilingual sentence boundaries ` + "`(?<=[.!?।。])\\s+`" + ` to prevent Android Speech cutoff, guarded by a monotonic ` + "`sessionId`" + `.

## Offline Reader (` + "`src/core/storage/offlineReader.ts`" + `)
- Caches recent articles and pre-fetches featured images via ` + "`expo-image`" + ` prefetch so articles open cleanly offline.
`,
			openAIYML: `name: press2app-content-rendering
description: Native Gutenberg rendering, offline article/image caching, and multilingual TTS guidelines.
instructions_file: SKILL.md
`,
		},
		{
			name: "press2app-release",
			skillMD: `---
name: press2app-release
description: Verify App Store & Google Play compliance, Universal Links / Android App Links, .easignore hygiene, and zero-bloat EAS/GitHub Actions release builds.
---

# Press2App Store Compliance & Release Checklist

## Mandatory Store & Legal Gates (22-Point Checklist)
1. **Apple Guideline 4.2 (Native UI):** Keep >= 80% native screens/blocks and native Expo Router bottom tabs.
2. **Guideline 5.1.1(v) (Delete Account):** Keep ` + "`src/core/compliance/DeleteAccountScreen.tsx`" + ` wired to ` + "`DELETE /wp-json/sleek/v1/account`" + ` (10-second countdown + password re-auth).
3. **Global Privacy & Legal:** Preserve the 6 native legal routes (` + "`src/app/legal/*.tsx`" + `), GDPR ` + "`ConsentGate.tsx`" + `, CCPA/GPC headers, India DPDP notice, iOS ATT guard, and ` + "`AgeGateModal.tsx`" + `.
4. **UGC Moderation:** Keep ` + "`ReportCommentSheet.tsx`" + ` wired to ` + "`POST /wp-json/sleek/v1/ugc/report`" + `.
5. **Offline & Force Update:** Keep ` + "`OfflineBanner.tsx`" + ` and ` + "`ForceUpdateModal.tsx`" + ` mounted in the root layout.
6. **One-Way Navigation Doors:** Keep ` + "`Stack.Protected`" + ` in ` + "`src/app/_layout.tsx`" + ` so Android back cannot re-enter Auth or completed Checkout.
7. **Bundle Size Optimization:** Keep ` + "`enableProguardInReleaseBuilds: true`" + ` and ` + "`enableShrinkResourcesInReleaseBuilds: true`" + ` in ` + "`app.json`" + `, and only bundle referenced images in ` + "`assets/studio/`" + `.

## Build & Deep Links Hygiene
- **Free Cloud Builds (Android & iOS from Windows):** Expo EAS Free tier includes 15 Android + 15 iOS cloud builds/month (` + "`npx eas-cli build --platform android --profile preview`" + ` or via Press2App Studio **3. Publish -> Free Cloud Build**). Local offline Android ` + "`.apk`" + `/` + "`.aab`" + ` builds are also supported via JDK 17+ & Android CLI tools without Android Studio.
- Inspect ` + "`.easignore`" + ` before running EAS builds (it overrides ` + "`.gitignore`" + ` and must exclude ` + "`.env*`" + `, ` + "`*.keystore`" + `, ` + "`*.jks`" + `, ` + "`*.p12`" + `).
- Upload ` + "`server_files/.well-known/apple-app-site-association`" + ` and ` + "`assetlinks.json`" + ` (or paste them into Settings -> SleekLocal Press2App in WordPress).
`,
			openAIYML: `name: press2app-release
description: App Store/Play Store compliance, deep links, and EAS build verification checklist.
instructions_file: SKILL.md
`,
		},
	}
}
