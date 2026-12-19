package project

import (
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestCustomIconUploadOpaque1024ExportAndScreenshots(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	proj, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "icon-demo",
		Name:       "Icon Demo",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if err != nil {
		t.Fatalf("Create: %v", err)
	}

	// Create a 512x512 source PNG WITH transparent corners (alpha=0) to prove Apple opaque flattening works!
	srcPath := filepath.Join(tmp, "upload-source.png")
	srcImg := image.NewNRGBA(image.Rect(0, 0, 512, 512))
	for y := 0; y < 512; y++ {
		for x := 0; x < 512; x++ {
			if x >= 80 && x < 432 && y >= 80 && y < 432 {
				srcImg.SetNRGBA(x, y, color.NRGBA{R: 14, G: 165, B: 233, A: 255})
			} else {
				srcImg.SetNRGBA(x, y, color.NRGBA{R: 0, G: 0, B: 0, A: 0}) // transparent!
			}
		}
	}
	f, err := os.Create(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := png.Encode(f, srcImg); err != nil {
		t.Fatal(err)
	}
	_ = f.Close()

	// 1. Upload custom icon via SetCustomIcon
	info, err := mgr.SetCustomIcon(proj.Slug, srcPath)
	if err != nil {
		t.Fatalf("SetCustomIcon: %v", err)
	}
	if !info.Configured || info.Width != 512 || info.Height != 512 || !strings.HasPrefix(info.DataURL, "data:image/png;base64,") {
		t.Fatalf("unexpected CustomIconInfo: %+v", info)
	}
	if info.Warning == "" {
		t.Fatal("expected upscaling warning for 512x512 icon (<1024x1024)")
	}

	// 2. Export Expo project and verify ALL resized icons!
	exportDir := filepath.Join(tmp, "out-expo")
	res, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:       proj.Slug,
		OutputDir:  exportDir,
		IncludeCI:  false,
		IncludeEAS: false,
	})
	if err != nil {
		t.Fatalf("ExportExpoProject: %v", err)
	}
	if len(res.FilesWritten) == 0 {
		t.Fatal("expected files written")
	}

	// assets/icon.png MUST be 1024x1024 strictly OPAQUE (zero alpha transparency!)
	ok, w, h, err := VerifyPNGFullyOpaque(filepath.Join(exportDir, "assets", "icon.png"), 1024, 1024)
	if err != nil || !ok {
		t.Fatalf("expected 1024x1024 strictly opaque icon.png, got ok=%v %dx%d err=%v", ok, w, h, err)
	}

	// Verify adaptive-icon.png (1024x1024), splash-icon.png (512x512), favicon.png (48x48)
	expectDims := map[string][2]int{
		"adaptive-icon.png": {1024, 1024},
		"splash-icon.png":   {512, 512},
		"favicon.png":       {48, 48},
	}
	for fname, want := range expectDims {
		fp := filepath.Join(exportDir, "assets", fname)
		file, err := os.Open(fp)
		if err != nil {
			t.Fatalf("open %s: %v", fname, err)
		}
		cfg, err := png.DecodeConfig(file)
		_ = file.Close()
		if err != nil {
			t.Fatalf("decode %s: %v", fname, err)
		}
		if cfg.Width != want[0] || cfg.Height != want[1] {
			t.Fatalf("%s dimensions = %dx%d, want %dx%d", fname, cfg.Width, cfg.Height, want[0], want[1])
		}
	}

	// 3. Test headless MCP app_screenshot & 1-click Store Screenshot Pack export
	shot, err := mgr.CaptureScreenScreenshot(proj.Slug, "home", "dark", filepath.Join(tmp, "shots"), 430, 932)
	if err != nil {
		t.Fatalf("CaptureScreenScreenshot: %v", err)
	}
	if shot.Width != 430 || shot.Height != 932 || shot.SizeBytes == 0 {
		t.Fatalf("unexpected screenshot result: %+v", shot)
	}

	pack, err := mgr.ExportStoreScreenshotPack(proj.Slug, "light")
	if err != nil {
		t.Fatalf("ExportStoreScreenshotPack: %v", err)
	}
	if len(pack.Files) == 0 || !strings.Contains(pack.OutputDir, "store-screenshots") {
		t.Fatalf("unexpected store screenshot pack: %+v", pack)
	}

	var foundApple69, foundPlayPhone, foundPlayFeature bool
	for _, f := range pack.Files {
		ok, w, h, vErr := VerifyPNGFullyOpaque(f.Path, f.Width, f.Height)
		if vErr != nil || !ok {
			t.Fatalf("store screenshot %s (%dx%d) failed opaque check: ok=%v actual=%dx%d err=%v", f.Path, f.Width, f.Height, ok, w, h, vErr)
		}
		// Verify PNG color type byte (byte 25 in IHDR chunk) is 2 (Truecolor 24-bit RGB, zero alpha channel!)
		raw, rErr := os.ReadFile(f.Path)
		if rErr != nil || len(raw) < 26 {
			t.Fatalf("read PNG header %s: %v", f.Path, rErr)
		}
		if raw[25] != 2 {
			t.Fatalf("expected 24-bit RGB PNG (color type 2) for %s, got color type %d", f.Path, raw[25])
		}
		switch {
		case f.Width == 1320 && f.Height == 2868 && f.Format == "apple_6_9":
			foundApple69 = true
		case f.Width == 1080 && f.Height == 1920 && f.Format == "google_play_phone":
			foundPlayPhone = true
		case f.Width == 1024 && f.Height == 500 && f.Format == "google_play_feature":
			foundPlayFeature = true
		}
	}
	if !foundApple69 || !foundPlayPhone || !foundPlayFeature {
		t.Fatalf("expected all 3 official 2026 store formats (apple_6_9 1320x2868=%v, google_play_phone 1080x1920=%v, google_play_feature 1024x500=%v), got %+v",
			foundApple69, foundPlayPhone, foundPlayFeature, pack.Files)
	}

	// 4. Test DeleteSnapshot
	snaps, _ := mgr.ListSnapshots(proj.Slug)
	if len(snaps) == 0 {
		t.Fatal("expected initial snapshot")
	}
	if err := mgr.DeleteSnapshot(proj.Slug, snaps[0].ID); err != nil {
		t.Fatalf("DeleteSnapshot: %v", err)
	}
}
