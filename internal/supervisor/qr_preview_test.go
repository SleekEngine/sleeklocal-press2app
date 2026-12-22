//go:build windows

package supervisor

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
)

func TestBuildPreviewEnvOmitsCI(t *testing.T) {
	t.Setenv("CI", "true")
	env := buildPreviewEnv(`C:\tmp\expo`, `C:\tmp\metro`, "192.168.1.50")
	for _, kv := range env {
		upper := strings.ToUpper(kv)
		if strings.HasPrefix(upper, "CI=") {
			t.Fatalf("buildPreviewEnv must not include CI env var so live QR Metro Fast Refresh works; found %q", kv)
		}
	}
}

func TestMemoryFootprintHelpers(t *testing.T) {
	selfMB := CurrentProcessMemoryMB()
	if selfMB <= 0 {
		t.Fatalf("CurrentProcessMemoryMB() = %.1f, want > 0", selfMB)
	}
	totalMB := DesktopAndWebViewMemoryMB()
	if totalMB < selfMB {
		t.Fatalf("DesktopAndWebViewMemoryMB() = %.1f < CurrentProcessMemoryMB() = %.1f", totalMB, selfMB)
	}
}

func TestPreviewStartRejectsInvalidAndTraversalSlugs(t *testing.T) {
	paths := config.NewPaths(t.TempDir())
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	pm := NewPreviewManager(paths, nil)
	for _, bad := range []string{"", "../escape", `..\Windows`, "CON", "BAD_SLUG"} {
		st := pm.Start(bad, true)
		if st.Running || st.Phase != "error" || st.LastError == "" {
			t.Fatalf("PreviewManager.Start(%q) expected error state, got %+v", bad, st)
		}
	}
	// Verify no preview-cache or metro-cache directories were created for invalid slugs.
	if entries, err := os.ReadDir(paths.PreviewCacheDir); err == nil && len(entries) > 0 {
		t.Fatalf("expected 0 preview-cache entries after invalid slug attempts, found %d", len(entries))
	}
	_ = filepath.Clean(paths.Home)
}
