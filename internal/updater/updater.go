package updater

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

const (
	DefaultGitHubAPIBase               = "https://api.github.com"
	DefaultRepoPath                    = "SleekEngine/sleeklocal-press2app"
	DefaultReleasesURL                 = "https://github.com/SleekEngine/sleeklocal-press2app/releases"
	DefaultReleaseDownloadPrefix       = "https://github.com/SleekEngine/sleeklocal-press2app/releases/download/"
	EnvUpdateAPIBase                   = "SLPRESS2APP_UPDATE_API_BASE"
	CheckTimeout                       = 5 * time.Second
	CacheTTL                           = 6 * time.Hour
	MaxAssetDownloadBytes        int64 = 100 << 20 // 100 MiB download cap
	MaxUpdaterRedirects                = 5
)

func updaterCheckRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= MaxUpdaterRedirects {
		return fmt.Errorf("too many redirects (%d) while contacting update server", len(via))
	}
	if !AllowInsecureBaseURLForTest && !strings.EqualFold(req.URL.Scheme, "https") {
		return fmt.Errorf("refused insecure redirect to %s://%s", req.URL.Scheme, req.URL.Host)
	}
	return nil
}

func hardenUpdaterHTTPClient(client *http.Client, timeout time.Duration) *http.Client {
	if client == nil {
		return &http.Client{
			Timeout:       timeout,
			CheckRedirect: updaterCheckRedirect,
		}
	}
	cloned := *client
	prev := cloned.CheckRedirect
	cloned.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if err := updaterCheckRedirect(req, via); err != nil {
			return err
		}
		if prev != nil {
			return prev(req, via)
		}
		return nil
	}
	return &cloned
}

// AllowInsecureBaseURLForTest is strictly a test-only override hook for httptest.Server unit tests.
// Production binaries NEVER set this to true.
var AllowInsecureBaseURLForTest = false

var semverExtractRe = regexp.MustCompile(`\bv?(\d+\.\d+\.\d+(?:-[0-9A-Za-z.-]+)?)\b`)

var cacheMu sync.Mutex

// UpdateCheckResult summarizes a GitHub Releases update check for the Studio UI, CLI, and daemon.
type UpdateCheckResult struct {
	CurrentVersion  string   `json:"current_version"`
	LatestVersion   string   `json:"latest_version"`
	TagName         string   `json:"tag_name"`
	Channel         string   `json:"channel"`
	UpdateAvailable bool     `json:"update_available"`
	Prerelease      bool     `json:"prerelease"`
	ReleaseName     string   `json:"release_name,omitempty"`
	ReleaseNotes    string   `json:"release_notes,omitempty"`
	Highlights      []string `json:"highlights,omitempty"`
	ReleaseURL      string   `json:"release_url"`
	ReleaseBaseURL  string   `json:"release_base_url,omitempty"`
	AssetName       string   `json:"asset_name,omitempty"`
	DownloadURL     string   `json:"download_url,omitempty"`
	ChecksumsURL    string   `json:"checksums_url,omitempty"`
	SignatureURL    string   `json:"signature_url,omitempty"`
	MinisignSigned  bool     `json:"minisign_signed"`
	PublishedAt     string   `json:"published_at,omitempty"`
	CheckedAt       string   `json:"checked_at"`
	FromCache       bool     `json:"from_cache"`
	Offline         bool     `json:"offline"`
	StatusMessage   string   `json:"status_message,omitempty"`
}

// StagedUpdateResult describes a Minisign + SHA-256 verified update artifact staged in <HOME>\tmp\downloads\.
type StagedUpdateResult struct {
	ReleaseBaseURL   string `json:"release_base_url"`
	AssetName        string `json:"asset_name"`
	StagedPath       string `json:"staged_path"`
	SHA256           string `json:"sha256"`
	SizeBytes        int64  `json:"size_bytes"`
	VerifiedKeyIndex int    `json:"verified_key_index"` // 1 = current, 2 = spare
	VerifiedKeyLabel string `json:"verified_key_label"`
	TrustedComment   string `json:"trusted_comment"`
	StagedAt         string `json:"staged_at"`
}

type githubRelease struct {
	TagName     string        `json:"tag_name"`
	Name        string        `json:"name"`
	Body        string        `json:"body"`
	HTMLURL     string        `json:"html_url"`
	Draft       bool          `json:"draft"`
	Prerelease  bool          `json:"prerelease"`
	PublishedAt string        `json:"published_at"`
	Assets      []githubAsset `json:"assets"`
}

type githubAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type cachedUpdateFile struct {
	APIBaseURL string            `json:"api_base_url"`
	Result     UpdateCheckResult `json:"result"`
}

// CacheFilePath returns <HOME>\cache\update-check.json.
func CacheFilePath(paths config.Paths) string {
	return filepath.Join(paths.CacheDir, "update-check.json")
}

// EffectiveAPIBaseURL resolves the GitHub Releases API base URL (param > env override > default).
func EffectiveAPIBaseURL(override string) string {
	if s := strings.TrimSpace(override); s != "" {
		return strings.TrimRight(s, "/")
	}
	if env := strings.TrimSpace(os.Getenv(EnvUpdateAPIBase)); env != "" {
		return strings.TrimRight(env, "/")
	}
	return DefaultGitHubAPIBase
}

// CheckGitHubRelease queries GitHub Releases for SleekEngine/sleeklocal-press2app with a strict 5s timeout
// and graceful offline fallback (never returns an error on connectivity failures).
func CheckGitHubRelease(
	ctx context.Context,
	currentVersion string,
	channel string,
	apiBaseURL string,
	client *http.Client,
) (UpdateCheckResult, error) {
	ch, ok := config.NormalizeUpdateChannel(channel)
	if !ok {
		ch = "stable"
	}
	base := EffectiveAPIBaseURL(apiBaseURL)
	curClean := NormalizeVersion(currentVersion)
	now := time.Now().UTC().Format(time.RFC3339)

	offlineResult := func(msg string) UpdateCheckResult {
		return UpdateCheckResult{
			CurrentVersion:  curClean,
			LatestVersion:   curClean,
			TagName:         "v" + curClean,
			Channel:         ch,
			UpdateAvailable: false,
			ReleaseURL:      DefaultReleasesURL,
			CheckedAt:       now,
			Offline:         true,
			StatusMessage:   msg,
		}
	}

	reqCtx, cancel := context.WithTimeout(ctx, CheckTimeout)
	defer cancel()

	client = hardenUpdaterHTTPClient(client, CheckTimeout)

	var endpoint string
	if ch == "beta" {
		endpoint = fmt.Sprintf("%s/repos/%s/releases?per_page=5", base, DefaultRepoPath)
	} else {
		endpoint = fmt.Sprintf("%s/repos/%s/releases/latest", base, DefaultRepoPath)
	}

	body, statusCode, err := fetchSmallBytesWithStatus(reqCtx, client, endpoint, 1<<20)
	if err != nil {
		if statusCode == http.StatusNotFound {
			return UpdateCheckResult{
				CurrentVersion:  curClean,
				LatestVersion:   curClean,
				TagName:         "v" + curClean,
				Channel:         ch,
				UpdateAvailable: false,
				ReleaseURL:      DefaultReleasesURL,
				CheckedAt:       now,
				Offline:         false,
				StatusMessage:   "You are on the latest available build for this channel.",
			}, nil
		}
		return offlineResult("Offline — update check paused quietly"), nil
	}

	var chosen *githubRelease
	if ch == "beta" {
		var list []githubRelease
		if err := json.Unmarshal(body, &list); err != nil {
			return offlineResult("Could not parse release feed"), nil
		}
		for i := range list {
			r := &list[i]
			if r.Draft || strings.TrimSpace(r.TagName) == "" {
				continue
			}
			if chosen == nil || CompareVersions(r.TagName, chosen.TagName) > 0 {
				chosen = r
			}
		}
	} else {
		var rel githubRelease
		if err := json.Unmarshal(body, &rel); err != nil {
			return offlineResult("Could not parse latest release"), nil
		}
		if !rel.Draft && strings.TrimSpace(rel.TagName) != "" {
			chosen = &rel
		}
	}

	if chosen == nil {
		return UpdateCheckResult{
			CurrentVersion:  curClean,
			LatestVersion:   curClean,
			TagName:         "v" + curClean,
			Channel:         ch,
			UpdateAvailable: false,
			ReleaseURL:      DefaultReleasesURL,
			CheckedAt:       now,
			Offline:         false,
			StatusMessage:   "No published releases yet on this channel.",
		}, nil
	}

	latestVer := NormalizeVersion(chosen.TagName)
	available := IsNewerVersion(latestVer, curClean)
	releaseURL := strings.TrimSpace(chosen.HTMLURL)
	if releaseURL == "" {
		releaseURL = DefaultReleasesURL + "/tag/" + chosen.TagName
	}

	var checksumsURL, sigURL, downloadURL, assetName, releaseBaseURL string
	for _, a := range chosen.Assets {
		lower := strings.ToLower(strings.TrimSpace(a.Name))
		switch {
		case lower == "sha256sums.txt" || (checksumsURL == "" && lower == "checksums.txt"):
			checksumsURL = a.BrowserDownloadURL
		case lower == "sha256sums.txt.minisig" || (sigURL == "" && lower == "checksums.txt.minisig"):
			sigURL = a.BrowserDownloadURL
		case strings.HasSuffix(lower, "-setup.exe") || strings.HasSuffix(lower, "setup.exe"):
			downloadURL = a.BrowserDownloadURL
			assetName = a.Name
		case downloadURL == "" && (strings.HasSuffix(lower, ".zip") || strings.HasSuffix(lower, ".exe")):
			downloadURL = a.BrowserDownloadURL
			assetName = a.Name
		}
	}
	if checksumsURL != "" {
		if idx := strings.LastIndex(checksumsURL, "/"); idx > 0 {
			releaseBaseURL = checksumsURL[:idx]
		}
	} else if downloadURL != "" {
		if idx := strings.LastIndex(downloadURL, "/"); idx > 0 {
			releaseBaseURL = downloadURL[:idx]
		}
	}

	minisignSigned := checksumsURL != "" && sigURL != ""
	statusMsg := "You are up to date."
	if available {
		if ch == "beta" {
			statusMsg = fmt.Sprintf("Version %s is ready (Early Access).", latestVer)
		} else {
			statusMsg = fmt.Sprintf("Version %s is ready.", latestVer)
		}
	}

	return UpdateCheckResult{
		CurrentVersion:  curClean,
		LatestVersion:   latestVer,
		TagName:         chosen.TagName,
		Channel:         ch,
		UpdateAvailable: available,
		Prerelease:      chosen.Prerelease,
		ReleaseName:     strings.TrimSpace(chosen.Name),
		ReleaseNotes:    strings.TrimSpace(chosen.Body),
		Highlights:      extractReleaseHighlights(chosen.Body, 6),
		ReleaseURL:      releaseURL,
		ReleaseBaseURL:  releaseBaseURL,
		AssetName:       assetName,
		DownloadURL:     downloadURL,
		ChecksumsURL:    checksumsURL,
		SignatureURL:    sigURL,
		MinisignSigned:  minisignSigned,
		PublishedAt:     chosen.PublishedAt,
		CheckedAt:       now,
		FromCache:       false,
		Offline:         false,
		StatusMessage:   statusMsg,
	}, nil
}

