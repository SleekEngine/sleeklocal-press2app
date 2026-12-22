package updater

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
)

func TestDefaultTrustedPublicKeysValid(t *testing.T) {
	if len(DefaultTrustedPublicKeys) < 2 {
		t.Fatalf("expected current + spare keys, got %d", len(DefaultTrustedPublicKeys))
	}
	for i, k := range DefaultTrustedPublicKeys {
		pk, err := ParseMinisignPublicKey(k)
		if err != nil {
			t.Fatalf("DefaultTrustedPublicKeys[%d] invalid: %v", i, err)
		}
		if len(pk.PublicKey) != 32 {
			t.Fatalf("DefaultTrustedPublicKeys[%d] unexpected pubkey len %d", i, len(pk.PublicKey))
		}
	}
}

func TestCompareVersions(t *testing.T) {
	ordered := []string{
		"0.1.0-alpha",
		"0.1.0-alpha.1",
		"0.1.0-beta.1",
		"0.1.0-beta.2",
		"0.1.0-beta.10",
		"0.1.0",
		"0.1.1",
		"v0.2.0-beta.1",
		"v0.2.0",
		"1.0.0",
	}
	for i := 0; i < len(ordered); i++ {
		if CompareVersions(ordered[i], ordered[i]) != 0 {
			t.Fatalf("expected %s == %s", ordered[i], ordered[i])
		}
		for j := i + 1; j < len(ordered); j++ {
			if !IsNewerVersion(ordered[j], ordered[i]) {
				t.Fatalf("expected %s > %s", ordered[j], ordered[i])
			}
			if IsNewerVersion(ordered[i], ordered[j]) {
				t.Fatalf("expected %s < %s", ordered[i], ordered[j])
			}
		}
	}
}

func TestCheckGitHubReleaseStableBetaAndCache(t *testing.T) {
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		w.Header().Set("Content-Type", "application/json")
		switch r.URL.Path {
		case "/repos/SleekEngine/sleeklocal-press2app/releases/latest":
			_ = json.NewEncoder(w).Encode(map[string]any{
				"tag_name":     "v0.2.0",
				"name":         "SleekLocal Press2App v0.2.0",
				"body":         "- Zero-bloat 10 Starter Kits\n- 16-point 2026 Store Pre-Flight Gate\n- Borderless Light Mode polish",
				"html_url":     "https://github.com/SleekEngine/sleeklocal-press2app/releases/tag/v0.2.0",
				"prerelease":   false,
				"published_at": "2026-12-17T10:00:00Z",
				"assets": []map[string]any{
					{"name": "SHA256SUMS.txt", "browser_download_url": "https://example.test/v0.2.0/SHA256SUMS.txt"},
					{"name": "SHA256SUMS.txt.minisig", "browser_download_url": "https://example.test/v0.2.0/SHA256SUMS.txt.minisig"},
					{"name": "SleekLocal-Press2App-Setup.exe", "browser_download_url": "https://example.test/v0.2.0/SleekLocal-Press2App-Setup.exe"},
				},
			})
		case "/repos/SleekEngine/sleeklocal-press2app/releases":
			_ = json.NewEncoder(w).Encode([]map[string]any{
				{
					"tag_name":     "v0.3.0-beta.1",
					"name":         "Press2App v0.3.0 Beta 1",
					"body":         "- Early beta preview",
					"html_url":     "https://github.com/SleekEngine/sleeklocal-press2app/releases/tag/v0.3.0-beta.1",
					"prerelease":   true,
					"published_at": "2026-12-17T12:00:00Z",
				},
				{
					"tag_name":   "v0.2.0",
					"name":       "Press2App v0.2.0",
					"prerelease": false,
				},
			})
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	paths := config.NewPaths(t.TempDir())
	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs: %v", err)
	}

	// Stable check populates cache.
	res1 := CheckWithCache(context.Background(), paths, "0.1.0-alpha", "stable", srv.URL, false, srv.Client())
	if !res1.UpdateAvailable || res1.LatestVersion != "0.2.0" || !res1.MinisignSigned || res1.FromCache {
		t.Fatalf("unexpected stable result: %+v", res1)
	}
	if len(res1.Highlights) != 3 {
		t.Fatalf("expected 3 release highlights, got %v", res1.Highlights)
	}

	// Second call within 6h hits local cache without hitting HTTP server.
	res2 := CheckWithCache(context.Background(), paths, "0.1.0-alpha", "stable", srv.URL, false, srv.Client())
	if !res2.FromCache || hits.Load() != 1 {
		t.Fatalf("expected cache hit (fromCache=%v hits=%d)", res2.FromCache, hits.Load())
	}

	// Force=true bypasses cache.
	res3 := CheckWithCache(context.Background(), paths, "0.1.0-alpha", "stable", srv.URL, true, srv.Client())
	if res3.FromCache || hits.Load() != 2 {
		t.Fatalf("expected forced refresh (fromCache=%v hits=%d)", res3.FromCache, hits.Load())
	}

	// Beta channel returns pre-release v0.3.0-beta.1.
	betaRes := CheckWithCache(context.Background(), paths, "0.2.0", "beta", srv.URL, false, srv.Client())
	if !betaRes.UpdateAvailable || betaRes.LatestVersion != "0.3.0-beta.1" || !betaRes.Prerelease {
		t.Fatalf("unexpected beta result: %+v", betaRes)
	}
}

