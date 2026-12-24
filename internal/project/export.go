package project

import (
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"image/color"
	"io/fs"
	"net"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

//go:embed assets/studio/*.jpg
var studioPhotoFS embed.FS

// PublicAppConfig is the sanitized runtime configuration bundled into src/config/app-schema.json.
// It NEVER includes local Windows paths, last_exported_dir, press_slug, ios_team_id, or developer metadata.
type PublicAppConfig struct {
	Slug          string                 `json:"slug"`
	Name          string                 `json:"name"`
	StarterKit    string                 `json:"starter_kit"`
	Theme         ThemeConfig            `json:"theme"`
	Source        PublicSourceConfig     `json:"source"`
	Widgets       PublicWidgetConfig     `json:"widgets"`
	Compliance    PublicComplianceConfig `json:"compliance"`
	BottomTabs    []BottomTab            `json:"bottom_tabs"`
	Screens       []Screen               `json:"screens"`
	SystemScreens SystemScreensConfig    `json:"system_screens"`
}

type PublicComplianceConfig struct {
	EnableGDPRConsent      bool   `json:"enable_gdpr_consent"`
	EnableCCPAOptOut       bool   `json:"enable_ccpa_opt_out"`
	EnableDPDPNotice       bool   `json:"enable_dpdp_notice"`
	EnableCrossAppTracking bool   `json:"enable_cross_app_tracking"`
	AudienceAgeRating      string `json:"audience_age_rating"`
}

type PublicSourceConfig struct {
	Mode     string `json:"mode"`
	WPURL    string `json:"wp_url"`
	SiteName string `json:"site_name"`
}

type PublicWidgetConfig struct {
	FreeShippingThreshold float64 `json:"free_shipping_threshold"`
	SupportWhatsApp       string  `json:"support_whatsapp"`
	SupportPhone          string  `json:"support_phone"`
	SupportEmail          string  `json:"support_email"`
	SupportChatURL        string  `json:"support_chat_url,omitempty"`
}

var (
	supportPhoneRe = regexp.MustCompile(`^[+\d\s().-]{7,20}$`)
	supportEmailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)
)

func sanitizeSupportPhone(raw string) string {
	s := strings.TrimSpace(raw)
	if !supportPhoneRe.MatchString(s) {
		return ""
	}
	digits := 0
	for _, r := range s {
		if r >= '0' && r <= '9' {
			digits++
		}
	}
	if digits < 7 {
		return ""
	}
	return s
}

func sanitizeSupportEmail(raw string) string {
	s := strings.TrimSpace(raw)
	if !supportEmailRe.MatchString(s) || strings.ContainsAny(s, "<>\"'`") {
		return ""
	}
	return s
}

func sanitizeSupportChatURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" || strings.ContainsAny(s, "<>\"'`\r\n") {
		return ""
	}
	if err := validateSafeOptionalURL(s, "publish.support_chat_url"); err != nil {
		return ""
	}
	return s
}

func buildPublicAppConfig(proj AppProject) PublicAppConfig {
	threshold := proj.Publish.FreeShippingThreshold
	if threshold == 0 {
		threshold = 75
	}
	normTheme := NormalizeThemeConfig(proj.Theme)
	if normTheme.DrawerEnabled && len(normTheme.DrawerItems) == 0 {
		normTheme.DrawerItems = DefaultDrawerItems(proj)
	}
	return PublicAppConfig{
		Slug:       proj.Slug,
		Name:       proj.Name,
		StarterKit: proj.StarterKit,
		Theme:      normTheme,
		Source: PublicSourceConfig{
			Mode:     proj.Source.Mode,
			WPURL:    proj.Source.WPURL,
			SiteName: proj.Source.SiteName,
		},
		Widgets: PublicWidgetConfig{
			FreeShippingThreshold: threshold,
			SupportWhatsApp:       sanitizeSupportPhone(proj.Publish.SupportWhatsApp),
			SupportPhone:          sanitizeSupportPhone(proj.Publish.SupportPhone),
			SupportEmail:          sanitizeSupportEmail(proj.Publish.SupportEmail),
			SupportChatURL:        sanitizeSupportChatURL(proj.Publish.SupportChatURL),
		},
		Compliance: PublicComplianceConfig{
			EnableGDPRConsent:      proj.Publish.EnableGDPRConsent,
			EnableCCPAOptOut:       proj.Publish.EnableCCPAOptOut,
			EnableDPDPNotice:       proj.Publish.EnableDPDPNotice,
			EnableCrossAppTracking: proj.Publish.EnableCrossAppTracking && NormalizeAudienceAgeRating(proj.Publish.AudienceAgeRating) != "family_kids",
			AudienceAgeRating:      NormalizeAudienceAgeRating(proj.Publish.AudienceAgeRating),
		},
		BottomTabs:    proj.BottomTabs,
		Screens:       proj.Screens,
		SystemScreens: NormalizeSystemScreensConfig(proj.SystemScreens, proj),
	}
}

var javaKotlinReservedSegments = map[string]bool{
	"abstract": true, "as": true, "assert": true, "boolean": true, "break": true,
	"byte": true, "case": true, "catch": true, "char": true, "class": true,
	"const": true, "continue": true, "default": true, "do": true, "double": true,
	"else": true, "enum": true, "extends": true, "false": true, "final": true,
	"finally": true, "float": true, "for": true, "fun": true, "goto": true,
	"if": true, "implements": true, "import": true, "in": true, "instanceof": true,
	"int": true, "interface": true, "is": true, "long": true, "native": true,
	"new": true, "null": true, "object": true, "package": true, "private": true,
	"protected": true, "public": true, "return": true, "short": true, "static": true,
	"strictfp": true, "super": true, "switch": true, "synchronized": true, "this": true,
	"throw": true, "throws": true, "transient": true, "true": true, "try": true,
	"typealias": true, "typeof": true, "val": true, "var": true, "void": true,
	"volatile": true, "when": true, "while": true,
}