// CheckWithCache performs a cached (6h TTL) update check persisted to <HOME>\cache\update-check.json.
func CheckWithCache(
	ctx context.Context,
	paths config.Paths,
	currentVersion string,
	channel string,
	apiBaseURL string,
	force bool,
	client *http.Client,
) UpdateCheckResult {
	ch, ok := config.NormalizeUpdateChannel(channel)
	if !ok {
		ch = "stable"
	}
	base := EffectiveAPIBaseURL(apiBaseURL)
	curClean := NormalizeVersion(currentVersion)
	cachePath := CacheFilePath(paths)

	var cached *cachedUpdateFile
	cacheMu.Lock()
	raw, readErr := os.ReadFile(cachePath)
	cacheMu.Unlock()
	if readErr == nil {
		var c cachedUpdateFile
		if json.Unmarshal(raw, &c) == nil &&
			c.APIBaseURL == base &&
			c.Result.Channel == ch &&
			c.Result.CurrentVersion == curClean {
			cached = &c
		}
	}

	if !force && cached != nil && !cached.Result.Offline {
		if ts, err := time.Parse(time.RFC3339, cached.Result.CheckedAt); err == nil {
			if time.Since(ts) < CacheTTL {
				res := cached.Result
				res.FromCache = true
				return res
			}
		}
	}

	res, _ := CheckGitHubRelease(ctx, curClean, ch, base, client)
	if !res.Offline {
		_ = saveCacheFile(cachePath, cachedUpdateFile{
			APIBaseURL: base,
			Result:     res,
		})
		return res
	}

	if cached != nil && !cached.Result.Offline {
		fallback := cached.Result
		fallback.FromCache = true
		fallback.Offline = true
		fallback.StatusMessage = "Offline — showing last cached update check"
		return fallback
	}
	return res
}

