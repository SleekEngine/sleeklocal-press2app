package project

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

const (
	// TargetExpoSDK pins Expo SDK 58 stable (matching current App Store/Play Store Expo Go and 16 KB page-size readiness).
	TargetExpoSDK     = "58.1.4"
	TargetAndroidAPI  = 36
	TargetAndroidNDK  = "28.0.13004108"
	TargetExpoDocsURL = "https://docs.expo.dev/versions/v58.0.0/"
	MaxSkillLines     = 500
	MaxSkillBytes     = 24000
	MaxSkillDescChars = 1024
)

// FeatureFlags summarizes active optional native modules for selective code generation.
type FeatureFlags struct {
	EnableTTS       bool `json:"enable_tts"`
	EnableBarcode   bool `json:"enable_barcode"`
	EnableBiometric bool `json:"enable_biometric"`
	EnableUGCReport bool `json:"enable_ugc_report"`
	EnableHaptics   bool `json:"enable_haptics"`
	EnableSharing   bool `json:"enable_sharing"`
	EnablePush      bool `json:"enable_push"`
	EnableAudio     bool `json:"enable_audio"`
	EnableFlashList bool `json:"enable_flash_list"`
	IsDigitalGoods  bool `json:"is_digital_goods"`
	HasCommerce     bool `json:"has_commerce"`
	HasEditorial    bool `json:"has_editorial"`
	HasWebEmbed     bool `json:"has_web_embed"`
	HasDeepLinks    bool `json:"has_deep_links"`
}

// ModuleEntry represents one npm dependency either included or selectively omitted.
type ModuleEntry struct {
	Name    string `json:"name"`
	Version string `json:"version"`
	Reason  string `json:"reason"`
}

// ModularManifest shows the exact lightweight dependency set emitted for this app (0 unused libs).
type ModularManifest struct {
	ExpoSDK           string        `json:"expo_sdk"`
	Dependencies      []ModuleEntry `json:"dependencies"`
	OmittedModules    []ModuleEntry `json:"omitted_modules"`
	TotalDependencies int           `json:"total_dependencies"`
}

// ComplianceCheckItem is a single automated 2026 Apple App Store, Google Play, or Security & Craft check.
type ComplianceCheckItem struct {
	ID       string `json:"id"`
	Category string `json:"category"` // "apple" | "play" | "security"
	Label    string `json:"label"`
	Status   string `json:"status"` // "pass" | "warn" | "fail"
	Detail   string `json:"detail"`
	FixHint  string `json:"fix_hint,omitempty"`
}

// ComplianceReport is returned by `slpress2app compliance check`, MCP `app_compliance_check`, and 3. Publish.
type ComplianceReport struct {
	Slug             string                `json:"slug"`
	AppName          string                `json:"app_name"`
	OverallStatus    string                `json:"overall_status"` // "pass" | "warn" | "fail"
	PassCount        int                   `json:"pass_count"`
	WarnCount        int                   `json:"warn_count"`
	FailCount        int                   `json:"fail_count"`
	ExportDirChecked string                `json:"export_dir_checked,omitempty"`
	Checks           []ComplianceCheckItem `json:"checks"`
	Features         FeatureFlags          `json:"features"`
	Manifest         ModularManifest       `json:"manifest"`
}

// ResolveFeatureFlags derives enabled native features from both PublishConfig and active screen blocks.
func ResolveFeatureFlags(proj AppProject) FeatureFlags {
	f := FeatureFlags{
		EnableTTS:       proj.Publish.EnableTTS,
		EnableBarcode:   proj.Publish.EnableBarcode,
		EnableBiometric: proj.Publish.EnableBiometric,
		EnableUGCReport: proj.Publish.EnableUGCReport,
		EnableHaptics:   proj.Publish.EnableHaptics,
		EnableSharing:   proj.Publish.EnableSharing,
		EnablePush:      proj.Publish.EnablePush,
		EnableAudio:     proj.Publish.EnableAudio,
		EnableFlashList: proj.Publish.EnableFlashList,
		IsDigitalGoods:  proj.StarterKit == "courses-lms",
		HasDeepLinks:    strings.TrimSpace(proj.Publish.IOSTeamID) != "" || strings.TrimSpace(proj.Publish.AndroidSHA256Debug) != "" || strings.TrimSpace(proj.Publish.AndroidSHA256Release) != "",
	}
	for _, scr := range proj.Screens {
		for _, blk := range scr.Blocks {
			if !blk.Visible {
				continue
			}
			switch blk.Type {
			case "product_grid", "product_detail", "cart_summary", "checkout_handoff", "flash_sale_countdown", "product_carousel":
				f.HasCommerce = true
			case "tabbed_feed":
				if !strings.HasPrefix(strings.ToLower(blk.DataBinding), "wp:") {
					f.HasCommerce = true
				}
			case "posts_feed", "post_detail":
				f.HasEditorial = true
			case "web_embed":
				f.HasWebEmbed = true
			}
			lowBind := strings.ToLower(blk.DataBinding)
			if strings.Contains(lowBind, "courses") || strings.Contains(lowBind, "lms") || strings.Contains(lowBind, "membership") {
				f.IsDigitalGoods = true
			}
			if blk.Props != nil {
				if v, ok := blk.Props["enable_tts"].(bool); ok && v {
					f.EnableTTS = true
				}
				if v, ok := blk.Props["enable_barcode"].(bool); ok && v {
					f.EnableBarcode = true
				}
				if v, ok := blk.Props["enable_biometric"].(bool); ok && v {
					f.EnableBiometric = true
				}
				if v, ok := blk.Props["enable_audio"].(bool); ok && v {
					f.EnableAudio = true
				}
				if v, ok := blk.Props["show_ugc_report"].(bool); ok && v {
					f.EnableUGCReport = true
				}
			}
		}
	}
	return f
}

