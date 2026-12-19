//go:build windows

package supervisor

import (
	"strings"
	"testing"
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
