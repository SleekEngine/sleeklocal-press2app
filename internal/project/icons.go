package project

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/jpeg"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strings"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

// CustomIconInfo describes an uploaded custom app icon stored inside <HOME>\apps\<slug>\assets\source-icon.png.
type CustomIconInfo struct {
	Configured bool   `json:"configured"`
	Path       string `json:"path,omitempty"`
	Width      int    `json:"width,omitempty"`
	Height     int    `json:"height,omitempty"`
	Warning    string `json:"warning,omitempty"`
	DataURL    string `json:"data_url,omitempty"`
}

func (m *Manager) sourceIconPath(slug string) string {
	return filepath.Join(m.appRoot(slug), "assets", "source-icon.png")
}

const (
	MaxCustomIconFileBytes = 15 << 20 // 15 MiB max source icon file size
	MaxCustomIconDimension = 4096     // 4096x4096 max decoded dimension (decompression bomb guard)
)

func decodeSafeIconFile(path string) (image.Image, int, int, error) {
	fi, err := os.Stat(path)
	if err != nil {
		return nil, 0, 0, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Could not open icon file: %v", err), "Choose a readable PNG or JPEG image.", false)
	}
	if fi.IsDir() {
		return nil, 0, 0, ipc.NewError(ipc.CodeInvalidArgument, "Icon path must be an image file, not a directory.", "Select a .png or .jpg file.", false)
	}
	if fi.Size() > MaxCustomIconFileBytes {
		return nil, 0, 0, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Icon file is too large (%d bytes; max 15 MiB).", fi.Size()), "Choose a PNG or JPEG icon under 15 MiB.", false)
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, 0, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Could not open icon file: %v", err), "Choose a readable PNG or JPEG image.", false)
	}
	defer f.Close()

	cfg, _, err := image.DecodeConfig(f)
	if err != nil {
		return nil, 0, 0, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported or corrupt image file: %v", err), "Use a valid PNG or JPG image.", false)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > MaxCustomIconDimension || cfg.Height > MaxCustomIconDimension {
		return nil, 0, 0, ipc.NewError(
			ipc.CodeInvalidArgument,
			fmt.Sprintf("Icon image dimensions (%dx%d) exceed the safe maximum (%dx%d).", cfg.Width, cfg.Height, MaxCustomIconDimension, MaxCustomIconDimension),
			"Upload an icon at or below 4096×4096 (1024×1024 recommended).",
			false,
		)
	}
	if _, err := f.Seek(0, 0); err != nil {
		return nil, 0, 0, err
	}
	img, _, err := image.Decode(f)
	if err != nil {
		return nil, 0, 0, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported or corrupt image file: %v", err), "Use a valid PNG or JPG image.", false)
	}
	b := img.Bounds()
	return img, b.Dx(), b.Dy(), nil
}

