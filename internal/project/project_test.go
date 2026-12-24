package project

import (
	"encoding/json"
	"fmt"
	"image"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestAllTenStarterKitsValid(t *testing.T) {
	kits := BuiltInStarterKits()
	if len(kits) != 20 {
		t.Fatalf("expected 20 starter kits, got %d", len(kits))
	}
	presets := BuiltInSectionPresets()
	if len(presets) != 18 {
		t.Fatalf("expected 18 section presets, got %d", len(presets))
	}
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	for _, kit := range kits {
		slug := "test-" + kit.ID
		proj, err := mgr.Create(ipc.AppCreateParams{
			Slug:       slug,
			Name:       kit.Name,
			StarterKit: kit.ID,
			SourceMode: "sample",
		})
		if err != nil {
			t.Fatalf("Create(%s): %v", kit.ID, err)
		}
		if err := ValidateProject(&proj); err != nil {
			t.Fatalf("ValidateProject(%s): %v", kit.ID, err)
		}
		loaded, err := mgr.Load(slug)
		if err != nil {
			t.Fatalf("Load(%s): %v", kit.ID, err)
		}
		if len(loaded.Screens) != len(proj.Screens) {
			t.Fatalf("screen count mismatch for %s", kit.ID)
		}
	}
}

func TestBlocksSnapshotsAILockAndSelectiveExpoSDK58Export(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	if _, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "mint-shop",
		Name:       "Mint Shop",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://shop.example.com",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Add flash_sale_countdown block
	_, blk, err := mgr.AddBlock(ipc.BlockAddParams{
		Slug:     "mint-shop",
		ScreenID: "home",
		Type:     "flash_sale_countdown",
		Title:    "Summer Flash Sale",
	})
	if err != nil {
		t.Fatalf("AddBlock: %v", err)
	}

	// Create manual snapshot
	snap, err := mgr.CreateSnapshot("mint-shop", "Before lock test", false)
	if err != nil {
		t.Fatalf("CreateSnapshot: %v", err)
	}
	if snap.ScreenCount < 1 || snap.BlockCount < 1 {
		t.Fatalf("expected snapshot metadata screen_count and block_count > 0, got %d pages / %d blocks", snap.ScreenCount, snap.BlockCount)
	}
	listedSnaps, err := mgr.ListSnapshots("mint-shop")
	if err != nil || len(listedSnaps) == 0 {
		t.Fatalf("ListSnapshots: %v (len=%d)", err, len(listedSnaps))
	}
	var foundListed *SnapshotMeta
	for i := range listedSnaps {
		if listedSnaps[i].ID == snap.ID {
			foundListed = &listedSnaps[i]
			break
		}
	}
	if foundListed == nil {
		t.Fatalf("created snapshot %s not found in ListSnapshots", snap.ID)
	}
	if foundListed.ScreenCount != snap.ScreenCount || foundListed.BlockCount != snap.BlockCount {
		t.Fatalf("listed snapshot metadata mismatch: got %d/%d, want %d/%d", foundListed.ScreenCount, foundListed.BlockCount, snap.ScreenCount, snap.BlockCount)
	}

	// Lock screen and verify AI agent is blocked with PROTECTED_SCREEN_BLOCKED
	if _, err := mgr.SetScreenLock(ipc.ScreenLockParams{Slug: "mint-shop", ScreenID: "home", Locked: true}); err != nil {
		t.Fatalf("SetScreenLock: %v", err)
	}
	newTitle := "Agent Override"
	_, _, err = mgr.UpdateBlock(ipc.BlockUpdateParams{
		Slug:      "mint-shop",
		ScreenID:  "home",
		BlockID:   blk.ID,
		Title:     &newTitle,
		FromAgent: true,
	})
	if err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
		t.Fatalf("expected PROTECTED_SCREEN_BLOCKED, got %v", err)
	}

	// Restore snapshot unlocks screen again
	restored, err := mgr.RestoreSnapshot("mint-shop", snap.ID)
	if err != nil {
		t.Fatalf("RestoreSnapshot: %v", err)
	}
	if restored.Screens[0].Locked {
		t.Fatal("expected restored snapshot to have unlocked home screen")
	}

	// Configure deep links & Bridge verified on project (keep TTS/Barcode/Biometric OFF to test selective exclusion)
	restored.Source.BridgePluginReady = true
	restored.Publish.IOSTeamID = "K7M9P2X4Q8"
	restored.Publish.AndroidSHA256Debug = "3F:7A:91:C2:4E:80:B5:1D:6C:2A:9F:0E:74:3B:D8:52:E1:69:A4:07:8C:55:F0:23:9B:4D:16:E8:C3:72:A1:5F"
	restored.Publish.AndroidSHA256Release = "8A:4C:19:F7:2B:63:D0:5E:91:48:A7:3C:6F:12:85:E4:7D:20:B9:61:3A:C8:54:0F:E2:97:46:1B:D5:83:6A:2C"
	if err := mgr.Save(restored); err != nil {
		t.Fatalf("Save deep links: %v", err)
	}

	// Export clean React Native + Expo SDK 55 TypeScript project
	exportDir := filepath.Join(tmp, "exported-app")
	res, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:       "mint-shop",
		OutputDir:  exportDir,
		IncludeCI:  true,
		IncludeEAS: true,
	})
	if err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}

	mustExist := []string{
		"package.json",
		"app.json",
		".easignore",
		"tsconfig.json",
		"eas.json",
		".github/workflows/build-mobile.yml",
		"src/app/delete-account.tsx",
		"src/app/report-content.tsx",
		"AGENTS.md",
		"CLAUDE.md",
		".claude/settings.json",
		".agents/skills/press2app-overview/SKILL.md",
		".agents/skills/press2app-overview/agents/openai.yaml",
		".agents/skills/press2app-wordpress-data/SKILL.md",
		".agents/skills/press2app-content-rendering/SKILL.md",
		".agents/skills/press2app-release/SKILL.md",
		"src/core/api/storeApi.ts",
		"src/core/api/bootstrap.ts",
		"src/core/components/GutenbergRenderer.tsx",
		"src/core/storage/offlineReader.ts",
		"src/core/compliance/DeleteAccountScreen.tsx",
		"src/core/compliance/OfflineBanner.tsx",
		"src/core/compliance/ForceUpdateModal.tsx",
		"src/core/compliance/ReportCommentSheet.tsx",
		"src/core/compliance/PermissionDisclosureModal.tsx",
		"STORE-SUBMISSION-PACK.md",
		"src/config/app-schema.json",
		"src/app/_layout.tsx",
		"src/app/(tabs)/_layout.tsx",
		"src/app/(tabs)/index.tsx",
		"src/screens/ScreenView.tsx",
		"server_files/.well-known/apple-app-site-association",
		"server_files/.well-known/assetlinks.json",
		"assets/icon.png",
		"assets/splash.png",
	}
	for _, rel := range mustExist {
		full := filepath.Join(exportDir, filepath.FromSlash(rel))
		data, err := os.ReadFile(full)
		if err != nil {
			t.Fatalf("expected exported file %s: %v", rel, err)
		}
		if ipc.ContainsWooAdminSecret(string(data)) {
			t.Fatalf("WooCommerce admin secret found in exported %s", rel)
		}
	}

	// Selective exclusion: TTS, Barcode, Biometric are OFF -> MUST NOT emit ArticleTTSPlayer.tsx or unused packages!
	if _, err := os.Stat(filepath.Join(exportDir, "src", "core", "components", "ArticleTTSPlayer.tsx")); err == nil {
		t.Fatal("ArticleTTSPlayer.tsx should NOT be emitted when TTS is disabled")
	}
	pkgRaw, _ := os.ReadFile(filepath.Join(exportDir, "package.json"))
	var pkg struct {
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(pkgRaw, &pkg); err != nil {
		t.Fatalf("parse package.json: %v", err)
	}
	if pkg.Dependencies["expo"] != "~58.1.4" {
		t.Fatalf("expected Expo SDK ~58.1.4, got %q", pkg.Dependencies["expo"])
	}
	if pkg.Dependencies["expo-router"] != "~58.1.1" || pkg.Dependencies["react-native"] != "0.88.2" || pkg.Dependencies["react"] != "19.3.0" {
		t.Fatalf("unexpected SDK 58 core versions: %+v", pkg.Dependencies)
	}
	if pkg.Dependencies["expo-constants"] != "~58.0.0" {
		t.Fatalf("expected expo-constants ~58.0.0, got %q", pkg.Dependencies["expo-constants"])
	}
	if pkg.DevDependencies["typescript"] != "~6.0.3" {
		t.Fatalf("expected typescript ~6.0.3, got %q", pkg.DevDependencies["typescript"])
	}
	for _, banned := range []string{"expo-speech", "expo-camera", "expo-local-authentication", "expo-av", "expo-haptics", "expo-sharing", "expo-notifications", "expo-audio", "@shopify/flash-list", "react-native-reanimated"} {
		if _, exists := pkg.Dependencies[banned]; exists {
			t.Fatalf("unexpected dependency %s in selective package.json", banned)
		}
	}

	// Verify 2026 Store Compliance artifacts inside app.json & STORE-SUBMISSION-PACK.md
	appJSONRaw, _ := os.ReadFile(filepath.Join(exportDir, "app.json"))
	appJSONTxt := string(appJSONRaw)
	for _, needle := range []string{
		"privacyManifests",
		"NSPrivacyAccessedAPICategoryUserDefaults",
		fmt.Sprintf(`"targetSdkVersion": %d`, TargetAndroidAPI),
		fmt.Sprintf(`"compileSdkVersion": %d`, CompileAndroidAPI),
		"blockedPermissions",
		"READ_EXTERNAL_STORAGE",
	} {
		if !strings.Contains(appJSONTxt, needle) {
			t.Fatalf("expected app.json to contain %q", needle)
		}
	}
	if strings.Contains(appJSONTxt, "NSCameraUsageDescription") || strings.Contains(appJSONTxt, "NSFaceIDUsageDescription") {
		t.Fatal("unused camera/FaceID descriptions must NOT be emitted when features are OFF")
	}
	packRaw, _ := os.ReadFile(filepath.Join(exportDir, "STORE-SUBMISSION-PACK.md"))
	packTxt := string(packRaw)
	for _, needle := range []string{"Demo Customer Account", "sleek_delete_account=1", "12 opted-in testers", "Target API 36"} {
		if !strings.Contains(packTxt, needle) {
			t.Fatalf("expected STORE-SUBMISSION-PACK.md to contain %q", needle)
		}
	}

	// Verify CLAUDE.md 1-line pointer &.claude/settings.json
	claudeMD, _ := os.ReadFile(filepath.Join(exportDir, "CLAUDE.md"))
	if strings.TrimSpace(string(claudeMD)) != "AGENTS.md" {
		t.Fatalf("CLAUDE.md must be 1-line pointer to AGENTS.md, got %q", string(claudeMD))
	}
	claudeSettings, _ := os.ReadFile(filepath.Join(exportDir, ".claude", "settings.json"))
	if !strings.Contains(string(claudeSettings), "expo@claude-plugins-official") {
		t.Fatal(".claude/settings.json must enable expo@claude-plugins-official")
	}

	// Verify dual-flavor assetlinks.json & AASA
	aasaRaw, _ := os.ReadFile(filepath.Join(exportDir, "server_files", ".well-known", "apple-app-site-association"))
	if !strings.Contains(string(aasaRaw), "K7M9P2X4Q8.") {
		t.Fatalf("expected Team ID in AASA: %s", string(aasaRaw))
	}
	alRaw, _ := os.ReadFile(filepath.Join(exportDir, "server_files", ".well-known", "assetlinks.json"))
	if !strings.Contains(string(alRaw), "3F:7A:91:C2") || !strings.Contains(string(alRaw), "8A:4C:19:F7") {
		t.Fatalf("expected debug + release SHA-256 in assetlinks.json: %s", string(alRaw))
	}

	// Verify 22-point compliance report passes cleanly on exported Modern Shop project
	loadedAfter, _ := mgr.Load("mint-shop")
	rep := CheckCompliance(loadedAfter, exportDir)
	if len(rep.Checks) != 22 {
		t.Fatalf("expected 22 compliance checks, got %d", len(rep.Checks))
	}
	if rep.OverallStatus != "pass" || rep.FailCount != 0 || rep.WarnCount != 0 || rep.PassCount != 22 {
		t.Fatalf("expected clean 22/22 compliance pass, got %+v", rep)
	}
	if len(res.Logs) < 4 {
		t.Fatalf("expected descriptive export logs, got %+v", res.Logs)
	}
}