func saveCacheFile(path string, payload cachedUpdateFile) error {
	b, err := json.MarshalIndent(payload, "", " ")
	if err != nil {
		return err
	}
	cacheMu.Lock()
	defer cacheMu.Unlock()
	return config.WriteFileAtomic(path, b, 0o600)
}

// ParseChecksums parses a standard SHA-256 SHA256SUMS.txt (`<64-hex> <filename>`).
func ParseChecksums(data []byte) (map[string]string, error) {
	out := make(map[string]string)
	sc := bufio.NewScanner(strings.NewReader(string(data)))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(strings.TrimSpace(fields[0]))
		name := strings.TrimPrefix(strings.TrimSpace(fields[1]), "*")
		if len(sum) != 64 {
			return nil, fmt.Errorf("invalid sha256 length for %q", name)
		}
		if _, err := hex.DecodeString(sum); err != nil {
			return nil, fmt.Errorf("invalid sha256 hex for %q: %w", name, err)
		}
		out[filepath.Base(name)] = sum
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("SHA256SUMS.txt contains no valid entries")
	}
	return out, nil
}

// ValidateReleaseBaseURL restricts production release downloads strictly to
// https://github.com/SleekEngine/sleeklocal-press2app/releases/download/<tag>.
func ValidateReleaseBaseURL(raw string) (string, string, error) {
	base := strings.TrimRight(strings.TrimSpace(raw), "/")
	if base == "" {
		return "", "", ipc.NewError(
			ipc.CodeInvalidArgument,
			"Release download base URL is empty.",
			"Run an update check first or pass a valid GitHub release download URL.",
			false,
		)
	}
	u, err := url.Parse(base)
	if err != nil || u.Scheme == "" || u.Host == "" {
		return "", "", ipc.NewError(ipc.CodeInvalidArgument, "Invalid release download base URL.", "Only official GitHub Releases HTTPS URLs are permitted.", false)
	}
	if AllowInsecureBaseURLForTest {
		// In unit tests, allow httptest loopback servers and extract optional /releases/download/<tag> or trailing tag.
		tag := ""
		parts := strings.Split(strings.Trim(u.Path, "/"), "/")
		if len(parts) > 0 && parts[len(parts)-1] != "" {
			if m := semverExtractRe.FindStringSubmatch(parts[len(parts)-1]); len(m) > 1 {
				tag = parts[len(parts)-1]
			}
		}
		return base, tag, nil
	}
	if !strings.EqualFold(u.Scheme, "https") || !strings.EqualFold(u.Hostname(), "github.com") {
		return "", "", ipc.NewError(
			ipc.CodeSignatureInvalid,
			fmt.Sprintf("Refused untrusted release download host %q.", base),
			"Updates can only be staged from https://github.com/SleekEngine/sleeklocal-press2app/releases/download/<tag>/.",
			false,
		)
	}
	const wantPrefix = "/SleekEngine/sleeklocal-press2app/releases/download/"
	if !strings.HasPrefix(u.Path, wantPrefix) {
		return "", "", ipc.NewError(
			ipc.CodeSignatureInvalid,
			fmt.Sprintf("Refused untrusted release download path %q.", u.Path),
			"Updates can only be staged from official SleekEngine GitHub Releases.",
			false,
		)
	}
	tag := strings.Trim(strings.TrimPrefix(u.Path, wantPrefix), "/")
	if tag == "" || strings.Contains(tag, "/") || strings.Contains(tag, "..") {
		return "", "", ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Invalid release tag %q in download URL.", tag),
			"Expected https://github.com/SleekEngine/sleeklocal-press2app/releases/download/<tag>.",
			false,
		)
	}
	return base, tag, nil
}