// SetCustomIcon validates a local PNG/JPG image, stores a normalized PNG at <HOME>\apps\<slug>\assets\source-icon.png,
// updates app.json, and returns live preview metadata + data URL.
func (m *Manager) SetCustomIcon(slug, sourcePath string, fromAgent ...bool) (CustomIconInfo, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return CustomIconInfo{}, err
	}
	isAgent := len(fromAgent) > 0 && fromAgent[0]
	unlock := m.lockSlug(slug)
	defer unlock()

	if isAgent {
		if err := m.checkAgentAppLockUnlocked(slug, "modified (icon set)"); err != nil {
			return CustomIconInfo{}, err
		}
	}
	proj, err := m.loadUnlocked(slug)
	if err != nil {
		return CustomIconInfo{}, err
	}
	cleanPath := strings.TrimSpace(sourcePath)
	if cleanPath == "" {
		return CustomIconInfo{}, ipc.NewError(ipc.CodeInvalidArgument, "Icon file path cannot be empty.", "Select a .png or .jpg file.", false)
	}
	img, w, h, err := decodeSafeIconFile(cleanPath)
	if err != nil {
		return CustomIconInfo{}, err
	}
	if w < 64 || h < 64 {
		return CustomIconInfo{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Icon image (%dx%d) is too small.", w, h), "Upload at least a 256×256 image (1024×1024 recommended for App Store).", false)
	}

	var warning string
	if w < 256 || h < 256 {
		warning = fmt.Sprintf("Uploaded icon is %dx%d (below 256×256). App Store & Play Store recommend 1024×1024 for crisp results.", w, h)
	} else if w < 1024 || h < 1024 {
		warning = fmt.Sprintf("Uploaded icon is %dx%d — upscaling to 1024×1024 on export. For sharpest store icons, upload 1024×1024.", w, h)
	}

	destPath := m.sourceIconPath(slug)
	if err := os.MkdirAll(filepath.Dir(destPath), 0o700); err != nil {
		return CustomIconInfo{}, err
	}
	tmpPath := destPath + ".tmp"
	outFile, err := os.Create(tmpPath)
	if err != nil {
		return CustomIconInfo{}, err
	}
	if err := png.Encode(outFile, img); err != nil {
		_ = outFile.Close()
		_ = os.Remove(tmpPath)
		return CustomIconInfo{}, err
	}
	if err := outFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		return CustomIconInfo{}, err
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return CustomIconInfo{}, err
	}

	proj.Publish.CustomIconPath = "assets/source-icon.png"
	if err := m.saveUnlocked(proj); err != nil {
		return CustomIconInfo{}, err
	}

	previewDataURL, _ := encodePreviewDataURL(img, 192)
	return CustomIconInfo{
		Configured: true,
		Path:       destPath,
		Width:      w,
		Height:     h,
		Warning:    warning,
		DataURL:    previewDataURL,
	}, nil
}

// GetCustomIcon returns the currently configured custom icon info + data URL for live preview.
func (m *Manager) GetCustomIcon(slug string) (CustomIconInfo, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return CustomIconInfo{}, err
	}
	destPath := m.sourceIconPath(slug)
	if _, err := os.Stat(destPath); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return CustomIconInfo{Configured: false}, nil
		}
		return CustomIconInfo{}, err
	}
	img, w, h, err := decodeSafeIconFile(destPath)
	if err != nil {
		return CustomIconInfo{Configured: false}, nil
	}
	var warning string
	if w < 1024 || h < 1024 {
		warning = fmt.Sprintf("Uploaded icon is %dx%d (1024×1024 recommended).", w, h)
	}
	previewDataURL, _ := encodePreviewDataURL(img, 192)
	return CustomIconInfo{
		Configured: true,
		Path:       destPath,
		Width:      w,
		Height:     h,
		Warning:    warning,
		DataURL:    previewDataURL,
	}, nil
}

// ClearCustomIcon removes a project's uploaded source icon and reverts to the generated branded monogram icon.
func (m *Manager) ClearCustomIcon(slug string, fromAgent ...bool) error {
	if err := config.ValidateSlug(slug); err != nil {
		return err
	}
	isAgent := len(fromAgent) > 0 && fromAgent[0]
	unlock := m.lockSlug(slug)
	defer unlock()

	if isAgent {
		if err := m.checkAgentAppLockUnlocked(slug, "modified (icon cleared)"); err != nil {
			return err
		}
	}
	proj, err := m.loadUnlocked(slug)
	if err != nil {
		return err
	}
	_ = os.Remove(m.sourceIconPath(slug))
	proj.Publish.CustomIconPath = ""
	return m.saveUnlocked(proj)
}

func (m *Manager) loadSourceIcon(slug string) image.Image {
	img, _, _, err := decodeSafeIconFile(m.sourceIconPath(slug))
	if err != nil {
		return nil
	}
	return img
}

