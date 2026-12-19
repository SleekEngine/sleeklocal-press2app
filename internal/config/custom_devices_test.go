package config

import (
	"path/filepath"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestCustomDevicesConfigRoundTrip(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.toml")
	in := DefaultGlobalConfig()
	in.CustomDevices = []ipc.CustomDevice{
		{
			ID:           "custom-fold",
			Label:        "Pocket Fold",
			ShortLabel:   "Fold",
			Group:        "Custom",
			Width:        360,
			Height:       780,
			DPR:          "3x",
			Unit:         "dp",
			FrameStyle:   "punch-hole",
			CornerRadius: 28,
			Custom:       true,
		},
		{
			ID:     "clamp-check",
			Label:  "Huge Device",
			Width:  9999,
			Height: 100,
		},
	}

	if err := WriteGlobalConfig(cfgPath, in); err != nil {
		t.Fatalf("WriteGlobalConfig failed: %v", err)
	}

	loaded, err := LoadOrCreateGlobalConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadGlobalConfig failed: %v", err)
	}
	if len(loaded.CustomDevices) != 2 {
		t.Fatalf("expected 2 custom devices, got %d", len(loaded.CustomDevices))
	}
	if loaded.CustomDevices[0].Label != "Pocket Fold" || loaded.CustomDevices[0].Width != 360 || loaded.CustomDevices[0].Height != 780 {
		t.Errorf("unexpected first device: %+v", loaded.CustomDevices[0])
	}
	if loaded.CustomDevices[1].Width != 1200 || loaded.CustomDevices[1].Height != 480 {
		t.Errorf("expected clamped dimensions 1200x480, got %dx%d", loaded.CustomDevices[1].Width, loaded.CustomDevices[1].Height)
	}
}