func TestComplianceDigitalGoodsLMSAndSelectiveModules(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	lmsProj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "academy-lms",
		Name:       "Academy LMS",
		StarterKit: "courses-lms",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create courses-lms: %v", err)
	}
	lmsRep := CheckCompliance(lmsProj, "")
	if len(lmsRep.Checks) != 22 {
		t.Fatalf("expected 22 checks, got %d", len(lmsRep.Checks))
	}
	found311Warn := false
	for _, c := range lmsRep.Checks {
		if c.ID == "apple_3_1_1_digital_goods" && c.Status == "warn" {
			found311Warn = true
		}
	}
	if !found311Warn {
		t.Fatalf("expected Apple 3.1.1 Digital Goods warning on courses-lms starter kit, got %+v", lmsRep.Checks)
	}

	// Enable all 5 wired opt-in modules and verify selective package.json emission (Reanimated removed per)
	lmsProj.Publish.EnableHaptics = true
	lmsProj.Publish.EnableSharing = true
	lmsProj.Publish.EnablePush = true
	lmsProj.Publish.EnableAudio = true
	lmsProj.Publish.EnableFlashList = true
	if err := mgr.Save(lmsProj); err != nil {
		t.Fatalf("Save: %v", err)
	}

	exportDir := filepath.Join(tmp, "lms-expo")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "academy-lms", OutputDir: exportDir}); err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}
	pkgRaw, _ := os.ReadFile(filepath.Join(exportDir, "package.json"))
	txt := string(pkgRaw)
	for _, want := range []string{
		`"expo-haptics"`,
		`"expo-sharing"`,
		`"expo-notifications"`,
		`"expo-audio"`,
		`"@shopify/flash-list"`,
	} {
		if !strings.Contains(txt, want) {
			t.Fatalf("expected %s in package.json when enabled", want)
		}
	}
	if strings.Contains(txt, `"react-native-reanimated"`) {
		t.Fatal("unused react-native-reanimated must NOT be emitted")
	}
	if strings.Contains(txt, `"expo-av"`) {
		t.Fatal("deprecated expo-av must NEVER be emitted")
	}
}