// VerifyAndStageUpdate verifies Minisign + SHA-256 and stages an update without version comparison
// (maintained for unit-test compatibility; production callers should use VerifyAndStageUpdateForVersion).
func VerifyAndStageUpdate(
	ctx context.Context,
	paths config.Paths,
	releaseBaseURL string,
	assetName string,
	pubKeys []string,
	client *http.Client,
) (StagedUpdateResult, error) {
	return VerifyAndStageUpdateForVersion(ctx, paths, "", releaseBaseURL, assetName, pubKeys, client)
}

// VerifyAndStageUpdateForVersion downloads SHA256SUMS.txt + SHA256SUMS.txt.minisig from a verified
// GitHub Releases base URL, verifies the Minisign signature against pubKeys (current + spare)
// BEFORE trusting any checksum, enforces version binding & downgrade protection (> currentVersion),
// and stages the SHA-256-verified installer cleanly into <HOME>\tmp\downloads\.
func VerifyAndStageUpdateForVersion(
	ctx context.Context,
	paths config.Paths,
	currentVersion string,
	releaseBaseURL string,
	assetName string,
	pubKeys []string,
	client *http.Client,
) (StagedUpdateResult, error) {
	base, urlTag, err := ValidateReleaseBaseURL(releaseBaseURL)
	if err != nil {
		return StagedUpdateResult{}, err
	}
	if len(pubKeys) == 0 {
		pubKeys = DefaultTrustedPublicKeys
	}
	client = hardenUpdaterHTTPClient(client, 5*time.Minute)

	checksumsName := "SHA256SUMS.txt"
	checksumsURL := base + "/" + checksumsName
	checksumBytes, statusCode, err := fetchSmallBytesWithStatus(ctx, client, checksumsURL, 1<<20)
	if err != nil && statusCode == http.StatusNotFound {
		checksumsName = "checksums.txt"
		checksumsURL = base + "/" + checksumsName
		checksumBytes, _, err = fetchSmallBytesWithStatus(ctx, client, checksumsURL, 1<<20)
	}
	if err != nil {
		return StagedUpdateResult{}, ipc.NewError(
			ipc.CodeOffline,
			"Could not download the update verification file. Please check your internet connection.",
			"Check your internet connection and try again.",
			true,
		)
	}

	sigURL := checksumsURL + ".minisig"
	sigBytes, _, err := fetchSmallBytesWithStatus(ctx, client, sigURL, 64<<10)
	if err != nil {
		return StagedUpdateResult{}, ipc.NewError(
			ipc.CodeSignatureInvalid,
			"Could not download the official SleekLocal update signature.",
			"Update stopped for your safety. Please try again later.",
			true,
		)
	}

	keyIdx, trustedComment, err := VerifyMinisignAny(checksumBytes, sigBytes, pubKeys)
	if err != nil {
		return StagedUpdateResult{}, ipc.NewError(
			ipc.CodeSignatureInvalid,
			"Could not verify the official SleekLocal digital signature for this update.",
			"Update stopped for your safety. Only official verified updates can be installed.",
			false,
		)
	}

	sums, err := ParseChecksums(checksumBytes)
	if err != nil {
		return StagedUpdateResult{}, ipc.NewError(
			ipc.CodeSignatureInvalid,
			"The update verification file could not be read safely.",
			"Please try again later or download the update directly from the releases page.",
			false,
		)
	}

	chosenAsset := filepath.Base(strings.TrimSpace(assetName))
	if chosenAsset == "" || chosenAsset == "." || chosenAsset == string(filepath.Separator) {
		chosenAsset = pickPreferredAsset(sums)
	}
	expectedSHA, ok := sums[chosenAsset]
	if !ok {
		return StagedUpdateResult{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Installer %q was not found in the verified update list.", chosenAsset),
			"Please check for updates again to refresh the release list.",
			false,
		)
	}

	// Version binding & downgrade protection:
	// Extract signed version from trustedComment or verified asset filename and bind against URL tag + currentVersion.
	signedVer := ""
	if m := semverExtractRe.FindStringSubmatch(trustedComment); len(m) > 1 {
		signedVer = NormalizeVersion(m[1])
	}
	assetVer := ""
	if m := semverExtractRe.FindStringSubmatch(chosenAsset); len(m) > 1 {
		assetVer = NormalizeVersion(m[1])
	}
	if urlTag != "" {
		wantVer := NormalizeVersion(urlTag)
		matchesComment := signedVer != "" && CompareVersions(signedVer, wantVer) == 0
		matchesAsset := assetVer != "" && CompareVersions(assetVer, wantVer) == 0
		if !matchesComment && !matchesAsset {
			return StagedUpdateResult{}, ipc.NewError(
				ipc.CodeSignatureInvalid,
				"This update does not match the expected version and was stopped for your safety.",
				"Please check for updates again.",
				false,
			)
		}
	}
	effectiveVer := signedVer
	if effectiveVer == "" {
		effectiveVer = assetVer
	}
	if effectiveVer == "" && urlTag != "" {
		effectiveVer = NormalizeVersion(urlTag)
	}
	if strings.TrimSpace(currentVersion) != "" {
		if effectiveVer == "" {
			return StagedUpdateResult{}, ipc.NewError(
				ipc.CodeSignatureInvalid,
				"This update is missing required version information and was stopped for your safety.",
				"Please try again later.",
				false,
			)
		}
		if !IsNewerVersion(effectiveVer, currentVersion) {
			return StagedUpdateResult{}, ipc.NewError(
				ipc.CodeSignatureInvalid,
				fmt.Sprintf("Version v%s is not newer than your installed version (v%s).", effectiveVer, NormalizeVersion(currentVersion)),
				"Only newer versions of Press2App can be installed.",
				false,
			)
		}
	}

	if err := os.MkdirAll(paths.TmpDownloads, 0o700); err != nil {
		return StagedUpdateResult{}, err
	}

	tmpPath := filepath.Join(paths.TmpDownloads, fmt.Sprintf("%s.%d.part", chosenAsset, time.Now().UnixNano()))
	finalPath := filepath.Join(paths.TmpDownloads, chosenAsset)
	assetURL := base + "/" + chosenAsset

	actualSHA, sizeBytes, dlErr := downloadAndHash(ctx, client, assetURL, tmpPath)
	if dlErr != nil {
		_ = os.Remove(tmpPath)
		return StagedUpdateResult{}, ipc.NewError(
			ipc.CodeOffline,
			"Could not download the update installer. Please check your internet connection.",
			"Check your internet connection and try again.",
			true,
		)
	}
	if !strings.EqualFold(actualSHA, expectedSHA) {
		_ = os.Remove(tmpPath)
		return StagedUpdateResult{}, ipc.NewError(
			ipc.CodeSignatureInvalid,
			"The downloaded update file failed its safety check and was discarded.",
			"Please try downloading the update again.",
			false,
		)
	}

	_ = os.Remove(finalPath)
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		return StagedUpdateResult{}, fmt.Errorf("stage verified update %s: %w", finalPath, err)
	}

	return StagedUpdateResult{
		ReleaseBaseURL:   base,
		AssetName:        chosenAsset,
		StagedPath:       finalPath,
		SHA256:           actualSHA,
		SizeBytes:        sizeBytes,
		VerifiedKeyIndex: keyIdx + 1,
		VerifiedKeyLabel: keyLabelForIndex(keyIdx),
		TrustedComment:   trustedComment,
		StagedAt:         time.Now().UTC().Format(time.RFC3339),
	}, nil
}

