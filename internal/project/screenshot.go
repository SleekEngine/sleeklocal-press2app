package project

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"io/fs"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
	_ "golang.org/x/image/webp"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/wpbridge"
)

//go:embed assets/fonts/Inter-Regular.ttf
var interRegularTTF []byte

//go:embed assets/fonts/Inter-Bold.ttf
var interBoldTTF []byte

var (
	ttfOnce        sync.Once
	interRegularFT *opentype.Font
	interBoldFT    *opentype.Font

	photoCacheMu sync.Mutex
	photoCache   = map[string]image.Image{}
)

func loadEmbeddedFonts() (*opentype.Font, *opentype.Font) {
	ttfOnce.Do(func() {
		if f, err := opentype.Parse(interRegularTTF); err == nil {
			interRegularFT = f
		}
		if f, err := opentype.Parse(interBoldTTF); err == nil {
			interBoldFT = f
		}
	})
	return interRegularFT, interBoldFT
}

func loadStudioPhoto(key string) image.Image {
	fileMap := map[string]string{
		"hero-desk":          "assets/studio/studio-hero-desk.jpg",
		"herodesk":           "assets/studio/studio-hero-desk.jpg",
		"modern-shop":        "assets/studio/studio-hero-desk.jpg",
		"keyboard":           "assets/studio/studio-keyboard.jpg",
		"headphones":         "assets/studio/studio-headphones.jpg",
		"podcast-audio":      "assets/studio/studio-headphones.jpg",
		"pourover":           "assets/studio/studio-pourover.jpg",
		"restaurant-cafe":    "assets/studio/studio-pourover.jpg",
		"sling":              "assets/studio/studio-sling.jpg",
		"fashion":            "assets/studio/studio-fashion.jpg",
		"boutique-fashion":   "assets/studio/studio-fashion.jpg",
		"grocery":            "assets/studio/studio-grocery.jpg",
		"grocery-quick-add":  "assets/studio/studio-grocery.jpg",
		"editorial":          "assets/studio/studio-editorial.jpg",
		"news-magazine":      "assets/studio/studio-editorial.jpg",
		"business-services":  "assets/studio/studio-editorial.jpg",
		"courses-lms":        "assets/studio/studio-editorial.jpg",
		"directory-listings": "assets/studio/studio-hero-desk.jpg",
	}
	norm := strings.ToLower(strings.TrimSpace(key))
	relPath, ok := fileMap[norm]
	if !ok {
		relPath = "assets/studio/studio-hero-desk.jpg"
	}

	photoCacheMu.Lock()
	defer photoCacheMu.Unlock()
	if cached, hit := photoCache[relPath]; hit {
		return cached
	}
	raw, err := fs.ReadFile(studioPhotoFS, relPath)
	if err != nil {
		return nil
	}
	decoded, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil
	}
	photoCache[relPath] = decoded
	return decoded
}

// ScreenshotResult reports metadata about a rendered PNG screenshot (used by MCP app_screenshot & Studio export).
type ScreenshotResult struct {
	Slug      string `json:"slug"`
	ScreenID  string `json:"screen_id"`
	Theme     string `json:"theme"`
	Format    string `json:"format,omitempty"`
	Path      string `json:"path"`
	Width     int    `json:"width"`
	Height    int    `json:"height"`
	SizeBytes int64  `json:"size_bytes"`
}

// StoreScreenshotPackResult reports a multi-screen Store Screenshot export inside <HOME>\exports\<slug>\store-screenshots\.
type StoreScreenshotPackResult struct {
	Slug           string             `json:"slug"`
	OutputDir      string             `json:"output_dir"`
	UsedSampleData bool               `json:"used_sample_data"`
	Files          []ScreenshotResult `json:"files"`
}

type screenshotRenderCatalog struct {
	Live       bool
	SiteName   string
	Products   []wpbridge.ProductItem
	Posts      []wpbridge.PostItem
	Categories []wpbridge.CategoryItem
	Thumbs     map[string]image.Image
}

func (m *Manager) previewCachePath(slug string) string {
	return filepath.Join(m.appsDir, slug, "preview-cache.json")
}

// SavePreviewCache persists a live WordPress/WooCommerce preview snapshot for store screenshot rendering.
func (m *Manager) SavePreviewCache(slug string, data wpbridge.PreviewData) error {
	if !data.Live || strings.TrimSpace(slug) == "" {
		return nil
	}
	dir := filepath.Join(m.appsDir, slug)
	if _, err := os.Stat(dir); err != nil {
		return nil
	}
	return writeJSONAtomic(m.previewCachePath(slug), data)
}

// SavePreviewCacheForURL caches live preview data for every app connected to the matching site URL.
func (m *Manager) SavePreviewCacheForURL(siteURL string, data wpbridge.PreviewData) {
	if !data.Live {
		return
	}
	normTarget, err := wpbridge.NormalizeSiteURL(siteURL)
	if err != nil || normTarget == "" {
		return
	}
	entries, err := os.ReadDir(m.appsDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		proj, loadErr := m.Load(entry.Name())
		if loadErr != nil || proj.Source.Mode == "sample" || strings.TrimSpace(proj.Source.WPURL) == "" {
			continue
		}
		projNorm, normErr := wpbridge.NormalizeSiteURL(proj.Source.WPURL)
		if normErr == nil && strings.EqualFold(projNorm, normTarget) {
			_ = m.SavePreviewCache(proj.Slug, data)
		}
	}
}

// LoadPreviewCache reads the cached live catalog snapshot for an app, if present.
func (m *Manager) LoadPreviewCache(slug string) (wpbridge.PreviewData, bool) {
	raw, err := os.ReadFile(m.previewCachePath(slug))
	if err != nil {
		return wpbridge.PreviewData{}, false
	}
	var data wpbridge.PreviewData
	if err := json.Unmarshal(raw, &data); err != nil || !data.Live {
		return wpbridge.PreviewData{}, false
	}
	return data, true
}

func (m *Manager) resolveRenderCatalog(proj AppProject) screenshotRenderCatalog {
	out := screenshotRenderCatalog{Thumbs: map[string]image.Image{}}
	if proj.Source.Mode == "sample" || strings.TrimSpace(proj.Source.WPURL) == "" {
		return out
	}

	var data wpbridge.PreviewData
	cached, ok := m.LoadPreviewCache(proj.Slug)
	if ok && cached.Live && (len(cached.Products) > 0 || len(cached.Posts) > 0 || len(cached.Categories) > 0) {
		data = cached
	} else {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		fetched, err := wpbridge.FetchPreviewData(ctx, proj.Source.WPURL)
		cancel()
		if err == nil && fetched.Live {
			data = fetched
			_ = m.SavePreviewCache(proj.Slug, fetched)
		}
	}

	if !data.Live {
		return out
	}
	out.Live = true
	out.SiteName = data.SiteName
	if len(data.Products) > 6 {
		out.Products = data.Products[:6]
	} else {
		out.Products = data.Products
	}
	if len(data.Posts) > 4 {
		out.Posts = data.Posts[:4]
	} else {
		out.Posts = data.Posts
	}
	if len(data.Categories) > 6 {
		out.Categories = data.Categories[:6]
	} else {
		out.Categories = data.Categories
	}

	// Fetch up to 6 remote product/post thumbnails with a tight timeout.
	client := &http.Client{Timeout: 3 * time.Second}
	fetchThumb := func(rawURL string) {
		u := strings.TrimSpace(rawURL)
		if u == "" || len(out.Thumbs) >= 6 {
			return
		}
		if _, exists := out.Thumbs[u]; exists {
			return
		}
		req, err := http.NewRequest(http.MethodGet, u, nil)
		if err != nil {
			return
		}
		req.Header.Set("User-Agent", "SleekLocal-Press2App/1.0")
		resp, err := client.Do(req)
		if err != nil {
			return
		}
		defer resp.Body.Close()
		if resp.StatusCode < 200 || resp.StatusCode >= 300 {
			return
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 5<<20))
		if err != nil || len(body) == 0 {
			return
		}
		decoded, _, err := image.Decode(bytes.NewReader(body))
		if err == nil && decoded != nil {
			out.Thumbs[u] = decoded
		}
	}
	for _, p := range out.Products {
		fetchThumb(p.Image)
	}
	for _, post := range out.Posts {
		fetchThumb(post.Image)
	}
	return out
}

func (c screenshotRenderCatalog) hasLiveItems() bool {
	return c.Live && (len(c.Products) > 0 || len(c.Posts) > 0)
}

func (c screenshotRenderCatalog) thumbOrStudio(url, fallbackKey string) image.Image {
	if url != "" {
		if img, ok := c.Thumbs[strings.TrimSpace(url)]; ok && img != nil {
			return img
		}
	}
	return loadStudioPhoto(fallbackKey)
}