func TestSelectiveTTSBarcodeBiometricEmission(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "signal-daily",
		Name:       "Signal Daily",
		StarterKit: "news-magazine",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create news-magazine: %v", err)
	}
	proj.Publish.EnableBarcode = true
	proj.Publish.EnableBiometric = true
	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save: %v", err)
	}

	exportDir := filepath.Join(tmp, "signal-expo")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:       "signal-daily",
		OutputDir:  exportDir,
		IncludeCI:  false,
		IncludeEAS: false,
	}); err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}

	pkgRaw, _ := os.ReadFile(filepath.Join(exportDir, "package.json"))
	txt := string(pkgRaw)
	for _, must := range []string{`"expo-speech"`, `"expo-camera"`, `"expo-local-authentication"`} {
		if !strings.Contains(txt, must) {
			t.Fatalf("expected %s in package.json when enabled", must)
		}
	}
	ttsRaw, err := os.ReadFile(filepath.Join(exportDir, "src", "core", "components", "ArticleTTSPlayer.tsx"))
	if err != nil {
		t.Fatalf("expected ArticleTTSPlayer.tsx when TTS enabled: %v", err)
	}
	if !strings.Contains(string(ttsRaw), "3000") || !strings.Contains(string(ttsRaw), "sessionId") {
		t.Fatal("ArticleTTSPlayer.tsx must enforce 3000-char chunking and monotonic sessionId")
	}
}

