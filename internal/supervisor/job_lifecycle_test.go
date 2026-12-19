//go:build windows

package supervisor

import (
	"os"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
)

// Regression test for ManagedProcess.Terminate racing with natural process exit must never race on handle close.
func TestTerminateConcurrentWithExit(t *testing.T) {
	job, err := NewJob()
	if err != nil {
		t.Fatalf("NewJob: %v", err)
	}
	defer job.Close()

	comspec := os.Getenv("COMSPEC")
	if comspec == "" {
		comspec = `C:\Windows\System32\cmd.exe`
	}

	for i := 0; i < 12; i++ {
		mp, err := job.StartProcess(ProcessSpec{
			ExePath: comspec,
			Args:    []string{"/d", "/c", "exit 0"},
		})
		if err != nil {
			t.Fatalf("StartProcess #%d: %v", i, err)
		}
		var wg sync.WaitGroup
		wg.Add(2)
		go func() {
			defer wg.Done()
			_ = mp.Terminate()
		}()
		go func() {
			defer wg.Done()
			<-mp.WaitCh()
		}()
		wg.Wait()
	}
}

// Regression test for // 1. Preview crash/error unconditionally closes sessionJob (no leaked Job Object handle).
// 2. Bounded stream drain prevents hanging forever when a pipe write end remains open.
func TestPreviewCrashClosesJobAndBoundedDrain(t *testing.T) {
	paths := config.NewPaths(t.TempDir())
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}

	comspec := os.Getenv("COMSPEC")
	if comspec == "" {
		comspec = `C:\Windows\System32\cmd.exe`
	}

	pm := NewPreviewManager(paths, nil)
	pm.SetCommandBuilderForTest(func(previewDir, metroCacheDir string, port int, cleanCache bool, env []string) ProcessSpec {
		return ProcessSpec{
			ExePath: comspec,
			Args:    []string{"/d", "/c", "echo simulated crash && exit 1"},
			Dir:     previewDir,
			Env:     env,
		}
	}, true)

	pm.Start("crash-app", false)

	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		st := pm.Status()
		if st.Phase == "error" && !st.Running {
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	st := pm.Status()
	if st.Phase != "error" || st.Running {
		t.Fatalf("expected preview to reach phase=error running=false, got %+v", st)
	}
	pm.mu.Lock()
	leakedJob := pm.sessionJob
	pm.mu.Unlock()
	if leakedJob != nil {
		t.Fatal("preview sessionJob remained non-nil after crash")
	}

	// Verify drainStreamWithTimeout does NOT hang when pipe write end stays open.
	rPipe, wPipe, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer wPipe.Close()
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 64)
		_, _ = rPipe.Read(buf)
	}()
	start := time.Now()
	drainStreamWithTimeout(done, rPipe, 120*time.Millisecond)
	if elapsed := time.Since(start); elapsed > 1500*time.Millisecond {
		t.Fatalf("drainStreamWithTimeout hung for %v", elapsed)
	}
	_ = filepath.Clean(paths.Home)
}
