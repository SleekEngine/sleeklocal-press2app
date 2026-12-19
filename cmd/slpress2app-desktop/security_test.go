//go:build windows

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
)

// Regression test for OpenInVSCode rejects cmd metacharacters and never resolves to a.cmd/.bat shim.
func TestOpenInVSCodeRejectsCmdMetacharacters(t *testing.T) {
	tmp := t.TempDir()
	evilDir := filepath.Join(tmp, "x&calc")
	if err := os.MkdirAll(evilDir, 0o755); err != nil {
		t.Fatal(err)
	}

	for _, bad := range []string{
		evilDir,
		filepath.Join(tmp, "a|whoami"),
		filepath.Join(tmp, "a%TEMP%b"),
		filepath.Join(tmp, "a^b"),
		filepath.Join(tmp, "a>out"),
		`\\attacker\share\folder`,
		filepath.Join(tmp, "does-not-exist"),
	} {
		if _, err := validateVSCodeFolder(bad); err == nil {
			t.Fatalf("validateVSCodeFolder accepted unsafe path %q", bad)
		}
	}

	goodDir := filepath.Join(tmp, "clean-expo-app")
	if err := os.MkdirAll(goodDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := validateVSCodeFolder(goodDir); err != nil {
		t.Fatalf("expected valid folder %q to pass, got %v", goodDir, err)
	}

	// Verify resolveVSCodeExe resolves..\Code.exe from bin\code.cmd and NEVER returns.cmd/.bat!
	fakeVSCode := filepath.Join(tmp, "VSCode")
	fakeBin := filepath.Join(fakeVSCode, "bin")
	if err := os.MkdirAll(fakeBin, 0o755); err != nil {
		t.Fatal(err)
	}
	fakeCmd := filepath.Join(fakeBin, "code.cmd")
	fakeExe := filepath.Join(fakeVSCode, "Code.exe")
	_ = os.WriteFile(fakeCmd, []byte("@echo off"), 0o644)
	_ = os.WriteFile(fakeExe, []byte("MZ"), 0o644)

	t.Setenv("LOCALAPPDATA", filepath.Join(tmp, "empty-local"))
	t.Setenv("ProgramFiles", filepath.Join(tmp, "empty-pf"))
	t.Setenv("ProgramFiles(x86)", filepath.Join(tmp, "empty-pf86"))

	resolved, err := resolveVSCodeExe(func(name string) (string, error) {
		if name == "code.cmd" {
			return fakeCmd, nil
		}
		return "", os.ErrNotExist
	}, os.Stat)
	if err != nil {
		t.Fatalf("resolveVSCodeExe: %v", err)
	}
	if !strings.EqualFold(resolved, fakeExe) || strings.HasSuffix(strings.ToLower(resolved), ".cmd") {
		t.Fatalf("expected Code.exe (%s), got %s", fakeExe, resolved)
	}
}

// Regression test for OpenURL allows only https:// or local dev http://; OpenFolder requires an existing local dir.
func TestOpenURLRejectsNonHTTPSAndOpenFolderRequiresDirectory(t *testing.T) {
	badURLs := []string{
		`\\attacker\share\setup.exe`,
		`file:///C:/Windows/System32/calc.exe`,
		`ms-msdt:/id`,
		`search-ms:query=test`,
		`javascript:alert(1)`,
		`http://evil.example.com/setup.exe`,
		``,
	}
	for _, u := range badURLs {
		if _, err := ValidateOpenURL(u); err == nil {
			t.Fatalf("ValidateOpenURL accepted dangerous target %q", u)
		}
	}

	goodURLs := []string{
		"https://github.com/SleekEngine/sleeklocal-press2app/releases",
		"http://127.0.0.1:18000",
		"http://localhost:8080/wp-admin",
		"http://shop.test/",
	}
	for _, u := range goodURLs {
		if _, err := ValidateOpenURL(u); err != nil {
			t.Fatalf("expected valid URL %q to pass, got %v", u, err)
		}
	}

	tmp := t.TempDir()
	filePath := filepath.Join(tmp, "not-a-dir.exe")
	_ = os.WriteFile(filePath, []byte("MZ"), 0o644)
	if _, err := ValidateOpenFolder(filePath); err == nil {
		t.Fatal("ValidateOpenFolder accepted a regular file instead of a directory")
	}
	if _, err := ValidateOpenFolder(`\\attacker\share`); err == nil {
		t.Fatal("ValidateOpenFolder accepted UNC path")
	}
	if _, err := ValidateOpenFolder(tmp); err != nil {
		t.Fatalf("expected existing local folder to pass ValidateOpenFolder, got %v", err)
	}
}

// Regression test for LaunchStagedInstaller refuses arbitrary or unverified paths.
func TestLaunchStagedInstallerRequiresVerifiedPath(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	app := NewApp(config.HomeResolution{Home: home}, paths, time.Now(), "", "", "light")

	fakeExe := filepath.Join(paths.TmpDownloads, "setup.exe")
	_ = os.WriteFile(fakeExe, []byte("MZ"), 0o644)

	// Without prior StageUpdate verification, MUST be rejected!
	if _, err := app.validateStagedInstallerPath(fakeExe); err == nil {
		t.Fatal("expected unverified installer launch to be rejected")
	}

	// Outside TmpDownloads / tmp/updates MUST be rejected even if recorded
	outsideExe := filepath.Join(home, "outside.exe")
	_ = os.WriteFile(outsideExe, []byte("MZ"), 0o644)
	app.lastVerifiedStagePath = outsideExe
	if _, err := app.validateStagedInstallerPath(outsideExe); err == nil {
		t.Fatal("expected installer outside staging directory to be rejected")
	}

	// Recorded verified path inside TmpDownloads passes validation
	app.lastVerifiedStagePath = fakeExe
	if _, err := app.validateStagedInstallerPath(fakeExe); err != nil {
		t.Fatalf("expected verified staged installer to pass validation, got %v", err)
	}
}