func pickPreferredAsset(sums map[string]string) string {
	names := make([]string, 0, len(sums))
	for name := range sums {
		names = append(names, name)
	}
	sort.Strings(names)
	priorities := []string{"-windows-amd64-setup.exe", "setup.exe", ".exe", ".zip"}
	for _, suffix := range priorities {
		for _, name := range names {
			if strings.HasSuffix(strings.ToLower(name), suffix) {
				return name
			}
		}
	}
	if len(names) > 0 {
		return names[0]
	}
	return ""
}

func keyLabelForIndex(idx int) string {
	switch idx {
	case 0:
		return "current"
	case 1:
		return "spare"
	default:
		return fmt.Sprintf("key-%d", idx+1)
	}
}

// --- SemVer 2.0.0 Comparator (handles pre-release suffixes cleanly) ---

type parsedSemver struct {
	major int
	minor int
	patch int
	pre   []string
}

// NormalizeVersion strips any leading "v"/"V" and surrounding whitespace.
func NormalizeVersion(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimPrefix(s, "v")
	s = strings.TrimPrefix(s, "V")
	if s == "" {
		return "0.0.0"
	}
	return s
}

func parseSemver(raw string) parsedSemver {
	s := NormalizeVersion(raw)
	if idx := strings.IndexByte(s, '+'); idx >= 0 {
		s = s[:idx] // build metadata does not affect precedence
	}
	var pre []string
	if idx := strings.IndexByte(s, '-'); idx >= 0 {
		prePart := s[idx+1:]
		s = s[:idx]
		if prePart != "" {
			pre = strings.Split(prePart, ".")
		}
	}
	parts := strings.Split(s, ".")
	var maj, min, pat int
	if len(parts) > 0 {
		maj, _ = strconv.Atoi(parts[0])
	}
	if len(parts) > 1 {
		min, _ = strconv.Atoi(parts[1])
	}
	if len(parts) > 2 {
		pat, _ = strconv.Atoi(parts[2])
	}
	return parsedSemver{major: maj, minor: min, patch: pat, pre: pre}
}