// CaptureScreenScreenshot renders a crisp, borderless mobile preview PNG of a screen into outDir
// (e.g. <HOME>\tmp\screenshots\<slug>-<screen>.png for MCP visual verification).
func (m *Manager) CaptureScreenScreenshot(slug, screenID, theme, outDir string, width, height int) (ScreenshotResult, error) {
	proj, err := m.Load(slug)
	if err != nil {
		return ScreenshotResult{}, err
	}
	if len(proj.Screens) == 0 {
		return ScreenshotResult{}, ipc.NewError(ipc.CodeScreenNotFound, "Project has no screens.", "", false)
	}
	scr := proj.Screens[0]
	if strings.TrimSpace(screenID) != "" {
		found := false
		for _, s := range proj.Screens {
			if s.ID == screenID {
				scr = s
				found = true
				break
			}
		}
		if !found {
			return ScreenshotResult{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", screenID), "", false)
		}
	}
	normTheme := strings.ToLower(strings.TrimSpace(theme))
	if normTheme != "dark" && normTheme != "light" {
		if strings.EqualFold(proj.Theme.Mode, "dark") {
			normTheme = "dark"
		} else {
			normTheme = "light"
		}
	}
	if width <= 0 {
		width = 430
	}
	if height <= 0 {
		height = 932
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return ScreenshotResult{}, err
	}

	customIcon := m.loadSourceIcon(proj.Slug)
	catalog := m.resolveRenderCatalog(proj)
	img := renderScreenViewport(proj, scr, customIcon, catalog, "ios", normTheme == "dark", width, height)
	outPath := filepath.Join(outDir, fmt.Sprintf("%s-%s.png", proj.Slug, scr.ID))
	if err := encodeOpaquePNG(outPath, img); err != nil {
		return ScreenshotResult{}, err
	}
	fi, err := os.Stat(outPath)
	if err != nil {
		return ScreenshotResult{}, err
	}
	return ScreenshotResult{
		Slug:      proj.Slug,
		ScreenID:  scr.ID,
		Theme:     normTheme,
		Format:    "preview",
		Path:      outPath,
		Width:     width,
		Height:    height,
		SizeBytes: fi.Size(),
	}, nil
}

// ExportStoreScreenshotPack renders all 3 official 2026 opaque 24-bit RGB store preview mockup formats
// into <HOME>\exports\<slug>\store-screenshots\:
//  1. Apple App Store Primary 6.9" (1320x2868 px) styled mockup for each tab screen
//  2. Google Play Phone 9:16 (1080x1920 px) styled mockup for each tab screen
//  3. Google Play Feature Graphic (1024x500 px) branded promo banner with live phone preview
func (m *Manager) ExportStoreScreenshotPack(slug, theme string) (StoreScreenshotPackResult, error) {
	proj, err := m.Load(slug)
	if err != nil {
		return StoreScreenshotPackResult{}, err
	}
	outDir := filepath.Join(m.exportsDir, proj.Slug, "store-screenshots")
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return StoreScreenshotPackResult{}, err
	}

	normTheme := strings.ToLower(strings.TrimSpace(theme))
	if normTheme != "dark" && normTheme != "light" {
		if strings.EqualFold(proj.Theme.Mode, "dark") {
			normTheme = "dark"
		} else {
			normTheme = "light"
		}
	}
	isDark := normTheme == "dark"

	customIcon := m.loadSourceIcon(proj.Slug)
	catalog := m.resolveRenderCatalog(proj)
	files := make([]ScreenshotResult, 0, len(proj.Screens)*2+1)

	saveAsset := func(fname, screenID, format string, img *image.RGBA) error {
		outPath := filepath.Join(outDir, fname)
		if err := encodeOpaquePNG(outPath, img); err != nil {
			return err
		}
		fi, _ := os.Stat(outPath)
		var sz int64
		if fi != nil {
			sz = fi.Size()
		}
		files = append(files, ScreenshotResult{
			Slug:      proj.Slug,
			ScreenID:  screenID,
			Theme:     normTheme,
			Format:    format,
			Path:      outPath,
			Width:     img.Bounds().Dx(),
			Height:    img.Bounds().Dy(),
			SizeBytes: sz,
		})
		return nil
	}

	idx := 0
	for _, scr := range proj.Screens {
		if scr.Kind == "detail" && len(proj.Screens) > 3 {
			continue
		}
		idx++

		// 1. Apple App Store Primary 6.9" (1320 x 2868, opaque 24-bit RGB, iPhone frame)
		appleImg := renderStoreFramedMockup(proj, scr, customIcon, catalog, "ios", isDark, 1320, 2868)
		if err := saveAsset(fmt.Sprintf("apple-69-%02d-%s-%s.png", idx, proj.Slug, scr.ID), scr.ID, "apple_6_9", appleImg); err != nil {
			return StoreScreenshotPackResult{}, err
		}

		// 2. Google Play Phone 9:16 (1080 x 1920, opaque 24-bit RGB, Android punch-hole frame)
		playImg := renderStoreFramedMockup(proj, scr, customIcon, catalog, "android", isDark, 1080, 1920)
		if err := saveAsset(fmt.Sprintf("google-play-phone-%02d-%s-%s.png", idx, proj.Slug, scr.ID), scr.ID, "google_play_phone", playImg); err != nil {
			return StoreScreenshotPackResult{}, err
		}
	}

	// 3. Google Play Feature Graphic (1024 x 500, opaque 24-bit RGB, Android framing & copy)
	featureImg := renderFeatureGraphicCanvas(proj, customIcon, catalog, isDark, 1024, 500)
	if err := saveAsset(fmt.Sprintf("google-play-feature-graphic-%s.png", proj.Slug), "feature_graphic", "google_play_feature", featureImg); err != nil {
		return StoreScreenshotPackResult{}, err
	}

	return StoreScreenshotPackResult{
		Slug:           proj.Slug,
		OutputDir:      outDir,
		UsedSampleData: !catalog.hasLiveItems(),
		Files:          files,
	}, nil
}

func storeMarketingCopy(proj AppProject, scr Screen, platform string) (badge, headline, subtitle string) {
	appName := nonEmpty(proj.Name, "Your Store")
	badge = strings.ToUpper(appName)
	switch strings.ToLower(scr.ID) {
	case "home":
		if proj.StarterKit == "news-magazine" || proj.StarterKit == "podcast-audio" {
			headline = "Read " + appName + " natively"
			subtitle = "Crisp stories, instant browsing, and offline reading."
		} else if proj.StarterKit == "business-services" || proj.StarterKit == "directory-listings" {
			headline = "Connect with " + appName
			subtitle = "Fast native experience synced live with your site."
		} else {
			headline = "Shop " + appName + " natively"
			subtitle = "Curated collections, instant browsing, and offline speed."
		}
	case "shop", "catalog", "menu":
		headline = "Browse & filter effortlessly"
		subtitle = "Live catalog sync with crisp imagery and quick add."
	case "cart":
		headline = "Fast, secure checkout"
		subtitle = "Coupons, shipping rates, and native payment gateways."
	case "search":
		headline = "Find anything in seconds"
		subtitle = "Instant discovery with smart filters."
	case "profile":
		headline = "Orders, wishlist & account"
		subtitle = "Track orders, saved items, and addresses in one tap."
	case "feed", "news", "blog":
		headline = "Distraction-free reading"
		subtitle = "Native articles synced from WordPress, ready offline."
	default:
		headline = nonEmpty(scr.Title, appName)
		if platform == "android" {
			subtitle = "Built natively for Android."
		} else {
			subtitle = "Built natively for iPhone."
		}
	}
	return badge, headline, subtitle
}