// GenerateStoreIcons produces Apple- and Google-Play-compliant resized PNG assets in pure Go:
//   - icon.png: 1024x1024 strictly opaque (A=255 on every pixel; Apple rejects transparent icons!)
//   - adaptive-icon.png: 1024x1024 with foreground centered inside Android's 66% safe zone over splashBG
//   - splash-icon.png: 512x512 centered splash icon
//   - splash.png: 640x1136 splash screen with centered icon over splashBG
//   - favicon.png: 48x48 web favicon
func GenerateStoreIcons(src image.Image, assetsDir string, splashBG, accent color.RGBA) ([]string, error) {
	if err := os.MkdirAll(assetsDir, 0o755); err != nil {
		return nil, err
	}
	if src == nil {
		src = generateDefaultBrandedIcon(1024, splashBG, accent)
	}

	// 1. Center-crop source to square so non-square uploads never stretch awkwardly.
	squareSrc := centerCropSquare(src)

	// 2. assets/icon.png — 1024x1024 strictly opaque RGB (composited over splashBG with A=255 everywhere!)
	icon1024 := resizeCatmullRom(squareSrc, 1024, 1024)
	opaqueIcon := flattenOpaque(icon1024, splashBG)
	if err := encodeOpaquePNG(filepath.Join(assetsDir, "icon.png"), opaqueIcon); err != nil {
		return nil, err
	}

	// 3. assets/adaptive-icon.png — 1024x1024 centered inside Android's 66% safe zone (676x676) over splashBG
	adaptive := image.NewRGBA(image.Rect(0, 0, 1024, 1024))
	fillSolidRGBA(adaptive, color.RGBA{R: splashBG.R, G: splashBG.G, B: splashBG.B, A: 255})
	safeSize := 676
	safeResized := resizeCatmullRom(squareSrc, safeSize, safeSize)
	offset := (1024 - safeSize) / 2
	compositeOver(adaptive, safeResized, offset, offset)
	if err := encodePNGFile(filepath.Join(assetsDir, "adaptive-icon.png"), adaptive); err != nil {
		return nil, err
	}

	// 4. assets/splash-icon.png — 512x512
	splashIcon512 := resizeCatmullRom(squareSrc, 512, 512)
	if err := encodePNGFile(filepath.Join(assetsDir, "splash-icon.png"), splashIcon512); err != nil {
		return nil, err
	}

	// 5. assets/splash.png — 640x1136 launch splash with centered 240x240 icon over splashBG
	splashScreen := image.NewRGBA(image.Rect(0, 0, 640, 1136))
	fillSolidRGBA(splashScreen, color.RGBA{R: splashBG.R, G: splashBG.G, B: splashBG.B, A: 255})
	splashMark := resizeCatmullRom(squareSrc, 240, 240)
	compositeOver(splashScreen, splashMark, (640-240)/2, (1136-240)/2)
	if err := encodePNGFile(filepath.Join(assetsDir, "splash.png"), splashScreen); err != nil {
		return nil, err
	}

	// 6. assets/favicon.png — 48x48 opaque
	fav48 := flattenOpaque(resizeCatmullRom(squareSrc, 48, 48), splashBG)
	if err := encodeOpaquePNG(filepath.Join(assetsDir, "favicon.png"), fav48); err != nil {
		return nil, err
	}

	return []string{
		"assets/icon.png",
		"assets/adaptive-icon.png",
		"assets/splash-icon.png",
		"assets/splash.png",
		"assets/favicon.png",
	}, nil
}

// VerifyPNGFullyOpaque checks that an image on disk has exact dimensions (w x h) and zero transparent pixels.
func VerifyPNGFullyOpaque(path string, expectedW, expectedH int) (bool, int, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return false, 0, 0, err
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil {
		return false, 0, 0, err
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if (expectedW > 0 && w != expectedW) || (expectedH > 0 && h != expectedH) {
		return false, w, h, nil
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			_, _, _, a := img.At(x, y).RGBA()
			if a != 0xffff {
				return false, w, h, nil
			}
		}
	}
	return true, w, h, nil
}

func generateDefaultBrandedIcon(size int, bg, accent color.RGBA) *image.RGBA {
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	cx, cy := size/2, size/2
	rOuter := size * 33 / 100
	rInner := size * 18 / 100
	r2Outer := rOuter * rOuter
	r2Inner := rInner * rInner

	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			dx, dy := x-cx, y-cy
			d2 := dx*dx + dy*dy
			if d2 <= r2Outer && d2 >= r2Inner {
				img.SetRGBA(x, y, color.RGBA{R: accent.R, G: accent.G, B: accent.B, A: 255})
			} else if d2 < r2Inner {
				img.SetRGBA(x, y, color.RGBA{
					R: clampByte(int(bg.R) + int(accent.R)/3),
					G: clampByte(int(bg.G) + int(accent.G)/3),
					B: clampByte(int(bg.B) + int(accent.B)/3),
					A: 255,
				})
			} else {
				img.SetRGBA(x, y, color.RGBA{R: bg.R, G: bg.G, B: bg.B, A: 255})
			}
		}
	}
	return img
}

