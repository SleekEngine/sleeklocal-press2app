package project

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func makeTinyPNGBytes(t *testing.T) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			img.Set(x, y, color.RGBA{R: 37, G: 99, B: 235, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	return buf.Bytes()
}

func TestProjectMediaImportListDeleteAndExportBundling(t *testing.T) {
	home := t.TempDir()
	mgr := NewManager(filepath.Join(home, "apps"), filepath.Join(home, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Name:       "Media Test App",
		Slug:       "media-test",
		StarterKit: "modern-shop",
		SourceMode: "offline_demo",
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	// Write a valid PNG and a fake HTML-as-PNG
	validPNG := filepath.Join(home, "Hero Banner.png")
	if err := os.WriteFile(validPNG, makeTinyPNGBytes(t), 0o600); err != nil {
		t.Fatalf("write png: %v", err)
	}
	fakePNG := filepath.Join(home, "evil.png")
	if err := os.WriteFile(fakePNG, []byte("<html><script>alert(1)</script></html>"), 0o600); err != nil {
		t.Fatalf("write fake png: %v", err)
	}
	svgFile := filepath.Join(home, "icon.svg")
	if err := os.WriteFile(svgFile, []byte("<svg></svg>"), 0o600); err != nil {
		t.Fatalf("write svg: %v", err)
	}

	if _, err := mgr.ImportProjectMedia(proj.Slug, fakePNG); err == nil {
		t.Fatalf("expected spoofed HTML-as-PNG to be rejected")
	}
	if _, err := mgr.ImportProjectMedia(proj.Slug, svgFile); err == nil {
		t.Fatalf("expected SVG upload to be rejected")
	}

	item1, err := mgr.ImportProjectMedia(proj.Slug, validPNG)
	if err != nil {
		t.Fatalf("import valid png: %v", err)
	}
	if item1.Filename != "hero-banner.png" || item1.AssetRef != "local-asset:hero-banner.png" {
		t.Fatalf("unexpected imported media item: %+v", item1)
	}
	if !strings.HasPrefix(item1.DataURL, "data:image/png;base64,") {
		t.Fatalf("expected png data url, got %q", item1.DataURL[:minInt(30, len(item1.DataURL))])
	}

	// Importing same filename again must not clobber item1
	item2, err := mgr.ImportProjectMedia(proj.Slug, validPNG)
	if err != nil {
		t.Fatalf("second import failed: %v", err)
	}
	if item2.Filename == item1.Filename {
		t.Fatalf("expected collision-safe filename on second import, got duplicate %q", item2.Filename)
	}

	listed, err := mgr.ListProjectMedia(proj.Slug)
	if err != nil || len(listed) != 2 {
		t.Fatalf("expected 2 listed media items, got %d (err=%v)", len(listed), err)
	}

	// Assign uploaded local-asset to hero block and export Expo project
	for i := range proj.Screens[0].Blocks {
		if proj.Screens[0].Blocks[i].Type == "hero_slider" {
			if proj.Screens[0].Blocks[i].Props == nil {
				proj.Screens[0].Blocks[i].Props = map[string]any{}
			}
			proj.Screens[0].Blocks[i].Props["image_url"] = item1.AssetRef
			proj.Screens[0].Blocks[i].Props["image_fit"] = "contain"
			proj.Screens[0].Blocks[i].Props["image_focal"] = "top"
		}
	}
	if err := mgr.Save(proj); err != nil {
		t.Fatalf("save project: %v", err)
	}

	exportDir := filepath.Join(home, "exports", "media-test-expo")
	res, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      proj.Slug,
		OutputDir: exportDir,
	})
	if err != nil {
		t.Fatalf("export expo: %v", err)
	}
	exportedImg := filepath.Join(res.OutputDir, "assets", "media", item1.Filename)
	if _, err := os.Stat(exportedImg); err != nil {
		t.Fatalf("expected exported uploaded image at %s: %v", exportedImg, err)
	}
	studioPhotosRaw, err := os.ReadFile(filepath.Join(res.OutputDir, "src", "core", "utils", "studioPhotos.ts"))
	if err != nil {
		t.Fatalf("read studioPhotos.ts: %v", err)
	}
	if !strings.Contains(string(studioPhotosRaw), `"local-asset:hero-banner.png": require("../../../assets/media/hero-banner.png")`) {
		t.Fatalf("studioPhotos.ts missing local-asset require entry:\n%s", string(studioPhotosRaw))
	}
	if !strings.Contains(string(studioPhotosRaw), `"modern-shop": require("../../../assets/studio/studio-commerce-hero.jpg")`) {
		t.Fatalf("studioPhotos.ts missing referenced commerce starter studio photo entry:\n%s", string(studioPhotosRaw))
	}
	if strings.Contains(string(studioPhotosRaw), `studio-realestate.jpg`) {
		t.Fatalf("studioPhotos.ts should exclude unreferenced studio-realestate.jpg")
	}

	// Traversal delete must fail
	if err := mgr.DeleteProjectMedia(proj.Slug, "../source-icon.png"); err == nil {
		t.Fatalf("expected path traversal delete to fail")
	}
	if err := mgr.DeleteProjectMedia(proj.Slug, item2.Filename); err != nil {
		t.Fatalf("delete valid media failed: %v", err)
	}
	listedAfter, err := mgr.ListProjectMedia(proj.Slug)
	if err != nil || len(listedAfter) != 1 {
		t.Fatalf("expected 1 media item after delete, got %d (err=%v)", len(listedAfter), err)
	}
}

func TestImportProjectMediaRejectsDecompressionBombBeforeDisk(t *testing.T) {
	home := t.TempDir()
	mgr := NewManager(filepath.Join(home, "apps"), filepath.Join(home, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Name:       "Bomb Guard App",
		Slug:       "bomb-guard",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("create project: %v", err)
	}

	// Create a valid but tiny compressed 10000x10000 paletted PNG (well under 4 MiB on disk, 100 MP decoded).
	pal := color.Palette{color.RGBA{R: 0, G: 0, B: 0, A: 255}}
	hugeImg := image.NewPaletted(image.Rect(0, 0, 10000, 10000), pal)
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, hugeImg); err != nil {
		t.Fatalf("encode 10000x10000 png: %v", err)
	}
	bombPath := filepath.Join(home, "bomb.png")
	if err := os.WriteFile(bombPath, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := mgr.ImportProjectMedia(proj.Slug, bombPath); err == nil {
		t.Fatal("expected 10000x10000 decompression bomb PNG to be rejected")
	}

	// Verify zero files were written to assets/media/ on disk.
	entries, readErr := os.ReadDir(mgr.projectMediaDir(proj.Slug))
	if readErr == nil && len(entries) > 0 {
		t.Fatalf("expected 0 media files written to disk for rejected bomb image, found %d", len(entries))
	}
}

func TestMediaTransparentPNGThumbnailCompositesOverWhite(t *testing.T) {
	// 600x600 transparent PNG with a small opaque dot at center forces JPEG preview resize (>480px).
	img := image.NewNRGBA(image.Rect(0, 0, 600, 600))
	for y := 280; y < 320; y++ {
		for x := 280; x < 320; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 20, G: 80, B: 220, A: 255})
		}
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("encode transparent png: %v", err)
	}
	dataURL := buildMediaPreviewDataURL(buf.Bytes(), "image/png")
	if !strings.HasPrefix(dataURL, "data:image/jpeg;base64,") {
		// If raw PNG was already smaller than JPEG, still test resizeNearestOrCatmull directly below.
		resized := resizeNearestOrCatmull(img, 480, 480)
		c := resized.RGBAAt(4, 4)
		if c.R < 250 || c.G < 250 || c.B < 250 {
			t.Fatalf("expected transparent corner to composite over white, got RGBA(%d,%d,%d,%d)", c.R, c.G, c.B, c.A)
		}
		return
	}
	b64 := strings.TrimPrefix(dataURL, "data:image/jpeg;base64,")
	jpgBytes, err := base64.StdEncoding.DecodeString(b64)
	if err != nil {
		t.Fatalf("decode preview jpeg base64: %v", err)
	}
	dec, err := jpeg.Decode(bytes.NewReader(jpgBytes))
	if err != nil {
		t.Fatalf("decode preview jpeg: %v", err)
	}
	r, g, b, _ := dec.At(4, 4).RGBA()
	if (r>>8) < 245 || (g>>8) < 245 || (b>>8) < 245 {
		t.Fatalf("expected white-backed JPEG corner, got RGB(%d,%d,%d)", r>>8, g>>8, b>>8)
	}
}
