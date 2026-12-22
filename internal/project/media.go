package project

import (
	"bytes"
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/jpeg"
	_ "image/png"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	_ "golang.org/x/image/webp"
)

const (
	// MaxProjectMediaFileBytes caps individual uploaded content photos to 4 MiB so Expo exports stay lightweight.
	MaxProjectMediaFileBytes = 4 << 20
	// MaxProjectMediaCount caps total uploaded content photos per app project.
	MaxProjectMediaCount = 40
	// MaxSafeImageDimension and MaxSafeImagePixels guard against image decompression bombs before decode.
	MaxSafeImageDimension = 4096
	MaxSafeImagePixels    = 16_000_000
	// maxMediaPreviewDim caps Studio thumbnail previews so ListProjectMedia stays lightweight and well under the 8 MiB IPC frame cap.
	maxMediaPreviewDim = 480
	// maxMediaListPayloadBytes caps cumulative DataURL bytes returned in a single ListProjectMedia RPC response (well under 8 MiB pipe limit).
	maxMediaListPayloadBytes = 5 << 20
	// LocalAssetPrefix identifies project-local uploaded photos stored under apps/<slug>/assets/media/.
	LocalAssetPrefix = "local-asset:"
)

func validateSafeImageDimensions(raw []byte) (image.Config, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil {
		return image.Config{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Could not read image dimensions: %v", err),
			"Choose an authentic PNG, JPG, or WebP photograph.",
			false,
		)
	}
	if cfg.Width < 1 || cfg.Height < 1 ||
		cfg.Width > MaxSafeImageDimension || cfg.Height > MaxSafeImageDimension ||
		int64(cfg.Width)*int64(cfg.Height) > MaxSafeImagePixels {
		return image.Config{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Image dimensions (%dx%d) exceed the safe maximum (%dx%d / 16 MP).", cfg.Width, cfg.Height, MaxSafeImageDimension, MaxSafeImageDimension),
			"Resize the image to 4096x4096 or smaller before importing.",
			false,
		)
	}
	return cfg, nil
}

func buildMediaPreviewDataURL(raw []byte, mimeType string) string {
	if _, err := validateSafeImageDimensions(raw); err != nil {
		return ""
	}
	// Downscale PNG/JPEG to <=480px JPEG thumbnails for fast, low-RAM Studio previews while keeping full-res originals on disk for Expo export.
	if mimeType == "image/png" || mimeType == "image/jpeg" {
		if img, _, err := image.Decode(bytes.NewReader(raw)); err == nil {
			b := img.Bounds()
			w, h := b.Dx(), b.Dy()
			if w > 0 && h > 0 {
				dstW, dstH := w, h
				if w > maxMediaPreviewDim || h > maxMediaPreviewDim {
					if w >= h {
						dstW = maxMediaPreviewDim
						dstH = max(1, (h*maxMediaPreviewDim)/w)
					} else {
						dstH = maxMediaPreviewDim
						dstW = max(1, (w*maxMediaPreviewDim)/h)
					}
				}
				if dstW != w || dstH != h || len(raw) > 96*1024 {
					resized := resizeNearestOrCatmull(img, dstW, dstH)
					var buf bytes.Buffer
					if err := jpeg.Encode(&buf, resized, &jpeg.Options{Quality: 82}); err == nil && buf.Len() < len(raw) {
						return "data:image/jpeg;base64," + base64.StdEncoding.EncodeToString(buf.Bytes())
					}
				}
			}
		}
	}
	if len(raw) > 512*1024 {
		// Safety guard for oversized non-decodable WebP files so IPC never exceeds 8 MiB frame limit.
		return ""
	}
	return fmt.Sprintf("data:%s;base64,%s", mimeType, base64.StdEncoding.EncodeToString(raw))
}

func resizeNearestOrCatmull(src image.Image, dstW, dstH int) *image.RGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, dstW, dstH))
	for y := 0; y < dstH; y++ {
		sy := sb.Min.Y + (y*sh)/dstH
		for x := 0; x < dstW; x++ {
			sx := sb.Min.X + (x*sw)/dstW
			c := color.NRGBAModel.Convert(src.At(sx, sy)).(color.NRGBA)
			a := uint32(c.A)
			inv := 255 - a
			dst.SetRGBA(x, y, color.RGBA{
				R: uint8((uint32(c.R)*a + 255*inv + 127) / 255),
				G: uint8((uint32(c.G)*a + 255*inv + 127) / 255),
				B: uint8((uint32(c.B)*a + 255*inv + 127) / 255),
				A: 255,
			})
		}
	}
	return dst
}

// ProjectMediaItem represents a user-uploaded content photo stored in <HOME>\apps\<slug>\assets\media\.
type ProjectMediaItem struct {
	Filename  string `json:"filename"`
	AssetRef  string `json:"asset_ref"`
	SizeBytes int64  `json:"size_bytes"`
	DataURL   string `json:"data_url"`
}

func (m *Manager) projectMediaDir(slug string) string {
	return filepath.Join(m.appRoot(slug), "assets", "media")
}

