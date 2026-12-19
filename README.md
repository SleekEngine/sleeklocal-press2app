<div align="center">

<img src="docs/images/press2app-banner.png" alt="SleekLocal Press2App: offline-first WordPress to React Native mobile app studio for Windows" width="100%" />

<h1>SleekLocal Press2App</h1>

<p><strong>Free, open-source, local-first mobile app studio for WordPress &amp; WooCommerce on Windows — design visually, own clean React Native + Expo SDK 58 source code, with zero monthly fees.</strong></p>

<p>Part of the <a href="https://sleeklocal.com">SleekLocal</a> open-source suite by <a href="https://sleekengine.com">SleekEngine</a> | <a href="https://sleeklocal.com/press2app">Website</a> | <a href="SECURITY.md">Security</a> | <a href="CONTRIBUTING.md">Contributing</a> | <a href="CHANGELOG.md">Changelog</a></p>

<p>
  <a href="https://github.com/SleekEngine/sleeklocal-press2app/actions/workflows/ci.yml"><img src="https://github.com/SleekEngine/sleeklocal-press2app/actions/workflows/ci.yml/badge.svg" alt="CI" /></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-0F766E?style=flat-square" alt="License: MIT" /></a>
  <img src="https://img.shields.io/badge/Platform-Windows%2010%2F11%20(64--bit)-1E293B?style=flat-square" alt="Windows 10/11 64-bit" />
</p>

<p>
  <a href="#screenshots">Screenshots</a> |
  <a href="#why-sleeklocal-press2app">Why Press2App</a> |
  <a href="#download--install">Download</a> |
  <a href="#key-features">Features</a> |
  <a href="#wordpress-compatibility">Compatibility</a> |
  <a href="#cli-slpress2app">CLI</a> |
  <a href="#ai-helper--31-mcp-tools">AI &amp; MCP</a> |
  <a href="#building-from-source">Build from Source</a>
</p>

</div>

---

## Screenshots

<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/studio-design-dark.png" />
    <img src="docs/images/studio-design-light.png" alt="SleekLocal Press2App visual design studio with live device preview, modular blocks, and Light/Dark themes" width="100%" />
  </picture>
</p>

<details>
<summary><strong>View all 12 screenshots (Light &amp; Dark Mode: Home Workspace, 1. Connect WordPress, 2. Design Studio, 3. Publish Bridge &amp; 16-Point Compliance, Store Identity &amp; Assets, and Android Cloud + Local CLI Builder)</strong></summary>

#### 2. Design Studio (Light &amp; Dark)
<p align="center">
  <img src="docs/images/studio-design-light.png" alt="SleekLocal Press2App Design Studio in Light Mode" width="100%" />
</p>
<p align="center">
  <img src="docs/images/studio-design-dark.png" alt="SleekLocal Press2App Design Studio in Dark Mode" width="100%" />
</p>

#### Home Workspace &amp; 10 Offline Starter Kits
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/studio-home-dark.png" />
    <img src="docs/images/studio-home-light.png" alt="SleekLocal Press2App Home Workspace with app cards and starter kits" width="100%" />
  </picture>
</p>

#### 1. Connect WordPress &amp; Live Connection Doctor
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/studio-connect-dark.png" />
    <img src="docs/images/studio-connect-light.png" alt="SleekLocal Press2App WordPress Connection Doctor and local SleekLocal Press pairing" width="100%" />
  </picture>
</p>

#### 3. Publish: MIT WordPress Bridge &amp; 16-Point 2026 Store Pre-Flight Gate
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/studio-publish-compliance-dark.png" />
    <img src="docs/images/studio-publish-compliance-light.png" alt="SleekLocal Press2App Bridge generator, 16-point 2026 store compliance gate, and selective Expo SDK 58 modules" width="100%" />
  </picture>
</p>

#### 3. Publish: Store Identity, Custom Icon &amp; 3-Format Store Asset Pack
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/studio-publish-identity-dark.png" />
    <img src="docs/images/studio-publish-identity-light.png" alt="SleekLocal Press2App Store Identity, live iOS/Android adaptive icon preview, and 2026 Store Asset Pack" width="100%" />
  </picture>
