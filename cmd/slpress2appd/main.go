//go:build windows

// Command slpress2appd is the lightweight background daemon for SleekLocal Press2App.
// CRITICAL INVARIANT: slpress2appd is the ONLY binary permitted to import internal/state (modernc.org/sqlite).
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"syscall"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/state"
)

var Version = "0.1.0"

func main() {
	// Keep Go runtime overhead minimal (< 20 MB idle daemon target).
	debug.SetGCPercent(50)
	debug.SetMemoryLimit(24 << 20)

	args := os.Args[1:]
	if len(args) > 0 && args[0] == "serve" {
		os.Exit(runServe(args[1:]))
	}

	var (
		jsonOut  bool
		showVer  bool
		trayMode bool
	)
	fs := flag.NewFlagSet("slpress2appd", flag.ExitOnError)
	fs.BoolVar(&jsonOut, "json", false, "Emit schema-1 JSON output")
	fs.BoolVar(&showVer, "version", false, "Show slpress2appd version")
	fs.BoolVar(&trayMode, "tray", false, "Host lightweight Windows System Tray icon")
	_ = fs.Parse(args)

	if showVer {
		info := map[string]any{
			"binary":  "slpress2appd",
			"version": Version,
			"go":      runtime.Version(),
			"os":      runtime.GOOS,
			"arch":    runtime.GOARCH,
		}
		if jsonOut {
			_ = ipc.WriteJSON(os.Stdout, info)
		} else {
			fmt.Printf("slpress2appd %s (%s %s/%s)\n", Version, runtime.Version(), runtime.GOOS, runtime.GOARCH)
		}
		return
	}

	serveArgs := []string{}
	if trayMode {
		serveArgs = append(serveArgs, "--tray")
	}
	os.Exit(runServe(serveArgs))
}

func runServe(args []string) int {
	var trayMode bool
	sfs := flag.NewFlagSet("slpress2appd serve", flag.ContinueOnError)
	sfs.BoolVar(&trayMode, "tray", false, "Host lightweight Windows System Tray icon")
	_ = sfs.Parse(args)

	res, err := config.ResolveHome(true)
	if err != nil {
		apiErr := ipc.AsAPIError(err)
		fmt.Fprintf(os.Stderr, "Error [%s]: %s\nHint: %s\n", apiErr.Code, apiErr.Message, apiErr.Hint)
		return 1
	}

	paths := config.NewPaths(res.Home)
	if err := paths.EnsureDirs(); err != nil {
		fmt.Fprintf(os.Stderr, "Error creating Press2App directories: %v\n", err)
		return 1
	}

	globalCfg, err := config.LoadOrCreateGlobalConfig(paths.ConfigFile)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error loading config.toml: %v\n", err)
		return 1
	}

	store, err := state.Open(paths.StateDB)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening state.db: %v\n", err)
		return 1
	}
	defer store.Close()

	srv, err := newDaemonServer(res, paths, globalCfg, store, trayMode)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error initializing slpress2appd: %v\n", err)
		return 1
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := srv.Run(ctx); err != nil {
		fmt.Fprintf(os.Stderr, "slpress2appd exited with error: %v\n", err)
		return 1
	}
	return 0
}