func TestBentoGridBlockSchemaPresetAndExport(t *testing.T) {
	foundCatalog := false
	for _, item := range BuiltInBlockCatalog() {
		if item.Type == "bento_grid" {
			foundCatalog = true
			break
		}
	}
	if !foundCatalog {
		t.Fatal("expected bento_grid in BuiltInBlockCatalog")
	}

	foundPreset := false
	for _, p := range BuiltInSectionPresets() {
		if p.ID == "bento-collection-grid" && len(p.Blocks) == 1 && p.Blocks[0].Type == "bento_grid" {
			foundPreset = true
			break
		}
	}
	if !foundPreset {
		t.Fatal("expected bento-collection-grid in BuiltInSectionPresets")
	}

	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	if _, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "bento-demo",
		Name:       "Bento Demo",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	_, blk, err := mgr.AddBlock(ipc.BlockAddParams{
		Slug:     "bento-demo",
		ScreenID: "home",
		Type:     "bento_grid",
		Title:    "Curated Collections",
	})
	if err != nil {
		t.Fatalf("AddBlock(bento_grid): %v", err)
	}
	if blk.Type != "bento_grid" || blk.Props["primary_tile"] == nil || blk.Props["secondary_tiles"] == nil {
		t.Fatalf("unexpected bento_grid defaults: %+v", blk)
	}

	exportDir := filepath.Join(tmp, "bento-expo")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      "bento-demo",
		OutputDir: exportDir,
	}); err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}
	rendererRaw, err := os.ReadFile(filepath.Join(exportDir, "src", "components", "BlockRenderer.tsx"))
	if err != nil {
		t.Fatalf("read BlockRenderer.tsx: %v", err)
	}
	txt := string(rendererRaw)
	if !strings.Contains(txt, `block.type === "bento_grid"`) || !strings.Contains(txt, "isTablet") {
		t.Fatal("exported BlockRenderer.tsx must render bento_grid with responsive tablet/phone layout")
	}
	if strings.Contains(txt, "TouchableOpacity") {
		t.Fatal("exported BlockRenderer.tsx must never use deprecated TouchableOpacity")
	}
}

// Regression test for MCP snapshot_restore blocked when app/screen/block is locked,
// and even human restores preserve app-level AI Lock.
func TestMCPSnapshotRestoreBlockedWhenLocked(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "lock-snap",
		Name:       "Lock Snap",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	snaps, err := mgr.ListSnapshots("lock-snap")
	if err != nil || len(snaps) == 0 {
		t.Fatalf("expected Initial setup snapshot, got %v %v", snaps, err)
	}
	initSnapID := snaps[0].ID

	// Lock app -> agent restore MUST fail with PROTECTED_APP_BLOCKED
	if _, err := mgr.SetAppLock("lock-snap", true); err != nil {
		t.Fatalf("SetAppLock: %v", err)
	}
	if _, err := mgr.RestoreSnapshot("lock-snap", initSnapID, true); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED for agent restore on locked app, got %v", err)
	}

	// Human restore preserves Locked=true instead of silently unlocking via old snapshot
	restored, err := mgr.RestoreSnapshot("lock-snap", initSnapID, false)
	if err != nil {
		t.Fatalf("human RestoreSnapshot: %v", err)
	}
	if !restored.Locked {
		t.Fatal("human RestoreSnapshot silently unlocked a locked app")
	}

	// Unlock app, lock a single block -> agent restore MUST fail with PROTECTED_SCREEN_BLOCKED
	if _, err := mgr.SetAppLock("lock-snap", false); err != nil {
		t.Fatal(err)
	}
	proj, _ = mgr.Load("lock-snap")
	proj.Screens[0].Blocks[0].Locked = true
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.RestoreSnapshot("lock-snap", initSnapID, true); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedScreenBlocked {
		t.Fatalf("expected PROTECTED_SCREEN_BLOCKED for agent restore over locked block, got %v", err)
	}
}

// Regression test for concurrent saves + lock preservation + stale expected_updated_at rejection.
func TestManagerConcurrentSaveNoLostUpdate(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	if _, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "race-app",
		Name:       "Race App",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	}); err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Concurrent AddBlock calls from 8 goroutines must NOT corrupt app.json or lose any block.
	const workers = 8
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, _, err := mgr.AddBlock(ipc.BlockAddParams{
				Slug:     "race-app",
				ScreenID: "home",
				Type:     "cta_banner",
				Title:    "Concurrent Banner",
			})
			if err != nil {
				errs <- err
			}
		}()
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Fatalf("concurrent AddBlock error: %v", e)
	}
	loaded, err := mgr.Load("race-app")
	if err != nil {
		t.Fatalf("Load after concurrent writes: %v", err)
	}
	banners := 0
	for _, b := range loaded.Screens[0].Blocks {
		if b.Title == "Concurrent Banner" {
			banners++
		}
	}
	if banners != workers {
		t.Fatalf("expected %d banners, got %d (lost update)", workers, banners)
	}
}