// CompareVersions compares two semver strings: returns -1 if a < b, 0 if a == b, +1 if a > b.
// Pre-release precedence follows SemVer 2.0.0: 0.1.0-alpha < 0.1.0-beta.1 < 0.1.0 < 0.1.1.
func CompareVersions(a, b string) int {
	pa := parseSemver(a)
	pb := parseSemver(b)
	if pa.major != pb.major {
		return cmpInt(pa.major, pb.major)
	}
	if pa.minor != pb.minor {
		return cmpInt(pa.minor, pb.minor)
	}
	if pa.patch != pb.patch {
		return cmpInt(pa.patch, pb.patch)
	}
	// Release without pre-release has higher precedence than one with pre-release.
	if len(pa.pre) == 0 && len(pb.pre) == 0 {
		return 0
	}
	if len(pa.pre) == 0 {
		return 1
	}
	if len(pb.pre) == 0 {
		return -1
	}
	n := len(pa.pre)
	if len(pb.pre) < n {
		n = len(pb.pre)
	}
	for i := 0; i < n; i++ {
		if pa.pre[i] == pb.pre[i] {
			continue
		}
		ai, aNum := strconv.Atoi(pa.pre[i])
		bi, bNum := strconv.Atoi(pb.pre[i])
		switch {
		case aNum == nil && bNum == nil:
			return cmpInt(ai, bi)
		case aNum == nil:
			return -1 // numeric identifiers have lower precedence than non-numeric
		case bNum == nil:
			return 1
		default:
			if pa.pre[i] < pb.pre[i] {
				return -1
			}
			return 1
		}
	}
	return cmpInt(len(pa.pre), len(pb.pre))
}

// IsNewerVersion returns true when candidate is strictly newer than current.
func IsNewerVersion(candidate, current string) bool {
	return CompareVersions(candidate, current) > 0
}

func cmpInt(a, b int) int {
	if a < b {
		return -1
	}
	if a > b {
		return 1
	}
	return 0
}

func extractReleaseHighlights(body string, maxItems int) []string {
	if maxItems <= 0 {
		maxItems = 5
	}
	var out []string
	sc := bufio.NewScanner(strings.NewReader(body))
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if strings.HasPrefix(line, "- ") || strings.HasPrefix(line, "* ") {
			item := strings.TrimSpace(line[2:])
			item = strings.ReplaceAll(item, "**", "")
			if item != "" {
				out = append(out, item)
				if len(out) >= maxItems {
					break
				}
			}
		}
	}
	return out
}

func fetchSmallBytesWithStatus(ctx context.Context, client *http.Client, rawURL string, maxBytes int64) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, 0, err
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App-Updater/1.0")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, resp.StatusCode, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes))
	return data, resp.StatusCode, err
}

func downloadAndHash(ctx context.Context, client *http.Client, rawURL, dstPath string) (string, int64, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return "", 0, err
	}
	req.Header.Set("User-Agent", "SleekLocal-Press2App-Updater/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return "", 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", 0, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	f, err := os.OpenFile(dstPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return "", 0, err
	}
	h := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(f, h), io.LimitReader(resp.Body, MaxAssetDownloadBytes+1))
	closeErr := f.Close()
	if copyErr != nil {
		return "", 0, copyErr
	}
	if closeErr != nil {
		return "", 0, closeErr
	}
	if n > MaxAssetDownloadBytes {
		return "", n, fmt.Errorf("release asset exceeds maximum allowed download size (%d bytes)", MaxAssetDownloadBytes)
	}
	return hex.EncodeToString(h.Sum(nil)), n, nil
}
