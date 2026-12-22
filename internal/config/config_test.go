package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSlugValidationAndSlugify(t *testing.T) {
	valid := []string{"my-shop", "daily-news", "a1", "boutique-fashion-2026"}
	for _, s := range valid {
		if err := ValidateSlug(s); err != nil {
			t.Fatalf("expected valid slug %q, got %v", s, err)
		}
	}
	invalid := []string{"", "a", "MyShop", "1shop", "shop-", "con", "nul", "admin", "bad_slug"}
	for _, s := range invalid {
		if err := ValidateSlug(s); err == nil {
			t.Fatalf("expected invalid slug %q to fail", s)
		}
	}
	if got := Slugify("https://My-Store.test/shop"); got != "my-store" {
		t.Fatalf("Slugify mismatch: got %q", got)
	}
	for raw, want := range map[string]string{
		"Café Élégant": "cafe-elegant",
		"Über Shop":    "uber-shop",
		"Crème Brûlée": "creme-brulee",
	} {
		if got := Slugify(raw); got != want {
			t.Fatalf("Slugify(%q) = %q, want %q", raw, got, want)
		}
	}
}

// Regression test for Slugify MUST always produce a slug that passes ValidateSlug,
// including 40+ char digit-leading inputs discovered via fuzzing.
func TestSlugifyAlwaysPassesValidateSlug(t *testing.T) {
	cases := []string{
		"0000000000000000000000000000000000000000",
		"247-global-electronics-wholesale-store",
		"0",
		"a",
		"",
		"---",
		"!!!@@@###",
		"con",
		"nul",
		"com1",
		"admin",
		"default",
		"1" + strings.Repeat("a", 31) + "-b",
		"https://9999999999999999999999999999999999999999.example.com/shop?x=1",
		"日本語ストア名",
		"00000000000000000000000000000000-trailing",
	}
	for _, raw := range cases {
		slug := Slugify(raw)
		if err := ValidateSlug(slug); err != nil {
			t.Fatalf("Slugify(%q) = %q (len=%d) failed ValidateSlug: %v", raw, slug, len(slug), err)
		}
	}
}

func TestHomePointerAndPaths(t *testing.T) {
	t.Setenv("SLPRESS2APP_HOME", "")
	tmp := t.TempDir()
	ptrPath := filepath.Join(tmp, "home.toml")
	old := PointerFilePathOverride
	PointerFilePathOverride = ptrPath
	defer func() { PointerFilePathOverride = old }()

	homeDir := filepath.Join(tmp, "press2app-home")
	if _, err := WriteHomePointer(homeDir); err != nil {
		t.Fatalf("WriteHomePointer: %v", err)
	}
	res, err := ResolveHome(false)
	if err != nil {
		t.Fatalf("ResolveHome: %v", err)
	}
	if filepath.Clean(res.Home) != filepath.Clean(homeDir) {
		t.Fatalf("resolved home %q != %q", res.Home, homeDir)
	}

	paths := NewPaths(res.Home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs: %v", err)
	}
	cfg, err := LoadOrCreateGlobalConfig(paths.ConfigFile)
	if err != nil {
		t.Fatalf("LoadOrCreateGlobalConfig: %v", err)
	}
	if cfg.Theme != "light" {
		t.Fatalf("expected default theme light, got %q", cfg.Theme)
	}
}

// Regression test for corrupted config.toml is auto-quarantined and replaced with calm defaults.
func TestLoadOrCreateGlobalConfigQuarantinesCorruptTOML(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.toml")
	garbage := "[[[broken = === \xff\x00"
	if err := os.WriteFile(cfgPath, []byte(garbage), 0o600); err != nil {
		t.Fatal(err)
	}

	cfg, err := LoadOrCreateGlobalConfig(cfgPath)
	if err != nil {
		t.Fatalf("LoadOrCreateGlobalConfig failed on corrupt TOML: %v", err)
	}
	if cfg.Theme != "light" || cfg.UpdateChannel != "stable" {
		t.Fatalf("expected calm defaults after recovery, got %+v", cfg)
	}

	// Verify corrupt original was quarantined to config.toml.corrupt-*.
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	foundQuarantine := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "config.toml.corrupt-") {
			foundQuarantine = true
			raw, rErr := os.ReadFile(filepath.Join(dir, e.Name()))
			if rErr != nil || string(raw) != garbage {
				t.Fatalf("quarantined config content mismatch: err=%v got=%q", rErr, string(raw))
			}
		}
	}
	if !foundQuarantine {
		t.Fatalf("expected config.toml.corrupt-* quarantine file in %s", dir)
	}

	// Subsequent reload must succeed cleanly without re-quarantining.
	cfg2, err := LoadOrCreateGlobalConfig(cfgPath)
	if err != nil || cfg2.Theme != "light" {
		t.Fatalf("reload after recovery failed: cfg=%+v err=%v", cfg2, err)
	}
}

func TestValidateHomePathGuards(t *testing.T) {
	// Reject drive roots & protected OS/user directories.
	for _, bad := range []string{`C:\`, `D:\`, `C:\Windows`, `C:\Program Files`, `C:\Program Files (x86)`} {
		if err := ValidateHomePath(bad); err == nil {
			t.Fatalf("expected ValidateHomePath(%q) to fail", bad)
		}
	}
	if up := os.Getenv("USERPROFILE"); up != "" {
		for _, bad := range []string{up, filepath.Join(up, "Desktop"), filepath.Join(up, "Documents"), filepath.Join(up, "Downloads")} {
			if err := ValidateHomePath(bad); err == nil {
				t.Fatalf("expected ValidateHomePath(%q) to fail", bad)
			}
		}
	}

	// Reject pre-existing non-empty directory without config.toml.
	nonEmpty := t.TempDir()
	if err := os.WriteFile(filepath.Join(nonEmpty, "family-photos.txt"), []byte("keep"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ValidateHomePath(nonEmpty); err == nil {
		t.Fatal("expected ValidateHomePath to reject pre-existing non-empty directory without config.toml")
	}

	// Accept empty directory AND existing directory containing config.toml.
	emptyDir := t.TempDir()
	if err := ValidateHomePath(emptyDir); err != nil {
		t.Fatalf("expected empty dir to pass ValidateHomePath, got %v", err)
	}
	existingHome := t.TempDir()
	if err := os.WriteFile(filepath.Join(existingHome, "config.toml"), []byte("theme = \"light\"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := ValidateHomePath(existingHome); err != nil {
		t.Fatalf("expected existing Press2App dir with config.toml to pass ValidateHomePath, got %v", err)
	}
}