func detectSafeImageMime(raw []byte, ext string) (string, bool) {
	if len(raw) < 12 {
		return "", false
	}
	lowerExt := strings.ToLower(ext)
	// WebP: RIFF....WEBP
	if string(raw[0:4]) == "RIFF" && string(raw[8:12]) == "WEBP" {
		if lowerExt == ".webp" {
			return "image/webp", true
		}
		return "", false
	}
	detected := http.DetectContentType(raw[:minInt(512, len(raw))])
	switch detected {
	case "image/png":
		if lowerExt == ".png" {
			return "image/png", true
		}
	case "image/jpeg":
		if lowerExt == ".jpg" || lowerExt == ".jpeg" {
			return "image/jpeg", true
		}
	}
	return "", false
}

func sanitizeMediaFilename(origName string) (string, string, error) {
	base := filepath.Base(strings.TrimSpace(origName))
	if base == "" || base == "." || base == ".." {
		return "", "", ipc.NewError(ipc.CodeInvalidArgument, "Invalid image filename.", "Choose a PNG, JPG, or WebP file.", false)
	}
	ext := strings.ToLower(filepath.Ext(base))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp":
	default:
		return "", "", ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported image format %q.", ext), "Upload a PNG, JPG, or WebP image.", false)
	}
	stem := strings.TrimSuffix(base, filepath.Ext(base))
	var b strings.Builder
	prevDash := false
	for _, r := range strings.ToLower(stem) {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
			prevDash = false
		} else if unicode.IsSpace(r) || r == '-' || r == '_' || r == '.' {
			if b.Len() > 0 && !prevDash {
				b.WriteByte('-')
				prevDash = true
			}
		}
	}
	cleanStem := strings.Trim(b.String(), "-")
	if cleanStem == "" {
		cleanStem = "photo"
	}
	if len(cleanStem) > 40 {
		cleanStem = strings.Trim(cleanStem[:40], "-")
		if cleanStem == "" {
			cleanStem = "photo"
		}
	}
	return cleanStem, ext, nil
}

func shortMediaNonce() string {
	var buf [3]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return "01a2b3"
	}
	return hex.EncodeToString(buf[:])
}

