package project

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestLegalRoutesAndRuntimeComplianceExport(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	mgr.SetTemplatesDir(filepath.Join(tmp, "templates"))

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "global-shop",
		Name:       "Global Craft Store",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://globalcraft.example.org",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}

	proj.Source.BridgePluginReady = true
	proj.Publish.BundleID = "org.globalcraft.app"
	proj.Publish.IOSTeamID = "K7M9P2X4Q8"
	proj.Publish.AndroidSHA256Release = "8A:4C:19:F7:55:21:6B:90:E4:12:D8:3C:77:09:A1:62:4E:B5:1F:83:2C:6D:9A:0B:3E:71:C5:48:F2:9D:10:6A"
	proj.Publish.EnableGDPRConsent = true
	proj.Publish.EnableCCPAOptOut = true
	proj.Publish.EnableDPDPNotice = true
	proj.Publish.EnablePush = true
	proj.Publish.EASProjectID = "550e8400-e29b-41d4-a716-446655440000"
	proj.Publish.EnableBarcode = true
	proj.Publish.EnableBiometric = true
	proj.Publish.EnableCrossAppTracking = false // OFF by default
	proj.Publish.AudienceAgeRating = "restricted_18"
	proj.SystemScreens = &SystemScreensConfig{
		Legal: LegalPoliciesConfig{
			CompanyName:           "Global Craft Ltd.",
			ContactEmail:          "privacy@globalcraft.example.org",
			GrievanceOfficerName:  "A. Sharma",
			GrievanceOfficerEmail: "grievance@globalcraft.example.org",
			Privacy: LegalPolicyItem{
				Enabled:   boolPtr(true),
				Mode:      "wp_sync",
				Title:     "Privacy Policy",
				WPSlug:    "privacy-policy",
				PublicURL: "https://globalcraft.example.org/privacy-policy",
			},
			Terms: LegalPolicyItem{
				Enabled:   boolPtr(true),
				Mode:      "native_draft",
				Title:     "Terms of Service",
				PublicURL: "https://globalcraft.example.org/terms",
				Body:      "Editable starter terms for Global Craft Ltd.",
			},
			Refunds: LegalPolicyItem{
				Enabled:   boolPtr(true),
				Mode:      "wp_sync",
				Title:     "Refund Policy",
				WPSlug:    "refund_returns",
				PublicURL: "https://globalcraft.example.org/refund_returns",
			},
			Shipping: LegalPolicyItem{
				Enabled: boolPtr(true),
				Mode:    "native_draft",
				Title:   "Shipping Policy",
			},
			Accessibility: LegalPolicyItem{
				Enabled: boolPtr(true),
				Mode:    "native_draft",
				Title:   "Accessibility Statement",
			},
			Imprint: LegalPolicyItem{
				Enabled: boolPtr(true),
				Mode:    "native_draft",
				Title:   "Impressum / Business Disclosure",
			},
		},
	}

	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	// Verify "legal" screen ID is reserved to prevent Expo Router collisions with src/app/legal/.
	if !IsReservedScreenID("legal") {
		t.Fatal(`expected IsReservedScreenID("legal") == true`)
	}

	expDir := filepath.Join(tmp, "exports", "global-shop-out")
	res, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:       proj.Slug,
		OutputDir:  expDir,
		IncludeCI:  false,
		IncludeEAS: false,
	})
	if err != nil {
		t.Fatalf("ExportExpoProject failed: %v", err)
	}

	readFile := func(rel string) string {
		t.Helper()
		b, rErr := os.ReadFile(filepath.Join(expDir, filepath.FromSlash(rel)))
		if rErr != nil {
			t.Fatalf("expected exported file %s: %v", rel, rErr)
		}
		return string(b)
	}

	// 1. All 6 native legal routes + Legal Hub + LegalDocumentScreen
	legalRoutes := map[string]string{
		"src/app/legal/index.tsx":         "LegalHubRoute",
		"src/app/legal/privacy.tsx":       `policyKey="privacy"`,
		"src/app/legal/terms.tsx":         `policyKey="terms"`,
		"src/app/legal/refunds.tsx":       `policyKey="refunds"`,
		"src/app/legal/shipping.tsx":      `policyKey="shipping"`,
		"src/app/legal/accessibility.tsx": `policyKey="accessibility"`,
		"src/app/legal/imprint.tsx":       `policyKey="imprint"`,
	}
	for rel, needle := range legalRoutes {
		txt := readFile(rel)
		if !strings.Contains(txt, needle) {
			t.Fatalf("%s missing expected marker %q", rel, needle)
		}
	}
	legalDocTSX := readFile("src/core/compliance/LegalDocumentScreen.tsx")
	for _, needle := range []string{"fetchWordPressPageBySlug", "GutenbergRenderer", "Data Grievance / Privacy Officer", "/delete-account", "minHeight: 44", "allowFontScaling"} {
		if !strings.Contains(legalDocTSX, needle) {
			t.Fatalf("LegalDocumentScreen.tsx missing %q", needle)
		}
	}

	// 2. GDPR ConsentGate & ComplianceContext & AgeGateModal
	consentTSX := readFile("src/core/compliance/ConsentGate.tsx")
	for _, needle := range []string{"Essential Only", "Accept All", "Manage Preferences", "WebView Marketing Cookies", "Push Notifications", "minHeight: 46", "allowFontScaling"} {
		if !strings.Contains(consentTSX, needle) {
			t.Fatalf("ConsentGate.tsx missing %q", needle)
		}
	}
	ageGateTSX := readFile("src/core/compliance/AgeGateModal.tsx")
	if !strings.Contains(ageGateTSX, "Confirm You Are 18 or Older") || !strings.Contains(ageGateTSX, "I am under 18") {
		t.Fatal("AgeGateModal.tsx missing expected 18+ verification controls")
	}

	// 3. Root layout mounts ComplianceProvider, ConsentGate, AgeGateModal, and all 7 legal routes
	layoutTSX := readFile("src/app/_layout.tsx")
	for _, needle := range []string{
		"<ComplianceProvider>",
		"<ConsentGate />",
		"<AgeGateModal />",
		`name="legal/privacy"`,
		`name="legal/terms"`,
		`name="legal/refunds"`,
		`name="legal/shipping"`,
		`name="legal/accessibility"`,
		`name="legal/imprint"`,
	} {
		if !strings.Contains(layoutTSX, needle) {
			t.Fatalf("_layout.tsx missing %q", needle)
		}
	}

	// 4. CCPA Sec-GPC: 1 in CheckoutWebView & BlockRenderer + Profile legal links + Push consent gating
	checkoutTSX := readFile("src/core/components/CheckoutWebView.tsx")
	if !strings.Contains(checkoutTSX, `headers["Sec-GPC"] = "1"`) || !strings.Contains(checkoutTSX, "thirdPartyCookiesEnabled={allowMarketingCookies && !sendGPC}") {
		t.Fatal("CheckoutWebView.tsx missing Sec-GPC: 1 header or marketing cookie gating")
	}
	blockRendererTSX := readFile("src/components/BlockRenderer.tsx")
	for _, needle := range []string{"/legal/privacy", "Privacy &amp; Cookie Settings", "Do Not Sell or Share My Personal Information", `"Sec-GPC": "1"`, `block.type === "legal_links"`} {
		if !strings.Contains(blockRendererTSX, needle) {
			t.Fatalf("BlockRenderer.tsx missing %q", needle)
		}
	}
	pushTSX := readFile("src/core/utils/push.tsx")
	if !strings.Contains(pushTSX, "canRegisterPush") || !strings.Contains(pushTSX, "openConsentPreferences") {
		t.Fatal("push.tsx must gate push registration behind GDPR consent when enabled")
	}

	// 5. India DPDP itemized purpose notice on account/register.tsx + LegalDocumentScreen GutenbergRenderer prop parity
	registerTSX := readFile("src/app/account/register.tsx")
	if !strings.Contains(registerTSX, "Personal Data Notice (DPDP Act)") || !strings.Contains(registerTSX, "dpdpConsentAccepted") {
		t.Fatal("account/register.tsx missing India DPDP itemized purpose notice & consent switch")
	}
	if !strings.Contains(legalDocTSX, "parseHtmlToGutenbergNodes") || !strings.Contains(legalDocTSX, "<GutenbergRenderer nodes={liveNodes} accentHex={tokens.accent} dark={tokens.isDark} />") {
		t.Fatal("LegalDocumentScreen.tsx must parse live WP HTML via parseHtmlToGutenbergNodes and pass nodes/dark to GutenbergRenderer")
	}

	// 6. ATT OFF verification: zero expo-tracking-transparency, zero NSUserTrackingUsageDescription, NSPrivacyTracking=false
	pkgRaw := readFile("package.json")
	if strings.Contains(pkgRaw, "expo-tracking-transparency") {
		t.Fatal("package.json must omit expo-tracking-transparency when Cross-App Tracking is OFF")
	}
	appJSONRaw := readFile("app.json")
	if strings.Contains(appJSONRaw, "NSUserTrackingUsageDescription") || strings.Contains(appJSONRaw, `"NSPrivacyTracking": true`) {
		t.Fatal("app.json must omit NSUserTrackingUsageDescription and keep NSPrivacyTracking=false when ATT is OFF")
	}
	attGuardOff := readFile("src/core/compliance/attGuard.ts")
	if strings.Contains(attGuardOff, "expo-tracking-transparency") {
		t.Fatal("attGuard.ts must NOT import expo-tracking-transparency when ATT is OFF")
	}

	// 7. STORE-SUBMISSION-PACK.md dynamic Apple Privacy Nutrition Label & Google Play Data Safety cheat-sheet
	packMD := readFile("STORE-SUBMISSION-PACK.md")
	for _, needle := range []string{
		"Apple Privacy Nutrition Label Cheat-Sheet",
		"Google Play Data Safety Cheat-Sheet",
		"Purchase History",
		"Device ID (SHA-256 Push Token)",
		"Camera (Barcode Scanner)",
		"Biometrics (Face ID / Touch ID)",
		"A. Sharma grievance@globalcraft.example.org",
		"18+ Restricted",
		"`NSPrivacyTracking`: `false`",
		"https://globalcraft.example.org/privacy-policy",
	} {
		if !strings.Contains(packMD, needle) {
			t.Fatalf("STORE-SUBMISSION-PACK.md missing %q", needle)
		}
	}

	// 8. Verify app-schema.json carries normalized compliance & legal config
	var pubCfg PublicAppConfig
	if err := json.Unmarshal([]byte(readFile("src/config/app-schema.json")), &pubCfg); err != nil {
		t.Fatalf("invalid app-schema.json: %v", err)
	}
	if !pubCfg.Compliance.EnableGDPRConsent || !pubCfg.Compliance.EnableCCPAOptOut || !pubCfg.Compliance.EnableDPDPNotice || pubCfg.Compliance.AudienceAgeRating != "restricted_18" {
		t.Fatalf("unexpected public compliance config: %+v", pubCfg.Compliance)
	}
	if pubCfg.SystemScreens.Legal.GrievanceOfficerName != "A. Sharma" || pubCfg.SystemScreens.Legal.Privacy.WPSlug != "privacy-policy" {
		t.Fatalf("unexpected public legal config: %+v", pubCfg.SystemScreens.Legal)
	}

	// 9. Verify all 22 compliance checks pass cleanly on exported project
	loaded, err := mgr.Load(proj.Slug)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	rep := CheckCompliance(loaded, res.OutputDir)
	if len(rep.Checks) != 22 {
		t.Fatalf("expected 22 compliance checks, got %d", len(rep.Checks))
	}
	expectedNewIDs := []string{
		"legal_privacy_policy",
		"legal_terms_refunds",
		"gdpr_consent_gate",
		"ios_att_consistency",
		"eaa_wcag_accessibility",
		"data_safety_manifest_match",
	}
	byID := map[string]ComplianceCheckItem{}
	for _, c := range rep.Checks {
		byID[c.ID] = c
	}
	for _, id := range expectedNewIDs {
		c, ok := byID[id]
		if !ok {
			t.Fatalf("missing compliance check %q", id)
		}
		if c.Status != "pass" {
			t.Fatalf("expected check %q to pass, got %s: %s", id, c.Status, c.Detail)
		}
	}
	if rep.OverallStatus != "pass" || rep.PassCount != 22 || rep.FailCount != 0 || rep.WarnCount != 0 {
		t.Fatalf("expected 22/22 pass, got %+v", rep)
	}

	// Verify ConsentGate sequences cleanly after 18+ Age Gate and pauses while reading /legal/* before consent.
	consentGateRaw, err := os.ReadFile(filepath.Join(expDir, "src", "core", "compliance", "ConsentGate.tsx"))
	if err != nil {
		t.Fatalf("read ConsentGate.tsx: %v", err)
	}
	for _, needle := range []string{"usePathname", `pathname.startsWith("/legal")`, "ageGateRequired && !ageVerified"} {
		if !strings.Contains(string(consentGateRaw), needle) {
			t.Fatalf("ConsentGate.tsx missing %q", needle)
		}
	}

	// Verify template import validation scrubs dangerous URLs in SystemScreens.Legal.
	tpl := ScrubProjectForTemplate(proj, "legal-policies-kit", "Legal Kit", "Desc", "Commerce")
	tpl.SystemScreens.Legal.Privacy.PublicURL = "javascript:alert(1)"
	if err := validateAndScrubTemplate(&tpl); err != nil {
		t.Fatalf("validateAndScrubTemplate: %v", err)
	}
	if tpl.SystemScreens.Legal.Privacy.PublicURL != "" {
		t.Fatalf("expected javascript: Legal Privacy PublicURL stripped on import, got %q", tpl.SystemScreens.Legal.Privacy.PublicURL)
	}
}