func TestCheckGitHubReleaseOfflineGracefulFallback(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	badURL := srv.URL
	srv.Close() // guaranteed refused connection

	res, err := CheckGitHubRelease(context.Background(), "0.1.0-alpha", "stable", badURL, nil)
	if err != nil {
		t.Fatalf("expected graceful offline fallback without error, got %v", err)
	}
	if !res.Offline || res.UpdateAvailable {
		t.Fatalf("expected offline=true update_available=false, got %+v", res)
	}
}

func TestVerifyAndStageUpdateMinisignAndSHA256(t *testing.T) {
	oldAllow := AllowInsecureBaseURLForTest
	AllowInsecureBaseURLForTest = true
	defer func() { AllowInsecureBaseURLForTest = oldAllow }()

	kCurrent, err := GenerateMinisignKeyPair()
	if err != nil {
		t.Fatalf("GenerateMinisignKeyPair current: %v", err)
	}
	kSpare, err := GenerateMinisignKeyPair()
	if err != nil {
		t.Fatalf("GenerateMinisignKeyPair spare: %v", err)
	}
	kUntrusted, err := GenerateMinisignKeyPair()
	if err != nil {
		t.Fatalf("GenerateMinisignKeyPair untrusted: %v", err)
	}
	pubKeys := []string{
		FormatMinisignPublicKey(kCurrent.KeyID, kCurrent.PublicKey),
		FormatMinisignPublicKey(kSpare.KeyID, kSpare.PublicKey),
	}

	assetBytes := []byte("sleeklocal-press2app-verified-installer-payload-v0.2.0")
	sumArr := sha256.Sum256(assetBytes)
	assetSHA := hex.EncodeToString(sumArr[:])
	sumsText := []byte(fmt.Sprintf("%s SleekLocal-Press2App-Setup.exe\n", assetSHA))

	var serveSig []byte
	var serveAsset []byte

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/SHA256SUMS.txt":
			_, _ = w.Write(sumsText)
		case "/SHA256SUMS.txt.minisig":
			_, _ = w.Write(serveSig)
		case "/SleekLocal-Press2App-Setup.exe":
			_, _ = w.Write(serveAsset)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	paths := config.NewPaths(t.TempDir())
	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs: %v", err)
	}

	// 1. Valid signature with spare key (rotation test) + valid SHA-256.
	serveSig, err = SignMinisign(sumsText, kSpare, "press2app test", "release:v0.2.0")
	if err != nil {
		t.Fatalf("SignMinisign spare: %v", err)
	}
	serveAsset = assetBytes

	staged, err := VerifyAndStageUpdate(context.Background(), paths, srv.URL, "SleekLocal-Press2App-Setup.exe", pubKeys, srv.Client())
	if err != nil {
		t.Fatalf("VerifyAndStageUpdate spare key failed: %v", err)
	}
	if staged.VerifiedKeyIndex != 2 || staged.VerifiedKeyLabel != "spare" || staged.SHA256 != assetSHA {
		t.Fatalf("unexpected staged metadata: %+v", staged)
	}
	if filepath.Dir(staged.StagedPath) != paths.TmpDownloads {
		t.Fatalf("expected staged file in TmpDownloads %s, got %s", paths.TmpDownloads, staged.StagedPath)
	}
	gotBytes, err := os.ReadFile(staged.StagedPath)
	if err != nil || string(gotBytes) != string(assetBytes) {
		t.Fatalf("staged content mismatch: err=%v", err)
	}

	// 2. Untrusted signature MUST fail before trusting checksums.
	serveSig, _ = SignMinisign(sumsText, kUntrusted, "", "evil")
	if _, err := VerifyAndStageUpdate(context.Background(), paths, srv.URL, "SleekLocal-Press2App-Setup.exe", pubKeys, srv.Client()); err == nil {
		t.Fatalf("expected untrusted minisign signature to fail")
	}

	// 3. Valid current key signature, but tampered binary SHA-256 MUST fail.
	serveSig, _ = SignMinisign(sumsText, kCurrent, "", "release:v0.2.0")
	serveAsset = []byte("tampered-binary-bytes")
	if _, err := VerifyAndStageUpdate(context.Background(), paths, srv.URL, "SleekLocal-Press2App-Setup.exe", pubKeys, srv.Client()); err == nil {
		t.Fatalf("expected tampered asset SHA-256 to fail")
	}
}

