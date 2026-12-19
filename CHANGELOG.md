# Changelog

All notable changes to **SleekLocal Press2App** are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and SleekLocal Press2App uses [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [0.1.0] - 2026-12-19 - Initial Public Release

### Highlights (Plain English)
- **Visual Mobile App Studio for Windows:** Design native iOS &amp; Android apps for your WordPress or WooCommerce site visually with **10 Starter Kits**, **29 Native Blocks**, **7 Section Presets**, Light/Dark modes, and **14 Real Phone &amp; Tablet Previews** (plus Custom Devices) — no coding or monthly subscription required.
- **Lightweight on 8 GB Laptops:** Runs at **~90 MB RAM** while designing (no heavy emulators or Node servers running in the background) and drops to **0 MB UI RAM** when closed.
- **Live WordPress &amp; Local `SleekLocal Press` Connection:** Connect any live WordPress site or pair offline with local `SleekLocal Press` sites in 1 click, with a plain-English **Connection Doctor** (including Plain permalink detection).
- **Free Companion WordPress Plugin (`sleeklocal-press2app-bridge.zip`):** Unlocks customer sign-in, seamless WooCommerce Classic &amp; Block Checkout (supporting 100% of payment gateways and coupons), order history &amp; 1-tap re-order, barcode search, WP-Admin Contact Inquiries inbox, content moderation, and App-Only Mode — with **zero admin API keys stored inside your app**.
- **Scan QR to Preview on Your Phone:** Launch an on-demand Wi-Fi QR preview with Expo Go and live Hot-Sync reloads, stopping back to `0 MB` Node memory when done.
- **100% Code Ownership &amp; Flexible Builds:** Exports clean **React Native + Expo SDK 58** TypeScript projects (only bundling modules you enable, preserving custom edits &amp; added packages on re-export), ready for **Free Cloud Builds (iOS &amp; Android via GitHub Actions / Expo EAS)** or **PC-Safe Local Android `.apk`/`.aab` Builds**.
- **Store Readiness &amp; Assets:** Includes a **16-Point 2026 Apple &amp; Google Play Readiness Checklist**, automatic sharp app icon resizer (iOS, Android Adaptive, splash, favicon), and live-catalog Styled Store Preview Mockups (`1320×2868`, `1080×1920`, `1024×500`).
- **Optional AI &amp; Editor Automation:** Works 100% offline without AI, with optional Windows-encrypted AI keys (Gemini, OpenAI, Anthropic, local Ollama) and 1-click MCP setup (**31 typed tools**) for Antigravity, Claude Code, Cursor, VS Code, Windsurf, and Codex.

### Technical &amp; Packaging Notes
- **3-Binary `CGO_ENABLED=0` Go Architecture:** `slpress2app.exe` (thin CLI + stdio MCP, 0 SQLite), `slpress2app-desktop.exe` (thin Wails v2 + WebView2 Studio, 0 SQLite), and `slpress2appd.exe` (pure-Go `modernc.org/sqlite` state owner, Windows DPAPI vault, Job Object supervisor, user-SID Named Pipe IPC).
- **Modular Codebase:** Clean modular architecture across Go packages, WordPress Bridge `includes/*.php` modules, and React/TypeScript/CSS components (all production files `<= 950` lines).
- **Zero-Admin Per-User Windows Installer &amp; Signed Updates:** Inno Setup 6 `.exe` installer (~9.4 MB) + portable `.zip` (~15.0 MB), with dual-key Ed25519 Minisign release verification (`SHA256SUMS.txt.minisig`).