// DeriveBundleIDFromDomain derives a globally unique reverse-DNS Bundle ID from a connected WordPress domain
// (e.g. https://shop.acme.com -> com.acme.shop.app, https://mystore.in -> appin.mystore.app).
// Falls back to SanitizeBundleID("", fallbackSlug) for empty, IP, or localhost/.test dev URLs.
func DeriveBundleIDFromDomain(rawURL, fallbackSlug string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Hostname() == "" {
		return SanitizeBundleID("", fallbackSlug)
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	host = strings.TrimRight(host, ".")
	host = strings.TrimPrefix(host, "www.")
	if host == "" || net.ParseIP(host) != nil {
		return SanitizeBundleID("", fallbackSlug)
	}
	if host == "localhost" || strings.HasSuffix(host, ".test") || strings.HasSuffix(host, ".local") {
		return SanitizeBundleID("", fallbackSlug)
	}
	labels := strings.Split(host, ".")
	if len(labels) < 2 {
		return SanitizeBundleID("", fallbackSlug)
	}
	// Reverse domain labels: shop.acme.com -> com.acme.shop.app
	rev := make([]string, 0, len(labels)+1)
	for i := len(labels) - 1; i >= 0; i-- {
		if strings.TrimSpace(labels[i]) != "" {
			rev = append(rev, labels[i])
		}
	}
	rev = append(rev, "app")
	return SanitizeBundleID(strings.Join(rev, "."), fallbackSlug)
}

// SanitizeBundleID guarantees a valid Android/iOS reverse-DNS bundle identifier
// (lowercase letters/digits/underscores, letter-leading, no Java/Kotlin reserved keywords).
func SanitizeBundleID(raw, fallbackSlug string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		s = "com.sleeklocal." + strings.ReplaceAll(fallbackSlug, "-", "")
	}
	parts := strings.Split(s, ".")
	clean := make([]string, 0, len(parts))
	for _, seg := range parts {
		var b strings.Builder
		for _, r := range strings.ToLower(strings.TrimSpace(seg)) {
			if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' {
				b.WriteRune(r)
			}
		}
		tok := strings.TrimLeft(b.String(), "_")
		if tok == "" {
			continue
		}
		if tok[0] >= '0' && tok[0] <= '9' {
			tok = "a" + tok
		}
		if javaKotlinReservedSegments[tok] {
			tok = "app" + tok
		}
		clean = append(clean, tok)
	}
	if len(clean) < 2 {
		slugTok := strings.TrimLeft(strings.ToLower(sanitizeIdent(fallbackSlug)), "_")
		if slugTok == "" || (slugTok[0] >= '0' && slugTok[0] <= '9') || javaKotlinReservedSegments[slugTok] {
			slugTok = "app" + slugTok
		}
		return "com.sleeklocal." + slugTok
	}
	return strings.Join(clean, ".")
}

func mapUserInterfaceStyle(mode string) string {
	switch strings.ToLower(strings.TrimSpace(mode)) {
	case "light":
		return "light"
	case "dark":
		return "dark"
	default:
		// Expo app.json accepts "light", "dark", or "automatic" (NOT "system").
		return "automatic"
	}
}

func extractPublicHost(rawURL string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || !strings.EqualFold(u.Scheme, "https") {
		return ""
	}
	return strings.ToLower(u.Hostname())
}


type ExportResult struct {
	Slug           string          `json:"slug"`
	OutputDir      string          `json:"output_dir"`
	FilesWritten   []string        `json:"files_written"`
	PreservedFiles []string        `json:"preserved_files,omitempty"`
	Logs           []string        `json:"logs"`
	IncludesCI     bool            `json:"includes_ci"`
	IncludesEAS    bool            `json:"includes_eas"`
	SecurityCheck  string          `json:"security_check"`
	Manifest       ModularManifest `json:"manifest"`
	ExportedAt     string          `json:"exported_at"`
}

// ExportMarkerFile marks an exported Press2App Expo directory so re-exports can safely overwrite it
// while preserving user/AI-customized files via SHA-256 hash tracking.
const ExportMarkerFile = ".press2app-export.json"

type exportMarkerMeta struct {
	Generator  string            `json:"generator"`
	Slug       string            `json:"slug"`
	ExportedAt string            `json:"exported_at"`
	FileHashes map[string]string `json:"file_hashes,omitempty"`
}

