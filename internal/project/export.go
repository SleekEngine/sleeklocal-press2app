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
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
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
	Slug       string             `json:"slug"`
	Name       string             `json:"name"`
	StarterKit string             `json:"starter_kit,omitempty"`
	Theme      ThemeConfig        `json:"theme"`
	Source     PublicSourceConfig `json:"source"`
	Widgets    PublicWidgetConfig `json:"widgets"`
	BottomTabs []BottomTab        `json:"bottom_tabs"`
	Screens    []Screen           `json:"screens"`
}

type PublicSourceConfig struct {
	Mode     string `json:"mode"`
	WPURL    string `json:"wp_url"`
	SiteName string `json:"site_name,omitempty"`
}

type PublicWidgetConfig struct {
	FreeShippingThreshold float64 `json:"free_shipping_threshold"`
	SupportWhatsApp       string  `json:"support_whatsapp"`
	SupportPhone          string  `json:"support_phone"`
	SupportEmail          string  `json:"support_email"`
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

func buildPublicAppConfig(proj AppProject) PublicAppConfig {
	threshold := proj.Publish.FreeShippingThreshold
	if threshold == 0 {
		threshold = 75
	}
	return PublicAppConfig{
		Slug:       proj.Slug,
		Name:       proj.Name,
		StarterKit: proj.StarterKit,
		Theme:      proj.Theme,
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
		},
		BottomTabs: proj.BottomTabs,
		Screens:    proj.Screens,
	}
}