// renderStoreFramedMockup draws a crisp App Store / Play Store marketing graphic with gradient backdrop,
// antialiased Inter TrueType headline, platform-appropriate phone bezel, and styled live screen preview.
func renderStoreFramedMockup(proj AppProject, scr Screen, customIcon image.Image, catalog screenshotRenderCatalog, platform string, dark bool, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scale := float64(w) / 1320.0
	sx := func(v int) int { return int(math.Round(float64(v) * scale)) }

	accentHex := proj.Theme.PrimaryHex
	if dark && proj.Theme.DarkHex != "" {
		accentHex = proj.Theme.DarkHex
	}
	accent := parseHexColor(accentHex, color.RGBA{R: 2, G: 132, B: 199, A: 255})

	// Smooth studio-lit backdrop gradient + soft radial highlight behind the phone frame
	bgTop := color.RGBA{R: 11, G: 15, B: 26, A: 255}
	bgBot := blendRGBA(color.RGBA{R: 15, G: 23, B: 42, A: 255}, accent, 0.36)
	headlineCol := color.RGBA{R: 248, G: 250, B: 252, A: 255}
	subCol := color.RGBA{R: 203, G: 213, B: 225, A: 255}
	pillBg := blendRGBA(bgTop, accent, 0.28)
	pillFg := color.RGBA{R: 224, G: 242, B: 254, A: 255}
	if !dark {
		bgTop = color.RGBA{R: 244, G: 248, B: 253, A: 255}
		bgBot = blendRGBA(color.RGBA{R: 228, G: 238, B: 249, A: 255}, accent, 0.22)
		headlineCol = color.RGBA{R: 15, G: 23, B: 42, A: 255}
		subCol = color.RGBA{R: 71, G: 85, B: 105, A: 255}
		pillBg = blendRGBA(color.RGBA{R: 255, G: 255, B: 255, A: 255}, accent, 0.14)
		pillFg = accent
	}

	cxGlow := float64(w) * 0.5
	cyGlow := float64(h) * 0.42
	radGlow := float64(w) * 0.72
	for y := 0; y < h; y++ {
		fy := float64(y) / float64(maxInt(1, h-1))
		for x := 0; x < w; x++ {
			fx := float64(x) / float64(maxInt(1, w-1))
			base := blendRGBA(bgTop, bgBot, fy*0.78+fx*0.22)
			dx := float64(x) - cxGlow
			dy := float64(y) - cyGlow
			dist := math.Sqrt(dx*dx + dy*dy)
			if dist < radGlow {
				g := (1.0 - dist/radGlow)
				base = blendRGBA(base, accent, g*g*0.16)
			}
			img.SetRGBA(x, y, base)
		}
	}

	// Top marketing headline stack
	badge, headline, subtitle := storeMarketingCopy(proj, scr, platform)
	topY := int(float64(h) * 0.048)
	badgeFontSz := math.Max(18, 26*scale)
	badgeW := measureTTFWidth(badge, badgeFontSz, true) + sx(52)
	badgeH := sx(54)
	drawRoundedRect(img, (w-badgeW)/2, topY, badgeW, badgeH, badgeH/2, pillBg)
	drawTTFTextCentered(img, w/2, topY+sx(36), badge, badgeFontSz, true, pillFg, w-sx(120))

	headY := topY + badgeH + sx(84)
	headFontSz := math.Max(46, 78*scale)
	nextY := drawTTFWrappedCentered(img, w/2, headY, headline, headFontSz, true, headlineCol, w-sx(140), 2)

	subFontSz := math.Max(24, 36*scale)
	subEndY := drawTTFWrappedCentered(img, w/2, nextY+sx(18), subtitle, subFontSz, false, subCol, w-sx(180), 2)

	// Hardware phone bezel geometry (crisper corners for Android, rounded titanium for iPhone)
	frameMarginTop := maxInt(subEndY+sx(48), int(float64(h)*0.245))
	phoneW := int(float64(w) * 0.78)
	bezel := sx(22)
	phoneH := h - frameMarginTop - sx(48)
	maxPhoneH := int(float64(phoneW) * 2.12)
	if phoneH > maxPhoneH {
		phoneH = maxPhoneH
	}
	phoneX := (w - phoneW) / 2
	phoneY := frameMarginTop
	outerR := sx(86)
	innerR := sx(68)
	if platform == "android" {
		outerR = sx(60)
		innerR = sx(44)
		bezel = sx(18)
	}

	// Soft drop shadow beneath hardware phone
	shadowCol := color.RGBA{R: 4, G: 8, B: 18, A: 255}
	drawRoundedRect(img, phoneX+sx(8), phoneY+sx(18), phoneW, phoneH, outerR, blendRGBA(bgBot, shadowCol, 0.36))

	// Outer frame + inner dark bezel
	frameCol := color.RGBA{R: 52, G: 58, B: 72, A: 255}
	if !dark {
		frameCol = color.RGBA{R: 30, G: 36, B: 48, A: 255}
	}
	drawRoundedRect(img, phoneX, phoneY, phoneW, phoneH, outerR, frameCol)
	drawRoundedRect(img, phoneX+sx(4), phoneY+sx(4), phoneW-sx(8), phoneH-sx(8), outerR-sx(3), color.RGBA{R: 15, G: 18, B: 26, A: 255})

	// Render live screen viewport and composite inside rounded inner phone clip
	vpW := phoneW - bezel*2
	vpH := phoneH - bezel*2
	vpImg := renderScreenViewport(proj, scr, customIcon, catalog, platform, dark, vpW, vpH)
	compositeRounded(img, vpImg, phoneX+bezel, phoneY+bezel, innerR)

	return img
}

// renderFeatureGraphicCanvas draws a crisp 1024x500 Google Play Feature Graphic brand card with
// Inter TrueType typography, the app's icon, and a peeking Android phone preview.
func renderFeatureGraphicCanvas(proj AppProject, customIcon image.Image, catalog screenshotRenderCatalog, dark bool, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))

	accentHex := proj.Theme.PrimaryHex
	if dark && proj.Theme.DarkHex != "" {
		accentHex = proj.Theme.DarkHex
	}
	accent := parseHexColor(accentHex, color.RGBA{R: 2, G: 132, B: 199, A: 255})
	splashBG := parseHexColor(nonEmpty(proj.Publish.SplashBG, "#090E17"), color.RGBA{R: 9, G: 14, B: 23, A: 255})

	baseA := color.RGBA{R: 10, G: 14, B: 24, A: 255}
	baseB := blendRGBA(baseA, accent, 0.42)
	titleCol := color.RGBA{R: 248, G: 250, B: 252, A: 255}
	subCol := color.RGBA{R: 203, G: 213, B: 225, A: 255}
	pillBg := blendRGBA(baseA, color.RGBA{R: 255, G: 255, B: 255, A: 255}, 0.14)
	if !dark {
		baseA = color.RGBA{R: 244, G: 248, B: 253, A: 255}
		baseB = blendRGBA(baseA, accent, 0.24)
		titleCol = color.RGBA{R: 15, G: 23, B: 42, A: 255}
		subCol = color.RGBA{R: 71, G: 85, B: 105, A: 255}
		pillBg = blendRGBA(color.RGBA{R: 255, G: 255, B: 255, A: 255}, accent, 0.14)
	}

	for y := 0; y < h; y++ {
		fy := float64(y) / float64(maxInt(1, h-1))
		for x := 0; x < w; x++ {
			fx := float64(x) / float64(maxInt(1, w-1))
			img.SetRGBA(x, y, blendRGBA(baseA, baseB, fx*0.72+fy*0.28))
		}
	}

	// Left brand column: App Icon + Title + Tagline + Android-safe Pills
	leftX := 56
	iconSize := 104
	var iconImg image.Image
	if customIcon != nil {
		iconImg = customIcon
	} else {
		iconImg = generateDefaultBrandedIcon(256, splashBG, accent)
	}
	resizedIcon := resizeCatmullRom(centerCropSquare(iconImg), iconSize, iconSize)
	drawRoundedRect(img, leftX-4, 62-4, iconSize+8, iconSize+8, 26, blendRGBA(baseA, accent, 0.35))
	compositeRounded(img, resizedIcon, leftX, 62, 24)

	appTitle := nonEmpty(proj.Name, "My Store App")
	drawTTFText(img, leftX, 232, appTitle, 48, true, titleCol, 530)

	tagline := "Fast native shopping & reading experience"
	if proj.Source.SiteName != "" && !strings.EqualFold(proj.Source.SiteName, proj.Name) {
		tagline = proj.Source.SiteName + " — Official Mobile App"
	} else if proj.StarterKit != "" {
		tagline = "Official Android App · " + humanizeKitLabel(proj.StarterKit)
	}
	drawTTFText(img, leftX, 276, tagline, 21, false, subCol, 530)

	// Two crisp feature pills (Play Store compliant: no rival platform names)
	pillY := 326
	p1Text := "Native Android"
	p1W := measureTTFWidth(p1Text, 17, true) + 38
	drawRoundedRect(img, leftX, pillY, p1W, 42, 21, accent)
	drawTTFText(img, leftX+19, pillY+27, p1Text, 17, true, color.RGBA{R: 255, G: 255, B: 255, A: 255}, p1W-20)

	p2Text := "Offline Ready"
	p2X := leftX + p1W + 14
	p2W := measureTTFWidth(p2Text, 17, true) + 38
	drawRoundedRect(img, p2X, pillY, p2W, 42, 21, pillBg)
	p2Fg := accent
	if dark {
		p2Fg = color.RGBA{R: 241, G: 245, B: 249, A: 255}
	}
	drawTTFText(img, p2X+19, pillY+27, p2Text, 17, true, p2Fg, p2W-20)

	// Right peeking Android phone showing Screen 0 rendered with real catalog + TrueType text
	if len(proj.Screens) > 0 {
		phoneX := 644
		phoneY := 36
		phoneW := 324
		phoneH := 520
		bezel := 9
		drawRoundedRect(img, phoneX, phoneY, phoneW, phoneH, 30, color.RGBA{R: 46, G: 52, B: 66, A: 255})
		drawRoundedRect(img, phoneX+2, phoneY+2, phoneW-4, phoneH-4, 28, color.RGBA{R: 15, G: 18, B: 26, A: 255})
		vp := renderScreenViewport(proj, proj.Screens[0], customIcon, catalog, "android", dark, phoneW-bezel*2, phoneH-bezel*2)
		compositeRounded(img, vp, phoneX+bezel, phoneY+bezel, 22)
	}

	return img
}

func humanizeKitLabel(kit string) string {
	parts := strings.Split(strings.TrimSpace(kit), "-")
	for i, p := range parts {
		if len(p) > 0 {
			parts[i] = strings.ToUpper(p[:1]) + p[1:]
		}
	}
	return strings.Join(parts, " ")
}