func TestATTOnAndCOPPAKidsConflict(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	// Case A: Cross-App Tracking ON with General 13+ -> injects expo-tracking-transparency, NSUserTrackingUsageDescription & NSPrivacyTracking=true
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "att-on-shop",
		Name:       "ATT Shop",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://attshop.example.org",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	proj.Source.BridgePluginReady = true
	proj.Publish.BundleID = "org.attshop.app"
	proj.Publish.EnableGDPRConsent = true
	proj.Publish.EnableCrossAppTracking = true
	proj.Publish.AudienceAgeRating = "general_13"
	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	expDir := filepath.Join(tmp, "exports", "att-on-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: proj.Slug, OutputDir: expDir}); err != nil {
		t.Fatalf("Export failed: %v", err)
	}

	pkgRaw, _ := os.ReadFile(filepath.Join(expDir, "package.json"))
	if !strings.Contains(string(pkgRaw), `"expo-tracking-transparency"`) {
		t.Fatal("expected expo-tracking-transparency in package.json when ATT is ON")
	}
	appJSONRaw, _ := os.ReadFile(filepath.Join(expDir, "app.json"))
	if !strings.Contains(string(appJSONRaw), "NSUserTrackingUsageDescription") || !strings.Contains(string(appJSONRaw), `"NSPrivacyTracking": true`) {
		t.Fatalf("expected NSUserTrackingUsageDescription and NSPrivacyTracking=true when ATT is ON: %s", string(appJSONRaw))
	}
	attGuardOn, _ := os.ReadFile(filepath.Join(expDir, "src", "core", "compliance", "attGuard.ts"))
	if !strings.Contains(string(attGuardOn), "expo-tracking-transparency") || !strings.Contains(string(attGuardOn), "requestTrackingPermissionsAsync") {
		t.Fatal("expected attGuard.ts to gate via expo-tracking-transparency when ATT is ON")
	}
	packMD, _ := os.ReadFile(filepath.Join(expDir, "STORE-SUBMISSION-PACK.md"))
	if !strings.Contains(string(packMD), "Yes (ATT gated)") {
		t.Fatal("expected STORE-SUBMISSION-PACK.md to declare Yes (ATT gated) when ATT is ON")
	}

	repOn := CheckCompliance(proj, expDir)
	for _, c := range repOn.Checks {
		if c.ID == "ios_att_consistency" && c.Status != "pass" {
			t.Fatalf("expected ios_att_consistency pass when ATT ON & properly exported, got %s: %s", c.Status, c.Detail)
		}
		if c.ID == "data_safety_manifest_match" && c.Status != "pass" {
			t.Fatalf("expected data_safety_manifest_match pass when ATT ON, got %s: %s", c.Status, c.Detail)
		}
	}

	// Case B: Family & Kids + Cross-App Tracking ON -> blocks ATT SDK in export AND fails ios_att_consistency preflight!
	proj.Publish.AudienceAgeRating = "family_kids"
	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save kids failed: %v", err)
	}
	kidsExpDir := filepath.Join(tmp, "exports", "kids-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: proj.Slug, OutputDir: kidsExpDir}); err != nil {
		t.Fatalf("Kids export failed: %v", err)
	}
	kidsPkg, _ := os.ReadFile(filepath.Join(kidsExpDir, "package.json"))
	if strings.Contains(string(kidsPkg), "expo-tracking-transparency") {
		t.Fatal("Family & Kids export MUST block expo-tracking-transparency even if tracking switch was left ON")
	}
	repKids := CheckCompliance(proj, kidsExpDir)
	foundKidsFail := false
	for _, c := range repKids.Checks {
		if c.ID == "ios_att_consistency" && c.Status == "fail" && strings.Contains(c.Detail, "COPPA") {
			foundKidsFail = true
		}
	}
	if !foundKidsFail {
		t.Fatalf("expected ios_att_consistency FAIL for Family & Kids + Cross-App Tracking conflict, got %+v", repKids.Checks)
	}
}