func validateStoredMediaFilename(name string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" || strings.ContainsAny(trimmed, `/\:*?"<>|`) || strings.Contains(trimmed, "..") {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Invalid media filename.", "", false)
	}
	base := filepath.Base(trimmed)
	if base != trimmed {
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Invalid media filename.", "", false)
	}
	ext := strings.ToLower(filepath.Ext(base))
	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp":
		return base, nil
	default:
		return "", ipc.NewError(ipc.CodeInvalidArgument, "Unsupported media file extension.", "", false)
	}
}

// ImportProjectMedia validates and copies a user-selected local image into <HOME>\apps\<slug>\assets\media\.
func (m *Manager) ImportProjectMedia(slug, sourcePath string, fromAgent ...bool) (ProjectMediaItem, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return ProjectMediaItem{}, err
	}
	isAgent := len(fromAgent) > 0 && fromAgent[0]
	unlock := m.lockSlug(slug)
	defer unlock()

	if isAgent {
		if err := m.checkAgentAppLockUnlocked(slug, "modified (media imported)"); err != nil {
			return ProjectMediaItem{}, err
		}
	}
	if _, err := m.loadUnlocked(slug); err != nil {
		return ProjectMediaItem{}, err
	}
	cleanPath := strings.TrimSpace(sourcePath)
	if cleanPath == "" {
		return ProjectMediaItem{}, ipc.NewError(ipc.CodeInvalidArgument, "Image file path cannot be empty.", "Select a PNG, JPG, or WebP file.", false)
	}
	fi, err := os.Stat(cleanPath)
	if err != nil {
		return ProjectMediaItem{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Could not open image file: %v", err), "Choose a readable PNG, JPG, or WebP file.", false)
	}
	if fi.IsDir() {
		return ProjectMediaItem{}, ipc.NewError(ipc.CodeInvalidArgument, "Selected path is a folder, not an image file.", "Choose a PNG, JPG, or WebP file.", false)
	}
	if fi.Size() <= 0 || fi.Size() > MaxProjectMediaFileBytes {
		return ProjectMediaItem{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Image file must be under 4 MB (got %.1f MB).", float64(fi.Size())/(1024*1024)),
			"Resize or compress the image below 4 MB before uploading.",
			false,
		)
	}

	stem, ext, err := sanitizeMediaFilename(cleanPath)
	if err != nil {
		return ProjectMediaItem{}, err
	}

	raw, err := os.ReadFile(cleanPath)
	if err != nil {
		return ProjectMediaItem{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Could not read image file: %v", err), "", false)
	}
	mimeType, ok := detectSafeImageMime(raw, ext)
	if !ok {
		return ProjectMediaItem{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			"File contents do not match a valid PNG, JPEG, or WebP image.",
			"Choose an authentic PNG, JPG, or WebP photograph.",
			false,
		)
	}
	if _, err := validateSafeImageDimensions(raw); err != nil {
		return ProjectMediaItem{}, err
	}

	mediaDir := m.projectMediaDir(slug)
	if err := os.MkdirAll(mediaDir, 0o700); err != nil {
		return ProjectMediaItem{}, err
	}

	existingEntries, _ := os.ReadDir(mediaDir)
	validCount := 0
	for _, ent := range existingEntries {
		if !ent.IsDir() {
			if _, vErr := validateStoredMediaFilename(ent.Name()); vErr == nil {
				validCount++
			}
		}
	}
	if validCount >= MaxProjectMediaCount {
		return ProjectMediaItem{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Project media library is full (%d images max).", MaxProjectMediaCount),
			"Remove unused uploaded images before adding more.",
			false,
		)
	}

	destName := stem + ext
	destPath := filepath.Join(mediaDir, destName)
	if _, stErr := os.Stat(destPath); stErr == nil {
		destName = fmt.Sprintf("%s-%s%s", stem, shortMediaNonce(), ext)
		destPath = filepath.Join(mediaDir, destName)
	}

	tmpPath := destPath + ".tmp." + shortMediaNonce()
	if err := os.WriteFile(tmpPath, raw, 0o600); err != nil {
		return ProjectMediaItem{}, err
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return ProjectMediaItem{}, err
	}

	return ProjectMediaItem{
		Filename:  destName,
		AssetRef:  LocalAssetPrefix + destName,
		SizeBytes: int64(len(raw)),
		DataURL:   buildMediaPreviewDataURL(raw, mimeType),
	}, nil
}

// ListProjectMedia returns all uploaded content images for a project with inline data URLs for Studio preview.
func (m *Manager) ListProjectMedia(slug string) ([]ProjectMediaItem, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return nil, err
	}
	mediaDir := m.projectMediaDir(slug)
	entries, err := os.ReadDir(mediaDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []ProjectMediaItem{}, nil
		}
		return nil, err
	}

	type timedItem struct {
		item    ProjectMediaItem
		modTime int64
	}
	collected := make([]timedItem, 0, len(entries))
	totalDataURLBytes := 0
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		safeName, vErr := validateStoredMediaFilename(ent.Name())
		if vErr != nil {
			continue
		}
		full := filepath.Join(mediaDir, safeName)
		fi, stErr := os.Lstat(full)
		if stErr != nil || fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() || fi.Size() <= 0 || fi.Size() > MaxProjectMediaFileBytes {
			continue
		}
		raw, rErr := os.ReadFile(full)
		if rErr != nil {
			continue
		}
		mimeType, ok := detectSafeImageMime(raw, filepath.Ext(safeName))
		if !ok {
			continue
		}
		previewURL := buildMediaPreviewDataURL(raw, mimeType)
		if totalDataURLBytes+len(previewURL) > maxMediaListPayloadBytes {
			previewURL = ""
		} else {
			totalDataURLBytes += len(previewURL)
		}
		collected = append(collected, timedItem{
			item: ProjectMediaItem{
				Filename:  safeName,
				AssetRef:  LocalAssetPrefix + safeName,
				SizeBytes: fi.Size(),
				DataURL:   previewURL,
			},
			modTime: fi.ModTime().UnixNano(),
		})
	}

	sort.Slice(collected, func(i, j int) bool {
		if collected[i].modTime != collected[j].modTime {
			return collected[i].modTime > collected[j].modTime
		}
		return collected[i].item.Filename < collected[j].item.Filename
	})

	out := make([]ProjectMediaItem, len(collected))
	for i, c := range collected {
		out[i] = c.item
	}
	return out, nil
}

// DeleteProjectMedia removes a single uploaded content image from <HOME>\apps\<slug>\assets\media\.
func (m *Manager) DeleteProjectMedia(slug, filename string, fromAgent ...bool) error {
	if err := config.ValidateSlug(slug); err != nil {
		return err
	}
	safeName, err := validateStoredMediaFilename(filename)
	if err != nil {
		return err
	}
	isAgent := len(fromAgent) > 0 && fromAgent[0]
	unlock := m.lockSlug(slug)
	defer unlock()

	if isAgent {
		if err := m.checkAgentAppLockUnlocked(slug, "modified (media deleted)"); err != nil {
			return err
		}
	}
	full := filepath.Join(m.projectMediaDir(slug), safeName)
	if err := os.Remove(full); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// listProjectMediaFilenames returns sorted valid uploaded media filenames for deterministic Expo bundling.
func (m *Manager) listProjectMediaFilenames(slug string) []string {
	mediaDir := m.projectMediaDir(slug)
	entries, err := os.ReadDir(mediaDir)
	if err != nil {
		return nil
	}
	names := make([]string, 0, len(entries))
	for _, ent := range entries {
		if ent.IsDir() {
			continue
		}
		safeName, vErr := validateStoredMediaFilename(ent.Name())
		if vErr != nil {
			continue
		}
		fi, stErr := os.Lstat(filepath.Join(mediaDir, safeName))
		if stErr != nil || fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
			continue
		}
		names = append(names, safeName)
	}
	sort.Strings(names)
	return names
}