// renderScreenViewport renders the crisp native mobile screen UI (status bar, header, styled blocks with real
// photography & antialiased TrueType typography, and bottom navigation bar) at any target resolution.
func renderScreenViewport(proj AppProject, scr Screen, customIcon image.Image, catalog screenshotRenderCatalog, platform string, dark bool, w, h int) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	scale := float64(w) / 430.0
	sx := func(v int) int { return int(math.Round(float64(v) * scale)) }
	fsz := func(v float64) float64 { return math.Max(9.0, v*scale) }

	bg := color.RGBA{R: 246, G: 248, B: 252, A: 255}
	card := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	subtle := color.RGBA{R: 238, G: 242, B: 248, A: 255}
	border := color.RGBA{R: 226, G: 232, B: 240, A: 255}
	textCol := color.RGBA{R: 15, G: 23, B: 42, A: 255}
	mutedCol := color.RGBA{R: 100, G: 116, B: 139, A: 255}
	if dark {
		bg = color.RGBA{R: 10, G: 12, B: 18, A: 255}
		card = color.RGBA{R: 22, G: 25, B: 34, A: 255}
		subtle = color.RGBA{R: 31, G: 36, B: 49, A: 255}
		border = color.RGBA{R: 44, G: 50, B: 66, A: 255}
		textCol = color.RGBA{R: 241, G: 245, B: 249, A: 255}
		mutedCol = color.RGBA{R: 148, G: 163, B: 184, A: 255}
	}

	accentHex := proj.Theme.PrimaryHex
	if dark && proj.Theme.DarkHex != "" {
		accentHex = proj.Theme.DarkHex
	}
	accent := parseHexColor(accentHex, color.RGBA{R: 2, G: 132, B: 199, A: 255})
	softAccent := blendRGBA(card, accent, 0.14)
	white := color.RGBA{R: 255, G: 255, B: 255, A: 255}
	splashBG := parseHexColor(nonEmpty(proj.Publish.SplashBG, "#090E17"), color.RGBA{R: 9, G: 14, B: 23, A: 255})

	fillSolidRGBA(img, bg)

	// Platform-appropriate status bar: Android punch-hole camera vs iOS Dynamic Island
	pad := sx(18)
	if platform == "android" {
		camR := maxInt(3, sx(7))
		drawCircle(img, w/2, sx(22), camR, color.RGBA{R: 12, G: 14, B: 20, A: 255})
		drawCircle(img, w/2, sx(22), maxInt(1, camR/2), color.RGBA{R: 28, G: 36, B: 52, A: 255})
		drawTTFText(img, pad+sx(6), sx(28), "12:00", fsz(13.5), true, textCol, sx(60))
		// Android signal bars + compact battery
		sigX := w - pad - sx(50)
		for b := 0; b < 4; b++ {
			bh := sx(4 + b*2)
			drawRoundedRect(img, sigX+b*sx(4), sx(28)-bh, maxInt(2, sx(3)), bh, 1, textCol)
		}
		batX, batY := w-pad-sx(24), sx(17)
		drawRoundedRect(img, batX, batY, sx(20), sx(11), sx(2), textCol)
		drawRoundedRect(img, batX+sx(2), batY+sx(2), sx(16), sx(7), sx(1), bg)
		drawRoundedRect(img, batX+sx(3), batY+sx(3), sx(13), sx(5), sx(1), textCol)
	} else {
		islandW, islandH := sx(116), sx(26)
		drawRoundedRect(img, (w-islandW)/2, sx(12), islandW, islandH, islandH/2, color.RGBA{R: 8, G: 10, B: 16, A: 255})
		drawTTFText(img, pad+sx(6), sx(30), "9:41", fsz(14), true, textCol, sx(60))
		// iOS battery icon on top-right
		batX, batY := w-pad-sx(28), sx(19)
		drawRoundedRect(img, batX, batY, sx(24), sx(12), sx(3), textCol)
		drawRoundedRect(img, batX+sx(2), batY+sx(2), sx(20), sx(8), sx(2), bg)
		drawRoundedRect(img, batX+sx(3), batY+sx(3), sx(16), sx(6), sx(1), textCol)
	}

	// App Header bar
	headerY := sx(52)
	headerH := sx(54)
	iconSize := sx(32)
	var iconImg image.Image
	if customIcon != nil {
		iconImg = customIcon
	} else {
		iconImg = generateDefaultBrandedIcon(128, splashBG, accent)
	}
	resizedIcon := resizeCatmullRom(centerCropSquare(iconImg), iconSize, iconSize)
	compositeRounded(img, resizedIcon, pad, headerY+sx(11), sx(8))
	drawTTFText(img, pad+iconSize+sx(10), headerY+sx(26), nonEmpty(proj.Name, "Store App"), fsz(16), true, textCol, w-pad*2-iconSize-sx(96))
	drawTTFText(img, pad+iconSize+sx(10), headerY+sx(43), scr.Title, fsz(11.5), false, mutedCol, w-pad*2-iconSize-sx(96))

	// Right header pill (Cart / Search)
	hdrPillW := sx(64)
	drawRoundedRect(img, w-pad-hdrPillW, headerY+sx(14), hdrPillW, sx(26), sx(13), softAccent)
	drawTTFTextCentered(img, w-pad-hdrPillW/2, headerY+sx(31), "Shop", fsz(11.5), true, accent, hdrPillW-sx(8))

	cardRadius := sx(14)
	if proj.Theme.Radius == "sharp" {
		cardRadius = sx(6)
	} else if proj.Theme.Radius == "pill" {
		cardRadius = sx(20)
	}

	curY := headerY + headerH + sx(10)
	bottomReserve := sx(86)
	contentW := w - pad*2

	// Render visible blocks cleanly with real photography & antialiased typography
	for _, blk := range scr.Blocks {
		if !blk.Visible || curY > h-bottomReserve-sx(56) {
			continue
		}
		if blk.Type == "header" {
			continue
		}
		blkAccent := accent
		if blk.Accent != "" {
			blkAccent = parseHexColor(blk.Accent, accent)
		}
		blkH := sx(100)
		switch blk.Type {
		case "announcement_bar":
			blkH = sx(38)
		case "category_strip", "search_bar", "brand_strip":
			blkH = sx(48)
		case "stories_bar":
			blkH = sx(84)
		case "hero_slider":
			blkH = sx(184)
		case "bento_grid":
			blkH = sx(204)
		case "product_grid", "product_carousel", "tabbed_feed":
			blkH = sx(206)
		case "promo_banner_grid", "video_spotlight":
			blkH = sx(138)
		case "flash_sale_countdown", "cta_banner", "checkout_handoff":
			blkH = sx(108)
		case "trust_strip":
			blkH = sx(68)
		case "spacer_divider":
			blkH = sx(16)
		default:
			blkH = sx(104)
		}
		if curY+blkH > h-bottomReserve {
			blkH = h - bottomReserve - curY
		}
		if blkH < sx(34) {
			break
		}

		switch blk.Type {
		case "spacer_divider":
			drawRoundedRect(img, pad, curY+blkH/2, contentW, maxInt(1, sx(1)), 0, border)

		case "announcement_bar":
			drawRoundedRect(img, pad, curY, contentW, blkH, sx(10), blkAccent)
			msg := propString(blk.Props, "message", blk.Title)
			drawTTFTextCentered(img, w/2, curY+sx(24), msg, fsz(12), true, white, contentW-sx(24))

		case "search_bar":
			drawRoundedRect(img, pad, curY, contentW, blkH, sx(12), card)
			drawRoundedBorder(img, pad, curY, contentW, blkH, sx(12), border)
			drawTTFText(img, pad+sx(16), curY+sx(29), "Search products, brands, SKUs...", fsz(13), false, mutedCol, contentW-sx(40))

		case "category_strip", "brand_strip":
			pills := []string{"Featured", "Desk", "Audio", "Home", "Carry"}
			if blk.Type == "brand_strip" {
				if arr := propStringSlice(blk.Props, "brands"); len(arr) > 0 {
					pills = arr
				}
			} else if len(catalog.Categories) > 0 {
				livePills := make([]string, 0, len(catalog.Categories)+1)
				livePills = append(livePills, "All")
				for _, cat := range catalog.Categories {
					if strings.TrimSpace(cat.Name) != "" {
						livePills = append(livePills, strings.TrimSpace(cat.Name))
					}
				}
				if len(livePills) > 1 {
					pills = livePills
				}
			}
			px := pad
			for i, label := range pills {
				pw := measureTTFWidth(label, fsz(12), true) + sx(26)
				if px+pw > w-pad {
					break
				}
				bgPill := card
				fgPill := textCol
				if i == 0 {
					bgPill = blkAccent
					fgPill = white
				}
				drawRoundedRect(img, px, curY+sx(8), pw, sx(32), sx(16), bgPill)
				if i > 0 {
					drawRoundedBorder(img, px, curY+sx(8), pw, sx(32), sx(16), border)
				}
				drawTTFTextCentered(img, px+pw/2, curY+sx(28), label, fsz(12), true, fgPill, pw-sx(10))
				px += pw + sx(8)
			}

		case "hero_slider":
			photoKey := propString(blk.Props, "photo", proj.StarterKit)
			heroPhoto := loadStudioPhoto(photoKey)
			if len(catalog.Products) > 0 && catalog.Products[0].Image != "" {
				heroPhoto = catalog.thumbOrStudio(catalog.Products[0].Image, photoKey)
			} else if len(catalog.Posts) > 0 && catalog.Posts[0].Image != "" {
				heroPhoto = catalog.thumbOrStudio(catalog.Posts[0].Image, photoKey)
			}
			drawRoundedPhotoWithScrim(img, heroPhoto, pad, curY, contentW, blkH, cardRadius, 0.58)
			badgeTxt := propString(blk.Props, "badge", "NEW COLLECTION")
			if badgeTxt != "" {
				bw := measureTTFWidth(badgeTxt, fsz(10), true) + sx(20)
				drawRoundedRect(img, pad+sx(16), curY+sx(14), bw, sx(22), sx(11), blendRGBA(color.RGBA{R: 10, G: 14, B: 23, A: 255}, blkAccent, 0.72))
				drawTTFTextCentered(img, pad+sx(16)+bw/2, curY+sx(29), badgeTxt, fsz(10), true, white, bw-sx(8))
			}
			heroTitle := nonEmpty(blk.Title, nonEmpty(proj.Name, "Everyday Calm"))
			sub := propString(blk.Props, "subtitle", "Native speed, offline browsing, and instant checkout.")
			if strings.Contains(strings.ToLower(sub), "woocommerce store api") || strings.Contains(strings.ToLower(sub), "store api") {
				sub = "Native speed, offline browsing, and instant checkout."
			}
			drawTTFText(img, pad+sx(16), curY+blkH-sx(78), heroTitle, fsz(19), true, white, contentW-sx(32))
			drawTTFWrapped(img, pad+sx(16), curY+blkH-sx(58), sub, fsz(11.5), false, color.RGBA{R: 226, G: 232, B: 240, A: 255}, contentW-sx(32), 2)
			cta := propString(blk.Props, "cta_label", "Shop Now")
			ctaW := measureTTFWidth(cta, fsz(12), true) + sx(28)
			drawRoundedRect(img, pad+sx(16), curY+blkH-sx(32), ctaW, sx(23), sx(11), white)
			drawTTFTextCentered(img, pad+sx(16)+ctaW/2, curY+blkH-sx(16), cta, fsz(11.5), true, blkAccent, ctaW-sx(8))

		case "bento_grid":
			drawTTFText(img, pad, curY+sx(14), nonEmpty(blk.Title, "Curated Collections"), fsz(14), true, textCol, contentW)
			gridY := curY + sx(24)
			gridH := blkH - sx(24)
			gap := sx(10)
			leftW := (contentW - gap) * 54 / 100
			rightW := contentW - gap - leftW
			halfH := (gridH - gap) / 2

			// Primary tall tile
			pTitle := "Workspace Studio"
			pMeta := "12 items · New"
			pPhoto := loadStudioPhoto("keyboard")
			if len(catalog.Products) > 0 {
				pTitle = catalog.Products[0].Name
				pMeta = nonEmpty(catalog.Products[0].Price, catalog.Products[0].Category)
				pPhoto = catalog.thumbOrStudio(catalog.Products[0].Image, "keyboard")
			} else if pt, ok := blk.Props["primary_tile"].(map[string]any); ok {
				if v, ok := pt["title"].(string); ok && v != "" {
					pTitle = v
				}
				if v, ok := pt["meta"].(string); ok && v != "" {
					pMeta = v
				}
				if v, ok := pt["photo"].(string); ok && v != "" {
					pPhoto = loadStudioPhoto(v)
				}
			}
			drawRoundedPhotoWithScrim(img, pPhoto, pad, gridY, leftW, gridH, cardRadius, 0.56)
			drawTTFText(img, pad+sx(12), gridY+gridH-sx(30), pTitle, fsz(14), true, white, leftW-sx(24))
			drawTTFText(img, pad+sx(12), gridY+gridH-sx(14), pMeta, fsz(10.5), false, color.RGBA{R: 226, G: 232, B: 240, A: 255}, leftW-sx(24))

			// Two stacked secondary tiles
			secDefaults := [][3]string{
				{"Studio Sound", "$189", "headphones"},
				{"Morning Ritual", "$64", "pourover"},
			}
			for i := 0; i < 2; i++ {
				ty := gridY + i*(halfH+gap)
				tTitle, tMeta := secDefaults[i][0], secDefaults[i][1]
				tPhoto := loadStudioPhoto(secDefaults[i][2])
				if len(catalog.Products) > i+1 {
					p := catalog.Products[i+1]
					tTitle = p.Name
					tMeta = nonEmpty(p.Price, p.Category)
					tPhoto = catalog.thumbOrStudio(p.Image, secDefaults[i][2])
				} else if arr, ok := blk.Props["secondary_tiles"].([]any); ok && i < len(arr) {
					if m, ok := arr[i].(map[string]any); ok {
						if v, ok := m["title"].(string); ok && v != "" {
							tTitle = v
						}
						if v, ok := m["meta"].(string); ok && v != "" {
							tMeta = v
						}
						if v, ok := m["photo"].(string); ok && v != "" {
							tPhoto = loadStudioPhoto(v)
						}
					}
				}
				drawRoundedPhotoWithScrim(img, tPhoto, pad+leftW+gap, ty, rightW, halfH, cardRadius, 0.58)
				drawTTFText(img, pad+leftW+gap+sx(10), ty+halfH-sx(24), tTitle, fsz(12), true, white, rightW-sx(20))
				drawTTFText(img, pad+leftW+gap+sx(10), ty+halfH-sx(10), tMeta, fsz(10.5), true, color.RGBA{R: 186, G: 230, B: 253, A: 255}, rightW-sx(20))
			}

		case "product_grid", "product_carousel", "tabbed_feed":
			drawTTFText(img, pad, curY+sx(14), nonEmpty(blk.Title, "Featured Products"), fsz(14), true, textCol, contentW)
			gridY := curY + sx(24)
			gridH := blkH - sx(24)
			gap := sx(10)
			colW := (contentW - gap) / 2
			type cardItem struct {
				name  string
				price string
				photo image.Image
				isDoc bool
			}
			cards := make([]cardItem, 0, 2)
			if len(catalog.Products) > 0 {
				fallbackKeys := []string{"keyboard", "headphones"}
				for c := 0; c < 2 && c < len(catalog.Products); c++ {
					p := catalog.Products[c]
					cards = append(cards, cardItem{
						name:  nonEmpty(p.Name, "Product"),
						price: nonEmpty(p.Price, p.Category),
						photo: catalog.thumbOrStudio(p.Image, fallbackKeys[c%len(fallbackKeys)]),
					})
				}
			} else if len(catalog.Posts) > 0 && blk.Type == "tabbed_feed" {
				for c := 0; c < 2 && c < len(catalog.Posts); c++ {
					post := catalog.Posts[c]
					cards = append(cards, cardItem{
						name:  nonEmpty(post.Title, "Article"),
						price: nonEmpty(post.Category, post.ReadTime),
						photo: catalog.thumbOrStudio(post.Image, "editorial"),
						isDoc: true,
					})
				}
			}
			if len(cards) == 0 {
				sampleCards := [][3]string{
					{"Tactile Keyboard", "$129", "keyboard"},
					{"Studio Headphones", "$189", "headphones"},
				}
				if proj.StarterKit == "boutique-fashion" {
					sampleCards = [][3]string{
						{"Linen Trench", "$168", "fashion"},
						{"Everyday Carry", "$94", "sling"},
					}
				} else if proj.StarterKit == "grocery-quick-add" {
					sampleCards = [][3]string{
						{"Organic Market Box", "$24", "grocery"},
						{"Single Origin Roast", "$16", "pourover"},
					}
				}
				for _, sc := range sampleCards {
					cards = append(cards, cardItem{name: sc[0], price: sc[1], photo: loadStudioPhoto(sc[2])})
				}
			}
			for c, item := range cards {
				cx := pad + c*(colW+gap)
				drawRoundedRect(img, cx, gridY, colW, gridH, cardRadius, card)
				drawRoundedBorder(img, cx, gridY, colW, gridH, cardRadius, border)
				photoH := gridH * 56 / 100
				drawRoundedPhotoTop(img, item.photo, cx+1, gridY+1, colW-2, photoH, cardRadius-1)
				drawTTFText(img, cx+sx(10), gridY+photoH+sx(20), item.name, fsz(12.5), true, textCol, colW-sx(20))
				drawTTFText(img, cx+sx(10), gridY+photoH+sx(40), item.price, fsz(13.5), true, blkAccent, colW-sx(56))
				if !item.isDoc {
					btnSz := sx(24)
					drawRoundedRect(img, cx+colW-btnSz-sx(10), gridY+photoH+sx(22), btnSz, btnSz, btnSz/2, blkAccent)
					drawTTFTextCentered(img, cx+colW-btnSz/2-sx(10), gridY+photoH+sx(39), "+", fsz(14), true, white, btnSz)
				}
			}

		case "post_list", "article_list":
			drawRoundedRect(img, pad, curY, contentW, blkH, cardRadius, card)
			drawRoundedBorder(img, pad, curY, contentW, blkH, cardRadius, border)
			titleText := nonEmpty(blk.Title, "Latest Stories")
			subText := "Native articles synced with WordPress."
			if len(catalog.Posts) > 0 {
				titleText = catalog.Posts[0].Title
				subText = nonEmpty(catalog.Posts[0].Excerpt, catalog.Posts[0].Category+" · "+catalog.Posts[0].ReadTime)
			}
			drawTTFText(img, pad+sx(16), curY+sx(32), titleText, fsz(14.5), true, textCol, contentW-sx(32))
			drawTTFWrapped(img, pad+sx(16), curY+sx(54), subText, fsz(11.5), false, mutedCol, contentW-sx(32), 2)

		case "promo_banner_grid":
			gap := sx(10)
			colW := (contentW - gap) / 2
			items := [][3]string{
				{"Desk Essentials", "Up to 25% off", "keyboard"},
				{"Studio Audio", "Free 2-day shipping", "headphones"},
			}
			for i := 0; i < 2; i++ {
				bx := pad + i*(colW+gap)
				drawRoundedPhotoWithScrim(img, loadStudioPhoto(items[i][2]), bx, curY, colW, blkH, cardRadius, 0.58)
				drawTTFText(img, bx+sx(12), curY+blkH-sx(32), items[i][0], fsz(13), true, white, colW-sx(24))
				drawTTFText(img, bx+sx(12), curY+blkH-sx(14), items[i][1], fsz(10.5), false, color.RGBA{R: 226, G: 232, B: 240, A: 255}, colW-sx(24))
			}

		case "video_spotlight":
			drawRoundedPhotoWithScrim(img, loadStudioPhoto("editorial"), pad, curY, contentW, blkH, cardRadius, 0.62)
			drawTTFText(img, pad+sx(16), curY+sx(26), propString(blk.Props, "badge", "VIDEO")+" · "+propString(blk.Props, "duration", "1:45"), fsz(10.5), true, color.RGBA{R: 125, G: 211, B: 252, A: 255}, contentW-sx(32))
			drawTTFText(img, pad+sx(16), curY+blkH-sx(40), nonEmpty(blk.Title, "Video Spotlight"), fsz(16), true, white, contentW-sx(32))
			drawTTFText(img, pad+sx(16), curY+blkH-sx(18), propString(blk.Props, "subtitle", "Watch the product walkthrough"), fsz(11.5), false, color.RGBA{R: 226, G: 232, B: 240, A: 255}, contentW-sx(32))

		case "trust_strip":
			drawRoundedRect(img, pad, curY, contentW, blkH, cardRadius, card)
			drawRoundedBorder(img, pad, curY, contentW, blkH, cardRadius, border)
			labels := [][2]string{{"Free Shipping", "Over $75"}, {"30-Day Returns", "Easy exchanges"}, {"Live Support", "9 AM - 6 PM"}}
			colW := contentW / 3
			for i, lb := range labels {
				cx := pad + i*colW + colW/2
				drawTTFTextCentered(img, cx, curY+sx(30), lb[0], fsz(11), true, textCol, colW-sx(10))
				drawTTFTextCentered(img, cx, curY+sx(48), lb[1], fsz(9.5), false, mutedCol, colW-sx(10))
			}

		case "stories_bar":
			storyItems := [][2]string{{"New Drops", "hero-desk"}, {"Flash Sale", "headphones"}, {"Lookbook", "fashion"}, {"Audio", "keyboard"}}
			rOuter := sx(28)
			step := contentW / 4
			for i, st := range storyItems {
				cx := pad + i*step + step/2
				cy := curY + sx(32)
				drawCircle(img, cx, cy, rOuter, blkAccent)
				drawCircle(img, cx, cy, rOuter-sx(2), bg)
				pSz := (rOuter - sx(4)) * 2
				ph := loadStudioPhoto(st[1])
				if ph != nil {
					res := resizeCatmullRom(centerCropSquare(ph), pSz, pSz)
					compositeRounded(img, res, cx-pSz/2, cy-pSz/2, pSz/2)
				}
				drawTTFTextCentered(img, cx, curY+sx(74), st[0], fsz(10.5), true, textCol, step-sx(6))
			}

		default:
			cardFill := card
			titleColor := textCol
			subColor := mutedCol
			if blk.Type == "flash_sale_countdown" || blk.Type == "checkout_handoff" {
				cardFill = blkAccent
				titleColor = white
				subColor = color.RGBA{R: 224, G: 242, B: 254, A: 255}
			}
			drawRoundedRect(img, pad, curY, contentW, blkH, cardRadius, cardFill)
			if cardFill == card {
				drawRoundedBorder(img, pad, curY, contentW, blkH, cardRadius, border)
			}
			drawTTFText(img, pad+sx(16), curY+sx(32), nonEmpty(blk.Title, "Section"), fsz(15), true, titleColor, contentW-sx(32))
			sub := propString(blk.Props, "subtitle", propString(blk.Props, "note", propString(blk.Props, "body", "")))
			if sub == "" {
				sub = "Native component synced with WordPress."
			}
			drawTTFText(img, pad+sx(16), curY+sx(56), sub, fsz(12), false, subColor, contentW-sx(32))
			if blk.Type == "cta_banner" || blk.Type == "flash_sale_countdown" {
				cta := propString(blk.Props, "cta_label", "Explore")
				ctaW := measureTTFWidth(cta, fsz(11.5), true) + sx(26)
				btnBg := blkAccent
				btnFg := white
				if cardFill == blkAccent {
					btnBg = white
					btnFg = blkAccent
				}
				drawRoundedRect(img, pad+sx(16), curY+blkH-sx(36), ctaW, sx(24), sx(12), btnBg)
				drawTTFTextCentered(img, pad+sx(16)+ctaW/2, curY+blkH-sx(20), cta, fsz(11), true, btnFg, ctaW-sx(8))
			} else if blk.Type == "cart_summary" {
				drawRoundedRect(img, pad+sx(16), curY+blkH-sx(28), contentW-sx(32), sx(8), sx(4), subtle)
				drawRoundedRect(img, pad+sx(16), curY+blkH-sx(28), (contentW-sx(32))*72/100, sx(8), sx(4), blkAccent)
			}
		}

		curY += blkH + sx(12)
	}

	// Bottom native tab bar with crisp vector icons
	tabH := sx(60)
	tabY := h - tabH - sx(16)
	drawRoundedRect(img, pad, tabY, contentW, tabH, sx(20), card)
	drawRoundedBorder(img, pad, tabY, contentW, tabH, sx(20), border)
	tabCount := len(proj.BottomTabs)
	if tabCount == 0 {
		tabCount = 1
	}
	tabW := contentW / tabCount
	iconSz := maxInt(10, sx(16))
	for i, bt := range proj.BottomTabs {
		cx := pad + i*tabW + tabW/2
		col := mutedCol
		if bt.ScreenID == scr.ID {
			col = accent
			drawRoundedRect(img, pad+i*tabW+sx(6), tabY+sx(6), tabW-sx(12), tabH-sx(12), sx(14), softAccent)
		}
		iconKey := strings.ToLower(strings.TrimSpace(nonEmpty(bt.Icon, bt.ScreenID)))
		drawVectorTabIcon(img, iconKey, cx, tabY+sx(21), iconSz, col)
		drawTTFTextCentered(img, cx, tabY+sx(46), nonEmpty(bt.Label, bt.ScreenID), fsz(10.5), bt.ScreenID == scr.ID, col, tabW-sx(10))
	}

	return img
}

