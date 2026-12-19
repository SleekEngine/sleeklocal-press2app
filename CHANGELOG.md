# Changelog

All notable changes to **SleekLocal Press2App** are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and SleekLocal Press2App uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-12-17 - Initial Public Release

### Added
- **Lightweight Native Windows Desktop Studio (`CGO_ENABLED=0`):**
  - Three-binary thin-client architecture: `slpress2appd.exe` (SQLite state owner, Windows DPAPI key vault, Job Object supervisor, Named Pipe RPC server), `slpress2app-desktop.exe` (frameless Wails v2 + WebView2 Light/Dark Bento Studio), and `slpress2app.exe` (JSON-ready CLI + stdio MCP server with zero SQLite dependencies).
  - Zero-Node Design Mode running at **~82–95 MB total process tree RAM** across Studio + WebView2 + daemon and dropping to **0 MB UI RAM** when the window closes.
  - Zero-Admin per-user Inno Setup 6 `.exe` installer (with custom Apps & Data folder chooser defaulting to `D:\SleekLocal-Press2App-Data` and optional user PATH task) plus portable `.zip` archive.
- **Visual Mobile App Studio (`1. Connect`, `2. Design`, `3. Publish`):**
  - **10 Curated Offline Starter Kits** (Modern Shop, Boutique Fashion, Grocery Quick-Add, News & Magazine, Business & Services, Blank Canvas, Restaurant & Cafe, Courses & LMS, Directory & Listings, Podcast & Audio), **29 Native Blocks**, and **7 One-Click Section Presets**.
  - **14 Real Global Mobile Device Viewports** (Galaxy A55/A56, Budget 360dp, Redmi Note 14/15, Xiaomi 15/16, Pixel 10/11 & Galaxy S25/S26, OnePlus/OPPO, Nothing Phone (3), Galaxy S25/S26 Ultra, iPhone SE/16e/17 Pro/Pro Max, Galaxy Z Fold, Mini Tablet) plus a **Custom Device Builder** saved locally, live Light/Dark device toggle, and interactive Play Mode.
  - **1-Click Local SleekLocal Press Pairing & Connection Doctor:** Auto-detects local `SleekLocal Press` WordPress sites offline or inspects any live WordPress/WooCommerce URL via `/wp-json/wp/v2/` and WooCommerce Store API (`/wp-json/wc/store/v1/`).
  - **Real On-Demand Expo Go LAN QR Preview:** Spawns an incremental Expo Metro session inside an isolated Windows Job Object only when requested, with debounced hot-sync, clean cache restart (preserving `node_modules`), ANSI-stripped redacted logs, and instant stop returning to `0 MB` Node RAM.
- **Clean Expo SDK 58 Export, MIT WordPress Bridge & 2026 Store Pre-Flight:**
  - Selective modular **React Native + Expo SDK 58** TypeScript export (Expo Router, React Native StyleSheet + typed theme tokens, `GutenbergRenderer`, `OfflineReader`, `.well-known` Universal Links / App Links, hash-protected re-export, `AGENTS.md`, and 4 lean agent skills) with 0 unused packages bundled.
  - Hardened **MIT WordPress Bridge (`sleeklocal-press2app-bridge.zip`)** generator + 1-click install into local SleekLocal Press sites, enforcing **0 embedded WooCommerce `ck_`/`cs_` admin keys**.
  - **16-Point 2026 Apple App Store & Google Play Pre-Flight Gate** (covering Android API 36, iOS SDK, opaque 1024×1024 icons, in-app account deletion, digital goods IAP rules, UGC moderation, and security checks).
  - Pure-Go Catmull-Rom custom app icon resizer (opaque 1024×1024 Apple PNG + 66% safe-zone Android Adaptive icon + splash + favicon) and **TrueType Styled Store Preview Mockup Pack** (Apple 6.9" `1320×2868`, Google Play Phone `1080×1920`, Play Feature Graphic `1024×500`, opaque 24-bit RGB).
- **Throttled Local Android CLI Builder:**
  - `internal/androidbuild` toolchain detector (`JDK 17+`, `Android SDK API 36` including portable `<HOME>\runtimes\android-sdk`, `Node.js`) and Windows Job Object build supervisor running local Gradle (`.apk` / `.aab` / quick Debug `.apk`; first build downloads npm/Gradle dependencies) at `BELOW_NORMAL` CPU priority with `-Xmx1536m`, `--max-workers=1`, `--no-daemon`, in-memory `ORG_GRADLE_PROJECT_*` release signing, live redacted log streaming, and race-free Cancel Build (`0` orphaned processes).
  - Exposed across `3. Publish -> Android` (2-column Cloud + Local Bento), `slpress2app android <check|build|status|cancel>`, and MCP tools.
- **Built-In BYOK AI Helper & 31 Typed MCP Tools:**
  - Optional BYOK AI Helper supporting **Google Gemini, OpenAI, Anthropic, and local Ollama** with DPAPI-encrypted key storage, Plan/Build modes, 1-Click Fix Error with AI, automatic pre-edit snapshots, and app/screen **AI Lock**.
  - **31 typed MCP tools** over `slpress2app mcp` with 1-click auto-configuration (and `.bak` safety backups) for Antigravity, Claude Code, Cursor, VS Code, Windsurf, and Codex.
- **Signed GitHub Releases Updater:**
  - Dual-key Ed25519 Minisign release signing (`tools/sign-manifest`) and verification (`SHA256SUMS.txt.minisig`) supporting Stable and Beta channels with 6-hour caching and quiet offline fallback.