func centerCropSquare(src image.Image) *image.NRGBA {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	side := w
	if h < side {
		side = h
	}
	sx := b.Min.X + (w-side)/2
	sy := b.Min.Y + (h-side)/2
	dst := image.NewNRGBA(image.Rect(0, 0, side, side))
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			dst.Set(x, y, color.NRGBAModel.Convert(src.At(sx+x, sy+y)))
		}
	}
	return dst
}

// resizeCatmullRom performs pure-Go bicubic Catmull-Rom resampling for crisp app icons without CGO.
func resizeCatmullRom(src *image.NRGBA, dstW, dstH int) *image.NRGBA {
	if dstW <= 0 || dstH <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, maxInt(1, dstW), maxInt(1, dstH)))
	}
	if src == nil {
		return image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	}
	srcW := src.Bounds().Dx()
	srcH := src.Bounds().Dy()
	if srcW <= 0 || srcH <= 0 {
		return image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	}
	if srcW == dstW && srcH == dstH {
		cp := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
		copy(cp.Pix, src.Pix)
		return cp
	}

	// Horizontal pass in premultiplied alpha space: srcW x srcH -> dstW x srcH
	tmp := make([]float64, dstW*srcH*4)
	scaleX := float64(srcW) / float64(dstW)
	for x := 0; x < dstW; x++ {
		srcX := (float64(x)+0.5)*scaleX - 0.5
		ix := int(math.Floor(srcX))
		fx := srcX - float64(ix)
		var wx [4]float64
		var xs [4]int
		for k := -1; k <= 2; k++ {
			wx[k+1] = catmullRomWeight(float64(k) - fx)
			xs[k+1] = clampInt(ix+k, 0, srcW-1)
		}
		for y := 0; y < srcH; y++ {
			var r, g, b, a float64
			for k := 0; k < 4; k++ {
				off := y*src.Stride + xs[k]*4
				w := wx[k]
				sa := float64(src.Pix[off+3]) / 255.0
				wa := w * sa
				r += float64(src.Pix[off+0]) * wa
				g += float64(src.Pix[off+1]) * wa
				b += float64(src.Pix[off+2]) * wa
				a += sa * w
			}
			dOff := (y*dstW + x) * 4
			tmp[dOff+0] = r
			tmp[dOff+1] = g
			tmp[dOff+2] = b
			tmp[dOff+3] = a
		}
	}

	// Vertical pass in premultiplied alpha space, then un-premultiply cleanly -> dstW x dstH
	dst := image.NewNRGBA(image.Rect(0, 0, dstW, dstH))
	scaleY := float64(srcH) / float64(dstH)
	for y := 0; y < dstH; y++ {
		srcY := (float64(y)+0.5)*scaleY - 0.5
		iy := int(math.Floor(srcY))
		fy := srcY - float64(iy)
		var wy [4]float64
		var ys [4]int
		for k := -1; k <= 2; k++ {
			wy[k+1] = catmullRomWeight(float64(k) - fy)
			ys[k+1] = clampInt(iy+k, 0, srcH-1)
		}
		for x := 0; x < dstW; x++ {
			var r, g, b, a float64
			for k := 0; k < 4; k++ {
				off := (ys[k]*dstW + x) * 4
				w := wy[k]
				r += tmp[off+0] * w
				g += tmp[off+1] * w
				b += tmp[off+2] * w
				a += tmp[off+3] * w
			}
			dOff := y*dst.Stride + x*4
			if a <= 1e-6 {
				dst.Pix[dOff+0] = 0
				dst.Pix[dOff+1] = 0
				dst.Pix[dOff+2] = 0
				dst.Pix[dOff+3] = 0
				continue
			}
			clampedA := a
			if clampedA > 1.0 {
				clampedA = 1.0
			}
			dst.Pix[dOff+0] = clampByte(int(math.Round(r / a)))
			dst.Pix[dOff+1] = clampByte(int(math.Round(g / a)))
			dst.Pix[dOff+2] = clampByte(int(math.Round(b / a)))
			dst.Pix[dOff+3] = clampByte(int(math.Round(clampedA * 255.0)))
		}
	}
	return dst
}