func drawThickLine(img *image.RGBA, x0, y0, x1, y1, thickness int, col color.RGBA) {
	if thickness < 1 {
		thickness = 1
	}
	dx := float64(x1 - x0)
	dy := float64(y1 - y0)
	steps := int(math.Max(math.Abs(dx), math.Abs(dy)))
	if steps == 0 {
		drawCircle(img, x0, y0, maxInt(1, thickness/2), col)
		return
	}
	r := maxInt(1, thickness/2)
	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)
		px := int(math.Round(float64(x0) + dx*t))
		py := int(math.Round(float64(y0) + dy*t))
		drawCircle(img, px, py, r, col)
	}
}

func drawRingCircle(img *image.RGBA, cx, cy, r, thickness int, col color.RGBA) {
	if r <= 1 {
		drawCircle(img, cx, cy, 1, col)
		return
	}
	inner := maxInt(0, r-maxInt(1, thickness))
	r2 := r * r
	in2 := inner * inner
	b := img.Bounds()
	for y := cy - r; y <= cy+r; y++ {
		if y < b.Min.Y || y >= b.Max.Y {
			continue
		}
		for x := cx - r; x <= cx+r; x++ {
			if x < b.Min.X || x >= b.Max.X {
				continue
			}
			dx, dy := x-cx, y-cy
			d2 := dx*dx + dy*dy
			if d2 <= r2 && d2 >= in2 {
				img.SetRGBA(x, y, col)
			}
		}
	}
}