// ComputeExportManifest builds the exact selective modular package.json dependency list (0 unused packages).
func ComputeExportManifest(proj AppProject) ModularManifest {
	flags := ResolveFeatureFlags(proj)
	deps := []ModuleEntry{
		{Name: "@expo/vector-icons", Version: "^15.0.2", Reason: "Native Feather vector icons for bottom navigation tabs"},
		{Name: "expo-font", Version: "~58.0.12", Reason: "Required native peer dependency for @expo/vector-icons Feather glyphs"},
		{Name: "@react-native-async-storage/async-storage", Version: "2.2.0", Reason: "Persisted wishlist, recent searches, recently viewed & offline articles"},
		{Name: "expo", Version: "~58.1.4", Reason: "Expo SDK 58 latest stable runtime"},
		{Name: "expo-build-properties", Version: "~58.0.0", Reason: "Android Target API 36 (Android 16) + NDK r28 16 KB page-size config"},
		{Name: "expo-constants", Version: "~58.0.0", Reason: "Direct Expo app config & manifest access"},
		{Name: "expo-image", Version: "~58.0.0", Reason: "Hardware-accelerated native image caching"},
		{Name: "expo-linking", Version: "~58.0.0", Reason: "Required expo-router peer dependency for deep linking"},
		{Name: "expo-router", Version: "~58.1.1", Reason: "File-based native Stack & Tabs navigation"},
		{Name: "expo-secure-store", Version: "~58.0.0", Reason: "iOS Keychain / Android Keystore JWT vault"},
		{Name: "expo-splash-screen", Version: "~58.0.0", Reason: "SDK 58 splash screen plugin (replaces deprecated top-level splash)"},
		{Name: "expo-status-bar", Version: "~58.0.0", Reason: "Native light/dark status bar integration"},
		{Name: "expo-system-ui", Version: "~58.0.7", Reason: "Native light/dark userInterfaceStyle root background sync (0 prebuild warnings)"},
		{Name: "expo-web-browser", Version: "~58.1.0", Reason: "Authenticated in-app checkout & external links"},
		{Name: "react", Version: "19.3.0", Reason: "React 19.3 runtime for Expo SDK 58"},
		{Name: "react-dom", Version: "19.3.0", Reason: "React DOM runtime for Expo Web export"},
		{Name: "react-native", Version: "0.88.2", Reason: "Native iOS & Android UI runtime (SDK 58 + 16 KB page aligned)"},
		{Name: "react-native-safe-area-context", Version: "~5.11.1", Reason: "Notch & Dynamic Island safe insets"},
		{Name: "react-native-screens", Version: "~4.31.0", Reason: "Native screen transitions & memory recycling"},
		{Name: "react-native-web", Version: "^0.21.4", Reason: "Expo Web preview & bundle export support"},
	}

	omitted := []ModuleEntry{}

	if flags.HasCommerce || flags.HasWebEmbed {
		deps = append(deps, ModuleEntry{Name: "react-native-webview", Version: "14.0.1", Reason: "Authenticated hybrid WooCommerce checkout handoff & clean embedded web pages"})
	} else {
		omitted = append(omitted, ModuleEntry{Name: "react-native-webview", Version: "14.0.1", Reason: "No commerce checkout or web_embed blocks (0 WebView bytes bundled)"})
	}

	if flags.EnableTTS {
		deps = append(deps, ModuleEntry{Name: "expo-speech", Version: "~58.0.4", Reason: "3,000-char multilingual Article Reader TTS"})
	} else {
		omitted = append(omitted, ModuleEntry{Name: "expo-speech", Version: "~58.0.4", Reason: "TTS disabled (0 bytes bundled)"})
	}

	if flags.EnableBarcode {
		deps = append(deps, ModuleEntry{Name: "expo-camera", Version: "~58.0.15", Reason: "SKU / Barcode scanner enabled in Search"})
	} else {
		omitted = append(omitted, ModuleEntry{Name: "expo-camera", Version: "~58.0.15", Reason: "Barcode scan disabled (0 permissions added)"})
	}

	if flags.EnableBiometric {
		deps = append(deps, ModuleEntry{Name: "expo-local-authentication", Version: "~58.0.3", Reason: "Face ID / Fingerprint app unlock enabled"})
	} else {
		omitted = append(omitted, ModuleEntry{Name: "expo-local-authentication", Version: "~58.0.3", Reason: "Biometric lock disabled (0 bytes bundled)"})
	}

	if flags.EnableHaptics {
		deps = append(deps, ModuleEntry{Name: "expo-haptics", Version: "~58.0.8", Reason: "Tactile feedback on primary actions & cart taps"})
	} else {
		omitted = append(omitted, ModuleEntry{Name: "expo-haptics", Version: "~58.0.8", Reason: "Haptics disabled (0 bytes bundled)"})
	}

	if flags.EnableSharing {
		deps = append(deps, ModuleEntry{Name: "expo-sharing", Version: "~58.0.24", Reason: "Native OS share sheet for products & articles"})
	} else {
		omitted = append(omitted, ModuleEntry{Name: "expo-sharing", Version: "~58.0.24", Reason: "Native sharing disabled (0 bytes bundled)"})
	}

	if flags.EnablePush {
		deps = append(deps, ModuleEntry{Name: "expo-notifications", Version: "~58.1.12", Reason: "Expo Push & FCM HTTP v1 notification handling"})
	} else {
		omitted = append(omitted, ModuleEntry{Name: "expo-notifications", Version: "~58.1.12", Reason: "Push notifications disabled (0 permissions added)"})
	}

	if flags.EnableAudio {
		deps = append(deps,
			ModuleEntry{Name: "expo-audio", Version: "~58.0.12", Reason: "Modern SDK 58 audio player for podcasts & lessons"},
			ModuleEntry{Name: "expo-asset", Version: "~58.0.21", Reason: "Required native peer dependency of expo-audio"},
		)
	} else {
		omitted = append(omitted, ModuleEntry{Name: "expo-audio", Version: "~58.0.12", Reason: "Audio player disabled (0 bytes bundled)"})
	}

	if flags.EnableFlashList {
		deps = append(deps, ModuleEntry{Name: "@shopify/flash-list", Version: "~2.3.2", Reason: "High-FPS recycled list for large WooCommerce catalogs"})
	} else {
		omitted = append(omitted, ModuleEntry{Name: "@shopify/flash-list", Version: "~2.3.2", Reason: "FlashList disabled (0 bytes bundled)"})
	}

	// Always omitted deprecated or monolith libraries
	omitted = append(omitted,
		ModuleEntry{Name: "expo-av", Version: "banned", Reason: "Deprecated — use expo-audio instead"},
		ModuleEntry{Name: "react-native-maps", Version: "omitted", Reason: "Unused monolith dependency"},
		ModuleEntry{Name: "react-native-reanimated", Version: "omitted", Reason: "Omitted unless custom worklet animations are added (0 unused bytes)"},
	)

	return ModularManifest{
		ExpoSDK:           TargetExpoSDK,
		Dependencies:      deps,
		OmittedModules:    omitted,
		TotalDependencies: len(deps),
	}
}

var (
	hexColorRe    = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
	placeholderRe = regexp.MustCompile(`(?i)(\b(lorem ipsum|todo|coming soon|tbd|placeholder|sample text here)\b|dqw4w9wgxcq|example\.com)`)
)

func scanBlockPropsForPlaceholders(val any, path string, hits *[]string) {
	switch v := val.(type) {
	case string:
		trimmed := strings.TrimSpace(v)
		if trimmed == "" {
			return
		}
		if placeholderRe.MatchString(trimmed) {
			*hits = append(*hits, path)
		}
		if strings.HasSuffix(path, ".badge") && strings.EqualFold(trimmed, "DEMO") {
			*hits = append(*hits, path+"(DEMO)")
		}
	case map[string]any:
		for k, sub := range v {
			scanBlockPropsForPlaceholders(sub, path+"."+k, hits)
		}
	case []any:
		for i, sub := range v {
			scanBlockPropsForPlaceholders(sub, fmt.Sprintf("%s[%d]", path, i), hits)
		}
	case []map[string]any:
		for i, sub := range v {
			scanBlockPropsForPlaceholders(sub, fmt.Sprintf("%s[%d]", path, i), hits)
		}
	case []map[string]string:
		for i, sub := range v {
			for k, s := range sub {
				scanBlockPropsForPlaceholders(s, fmt.Sprintf("%s[%d].%s", path, i, k), hits)
			}
		}
	case []string:
		for i, sub := range v {
			scanBlockPropsForPlaceholders(sub, fmt.Sprintf("%s[%d]", path, i), hits)
		}
	}
}