func sha256HexBytes(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func loadExportMarkerHashes(outDir string) map[string]string {
	raw, err := os.ReadFile(filepath.Join(outDir, ExportMarkerFile))
	if err != nil {
		return map[string]string{}
	}
	var meta exportMarkerMeta
	if json.Unmarshal(raw, &meta) != nil || meta.FileHashes == nil {
		return map[string]string{}
	}
	return meta.FileHashes
}

func checkSafeExportTarget(outDir string) error {
	entries, err := os.ReadDir(outDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return err
	}
	if len(entries) == 0 {
		return nil
	}
	if len(entries) == 1 && entries[0].IsDir() && strings.EqualFold(entries[0].Name(), "store-screenshots") {
		return nil
	}
	if _, err := os.Stat(filepath.Join(outDir, ExportMarkerFile)); err == nil {
		return nil
	}
	if raw, err := os.ReadFile(filepath.Join(outDir, "app.json")); err == nil {
		lower := strings.ToLower(string(raw))
		if strings.Contains(lower, "press2app") || strings.Contains(lower, "sleeklocal") {
			return nil
		}
	}
	return ipc.NewError(
		ipc.CodeInvalidArgument,
		fmt.Sprintf("Refusing to overwrite non-empty foreign directory %q.", outDir),
		"Pick an empty folder or a folder previously exported by SleekLocal Press2App.",
		false,
	)
}

// ExportExpoProject writes a clean, 100% owned React Native + Expo SDK 58 TypeScript project
// with selective modular dependencies (0 unused packages), multi-harness AGENTS.md + 4 lean skills,
// native GutenbergRenderer, optional 3,000-char TTS, OfflineReader, Store Compliance screens, and
// server_files/.well-known/ Universal Links / App Links.
func (m *Manager) ExportExpoProject(p ipc.ExportExpoParams) (ExportResult, error) {
	proj, err := m.Load(p.Slug)
	if err != nil {
		return ExportResult{}, err
	}
	if err := ValidateProject(&proj); err != nil {
		return ExportResult{}, err
	}

	outDir := strings.TrimSpace(p.OutputDir)
	if outDir == "" {
		outDir = filepath.Join(m.exportsDir, proj.Slug+"-expo")
	} else {
		validDir, vErr := config.ValidateExportDir(outDir)
		if vErr != nil {
			return ExportResult{}, vErr
		}
		outDir = validDir
	}
	if err := checkSafeExportTarget(outDir); err != nil {
		return ExportResult{}, err
	}

	flags := ResolveFeatureFlags(proj)
	manifest := ComputeExportManifest(proj)

	logs := []string{
		fmt.Sprintf("Preparing selective Expo SDK %s TypeScript export for %q...", TargetExpoSDK, proj.Name),
		fmt.Sprintf("Target directory: %s", outDir),
		fmt.Sprintf("Selective modules: %d included, %d unused packages omitted (TTS=%t, Barcode=%t, Biometric=%t).",
			manifest.TotalDependencies, len(manifest.OmittedModules), flags.EnableTTS, flags.EnableBarcode, flags.EnableBiometric),
	}

	dirs := []string{
		outDir,
		filepath.Join(outDir, "src", "app"),
		filepath.Join(outDir, "src", "app", "(tabs)"),
		filepath.Join(outDir, "src", "app", "product"),
		filepath.Join(outDir, "src", "app", "post"),
		filepath.Join(outDir, "src", "app", "account"),
		filepath.Join(outDir, "src", "app", "account", "order"),
		filepath.Join(outDir, "src", "app", "legal"),
		filepath.Join(outDir, "src", "app", "custom"),
		filepath.Join(outDir, "src", "screens"),
		filepath.Join(outDir, "src", "components"),
		filepath.Join(outDir, "src", "theme"),
		filepath.Join(outDir, "src", "hooks"),
		filepath.Join(outDir, "src", "config"),
		filepath.Join(outDir, "src", "core", "api"),
		filepath.Join(outDir, "src", "core", "utils"),
		filepath.Join(outDir, "src", "core", "state"),
		filepath.Join(outDir, "src", "core", "components"),
		filepath.Join(outDir, "src", "core", "storage"),
		filepath.Join(outDir, "src", "core", "compliance"),
		filepath.Join(outDir, "server_files", ".well-known"),
		filepath.Join(outDir, ".claude"),
		filepath.Join(outDir, ".agents", "skills"),
		filepath.Join(outDir, "assets"),
		filepath.Join(outDir, "assets", "studio"),
	}
	if p.IncludeCI {
		dirs = append(dirs, filepath.Join(outDir, ".github", "workflows"))
	}
	for _, d := range dirs {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return ExportResult{}, err
		}
	}

	prevHashes := loadExportMarkerHashes(outDir)
	nextHashes := map[string]string{}
	backupStamp := time.Now().UTC().Format("20060102-150405")
	filesWritten := []string{}
	preservedFiles := []string{}

	writeText := func(relPath, content string) error {
		if ipc.ContainsAnySecret(content) {
			return ipc.NewError(ipc.CodeSecretRejected, "Security check blocked export: detected an API key, token, or WooCommerce secret.", "Remove any private keys or admin secrets before exporting.", false)
		}
		full := filepath.Join(outDir, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		newBytes := []byte(content)
		newHash := sha256HexBytes(newBytes)

		// Preserve customized user/AI files on re-export!
		if relPath != ExportMarkerFile {
			if prevHash, tracked := prevHashes[relPath]; tracked && prevHash != "" {
				if existingBytes, rErr := os.ReadFile(full); rErr == nil {
					diskHash := sha256HexBytes(existingBytes)
					if diskHash != prevHash {
						// User/AI modified this file since last export — preserve it untouched and write new template to backup folder.
						preservedFiles = append(preservedFiles, relPath)
						nextHashes[relPath] = prevHash
						if diskHash != newHash {
							backupPath := filepath.Join(outDir, ".press2app-backup", backupStamp, filepath.FromSlash(relPath))
							if err := os.MkdirAll(filepath.Dir(backupPath), 0o755); err == nil {
								_ = os.WriteFile(backupPath, newBytes, 0o644)
							}
						}
						logs = append(logs, fmt.Sprintf("Preserved customized file %s (new template saved in .press2app-backup/%s/).", relPath, backupStamp))
						return nil
					}
				}
			}
		}

		if err := os.WriteFile(full, newBytes, 0o644); err != nil {
			return err
		}
		filesWritten = append(filesWritten, relPath)
		if relPath != ExportMarkerFile {
			nextHashes[relPath] = newHash
		}
		return nil
	}

	// 1. Selective package.json with JSON-aware dependency merging on re-export so user-added npm packages are preserved
	// while Press2App keeps required Expo SDK 58 dependencies up to date.
	depsMap := map[string]string{}
	for _, d := range manifest.Dependencies {
		depsMap[d.Name] = d.Version
	}
	devDepsMap := map[string]string{
		"@types/react": "~19.3.0",
		"typescript":   "~6.0.3",
	}
	scriptsMap := map[string]string{
		"start":     "expo start",
		"android":   "expo start --android",
		"ios":       "expo start --ios",
		"web":       "expo start --web",
		"typecheck": "tsc --noEmit",
	}
	pkgObj := map[string]any{
		"name":            proj.Slug,
		"version":         nonEmpty(proj.Publish.Version, "1.0.0"),
		"private":         true,
		"main":            "expo-router/entry",
		"scripts":         scriptsMap,
		"dependencies":    depsMap,
		"devDependencies": devDepsMap,
	}
	pkgPath := filepath.Join(outDir, "package.json")
	if existingPkgRaw, rErr := os.ReadFile(pkgPath); rErr == nil {
		cleanedRaw := bytes.TrimPrefix(existingPkgRaw, []byte{0xEF, 0xBB, 0xBF})
		var existingPkg map[string]any
		if json.Unmarshal(cleanedRaw, &existingPkg) == nil && existingPkg != nil {
			if existingDeps, ok := existingPkg["dependencies"].(map[string]any); ok {
				mergedDeps := map[string]string{}
				for k, v := range existingDeps {
					if s, ok := v.(string); ok {
						mergedDeps[k] = s
					}
				}
				for k, v := range depsMap {
					mergedDeps[k] = v
				}
				existingPkg["dependencies"] = mergedDeps
			} else {
				existingPkg["dependencies"] = depsMap
			}
			if existingDevDeps, ok := existingPkg["devDependencies"].(map[string]any); ok {
				mergedDev := map[string]string{}
				for k, v := range existingDevDeps {
					if s, ok := v.(string); ok {
						mergedDev[k] = s
					}
				}
				for k, v := range devDepsMap {
					mergedDev[k] = v
				}
				existingPkg["devDependencies"] = mergedDev
			} else {
				existingPkg["devDependencies"] = devDepsMap
			}
			if existingScripts, ok := existingPkg["scripts"].(map[string]any); ok {
				for k, v := range scriptsMap {
					if _, exists := existingScripts[k]; !exists {
						existingScripts[k] = v
					}
				}
			} else {
				existingPkg["scripts"] = scriptsMap
			}
			existingPkg["version"] = nonEmpty(proj.Publish.Version, "1.0.0")
			pkgObj = existingPkg
			logs = append(logs, "Merged required Expo SDK 58 dependencies into existing package.json while preserving custom packages.")
		} else {
			backupPath := filepath.Join(outDir, ".press2app-backup", backupStamp, "package.json")
			if mkErr := os.MkdirAll(filepath.Dir(backupPath), 0o755); mkErr == nil {
				_ = os.WriteFile(backupPath, existingPkgRaw, 0o644)
			}
			logs = append(logs, fmt.Sprintf("Backed up unreadable package.json to .press2app-backup/%s/package.json and regenerated a clean manifest.", backupStamp))
		}
	}
	pkgBytes, err := json.MarshalIndent(pkgObj, "", "  ")
	if err != nil {
		return ExportResult{}, err
	}
	pkgBytesWithNL := append(pkgBytes, '\n')
	if err := os.WriteFile(pkgPath, pkgBytesWithNL, 0o644); err != nil {
		return ExportResult{}, err
	}
	filesWritten = append(filesWritten, "package.json")
	nextHashes["package.json"] = sha256HexBytes(pkgBytesWithNL)


	// 2. app.json (Expo SDK 58 config with expo-splash-screen plugin, PrivacyInfo.xcprivacy, Target API 36 + 16 KB NDK, exact minimal permissions)
	appBytes, bundleID, err := buildExpoAppJSON(proj, flags, outDir, &filesWritten)
	if err != nil {
		return ExportResult{}, err
	}
	if err := writeText("app.json", string(appBytes)+"\n"); err != nil {
		return ExportResult{}, err
	}

	// 3. Safe.easignore (remember:.easignore overrides.gitignore!)
	if err := writeText(".easignore", buildEasIgnore()); err != nil {
		return ExportResult{}, err
	}

	// 4. tsconfig.json (clean React Native StyleSheet + useThemeTokens; zero inert NativeWind/Tailwind bloat)
	if err := writeText("tsconfig.json", buildTsConfigJSON()); err != nil {
		return ExportResult{}, err
	}

	// 5. Multi-harness AGENTS.md + CLAUDE.md pointer +.claude/settings.json + 4 lean.agents/skills/
	if err := writeText("AGENTS.md", buildAgentsMD(proj, flags)); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("CLAUDE.md", "AGENTS.md\n"); err != nil {
		return ExportResult{}, err
	}
	if err := writeText(".claude/settings.json", buildClaudeSettingsJSON()); err != nil {
		return ExportResult{}, err
	}
	for _, sk := range buildPress2AppSkills(proj) {
		if err := writeText(fmt.Sprintf(".agents/skills/%s/SKILL.md", sk.name), sk.skillMD); err != nil {
			return ExportResult{}, err
		}
		if err := writeText(fmt.Sprintf(".agents/skills/%s/agents/openai.yaml", sk.name), sk.openAIYML); err != nil {
			return ExportResult{}, err
		}
	}
	logs = append(logs, "Generated AGENTS.md (SDK 58), CLAUDE.md pointer, .claude/settings.json, and 4 lean .agents/skills/.")

	// 6. Always refresh managed src/config/app-schema.json so visual Studio edits never go stale on re-export
	// (if hand-edited on disk, back up the prior version into.press2app-backup/ and log a notice).
	schemaBytes, err := json.MarshalIndent(buildPublicAppConfig(proj), "", " ")
	if err != nil {
		return ExportResult{}, err
	}
	schemaBytesWithNL := append(schemaBytes, '\n')
	if ipc.ContainsAnySecret(string(schemaBytesWithNL)) {
		return ExportResult{}, ipc.NewError(ipc.CodeSecretRejected, "Security check blocked export: detected an embedded API key, token, or private key.", "Remove any API keys, tokens, or admin secrets before exporting.", false)
	}
	schemaFullPath := filepath.Join(outDir, "src", "config", "app-schema.json")
	if prevSchemaHash, tracked := prevHashes["src/config/app-schema.json"]; tracked && prevSchemaHash != "" {
		if existingSchemaBytes, rErr := os.ReadFile(schemaFullPath); rErr == nil {
			if sha256HexBytes(existingSchemaBytes) != prevSchemaHash {
				backupPath := filepath.Join(outDir, ".press2app-backup", backupStamp, "src", "config", "app-schema.json")
				if mkErr := os.MkdirAll(filepath.Dir(backupPath), 0o755); mkErr == nil {
					_ = os.WriteFile(backupPath, existingSchemaBytes, 0o644)
				}
				logs = append(logs, fmt.Sprintf("Updated managed src/config/app-schema.json from Studio (hand-edited copy backed up in .press2app-backup/%s/).", backupStamp))
			}
		}
	}
	if err := os.WriteFile(schemaFullPath, schemaBytesWithNL, 0o644); err != nil {
		return ExportResult{}, err
	}
	filesWritten = append(filesWritten, "src/config/app-schema.json")
	nextHashes["src/config/app-schema.json"] = sha256HexBytes(schemaBytesWithNL)

	if err := writeText("src/theme/tokens.ts", renderThemeTokensTS(proj.Theme)); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/hooks/useThemeTokens.ts", buildUseThemeTokensTS()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/components/AccentSurface.tsx", buildAccentSurfaceTSX(flags.EnableGradient)); err != nil {
		return ExportResult{}, err
	}
	// Copy user-uploaded project media BEFORE emitting studioPhotos.ts so every require() entry is verified on disk,
	// and prune any deleted media files from previous exports.
	localMediaFiles := m.listProjectMediaFilenames(proj.Slug)
	outMediaDir := filepath.Join(outDir, "assets", "media")
	copiedMediaFiles := make([]string, 0, len(localMediaFiles))
	copiedMediaSet := map[string]bool{}
	if len(localMediaFiles) > 0 {
		if err := os.MkdirAll(outMediaDir, 0o755); err != nil {
			return ExportResult{}, err
		}
		for _, fname := range localMediaFiles {
			srcPath := filepath.Join(m.projectMediaDir(proj.Slug), fname)
			rawMedia, rErr := os.ReadFile(srcPath)
			if rErr != nil {
				continue
			}
			relMedia := "assets/media/" + fname
			destFull := filepath.Join(outMediaDir, fname)
			if wErr := os.WriteFile(destFull, rawMedia, 0o644); wErr != nil {
				return ExportResult{}, wErr
			}
			filesWritten = append(filesWritten, relMedia)
			nextHashes[relMedia] = sha256HexBytes(rawMedia)
			copiedMediaFiles = append(copiedMediaFiles, fname)
			copiedMediaSet[fname] = true
		}
		if len(copiedMediaFiles) > 0 {
			logs = append(logs, fmt.Sprintf("Bundled %d uploaded project media image(s) into assets/media/.", len(copiedMediaFiles)))
		}
	}
	if oldMedia, rErr := os.ReadDir(outMediaDir); rErr == nil {
		for _, ent := range oldMedia {
			if !ent.IsDir() && !copiedMediaSet[ent.Name()] {
				_ = os.Remove(filepath.Join(outMediaDir, ent.Name()))
			}
		}
	}
	includedStudioFiles := collectReferencedStudioPhotoFiles(proj)
	if err := writeText("src/core/utils/studioPhotos.ts", buildStudioPhotosTS(copiedMediaFiles, includedStudioFiles)); err != nil {
		return ExportResult{}, err
	}

	// 7. Production-ready Core Modules (Utils, API, State, Bootstrap, GutenbergRenderer, CheckoutWebView, optional TTS/Audio/Push/Haptics/Share, OfflineReader, Compliance)
	if err := writeText("src/core/utils/html.ts", buildHtmlUtilsTS()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/utils/gutenbergParser.ts", buildGutenbergParserTS()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/utils/deepLinks.ts", buildDeepLinksTS()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/utils/haptics.ts", buildHapticsUtilTS(flags.EnableHaptics)); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/utils/share.ts", buildShareUtilTS(flags.EnableSharing)); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/utils/clipboard.ts", buildClipboardUtilTS(flags.EnableClipboard)); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/api/storeApi.ts", buildStoreApiTS(proj.Source.WPURL)); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/api/bootstrap.ts", buildBootstrapTS(proj.Source.WPURL, nonEmpty(proj.Source.SiteName, proj.Name))); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/state/StoreContext.tsx", buildStoreContextTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/components/CheckoutWebView.tsx", buildCheckoutWebViewTSX(flags.HasCommerce || flags.HasWebEmbed)); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/components/CheckoutWebView.web.tsx", buildCheckoutWebViewWebTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/components/GutenbergRenderer.tsx", buildGutenbergRendererTSX()); err != nil {
		return ExportResult{}, err
	}
	if flags.EnableTTS {
		if err := writeText("src/core/components/ArticleTTSPlayer.tsx", buildArticleTTSPlayerTSX()); err != nil {
			return ExportResult{}, err
		}
		logs = append(logs, "Included ArticleTTSPlayer.tsx (3,000-char multilingual chunking + expo-speech).")
	}
	if flags.EnableAudio {
		if err := writeText("src/core/components/AudioEpisodeBar.tsx", buildAudioEpisodeBarTSX()); err != nil {
			return ExportResult{}, err
		}
		logs = append(logs, "Included AudioEpisodeBar.tsx (modern Expo SDK 58 expo-audio player).")
	}
	if flags.EnablePush {
		if err := writeText("src/core/utils/push.tsx", buildPushUtilTSX()); err != nil {
			return ExportResult{}, err
		}
		logs = append(logs, "Included push.tsx (expo-notifications gated by PermissionDisclosureModal -> POST /sleek/v1/push/register).")
	}
	if err := writeText("src/core/components/SupportFab.tsx", buildSupportFabTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/components/AppDrawer.tsx", buildAppDrawerTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/components/EmptyStateCard.tsx", buildEmptyStateCardTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/components/SplashTransitionOverlay.tsx", buildSplashOverlayTSX(flags.EnableGradient)); err != nil {
		return ExportResult{}, err
	}
	if flags.EnableBiometric {
		if err := writeText("src/core/components/BiometricLockGate.tsx", buildBiometricLockGateTSX()); err != nil {
			return ExportResult{}, err
		}
		logs = append(logs, "Included BiometricLockGate.tsx (expo-local-authentication Face ID / Fingerprint gate).")
	}
	if flags.EnableBarcode {
		if err := writeText("src/core/components/BarcodeScannerModal.tsx", buildBarcodeScannerModalTSX()); err != nil {
			return ExportResult{}, err
		}
		logs = append(logs, "Included BarcodeScannerModal.tsx (expo-camera live SKU barcode scanner).")
	}
	if err := writeText("src/core/storage/offlineReader.ts", buildOfflineReaderTS()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/compliance/DeleteAccountScreen.tsx", buildDeleteAccountScreenTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/compliance/OfflineBanner.tsx", buildOfflineBannerTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/compliance/ForceUpdateModal.tsx", buildForceUpdateModalTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/compliance/ReportCommentSheet.tsx", buildReportCommentSheetTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/compliance/PermissionDisclosureModal.tsx", buildPermissionDisclosureModalTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/compliance/attGuard.ts", buildAttGuardTS(flags.EffectiveATTEnabled)); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/compliance/ComplianceContext.tsx", buildComplianceContextTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/compliance/ConsentGate.tsx", buildConsentGateTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/compliance/AgeGateModal.tsx", buildAgeGateModalTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/compliance/LegalDocumentScreen.tsx", buildLegalDocumentScreenTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("STORE-SUBMISSION-PACK.md", buildStoreSubmissionPackMD(proj, flags, manifest)); err != nil {
		return ExportResult{}, err
	}
	logs = append(logs, "Emitted Native Legal routes, GDPR ConsentGate, CCPA/GPC, India DPDP, iOS ATT guard, Age Gate, PrivacyInfo.xcprivacy, and STORE-SUBMISSION-PACK.md.")

	// 8. Production BlockRenderer & ScreenView (Virtualized Catalog/Posts, Live Cart, Account Hub, Responsive Bento)
	if err := writeText("src/components/BlockRenderer.tsx", buildBlockRendererTSX(flags)); err != nil {
		return ExportResult{}, err
	}

	if err := writeText("src/screens/ScreenView.tsx", buildScreenViewTSX()); err != nil {
		return ExportResult{}, err
	}

	// 9. Official src/app/ routes-only layout wrapped in reactive StoreProvider + ForceUpdate + OfflineBanner (+ optional BiometricLockGate)
	if err := writeText("src/app/_layout.tsx", buildRootLayoutTSX(proj, flags, bundleID)); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/welcome.tsx", buildWelcomeRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/+not-found.tsx", buildNotFoundRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/delete-account.tsx", buildDeleteAccountRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/report-content.tsx", buildReportContentRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/legal/index.tsx", buildLegalHubRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/legal/privacy.tsx", buildLegalPolicyRouteTSX("privacy", "LegalPrivacyRoute")); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/legal/terms.tsx", buildLegalPolicyRouteTSX("terms", "LegalTermsRoute")); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/legal/refunds.tsx", buildLegalPolicyRouteTSX("refunds", "LegalRefundsRoute")); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/legal/shipping.tsx", buildLegalPolicyRouteTSX("shipping", "LegalShippingRoute")); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/legal/accessibility.tsx", buildLegalPolicyRouteTSX("accessibility", "LegalAccessibilityRoute")); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/legal/imprint.tsx", buildLegalPolicyRouteTSX("imprint", "LegalImprintRoute")); err != nil {
		return ExportResult{}, err
	}

	tabsLayout := buildTabsLayoutTSX(proj)
	if err := writeText("src/app/(tabs)/_layout.tsx", tabsLayout); err != nil {
		return ExportResult{}, err
	}

	hasIndexRoute := false
	firstScreenID := ""
	for _, scr := range proj.Screens {
		if scr.Kind == "detail" {
			continue
		}
		if firstScreenID == "" {
			firstScreenID = scr.ID
		}
		routeFile := scr.ID
		if routeFile == "home" {
			routeFile = "index"
		}
		if routeFile == "index" {
			hasIndexRoute = true
		}
		routeTSX := fmt.Sprintf(`import React from "react";
import { ScreenView } from "../../screens/ScreenView";

export default function Route_%s() {
  return <ScreenView screenId=%q />;
}
`, sanitizeIdent(scr.ID), scr.ID)
		if err := writeText(fmt.Sprintf("src/app/(tabs)/%s.tsx", routeFile), routeTSX); err != nil {
			return ExportResult{}, err
		}
	}
	if !hasIndexRoute && firstScreenID != "" {
		routeTSX := fmt.Sprintf(`import React from "react";
import { ScreenView } from "../../screens/ScreenView";

export default function Route_IndexFallback() {
  return <ScreenView screenId=%q />;
}
`, firstScreenID)
		if err := writeText("src/app/(tabs)/index.tsx", routeTSX); err != nil {
			return ExportResult{}, err
		}
	}
	for idx, tab := range proj.BottomTabs {
		if !isVirtualActionTab(tab) {
			continue
		}
		stubName := actionTabRouteName(idx)
		stubTSX := "export default function NavActionStub() {\n  return null;\n}\n"
		if err := writeText(fmt.Sprintf("src/app/(tabs)/%s.tsx", stubName), stubTSX); err != nil {
			return ExportResult{}, err
		}
	}

	if err := writeText("src/app/product/[id].tsx", buildProductDetailRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/checkout.tsx", buildCheckoutRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/post/[id].tsx", buildPostDetailRouteTSX(flags.EnableTTS, flags.EnableAudio)); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/account/login.tsx", buildAccountLoginRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/account/register.tsx", buildAccountRegisterRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/account/forgot-password.tsx", buildAccountForgotPasswordRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/account/orders.tsx", buildAccountOrdersRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/account/order/[id].tsx", buildAccountOrderDetailRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/account/addresses.tsx", buildAccountAddressesRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/account/downloads.tsx", buildAccountDownloadsRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/app/account/wishlist.tsx", buildAccountWishlistRouteTSX()); err != nil {
		return ExportResult{}, err
	}
	logs = append(logs, fmt.Sprintf("Generated %d tab routes + full WooCommerce/WordPress runtime routes under src/app/ with Stack.Protected navigation.", len(proj.Screens)))

	// 10. Server files:.well-known/apple-app-site-association & assetlinks.json
	aasaJSON, assetLinksJSON := buildWellKnownFiles(proj)
	if err := writeText("server_files/.well-known/apple-app-site-association", aasaJSON); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("server_files/.well-known/assetlinks.json", assetLinksJSON); err != nil {
		return ExportResult{}, err
	}
	logs = append(logs, "Generated server_files/.well-known/ Universal Links & Android App Links manifests.")

	// 11. Pure-Go Store-Ready Resized PNG App Icons & Splash Screen (hash-tracked so custom exported PNGs are preserved)
	sysNorm := NormalizeSystemScreensConfig(proj.SystemScreens, proj)
	accentCol := parseHexColor(nonEmpty(proj.Publish.IconAccentHex, proj.Theme.PrimaryHex), color.RGBA{R: 2, G: 132, B: 199, A: 255})
	bgCol := parseHexColor(nonEmpty(sysNorm.Splash.BgHex, nonEmpty(proj.Publish.SplashBG, "#090E17")), color.RGBA{R: 9, G: 14, B: 23, A: 255})
	sourceIcon := m.loadSourceIcon(proj.Slug)
	tmpIconDir, err := os.MkdirTemp("", "press2app-icons-*")
	if err != nil {
		return ExportResult{}, err
	}
	defer os.RemoveAll(tmpIconDir)
	generatedIconRelPaths, err := GenerateStoreIcons(sourceIcon, tmpIconDir, bgCol, accentCol)
	sourceIcon = nil
	if err != nil {
		return ExportResult{}, err
	}
	defer func() {
		runtime.GC()
		debug.FreeOSMemory()
	}()
	for _, relIcon := range generatedIconRelPaths {
		baseName := filepath.Base(relIcon)
		normRel := "assets/" + baseName
		genBytes, rErr := os.ReadFile(filepath.Join(tmpIconDir, baseName))
		if rErr != nil {
			return ExportResult{}, rErr
		}
		genHash := sha256HexBytes(genBytes)
		destFull := filepath.Join(outDir, "assets", baseName)
		if prevHash, tracked := prevHashes[normRel]; tracked && prevHash != "" {
			if existingBytes, eErr := os.ReadFile(destFull); eErr == nil {
				if sha256HexBytes(existingBytes) != prevHash {
					preservedFiles = append(preservedFiles, normRel)
					nextHashes[normRel] = prevHash
					logs = append(logs, fmt.Sprintf("Preserved hand-customized binary asset %s.", normRel))
					continue
				}
			}
		}
		if err := os.WriteFile(destFull, genBytes, 0o644); err != nil {
			return ExportResult{}, err
		}
		filesWritten = append(filesWritten, normRel)
		nextHashes[normRel] = genHash
	}
	// Copy ONLY referenced studio photography assets to keep exported mobile bundles lightweight
	outStudioDir := filepath.Join(outDir, "assets", "studio")
	copiedStudioCount := 0
	if entries, rErr := fs.ReadDir(studioPhotoFS, "assets/studio"); rErr == nil {
		for _, ent := range entries {
			if ent.IsDir() || !includedStudioFiles[ent.Name()] {
				continue
			}
			relPhoto := "assets/studio/" + ent.Name()
			rawPhoto, bErr := fs.ReadFile(studioPhotoFS, relPhoto)
			if bErr != nil {
				continue
			}
			photoHash := sha256HexBytes(rawPhoto)
			destFull := filepath.Join(outDir, filepath.FromSlash(relPhoto))
			if prevHash, tracked := prevHashes[relPhoto]; tracked && prevHash != "" {
				if existingBytes, eErr := os.ReadFile(destFull); eErr == nil && sha256HexBytes(existingBytes) != prevHash {
					preservedFiles = append(preservedFiles, relPhoto)
					nextHashes[relPhoto] = prevHash
					copiedStudioCount++
					continue
				}
			}
			if wErr := os.WriteFile(destFull, rawPhoto, 0o644); wErr != nil {
				return ExportResult{}, wErr
			}
			filesWritten = append(filesWritten, relPhoto)
			nextHashes[relPhoto] = photoHash
			copiedStudioCount++
		}
	}
	if oldStudio, rErr := os.ReadDir(outStudioDir); rErr == nil {
		for _, ent := range oldStudio {
			if ent.IsDir() || includedStudioFiles[ent.Name()] {
				continue
			}
			relPhoto := "assets/studio/" + ent.Name()
			destFull := filepath.Join(outStudioDir, ent.Name())
			if prevHash, tracked := prevHashes[relPhoto]; tracked && prevHash != "" {
				if existingBytes, eErr := os.ReadFile(destFull); eErr == nil && sha256HexBytes(existingBytes) != prevHash {
					preservedFiles = append(preservedFiles, relPhoto)
					nextHashes[relPhoto] = prevHash
					continue
				}
			}
			_ = os.Remove(destFull)
		}
	}
	logs = append(logs, fmt.Sprintf("Bundled %d referenced studio image(s) into assets/studio/ (unused starter images excluded for smaller app size).", copiedStudioCount))
	if sourceIcon != nil {
		logs = append(logs, "Resized custom uploaded icon via pure-Go Catmull-Rom -> opaque 1024x1024 icon.png, safe-zone adaptive-icon.png, 512x512 splash-icon.png, 48x48 favicon.png.")
	} else {
		logs = append(logs, "Generated store-ready opaque 1024x1024 icon.png, safe-zone adaptive-icon.png, 512x512 splash-icon.png, and 48x48 favicon.png.")
	}


	// 12. Optional Expo EAS config
	if p.IncludeEAS {
		if err := writeText("eas.json", buildEasJSON()); err != nil {
			return ExportResult{}, err
		}
		logs = append(logs, "Generated eas.json for free Expo EAS cloud builds.")
	}

	// 13. Optional GitHub Actions Cloud Build Workflow (valid GitHub Actions syntax; step-level env gate)
	if p.IncludeCI {
		if err := writeText(".github/workflows/build-mobile.yml", buildGitHubWorkflowYML(p.IncludeEAS)); err != nil {
			return ExportResult{}, err
		}
		logs = append(logs, "Generated.github/workflows/build-mobile.yml for zero-CPU cloud builds.")
	}

	// 14. Clean README
	readme := fmt.Sprintf("# %s\n\nGenerated by **SleekLocal Press2App** (MIT Open Source) targeting **Expo SDK %s**.\n\n## Quick Start\n\n```bash\nnpm install\nnpx expo start\n```\n\n## Architecture & AI Readiness\n\n- Canonical AI instructions: `AGENTS.md` (`CLAUDE.md` points to it) + 4 lean skills in `.agents/skills/`.\n- Zero WooCommerce `ck_`/`cs_` secrets embedded anywhere; uses Store API + `expo-secure-store` + optional MIT Bridge.\n- Universal Links & Android App Links files ready in `server_files/.well-known/`.\n", proj.Name, TargetExpoSDK)
	if err := writeText("README.md", readme); err != nil {
		return ExportResult{}, err
	}

	now := time.Now().UTC().Format(time.RFC3339)

	// 15. Write Press2App export marker with SHA-256 hashes of every generated file so future re-exports preserve customizations.
	markerBytes, _ := json.MarshalIndent(exportMarkerMeta{
		Generator:  "sleeklocal-press2app",
		Slug:       proj.Slug,
		ExportedAt: now,
		FileHashes: nextHashes,
	}, "", " ")
	if err := writeText(ExportMarkerFile, string(markerBytes)+"\n"); err != nil {
		return ExportResult{}, err
	}

	_ = m.ApplyWithLock(proj.Slug, func(tx *LockedProjectTx) error {
		fresh, lErr := tx.Load()
		if lErr != nil {
			return lErr
		}
		fresh.Publish.LastExportedDir = outDir
		fresh.Publish.LastExportedAt = now
		return tx.Save(fresh)
	})

	if len(preservedFiles) > 0 {
		logs = append(logs, fmt.Sprintf("Export complete: %d files written, %d customized files preserved, 0 embedded secrets.", len(filesWritten), len(preservedFiles)))
	} else {
		logs = append(logs, fmt.Sprintf("Export complete: %d files written with 0 embedded secrets.", len(filesWritten)))
	}

	return ExportResult{
		Slug:           proj.Slug,
		OutputDir:      outDir,
		FilesWritten:   filesWritten,
		PreservedFiles: preservedFiles,
		Logs:           logs,
		IncludesCI:     p.IncludeCI,
		IncludesEAS:    p.IncludeEAS,
		SecurityCheck:  "Passed (0 WooCommerce ck_/cs_ secrets embedded; Expo SDK 58)",
		Manifest:       manifest,
		ExportedAt:     now,
	}, nil
}