// Regression test for reject non-GitHub hosts, plain HTTP, and downgrade/replay attacks.
func TestStageRejectsNonGitHubBaseAndDowngrade(t *testing.T) {
	paths := config.NewPaths(t.TempDir())
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	// Production default (AllowInsecureBaseURLForTest == false) MUST reject HTTP & non-GitHub hosts.
	badBases := []string{
		"http://attacker.lan/v0.0.9",
		"http://github.com/SleekEngine/sleeklocal-press2app/releases/download/v0.2.0",
		"https://evil.example.com/SleekEngine/sleeklocal-press2app/releases/download/v0.2.0",
		"https://github.com/OtherOrg/repo/releases/download/v0.2.0",
		"https://github.com/SleekEngine/sleeklocal-press2app/releases/download/v0.2.0/extra",
	}
	for _, b := range badBases {
		if _, _, err := ValidateReleaseBaseURL(b); err == nil {
			t.Fatalf("ValidateReleaseBaseURL accepted untrusted base %q", b)
		}
	}
	if _, tag, err := ValidateReleaseBaseURL("https://github.com/SleekEngine/sleeklocal-press2app/releases/download/v0.2.0"); err != nil || tag != "v0.2.0" {
		t.Fatalf("expected official GitHub download URL to pass with tag v0.2.0, got tag=%q err=%v", tag, err)
	}

	// Downgrade & replay protection: genuine signed v0.1.0 MUST be rejected when currentVersion is 0.1.0 or 0.2.0!
	oldAllow := AllowInsecureBaseURLForTest
	AllowInsecureBaseURLForTest = true
	defer func() { AllowInsecureBaseURLForTest = oldAllow }()

	kp, err := GenerateMinisignKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	pubKeys := []string{FormatMinisignPublicKey(kp.KeyID, kp.PublicKey)}
	payload := []byte("genuine-signed-v0.1.0-installer")
	sum := sha256.Sum256(payload)
	sumsTxt := []byte(fmt.Sprintf("%s SleekLocal-Press2App-v0.1.0-windows-amd64-setup.exe\n", hex.EncodeToString(sum[:])))
	sig, err := SignMinisign(sumsTxt, kp, "", "release:v0.1.0")
	if err != nil {
		t.Fatal(err)
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/v0.1.0/SHA256SUMS.txt":
			_, _ = w.Write(sumsTxt)
		case "/v0.1.0/SHA256SUMS.txt.minisig":
			_, _ = w.Write(sig)
		case "/v0.1.0/SleekLocal-Press2App-v0.1.0-windows-amd64-setup.exe":
			_, _ = w.Write(payload)
		case "/v0.2.0/SHA256SUMS.txt":
			// Replaying v0.1.0 manifest under /v0.2.0 tag URL!
			_, _ = w.Write(sumsTxt)
		case "/v0.2.0/SHA256SUMS.txt.minisig":
			_, _ = w.Write(sig)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	// Equal version (0.1.0 <= 0.1.0) rejected
	if _, err := VerifyAndStageUpdateForVersion(context.Background(), paths, "0.1.0", srv.URL+"/v0.1.0", "", pubKeys, srv.Client()); err == nil {
		t.Fatal("expected equal-version staging to be rejected")
	}
	// Downgrade (0.1.0 < 0.2.0) rejected
	if _, err := VerifyAndStageUpdateForVersion(context.Background(), paths, "0.2.0", srv.URL+"/v0.1.0", "", pubKeys, srv.Client()); err == nil {
		t.Fatal("expected downgrade staging to be rejected")
	}
	// Tag mismatch replay (v0.1.0 manifest served at /v0.2.0) rejected
	if _, err := VerifyAndStageUpdateForVersion(context.Background(), paths, "0.0.9", srv.URL+"/v0.2.0", "", pubKeys, srv.Client()); err == nil {
		t.Fatal("expected tag-mismatched manifest replay to be rejected")
	}
	// Strict upgrade (0.1.0 > 0.0.9) succeeds
	if _, err := VerifyAndStageUpdateForVersion(context.Background(), paths, "0.0.9", srv.URL+"/v0.1.0", "", pubKeys, srv.Client()); err != nil {
		t.Fatalf("expected valid upgrade 0.0.9 -> 0.1.0 to succeed, got %v", err)
	}
}

// Regression test for deterministic asset selection prefers -windows-amd64-setup.exe.
func TestPickPreferredAssetDeterministic(t *testing.T) {
	sums := map[string]string{
		"z-other.exe":    "a",
		"a-portable.zip": "b",
		"SleekLocal-Press2App-v0.2.0-windows-amd64-setup.exe": "c",
		"b-setup.exe": "d",
	}
	for i := 0; i < 20; i++ {
		got := pickPreferredAsset(sums)
		if got != "SleekLocal-Press2App-v0.2.0-windows-amd64-setup.exe" {
			t.Fatalf("expected deterministic -windows-amd64-setup.exe, got %q", got)
		}
	}
}

// Regression test for concurrent forced update checks serialize unique-temp atomic cache writes cleanly.
func TestUpdaterConcurrentCacheWriteSafe(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{
			"tag_name":     "v0.2.0",
			"name":         "SleekLocal Press2App v0.2.0",
			"body":         "- Concurrent cache safety test",
			"html_url":     "https://github.com/SleekEngine/sleeklocal-press2app/releases/tag/v0.2.0",
			"prerelease":   false,
			"published_at": "2026-12-18T00:00:00Z",
		})
	}))
	defer srv.Close()

	paths := config.NewPaths(t.TempDir())
	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs: %v", err)
	}

	const workers = 20
	var wg sync.WaitGroup
	errCh := make(chan error, workers)
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			res := CheckWithCache(context.Background(), paths, "0.1.0", "stable", srv.URL, true, srv.Client())
			if res.Offline || res.LatestVersion != "0.2.0" {
				errCh <- fmt.Errorf("unexpected concurrent check result: %+v", res)
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Fatalf("%v", err)
	}

	// Verify final cache file is valid JSON and zero stray.tmp files remain.
	cachePath := CacheFilePath(paths)
	raw, err := os.ReadFile(cachePath)
	if err != nil {
		t.Fatalf("ReadFile cache: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal(raw, &parsed); err != nil {
		t.Fatalf("cache file is not valid JSON: %v", err)
	}
	entries, err := os.ReadDir(filepath.Dir(cachePath))
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".tmp") {
			t.Fatalf("stray temp file left behind: %s", e.Name())
		}
	}
}