// Regression test for SaveFromStudio preserves on-disk Locked flag and rejects stale expected_updated_at.
func TestLockNotRevertedByStaleSave(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	stale, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "stale-save",
		Name:       "Stale Save",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}
	// Lock on disk
	lockedProj, err := mgr.SetAppLock("stale-save", true)
	if err != nil {
		t.Fatal(err)
	}
	// Stale save with ExpectedUpdatedAt mismatch must fail
	staleWithCheck := stale
	staleWithCheck.ExpectedUpdatedAt = "2020-01-01T00:00:00Z"
	if _, err := mgr.SaveFromStudio(staleWithCheck, false); err == nil {
		t.Fatal("expected stale expected_updated_at save to fail")
	}
	// Studio save without ExpectedUpdatedAt must STILL preserve on-disk Locked=true
	stale.Locked = false
	stale.Name = "Renamed Safely"
	saved, err := mgr.SaveFromStudio(stale, false)
	if err != nil {
		t.Fatalf("SaveFromStudio: %v", err)
	}
	if !saved.Locked || !lockedProj.Locked {
		t.Fatal("SaveFromStudio reverted on-disk Locked=true back to false")
	}
}

// Regression test for unreadable/torn screen file fails Load loudly and is NEVER deleted on Save.
func TestLoadUnreadableScreenDoesNotDeleteOnSave(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "torn-screen",
		Name:       "Torn Screen",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(proj.Screens) < 2 {
		t.Fatal("expected at least 2 screens")
	}
	targetID := proj.Screens[1].ID
	tornPath := filepath.Join(tmp, "apps", "torn-screen", "screens", targetID+".blocks.json")
	if err := os.WriteFile(tornPath, []byte(`{"id":"broken", corrupted json`), 0o600); err != nil {
		t.Fatal(err)
	}
	// Load MUST fail loudly rather than silently dropping the screen
	if _, err := mgr.Load("torn-screen"); err == nil {
		t.Fatal("Load silently skipped corrupted screen file")
	}
	// Saving a subset of screens MUST NOT delete the corrupted.blocks.json file on disk
	proj.Screens = proj.Screens[:1]
	if err := mgr.Save(proj); err != nil {
		t.Fatalf("Save: %v", err)
	}
	if _, err := os.Stat(tornPath); err != nil {
		t.Fatalf("Save permanently deleted unreadable/corrupted screen file %s", tornPath)
	}
}

// Regression test for AppMetaUpdateParams with empty Tags pointer clears existing tags.
func TestAppMetaUpdateClearsTags(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	if _, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "tag-clear",
		Name:       "Tag Clear",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	}); err != nil {
		t.Fatal(err)
	}
	initial := []ipc.AppTag{{Name: "VIP", Color: "cyan"}}
	p1, err := mgr.UpdateMeta(ipc.AppMetaUpdateParams{Slug: "tag-clear", Tags: &initial})
	if err != nil || len(p1.Tags) != 1 {
		t.Fatalf("set tags failed: %v %+v", err, p1.Tags)
	}
	empty := []ipc.AppTag{}
	p2, err := mgr.UpdateMeta(ipc.AppMetaUpdateParams{Slug: "tag-clear", Tags: &empty})
	if err != nil || len(p2.Tags) != 0 {
		t.Fatalf("expected empty tags slice to clear tags, got %v %+v", err, p2.Tags)
	}
}

// Regression test for deleting slugs cleans up m.slugLocks without retaining entries indefinitely.
func TestManagerDeleteCleansSlugLock(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	for i := 0; i < 10; i++ {
		slug := fmt.Sprintf("ephemeral-%d", i)
		if _, err := mgr.Create(ipc.AppCreateParams{
			Slug:       slug,
			Name:       slug,
			StarterKit: "modern-shop",
			SourceMode: "sample",
		}); err != nil {
			t.Fatalf("Create %s: %v", slug, err)
		}
		if err := mgr.Delete(slug); err != nil {
			t.Fatalf("Delete %s: %v", slug, err)
		}
	}
	mgr.mu.Lock()
	remaining := len(mgr.slugLocks)
	mgr.mu.Unlock()
	if remaining != 0 {
		t.Fatalf("expected 0 retained slugLocks after Delete, got %d", remaining)
	}
}