// HotSyncPreviewFiles incrementally updates app-schema.json, tokens.ts, (tabs)/_layout.tsx,
// and tab route files inside an active <HOME>\preview-cache\<slug>\ folder without touching node_modules.
func (m *Manager) HotSyncPreviewFiles(slug, targetDir string) error {
	proj, err := m.Load(slug)
	if err != nil {
		return err
	}
	schemaBytes, err := json.MarshalIndent(buildPublicAppConfig(proj), "", " ")
	if err != nil {
		return err
	}
	write := func(relPath, content string) error {
		if ipc.ContainsAnySecret(content) {
			return ipc.NewError(ipc.CodeSecretRejected, "Blocked hot-sync containing a private API key, token, or WooCommerce secret.", "", false)
		}
		full := filepath.Join(targetDir, filepath.FromSlash(relPath))
		if err := os.MkdirAll(filepath.Dir(full), 0o755); err != nil {
			return err
		}
		return os.WriteFile(full, []byte(content), 0o644)
	}
	if err := write("src/config/app-schema.json", string(schemaBytes)+"\n"); err != nil {
		return err
	}
	if err := write("src/theme/tokens.ts", renderThemeTokensTS(proj.Theme)); err != nil {
		return err
	}
	localMediaFiles := m.listProjectMediaFilenames(proj.Slug)
	outMediaDir := filepath.Join(targetDir, "assets", "media")
	copiedHotMedia := make([]string, 0, len(localMediaFiles))
	hotMediaSet := map[string]bool{}
	if len(localMediaFiles) > 0 {
		_ = os.MkdirAll(outMediaDir, 0o755)
		for _, fname := range localMediaFiles {
			if rawMedia, rErr := os.ReadFile(filepath.Join(m.projectMediaDir(proj.Slug), fname)); rErr == nil {
				if os.WriteFile(filepath.Join(outMediaDir, fname), rawMedia, 0o644) == nil {
					copiedHotMedia = append(copiedHotMedia, fname)
					hotMediaSet[fname] = true
				}
			}
		}
	}
	if oldMedia, rErr := os.ReadDir(outMediaDir); rErr == nil {
		for _, ent := range oldMedia {
			if !ent.IsDir() && !hotMediaSet[ent.Name()] {
				_ = os.Remove(filepath.Join(outMediaDir, ent.Name()))
			}
		}
	}
	includedStudioFiles := collectReferencedStudioPhotoFiles(proj)
	outStudioDir := filepath.Join(targetDir, "assets", "studio")
	_ = os.MkdirAll(outStudioDir, 0o755)
	for fname := range includedStudioFiles {
		destFull := filepath.Join(outStudioDir, fname)
		if _, statErr := os.Stat(destFull); statErr != nil {
			if rawPhoto, bErr := fs.ReadFile(studioPhotoFS, "assets/studio/"+fname); bErr == nil {
				_ = os.WriteFile(destFull, rawPhoto, 0o644)
			}
		}
	}
	if err := write("src/core/utils/studioPhotos.ts", buildStudioPhotosTS(copiedHotMedia, includedStudioFiles)); err != nil {
		return err
	}
	if err := write("src/app/(tabs)/_layout.tsx", buildTabsLayoutTSX(proj)); err != nil {
		return err
	}
	activeTabFiles := map[string]bool{
		"_layout.tsx": true,
	}
	hasHotIndex := false
	firstHotScreenID := ""
	for _, scr := range proj.Screens {
		if scr.Kind == "detail" {
			continue
		}
		if firstHotScreenID == "" {
			firstHotScreenID = scr.ID
		}
		routeFile := scr.ID
		if routeFile == "home" {
			routeFile = "index"
		}
		if routeFile == "index" {
			hasHotIndex = true
		}
		activeTabFiles[routeFile+".tsx"] = true
		routeTSX := fmt.Sprintf(`import React from "react";
import { ScreenView } from "../../screens/ScreenView";

export default function Route_%s() {
  return <ScreenView screenId=%q />;
}
`, sanitizeIdent(scr.ID), scr.ID)
		if err := write(fmt.Sprintf("src/app/(tabs)/%s.tsx", routeFile), routeTSX); err != nil {
			return err
		}
	}
	if !hasHotIndex && firstHotScreenID != "" {
		activeTabFiles["index.tsx"] = true
		routeTSX := fmt.Sprintf(`import React from "react";
import { ScreenView } from "../../screens/ScreenView";

export default function Route_IndexFallback() {
  return <ScreenView screenId=%q />;
}
`, firstHotScreenID)
		if err := write("src/app/(tabs)/index.tsx", routeTSX); err != nil {
			return err
		}
	}
	for idx, tab := range proj.BottomTabs {
		if !isVirtualActionTab(tab) {
			continue
		}
		stubName := actionTabRouteName(idx)
		activeTabFiles[stubName+".tsx"] = true
		stubTSX := "export default function NavActionStub() {\n  return null;\n}\n"
		if err := write(fmt.Sprintf("src/app/(tabs)/%s.tsx", stubName), stubTSX); err != nil {
			return err
		}
	}
	// Prune deleted tab screen files so removed screens never linger in Expo Router.
	tabsDir := filepath.Join(targetDir, "src", "app", "(tabs)")
	if entries, rErr := os.ReadDir(tabsDir); rErr == nil {
		for _, ent := range entries {
			if ent.IsDir() || !strings.HasSuffix(ent.Name(), ".tsx") {
				continue
			}
			if !activeTabFiles[ent.Name()] {
				_ = os.Remove(filepath.Join(tabsDir, ent.Name()))
			}
		}
	}
	return nil
}