func TestUpdaterRejectsHTTPSRedirectDowngradeAndExcessiveRedirects(t *testing.T) {
	oldAllow := AllowInsecureBaseURLForTest
	AllowInsecureBaseURLForTest = false
	defer func() { AllowInsecureBaseURLForTest = oldAllow }()

	var httpHits atomic.Int32
	httpSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		httpHits.Add(1)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("insecure-payload"))
	}))
	defer httpSrv.Close()

	tlsSrv := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/downgrade":
			http.Redirect(w, r, httpSrv.URL+"/payload", http.StatusFound)
		case "/loop":
			http.Redirect(w, r, "/loop", http.StatusFound)
		default:
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("ok"))
		}
	}))
	defer tlsSrv.Close()

	client := hardenUpdaterHTTPClient(tlsSrv.Client(), CheckTimeout)

	// 1. HTTPS -> HTTP redirect downgrade must be rejected and never reach httpSrv.
	_, _, err := fetchSmallBytesWithStatus(context.Background(), client, tlsSrv.URL+"/downgrade", 1024)
	if err == nil || !strings.Contains(err.Error(), "refused insecure redirect") {
		t.Fatalf("expected insecure redirect error, got %v", err)
	}
	if httpHits.Load() != 0 {
		t.Fatalf("HTTP target should never be contacted on downgrade redirect, got %d hits", httpHits.Load())
	}

	tmpDst := filepath.Join(t.TempDir(), "asset.bin")
	if _, _, err := downloadAndHash(context.Background(), client, tlsSrv.URL+"/downgrade", tmpDst); err == nil || !strings.Contains(err.Error(), "refused insecure redirect") {
		t.Fatalf("expected downloadAndHash to reject HTTP downgrade redirect, got %v", err)
	}
	if httpHits.Load() != 0 {
		t.Fatalf("HTTP target contacted during downloadAndHash downgrade redirect: %d hits", httpHits.Load())
	}

	// 2. More than 5 redirects must be rejected cleanly.
	_, _, err = fetchSmallBytesWithStatus(context.Background(), client, tlsSrv.URL+"/loop", 1024)
	if err == nil || !strings.Contains(err.Error(), "too many redirects") {
		t.Fatalf("expected too many redirects error, got %v", err)
	}

	// 3. Direct HTTPS request still succeeds.
	body, status, err := fetchSmallBytesWithStatus(context.Background(), client, tlsSrv.URL+"/ok", 1024)
	if err != nil || status != http.StatusOK || string(body) != "ok" {
		t.Fatalf("expected direct HTTPS fetch to succeed, got status=%d body=%q err=%v", status, string(body), err)
	}
}
