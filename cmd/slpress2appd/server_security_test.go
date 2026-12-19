//go:build windows

package main

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/state"
)

// Regression test for // 1. Daemon treats requests from slpress2app.exe (MCP/CLI) as agent-originated on mutating/restore ops
// and forbids MCP unlock (locked:false without CLIUserConfirmed).
// 2. Startup sync prunes orphan SQLite rows whose app directory is missing on disk.
func TestDaemonCallerLockEnforcementAndOrphanPrune(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadOrCreateGlobalConfig(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	store, err := state.Open(paths.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	// Seed an orphan SQLite row whose folder does not exist on disk -> startup sync must prune it!
	ctx := context.Background()
	if err := store.UpsertApp(ctx, state.AppRecord{
		Slug:       "ghost-app",
		Name:       "Ghost App",
		StarterKit: "modern-shop",
		SourceMode: "sample",
		BundleID:   "com.sleeklocal.ghostapp",
	}); err != nil {
		t.Fatal(err)
	}

	srv, err := newDaemonServer(config.HomeResolution{Home: home}, paths, cfg, store, false)
	if err != nil {
		t.Fatalf("newDaemonServer: %v", err)
	}
	defer srv.job.Close()

	if _, err := store.GetApp(ctx, "ghost-app"); err != state.ErrAppNotFound {
		t.Fatalf("expected orphan SQLite row to be pruned on startup, got %v", err)
	}

	// Simulate PID 100 = slpress2app.exe (MCP), PID 200 = slpress2app-desktop.exe (Studio)
	srv.callerExeResolver = func(pid uint32) string {
		switch pid {
		case 100:
			return "slpress2app.exe"
		case 200:
			return "slpress2app-desktop.exe"
		default:
			return ""
		}
	}

	// Create and lock an app from Studio (PID 200)
	createParams, _ := json.Marshal(ipc.AppCreateParams{
		Slug:       "guarded-app",
		Name:       "Guarded App",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	})
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpAppCreate, Params: createParams}); err != nil {
		t.Fatalf("app.create: %v", err)
	}
	lockParams, _ := json.Marshal(ipc.AppLockParams{Slug: "guarded-app", Locked: true})
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpAppLock, Params: lockParams}); err != nil {
		t.Fatalf("app.lock: %v", err)
	}

	// slpress2app.exe (PID 100) tries to unlock without CLIUserConfirmed -> MUST be blocked!
	unlockParams, _ := json.Marshal(ipc.AppLockParams{Slug: "guarded-app", Locked: false})
	if _, err := srv.handleRPC(ctx, 100, ipc.RPCRequest{Op: ipc.OpAppLock, Params: unlockParams}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED for MCP unlock, got %v", err)
	}

	// slpress2app.exe (PID 100) tries block.add with from_agent=false -> daemon forces FromAgent=true -> MUST be blocked!
	addBlkParams, _ := json.Marshal(ipc.BlockAddParams{
		Slug:      "guarded-app",
		ScreenID:  "home",
		Type:      "cta_banner",
		Title:     "Spoofed",
		FromAgent: false,
	})
	if _, err := srv.handleRPC(ctx, 100, ipc.RPCRequest{Op: ipc.OpBlockAdd, Params: addBlkParams}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected PROTECTED_APP_BLOCKED when slpress2app.exe omits from_agent, got %v", err)
	}

	// Studio (PID 200) CAN unlock cleanly
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpAppLock, Params: unlockParams}); err != nil {
		t.Fatalf("Studio unlock failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(paths.AppsDir, "guarded-app", "app.json")); err != nil {
		t.Fatalf("expected app.json to exist: %v", err)
	}
}

