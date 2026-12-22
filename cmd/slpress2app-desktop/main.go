//go:build windows

package main

import (
	"embed"
	"flag"
	"fmt"
	"os"
	"runtime/debug"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
	wailswindows "github.com/wailsapp/wails/v2/pkg/options/windows"
)

//go:embed all:frontend/dist
var assets embed.FS

func main() {
	startedAt := time.Now()
	debug.SetGCPercent(20)
	debug.SetMemoryLimit(10 << 20)

	var (
		benchReadyFile string
		initialView    string
		themeOverride  string
		startMaximized bool
	)
	fs := flag.NewFlagSet("slpress2app-desktop", flag.ContinueOnError)
	fs.StringVar(&benchReadyFile, "bench-ready-file", "", "Optional path to write DOM-ready launch telemetry JSON")
	fs.StringVar(&initialView, "view", "", "Optional initial view deep-link (home, studio:<slug>:<connect|design|publish>[:<screen>][:<mode>])")
	fs.StringVar(&themeOverride, "theme", "", "Optional startup theme override (light, dark, system)")
	fs.BoolVar(&startMaximized, "maximized", false, "Start the Studio window maximized")
	_ = fs.Parse(os.Args[1:])

	if !EnsureWebView2OrPrompt() {
		os.Exit(1)
	}

	homeRes, err := config.ResolveHome(true)
	if err != nil {
		apiErr := ipc.AsAPIError(err)
		ShowFatalErrorDialog(
			"SleekLocal Press2App — Initialization Required",
			fmt.Sprintf("%s\n\n%s", apiErr.Message, apiErr.Hint),
		)
		os.Exit(1)
	}

	paths := config.NewPaths(homeRes.Home)
	if err := paths.EnsureDirs(); err != nil {
		ShowFatalErrorDialog(
			"SleekLocal Press2App — Storage Error",
			fmt.Sprintf("Could not prepare data directory %s:\n%v", paths.Home, err),
		)
		os.Exit(1)
	}

	// Note on github.com/wailsapp/go-webview2@v1.0.22 unconditionally clears
	// WEBVIEW2_ADDITIONAL_BROWSER_ARGUMENTS inside preventEnvAndRegistryOverrides() (webviewloader/env_create.go)
	// and passes only Wails' struct options into ICoreWebView2EnvironmentOptions.
	// Active WebView2 memory controls are therefore configured below via WebviewGpuIsDisabled: true
	// (--disable-gpu) and EnableFraudulentWebsiteDetection: false (--disable-features=msSmartScreenProtection).
	_ = os.Setenv("TEMP", paths.TmpDir)
	_ = os.Setenv("TMP", paths.TmpDir)

	initialTheme := "light"
	if cfg, cfgErr := config.LoadOrCreateGlobalConfig(paths.ConfigFile); cfgErr == nil {
		if norm, ok := config.NormalizeTheme(cfg.Theme); ok {
			initialTheme = norm
		}
	}
	if norm, ok := config.NormalizeTheme(themeOverride); ok && themeOverride != "" {
		initialTheme = norm
	}

	winTheme := wailswindows.Light
	bgColour := &options.RGBA{R: 242, G: 244, B: 248, A: 255}
	switch initialTheme {
	case "dark":
		winTheme = wailswindows.Dark
		bgColour = &options.RGBA{R: 8, G: 9, B: 12, A: 255}
	case "system":
		winTheme = wailswindows.SystemDefault
	}

	go func() {
		_ = ensureDaemonRunning(paths.Home)
	}()

	app := NewApp(homeRes, paths, startedAt, benchReadyFile, initialView, initialTheme)

	winStartState := options.Normal
	if startMaximized {
		winStartState = options.Maximised
	}

	err = wails.Run(&options.App{
		Title:             "SleekLocal Press2App",
		Width:             1280,
		Height:            820,
		MinWidth:          1020,
		MinHeight:         660,
		WindowStartState:  winStartState,
		Frameless:         true,
		DisableResize:     false,
		HideWindowOnClose: false,
		BackgroundColour:  bgColour,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		OnStartup:  app.startup,
		OnDomReady: app.domReady,
		OnShutdown: app.shutdown,
		Bind:       []any{app},
		// Wails v2.17.2 maps WebviewGpuIsDisabled: true -> --disable-gpu and default
		// EnableFraudulentWebsiteDetection: false -> --disable-features=msSmartScreenProtection
		// (go-webview2 clears env overrides in preventEnvAndRegistryOverrides, so these options
		// are the authoritative WebView2 memory-budget controls).
		Windows: &wailswindows.Options{
			WebviewIsTransparent: false,
			WindowIsTranslucent:  false,
			DisableWindowIcon:    false,
			WebviewGpuIsDisabled: true,
			WebviewUserDataPath:  paths.WebViewDir,
			Theme:                winTheme,
		},
	})
	if err != nil {
		ShowFatalErrorDialog("SleekLocal Press2App Desktop Error", err.Error())
		os.Exit(1)
	}
}