// Regression test covering compliance honesty, reserved routes, and re-export merge gates:
// 1. Honest compliance rejects dQw4w9WgXcQ, badge:"DEMO", com.sleeklocal.*, ABCD123456, AA:BB:CC:...
// 2. Reserved Expo Router screen IDs are rejected by AddScreen.
// 3. Re-export merges custom user package.json deps, refreshes app-schema.json, and emits tabBarIcon + tabBarBadge.
func TestFixPass5AuditRegressions(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "audit-shop",
		Name:       "Audit Shop",
		StarterKit: "modern-shop",
		SourceMode: "wp_live",
		WPURL:      "https://store.nordicgoods.example",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// 1. Reserved screen IDs must be rejected
	for _, reserved := range []string{"product", "post", "checkout", "delete-account", "report-content", "login", "cart", "_layout"} {
		if _, err := mgr.AddScreen(ipc.ScreenAddParams{Slug: "audit-shop", ID: reserved, Title: "Bad"}); err == nil {
			t.Fatalf("expected reserved screen ID %q to be rejected", reserved)
		}
	}

	// 2. Default com.sleeklocal.*, dummy Team ID, dummy SHA-256, and Rickroll/DEMO block props MUST fail compliance!
	proj.Publish.BundleID = "com.sleeklocal.auditshop"
	proj.Publish.IOSTeamID = "ABCD123456"
	proj.Publish.AndroidSHA256Debug = "AA:BB:CC:DD"
	proj.Screens[0].Blocks = append(proj.Screens[0].Blocks, Block{
		ID:      "vid-bad",
		Type:    "video_spotlight",
		Title:   "Demo Video",
		Visible: true,
		Props: map[string]any{
			"video_url": "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
			"badge":     "DEMO",
		},
	})
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}
	repBad := CheckCompliance(proj, "")
	var placeholderFailed, craftFailed bool
	for _, c := range repBad.Checks {
		if c.ID == "apple_2_1_zero_placeholders" && c.Status == "fail" {
			placeholderFailed = true
		}
		if c.ID == "native_craft_ai_export" && c.Status == "fail" {
			craftFailed = true
		}
	}
	if !placeholderFailed {
		t.Fatalf("expected apple_2_1_zero_placeholders to FAIL on dQw4w9WgXcQ / DEMO badge, got %+v", repBad.Checks)
	}
	if !craftFailed {
		t.Fatalf("expected native_craft_ai_export to FAIL on com.sleeklocal.* / ABCD123456 / AA:BB:CC:DD, got %+v", repBad.Checks)
	}

	// 3. Export with custom user package.json dependency preserved on re-export + vector tabBarIcon & tabBarBadge
	proj.Publish.BundleID = "com.nordicgoods.auditshop"
	proj.Publish.IOSTeamID = "K7M9P2X4Q8"
	proj.Publish.AndroidSHA256Debug = ""
	proj.Screens[0].Blocks = proj.Screens[0].Blocks[:len(proj.Screens[0].Blocks)-1]
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}

	exportDir := filepath.Join(tmp, "reexport-test")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "audit-shop", OutputDir: exportDir}); err != nil {
		t.Fatalf("first export: %v", err)
	}

	tabsRaw, err := os.ReadFile(filepath.Join(exportDir, "src", "app", "(tabs)", "_layout.tsx"))
	if err != nil {
		t.Fatalf("read tabs layout: %v", err)
	}
	tabsTxt := string(tabsRaw)
	if !strings.Contains(tabsTxt, "@expo/vector-icons/Feather") || !strings.Contains(tabsTxt, "tabBarIcon") || !strings.Contains(tabsTxt, "tabBarBadge") {
		t.Fatalf("expected Feather vector tabBarIcon and tabBarBadge in (tabs)/_layout.tsx, got:\n%s", tabsTxt)
	}

	// Simulate user adding a custom npm dependency to package.json, then enabling haptics and re-exporting.
	pkgPath := filepath.Join(exportDir, "package.json")
	pkgRaw, _ := os.ReadFile(pkgPath)
	var pkgDoc map[string]any
	if err := json.Unmarshal(pkgRaw, &pkgDoc); err != nil {
		t.Fatal(err)
	}
	deps := pkgDoc["dependencies"].(map[string]any)
	deps["dayjs"] = "^1.11.13"
	modPkg, _ := json.MarshalIndent(pkgDoc, "", "  ")
	if err := os.WriteFile(pkgPath, modPkg, 0o644); err != nil {
		t.Fatal(err)
	}

	proj.Publish.EnableHaptics = true
	proj.Name = "Audit Shop Updated"
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{Slug: "audit-shop", OutputDir: exportDir}); err != nil {
		t.Fatalf("second export: %v", err)
	}

	mergedRaw, _ := os.ReadFile(pkgPath)
	var mergedDoc map[string]any
	if err := json.Unmarshal(mergedRaw, &mergedDoc); err != nil {
		t.Fatal(err)
	}
	mergedDeps := mergedDoc["dependencies"].(map[string]any)
	if mergedDeps["dayjs"] != "^1.11.13" {
		t.Fatalf("re-export wiped user custom package.json dependency dayjs: %+v", mergedDeps)
	}
	if _, ok := mergedDeps["expo-haptics"]; !ok {
		t.Fatalf("re-export did not merge newly enabled expo-haptics into package.json: %+v", mergedDeps)
	}
	schemaRaw, _ := os.ReadFile(filepath.Join(exportDir, "src", "config", "app-schema.json"))
	if !strings.Contains(string(schemaRaw), "Audit Shop Updated") {
		t.Fatal("re-export did not refresh src/config/app-schema.json with updated Studio changes")
	}
}

