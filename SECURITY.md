# Security Policy

SleekLocal Press2App protects local WordPress-to-mobile development, exported React Native apps, and AI coding assistant workflows with OS-level Windows controls and explicit security boundaries.

### Security in Plain English
- **Your store's admin keys never go into your mobile app:** Exported apps never store WooCommerce admin keys (`ck_`/`cs_`). Customer sign-in and checkout use short-lived, single-use tokens through the free companion WordPress plugin.
- **Optional AI keys stay locked on your PC:** Visual editing works 100% offline with zero keys. Any API keys you choose to save are encrypted by Windows for your user account only and automatically masked (`«hidden»`) in logs.
- **Verified downloads &amp; safe background builds:** Every official release is cryptographically signed with Ed25519 keys, and background phone previews or Android builds stop cleanly with zero leftover processes.

## Supported Versions

| Version | Supported |
|---|---|
| `0.1.x` | Supported |

## Reporting a Vulnerability

Please do not report security vulnerabilities in public GitHub Issues.

Report vulnerabilities privately through either channel:

1. **GitHub Private Security Advisories (Preferred):**
   https://github.com/SleekEngine/sleeklocal-press2app/security/advisories/new
2. **Email:** `hello@sleeklocal.com`

Include reproduction steps, affected version (`slpress2app version`), Windows version, and potential impact.

---

## Security Architecture & Honest Boundaries

### 1. Zero Embedded WooCommerce Admin Keys (`0` `ck_`/`cs_`)
- SleekLocal Press2App **never** embeds WooCommerce REST Admin API consumer keys (`ck_...`) or secrets (`cs_...`) inside exported mobile applications or project configurations.
- Both the DPAPI vault and the Expo exporter actively reject any WooCommerce `ck_`/`cs_` credential patterns.
- Public catalog browsing uses `/wp-json/wp/v2/` and the WooCommerce Store API (`/wp-json/wc/store/v1/`).
- Authenticated mobile actions (customer login, cart/checkout handoff, SKU lookup, verified product reviews, and App-Only Mode) route through the companion **MIT-licensed WordPress Bridge plugin (`sleeklocal-press2app-bridge.zip`)**, which issues short-lived HS256 JWT access tokens, rotating refresh tokens (with AES-256-GCM/libsodium encrypted per-user refresh grace storage and zero plaintext tokens in `wp_options`), and 60-second single-use checkout handoff tokens.
- Checkout thank-you bridges validate WooCommerce `order_key` and customer ownership before emitting completion events, product review verification (`wc_customer_bought_product`) runs strictly for authenticated users (preventing forged verified-buyer flags or purchase-history probing by guests), and public cacheable catalog routes check `post_password` statelessly without depending on cookies.

### 2. Encrypted Local BYOK AI Key Vault (Windows DPAPI)
- Built-in AI Helper API keys (**Google Gemini, OpenAI, Anthropic, OpenRouter, DeepSeek, xAI, Mistral AI, Qwen**, optional local **Ollama / LM Studio**, and **Custom OpenAI-compatible providers**) are completely optional. Visual app design, offline preview, and Expo SDK 58 export work 100% without any API key.
- Any saved key or custom endpoint credential is encrypted on disk at `<SLPRESS2APP_HOME>\secrets.dpapi` using Windows DPAPI (`CryptProtectData`, bound to the current Windows user account).
- Custom AI Provider URLs enforce `https://` and an API key for remote servers (permitting `http://` and optional keyless access strictly for local loopback `127.0.0.1` / `localhost` servers such as LM Studio or Jan), reject embedded credentials in URLs, and block link-local / cloud metadata SSRF addresses (`169.254.169.254`, `metadata.google.internal`).
- Secret values are never returned over IPC, CLI, or MCP (`secret_status` returns masked status only across all 11 AI providers).
- CLI, MCP responses, live preview logs, and local Android build logs pass through a redaction layer replacing API keys (including `sk-`, `sk-ant-`, `sk-or-`, `xai-`, `AIza`, `gsk_`, `expo_`), JWTs, bearer tokens, WooCommerce `ck_`/`cs_` keys, and password assignments with `«hidden»`.