// Regression test for syncDiskProjectsToDB prunes SQLite rows whose on-disk app.json is corrupt/unreadable.
func TestSyncPrunesCorruptDiskAppRow(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadOrCreateGlobalConfig(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	store, err := state.Open(paths.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	srv, err := newDaemonServer(config.HomeResolution{Home: home}, paths, cfg, store, false)
	if err != nil {
		t.Fatalf("newDaemonServer: %v", err)
	}
	defer srv.job.Close()

	ctx := context.Background()
	for _, slug := range []string{"healthy-app", "corrupt-app"} {
		createParams, _ := json.Marshal(ipc.AppCreateParams{
			Slug:       slug,
			Name:       slug,
			StarterKit: "modern-shop",
			SourceMode: "sample",
		})
		if _, err := srv.handleRPC(ctx, 0, ipc.RPCRequest{Op: ipc.OpAppCreate, Params: createParams}); err != nil {
			t.Fatalf("create %s: %v", slug, err)
		}
	}

	// Corrupt corrupt-app's app.json on disk while its row still exists in SQLite.
	corruptAppJSON := filepath.Join(paths.AppsDir, "corrupt-app", "app.json")
	if err := os.WriteFile(corruptAppJSON, []byte("{corrupt-json-truncated"), 0o600); err != nil {
		t.Fatal(err)
	}

	// Re-run startup sync -> corrupt-app ghost row MUST be pruned while healthy-app stays intact.
	srv.syncDiskProjectsToDB(ctx)

	if _, err := store.GetApp(ctx, "corrupt-app"); err != state.ErrAppNotFound {
		t.Fatalf("expected corrupt app row to be pruned from state.db, got err=%v", err)
	}
	if _, err := store.GetApp(ctx, "healthy-app"); err != nil {
		t.Fatalf("expected healthy-app to remain intact in state.db, got %v", err)
	}
}

func TestFixPass5AllowlistLockAndStrictReleaseURL(t *testing.T) {
	home := t.TempDir()
	paths := config.NewPaths(home)
	if err := paths.EnsureDirs(); err != nil {
		t.Fatal(err)
	}
	cfg, err := config.LoadOrCreateGlobalConfig(paths.ConfigFile)
	if err != nil {
		t.Fatal(err)
	}
	store, err := state.Open(paths.StateDB)
	if err != nil {
		t.Fatal(err)
	}
	defer store.Close()

	srv, err := newDaemonServer(config.HomeResolution{Home: home}, paths, cfg, store, false)
	if err != nil {
		t.Fatalf("newDaemonServer: %v", err)
	}
	defer srv.job.Close()

	ctx := context.Background()
	srv.callerExeResolver = func(pid uint32) string {
		switch pid {
		case 200:
			return "slpress2app-desktop.exe"
		case 300:
			return "python.exe"
		default:
			return ""
		}
	}

	createParams, _ := json.Marshal(ipc.AppCreateParams{Slug: "locked-app", Name: "Locked App", StarterKit: "modern-shop", SourceMode: "sample"})
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpAppCreate, Params: createParams}); err != nil {
		t.Fatal(err)
	}
	lockParams, _ := json.Marshal(ipc.AppLockParams{Slug: "locked-app", Locked: true})
	if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpAppLock, Params: lockParams}); err != nil {
		t.Fatal(err)
	}

	// Arbitrary external process (python.exe) MUST be blocked on block.add, meta update, icon clear, and spoofed unlock!
	addBlk, _ := json.Marshal(ipc.BlockAddParams{Slug: "locked-app", ScreenID: "home", Type: "cta_banner", Title: "Bypass", FromAgent: false})
	if _, err := srv.handleRPC(ctx, 300, ipc.RPCRequest{Op: ipc.OpBlockAdd, Params: addBlk}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected python.exe block.add to be blocked by allowlist AI Lock, got %v", err)
	}
	pinned := true
	metaParams, _ := json.Marshal(ipc.AppMetaUpdateParams{Slug: "locked-app", Pinned: &pinned})
	if _, err := srv.handleRPC(ctx, 300, ipc.RPCRequest{Op: ipc.OpAppMetaUpdate, Params: metaParams}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected python.exe app.meta.update to be blocked by AI Lock, got %v", err)
	}
	iconClear, _ := json.Marshal(ipc.AppSlugParams{Slug: "locked-app"})
	if _, err := srv.handleRPC(ctx, 300, ipc.RPCRequest{Op: ipc.OpAppIconClear, Params: iconClear}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected python.exe app.icon.clear to be blocked by AI Lock, got %v", err)
	}
	spoofUnlock, _ := json.Marshal(ipc.AppLockParams{Slug: "locked-app", Locked: false, CLIUserConfirmed: true})
	if _, err := srv.handleRPC(ctx, 300, ipc.RPCRequest{Op: ipc.OpAppLock, Params: spoofUnlock}); err == nil || ipc.AsAPIError(err).Code != ipc.CodeProtectedAppBlocked {
		t.Fatalf("expected python.exe spoofed cli_user_confirmed unlock to be blocked, got %v", err)
	}

	// Strict URL parsing on OpUpdateOpenRelease: reject lookalikes, allow official GitHub releases & exact localhost.
	badURLs := []string{
		"http://localhost.attacker.tld/releases",
		"http://127.0.0.1.evil.com/x",
		"https://github.com/SleekEngine/sleeklocal-press2app-phish/releases",
		"https://attacker@github.com/SleekEngine/sleeklocal-press2app/releases",
		"javascript:alert(1)",
	}
	for _, u := range badURLs {
		p, _ := json.Marshal(ipc.UpdateOpenReleaseParams{URL: u})
		if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpUpdateOpenRelease, Params: p}); err == nil {
			t.Fatalf("expected untrusted release URL %q to be rejected", u)
		}
	}
	goodURLs := []string{
		"https://github.com/SleekEngine/sleeklocal-press2app/releases/tag/v0.1.0",
		"http://127.0.0.1:8787/releases",
		"http://localhost:8787/releases",
	}
	for _, u := range goodURLs {
		p, _ := json.Marshal(ipc.UpdateOpenReleaseParams{URL: u})
		if _, err := srv.handleRPC(ctx, 200, ipc.RPCRequest{Op: ipc.OpUpdateOpenRelease, Params: p}); err != nil {
			t.Fatalf("expected valid release URL %q to be accepted, got %v", u, err)
		}
	}
}