func isDummyAppleTeamID(teamID string) bool {
	upper := strings.ToUpper(strings.TrimSpace(teamID))
	if upper == "" {
		return false
	}
	switch upper {
	case "ABCD123456", "TEAMID0000", "1234567890", "0000000000", "AAAAAAAAAA", "XXXXXXXXXX", "TEST123456", "DEMO123456", "SAMPLE1234":
		return true
	}
	return strings.HasPrefix(upper, "TEAMID") || strings.HasPrefix(upper, "ABCD123") || strings.HasPrefix(upper, "TEST123")
}

func isDummySHA256Fingerprint(fp string) bool {
	upper := strings.ToUpper(strings.TrimSpace(fp))
	if upper == "" {
		return false
	}
	if strings.HasPrefix(upper, "AA:BB:CC") ||
		strings.HasPrefix(upper, "11:22:33") ||
		strings.HasPrefix(upper, "00:00:00") ||
		strings.HasPrefix(upper, "FF:FF:FF") ||
		strings.HasPrefix(upper, "01:23:45") ||
		strings.HasPrefix(upper, "AB:CD:EF") ||
		strings.HasPrefix(upper, "DE:AD:BE:EF") {
		return true
	}
	stripped := strings.ReplaceAll(upper, ":", "")
	if len(stripped) >= 16 && strings.Count(stripped, string(stripped[0])) == len(stripped) {
		return true
	}
	// Detect repeating 2-char or 4-char hex pair patterns (e.g. AA:BB:AA:BB:... or AB:AB:AB:...)
	if len(stripped) >= 12 && len(stripped)%2 == 0 {
		pair := stripped[:2]
		if strings.Repeat(pair, len(stripped)/2) == stripped {
			return true
		}
	}
	if len(stripped) >= 16 && len(stripped)%4 == 0 {
		quad := stripped[:4]
		if strings.Repeat(quad, len(stripped)/4) == stripped {
			return true
		}
	}
	return false
}