// DeriveBundleIDFromDomain derives a globally unique reverse-DNS Bundle ID from a connected WordPress domain
// (e.g. https://shop.acme.com -> com.acme.shop.app, https://mystore.org -> org.mystore.app).
// Falls back to SanitizeBundleID("", fallbackSlug) for empty or localhost/.test dev URLs.
func DeriveBundleIDFromDomain(rawURL, fallbackSlug string) string {
	u, err := url.Parse(strings.TrimSpace(rawURL))
	if err != nil || u.Hostname() == "" {
		return SanitizeBundleID("", fallbackSlug)
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	host = strings.TrimPrefix(host, "www.")
	if host == "localhost" || host == "127.0.0.1" || host == "::1" || strings.HasSuffix(host, ".test") || strings.HasSuffix(host, ".local") {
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

// SanitizeBundleID guarantees a valid Android/iOS reverse-DNS bundle identifier (no hyphens in Android segments).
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
		tok := b.String()
		if tok == "" {
			continue
		}
		if tok[0] >= '0' && tok[0] <= '9' {
			tok = "a" + tok
		}
		clean = append(clean, tok)
	}
	if len(clean) < 2 {
		slugTok := sanitizeIdent(fallbackSlug)
		if slugTok == "" || (slugTok[0] >= '0' && slugTok[0] <= '9') {
			slugTok = "app" + slugTok
		}
		return "com.sleeklocal." + strings.ToLower(slugTok)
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

func renderThemeTokensTS(theme ThemeConfig) string {
	mode := strings.ToLower(strings.TrimSpace(theme.Mode))
	if mode != "light" && mode != "dark" && mode != "system" {
		mode = "light"
	}
	radius := strings.ToLower(strings.TrimSpace(theme.Radius))
	if radius != "sharp" && radius != "soft" && radius != "pill" {
		radius = "soft"
	}
	tabBarStyle := strings.ToLower(strings.TrimSpace(theme.TabBarStyle))
	if tabBarStyle != "standard" && tabBarStyle != "floating_pill" && tabBarStyle != "top_line" {
		tabBarStyle = "standard"
	}
	return fmt.Sprintf(`export interface ThemeTokensConfig {
  primary: string;
  primaryDark: string;
  mode: "light" | "dark" | "system";
  fontPreset: string;
  radius: "sharp" | "soft" | "pill";
  tabBarStyle: "standard" | "floating_pill" | "top_line";
}

export const ThemeTokens: ThemeTokensConfig = {
  primary: %q,
  primaryDark: %q,
  mode: %q,
  fontPreset: %q,
  radius: %q,
  tabBarStyle: %q,
};
`, nonEmpty(theme.PrimaryHex, "#0284C7"), nonEmpty(theme.DarkHex, "#38BDF8"),
		mode, nonEmpty(theme.FontPreset, "Inter Clean"), radius, tabBarStyle)
}

// ExportResult reports every file generated and plain-English step logs for 3. Publish.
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
		if ipc.ContainsWooAdminSecret(content) {
			return ipc.NewError(ipc.CodeSecretRejected, "Security check blocked export: detected WooCommerce ck_/cs_ secret.", "Remove any admin secrets before exporting.", false)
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
						logs = append(logs, fmt.Sprintf("Preserved customized file %s (new template saved in.press2app-backup/%s/).", relPath, backupStamp))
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
	splashBG := nonEmpty(proj.Publish.SplashBG, "#090E17")
	plugins := []any{
		[]any{"expo-router", map[string]any{"root": "./src/app"}},
		"expo-secure-store",
		[]any{"expo-splash-screen", map[string]any{
			"image":           "./assets/splash-icon.png",
			"backgroundColor": splashBG,
			"imageWidth":      200,
		}},
		[]any{"expo-build-properties", map[string]any{
			"android": map[string]any{
				"compileSdkVersion": TargetAndroidAPI,
				"targetSdkVersion":  TargetAndroidAPI,
				"ndkVersion":        TargetAndroidNDK,
			},
		}},
	}
	iosInfoPlist := map[string]any{}
	androidPerms := []string{"android.permission.INTERNET"}
	if flags.EnableBarcode {
		camDesc := "Allow camera access to scan product barcodes and SKUs."
		iosInfoPlist["NSCameraUsageDescription"] = camDesc
		androidPerms = append(androidPerms, "android.permission.CAMERA")
		plugins = append(plugins, []any{"expo-camera", map[string]any{"cameraPermission": camDesc}})
	}
	if flags.EnableBiometric {
		faceDesc := "Allow Face ID unlock to protect your saved customer account."
		iosInfoPlist["NSFaceIDUsageDescription"] = faceDesc
		androidPerms = append(androidPerms, "android.permission.USE_BIOMETRIC")
		plugins = append(plugins, []any{"expo-local-authentication", map[string]any{"faceIDPermission": faceDesc}})
	}
	if flags.EnablePush {
		androidPerms = append(androidPerms, "android.permission.POST_NOTIFICATIONS")
		plugins = append(plugins, "expo-notifications")
	}
	if flags.EnableAudio {
		plugins = append(plugins, "expo-audio")
	}
	bundleID := SanitizeBundleID(proj.Publish.BundleID, proj.Slug)
	wpHost := extractPublicHost(proj.Source.WPURL)
	// Accurate NSPrivacyCollectedDataTypes declaring every customer field sent to WordPress/WooCommerce.
	collectedDataTypes := []map[string]any{
		{
			"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypeUserID",
			"NSPrivacyCollectedDataTypeLinked":   true,
			"NSPrivacyCollectedDataTypeTracking": false,
			"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
		},
		{
			"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypeEmailAddress",
			"NSPrivacyCollectedDataTypeLinked":   true,
			"NSPrivacyCollectedDataTypeTracking": false,
			"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
		},
		{
			"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypeName",
			"NSPrivacyCollectedDataTypeLinked":   true,
			"NSPrivacyCollectedDataTypeTracking": false,
			"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
		},
	}
	if flags.HasCommerce {
		collectedDataTypes = append(collectedDataTypes,
			map[string]any{
				"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypePhysicalAddress",
				"NSPrivacyCollectedDataTypeLinked":   true,
				"NSPrivacyCollectedDataTypeTracking": false,
				"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
			},
			map[string]any{
				"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypePhoneNumber",
				"NSPrivacyCollectedDataTypeLinked":   true,
				"NSPrivacyCollectedDataTypeTracking": false,
				"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
			},
			map[string]any{
				"NSPrivacyCollectedDataType":         "NSPrivacyCollectedDataTypePurchaseHistory",
				"NSPrivacyCollectedDataTypeLinked":   true,
				"NSPrivacyCollectedDataTypeTracking": false,
				"NSPrivacyCollectedDataTypePurposes": []string{"NSPrivacyCollectedDataTypePurposeAppFunctionality"},
			},
		)
	}
	iosObj := map[string]any{
		"supportsTablet":   true,
		"bundleIdentifier": bundleID,
		"privacyManifests": map[string]any{
			"NSPrivacyTracking":           false,
			"NSPrivacyTrackingDomains":    []string{},
			"NSPrivacyCollectedDataTypes": collectedDataTypes,
			"NSPrivacyAccessedAPITypes": []map[string]any{
				{
					"NSPrivacyAccessedAPIType":        "NSPrivacyAccessedAPICategoryUserDefaults",
					"NSPrivacyAccessedAPITypeReasons": []string{"CA92.1"},
				},
				{
					"NSPrivacyAccessedAPIType":        "NSPrivacyAccessedAPICategoryFileTimestamp",
					"NSPrivacyAccessedAPITypeReasons": []string{"C617.1"},
				},
				{
					"NSPrivacyAccessedAPIType":        "NSPrivacyAccessedAPICategoryDiskSpace",
					"NSPrivacyAccessedAPITypeReasons": []string{"E174.1"},
				},
			},
		},
	}
	if len(iosInfoPlist) > 0 {
		iosObj["infoPlist"] = iosInfoPlist
	}
	if flags.HasDeepLinks && wpHost != "" {
		iosObj["associatedDomains"] = []string{"applinks:" + wpHost}
	}
	androidObj := map[string]any{
		"package":     bundleID,
		"permissions": androidPerms,
		"blockedPermissions": []string{
			"android.permission.READ_EXTERNAL_STORAGE",
			"android.permission.WRITE_EXTERNAL_STORAGE",
			"android.permission.MANAGE_EXTERNAL_STORAGE",
		},
		"adaptiveIcon": map[string]any{
			"foregroundImage": "./assets/adaptive-icon.png",
			"backgroundColor": splashBG,
		},
	}
	if flags.HasDeepLinks && wpHost != "" {
		androidObj["intentFilters"] = []map[string]any{
			{
				"action":     "VIEW",
				"autoVerify": true,
				"data": []map[string]any{
					{"scheme": "https", "host": wpHost, "pathPrefix": "/product"},
					{"scheme": "https", "host": wpHost, "pathPrefix": "/post"},
				},
				"category": []string{"BROWSABLE", "DEFAULT"},
			},
		}
	}
	if gsPath := strings.TrimSpace(proj.Publish.GoogleServicesJSONPath); gsPath != "" {
		if gsBytes, gErr := os.ReadFile(gsPath); gErr == nil && len(gsBytes) > 0 {
			if wErr := os.WriteFile(filepath.Join(outDir, "google-services.json"), gsBytes, 0o644); wErr == nil {
				androidObj["googleServicesFile"] = "./google-services.json"
				filesWritten = append(filesWritten, "google-services.json")
			}
		} else if strings.HasPrefix(gsPath, "./") || strings.HasSuffix(strings.ToLower(gsPath), ".json") {
			androidObj["googleServicesFile"] = gsPath
		}
	}
	extraObj := map[string]any{
		"expoSdkTarget":  TargetExpoSDK,
		"androidApi":     TargetAndroidAPI,
		"wordpressUrl":   proj.Source.WPURL,
		"hybridCheckout": proj.Publish.HybridCheckout,
		"offlineCaching": proj.Publish.OfflineCaching,
		"features":       flags,
	}
	if easPID := strings.TrimSpace(proj.Publish.EASProjectID); easPID != "" {
		extraObj["eas"] = map[string]any{
			"projectId": easPID,
		}
	}
	appObj := map[string]any{
		"expo": map[string]any{
			"name":               proj.Name,
			"slug":               proj.Slug,
			"version":            nonEmpty(proj.Publish.Version, "1.0.0"),
			"scheme":             proj.Slug,
			"orientation":        "portrait",
			"icon":               "./assets/icon.png",
			"userInterfaceStyle": mapUserInterfaceStyle(proj.Theme.Mode),
			"ios":                iosObj,
			"android":            androidObj,
			"web": map[string]any{
				"favicon": "./assets/favicon.png",
			},
			"plugins": plugins,
			"extra":   extraObj,
		},
	}
	appBytes, err := json.MarshalIndent(appObj, "", " ")
	if err != nil {
		return ExportResult{}, err
	}
	if err := writeText("app.json", string(appBytes)+"\n"); err != nil {
		return ExportResult{}, err
	}

	// 3. Safe.easignore (remember:.easignore overrides.gitignore!)
	easIgnore := `# Safe.easignore generated by SleekLocal Press2App
# Note:.easignore overrides.gitignore — keep secrets, keystores, and logs excluded!
node_modules/
.expo/
.git/
.env
.env.*
*.local
*.jks
*.keystore
*.p12
*.mobileprovision
*.log
tmp/
dist/
`
	if err := writeText(".easignore", easIgnore); err != nil {
		return ExportResult{}, err
	}

	// 4. tsconfig.json (clean React Native StyleSheet + useThemeTokens; zero inert NativeWind/Tailwind bloat)
	if err := writeText("tsconfig.json", `{
  "extends": "expo/tsconfig.base",
  "compilerOptions": {
    "strict": true
  }
}
`); err != nil {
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
	logs = append(logs, "Generated AGENTS.md (SDK 58), CLAUDE.md pointer,.claude/settings.json, and 4 lean.agents/skills/.")

	// 6. Always refresh managed src/config/app-schema.json so visual Studio edits never go stale on re-export
	// (if hand-edited on disk, back up the prior version into.press2app-backup/ and log a notice).
	schemaBytes, err := json.MarshalIndent(buildPublicAppConfig(proj), "", " ")
	if err != nil {
		return ExportResult{}, err
	}
	schemaBytesWithNL := append(schemaBytes, '\n')
	if ipc.ContainsWooAdminSecret(string(schemaBytesWithNL)) {
		return ExportResult{}, ipc.NewError(ipc.CodeSecretRejected, "Security check blocked export: detected WooCommerce ck_/cs_ secret.", "Remove any admin secrets before exporting.", false)
	}
	schemaFullPath := filepath.Join(outDir, "src", "config", "app-schema.json")
	if prevSchemaHash, tracked := prevHashes["src/config/app-schema.json"]; tracked && prevSchemaHash != "" {
		if existingSchemaBytes, rErr := os.ReadFile(schemaFullPath); rErr == nil {
			if sha256HexBytes(existingSchemaBytes) != prevSchemaHash {
				backupPath := filepath.Join(outDir, ".press2app-backup", backupStamp, "src", "config", "app-schema.json")
				if mkErr := os.MkdirAll(filepath.Dir(backupPath), 0o755); mkErr == nil {
					_ = os.WriteFile(backupPath, existingSchemaBytes, 0o644)
				}
				logs = append(logs, fmt.Sprintf("Updated managed src/config/app-schema.json from Studio (hand-edited copy backed up in.press2app-backup/%s/).", backupStamp))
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
	if err := writeText("src/hooks/useThemeTokens.ts", `import { Platform, useColorScheme } from "react-native";
import { ThemeTokens } from "../theme/tokens";

export function useThemeTokens() {
  const scheme = useColorScheme();
  const isDark = ThemeTokens.mode === "dark" || (ThemeTokens.mode === "system" && scheme === "dark");
  const presetLower = ThemeTokens.fontPreset.toLowerCase();
  const isEditorial = presetLower.includes("serif");
  const isGeometric = presetLower.includes("geometric") || presetLower.includes("rounded");
  const headingFont = isEditorial
    ? Platform.select({ ios: "Georgia", android: "serif", default: "Georgia, serif" })
: isGeometric
      ? Platform.select({ ios: "Avenir Next", android: "sans-serif-medium", default: "'Avenir Next', 'Poppins', sans-serif" })
: Platform.select({ ios: "System", android: "sans-serif", default: "system-ui, -apple-system, sans-serif" });
  const headingTracking = isEditorial ? -0.15: isGeometric ? 0.35: -0.3;
  return {
    isDark,
    accent: isDark ? ThemeTokens.primaryDark: ThemeTokens.primary,
    bg: isDark ? "#08090C": "#F8FAFC",
    card: isDark ? "#16181F": "#FFFFFF",
    text: isDark ? "#F1F2F6": "#111318",
    muted: isDark ? "#9CA3AF": "#525B6C",
    radius: ThemeTokens.radius === "sharp" ? 6: ThemeTokens.radius === "pill" ? 18: 12,
    tabBarStyle: ThemeTokens.tabBarStyle,
    fontPreset: ThemeTokens.fontPreset,
    headingFont,
    headingTracking,
  };
}
`); err != nil {
		return ExportResult{}, err
	}
	if err := writeText("src/core/utils/studioPhotos.ts", buildStudioPhotosTS()); err != nil {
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
	if err := writeText("STORE-SUBMISSION-PACK.md", buildStoreSubmissionPackMD(proj, flags, manifest)); err != nil {
		return ExportResult{}, err
	}
	logs = append(logs, "Emitted Apple PrivacyInfo.xcprivacy, Target API 36 + 16 KB page config, PermissionDisclosureModal.tsx, and STORE-SUBMISSION-PACK.md.")

	// 8. Production BlockRenderer & ScreenView (Virtualized Catalog/Posts, Live Cart, Account Hub, Responsive Bento)
	if err := writeText("src/components/BlockRenderer.tsx", buildBlockRendererTSX(flags)); err != nil {
		return ExportResult{}, err
	}

	if err := writeText("src/screens/ScreenView.tsx", `import React, { useState } from "react";
import { SafeAreaView } from "react-native-safe-area-context";
import schema from "../config/app-schema.json";
import { BlockRenderer, ScreenBlock } from "../components/BlockRenderer";
import { SupportFab } from "../core/components/SupportFab";
import { useThemeTokens } from "../hooks/useThemeTokens";

export function ScreenView({ screenId }: { screenId: string }) {
  const tokens = useThemeTokens();
  const [fabHidden, setFabHidden] = useState(false);
  const screen = schema.screens.find((s) => s.id === screenId);
  const blocks = (screen?.blocks ?? []) as ScreenBlock[];
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      <BlockRenderer blocks={blocks} onScrollHideFab={setFabHidden} />
      <SupportFab
        hidden={fabHidden}
        whatsapp={schema.widgets.support_whatsapp}
        phone={schema.widgets.support_phone}
        email={schema.widgets.support_email}
      />
    </SafeAreaView>
);
}
`); err != nil {
		return ExportResult{}, err
	}

	// 9. Official src/app/ routes-only layout wrapped in reactive StoreProvider + ForceUpdate + OfflineBanner (+ optional BiometricLockGate)
	bioImport := ""
	bioOpen := ""
	bioClose := ""
	if flags.EnableBiometric {
		bioImport = "\nimport { BiometricLockGate } from \"../core/components/BiometricLockGate\";"
		bioOpen = "\n <BiometricLockGate>"
		bioClose = "\n </BiometricLockGate>"
	}
	iosStoreURL := strings.TrimSpace(proj.Publish.IOSAppStoreURL)
	rootLayoutTSX := fmt.Sprintf(`import React, { useEffect, useState } from "react";
import Constants from "expo-constants";
import { Stack } from "expo-router";
import { StatusBar } from "expo-status-bar";
import { fetchBootstrap, isUpdateRequired } from "../core/api/bootstrap";
import { StoreProvider } from "../core/state/StoreContext";
import { OfflineBanner } from "../core/compliance/OfflineBanner";
import { ForceUpdateModal } from "../core/compliance/ForceUpdateModal";%s

export default function RootLayout() {
  const [offline, setOffline] = useState(false);
  const [updateMinVer, setUpdateMinVer] = useState("");
  const [iosStoreUrl, setIosStoreUrl] = useState(%q);

  useEffect(() => {
    let active = true;
    void fetchBootstrap().then(({ data, offline: isOff }) => {
      if (!active) return;
      setOffline(isOff);
      if (data.ios_app_store_url && data.ios_app_store_url.startsWith("https://")) {
        setIosStoreUrl(data.ios_app_store_url);
      }
      const currentVer = Constants.expoConfig?.version || "1.0.0";
      if (data.min_app_version && isUpdateRequired(currentVer, data.min_app_version)) {
        setUpdateMinVer(data.min_app_version);
      }
    });
    return () => {
      active = false;
    };
  }, []);

  return (
    <StoreProvider>
      <StatusBar style="auto" />
      <OfflineBanner offline={offline} />
      <ForceUpdateModal visible={updateMinVer !== ""} minVersion={updateMinVer} bundleId=%q storeUrl={iosStoreUrl || undefined} />%s
      <Stack screenOptions={{ headerShown: false }}>
        <Stack.Screen name="(tabs)" />
        <Stack.Screen name="product/[id]" options={{ headerShown: true, title: "Product" }} />
        <Stack.Screen name="post/[id]" options={{ headerShown: true, title: "Article" }} />
        <Stack.Screen name="checkout" options={{ headerShown: true, title: "Checkout" }} />
        <Stack.Screen name="account/login" options={{ headerShown: true, title: "Sign In" }} />
        <Stack.Screen name="account/register" options={{ headerShown: true, title: "Create Account" }} />
        <Stack.Screen name="account/forgot-password" options={{ headerShown: true, title: "Reset Password" }} />
        <Stack.Screen name="account/orders" options={{ headerShown: true, title: "My Orders" }} />
        <Stack.Screen name="account/order/[id]" options={{ headerShown: true, title: "Order Details" }} />
        <Stack.Screen name="account/addresses" options={{ headerShown: true, title: "Saved Addresses" }} />
        <Stack.Screen name="account/downloads" options={{ headerShown: true, title: "Downloads" }} />
        <Stack.Screen name="account/wishlist" options={{ headerShown: true, title: "Saved & Wishlist" }} />
        <Stack.Screen name="delete-account" options={{ headerShown: true, title: "Delete Account" }} />
        <Stack.Screen name="report-content" options={{ headerShown: true, title: "Report Content" }} />
      </Stack>%s
    </StoreProvider>
);
}
`, bioImport, iosStoreURL, bundleID, bioOpen, bioClose)
	if err := writeText("src/app/_layout.tsx", rootLayoutTSX); err != nil {
		return ExportResult{}, err
	}

	if err := writeText("src/app/delete-account.tsx", `import React from "react";
import { SafeAreaView } from "react-native-safe-area-context";
import { useRouter } from "expo-router";
import { DeleteAccountScreen } from "../core/compliance/DeleteAccountScreen";
import { useStore } from "../core/state/StoreContext";
import { useThemeTokens } from "../hooks/useThemeTokens";

export default function DeleteAccountRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const { refreshProfile } = useStore();
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      <DeleteAccountScreen
        onDeleted={() => {
          void refreshProfile();
          router.replace("/(tabs)/" as never);
        }}
      />
    </SafeAreaView>
);
}
`); err != nil {
		return ExportResult{}, err
	}

	if err := writeText("src/app/report-content.tsx", `import React from "react";
import { SafeAreaView } from "react-native-safe-area-context";
import { useLocalSearchParams, useRouter } from "expo-router";
import { ReportCommentSheet } from "../core/compliance/ReportCommentSheet";
import { useThemeTokens } from "../hooks/useThemeTokens";

export default function ReportContentRoute() {
  const router = useRouter();
  const tokens = useThemeTokens();
  const params = useLocalSearchParams<{ targetId?: string; targetType?: string; authorName?: string }>();
  const parsedId = parseInt(params.targetId || "0", 10);
  const targetId = Number.isInteger(parsedId) && parsedId > 0 ? parsedId: 0;
  const targetType = params.targetType === "post" ? "post": "comment";
  const authorName = typeof params.authorName === "string" ? params.authorName: "";
  return (
    <SafeAreaView style={{ flex: 1, backgroundColor: tokens.bg }}>
      <ReportCommentSheet
        targetId={targetId}
        targetType={targetType}
        authorName={authorName}
        onSubmitted={() => router.back()}
        onBlocked={() => router.back()}
      />
    </SafeAreaView>
);
}
`); err != nil {
		return ExportResult{}, err
	}

	tabsLayout := buildTabsLayoutTSX(proj)
	if err := writeText("src/app/(tabs)/_layout.tsx", tabsLayout); err != nil {
		return ExportResult{}, err
	}

	for _, scr := range proj.Screens {
		if scr.Kind == "detail" {
			continue
		}
		routeFile := scr.ID
		if routeFile == "home" {
			routeFile = "index"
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
	accentCol := parseHexColor(nonEmpty(proj.Publish.IconAccentHex, proj.Theme.PrimaryHex), color.RGBA{R: 2, G: 132, B: 199, A: 255})
	bgCol := parseHexColor(nonEmpty(proj.Publish.SplashBG, "#090E17"), color.RGBA{R: 9, G: 14, B: 23, A: 255})
	sourceIcon := m.loadSourceIcon(proj.Slug)
	tmpIconDir, err := os.MkdirTemp("", "press2app-icons-*")
	if err != nil {
		return ExportResult{}, err
	}
	defer os.RemoveAll(tmpIconDir)
	generatedIconRelPaths, err := GenerateStoreIcons(sourceIcon, tmpIconDir, bgCol, accentCol)
	if err != nil {
		return ExportResult{}, err
	}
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
	// Copy lightweight embedded studio photography assets for Hero/Bento/Promo/Video/Stories starter parity
	if entries, rErr := fs.ReadDir(studioPhotoFS, "assets/studio"); rErr == nil {
		for _, ent := range entries {
			if ent.IsDir() {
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
					continue
				}
			}
			if wErr := os.WriteFile(destFull, rawPhoto, 0o644); wErr != nil {
				return ExportResult{}, wErr
			}
			filesWritten = append(filesWritten, relPhoto)
			nextHashes[relPhoto] = photoHash
		}
	}
	if sourceIcon != nil {
		logs = append(logs, "Resized custom uploaded icon via pure-Go Catmull-Rom -> opaque 1024x1024 icon.png, safe-zone adaptive-icon.png, 512x512 splash-icon.png, 48x48 favicon.png.")
	} else {
		logs = append(logs, "Generated store-ready opaque 1024x1024 icon.png, safe-zone adaptive-icon.png, 512x512 splash-icon.png, and 48x48 favicon.png.")
	}

	// 12. Optional Expo EAS config
	if p.IncludeEAS {
		easJSON := `{
  "cli": {
    "version": ">= 15.0.0"
  },
  "build": {
    "preview": {
      "distribution": "internal",
      "android": {
        "buildType": "apk"
      }
    },
    "production": {
      "android": {
        "buildType": "app-bundle"
      },
      "ios": {
        "simulator": false
      }
    }
  }
}
`
		if err := writeText("eas.json", easJSON); err != nil {
			return ExportResult{}, err
		}
		logs = append(logs, "Generated eas.json for free Expo EAS cloud builds.")
	}

	// 13. Optional GitHub Actions Cloud Build Workflow (valid GitHub Actions syntax; step-level env gate)
	if p.IncludeCI {
		ghWorkflow := `name: Build Mobile App (Android & iOS)

on:
  workflow_dispatch:
    inputs:
      platform:
        description: "Target platform"
        required: true
        default: "android"
        type: choice
        options:
          - android
          - ios
          - all

jobs:
  typecheck:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: "22"
      - run: npm install
      - run: npm run typecheck
`
		if p.IncludeEAS {
			ghWorkflow += `
  eas-build:
    needs: typecheck
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: actions/setup-node@v4
        with:
          node-version: "22"
      - name: Configure Expo EAS
        env:
          EXPO_TOKEN: ${{ secrets.EXPO_TOKEN }}
        if: ${{ env.EXPO_TOKEN != '' }}
        uses: expo/expo-github-action@v8
        with:
          eas-version: latest
          token: ${{ secrets.EXPO_TOKEN }}
      - name: Install dependencies
        env:
          EXPO_TOKEN: ${{ secrets.EXPO_TOKEN }}
        if: ${{ env.EXPO_TOKEN != '' }}
        run: npm install
      - name: Run EAS Cloud Build
        env:
          EXPO_TOKEN: ${{ secrets.EXPO_TOKEN }}
        if: ${{ env.EXPO_TOKEN != '' }}
        run: eas build --platform ${{ inputs.platform || 'android' }} --profile preview --non-interactive
`
		}
		if err := writeText(".github/workflows/build-mobile.yml", ghWorkflow); err != nil {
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

	proj.Publish.LastExportedDir = outDir
	proj.Publish.LastExportedAt = now
	_ = m.Save(proj)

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
		if ipc.ContainsWooAdminSecret(content) {
			return ipc.NewError(ipc.CodeSecretRejected, "Blocked hot-sync containing WooCommerce secret.", "", false)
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
	if err := write("src/app/(tabs)/_layout.tsx", buildTabsLayoutTSX(proj)); err != nil {
		return err
	}
	activeTabFiles := map[string]bool{
		"_layout.tsx": true,
	}
	for _, scr := range proj.Screens {
		if scr.Kind == "detail" {
			continue
		}
		routeFile := scr.ID
		if routeFile == "home" {
			routeFile = "index"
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

func buildTabsLayoutTSX(proj AppProject) string {
	declaredTabRoutes := map[string]bool{}
	var tabEntries []string
	for _, tab := range proj.BottomTabs {
		routeName := tab.ScreenID
		if routeName == "home" {
			routeName = "index"
		}
		if declaredTabRoutes[routeName] {
			continue
		}
		declaredTabRoutes[routeName] = true
		iconName := nonEmpty(tab.Icon, "circle")
		isCartTab := tab.ScreenID == "cart" || tab.Icon == "shopping-cart"
		if isCartTab {
			tabEntries = append(tabEntries, fmt.Sprintf(` <Tabs.Screen
        name=%q
        options={{
          title: %q,
          tabBarIcon: ({ color, size }) => <TabGlyph name=%q color={color} size={size} />,
          tabBarBadge: itemCount > 0 ? itemCount: undefined,
        }}
      />`, routeName, tab.Label, iconName))
		} else {
			tabEntries = append(tabEntries, fmt.Sprintf(` <Tabs.Screen
        name=%q
        options={{
          title: %q,
          tabBarIcon: ({ color, size }) => <TabGlyph name=%q color={color} size={size} />,
        }}
      />`, routeName, tab.Label, iconName))
		}
	}
	// Hide any non-detail screens that are not in BottomTabs using href: null.
	for _, scr := range proj.Screens {
		if scr.Kind == "detail" {
			continue
		}
		routeName := scr.ID
		if routeName == "home" {
			routeName = "index"
		}
		if !declaredTabRoutes[routeName] {
			declaredTabRoutes[routeName] = true
			tabEntries = append(tabEntries, fmt.Sprintf(` <Tabs.Screen name=%q options={{ href: null, title: %q }} />`, routeName, scr.Title))
		}
	}
	return fmt.Sprintf(`import React from "react";
import type { ColorValue } from "react-native";
import { Tabs } from "expo-router";
import { useSafeAreaInsets } from "react-native-safe-area-context";
import Feather from "@expo/vector-icons/Feather";
import { useStore } from "../../core/state/StoreContext";
import { useThemeTokens } from "../../hooks/useThemeTokens";

type FeatherGlyphName = React.ComponentProps<typeof Feather>["name"];

const TAB_ICON_MAP: Record<string, FeatherGlyphName> = {
  home: "home",
  "shopping-bag": "shopping-bag",
  "shopping-cart": "shopping-cart",
  search: "search",
  user: "user",
  contact: "mail",
  mail: "mail",
  email: "mail",
  inbox: "inbox",
  message: "message-circle",
  "message-circle": "message-circle",
  phone: "phone",
  newspaper: "book-open",
  "file-text": "file-text",
  bookmark: "bookmark",
  heart: "heart",
  calendar: "calendar",
  grid: "grid",
  compass: "compass",
  star: "star",
  layers: "layers",
  package: "package",
  "play-circle": "play-circle",
  headphones: "headphones",
  "book-open": "book-open",
  coffee: "coffee",
  briefcase: "briefcase",
  "map-pin": "map-pin",
  bell: "bell",
  tag: "tag",
  info: "info",
  settings: "settings",
};

function TabGlyph({ name, color, size }: { name: string; color: ColorValue; size: number }) {
  const glyph: FeatherGlyphName = TAB_ICON_MAP[(name || "").toLowerCase()] || "grid";
  return <Feather name={glyph} size={size} color={typeof color === "string" ? color : undefined} />;
}

export default function TabsLayout() {
  const { itemCount } = useStore();
  const tokens = useThemeTokens();
  const insets = useSafeAreaInsets();
  const bottomPad = Math.max(insets.bottom, 6);
  const borderCol = tokens.isDark ? "rgba(255,255,255,0.1)" : "rgba(15,23,42,0.1)";

  const computedTabBarStyle =
    tokens.tabBarStyle === "floating_pill"
      ? {
          position: "absolute" as const,
          left: 14,
          right: 14,
          bottom: Math.max(insets.bottom, 12),
          height: 66,
          paddingTop: 4,
          paddingBottom: 6,
          borderRadius: 999,
          borderTopWidth: 1,
          borderWidth: 1,
          borderColor: borderCol,
          backgroundColor: tokens.card,
          shadowColor: "#000000",
          shadowOpacity: 0.14,
          shadowRadius: 12,
          shadowOffset: { width: 0, height: 6 },
          elevation: 6,
        }
      : tokens.tabBarStyle === "top_line"
        ? {
            backgroundColor: tokens.card,
            borderTopWidth: 2,
            borderTopColor: tokens.accent,
            height: 64 + bottomPad,
            paddingTop: 4,
            paddingBottom: bottomPad,
          }
        : {
            backgroundColor: tokens.card,
            borderTopWidth: 1,
            borderTopColor: borderCol,
            height: 64 + bottomPad,
            paddingTop: 4,
            paddingBottom: bottomPad,
          };

  return (
    <Tabs
      screenOptions={{
        tabBarActiveTintColor: tokens.accent,
        tabBarInactiveTintColor: tokens.muted,
        tabBarStyle: computedTabBarStyle,
        tabBarIconStyle: {
          width: 24,
          height: 24,
          marginTop: 0,
          marginBottom: 2,
        },
        tabBarLabelStyle: {
          fontSize: 11,
          lineHeight: 15,
          fontWeight: "600",
          marginTop: 0,
          marginBottom: 0,
        },
        tabBarItemStyle: {
          paddingVertical: 0,
          justifyContent: "center",
        },
        headerShown: false,
      }}
    >
%s
    </Tabs>
  );
}
`, strings.Join(tabEntries, "\n"))
}

func buildStudioPhotosTS() string {
	return `// SleekLocal Press2App — Bundled Studio Photography Resolver
// Supports merchant HTTPS image_url values as well as starter photography keys cleanly offline & online.
import type { ImageSource } from "expo-image";

const STUDIO_PHOTO_ASSETS: Record<string, ImageSource> = {
  "hero-desk": require("../../../assets/studio/studio-hero-desk.jpg"),
  herodesk: require("../../../assets/studio/studio-hero-desk.jpg"),
  "modern-shop": require("../../../assets/studio/studio-hero-desk.jpg"),
  keyboard: require("../../../assets/studio/studio-keyboard.jpg"),
  headphones: require("../../../assets/studio/studio-headphones.jpg"),
  "podcast-audio": require("../../../assets/studio/studio-headphones.jpg"),
  pourover: require("../../../assets/studio/studio-pourover.jpg"),
  "restaurant-cafe": require("../../../assets/studio/studio-pourover.jpg"),
  sling: require("../../../assets/studio/studio-sling.jpg"),
  fashion: require("../../../assets/studio/studio-fashion.jpg"),
  "boutique-fashion": require("../../../assets/studio/studio-fashion.jpg"),
  grocery: require("../../../assets/studio/studio-grocery.jpg"),
  "grocery-quick-add": require("../../../assets/studio/studio-grocery.jpg"),
  editorial: require("../../../assets/studio/studio-editorial.jpg"),
  "news-magazine": require("../../../assets/studio/studio-editorial.jpg"),
  "business-services": require("../../../assets/studio/studio-editorial.jpg"),
  "courses-lms": require("../../../assets/studio/studio-editorial.jpg"),
  "directory-listings": require("../../../assets/studio/studio-hero-desk.jpg"),
};

export function resolveBlockImageSource(
  imageUrl?: string,
  photoKey?: string,
  fallbackKey?: string
): ImageSource | null {
  const cleanUrl = (imageUrl || "").trim();
  if (cleanUrl.startsWith("https://") || cleanUrl.startsWith("http://")) {
    return { uri: cleanUrl };
  }
  const key = (photoKey || "").trim().toLowerCase();
  if (key && STUDIO_PHOTO_ASSETS[key]) {
    return STUDIO_PHOTO_ASSETS[key];
  }
  const fb = (fallbackKey || "").trim().toLowerCase();
  if (fb && STUDIO_PHOTO_ASSETS[fb]) {
    return STUDIO_PHOTO_ASSETS[fb];
  }
  return null;
}
`
}

func parseHexColor(hexStr string, fallback color.RGBA) color.RGBA {
	s := strings.TrimPrefix(strings.TrimSpace(hexStr), "#")
	if len(s) != 6 {
		return fallback
	}
	r, err1 := strconv.ParseUint(s[0:2], 16, 8)
	g, err2 := strconv.ParseUint(s[2:4], 16, 8)
	b, err3 := strconv.ParseUint(s[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return fallback
	}
	return color.RGBA{R: uint8(r), G: uint8(g), B: uint8(b), A: 255}
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func nonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return strings.TrimSpace(v)
}

func sanitizeIdent(s string) string {
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		}
	}
	if b.Len() == 0 {
		return "Home"
	}
	return b.String()
}