func drawVectorTabIcon(img *image.RGBA, key string, cx, cy, sz int, col color.RGBA) {
	half := maxInt(4, sz/2)
	t := maxInt(1, sz/8)
	switch key {
	case "home", "index":
		// Roof chevron
		drawThickLine(img, cx-half, cy-half/6, cx, cy-half, t, col)
		drawThickLine(img, cx, cy-half, cx+half, cy-half/6, t, col)
		// Walls & base
		wall := half * 7 / 10
		drawThickLine(img, cx-wall, cy-half/6, cx-wall, cy+half, t, col)
		drawThickLine(img, cx+wall, cy-half/6, cx+wall, cy+half, t, col)
		drawThickLine(img, cx-wall, cy+half, cx+wall, cy+half, t, col)
	case "shop", "shopping-bag", "bag", "catalog", "store", "menu":
		// Bag outline
		w := half * 8 / 10
		topY := cy - half/3
		drawThickLine(img, cx-w, topY, cx+w, topY, t, col)
		drawThickLine(img, cx-w, topY, cx-w, cy+half, t, col)
		drawThickLine(img, cx+w, topY, cx+w, cy+half, t, col)
		drawThickLine(img, cx-w, cy+half, cx+w, cy+half, t, col)
		// Handle arch
		hw := half * 4 / 10
		drawThickLine(img, cx-hw, topY, cx-hw, cy-half, t, col)
		drawThickLine(img, cx+hw, topY, cx+hw, cy-half, t, col)
		drawThickLine(img, cx-hw, cy-half, cx+hw, cy-half, t, col)
	case "search", "explore", "discover":
		r := maxInt(3, half*65/100)
		drawRingCircle(img, cx-half/5, cy-half/5, r, t+1, col)
		drawThickLine(img, cx+half/4, cy+half/4, cx+half, cy+half, t+1, col)
	case "cart", "shopping-cart":
		// Handle & basket
		drawThickLine(img, cx-half, cy-half*6/10, cx-half*5/10, cy-half*6/10, t, col)
		drawThickLine(img, cx-half*5/10, cy-half*6/10, cx-half*2/10, cy+half*4/10, t, col)
		drawThickLine(img, cx-half*4/10, cy-half*2/10, cx+half, cy-half*2/10, t, col)
		drawThickLine(img, cx+half, cy-half*2/10, cx+half*7/10, cy+half*4/10, t, col)
		drawThickLine(img, cx-half*2/10, cy+half*4/10, cx+half*7/10, cy+half*4/10, t, col)
		// Wheels
		wr := maxInt(1, t)
		drawCircle(img, cx-half/10, cy+half*8/10, wr, col)
		drawCircle(img, cx+half*6/10, cy+half*8/10, wr, col)
	case "profile", "user", "account":
		headR := maxInt(2, half*42/100)
		drawRingCircle(img, cx, cy-half*4/10, headR, t+1, col)
		// Shoulders curve
		sw := half * 8 / 10
		drawThickLine(img, cx-sw, cy+half, cx-sw*6/10, cy+half*3/10, t, col)
		drawThickLine(img, cx-sw*6/10, cy+half*3/10, cx+sw*6/10, cy+half*3/10, t, col)
		drawThickLine(img, cx+sw*6/10, cy+half*3/10, cx+sw, cy+half, t, col)
	case "contact", "mail", "email", "inbox", "message", "messages":
		w := half * 9 / 10
		hBox := half * 65 / 100
		drawThickLine(img, cx-w, cy-hBox, cx+w, cy-hBox, t, col)
		drawThickLine(img, cx-w, cy+hBox, cx+w, cy+hBox, t, col)
		drawThickLine(img, cx-w, cy-hBox, cx-w, cy+hBox, t, col)
		drawThickLine(img, cx+w, cy-hBox, cx+w, cy+hBox, t, col)
		// Envelope V-flap
		drawThickLine(img, cx-w, cy-hBox, cx, cy+hBox/4, t, col)
		drawThickLine(img, cx+w, cy-hBox, cx, cy+hBox/4, t, col)
	case "feed", "news", "blog", "newspaper", "book", "book-open", "articles", "stories":
		w := half * 75 / 100
		drawThickLine(img, cx-w, cy-half, cx+w, cy-half, t, col)
		drawThickLine(img, cx-w, cy+half, cx+w, cy+half, t, col)
		drawThickLine(img, cx-w, cy-half, cx-w, cy+half, t, col)
		drawThickLine(img, cx+w, cy-half, cx+w, cy+half, t, col)
		// Article lines
		lw := w * 55 / 100
		drawThickLine(img, cx-lw, cy-half/3, cx+lw, cy-half/3, t, col)
		drawThickLine(img, cx-lw, cy+half/6, cx+lw, cy+half/6, t, col)
		drawThickLine(img, cx-lw, cy+half*6/10, cx+lw/3, cy+half*6/10, t, col)
	default:
		// Crisp 2x2 grid icon
		gap := maxInt(2, half/4)
		sq := maxInt(2, half-gap)
		r := maxInt(1, sq/4)
		drawRoundedRect(img, cx-half, cy-half, sq, sq, r, col)
		drawRoundedRect(img, cx+gap, cy-half, sq, sq, r, col)
		drawRoundedRect(img, cx-half, cy+gap, sq, sq, r, col)
		drawRoundedRect(img, cx+gap, cy+gap, sq, sq, r, col)
	}
}