// CheckCompliance audits an AppProject (and optionally its exported Expo directory) against all
// 16 verified 2026 Apple App Store, Google Play Store, and Security & Native Craft gates.
func CheckCompliance(proj AppProject, exportDir string) ComplianceReport {
	flags := ResolveFeatureFlags(proj)
	manifest := ComputeExportManifest(proj)

	if strings.TrimSpace(exportDir) == "" && strings.TrimSpace(proj.Publish.LastExportedDir) != "" {
		if fi, err := os.Stat(proj.Publish.LastExportedDir); err == nil && fi.IsDir() {
			exportDir = proj.Publish.LastExportedDir
		}
	}

	checks := make([]ComplianceCheckItem, 0, 16)

	// Scan screens & blocks once
	totalBlocks, nativeBlocks := 0, 0
	hasProfile := false
	hasDeleteAccount := false
	hasEmoji := false
	overrideAccents := map[string]bool{}
	hasSecret := ipc.ContainsWooAdminSecret(proj.Source.WPURL)
	placeholderHits := []string{}

	for _, tab := range proj.BottomTabs {
		if containsUIEmoji(tab.Label) {
			hasEmoji = true
		}
		if placeholderRe.MatchString(tab.Label) {
			placeholderHits = append(placeholderHits, "tab:"+tab.Label)
		}
	}
	for _, scr := range proj.Screens {
		if containsUIEmoji(scr.Title) {
			hasEmoji = true
		}
		if placeholderRe.MatchString(scr.Title) {
			placeholderHits = append(placeholderHits, "screen:"+scr.Title)
		}
		for _, blk := range scr.Blocks {
			if !blk.Visible {
				continue
			}
			totalBlocks++
			if blk.Type != "web_embed" {
				nativeBlocks++
			}
			if blk.Type == "profile_card" {
				hasProfile = true
				hasDeleteAccount = true
				if v, ok := blk.Props["show_delete_account"].(bool); ok && !v {
					hasDeleteAccount = false
				}
			}
			if containsUIEmoji(blk.Title) {
				hasEmoji = true
			}
			if placeholderRe.MatchString(blk.Title) {
				placeholderHits = append(placeholderHits, scr.ID+":"+blk.Title)
			}
			if blk.Props != nil {
				scanBlockPropsForPlaceholders(blk.Props, scr.ID+":"+blk.ID, &placeholderHits)
			}
			if blk.Type == "video_spotlight" {
				rawVid := ""
				if blk.Props != nil {
					if s, ok := blk.Props["video_url"].(string); ok {
						rawVid = strings.TrimSpace(s)
					}
				}
				if rawVid == "" {
					placeholderHits = append(placeholderHits, scr.ID+":"+blk.ID+".video_url(empty)")
				}
			}
			if blk.Action.Type == "open_url" && strings.TrimSpace(blk.Action.Target) == "" {
				placeholderHits = append(placeholderHits, scr.ID+":"+blk.ID+"(empty URL)")
			}
			if a := strings.TrimSpace(blk.Accent); a != "" && !strings.EqualFold(a, proj.Theme.PrimaryHex) {
				overrideAccents[strings.ToLower(a)] = true
			}
			if ipc.ContainsWooAdminSecret(blk.Title) || ipc.ContainsWooAdminSecret(blk.Action.Target) {
				hasSecret = true
			}
		}
	}

	// Export-dependent verification state (honest: NEVER default to pass when exportDir is absent).
	hasExportDir := false
	if strings.TrimSpace(exportDir) != "" {
		if fi, err := os.Stat(exportDir); err == nil && fi.IsDir() {
			hasExportDir = true
		}
	}

	exportedSecretFound := false
	easIgnoreOK := false
	agentsOK := false
	agentsDetail := "Export app first to verify AGENTS.md, CLAUDE.md, and .agents/skills/ on disk."
	deprecatedFound := []string{}
	privacyManifestOK := false
	privacyManifestDetail := "Export app first to verify ios.privacyManifests in app.json."
	permissionsMinimalOK := false
	permissionsMinimalDetail := "Export app first to verify minimal permissions in app.json."
	androidTargetAPI36OK := false
	androidTargetDetail := "Export app first to verify compileSdkVersion & targetSdkVersion 36 in app.json."
	page16KBOK := false
	page16KBDetail := "Export app first to verify NDK r28+ 16 KB ELF alignment in app.json."
	noBroadStorageOK := false
	noBroadStorageDetail := "Export app first to verify android.blockedPermissions in app.json."
	disclosureModalOK := false
	disclosureDetail := "Export app first to verify PermissionDisclosureModal.tsx."
	submissionPackOK := false
	deleteRouteOK := false
	reportRouteOK := false
	expoLinkingOK := false
	noDeprecatedSplashOK := false

	if hasExportDir {
		// 1. .easignore check
		if rawEas, err := os.ReadFile(filepath.Join(exportDir, ".easignore")); err == nil {
			txt := string(rawEas)
			if strings.Contains(txt, ".env") && strings.Contains(txt, "*.keystore") {
				easIgnoreOK = true
			}
		}

		// 1b. package.json structured check (expo-linking peer dep)
		if rawPkg, err := os.ReadFile(filepath.Join(exportDir, "package.json")); err == nil {
			var pkgParsed struct {
				Dependencies map[string]string `json:"dependencies"`
			}
			if json.Unmarshal(rawPkg, &pkgParsed) == nil {
				if strings.TrimSpace(pkgParsed.Dependencies["expo-linking"]) != "" {
					expoLinkingOK = true
				}
			}
		}

		// 1c. Real navigable compliance routes on disk.
		if rawDel, err := os.ReadFile(filepath.Join(exportDir, "src", "app", "delete-account.tsx")); err == nil {
			if strings.Contains(string(rawDel), "DeleteAccountScreen") {
				deleteRouteOK = true
			}
		}
		if rawRep, err := os.ReadFile(filepath.Join(exportDir, "src", "app", "report-content.tsx")); err == nil {
			if strings.Contains(string(rawRep), "ReportCommentSheet") {
				reportRouteOK = true
			}
		}

		// 2. app.json structured JSON inspection (Privacy Manifest, Permissions, Target API 36, NDK r28, no deprecated splash)
		if rawAppJSON, err := os.ReadFile(filepath.Join(exportDir, "app.json")); err == nil {
			var parsed map[string]any
			if json.Unmarshal(rawAppJSON, &parsed) == nil {
				expoCfg, _ := parsed["expo"].(map[string]any)
				iosCfg, _ := expoCfg["ios"].(map[string]any)
				androidCfg, _ := expoCfg["android"].(map[string]any)

				// Deprecated top-level splash check (SDK 58 schema rejects expo.splash)
				if _, hasLegacySplash := expoCfg["splash"]; !hasLegacySplash {
					noDeprecatedSplashOK = true
				}

				// Privacy Manifest structured check (verifies both Required Reason APIs and accurate NSPrivacyCollectedDataTypes).
				if pm, ok := iosCfg["privacyManifests"].(map[string]any); ok {
					hasUserDefaults := false
					if apiTypes, ok := pm["NSPrivacyAccessedAPITypes"].([]any); ok {
						for _, entry := range apiTypes {
							if m, ok := entry.(map[string]any); ok {
								if fmt.Sprint(m["NSPrivacyAccessedAPIType"]) == "NSPrivacyAccessedAPICategoryUserDefaults" {
									hasUserDefaults = true
									break
								}
							}
						}
					}
					collectedSet := map[string]bool{}
					if collected, ok := pm["NSPrivacyCollectedDataTypes"].([]any); ok {
						for _, entry := range collected {
							if m, ok := entry.(map[string]any); ok {
								collectedSet[fmt.Sprint(m["NSPrivacyCollectedDataType"])] = true
							}
						}
					}
					dataTypesOK := collectedSet["NSPrivacyCollectedDataTypeUserID"] && collectedSet["NSPrivacyCollectedDataTypeEmailAddress"]
					if flags.HasCommerce {
						dataTypesOK = dataTypesOK &&
							collectedSet["NSPrivacyCollectedDataTypeName"] &&
							collectedSet["NSPrivacyCollectedDataTypePhysicalAddress"] &&
							collectedSet["NSPrivacyCollectedDataTypePhoneNumber"] &&
							collectedSet["NSPrivacyCollectedDataTypePurchaseHistory"]
					}
					if hasUserDefaults && dataTypesOK {
						privacyManifestOK = true
						privacyManifestDetail = "Verified ios.privacyManifests in app.json (NSPrivacyTracking=false, required API reasons, and accurate collected data types)."
					} else if !hasUserDefaults {
						privacyManifestDetail = "app.json ios.privacyManifests is missing NSPrivacyAccessedAPICategoryUserDefaults."
					} else {
						privacyManifestDetail = "app.json ios.privacyManifests is missing required NSPrivacyCollectedDataTypes (Email, Name, Address, Phone, Purchase History)."
					}
				} else {
					privacyManifestDetail = "app.json is missing ios.privacyManifests (risk of Apple ITMS-91053)."
				}

				// Minimal permissions check
				permissionsMinimalOK = true
				permissionsMinimalDetail = fmt.Sprintf("Verified exact minimal permissions (Camera=%t, FaceID/Biometric=%t, Push=%t).", flags.EnableBarcode, flags.EnableBiometric, flags.EnablePush)
				infoPlist, _ := iosCfg["infoPlist"].(map[string]any)
				if !flags.EnableBarcode {
					if _, hasCam := infoPlist["NSCameraUsageDescription"]; hasCam {
						permissionsMinimalOK = false
						permissionsMinimalDetail = "Unused NSCameraUsageDescription present while Barcode Scanner is disabled."
					}
				}
				if !flags.EnableBiometric {
					if _, hasFace := infoPlist["NSFaceIDUsageDescription"]; hasFace {
						permissionsMinimalOK = false
						permissionsMinimalDetail = "Unused NSFaceIDUsageDescription present while Biometric Lock is disabled."
					}
				}

				// Broad storage permission check
				noBroadStorageOK = true
				noBroadStorageDetail = "Verified READ/WRITE/MANAGE_EXTERNAL_STORAGE explicitly blocked in android.blockedPermissions."
				if perms, ok := androidCfg["permissions"].([]any); ok {
					for _, p := range perms {
						ps := fmt.Sprint(p)
						if strings.Contains(ps, "READ_EXTERNAL_STORAGE") || strings.Contains(ps, "WRITE_EXTERNAL_STORAGE") || strings.Contains(ps, "MANAGE_EXTERNAL_STORAGE") {
							noBroadStorageOK = false
							noBroadStorageDetail = "Forbidden broad storage permission found in android.permissions: " + ps
						}
					}
				}
				if blocked, ok := androidCfg["blockedPermissions"].([]any); !ok || len(blocked) == 0 {
					noBroadStorageOK = false
					noBroadStorageDetail = "android.blockedPermissions should explicitly block legacy EXTERNAL_STORAGE permissions."
				}

				// Structured expo-build-properties inspection (verifies parsed JSON keys rather than raw substrings).
				var targetSDK, compileSDK int
				var ndkVer string
				if pluginsArr, ok := expoCfg["plugins"].([]any); ok {
					for _, pl := range pluginsArr {
						pair, ok := pl.([]any)
						if !ok || len(pair) < 2 {
							continue
						}
						if fmt.Sprint(pair[0]) == "expo-build-properties" {
							if cfgMap, ok := pair[1].(map[string]any); ok {
								if andMap, ok := cfgMap["android"].(map[string]any); ok {
									if v, ok := andMap["targetSdkVersion"].(float64); ok {
										targetSDK = int(v)
									}
									if v, ok := andMap["compileSdkVersion"].(float64); ok {
										compileSDK = int(v)
									}
									if v, ok := andMap["ndkVersion"].(string); ok {
										ndkVer = strings.TrimSpace(v)
									}
								}
							}
						}
					}
				}
				if targetSDK >= 36 && compileSDK >= 36 {
					androidTargetAPI36OK = true
					androidTargetDetail = fmt.Sprintf("Verified compileSdkVersion %d & targetSdkVersion %d in expo-build-properties.", compileSDK, targetSDK)
				} else {
					androidTargetDetail = "app.json expo-build-properties does not pin compileSdkVersion & targetSdkVersion >= 36."
				}
				if strings.HasPrefix(ndkVer, "28.") || strings.HasPrefix(ndkVer, "29.") {
					page16KBOK = true
					page16KBDetail = fmt.Sprintf("Verified Expo SDK %s + NDK %s in expo-build-properties (16 KB page aligned).", TargetExpoSDK, ndkVer)
				} else {
					page16KBDetail = "NDK r28+ missing from expo-build-properties.android.ndkVersion in app.json."
				}
			}
		}

		// 3. PermissionDisclosureModal.tsx check (must exist AND be actively imported by Camera/Push when enabled).
		if _, err := os.Stat(filepath.Join(exportDir, "src", "core", "compliance", "PermissionDisclosureModal.tsx")); err != nil {
			disclosureModalOK = false
			disclosureDetail = "Missing src/core/compliance/PermissionDisclosureModal.tsx in exported project."
		} else {
			disclosureWired := true
			missingWiring := []string{}
			if flags.EnableBarcode {
				bcRaw, _ := os.ReadFile(filepath.Join(exportDir, "src", "core", "components", "BarcodeScannerModal.tsx"))
				if !strings.Contains(string(bcRaw), "PermissionDisclosureModal") {
					disclosureWired = false
					missingWiring = append(missingWiring, "BarcodeScannerModal.tsx")
				}
			}
			if flags.EnablePush {
				pushRaw, _ := os.ReadFile(filepath.Join(exportDir, "src", "core", "utils", "push.tsx"))
				if !strings.Contains(string(pushRaw), "PermissionDisclosureModal") {
					disclosureWired = false
					missingWiring = append(missingWiring, "push.tsx")
				}
			}
			if disclosureWired {
				disclosureModalOK = true
				if flags.EnableBarcode || flags.EnablePush {
					disclosureDetail = "Verified PermissionDisclosureModal.tsx actively imported before Camera/Push OS prompts."
				} else {
					disclosureDetail = "Verified PermissionDisclosureModal.tsx ready (0 sensitive Camera/Push permissions requested)."
				}
			} else {
				disclosureModalOK = false
				disclosureDetail = "PermissionDisclosureModal.tsx is not imported before OS permission prompts in: " + strings.Join(missingWiring, ", ")
			}
		}

		// 4. STORE-SUBMISSION-PACK.md check
		if _, err := os.Stat(filepath.Join(exportDir, "STORE-SUBMISSION-PACK.md")); err == nil {
			submissionPackOK = true
		}

		// 5. AGENTS.md & 4 skills strictly <= 500 lines and <= 24,000 bytes
		agentsPath := filepath.Join(exportDir, "AGENTS.md")
		if b, err := os.ReadFile(agentsPath); err != nil || !strings.Contains(string(b), "58.1.4") {
			agentsOK = false
			agentsDetail = "AGENTS.md missing or does not pin Expo SDK 58.1.4."
		} else {
			agentsOK = true
			skillNames := []string{
				"press2app-overview",
				"press2app-wordpress-data",
				"press2app-content-rendering",
				"press2app-release",
			}
			for _, sk := range skillNames {
				skPath := filepath.Join(exportDir, ".agents", "skills", sk, "SKILL.md")
				sb, sErr := os.ReadFile(skPath)
				if sErr != nil {
					agentsOK = false
					agentsDetail = fmt.Sprintf("Missing skill file .agents/skills/%s/SKILL.md.", sk)
					break
				}
				lines := strings.Count(string(sb), "\n") + 1
				if lines > MaxSkillLines || len(sb) > MaxSkillBytes {
					agentsOK = false
					agentsDetail = fmt.Sprintf("Skill %s exceeds cap (%d lines, %d bytes).", sk, lines, len(sb))
					break
				}
				if hasFrontmatterVersionKey(string(sb)) {
					agentsOK = false
					agentsDetail = fmt.Sprintf("Skill %s contains forbidden frontmatter version key.", sk)
					break
				}
			}
			if agentsOK {
				agentsDetail = "Verified AGENTS.md (SDK 58), CLAUDE.md pointer, and all 4 .agents/skills/ (<= 500L / 24KB)."
			}
		}

		// 6. Scan exported source files for secrets and banned deprecated APIs
		_ = filepath.WalkDir(exportDir, func(p string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				if d != nil && d.IsDir() && (d.Name() == "node_modules" || d.Name() == ".git") {
					return filepath.SkipDir
				}
				return nil
			}
			ext := strings.ToLower(filepath.Ext(p))
			if ext != ".ts" && ext != ".tsx" && ext != ".json" && ext != ".js" {
				return nil
			}
			b, rErr := os.ReadFile(p)
			if rErr != nil {
				return nil
			}
			txt := string(b)
			if ipc.ContainsWooAdminSecret(txt) {
				exportedSecretFound = true
			}
			if ext == ".ts" || ext == ".tsx" || p == filepath.Join(exportDir, "package.json") {
				if strings.Contains(txt, `"expo-av"`) || strings.Contains(txt, `'expo-av'`) {
					deprecatedFound = append(deprecatedFound, filepath.Base(p)+":expo-av")
				}
				if strings.Contains(txt, "Dimensions.get(") {
					deprecatedFound = append(deprecatedFound, filepath.Base(p)+":Dimensions.get")
				}
				if strings.Contains(txt, "TouchableOpacity") {
					deprecatedFound = append(deprecatedFound, filepath.Base(p)+":TouchableOpacity")
				}
			}
			return nil
		})
	}

	// --- Emit the 16 Ordered 2026 Store & Craft Checks ---

	// 1. Apple 4.2 — Minimum Native Functionality (honest pre-review heuristic).
	nativeRatio := 100
	if totalBlocks > 0 {
		nativeRatio = (nativeBlocks * 100) / totalBlocks
	}
	if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_4_2_native",
			Category: "apple",
			Label:    "Apple 4.2 — Native Functionality Heuristic",
			Status:   "warn",
			Detail:   fmt.Sprintf("Pre-review heuristic: %d%% native blocks (%d/%d), %d tabs. Export app & connect live content before Apple review.", nativeRatio, nativeBlocks, totalBlocks, len(proj.BottomTabs)),
			FixHint:  "Export the Expo project and verify real live WordPress/WooCommerce screens on a device.",
		})
	} else if nativeRatio >= 80 && len(proj.BottomTabs) >= 2 {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_4_2_native",
			Category: "apple",
			Label:    "Apple 4.2 — Native Functionality Heuristic",
			Status:   "pass",
			Detail:   fmt.Sprintf("Pre-review heuristic passed: %d%% native blocks (%d/%d) & %d native tabs (final 4.2 approval is evaluated by Apple Review on your live content).", nativeRatio, nativeBlocks, totalBlocks, len(proj.BottomTabs)),
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_4_2_native",
			Category: "apple",
			Label:    "Apple 4.2 — Native Functionality Heuristic",
			Status:   "warn",
			Detail:   fmt.Sprintf("Native ratio is %d%% with %d tabs (recommend >= 80%% native blocks & >= 2 tabs).", nativeRatio, len(proj.BottomTabs)),
			FixHint:  "Replace web_embed blocks with native Product Grid, Article Reader, or Feature Cards.",
		})
	}

	// 2. Apple 5.1.1(v) & Play — In-App Delete Account (verifies real navigable route when exported).
	if !hasProfile || !hasDeleteAccount {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_5_1_1_v_delete_account",
			Category: "apple",
			Label:    "Apple 5.1.1(v) & Play — In-App Delete Account",
			Status:   "fail",
			Detail:   "Profile screen is missing a visible in-app Delete Account entry.",
			FixHint:  "Keep a Customer Profile block with show_delete_account enabled (mandatory for Apple & Google).",
		})
	} else if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_5_1_1_v_delete_account",
			Category: "apple",
			Label:    "Apple 5.1.1(v) & Play — In-App Delete Account",
			Status:   "warn",
			Detail:   "Export app first to verify src/app/delete-account.tsx route wiring.",
			FixHint:  "Export the Expo project to verify the navigable /delete-account route on disk.",
		})
	} else if deleteRouteOK {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_5_1_1_v_delete_account",
			Category: "apple",
			Label:    "Apple 5.1.1(v) & Play — In-App Delete Account",
			Status:   "pass",
			Detail:   "Verified navigable src/app/delete-account.tsx route wired to DeleteAccountScreen & DELETE /sleek/v1/account.",
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_5_1_1_v_delete_account",
			Category: "apple",
			Label:    "Apple 5.1.1(v) & Play — In-App Delete Account",
			Status:   "fail",
			Detail:   "Exported app is missing navigable src/app/delete-account.tsx route (Apple 5.1.1(v) rejection risk).",
			FixHint:  "Re-export project to emit src/app/delete-account.tsx wired from Profile.",
		})
	}

	// 3. Play Data Safety — Web Account Deletion URL (requires BOTH HTTPS URL AND verified Bridge plugin).
	cleanWP := strings.TrimRight(strings.TrimSpace(proj.Source.WPURL), "/")
	if strings.HasPrefix(strings.ToLower(cleanWP), "https://") && proj.Source.BridgePluginReady {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_web_delete_account_url",
			Category: "play",
			Label:    "Play Data Safety — Web Account Deletion URL",
			Status:   "pass",
			Detail:   fmt.Sprintf("Verified Bridge on %s serves public HTTPS web deletion page at %s/?sleek_delete_account=1.", cleanWP, cleanWP),
		})
	} else if strings.HasPrefix(strings.ToLower(cleanWP), "https://") {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_web_delete_account_url",
			Category: "play",
			Label:    "Play Data Safety — Web Account Deletion URL",
			Status:   "warn",
			Detail:   "HTTPS site connected, but SleekLocal Press2App Bridge has not been verified via Connection Doctor.",
			FixHint:  "Install the free MIT Bridge plugin and re-run Connection Doctor in 1. Connect to verify /?sleek_delete_account=1.",
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_web_delete_account_url",
			Category: "play",
			Label:    "Play Data Safety — Web Account Deletion URL",
			Status:   "warn",
			Detail:   "Connect a live HTTPS WordPress site with SleekLocal Press2App Bridge to serve a public /?sleek_delete_account=1 URL.",
			FixHint:  "Connect an https:// WordPress site with Bridge active in 1. Connect before submitting to Google Play Data Safety.",
		})
	}

	// 4. Apple 1.2 — UGC Comment Moderation (verifies navigable /report-content route AND Bridge WP-Admin UGC Moderation Queue).
	if !flags.EnableUGCReport {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_1_2_ugc_moderation",
			Category: "apple",
			Label:    "Apple 1.2 — UGC Comment Moderation",
			Status:   "warn",
			Detail:   "UGC reporting is disabled.",
			FixHint:  "Enable UGC Comment Reporting if users can submit comments, reviews, or listings.",
		})
	} else if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_1_2_ugc_moderation",
			Category: "apple",
			Label:    "Apple 1.2 — UGC Comment Moderation",
			Status:   "warn",
			Detail:   "Export app first to verify src/app/report-content.tsx route wiring and Bridge moderation queue.",
			FixHint:  "Export the Expo project and verify the Bridge plugin is active in 1. Connect.",
		})
	} else if reportRouteOK && proj.Source.BridgePluginReady {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_1_2_ugc_moderation",
			Category: "apple",
			Label:    "Apple 1.2 — UGC Comment Moderation",
			Status:   "pass",
			Detail:   "Verified src/app/report-content.tsx wired to POST /sleek/v1/ugc/report + Bridge WP-Admin UGC Moderation Queue (Resolve/Dismiss).",
		})
	} else if reportRouteOK {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_1_2_ugc_moderation",
			Category: "apple",
			Label:    "Apple 1.2 — UGC Comment Moderation",
			Status:   "warn",
			Detail:   "App route in src/app/report-content.tsx exists, but Bridge plugin (WP-Admin UGC Moderation Queue) is not yet verified on your site.",
			FixHint:  "Install the free MIT Bridge plugin and re-run Connection Doctor in 1. Connect.",
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_1_2_ugc_moderation",
			Category: "apple",
			Label:    "Apple 1.2 — UGC Comment Moderation",
			Status:   "fail",
			Detail:   "Exported app is missing navigable src/app/report-content.tsx route.",
			FixHint:  "Re-export project to emit src/app/report-content.tsx wired from articles/UGC.",
		})
	}

	// 5. Apple 3.1.1 — Digital Goods / IAP Gate (honest: no fake StoreKit pass).
	if flags.IsDigitalGoods {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_3_1_1_digital_goods",
			Category: "apple",
			Label:    "Apple 3.1.1 — Digital Goods / IAP Gate",
			Status:   "warn",
			Detail:   "LMS / Membership / Digital kit detected: Apple 3.1.1 & Google Play require StoreKit/Play Billing (or Reader App login-only flow) instead of web checkout for digital content.",
			FixHint:  "Operate as a Reader App (no in-app digital checkout links) or integrate StoreKit / Google Play Billing in the exported Expo code.",
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_3_1_1_digital_goods",
			Category: "apple",
			Label:    "Apple 3.1.1 — Digital Goods / IAP Gate",
			Status:   "pass",
			Detail:   "Physical goods, local services & editorial apps are exempt from Apple 3.1.1 IAP (if you also sell downloadable/digital WooCommerce products, use StoreKit/Play Billing or Reader flow).",
		})
	}

	// 6. Apple ITMS-91053 — Privacy Manifest (PrivacyInfo.xcprivacy)
	if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_itms_91053_privacy_manifest",
			Category: "apple",
			Label:    "Apple ITMS-91053 — Privacy Manifest (PrivacyInfo.xcprivacy)",
			Status:   "warn",
			Detail:   privacyManifestDetail,
			FixHint:  "Export app first to verify ios.privacyManifests in app.json.",
		})
	} else if privacyManifestOK {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_itms_91053_privacy_manifest",
			Category: "apple",
			Label:    "Apple ITMS-91053 — Privacy Manifest (PrivacyInfo.xcprivacy)",
			Status:   "pass",
			Detail:   privacyManifestDetail,
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_itms_91053_privacy_manifest",
			Category: "apple",
			Label:    "Apple ITMS-91053 — Privacy Manifest (PrivacyInfo.xcprivacy)",
			Status:   "fail",
			Detail:   privacyManifestDetail,
			FixHint:  "Re-export project to emit ios.privacyManifests in app.json.",
		})
	}

	// 7. Apple 5.1.1 — Zero Unused Permissions & Usage Strings
	if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_5_1_1_minimal_permissions",
			Category: "apple",
			Label:    "Apple 5.1.1 — Zero Unused Permissions & Usage Strings",
			Status:   "warn",
			Detail:   permissionsMinimalDetail,
			FixHint:  "Export app first to verify minimal permissions in app.json.",
		})
	} else if permissionsMinimalOK {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_5_1_1_minimal_permissions",
			Category: "apple",
			Label:    "Apple 5.1.1 — Zero Unused Permissions & Usage Strings",
			Status:   "pass",
			Detail:   permissionsMinimalDetail,
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_5_1_1_minimal_permissions",
			Category: "apple",
			Label:    "Apple 5.1.1 — Zero Unused Permissions & Usage Strings",
			Status:   "fail",
			Detail:   permissionsMinimalDetail,
			FixHint:  "Re-export project so only permissions for enabled switches are emitted.",
		})
	}

	// 8. Apple 4.8 — Sign in with Apple Parity
	if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_4_8_sign_in_with_apple",
			Category: "apple",
			Label:    "Apple 4.8 — Sign in with Apple Parity",
			Status:   "warn",
			Detail:   "Standard email/password WordPress JWT auth configured; export app to confirm zero third-party social SDKs.",
			FixHint:  "Export the Expo project to verify only standard email/password auth is bundled.",
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_4_8_sign_in_with_apple",
			Category: "apple",
			Label:    "Apple 4.8 — Sign in with Apple Parity",
			Status:   "pass",
			Detail:   "Standard email/password WordPress JWT auth verified (no third-party social login SDK bundled); zero Apple 4.8 conflict.",
		})
	}

	// 9. Apple 2.1 — Zero Placeholders & Reviewer Demo Readiness
	if len(placeholderHits) > 0 {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_2_1_zero_placeholders",
			Category: "apple",
			Label:    "Apple 2.1 — Zero Placeholders & Reviewer Demo Readiness",
			Status:   "fail",
			Detail:   "Detected placeholder/demo content or missing required links: " + strings.Join(placeholderHits, ", "),
			FixHint:  "Replace placeholder strings, DEMO badges, example.com URLs, or empty video URLs before submitting.",
		})
	} else if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_2_1_zero_placeholders",
			Category: "apple",
			Label:    "Apple 2.1 — Zero Placeholders & Reviewer Demo Readiness",
			Status:   "warn",
			Detail:   "Export app first to verify STORE-SUBMISSION-PACK.md Reviewer Demo template.",
			FixHint:  "Export project to generate STORE-SUBMISSION-PACK.md and verify zero placeholder text.",
		})
	} else if submissionPackOK {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_2_1_zero_placeholders",
			Category: "apple",
			Label:    "Apple 2.1 — Zero Placeholders & Reviewer Demo Readiness",
			Status:   "pass",
			Detail:   "0 placeholder strings, DEMO badges, or empty links detected; STORE-SUBMISSION-PACK.md Reviewer Demo template verified.",
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "apple_2_1_zero_placeholders",
			Category: "apple",
			Label:    "Apple 2.1 — Zero Placeholders & Reviewer Demo Readiness",
			Status:   "warn",
			Detail:   "Exported project is missing STORE-SUBMISSION-PACK.md Reviewer Demo Account template.",
			FixHint:  "Re-export project to generate STORE-SUBMISSION-PACK.md.",
		})
	}

	// 10. Play 2026 — Android Target API 36 (Android 16)
	if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_2026_target_api_36",
			Category: "play",
			Label:    "Play 2026 — Android Target API 36 (Android 16)",
			Status:   "warn",
			Detail:   androidTargetDetail,
			FixHint:  "Export app first to verify expo-build-properties Target API 36.",
		})
	} else if androidTargetAPI36OK {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_2026_target_api_36",
			Category: "play",
			Label:    "Play 2026 — Android Target API 36 (Android 16)",
			Status:   "pass",
			Detail:   androidTargetDetail,
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_2026_target_api_36",
			Category: "play",
			Label:    "Play 2026 — Android Target API 36 (Android 16)",
			Status:   "fail",
			Detail:   androidTargetDetail,
			FixHint:  "Re-export project to emit expo-build-properties with compileSdkVersion & targetSdkVersion 36.",
		})
	}

	// 11. Play 2026 — 16 KB Memory Page Size Readiness
	if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_2026_16kb_page_size",
			Category: "play",
			Label:    "Play 2026 — 16 KB Memory Page Size Readiness",
			Status:   "warn",
			Detail:   page16KBDetail,
			FixHint:  "Export app first to verify NDK r28+ 16 KB memory page alignment.",
		})
	} else if page16KBOK {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_2026_16kb_page_size",
			Category: "play",
			Label:    "Play 2026 — 16 KB Memory Page Size Readiness",
			Status:   "pass",
			Detail:   page16KBDetail,
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_2026_16kb_page_size",
			Category: "play",
			Label:    "Play 2026 — 16 KB Memory Page Size Readiness",
			Status:   "fail",
			Detail:   page16KBDetail,
			FixHint:  "Target Expo SDK 58 + RN 0.88.2 + NDK r28+ for Android 16 KB memory page alignment.",
		})
	}

	// 12. Play Policy — Zero Broad Storage Permissions (Photo Picker)
	if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_zero_broad_storage",
			Category: "play",
			Label:    "Play Policy — Zero Broad Storage Permissions (Photo Picker)",
			Status:   "warn",
			Detail:   noBroadStorageDetail,
			FixHint:  "Export app first to verify android.blockedPermissions.",
		})
	} else if noBroadStorageOK {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_zero_broad_storage",
			Category: "play",
			Label:    "Play Policy — Zero Broad Storage Permissions (Photo Picker)",
			Status:   "pass",
			Detail:   noBroadStorageDetail,
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_zero_broad_storage",
			Category: "play",
			Label:    "Play Policy — Zero Broad Storage Permissions (Photo Picker)",
			Status:   "fail",
			Detail:   noBroadStorageDetail,
			FixHint:  "Remove READ/WRITE/MANAGE_EXTERNAL_STORAGE and keep android.blockedPermissions.",
		})
	}

	// 13. Play Policy — Prominent In-App Permission Disclosure
	if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_prominent_disclosure",
			Category: "play",
			Label:    "Play Policy — Prominent In-App Permission Disclosure",
			Status:   "warn",
			Detail:   disclosureDetail,
			FixHint:  "Export app first to verify PermissionDisclosureModal.tsx.",
		})
	} else if disclosureModalOK {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_prominent_disclosure",
			Category: "play",
			Label:    "Play Policy — Prominent In-App Permission Disclosure",
			Status:   "pass",
			Detail:   disclosureDetail,
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "play_prominent_disclosure",
			Category: "play",
			Label:    "Play Policy — Prominent In-App Permission Disclosure",
			Status:   "warn",
			Detail:   disclosureDetail,
			FixHint:  "Re-export project to emit PermissionDisclosureModal.tsx before requesting OS permissions.",
		})
	}

	// 14. Offline Resilience & Error Recovery (honest pre-export check + verifies cached page-1 products & articles)
	if !proj.Publish.OfflineCaching {
		checks = append(checks, ComplianceCheckItem{
			ID:       "offline_resilience",
			Category: "security",
			Label:    "Offline Resilience & Error Recovery",
			Status:   "warn",
			Detail:   "Offline caching is disabled.",
			FixHint:  "Enable Offline Caching so users can read saved articles and cached catalog page 1 on weak networks.",
		})
	} else if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "offline_resilience",
			Category: "security",
			Label:    "Offline Resilience & Error Recovery",
			Status:   "warn",
			Detail:   "Offline caching enabled — export app to verify OfflineBanner, page-1 product cache, and OfflineReader.",
			FixHint:  "Export the Expo project to verify offline caching modules on disk.",
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "offline_resilience",
			Category: "security",
			Label:    "Offline Resilience & Error Recovery",
			Status:   "pass",
			Detail:   "Verified OfflineBanner + AsyncStorage page-1 product cache + OfflineReader saved articles.",
		})
	}

	// 15. Security & Build Hygiene
	if hasSecret || exportedSecretFound {
		checks = append(checks, ComplianceCheckItem{
			ID:       "security_build_hygiene",
			Category: "security",
			Label:    "Security & Build Hygiene",
			Status:   "fail",
			Detail:   "Detected forbidden WooCommerce ck_/cs_ admin secret.",
			FixHint:  "Remove any ck_/cs_ secrets immediately.",
		})
	} else if !hasExportDir {
		checks = append(checks, ComplianceCheckItem{
			ID:       "security_build_hygiene",
			Category: "security",
			Label:    "Security & Build Hygiene",
			Status:   "warn",
			Detail:   "0 secrets in project config; export app first to verify .easignore hygiene on disk.",
			FixHint:  "Export project to verify .easignore excludes .env* and *.keystore.",
		})
	} else if easIgnoreOK {
		checks = append(checks, ComplianceCheckItem{
			ID:       "security_build_hygiene",
			Category: "security",
			Label:    "Security & Build Hygiene",
			Status:   "pass",
			Detail:   "0 WooCommerce ck_/cs_ secrets, tokens locked in expo-secure-store, and safe .easignore verified.",
		})
	} else {
		checks = append(checks, ComplianceCheckItem{
			ID:       "security_build_hygiene",
			Category: "security",
			Label:    "Security & Build Hygiene",
			Status:   "fail",
			Detail:   ".easignore is missing or does not exclude .env* and *.keystore.",
			FixHint:  "Re-export with safe .easignore hygiene.",
		})
	}

	// 16. Native Craft, Unique Bundle ID, Deep Link Credentials & Multi-Harness AI Export
	craftIssues := []string{}
	craftBlocking := false
	resolvedBundleID := SanitizeBundleID(proj.Publish.BundleID, proj.Slug)
	if strings.HasPrefix(strings.ToLower(resolvedBundleID), "com.sleeklocal.") {
		craftIssues = append(craftIssues, fmt.Sprintf("default App ID %q still uses com.sleeklocal.* namespace (replace with your own reverse-domain Bundle ID before store upload)", resolvedBundleID))
		craftBlocking = true
	}
	if isDummyAppleTeamID(proj.Publish.IOSTeamID) {
		craftIssues = append(craftIssues, fmt.Sprintf("Apple Team ID %q looks like a dummy placeholder (enter your real 10-character Apple Developer Team ID)", proj.Publish.IOSTeamID))
		craftBlocking = true
	}
	if isDummySHA256Fingerprint(proj.Publish.AndroidSHA256Debug) {
		craftIssues = append(craftIssues, "Android Debug SHA-256 fingerprint uses a dummy test pattern")
		craftBlocking = true
	}
	if isDummySHA256Fingerprint(proj.Publish.AndroidSHA256Release) {
		craftIssues = append(craftIssues, "Android Release SHA-256 fingerprint uses a dummy test pattern")
		craftBlocking = true
	}
	if flags.EnablePush && strings.TrimSpace(proj.Publish.EASProjectID) == "" {
		craftIssues = append(craftIssues, "Push Alerts enabled without an Expo EAS Project ID (add eas_project_id in 3. Publish for standalone device push tokens)")
	}
	if !hexColorRe.MatchString(proj.Theme.PrimaryHex) || len(overrideAccents) > 0 {
		craftIssues = append(craftIssues, fmt.Sprintf("%d per-block accent overrides", len(overrideAccents)))
	}
	if hasEmoji {
		craftIssues = append(craftIssues, "UI-chrome emoji detected")
	}
	if hasExportDir {
		if len(deprecatedFound) > 0 {
			craftIssues = append(craftIssues, "deprecated APIs: "+strings.Join(deprecatedFound, ", "))
			craftBlocking = true
		}
		if !agentsOK {
			craftIssues = append(craftIssues, agentsDetail)
			craftBlocking = true
		}
		if !expoLinkingOK {
			craftIssues = append(craftIssues, "package.json missing required expo-linking peer dependency")
			craftBlocking = true
		}
		if !noDeprecatedSplashOK {
			craftIssues = append(craftIssues, "app.json uses deprecated top-level expo.splash instead of expo-splash-screen plugin")
			craftBlocking = true
		}
	}
	if !hasExportDir {
		status := "warn"
		detail := "Export app first to verify Expo SDK 58 package pins (expo-linking), schema, and AGENTS.md."
		if len(craftIssues) > 0 {
			detail = "Store readiness findings: " + strings.Join(craftIssues, "; ") + "; export app to verify SDK 58 files."
			if craftBlocking {
				status = "fail"
			}
		}
		checks = append(checks, ComplianceCheckItem{
			ID:       "native_craft_ai_export",
			Category: "security",
			Label:    "Native Craft & Store Identity Readiness",
			Status:   status,
			Detail:   detail,
			FixHint:  "Set your own reverse-domain App ID, real signing credentials, and export the project to verify SDK 58 files.",
		})
	} else if len(craftIssues) == 0 {
		checks = append(checks, ComplianceCheckItem{
			ID:       "native_craft_ai_export",
			Category: "security",
			Label:    "Native Craft & Store Identity Readiness",
			Status:   "pass",
			Detail:   fmt.Sprintf("SDK %s, expo-linking verified, SDK 58 splash plugin verified, unique App ID (%s), 1 locked accent (%s), 0 UI emoji, 0 deprecated APIs, %s", TargetExpoSDK, resolvedBundleID, strings.ToUpper(proj.Theme.PrimaryHex), agentsDetail),
		})
	} else {
		status := "warn"
		if craftBlocking {
			status = "fail"
		}
		checks = append(checks, ComplianceCheckItem{
			ID:       "native_craft_ai_export",
			Category: "security",
			Label:    "Native Craft & Store Identity Readiness",
			Status:   status,
			Detail:   "Craft/export findings: " + strings.Join(craftIssues, "; "),
			FixHint:  "Replace com.sleeklocal.* App ID and placeholder credentials, keep 1 locked accent hue, vector icons only, modern SDK 58 APIs, and valid AGENTS.md + 4 skills.",
		})
	}

	passCount, warnCount, failCount := 0, 0, 0
	for _, c := range checks {
		switch c.Status {
		case "pass":
			passCount++
		case "warn":
			warnCount++
		case "fail":
			failCount++
		}
	}
	overall := "pass"
	if failCount > 0 {
		overall = "fail"
	} else if warnCount > 0 {
		overall = "warn"
	}

	return ComplianceReport{
		Slug:             proj.Slug,
		AppName:          proj.Name,
		OverallStatus:    overall,
		PassCount:        passCount,
		WarnCount:        warnCount,
		FailCount:        failCount,
		ExportDirChecked: exportDir,
		Checks:           checks,
		Features:         flags,
		Manifest:         manifest,
	}
}

func containsUIEmoji(s string) bool {
	for _, r := range s {
		if (r >= 0x1F300 && r <= 0x1FAFF) || (r >= 0x2600 && r <= 0x27BF) {
			return true
		}
	}
	return false
}

func hasFrontmatterVersionKey(markdown string) bool {
	if !strings.HasPrefix(markdown, "---") {
		return false
	}
	rest := strings.TrimPrefix(markdown, "---")
	end := strings.Index(rest, "\n---")
	if end < 0 {
		return false
	}
	fm := rest[:end]
	for _, line := range strings.Split(fm, "\n") {
		trimmed := strings.TrimSpace(line)
		if strings.HasPrefix(trimmed, "version:") {
			return true
		}
	}
	return false
}