func TestLiveReadyCommerceAppExportCompliance22Of22Pass(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "nordic-goods",
		Name:       "Nordic Goods",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://nordicgoods.example",
	})
	if err != nil {
		t.Fatalf("Create failed: %v", err)
	}
	proj.Source.BridgePluginReady = true
	proj.Source.BridgeVersion = "1.0.0"
	proj.Source.WooStoreAPIReady = true
	proj.Publish.BundleID = "com.nordicgoods.app"
	proj.Publish.IOSTeamID = "N8K4P2M7Q9"
	proj.Publish.AndroidSHA256Release = "7C:19:4B:A2:66:30:8E:51:D4:20:F8:3B:99:11:C6:45:E2:7D:0A:84:1B:6F:3E:92:C0:55:A8:13:74:DF:21:6B"
	proj.Publish.SupportEmail = "support@nordicgoods.example"
	proj.Publish.EnableGDPRConsent = true
	proj.Publish.EnableCCPAOptOut = true
	proj.Publish.EnableDPDPNotice = false
	proj.Publish.EnableCrossAppTracking = false
	proj.Publish.AudienceAgeRating = "general_13"
	proj.SystemScreens = &SystemScreensConfig{
		Legal: LegalPoliciesConfig{
			CompanyName:  "Nordic Goods AB",
			ContactEmail: "privacy@nordicgoods.example",
			Privacy: LegalPolicyItem{
				Enabled:   boolPtr(true),
				Mode:      "wp_sync",
				Title:     "Privacy Policy",
				WPSlug:    "privacy-policy",
				PublicURL: "https://nordicgoods.example/privacy-policy",
			},
			Terms: LegalPolicyItem{
				Enabled:   boolPtr(true),
				Mode:      "wp_sync",
				Title:     "Terms of Service",
				WPSlug:    "terms",
				PublicURL: "https://nordicgoods.example/terms",
			},
			Refunds: LegalPolicyItem{
				Enabled:   boolPtr(true),
				Mode:      "wp_sync",
				Title:     "Refund Policy",
				WPSlug:    "refunds",
				PublicURL: "https://nordicgoods.example/refunds",
			},
			Accessibility: LegalPolicyItem{
				Enabled:   boolPtr(true),
				Mode:      "wp_sync",
				Title:     "Accessibility Statement",
				WPSlug:    "accessibility",
				PublicURL: "https://nordicgoods.example/accessibility",
			},
		},
	}
	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save failed: %v", err)
	}

	outDir := filepath.Join(tmp, "exports", "nordic-goods-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      proj.Slug,
		OutputDir: outDir,
	}); err != nil {
		t.Fatalf("ExportExpoProject failed: %v", err)
	}

	loaded, err := mgr.Load(proj.Slug)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}

	rep := CheckCompliance(loaded, outDir)
	if len(rep.Checks) != 22 {
		t.Fatalf("expected 22 compliance checks, got %d", len(rep.Checks))
	}
	for _, c := range rep.Checks {
		if c.Status != "pass" {
			t.Errorf("check %q (%s) did not pass: status=%s detail=%s fix=%s", c.ID, c.Label, c.Status, c.Detail, c.FixHint)
		}
	}
	if rep.OverallStatus != "pass" || rep.PassCount != 22 || rep.FailCount != 0 || rep.WarnCount != 0 {
		t.Fatalf("expected 22/22 PASS (0 fail, 0 warn), got status=%s pass=%d fail=%d warn=%d", rep.OverallStatus, rep.PassCount, rep.FailCount, rep.WarnCount)
	}
}
