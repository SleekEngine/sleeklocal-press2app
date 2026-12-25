//go:build windows

package supervisor

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestDPAPISecretVaultAndRedaction(t *testing.T) {
	vaultPath := filepath.Join(t.TempDir(), "secrets.dpapi")
	v := NewSecretVault(vaultPath)

	// Reject WooCommerce admin secret
	if err := v.Set("gemini", "cs_0123456789abcdef0123456789abcdef01234567"); err == nil {
		t.Fatal("expected WooCommerce secret to be rejected by vault")
	}

	secretVal := "AIzaSyExampleKeyForUnitTesting123456789"
	if err := v.Set("gemini", secretVal); err != nil {
		t.Fatalf("Set: %v", err)
	}

	// Ciphertext on disk must NOT contain plaintext secret!
	rawDisk, err := os.ReadFile(vaultPath)
	if err != nil {
		t.Fatalf("ReadFile vault: %v", err)
	}
	if strings.Contains(string(rawDisk), secretVal) {
		t.Fatal("plaintext secret leaked in secrets.dpapi file!")
	}

	// Status must show configured=true and masked placeholder, NEVER plaintext!
	st, err := v.Status()
	if err != nil {
		t.Fatalf("Status: %v", err)
	}
	if !st.EncryptedWithDPAPI {
		t.Fatal("expected EncryptedWithDPAPI=true")
	}
	found := false
	for _, entry := range st.Providers {
		if entry.Provider == "gemini" {
			found = true
			if !entry.Configured || entry.Masked != ipc.RedactedPlaceholder {
				t.Fatalf("unexpected gemini status: %+v", entry)
			}
		}
	}
	if !found {
		t.Fatal("expected gemini provider in status")
	}

	if err := v.Delete("gemini"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	// Verify all newly expanded BYOK/local/custom provider slots save, decrypt, and stay masked in Status().
	for _, slot := range []struct {
		provider string
		val      string
	}{
		{"openrouter", "sk-or-v1-test1234567890abcdef1234"},
		{"deepseek", "sk-deepseek-test1234567890abcdef"},
		{"xai", "xai-test1234567890abcdef12345678"},
		{"mistral", "mistral-test-key-1234567890abcdef"},
		{"qwen", "sk-qwen-test1234567890abcdef1234"},
		{"qwen_region", "us"},
		{"lmstudio_url", "http://127.0.0.1:1234/v1"},
		{"custom_url", "https://api.groq.com/openai/v1"},
		{"custom_key", "gsk_test1234567890abcdef12345678"},
		{"custom_model", "llama-3.3-70b-versatile"},
	} {
		if err := v.Set(slot.provider, slot.val); err != nil {
			t.Fatalf("Set(%s): %v", slot.provider, err)
		}
		got, ok, err := v.GetSecret(slot.provider)
		if err != nil || !ok || got != slot.val {
			t.Fatalf("GetSecret(%s) = (%q, %v, %v), want %q", slot.provider, got, ok, err, slot.val)
		}
	}
	stExpanded, err := v.Status()
	if err != nil {
		t.Fatalf("Status expanded: %v", err)
	}
	if len(stExpanded.Providers) < 14 {
		t.Fatalf("expected all 14 AI vault slots in Status(), got %d", len(stExpanded.Providers))
	}
	for _, entry := range stExpanded.Providers {
		if entry.Configured && entry.Masked != ipc.RedactedPlaceholder {
			t.Fatalf("secret slot %s exposed non-redacted masked value %q", entry.Provider, entry.Masked)
		}
	}
	if mb := CurrentProcessMemoryMB(); mb <= 0 {
		t.Fatalf("expected positive memory MB, got %v", mb)
	}
}

// Regression test for corrupted or cross-PC secrets.dpapi never bricks Status/Set/Delete.
func TestSecretVaultRecoversFromCorruptDPAPI(t *testing.T) {
	dir := t.TempDir()
	vaultPath := filepath.Join(dir, "secrets.dpapi")
	corruptBytes := []byte{0xde, 0xad, 0xbe, 0xef, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13}
	if err := os.WriteFile(vaultPath, corruptBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	v := NewSecretVault(vaultPath)

	// 1. Status must not panic or return raw stack trace; reports Corrupted=true with actionable warning.
	st, err := v.Status()
	if err != nil {
		t.Fatalf("Status returned error on corrupt vault: %v", err)
	}
	if !st.Corrupted || strings.TrimSpace(st.Warning) == "" {
		t.Fatalf("expected Corrupted=true with warning, got %+v", st)
	}

	// 2. Set must quarantine the corrupt blob and write a fresh valid DPAPI vault.
	if err := v.Set("gemini", "AIzaSyRecoveredKey1234567890abcdef"); err != nil {
		t.Fatalf("Set failed to recover corrupt vault: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	foundQuarantine := false
	for _, e := range entries {
		if strings.HasPrefix(e.Name(), "secrets.dpapi.corrupt-") {
			foundQuarantine = true
		}
	}
	if !foundQuarantine {
		t.Fatalf("expected secrets.dpapi.corrupt-* quarantine file after Set recovery")
	}

	st2, err := v.Status()
	if err != nil || st2.Corrupted {
		t.Fatalf("expected clean healthy vault after Set recovery, got st=%+v err=%v", st2, err)
	}
	sec, ok, err := v.GetSecret("gemini")
	if err != nil || !ok || sec != "AIzaSyRecoveredKey1234567890abcdef" {
		t.Fatalf("expected recovered gemini secret, got ok=%v err=%v", ok, err)
	}

	// 3. Delete must also recover cleanly if secrets.dpapi becomes corrupt again.
	if err := os.WriteFile(vaultPath, corruptBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := v.Delete("gemini"); err != nil {
		t.Fatalf("Delete failed to recover corrupt vault: %v", err)
	}
	st3, err := v.Status()
	if err != nil || st3.Corrupted {
		t.Fatalf("expected clean vault after Delete recovery, got st=%+v err=%v", st3, err)
	}
}

func TestPreviewManagerLifecycleJobObjectAndHotSync(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatalf("EnsureDirs: %v", err)
	}

	var hotSyncCount atomic.Int32
	pm := NewPreviewManager(paths, func(slug, targetDir string, hotSyncOnly bool) error {
		if err := os.MkdirAll(targetDir, 0o755); err != nil {
			return err
		}
		if hotSyncOnly {
			hotSyncCount.Add(1)
			return os.WriteFile(filepath.Join(targetDir, "app.json"), []byte(`{"expo":{"name":"HotSynced"}}`), 0o644)
		}
		return os.WriteFile(filepath.Join(targetDir, "package.json"), []byte(`{"name":"demo-app"}`), 0o644)
	})

	// 1. Idle state starts with 0 child processes.
	idle := pm.Status()
	if idle.Running || idle.Phase != "idle" || idle.PID != 0 {
		t.Fatalf("expected idle state with 0 PID, got %+v", idle)
	}

	// Seed a sentinel node_modules file +.metro-cache to verify RestartClean preserves node_modules and wipes.metro-cache!
	previewDir := filepath.Join(paths.PreviewCacheDir, "demo-shop")
	nmSentinel := filepath.Join(previewDir, "node_modules", ".sentinel")
	metroSentinel := filepath.Join(previewDir, ".metro-cache", "cache.bin")
	if err := os.MkdirAll(filepath.Dir(nmSentinel), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Dir(metroSentinel), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(nmSentinel, []byte("keep-me"), 0o644)
	_ = os.WriteFile(metroSentinel, []byte("wipe-me"), 0o644)

	// Spawn a real node.exe (if available) or cmd.exe child inside the Job Object that prints ANSI + secret + exp:// URL and stays alive until killed.
	nodePath, nodeErr := exec.LookPath("node")
	pm.SetCommandBuilderForTest(func(dir, metroCacheDir string, port int, cleanCache bool, env []string) ProcessSpec {
		if nodeErr == nil {
			script := fmt.Sprintf(
				`console.log("\x1b[32mMetro waiting on exp://192.168.1.44:%d\x1b[0m"); console.log("secret leak test sk-test1234567890abcdef123456"); setInterval(() => {}, 1000);`,
				port,
			)
			return ProcessSpec{
				ExePath: nodePath,
				Args:    []string{"-e", script},
				Dir:     dir,
				Env:     env,
			}
		}
		return ProcessSpec{
			ExePath: cmdExePath(),
			Args:    []string{"/c", fmt.Sprintf("echo Metro waiting on exp://192.168.1.44:%d & echo leak sk-test1234567890abcdef123456 & ping -n 20 127.0.0.1 >nul", port)},
			Dir:     dir,
			Env:     env,
		}
	}, true)

	// 2. Start with cleanCache=true: must preserve node_modules, wipe.metro-cache, transition to running, scrape exp:// URL, and redact logs!
	defer pm.Stop()
	pm.RestartClean("demo-shop")

	deadline := time.Now().Add(8 * time.Second)
	var st PreviewQRState
	for time.Now().Before(deadline) {
		st = pm.Status()
		if st.Phase == "running" && st.PID > 0 && strings.Contains(strings.Join(st.Logs, "\n"), ipc.RedactedPlaceholder) {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if st.Phase != "running" || !st.Running || st.PID == 0 {
		t.Fatalf("expected running preview with active PID, got %+v", st)
	}
	if !strings.HasPrefix(st.ExpoURL, "exp://192.168.1.44:") {
		t.Fatalf("expected scraped exp:// URL, got %q", st.ExpoURL)
	}
	if _, err := os.Stat(nmSentinel); err != nil {
		t.Fatalf("RestartClean unexpectedly deleted node_modules sentinel: %v", err)
	}
	if _, err := os.Stat(metroSentinel); err == nil {
		t.Fatalf("RestartClean failed to clear.metro-cache")
	}

	// Verify ANSI stripping + secret redaction in memory ring buffer AND log file on disk!
	allLogs := strings.Join(st.Logs, "\n")
	if strings.Contains(allLogs, "\x1b[") {
		t.Fatalf("ANSI escape leaked into preview logs: %q", allLogs)
	}
	if strings.Contains(allLogs, "sk-test123456") {
		t.Fatalf("API secret leaked into preview logs: %q", allLogs)
	}
	if !strings.Contains(allLogs, ipc.RedactedPlaceholder) {
		t.Fatalf("expected redaction placeholder in logs: %q", allLogs)
	}
	diskLog, err := os.ReadFile(st.LogFile)
	if err != nil {
		t.Fatalf("expected preview log file at %s: %v", st.LogFile, err)
	}
	if strings.Contains(string(diskLog), "sk-test123456") {
		t.Fatalf("secret leaked to disk log file!")
	}

	// 3. Hot-sync debounced write while running.
	pm.ScheduleHotSync("demo-shop")
	hsDeadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(hsDeadline) && hotSyncCount.Load() == 0 {
		time.Sleep(50 * time.Millisecond)
	}
	if hotSyncCount.Load() == 0 {
		t.Fatal("expected debounced hot-sync to execute while preview is running")
	}

	// 4. Stop must terminate the child process via Windows Job Object immediately -> 0 running child PIDs.
	childPID := st.PID
	stopped := pm.Stop()
	if stopped.Running || stopped.Phase != "idle" || stopped.PID != 0 {
		t.Fatalf("expected idle stopped state, got %+v", stopped)
	}
	time.Sleep(150 * time.Millisecond)
	if processStillAlive(childPID) {
		t.Fatalf("child PID %d is still alive after PreviewManager.Stop()!", childPID)
	}
}

func processStillAlive(pid uint32) bool {
	if pid == 0 {
		return false
	}
	out, err := exec.Command("tasklist", "/FI", fmt.Sprintf("PID eq %d", pid), "/NH").Output()
	if err != nil {
		return false
	}
	return strings.Contains(string(out), fmt.Sprintf("%d", pid))
}

func TestDetectLANIPVirtualFilterAndPackagerHostEnv(t *testing.T) {
	virtualNames := []string{
		"vEthernet (WSL (Hyper-V firewall))",
		"vEthernet (Default Switch)",
		"DockerNAT",
		"VirtualBox Host-Only Network",
		"VMware Network Adapter VMnet8",
		"Tailscale",
		"ZeroTier One",
		"wg0",
	}
	for _, name := range virtualNames {
		if !IsVirtualInterfaceName(name) {
			t.Fatalf("expected virtual adapter %q to be filtered out", name)
		}
	}
	physicalNames := []string{"Wi-Fi", "Ethernet", "Ethernet 2", "WLAN"}
	for _, name := range physicalNames {
		if IsVirtualInterfaceName(name) {
			t.Fatalf("expected physical adapter %q NOT to be treated as virtual", name)
		}
	}
	env := buildPreviewEnv("C:\\cache\\expo", "C:\\cache\\metro", "192.168.1.42")
	foundHost := false
	for _, kv := range env {
		if kv == "REACT_NATIVE_PACKAGER_HOSTNAME=192.168.1.42" {
			foundHost = true
			break
		}
	}
	if !foundHost {
		t.Fatalf("expected REACT_NATIVE_PACKAGER_HOSTNAME=192.168.1.42 in preview env")
	}
}
