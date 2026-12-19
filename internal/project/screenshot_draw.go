package project

import (
	"bytes"
	_ "embed"
	"image"
	"image/color"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"math"
	"strings"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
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
