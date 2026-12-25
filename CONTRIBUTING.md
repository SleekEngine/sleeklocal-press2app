# Contributing to SleekLocal Press2App

Thanks for helping improve **SleekLocal Press2App**. Contributions across Go backend code, the React/TypeScript Studio UI, Expo SDK 58 export templates, the WordPress Bridge plugin, testing, and documentation are welcome.

All pull requests require passing CI checks before merging.

---

## Prerequisites

- **Go 1.27+** (`CGO_ENABLED=0`; no GCC or Visual Studio C++ Build Tools required)
- **Node.js 24 LTS** (for building the embedded Studio frontend bundle in `cmd/slpress2app-desktop/frontend`)
- **Windows 10 or 11 (64-bit)** with Microsoft Edge WebView2 Runtime (built into Windows 11 and modern Windows 10)
- **Inno Setup 6** (optional; only needed to compile the per-user `.exe` installer via `packaging/build-release.ps1`)

---

## Core Architecture Rules

Keep these invariants intact in every pull request:

1. **Pure Go (`CGO_ENABLED=0`):** Do not introduce CGO dependencies. Use pure-Go SQLite (`modernc.org/sqlite`) and pure-Go Win32 syscalls (`golang.org/x/sys/windows`).
2. **Strict Thin-Client Split (`0` SQLite outside `slpress2appd`):**
   - `cmd/slpress2app` (`slpress2app.exe`) must never import `modernc.org/sqlite` or `internal/state`.
   - `cmd/slpress2app-desktop` (`slpress2app-desktop.exe`) must never import `modernc.org/sqlite` or `internal/state`.
   - Only `cmd/slpress2appd` (`slpress2appd.exe`) opens `state.db` and supervises background processes.
   - This boundary is verified automatically by unit tests and `.github/workflows/ci.yml`.
3. **Zero-Node Design Mode:** Never launch Node.js, Metro, or Gradle during visual editing. Keep live Studio private working set RAM lean (`< 110 MB` Idle Home and `< 135 MB` Active Design even across multi-app switching, across Studio + WebView2 + daemon).
4. **Clean `C:` Drive:** Anchor all caches, WebView2 data, logs, Gradle/Android caches, projects, and exports inside `<SLPRESS2APP_HOME>`. Only `%LOCALAPPDATA%\SleekLocal\Press2App\home.toml` belongs on `C:`.
5. **Security Boundaries:** Never embed WooCommerce `ck_`/`cs_` admin keys in exported apps, preserve DPAPI key encryption, Custom AI Provider HTTPS/SSRF validation (`ValidateCustomProviderURL`), strict path validation, and output redaction (`«hidden»`), and never allow MCP agents to unlock AI-Locked apps.
6. **Modular File Discipline:** Keep production source files cohesive and cleanly modularized by responsibility across Go packages, WordPress Bridge PHP `includes/`, React/TypeScript components, and CSS stylesheets so both human contributors and AI coding agents can read, test, and maintain any module safely.
7. **Clean Hygiene:** Never commit private signing keys, compiled binaries, `.syso` files, personal machine paths, or `.local/` files.

---

## Local Development Workflow

```powershell
# 1. Build the Studio frontend bundle
Push-Location cmd/slpress2app-desktop/frontend
npm ci
npm run build
Pop-Location

# 2. Run static analysis and all unit tests (CGO_ENABLED=0)
$env:CGO_ENABLED = "0"
go vet ./...
go test -count=1 ./...

# 3. Generate Windows PE .syso resources (gitignored) and build all 3 binaries
go run ./tools/gen-syso -version 0.1.0-dev
go build -trimpath -ldflags="-s -w -X main.Version=0.1.0-dev" -o .local/dev-bin/slpress2app.exe ./cmd/slpress2app
go build -trimpath -ldflags="-H=windowsgui -s -w -X main.Version=0.1.0-dev" -o .local/dev-bin/slpress2appd.exe ./cmd/slpress2appd
go build -tags "desktop,production" -trimpath -ldflags="-H=windowsgui -s -w -X main.Version=0.1.0-dev" -o .local/dev-bin/slpress2app-desktop.exe ./cmd/slpress2app-desktop

# 4. Clean generated .syso files before committing
go run ./tools/gen-syso -clean
```

To build a full local release package (output written to gitignored `.local/release/v0.1.0/`):

```powershell
./packaging/build-release.ps1 -Version 0.1.0
```

---

## Pull Request Checklist

- [ ] `npm run build` succeeds cleanly in `cmd/slpress2app-desktop/frontend`
- [ ] `go vet ./...` and `go test -count=1 ./...` pass with `CGO_ENABLED=0`
- [ ] All WordPress Companion Plugin PHP files (`9` files) under `internal/bridgegen/assets/sleeklocal-press2app-bridge/` pass `php -n -l` with 0 syntax errors
- [ ] `cmd/slpress2app` and `cmd/slpress2app-desktop` retain `0` `modernc.org/sqlite` or `internal/state` dependencies
- [ ] No `.syso` files, `.exe` binaries, private keys, or `.local/` files are tracked in Git
- [ ] UI changes have been checked in both Light Mode and Dark Mode on Windows
- [ ] `README.md`, `CHANGELOG.md`, and `SECURITY.md` stay in sync when adding CLI commands, MCP tools, AI providers, or security boundaries

---

## License

By contributing to SleekLocal Press2App, you agree that your contributions are licensed under the **MIT License** (`LICENSE`).