</p>

#### 3. Publish: Android Cloud Build &amp; Throttled Local Android CLI Builder
<p align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/images/studio-publish-android-dark.png" />
    <img src="docs/images/studio-publish-android-light.png" alt="SleekLocal Press2App Android 2-column Bento with Free Cloud Build and Throttled Local Android CLI Builder" width="100%" />
  </picture>
</p>

</details>

---

## Why SleekLocal Press2App?

Most mobile app builders either lock you into a monthly SaaS subscription, wrap your website in a bare WebView that fails App Store review, or require heavy emulators and Node servers running constantly. SleekLocal Press2App takes a different approach:

- **Runs smoothly on 8 GB laptops (~82–95 MB total process tree in 2. Design mode):** Built as three small native Windows Go binaries (`CGO_ENABLED=0`) paired with a compact WebView2 UI. No Node.js, Metro bundler, or Android Emulator runs while you design. Closing the Studio window drops UI memory to **0 MB**.
- **Keeps your `C:` drive clean:** Store all app projects, exports, caches, and WebView2 data on `D:` (defaults to `D:\SleekLocal-Press2App-Data` when available) or any drive. Only a tiny `home.toml` pointer sits under `%LOCALAPPDATA%\SleekLocal\Press2App`.
- **100% standalone visual studio (no AI subscription required):** Build and export complete mobile apps offline using **10 curated Starter Kits**, **29 native blocks**, **7 Section Presets**, and point-and-click actions. Add your own AI key or MCP coding editor only if you want one.
- **Full source code ownership:** Exports clean **React Native + Expo SDK 58** TypeScript projects (Expo Router, React Native StyleSheet + typed theme tokens, `GutenbergRenderer`, `OfflineReader`, `.well-known` Universal Links, hash-protected re-export) with zero vendor lock-in and zero unused packages.
- **Security first:** Never embeds WooCommerce admin keys (`ck_`/`cs_`) inside exported mobile apps. Optional BYOK AI keys are encrypted locally with Windows DPAPI and automatically redacted (`«hidden»`) in CLI, MCP, and build logs.

---

## Download &amp; Install

