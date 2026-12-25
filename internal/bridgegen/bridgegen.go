package bridgegen

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/wpbridge"
)

const (
	PluginSlug    = "sleeklocal-press2app-bridge"
	PluginVersion = "1.0.0"
	ZipFileName   = "sleeklocal-press2app-bridge.zip"
)

//go:embed all:assets/sleeklocal-press2app-bridge
var embeddedAssets embed.FS

// GenerateResult describes the generated sleeklocal-press2app-bridge.zip artifact.
type GenerateResult struct {
	Path               string   `json:"path"`
	Version            string   `json:"version"`
	SizeBytes          int64    `json:"size_bytes"`
	SHA256             string   `json:"sha256"`
	Files              []string `json:"files"`
	SecurityGuarantees []string `json:"security_guarantees"`
}

// InstallLocalResult describes a 1-click install into a local SleekLocal Press WordPress site.
type InstallLocalResult struct {
	PressSlug    string   `json:"press_slug"`
	SiteURL      string   `json:"site_url"`
	PluginDir    string   `json:"plugin_dir"`
	Version      string   `json:"version"`
	FilesWritten []string `json:"files_written"`
	ActivateHint string   `json:"activate_hint"`
}

// SecurityGuarantees returns the plain-English security checklist baked into the generated Bridge plugin.
func SecurityGuarantees() []string {
	return []string{
		"0 Embedded Admin Keys (zero ck_/cs_ secrets)",
		"60s Single-Use 256-Bit Checkout Handoff Token",
		"UTM Mobile App Order Attribution",
		"FCM HTTP v1 & Expo Push (PII-safe SHA-256 IDs)",
	}
}

type embeddedEntry struct {
	relPath string // slash-separated inside sleeklocal-press2app-bridge/...
	data    []byte
}