func propString(props map[string]any, key, fallback string) string {
	if props == nil {
		return fallback
	}
	if s, ok := props[key].(string); ok && strings.TrimSpace(s) != "" {
		return strings.TrimSpace(s)
	}
	return fallback
}

func propStringSlice(props map[string]any, key string) []string {
	if props == nil {
		return nil
	}
	switch v := props[key].(type) {
	case []string:
		return v
	case []any:
		out := make([]string, 0, len(v))
		for _, item := range v {
			if s, ok := item.(string); ok && strings.TrimSpace(s) != "" {
				out = append(out, strings.TrimSpace(s))
			}
		}
		return out
	}
	return nil
}

func newInterFace(sizePx float64, bold bool) font.Face {
	reg, bld := loadEmbeddedFonts()
	f := reg
	if bold && bld != nil {
		f = bld
	}
	if f == nil {
		return nil
	}
	face, err := opentype.NewFace(f, &opentype.FaceOptions{
		Size:    sizePx,
		DPI:     72,
		Hinting: font.HintingFull,
	})
	if err != nil {
		return nil
	}
	return face
}

func measureTTFWidth(text string, sizePx float64, bold bool) int {
	face := newInterFace(sizePx, bold)
	if face == nil {
		return len(text) * int(sizePx*0.55)
	}
	defer face.Close()
	d := &font.Drawer{Face: face}
	return d.MeasureString(text).Ceil()
}

func fitTextToWidth(face font.Face, text string, maxWidth int) string {
	if maxWidth <= 0 || face == nil {
		return text
	}
	d := &font.Drawer{Face: face}
	if d.MeasureString(text).Ceil() <= maxWidth {
		return text
	}
	runes := []rune(text)
	for len(runes) > 1 {
		runes = runes[:len(runes)-1]
		cand := strings.TrimSpace(string(runes)) + "…"
		if d.MeasureString(cand).Ceil() <= maxWidth {
			return cand
		}
	}
	return "…"
}

func drawTTFText(img *image.RGBA, x, baselineY int, text string, sizePx float64, bold bool, col color.RGBA, maxWidth int) {
	face := newInterFace(sizePx, bold)
	if face == nil {
		return
	}
	defer face.Close()
	fitted := fitTextToWidth(face, text, maxWidth)
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: face,
		Dot:  fixed.P(x, baselineY),
	}
	d.DrawString(fitted)
}

func drawTTFTextCentered(img *image.RGBA, centerX, baselineY int, text string, sizePx float64, bold bool, col color.RGBA, maxWidth int) {
	face := newInterFace(sizePx, bold)
	if face == nil {
		return
	}
	defer face.Close()
	fitted := fitTextToWidth(face, text, maxWidth)
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: face,
	}
	tw := d.MeasureString(fitted).Ceil()
	d.Dot = fixed.P(centerX-tw/2, baselineY)
	d.DrawString(fitted)
}

func drawTTFWrapped(img *image.RGBA, x, startBaselineY int, text string, sizePx float64, bold bool, col color.RGBA, maxWidth int, maxLines int) int {
	face := newInterFace(sizePx, bold)
	if face == nil {
		return startBaselineY
	}
	defer face.Close()
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: face,
	}
	words := strings.Fields(text)
	var lines []string
	cur := ""
	for _, w := range words {
		cand := w
		if cur != "" {
			cand = cur + " " + w
		}
		if d.MeasureString(cand).Ceil() <= maxWidth || cur == "" {
			cur = cand
		} else {
			lines = append(lines, cur)
			cur = w
			if len(lines) >= maxLines {
				break
			}
		}
	}
	if cur != "" && len(lines) < maxLines {
		lines = append(lines, cur)
	}
	lineH := int(math.Round(sizePx * 1.28))
	y := startBaselineY
	for _, line := range lines {
		fitted := fitTextToWidth(face, line, maxWidth)
		d.Dot = fixed.P(x, y)
		d.DrawString(fitted)
		y += lineH
	}
	return y
}