func TestExportBlocksAllHighConfidenceSecretsAndAllowsPromoCodes(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))

	// 1. Normal promo codes (SAVE20, HEARTH10, VOLT-8841) MUST export & pass compliance cleanly.
	cleanProj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "promo-clean",
		Name:       "Promo Clean",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}
	cleanProj.Screens[0].Blocks[0].Props = map[string]any{
		"message": "Use SAVE20, HEARTH10, or VOLT-8841 at checkout",
		"code":    "VOLT-8841",
	}
	if err := mgr.Save(cleanProj); err != nil {
		t.Fatal(err)
	}
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      "promo-clean",
		OutputDir: filepath.Join(tmp, "exports", "promo-clean"),
	}); err != nil {
		t.Fatalf("expected benign promo codes to export cleanly, got %v", err)
	}

	// 2. High-confidence API keys MUST be blocked on ExportExpoProject with CodeSecretRejected.
	secretCases := []struct {
		name  string
		token string
	}{
		{"openai", "sk-proj-AbCdEfGhIjKlMnOpQrStUvWxYz012345"},
		{"google", "AIzaSyD-1234567890abcdefghijKLMNOPQRS12"},
		{"github", "ghp_1234567890abcdefghijklmnop"},
		{"expo", "expo_1234567890abcdefghijklmnop"},
		{"woo", "ck_0123456789abcdef0123456789abcdef01234567"},
	}
	for _, tc := range secretCases {
		slug := "leak-" + tc.name
		p, err := mgr.Create(ipc.AppCreateParams{
			Slug:       slug,
			Name:       "Leak " + tc.name,
			StarterKit: "modern-shop",
			SourceMode: "sample",
		})
		if err != nil {
			t.Fatal(err)
		}
		if p.Screens[0].Blocks[0].Props == nil {
			p.Screens[0].Blocks[0].Props = map[string]any{}
		}
		p.Screens[0].Blocks[0].Props["subtitle"] = "leaked " + tc.token
		// ValidateProject / Save must block high-confidence secrets immediately.
		if saveErr := mgr.Save(p); saveErr == nil || ipc.AsAPIError(saveErr).Code != ipc.CodeSecretRejected {
			t.Fatalf("expected Save to reject %s key with CodeSecretRejected, got %v", tc.name, saveErr)
		}
		// Defense-in-depth: even if tainted JSON already exists on disk, ExportExpoProject must also block it.
		if err := writeJSONAtomic(filepath.Join(mgr.screensDir(slug), p.Screens[0].ID+".blocks.json"), p.Screens[0]); err != nil {
			t.Fatal(err)
		}
		_, expErr := mgr.ExportExpoProject(ipc.ExportExpoParams{
			Slug:      slug,
			OutputDir: filepath.Join(tmp, "exports", slug),
		})
		if expErr == nil || ipc.AsAPIError(expErr).Code != ipc.CodeSecretRejected {
			t.Fatalf("expected CodeSecretRejected for %s key, got %v", tc.name, expErr)
		}
	}
}

func TestDangerousURLRejectionAcrossProjectFields(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "url-guard",
		Name:       "URL Guard",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}

	// 1. legal.privacy.public_url = "javascript:alert(1)" rejected in ValidateProject and UpdateSystemScreens.
	badLegal := proj
	sys := NormalizeSystemScreensConfig(proj.SystemScreens, proj)
	if sys.Auth.ResetHeadline == "" || sys.Auth.ResetSubtitle == "" || sys.Auth.ResetButton == "" {
		t.Fatalf("expected non-empty Auth Reset defaults, got %+v", sys.Auth)
	}
	if !strings.Contains(strings.ToLower(sys.EmptyStates.Wishlist.Message), "heart") {
		t.Fatalf("expected wishlist empty copy to mention heart icon, got %q", sys.EmptyStates.Wishlist.Message)
	}
	if strings.Contains(strings.ToLower(sys.OfflineNotFound.NotFoundMessage), "screen") {
		t.Fatalf("expected 404 copy to use 'page' instead of 'screen', got %q", sys.OfflineNotFound.NotFoundMessage)
	}
	sys.Legal.Privacy.PublicURL = "javascript:alert(1)"
	badLegal.SystemScreens = &sys
	if err := ValidateProject(&badLegal); err == nil {
		t.Fatal("expected javascript: legal.privacy.public_url to fail ValidateProject")
	}
	if _, err := mgr.UpdateSystemScreens(ipc.SystemScreensUpdateParams{
		Slug:          "url-guard",
		SystemScreens: json.RawMessage(`{"legal":{"privacy":{"public_url":"javascript:alert(1)"}}}`),
	}); err == nil {
		t.Fatal("expected javascript: legal.privacy.public_url to fail UpdateSystemScreens")
	}

	// 2. props.image_url = "data:text/html,<script>..." rejected in AddBlock & UpdateBlock.
	if _, _, err := mgr.AddBlock(ipc.BlockAddParams{
		Slug:     "url-guard",
		ScreenID: "home",
		Type:     "hero_slider",
		Title:    "Bad Hero",
		Props:    map[string]any{"image_url": "data:text/html,<script>alert(1)</script>"},
	}); err == nil {
		t.Fatal("expected data:text/html image_url to fail AddBlock")
	}
	if _, _, err := mgr.UpdateBlock(ipc.BlockUpdateParams{
		Slug:     "url-guard",
		ScreenID: "home",
		BlockID:  proj.Screens[0].Blocks[0].ID,
		Props: map[string]any{
			"secondary_tiles": []map[string]any{
				{"title": "Tile", "image_url": "data:text/html,<script>x</script>"},
			},
		},
	}); err == nil {
		t.Fatal("expected nested secondary_tiles data:text/html image_url to fail UpdateBlock")
	}

	// 3. vbscript: in drawer_items[].target & javascript: in action.target rejected.
	badDrawer := proj
	badDrawer.Theme.DrawerItems = []DrawerNavItem{{ID: "d1", Label: "Bad", Target: "vbscript:msgbox(1)"}}
	if err := ValidateProject(&badDrawer); err == nil {
		t.Fatal("expected vbscript: drawer target to fail ValidateProject")
	}
	if _, _, err := mgr.UpdateBlock(ipc.BlockUpdateParams{
		Slug:     "url-guard",
		ScreenID: "home",
		BlockID:  proj.Screens[0].Blocks[0].ID,
		Action:   map[string]any{"type": "open_url", "target": "java\tscript:alert(1)"},
	}); err == nil {
		t.Fatal("expected obfuscated javascript: open_url target to fail UpdateBlock")
	}

	// 4. Safe schemes (local-asset:, https://, tel:, mailto:, relative routes) remain allowed.
	if _, _, err := mgr.AddBlock(ipc.BlockAddParams{
		Slug:     "url-guard",
		ScreenID: "home",
		Type:     "hero_slider",
		Title:    "Safe Hero",
		Props:    map[string]any{"image_url": "local-asset:banner.jpg", "booking_url": "https://book.example.com"},
	}); err != nil {
		t.Fatalf("expected safe local-asset: and https:// props to succeed, got %v", err)
	}
}