Download the latest release from [GitHub Releases](https://github.com/SleekEngine/sleeklocal-press2app/releases):

- **Windows Installer (Recommended):** `SleekLocal-Press2App-v0.1.0-windows-amd64-setup.exe` (~9.4 MB)
  - Zero-Admin per-user installer (no UAC prompt required).
  - Lets you choose any drive for your Apps &amp; Data folder (defaults to `D:\SleekLocal-Press2App-Data` if `D:` exists).
  - Optional per-user task to add `slpress2app.exe` to your Windows `PATH`.
- **Portable Zip:** `SleekLocal-Press2App-v0.1.0-windows-amd64-portable.zip` (~15.0 MB)
  - Extract anywhere and run `slpress2app-desktop.exe`.

> **SmartScreen &amp; Signature Verification:** Open-source Windows builds do not carry a paid commercial Authenticode certificate, so Windows SmartScreen may prompt on first launch. Verify `SHA256SUMS.txt` (and `SHA256SUMS.txt.minisig` signed with our embedded Ed25519 keys) before running, then choose **More info -> Run anyway**.

---

## Key Features

### 1. Connect WordPress &amp; Local `SleekLocal Press`
- **1-Click Local Pairing:** Automatically discovers local [SleekLocal Press](https://github.com/SleekEngine/sleeklocal-press) WordPress sites offline so you can develop WordPress plugins and mobile screens side by side.
- **Live Connection Doctor:** Inspects any live WordPress or WooCommerce site over `/wp-json/wp/v2/` and the public WooCommerce Store API (`/wp-json/wc/store/v1/`), maps installed plugins, and flags CORS or REST issues in plain English.
- **Hardened MIT WordPress Bridge (`sleeklocal-press2app-bridge.zip`):** Browse works with zero plugins; install the free MIT Bridge (1-click into local SleekLocal Press or `.zip` upload to live WordPress) to unlock HS256 JWT login, rotating refresh tokens with reuse revocation, populated-cart 60-second single-use headerless checkout handoff, UGC moderation, SKU barcode lookup, `/contact` + `/resolve-url` routes, and App-Only Mode with **0 embedded `ck_`/`cs_` secrets**.

### 2. Visual Design Studio &amp; Real Phone Preview
- **10 Offline Starter Kits, 29 Native Blocks &amp; 7 Section Presets:** Modern Shop, Boutique Fashion, Grocery Quick-Add, News &amp; Magazine, Business &amp; Services, Blank Canvas, Restaurant &amp; Cafe, Courses &amp; LMS, Directory &amp; Listings, and Podcast &amp; Audio.
- **14 Global Device Viewports + Custom Device Builder:** Preview layouts across Galaxy A55/A56, Budget Android 360dp, Redmi Note 14/15, Xiaomi 15/16, Pixel 10/11 &amp; Galaxy S25/S26, OnePlus/OPPO, Nothing Phone (3), Galaxy S25/S26 Ultra, iPhone SE/16e/17 Pro/Pro Max, Galaxy Z Fold, and Mini Tablet — or add your own custom viewport dimensions, with Light/Dark device switching and interactive Play Mode.
- **On-Demand Expo Go LAN QR Preview:** Starts an incremental Expo Metro server inside a Windows Job Object only when you click preview, hot-syncs visual edits automatically, supports clean cache restarts without wiping `node_modules`, and stops back to `0 MB` Node RAM.

### 3. Publish, Store Readiness &amp; Local Android CLI Builder
- **16-Point 2026 Apple &amp; Google Play Readiness Checklist:** Audits Android API 36 targeting, iOS SDK readiness, opaque 1024x1024 icons, in-app account deletion URLs (verified with active HTTPS + Bridge), digital goods IAP rules, UGC moderation, Privacy Manifest data disclosures, and secret hygiene before you submit. *(Designed to catch common technical and policy rejection risks early — passing local checks improves readiness, but final approval always rests with Apple and Google reviewers.)*
- **Custom App Icon &amp; Styled Store Preview Mockups:** Pure-Go Catmull-Rom resizer generates opaque 1024x1024 Apple icons, 66% safe-zone Android Adaptive icons, splash screens, and TrueType-rendered 24-bit opaque RGB store preview mockups (Apple 6.9" `1320x2868`, Play Phone `1080x1920`, Play Feature Graphic `1024x500`).
- **Selective Modular Expo SDK 58 Export:** Bundles only the modules your app actively imports (haptics, sharing, push, audio, FlashList, TTS, barcode, biometrics are off by default until enabled; zero unused packages) plus hash-protected re-export, `AGENTS.md`, and 4 lean agent skills.
- **Cloud Build &amp; Throttled Local Android CLI Builder:**
  - **Free Cloud Build (Recommended on 8 GB PCs):** Exports ready-to-run GitHub Actions (`.github/workflows/build-mobile.yml`) and Expo EAS Free (`eas.json` + `.easignore`) configs with zero local CPU or RAM load.
  - **Local Android CLI Builder (`.apk` / `.aab`):** Detects JDK 17+, Android SDK API 36 (including portable `<HOME>\runtimes\android-sdk` without a 15 GB Android Studio install), and Node.js. First build downloads npm and Gradle dependencies to your local cache; subsequent builds run locally. Executes Gradle (`assembleDebug`, plus keystore-signed `assembleRelease` and `bundleRelease` passing DPAPI-encrypted keystore secrets strictly via `ORG_GRADLE_PROJECT_*` environment variables with 0 plaintext passwords on disk) inside a Windows Job Object with `BELOW_NORMAL` CPU priority, `GRADLE_OPTS="-Xmx1536m -Dorg.gradle.daemon=false -Dorg.gradle.workers.max=1"`, live redacted log streaming, and clean Cancel Build with 0 orphaned processes.

### 4. Signed GitHub Releases Updater
- Checks GitHub Releases (Stable and Beta channels) with a 6-hour local cache and quiet offline fallback.
- Verifies `SHA256SUMS.txt.minisig` against two embedded Ed25519 public keys (current + spare rotation key) before trusting any release checksum.

---

## WordPress Compatibility

WordPress sites vary enormously, so Press2App is transparent about what runs natively out of the box versus what requires hybrid pages or custom code:

| Support Tier | What Is Covered |
|---|---|
| **Native Out of the Box** | WooCommerce catalogs (simple, variable, sale &amp; out-of-stock products, categories, coupons, cart, reviews, SKU barcode lookup), WordPress posts &amp; Gutenberg blocks, pages, search, bookmarks, offline reading, TTS audio, contact forms (stored in WP-Admin inbox), and App-Only Mode. |
| **Hybrid Shell / Extensible in Exported Code** | **WooCommerce Checkout &amp; 100% of payment gateways** (Stripe, PayPal, WooPayments, COD, local gateways — handled natively via `303` PRG onto your real Classic or Block Checkout page with cart &amp; login hydrated), custom booking/form embeds (`Web Embed` block), and Custom Post Types / ACF / custom REST routes (editable in the exported Expo TypeScript project or via AI/MCP). |
| **Not Auto-Converted Natively Yet** | Complex page-builder interactive JS widgets (Elementor/Divi/Bricks calculators or animations), multi-vendor marketplaces (Dokan/WCFM), membership/LMS portals, and multilingual sync plugins. Because you own 100% of the exported React Native source code, developers or AI coding agents can extend any screen freely. |

---

## CLI (`slpress2app`)

Every command supports `--json` for scripting and automation:

```powershell
slpress2app init --home D:\SleekLocal-Press2App-Data
slpress2app doctor
slpress2app apps list
slpress2app apps create --name "Nordic Goods" --starter modern-shop
slpress2app wp diagnose https://example.com
slpress2app bridge generate
slpress2app compliance check modern-shop
slpress2app export modern-shop
slpress2app preview start modern-shop
slpress2app android check
slpress2app android build modern-shop --format apk --debug
slpress2app update --check --channel stable
```

---

## AI Helper &amp; 31 MCP Tools

- **Built-In BYOK AI Helper:** Optionally save your own **Google Gemini, OpenAI, Anthropic**, or local **Ollama** configuration in the DPAPI-encrypted vault. Supports Plan mode (review steps before applying), Build mode (auto-snapshot before every edit), and 1-Click Fix Error with AI.
- **31 Typed MCP Tools (`slpress2app mcp`):** Connect **Antigravity, Claude Code, Cursor, VS Code, Windsurf, or Codex** in 1 click from **Home -> AI Assistants** (automatic `.bak` backup before touching any editor config).
- **Safety Guardrails:** Automatic snapshots before AI edits, automatic `«hidden»` secret redaction, and app/screen **AI Lock** (blocks MCP edits/deletions and requires Studio UI or interactive TTY + slug confirmation to unlock — an operational guardrail for AI tools, not an OS sandbox against arbitrary shell commands running under your Windows account).

---

## Architecture

Three stripped `CGO_ENABLED=0` Windows binaries:

| Binary | Role | SQLite Dependency |
|---|---|---|
| `slpress2app.exe` | Thin CLI (`--json`) + stdio MCP server | `0` (verified in CI) |
| `slpress2app-desktop.exe` | Thin Wails v2 + WebView2 Studio UI | `0` (verified in CI) |
| `slpress2appd.exe` | Background daemon, SQLite state owner, DPAPI vault, Job Object supervisor, Named Pipe IPC | Pure-Go `modernc.org/sqlite` |

---

## Building from Source

```powershell
# 1. Build the Studio frontend bundle
Push-Location cmd/slpress2app-desktop/frontend
npm ci
npm run build
Pop-Location

# 2. Run static checks and all unit tests (CGO_ENABLED=0)
$env:CGO_ENABLED = "0"
go vet ./...
go test -count=1 ./...

# 3. Package Windows binaries, portable zip, installer (if Inno Setup 6 is installed), and SHA256SUMS.txt
./packaging/build-release.ps1 -Version 0.1.0
```

See [CONTRIBUTING.md](CONTRIBUTING.md) for architecture rules and pull request checks.

---

## License

MIT License. Copyright (c) 2026 SleekEngine. See [LICENSE](LICENSE).