func catmullRomWeight(t float64) float64 {
	x := math.Abs(t)
	if x < 1.0 {
		return 1.5*x*x*x - 2.5*x*x + 1.0
	}
	if x < 2.0 {
		return -0.5*x*x*x + 2.5*x*x - 4.0*x + 2.0
	}
	return 0.0
}

// flattenOpaque composites src over an opaque background color and guarantees A=255 on every pixel.
func flattenOpaque(src *image.NRGBA, bg color.RGBA) *image.RGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			off := y*src.Stride + x*4
			sr := int(src.Pix[off+0])
			sg := int(src.Pix[off+1])
			sb := int(src.Pix[off+2])
			sa := int(src.Pix[off+3])
			inv := 255 - sa
			r := (sr*sa + int(bg.R)*inv + 127) / 255
			g := (sg*sa + int(bg.G)*inv + 127) / 255
			b := (sb*sa + int(bg.B)*inv + 127) / 255
			dOff := y*dst.Stride + x*4
			dst.Pix[dOff+0] = clampByte(r)
			dst.Pix[dOff+1] = clampByte(g)
			dst.Pix[dOff+2] = clampByte(b)
			dst.Pix[dOff+3] = 255
		}
	}
	return dst
}

func fillSolidRGBA(dst *image.RGBA, col color.RGBA) {
	w, h := dst.Bounds().Dx(), dst.Bounds().Dy()
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			off := y*dst.Stride + x*4
			dst.Pix[off+0] = col.R
			dst.Pix[off+1] = col.G
			dst.Pix[off+2] = col.B
			dst.Pix[off+3] = col.A
		}
	}
}

func compositeOver(dst *image.RGBA, src *image.NRGBA, dx, dy int) {
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	dw, dh := dst.Bounds().Dx(), dst.Bounds().Dy()
	for y := 0; y < sh; y++ {
		ty := dy + y
		if ty < 0 || ty >= dh {
			continue
		}
		for x := 0; x < sw; x++ {
			tx := dx + x
			if tx < 0 || tx >= dw {
				continue
			}
			sOff := y*src.Stride + x*4
			dOff := ty*dst.Stride + tx*4
			sa := int(src.Pix[sOff+3])
			inv := 255 - sa
			dst.Pix[dOff+0] = clampByte((int(src.Pix[sOff+0])*sa + int(dst.Pix[dOff+0])*inv + 127) / 255)
			dst.Pix[dOff+1] = clampByte((int(src.Pix[sOff+1])*sa + int(dst.Pix[dOff+1])*inv + 127) / 255)
			dst.Pix[dOff+2] = clampByte((int(src.Pix[sOff+2])*sa + int(dst.Pix[dOff+2])*inv + 127) / 255)
			dst.Pix[dOff+3] = 255
		}
	}
}

// opaqueImage wraps *image.RGBA so Go's image/png encoder writes an RGB (color type 2, zero alpha channel!) PNG!
type opaqueImage struct {
	*image.RGBA
}

func (o opaqueImage) Opaque() bool { return true }

func encodeOpaquePNG(outPath string, img *image.RGBA) error {
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, opaqueImage{RGBA: img})
}

func encodePNGFile(outPath string, img image.Image) error {
	f, err := os.Create(outPath)
	if err != nil {
		return err
	}
	defer f.Close()
	return png.Encode(f, img)
}

func encodePreviewDataURL(img image.Image, size int) (string, error) {
	sq := centerCropSquare(img)
	thumb := resizeCatmullRom(sq, size, size)
	var buf bytes.Buffer
	if err := png.Encode(&buf, thumb); err != nil {
		return "", err
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

func clampByte(v int) uint8 {
	if v < 0 {
		return 0
	}
	if v > 255 {
		return 255
	}
	return uint8(v)
}