func TestScreenIDCollisionCannotBypassAILockAndBOMAndUnicodeCreate(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "lock-collision",
		Name:       "Lock Collision",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatal(err)
	}
	proj.Screens[0].Locked = true
	if err := mgr.Save(proj); err != nil {
		t.Fatal(err)
	}

	// Canonical collision attempt: {ID:"home", Locked:true} + {ID:"HOME", Locked:false} MUST be rejected!
	attack := proj
	attack.Screens = append(append([]Screen{}, proj.Screens...), Screen{
		ID:     "HOME",
		Title:  "Hijacked Home",
		Icon:   "home",
		Kind:   "tab",
		Locked: false,
		Blocks: []Block{DefaultBlockForType("blk-hijack", "header", "Hijacked")},
	})
	if _, err := mgr.SaveFromStudio(attack, true); err == nil {
		t.Fatal("expected canonical screen ID collision (home + HOME) to be rejected before lock check")
	}

	// Duplicate block ID within a screen MUST be rejected!
	dupBlk := proj
	dupBlk.Screens = append([]Screen{}, proj.Screens...)
	dupBlk.Screens[0].Locked = false
	dupBlk.Screens[0].Blocks = []Block{
		DefaultBlockForType("blk-dup", "header", "One"),
		DefaultBlockForType("blk-dup", "rich_text", "Two"),
	}
	if err := ValidateProject(&dupBlk); err == nil {
		t.Fatal("expected duplicate block IDs on same screen to fail ValidateProject")
	}

	// UTF-8 BOM-prefixed app.json and screens/home.blocks.json MUST load cleanly!
	appJSONPath := filepath.Join(tmp, "apps", "lock-collision", "app.json")
	rawManifest, err := os.ReadFile(appJSONPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(appJSONPath, append([]byte{0xEF, 0xBB, 0xBF}, rawManifest...), 0o600); err != nil {
		t.Fatal(err)
	}
	homeBlkPath := filepath.Join(tmp, "apps", "lock-collision", "screens", "home.blocks.json")
	rawScreen, err := os.ReadFile(homeBlkPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(homeBlkPath, append([]byte{0xEF, 0xBB, 0xBF}, rawScreen...), 0o600); err != nil {
		t.Fatal(err)
	}
	if reloaded, err := mgr.Load("lock-collision"); err != nil || reloaded.Slug != "lock-collision" {
		t.Fatalf("expected BOM-prefixed project files to load cleanly, got err=%v", err)
	}

	// Consecutive non-Latin Unicode app creation with empty Slug MUST auto-deduplicate slugs cleanly!
	jp, err := mgr.Create(ipc.AppCreateParams{Name: "日本語ストア", StarterKit: "modern-shop", SourceMode: "sample"})
	if err != nil {
		t.Fatalf("Create Japanese app: %v", err)
	}
	bn, err := mgr.Create(ipc.AppCreateParams{Name: "ঢাকা শপ", StarterKit: "modern-shop", SourceMode: "sample"})
	if err != nil {
		t.Fatalf("Create Bengali app: %v", err)
	}
	if jp.Slug == bn.Slug || jp.Slug == "" || bn.Slug == "" {
		t.Fatalf("expected distinct auto-deduplicated slugs for non-Latin apps, got %q and %q", jp.Slug, bn.Slug)
	}

	// Degenerate image resize guards must never panic.
	skinny := image.NewNRGBA(image.Rect(0, 0, 1000, 1))
	_ = resizeCover(skinny, 1, 1000)
	_ = resizeCatmullRom(skinny, 0, 0)
}