### 3. Protected Workspace ACLs, Named Pipe IPC &amp; Safe File Handling
- `slpress2app init` and `slpress2appd` enforce a user-only protected Windows DACL on `<SLPRESS2APP_HOME>` (`D:P(A;OICI;FA;;;<userSID>)(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)`), stripping inherited broad permissions on non-system NTFS drives.
- The daemon Named Pipe is scoped per Windows user SID (`\\.\pipe\sleeklocal-press2app-daemon-<sid-hash>`) and uses `PIPE_REJECT_REMOTE_CLIENTS`, `FILE_FLAG_FIRST_PIPE_INSTANCE`, and a user-only DACL, accepting only a fixed allowlist of typed RPC operations (never arbitrary shell execution).
- Export paths, media imports, keystore paths, and `google-services.json` inputs reject drive roots, UNC paths (`\\server\share`), Windows device paths (`\\?\`, `\\.\`), symlinks, control characters, and Windows system directories (`C:\Windows`, `C:\Program Files`, `C:\ProgramData`). `google-services.json` is strictly validated for `.json` extension, size cap, Firebase structure, and zero embedded secrets before export.
- Saving or exporting a Custom Starter Kit (`.p2akit.json`) strips private WordPress URLs, credentials, and keys before writing the shareable kit file.

### 4. AI Lock & Pre-Edit Snapshots (Honest Threat Model)
- Every AI-initiated edit (via Built-In AI Helper or MCP) creates an automatic restorable snapshot first.
- Marking an app, screen, or block **AI Locked** blocks mutating MCP/AI operations (validated sequentially across multi-op batches and insertion positions) and non-Studio app/snapshot deletions (`PROTECTED_APP_BLOCKED` / `PROTECTED_SCREEN_BLOCKED`).
- MCP agents cannot disable AI Lock (`app_lock(locked=false)` is refused over MCP; CLI unlock/delete requires an interactive console TTY and explicit typed `<slug>` confirmation, or unlocking directly in the Studio UI).
- **Honest limitation:** Because local CLI tools and external AI coding editors run under your Windows user account, AI Lock is a guardrail against accidental or automated edits, not an OS sandbox against a malicious process running as the same user. Keep regular snapshots and Git commits of exported code.

### 5. Process Isolation & Throttled Subprocesses
- Optional live Expo Go LAN QR previews and local Android CLI Gradle builds each run inside dedicated Windows Job Objects configured with `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`.
- Local Android CLI builds additionally enforce `BELOW_NORMAL_PRIORITY_CLASS`, single-worker Gradle execution (`--max-workers=1 --no-daemon`), and `-Xmx1536m` heap caps, passing release keystore passwords strictly via in-memory `ORG_GRADLE_PROJECT_*` environment variables (zero plaintext passwords written to `gradle.properties`). Stopping a preview, canceling a build, or closing the daemon terminates the entire child process tree cleanly.

### 6. Signed Releases & CI Isolation
- Release checksums (`SHA256SUMS.txt`) are signed with Ed25519 Minisign (`SHA256SUMS.txt.minisig`) and verified against **two embedded public keys** (current + spare rotation key) in `internal/updater/minisign.go` before staging any update.
- Embedded Minisign public keys for manual verification (`minisign -Vm SHA256SUMS.txt -P <key>`):
  - **Current (`current`):** `RWS4xO9Ldjod1Un16UtaZYbgCcsA5TwskG1n8a2drOX8KvCS/j3XujGz`
  - **Spare rotation (`spare`):** `RWT0GFw/FjJib0XOB6ozO8pQrNz2bZdGTmAalwyuwwULWm86axuRGn5c`
- GitHub Actions release workflows fail closed if `SLEEK_MINISIGN_KEY` is missing, pin third-party actions by full commit SHA, and isolate release signing in a dedicated job with no third-party package installers.