func collectEmbeddedEntries() ([]embeddedEntry, error) {
	const rootPrefix = "assets/"
	var entries []embeddedEntry
	err := fs.WalkDir(embeddedAssets, "assets/"+PluginSlug, func(p string, d fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if d.IsDir() {
			return nil
		}
		data, err := embeddedAssets.ReadFile(p)
		if err != nil {
			return err
		}
		// Normalize CRLF -> LF on embedded text/PHP files so generated ZIP archives are
		// deterministic and Linux WordPress-friendly even when checked out with Git autocrlf=true.
		if isBridgeTextAsset(p) {
			data = bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n"))
		}
		if ipc.ContainsWooAdminSecret(string(data)) {
			return ipc.NewError(ipc.CodeSecretRejected, "Embedded bridge asset failed secret check.", "", false)
		}
		rel := strings.TrimPrefix(p, rootPrefix)
		entries = append(entries, embeddedEntry{
			relPath: path.Clean(rel),
			data:    data,
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(entries, func(i, j int) bool {
		return entries[i].relPath < entries[j].relPath
	})
	return entries, nil
}

func isBridgeTextAsset(p string) bool {
	lower := strings.ToLower(path.Base(p))
	return strings.HasSuffix(lower, ".php") ||
		strings.HasSuffix(lower, ".txt") ||
		strings.HasSuffix(lower, ".md") ||
		lower == "license"
}

// BuildZipBytes deterministically builds sleeklocal-press2app-bridge.zip in memory.
func BuildZipBytes() ([]byte, []string, error) {
	entries, err := collectEmbeddedEntries()
	if err != nil {
		return nil, nil, err
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fixedTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	files := make([]string, 0, len(entries))
	for _, e := range entries {
		hdr := &zip.FileHeader{
			Name:     e.relPath,
			Method:   zip.Deflate,
			Modified: fixedTime,
		}
		hdr.SetMode(0o644)
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			_ = zw.Close()
			return nil, nil, err
		}
		if _, err := w.Write(e.data); err != nil {
			_ = zw.Close()
			return nil, nil, err
		}
		files = append(files, e.relPath)
	}
	if err := zw.Close(); err != nil {
		return nil, nil, err
	}
	return buf.Bytes(), files, nil
}

// GenerateZip writes sleeklocal-press2app-bridge.zip to outPath (file or directory).
// If outPath is empty, writes into fallbackDir/sleeklocal-press2app-bridge.zip.
func GenerateZip(outPath, fallbackDir string) (GenerateResult, error) {
	target := strings.TrimSpace(outPath)
	if target == "" {
		if strings.TrimSpace(fallbackDir) == "" {
			return GenerateResult{}, ipc.NewError(ipc.CodeInvalidArgument, "Output path is required.", "Provide --out <path>.", false)
		}
		target = filepath.Join(fallbackDir, ZipFileName)
	}

	var destFile string
	if strings.HasSuffix(strings.ToLower(target), ".zip") {
		validDir, err := config.ValidateExportDir(filepath.Dir(target))
		if err != nil {
			return GenerateResult{}, err
		}
		base := filepath.Base(target)
		if strings.ContainsAny(base, `/\:*?"<>|`) || base == "." || base == ".." {
			return GenerateResult{}, ipc.NewError(ipc.CodeInvalidArgument, "Invalid zip filename.", "Use a simple filename like sleeklocal-press2app-bridge.zip.", false)
		}
		destFile = filepath.Join(validDir, base)
	} else {
		validDir, err := config.ValidateExportDir(target)
		if err != nil {
			return GenerateResult{}, err
		}
		destFile = filepath.Join(validDir, ZipFileName)
	}

	// Refuse overwriting an existing arbitrary.zip file whose basename is not sleeklocal-press2app-bridge.zip.
	if fi, statErr := os.Stat(destFile); statErr == nil && !fi.IsDir() {
		if !strings.EqualFold(filepath.Base(destFile), ZipFileName) {
			return GenerateResult{}, ipc.NewError(
				ipc.CodeInvalidArgument,
				fmt.Sprintf("Refusing to overwrite existing non-bridge archive %q.", destFile),
				fmt.Sprintf("Choose a new filename or use %s.", ZipFileName),
				false,
			)
		}
	}

	zipBytes, files, err := BuildZipBytes()
	if err != nil {
		return GenerateResult{}, err
	}
	if err := os.MkdirAll(filepath.Dir(destFile), 0o755); err != nil {
		return GenerateResult{}, err
	}
	tmp := destFile + ".tmp"
	if err := os.WriteFile(tmp, zipBytes, 0o644); err != nil {
		return GenerateResult{}, err
	}
	if err := os.Rename(tmp, destFile); err != nil {
		_ = os.Remove(tmp)
		return GenerateResult{}, err
	}
	sum := sha256.Sum256(zipBytes)
	return GenerateResult{
		Path:               destFile,
		Version:            PluginVersion,
		SizeBytes:          int64(len(zipBytes)),
		SHA256:             hex.EncodeToString(sum[:]),
		Files:              files,
		SecurityGuarantees: SecurityGuarantees(),
	}, nil
}

// InstallToLocalPressSite installs the companion bridge plugin into a local SleekLocal Press WordPress site's wp-content/plugins directory.
func InstallToLocalPressSite(pressSlug string) (InstallLocalResult, error) {
	slug := strings.TrimSpace(pressSlug)
	if err := config.ValidateSlug(slug); err != nil {
		return InstallLocalResult{}, err
	}

	disc := wpbridge.DiscoverLocalPressSites()
	if !disc.Installed || disc.PressHome == "" {
		return InstallLocalResult{}, ipc.NewError(
			ipc.CodeRuntimeMissing,
			"SleekLocal Press installation was not detected on this PC.",
			"Download sleeklocal-press2app-bridge.zip and upload it via WordPress Plugins -> Add New -> Upload Plugin.",
			false,
		)
	}

	var matched *wpbridge.LocalPressSite
	for i := range disc.Sites {
		if disc.Sites[i].Slug == slug {
			matched = &disc.Sites[i]
			break
		}
	}
	if matched == nil {
		return InstallLocalResult{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Local SleekLocal Press site %q was not found.", slug),
			"Verify the site exists in SleekLocal Press before installing the Bridge plugin.",
			false,
		)
	}

	sitesRoot := filepath.Clean(filepath.Join(disc.PressHome, "sites"))
	siteRoot := filepath.Clean(filepath.Join(sitesRoot, slug))
	if !isSubPath(sitesRoot, siteRoot) {
		return InstallLocalResult{}, ipc.NewError(ipc.CodeInvalidArgument, "Refused unsafe site installation path.", "", false)
	}

	pluginsDir := filepath.Join(siteRoot, "public", "wp-content", "plugins")
	fi, err := os.Stat(pluginsDir)
	if err != nil || !fi.IsDir() {
		return InstallLocalResult{}, ipc.NewError(
			ipc.CodeRuntimeMissing,
			fmt.Sprintf("WordPress plugins directory not found at %s.", pluginsDir),
			"Ensure the local SleekLocal Press site has WordPress installed first.",
			false,
		)
	}

	targetPluginDir := filepath.Clean(filepath.Join(pluginsDir, PluginSlug))
	if !isSubPath(pluginsDir, targetPluginDir) {
		return InstallLocalResult{}, ipc.NewError(ipc.CodeInvalidArgument, "Refused unsafe plugin target path.", "", false)
	}

	entries, err := collectEmbeddedEntries()
	if err != nil {
		return InstallLocalResult{}, err
	}

	written := make([]string, 0, len(entries))
	for _, e := range entries {
		subRel := strings.TrimPrefix(e.relPath, PluginSlug+"/")
		if subRel == "" || strings.Contains(subRel, "..") {
			continue
		}
		dest := filepath.Clean(filepath.Join(targetPluginDir, filepath.FromSlash(subRel)))
		if !isSubPath(targetPluginDir, dest) {
			return InstallLocalResult{}, ipc.NewError(ipc.CodeInvalidArgument, "Blocked path traversal during plugin extraction.", "", false)
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
			return InstallLocalResult{}, err
		}
		if err := os.WriteFile(dest, e.data, 0o644); err != nil {
			return InstallLocalResult{}, err
		}
		written = append(written, subRel)
	}

	return InstallLocalResult{
		PressSlug:    slug,
		SiteURL:      matched.URL,
		PluginDir:    targetPluginDir,
		Version:      PluginVersion,
		FilesWritten: written,
		ActivateHint: fmt.Sprintf("Installed in %s. Activate 'SleekLocal Press2App Bridge' in wp-admin -> Plugins (or run `wp plugin activate %s`).", targetPluginDir, PluginSlug),
	}, nil
}

func isSubPath(base, target string) bool {
	rel, err := filepath.Rel(filepath.Clean(base), filepath.Clean(target))
	if err != nil {
		return false
	}
	return rel != "." && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}