func drawTTFWrappedCentered(img *image.RGBA, centerX, startBaselineY int, text string, sizePx float64, bold bool, col color.RGBA, maxWidth int, maxLines int) int {
	face := newInterFace(sizePx, bold)
	if face == nil {
		return startBaselineY
	}
	defer face.Close()
	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(col),
		Face: face,
	}
	words := strings.Fields(text)
	var lines []string
	cur := ""
	for _, w := range words {
		cand := w
		if cur != "" {
			cand = cur + " " + w
		}
		if d.MeasureString(cand).Ceil() <= maxWidth || cur == "" {
			cur = cand
		} else {
			lines = append(lines, cur)
			cur = w
			if len(lines) >= maxLines {
				break
			}
		}
	}
	if cur != "" && len(lines) < maxLines {
		lines = append(lines, cur)
	}
	lineH := int(math.Round(sizePx * 1.24))
	y := startBaselineY
	for _, line := range lines {
		fitted := fitTextToWidth(face, line, maxWidth)
		tw := d.MeasureString(fitted).Ceil()
		d.Dot = fixed.P(centerX-tw/2, y)
		d.DrawString(fitted)
		y += lineH
	}
	return y
}

func drawRoundedPhotoWithScrim(dst *image.RGBA, src image.Image, x0, y0, w, h, r int, scrimAlpha float64) {
	if w <= 0 || h <= 0 {
		return
	}
	var scaled *image.NRGBA
	if src != nil {
		scaled = resizeCover(src, w, h)
	}
	r2 := r * r
	b := dst.Bounds()
	for y := 0; y < h; y++ {
		dyPix := y0 + y
		if dyPix < b.Min.Y || dyPix >= b.Max.Y {
			continue
		}
		fy := float64(y) / float64(maxInt(1, h-1))
		scrim := scrimAlpha * (0.25 + 0.75*fy)
		for x := 0; x < w; x++ {
			dxPix := x0 + x
			if dxPix < b.Min.X || dxPix >= b.Max.X {
				continue
			}
			if !insideRounded(x, y, w, h, r, r2) {
				continue
			}
			base := color.RGBA{R: 15, G: 23, B: 42, A: 255}
			if scaled != nil {
				c := scaled.NRGBAAt(x, y)
				base = color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
			}
			dst.SetRGBA(dxPix, dyPix, blendRGBA(base, color.RGBA{R: 8, G: 11, B: 18, A: 255}, scrim))
		}
	}
}

func drawRoundedPhotoTop(dst *image.RGBA, src image.Image, x0, y0, w, h, r int) {
	if w <= 0 || h <= 0 {
		return
	}
	var scaled *image.NRGBA
	if src != nil {
		scaled = resizeCover(src, w, h)
	}
	r2 := r * r
	b := dst.Bounds()
	for y := 0; y < h; y++ {
		dyPix := y0 + y
		if dyPix < b.Min.Y || dyPix >= b.Max.Y {
			continue
		}
		for x := 0; x < w; x++ {
			dxPix := x0 + x
			if dxPix < b.Min.X || dxPix >= b.Max.X {
				continue
			}
			// Round top corners only
			if y < r {
				if x < r {
					ddx, ddy := r-x, r-y
					if ddx*ddx+ddy*ddy > r2 {
						continue
					}
				} else if x >= w-r {
					ddx, ddy := x-(w-r-1), r-y
					if ddx*ddx+ddy*ddy > r2 {
						continue
					}
				}
			}
			col := color.RGBA{R: 30, G: 41, B: 59, A: 255}
			if scaled != nil {
				c := scaled.NRGBAAt(x, y)
				col = color.RGBA{R: c.R, G: c.G, B: c.B, A: 255}
			}
			dst.SetRGBA(dxPix, dyPix, col)
		}
	}
}

func compositeRounded(dst *image.RGBA, src image.Image, x0, y0, r int) {
	if src == nil {
		return
	}
	sb := src.Bounds()
	w, h := sb.Dx(), sb.Dy()
	r2 := r * r
	b := dst.Bounds()
	for y := 0; y < h; y++ {
		dyPix := y0 + y
		if dyPix < b.Min.Y || dyPix >= b.Max.Y {
			continue
		}
		for x := 0; x < w; x++ {
			dxPix := x0 + x
			if dxPix < b.Min.X || dxPix >= b.Max.X {
				continue
			}
			if !insideRounded(x, y, w, h, r, r2) {
				continue
			}
			rr, gg, bb, aa := src.At(sb.Min.X+x, sb.Min.Y+y).RGBA()
			alpha := float64(aa) / 65535.0
			if alpha >= 0.999 {
				dst.SetRGBA(dxPix, dyPix, color.RGBA{R: uint8(rr >> 8), G: uint8(gg >> 8), B: uint8(bb >> 8), A: 255})
			} else if alpha > 0.001 {
				bgCol := dst.RGBAAt(dxPix, dyPix)
				fgCol := color.RGBA{R: uint8(rr >> 8), G: uint8(gg >> 8), B: uint8(bb >> 8), A: 255}
				dst.SetRGBA(dxPix, dyPix, blendRGBA(bgCol, fgCol, alpha))
			}
		}
	}
}

func resizeCover(src image.Image, targetW, targetH int) *image.NRGBA {
	sb := src.Bounds()
	sw, sh := sb.Dx(), sb.Dy()
	if sw <= 0 || sh <= 0 || targetW <= 0 || targetH <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, maxInt(1, targetW), maxInt(1, targetH)))
	}
	srcRatio := float64(sw) / float64(sh)
	dstRatio := float64(targetW) / float64(targetH)
	cropW, cropH := sw, sh
	if srcRatio > dstRatio {
		cropW = int(math.Round(float64(sh) * dstRatio))
	} else {
		cropH = int(math.Round(float64(sw) / dstRatio))
	}
	cx := sb.Min.X + (sw-cropW)/2
	cy := sb.Min.Y + (sh-cropH)/2
	cropped := image.NewNRGBA(image.Rect(0, 0, cropW, cropH))
	for y := 0; y < cropH; y++ {
		for x := 0; x < cropW; x++ {
			cropped.Set(x, y, src.At(cx+x, cy+y))
		}
	}
	return resizeCatmullRom(cropped, targetW, targetH)
}

func insideRounded(x, y, w, h, r, r2 int) bool {
	if r <= 0 {
		return true
	}
	if x < r && y < r {
		dx, dy := r-x, r-y
		return dx*dx+dy*dy <= r2
	}
	if x >= w-r && y < r {
		dx, dy := x-(w-r-1), r-y
		return dx*dx+dy*dy <= r2
	}
	if x < r && y >= h-r {
		dx, dy := r-x, y-(h-r-1)
		return dx*dx+dy*dy <= r2
	}
	if x >= w-r && y >= h-r {
		dx, dy := x-(w-r-1), y-(h-r-1)
		return dx*dx+dy*dy <= r2
	}
	return true
}

func drawCircle(img *image.RGBA, cx, cy, r int, col color.RGBA) {
	r2 := r * r
	b := img.Bounds()
	for y := cy - r; y <= cy+r; y++ {
		if y < b.Min.Y || y >= b.Max.Y {
			continue
		}
		for x := cx - r; x <= cx+r; x++ {
			if x < b.Min.X || x >= b.Max.X {
				continue
			}
			dx, dy := x-cx, y-cy
			if dx*dx+dy*dy <= r2 {
				img.SetRGBA(x, y, col)
			}
		}
	}
}

func blendRGBA(base, overlay color.RGBA, alpha float64) color.RGBA {
	if alpha < 0 {
		alpha = 0
	}
	if alpha > 1 {
		alpha = 1
	}
	inv := 1.0 - alpha
	return color.RGBA{
		R: clampByte(int(float64(base.R)*inv + float64(overlay.R)*alpha)),
		G: clampByte(int(float64(base.G)*inv + float64(overlay.G)*alpha)),
		B: clampByte(int(float64(base.B)*inv + float64(overlay.B)*alpha)),
		A: 255,
	}
}

func drawRoundedRect(img *image.RGBA, x0, y0, w, h, r int, col color.RGBA) {
	if w <= 0 || h <= 0 {
		return
	}
	if r*2 > w {
		r = w / 2
	}
	if r*2 > h {
		r = h / 2
	}
	r2 := r * r
	b := img.Bounds()
	for y := 0; y < h; y++ {
		py := y0 + y
		if py < b.Min.Y || py >= b.Max.Y {
			continue
		}
		for x := 0; x < w; x++ {
			px := x0 + x
			if px < b.Min.X || px >= b.Max.X {
				continue
			}
			if !insideRounded(x, y, w, h, r, r2) {
				continue
			}
			img.SetRGBA(px, py, col)
		}
	}
}

func drawRoundedBorder(img *image.RGBA, x0, y0, w, h, r int, col color.RGBA) {
	if w <= 2 || h <= 2 {
		return
	}
	if r*2 > w {
		r = w / 2
	}
	if r*2 > h {
		r = h / 2
	}
	outerR2 := r * r
	innerR := maxInt(0, r-1)
	innerR2 := innerR * innerR
	b := img.Bounds()
	for y := 0; y < h; y++ {
		py := y0 + y
		if py < b.Min.Y || py >= b.Max.Y {
			continue
		}
		for x := 0; x < w; x++ {
			px := x0 + x
			if px < b.Min.X || px >= b.Max.X {
				continue
			}
			if !insideRounded(x, y, w, h, r, outerR2) {
				continue
			}
			onEdge := x == 0 || y == 0 || x == w-1 || y == h-1 || !insideRounded(x-1, y-1, w-2, h-2, innerR, innerR2)
			if onEdge {
				img.SetRGBA(px, py, col)
			}
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
