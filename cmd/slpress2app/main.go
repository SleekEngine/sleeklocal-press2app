//go:build windows

// Command slpress2app is the ultra-lightweight thin CLI and stdio MCP server for SleekLocal Press2App.
// CRITICAL INVARIANT: cmd/slpress2app MUST NEVER import modernc.org/sqlite or internal/state.
package main

import (
	"bufio"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/bridgegen"
	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/mcp"
	"github.com/SleekEngine/sleeklocal-press2app/internal/updater"
	"github.com/SleekEngine/sleeklocal-press2app/internal/wpbridge"
	"golang.org/x/sys/windows"
)

var Version = "0.1.0"

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	jsonOut, cleaned := extractJSONFlag(args)
	if len(cleaned) == 0 {
		printUsage(stdout)
		return 0
	}

	cmd := cleaned[0]
	rest := cleaned[1:]

	if cmd == "mcp" {
		return runMCP(os.Stdin, stdout, stderr)
	}
	if len(rest) > 0 && isHelpFlag(rest[0]) {
		printSubcommandUsage(stdout, cmd)
		return 0
	}

	var (
		data any
		err  error
	)

	switch cmd {
	case "version", "--version", "-v":
		data = map[string]any{
			"binary":  "slpress2app",
			"version": Version,
			"go":      runtime.Version(),
			"os":      runtime.GOOS,
			"arch":    runtime.GOARCH,
		}
	case "init":
		data, err = cmdInit(rest)
	case "doctor":
		data, err = cmdDoctor()
	case "daemon":
		data, err = cmdDaemon(rest)
	case "apps":
		data, err = cmdApps(rest)
	case "theme":
		data, err = cmdTheme(rest)
	case "kits", "templates":
		data, err = cmdKits(rest)
	case "wp":
		data, err = cmdWP(rest)
	case "export":
		data, err = cmdExport(rest)
	case "bridge":
		data, err = cmdBridge(rest)
	case "compliance":
		data, err = cmdCompliance(rest)
	case "preview":
		data, err = cmdPreview(rest)
	case "icon":
		data, err = cmdIcon(rest)
	case "android":
		data, err = cmdAndroid(rest)
	case "cloud":
		data, err = cmdCloud(rest)
	case "update":
		data, err = cmdUpdate(rest)
	case "help", "--help", "-h":
		printUsage(stdout)
		return 0
	default:
		err = ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown command %q.", cmd), "Run `slpress2app --help` to see available commands.", false)
	}

	if err != nil {
		apiErr := ipc.AsAPIError(err)
		if jsonOut {
			_ = ipc.WriteErrorJSON(stdout, apiErr)
		} else {
			fmt.Fprintf(stderr, "Error [%s]: %s\n", apiErr.Code, apiErr.Message)
			if apiErr.Hint != "" {
				fmt.Fprintf(stderr, "Hint: %s\n", apiErr.Hint)
			}
		}
		return 1
	}

	safeData := ipc.RedactAny(data)
	if jsonOut {
		_ = ipc.WriteJSON(stdout, safeData)
	} else {
		b, _ := json.MarshalIndent(safeData, "", " ")
		fmt.Fprintln(stdout, string(b))
	}
	return 0
}

func runMCP(in io.Reader, out, stderr io.Writer) int {
	if err := ensureDaemonRunning(false); err != nil {
		fmt.Fprintf(stderr, "slpress2app mcp warning: daemon start failed: %v\n", err)
	}
	srv := mcp.NewServer(Version, mcp.PipeCaller{Opts: pipeOpts()})
	if err := srv.ServeStdio(context.Background(), in, out); err != nil {
		fmt.Fprintf(stderr, "slpress2app mcp error: %v\n", err)
		return 1
	}
	return 0
}

func cmdInit(args []string) (any, error) {
	var homePath string
	fs := flag.NewFlagSet("init", flag.ContinueOnError)
	fs.StringVar(&homePath, "home", "", "Portable data directory (e.g. D:\\SleekLocal-Press2App-Data)")
	if err := fs.Parse(args); err != nil {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
	}
	if strings.TrimSpace(homePath) == "" {
		homePath = config.DefaultSuggestedHome()
	}
	ptrPath, err := config.WriteHomePointer(homePath)
	if err != nil {
		return nil, err
	}
	paths := config.NewPaths(homePath)
	if err := paths.EnsureDirs(); err != nil {
		return nil, err
	}
	if _, err := config.LoadOrCreateGlobalConfig(paths.ConfigFile); err != nil {
		return nil, err
	}
	return map[string]any{
		"initialized":  true,
		"home":         paths.Home,
		"pointer_file": ptrPath,
	}, nil
}

func cmdDoctor() (any, error) {
	res, err := config.ResolveHome(false)
	homeOK := err == nil
	var st ipc.DaemonStatusInfo
	daemonOK := callRPC(2*time.Second, ipc.OpDaemonStatus, nil, &st) == nil && st.Running
	press := wpbridge.DiscoverLocalPressSites()
	return map[string]any{
		"version":           Version,
		"home_initialized":  homeOK,
		"home":              res.Home,
		"daemon_running":    daemonOK,
		"daemon_pid":        st.PID,
		"daemon_memory_mb":  st.MemoryMB,
		"local_press_found": press.Installed,
		"local_press_sites": len(press.Sites),
	}, nil
}

func cmdDaemon(args []string) (any, error) {
	if len(args) == 0 {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing daemon subcommand.", "Use: start, stop, or status.", false)
	}
	switch args[0] {
	case "status":
		var st ipc.DaemonStatusInfo
		if err := callRPC(3*time.Second, ipc.OpDaemonStatus, nil, &st); err != nil {
			return map[string]any{"running": false}, nil
		}
		return st, nil
	case "start":
		trayMode := false
		for _, a := range args[1:] {
			if a == "--tray" {
				trayMode = true
			}
		}
		if err := ensureDaemonRunning(trayMode); err != nil {
			return nil, err
		}
		var st ipc.DaemonStatusInfo
		if err := callRPC(3*time.Second, ipc.OpDaemonStatus, nil, &st); err != nil {
			return nil, err
		}
		return st, nil
	case "stop":
		var res map[string]any
		if err := callRPC(3*time.Second, ipc.OpDaemonStop, nil, &res); err != nil {
			return map[string]any{"stopped": true}, nil
		}
		return res, nil
	default:
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown daemon subcommand %q.", args[0]), "Use start, stop, or status.", false)
	}
}

func cmdApps(args []string) (any, error) {
	if len(args) == 0 {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing apps subcommand.", "Use: list, create, get, delete, or lock.", false)
	}
	if err := ensureDaemonRunning(false); err != nil {
		return nil, err
	}
	switch args[0] {
	case "list":
		var out []ipc.AppSummary
		if err := callRPC(10*time.Second, ipc.OpAppList, nil, &out); err != nil {
			return nil, err
		}
		return out, nil
	case "get":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing app slug.", "Usage: slpress2app apps get <slug>", false)
		}
		var out any
		if err := callRPC(10*time.Second, ipc.OpAppGet, ipc.AppSlugParams{Slug: args[1]}, &out); err != nil {
			return nil, err
		}
		return out, nil
	case "create":
		var p ipc.AppCreateParams
		fs := flag.NewFlagSet("apps create", flag.ContinueOnError)
		fs.StringVar(&p.Slug, "slug", "", "App slug")
		fs.StringVar(&p.Name, "name", "", "App display name")
		fs.StringVar(&p.StarterKit, "starter", "modern-shop", "Starter kit ID")
		fs.StringVar(&p.WPURL, "url", "", "Optional WordPress URL")
		if err := fs.Parse(args[1:]); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
		}
		var out any
		if err := callRPC(15*time.Second, ipc.OpAppCreate, p, &out); err != nil {
			return nil, err
		}
		return out, nil
	case "delete":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing app slug.", "Usage: slpress2app apps delete <slug>", false)
		}
		if err := requireInteractiveSlugConfirm("permanently delete app (and all snapshots)", args[1]); err != nil {
			return nil, err
		}
		var out any
		if err := callRPC(15*time.Second, ipc.OpAppDelete, ipc.AppSlugParams{Slug: args[1]}, &out); err != nil {
			return nil, err
		}
		return out, nil
	case "lock":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing app slug.", "Usage: slpress2app apps lock <slug> [--on|--off]", false)
		}
		locked := true
		for _, a := range args[2:] {
			if a == "--off" {
				locked = false
			}
		}
		if !locked {
			if err := requireInteractiveSlugConfirm("disable AI Lock on app", args[1]); err != nil {
				return nil, err
			}
		}
		var out any
		if err := callRPC(10*time.Second, ipc.OpAppLock, ipc.AppLockParams{Slug: args[1], Locked: locked, CLIUserConfirmed: !locked}, &out); err != nil {
			return nil, err
		}
		return out, nil
	default:
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown apps subcommand %q.", args[0]), "", false)
	}
}

// requireInteractiveSlugConfirm enforces an interactive Windows console TTY + exact typed slug confirmation
// for sensitive destructive/unlock CLI actions so non-interactive piped shells/agents cannot bypass AI Lock.
func requireInteractiveSlugConfirm(actionLabel, slug string) error {
	var mode uint32
	if err := windows.GetConsoleMode(windows.Handle(os.Stdin.Fd()), &mode); err != nil {
		return ipc.NewError(
			ipc.CodeProtectedAppBlocked,
			fmt.Sprintf("Refused non-interactive attempt to %s %q.", actionLabel, slug),
			"Run this action interactively inside SleekLocal Press2App Studio (or from an interactive Windows terminal).",
			false,
		)
	}
	fmt.Fprintf(os.Stderr, "Type %q to confirm you want to %s: ", slug, actionLabel)
	reader := bufio.NewReader(os.Stdin)
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return ipc.NewError(ipc.CodeProtectedAppBlocked, "Confirmation aborted.", "", false)
	}
	if strings.TrimSpace(line) != slug {
		return ipc.NewError(ipc.CodeProtectedAppBlocked, "Confirmation slug did not match; action canceled.", "", false)
	}
	return nil
}

func cmdTheme(args []string) (any, error) {
	if len(args) < 2 || args[0] != "set" {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing theme subcommand or slug.", "Usage: slpress2app theme set <slug> [--mode light|dark|system] [--primary #RRGGBB] [--nav-mode tabs|tabs_drawer|drawer_only] [--tab-style standard|floating_pill|active_pill|top_line|dot|center_action] [--drawer-style slide_over|floating_card|scale_reveal] [--drawer-side left|right] [--drawer-header brand|profile]", false)
	}
	if err := ensureDaemonRunning(false); err != nil {
		return nil, err
	}
	p := ipc.ThemeUpdateParams{Slug: args[1]}
	fs := flag.NewFlagSet("theme set", flag.ContinueOnError)
	fs.StringVar(&p.Mode, "mode", "", "Theme mode: light | dark | system")
	fs.StringVar(&p.PrimaryHex, "primary", "", "Primary brand hex color (#RRGGBB)")
	fs.StringVar(&p.DarkHex, "dark", "", "Dark mode accent hex color (#RRGGBB)")
	fs.StringVar(&p.NavigationMode, "nav-mode", "", "Navigation layout: tabs | tabs_drawer | drawer_only")
	fs.StringVar(&p.TabBarStyle, "tab-style", "", "Bottom bar style: standard | floating_pill | active_pill | top_line | dot | center_action")
	fs.StringVar(&p.DrawerStyle, "drawer-style", "", "Slide-out drawer style: slide_over | floating_card | scale_reveal")
	fs.StringVar(&p.DrawerSide, "drawer-side", "", "Slide-out drawer side: left | right")
	fs.StringVar(&p.DrawerHeaderStyle, "drawer-header", "", "Slide-out drawer header: brand | profile")
	if err := fs.Parse(args[2:]); err != nil {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
	}
	var out any
	if err := callRPC(10*time.Second, ipc.OpThemeUpdate, p, &out); err != nil {
		return nil, err
	}
	return out, nil
}

func cmdWP(args []string) (any, error) {
	if len(args) == 0 {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing wp subcommand.", "Use: diagnose <url>, discover <url>, fetch-preview <url>, or local-press.", false)
	}
	switch args[0] {
	case "local-press":
		return wpbridge.DiscoverLocalPressSites(), nil
	case "diagnose":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing URL.", "Usage: slpress2app wp diagnose <url>", false)
		}
		return wpbridge.DiagnoseSite(context.Background(), args[1])
	case "discover":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing URL.", "Usage: slpress2app wp discover <url>", false)
		}
		return wpbridge.DiscoverAPIs(context.Background(), args[1])
	case "fetch-preview":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing URL.", "Usage: slpress2app wp fetch-preview <url>", false)
		}
		u := strings.TrimSpace(args[1])
		if strings.HasPrefix(u, "offline://") || strings.HasPrefix(u, "sample:") {
			return wpbridge.SamplePreviewData(strings.TrimPrefix(u, "sample:")), nil
		}
		return wpbridge.FetchPreviewData(context.Background(), u)
	case "detect-legal":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing URL.", "Usage: slpress2app wp detect-legal <url>", false)
		}
		return wpbridge.DiscoverWordPressLegalPages(context.Background(), args[1])
	default:
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown wp subcommand %q.", args[0]), "Use: diagnose, discover, fetch-preview, detect-legal, or local-press.", false)
	}
}

func cmdKits(args []string) (any, error) {
	if len(args) == 0 {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing kits subcommand.", "Use: catalog, list, save <app-slug> --name <name>, export <kit-slug> [--out <path>], or import <file>.", false)
	}
	if err := ensureDaemonRunning(false); err != nil {
		return nil, err
	}
	var res any
	switch args[0] {
	case "catalog", "builtins":
		if err := callRPC(10*time.Second, ipc.OpStarterList, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "list":
		if err := callRPC(10*time.Second, ipc.OpTemplateList, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "save":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing app slug.", "Usage: slpress2app kits save <app-slug> --name <name> [--category <cat>]", false)
		}
		p := ipc.TemplateSaveParams{AppSlug: args[1]}
		fs := flag.NewFlagSet("kits save", flag.ContinueOnError)
		fs.StringVar(&p.Name, "name", "", "Custom starter kit name")
		fs.StringVar(&p.Description, "desc", "", "Short description")
		fs.StringVar(&p.Category, "category", "Commerce", "Kit category")
		fs.StringVar(&p.OverwriteSlug, "overwrite", "", "Optional existing kit slug to update")
		if err := fs.Parse(args[2:]); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
		}
		if err := callRPC(15*time.Second, ipc.OpTemplateSave, p, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "export":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing kit slug.", "Usage: slpress2app kits export <kit-slug> [--out <path>]", false)
		}
		outPath := ""
		fs := flag.NewFlagSet("kits export", flag.ContinueOnError)
		fs.StringVar(&outPath, "out", "", "Optional output .p2akit.json path")
		if err := fs.Parse(args[2:]); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
		}
		if err := callRPC(15*time.Second, ipc.OpTemplateExportFile, ipc.TemplateExportFileParams{Slug: args[1], OutputPath: outPath}, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "import":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing .p2akit.json file path.", "Usage: slpress2app kits import <file-path>", false)
		}
		if err := callRPC(15*time.Second, ipc.OpTemplateImportFile, ipc.TemplateImportFileParams{SourcePath: args[1]}, &res); err != nil {
			return nil, err
		}
		return res, nil
	default:
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown kits subcommand %q.", args[0]), "Use catalog, list, save, export, or import.", false)
	}
}

func cmdExport(args []string) (any, error) {
	if len(args) < 1 {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing app slug.", "Usage: slpress2app export <slug> [--out <dir>]", false)
	}
	if err := ensureDaemonRunning(false); err != nil {
		return nil, err
	}
	slug := args[0]
	var outDir string
	includeCI := true
	includeEAS := true
	fs := flag.NewFlagSet("export", flag.ContinueOnError)
	fs.StringVar(&outDir, "out", "", "Output directory")
	fs.BoolVar(&includeCI, "ci", true, "Include GitHub Actions workflow")
	fs.BoolVar(&includeEAS, "eas", true, "Include Expo EAS config")
	if err := fs.Parse(args[1:]); err != nil {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "Usage: slpress2app export <slug> [--out <dir>] [--ci=true|false] [--eas=true|false]", false)
	}
	var res any
	if err := callRPC(30*time.Second, ipc.OpExportExpo, ipc.ExportExpoParams{
		Slug:       slug,
		OutputDir:  outDir,
		IncludeCI:  includeCI,
		IncludeEAS: includeEAS,
	}, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func cmdBridge(args []string) (any, error) {
	if len(args) == 0 {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing bridge subcommand.", "Use: generate [--out <path>] or install-local <press-slug>.", false)
	}
	switch args[0] {
	case "generate":
		var outPath string
		fs := flag.NewFlagSet("bridge generate", flag.ContinueOnError)
		fs.StringVar(&outPath, "out", "", "Output.zip file or directory path")
		if err := fs.Parse(args[1:]); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
		}
		if strings.TrimSpace(outPath) != "" {
			return bridgegen.GenerateZip(outPath, "")
		}
		if err := ensureDaemonRunning(false); err != nil {
			return nil, err
		}
		var res any
		if err := callRPC(15*time.Second, ipc.OpBridgeGenerate, ipc.BridgeGenerateParams{OutputPath: outPath}, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "install-local":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing local SleekLocal Press site slug.", "Usage: slpress2app bridge install-local <press-slug>", false)
		}
		return bridgegen.InstallToLocalPressSite(args[1])
	default:
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown bridge subcommand %q.", args[0]), "Use generate or install-local.", false)
	}
}

func cmdCompliance(args []string) (any, error) {
	if len(args) >= 2 && args[0] == "check" && isHelpFlag(args[1]) {
		return map[string]any{"usage": "slpress2app compliance check <slug> [--dir <export_dir>]"}, nil
	}
	if len(args) < 2 || args[0] != "check" {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Invalid compliance command.", "Usage: slpress2app compliance check <slug> [--dir <export_dir>]", false)
	}
	if err := ensureDaemonRunning(false); err != nil {
		return nil, err
	}
	slug := args[1]
	var exportDir string
	fs := flag.NewFlagSet("compliance check", flag.ContinueOnError)
	fs.StringVar(&exportDir, "dir", "", "Optional exported Expo project directory to inspect")
	if err := fs.Parse(args[2:]); err != nil {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "Usage: slpress2app compliance check <slug> [--dir <export_dir>]", false)
	}
	var res any
	if err := callRPC(15*time.Second, ipc.OpAppComplianceCheck, ipc.ComplianceCheckParams{
		Slug:      slug,
		ExportDir: exportDir,
	}, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func cmdPreview(args []string) (any, error) {
	if len(args) == 0 {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing preview subcommand.", "Use: start <slug>, stop, status, or restart-clean <slug>.", false)
	}
	if err := ensureDaemonRunning(false); err != nil {
		return nil, err
	}
	var res any
	switch args[0] {
	case "status":
		if err := callRPC(5*time.Second, ipc.OpPreviewQRStatus, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "start":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing app slug.", "Usage: slpress2app preview start <slug>", false)
		}
		if err := callRPC(15*time.Second, ipc.OpPreviewQRStart, ipc.PreviewQRStartParams{Slug: args[1]}, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "restart-clean":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing app slug.", "Usage: slpress2app preview restart-clean <slug>", false)
		}
		if err := callRPC(15*time.Second, ipc.OpPreviewQRRestart, ipc.AppSlugParams{Slug: args[1]}, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "stop":
		if err := callRPC(10*time.Second, ipc.OpPreviewQRStop, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	default:
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown preview subcommand %q.", args[0]), "Use start, stop, status, or restart-clean.", false)
	}
}

func cmdIcon(args []string) (any, error) {
	if len(args) < 3 || args[0] != "set" {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Invalid icon command.", "Usage: slpress2app icon set <slug> <image_path>", false)
	}
	if err := ensureDaemonRunning(false); err != nil {
		return nil, err
	}
	var res any
	if err := callRPC(15*time.Second, ipc.OpAppIconSet, ipc.AppIconSetParams{
		Slug:       args[1],
		SourcePath: args[2],
	}, &res); err != nil {
		return nil, err
	}
	return res, nil
}

func cmdAndroid(args []string) (any, error) {
	if len(args) == 0 {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing android subcommand.", "Use: check, build <slug> [--format apk|aab] [--debug], status, or cancel.", false)
	}
	if err := ensureDaemonRunning(false); err != nil {
		return nil, err
	}
	var res any
	switch args[0] {
	case "check":
		if err := callRPC(15*time.Second, ipc.OpAndroidToolchain, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "status":
		if err := callRPC(10*time.Second, ipc.OpAndroidBuildStatus, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "cancel":
		if err := callRPC(15*time.Second, ipc.OpAndroidBuildCancel, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "build":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Missing app slug.", "Usage: slpress2app android build <slug> [--format apk|aab] [--debug]", false)
		}
		slug := args[1]
		format := "apk"
		debugBuild := false
		exportDir := ""
		fs := flag.NewFlagSet("android build", flag.ContinueOnError)
		fs.StringVar(&format, "format", "apk", "Android output format (apk or aab)")
		fs.BoolVar(&debugBuild, "debug", false, "Build quick unsigned debug APK (assembleDebug)")
		fs.StringVar(&exportDir, "dir", "", "Optional export workspace directory")
		if err := fs.Parse(args[2:]); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "Usage: slpress2app android build <slug> [--format apk|aab] [--debug]", false)
		}
		if err := callRPC(20*time.Second, ipc.OpAndroidBuildStart, ipc.AndroidBuildStartParams{
			Slug:      slug,
			Format:    format,
			Debug:     debugBuild,
			ExportDir: exportDir,
		}, &res); err != nil {
			return nil, err
		}
		return res, nil
	default:
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown android subcommand %q.", args[0]), "Use check, build, status, or cancel.", false)
	}
}

func cmdUpdate(args []string) (any, error) {
	var (
		check      bool
		force      bool
		channel    string
		setChannel string
		apiBase    string
	)
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	fs.BoolVar(&check, "check", false, "Check GitHub Releases for a newer SleekLocal Press2App version")
	fs.BoolVar(&force, "force", false, "Bypass local 6h update cache")
	fs.StringVar(&channel, "channel", "", "Update channel (stable or beta)")
	fs.StringVar(&setChannel, "set-channel", "", "Persist update channel (stable or beta) in config.toml")
	fs.StringVar(&apiBase, "api-base", "", "Optional GitHub API base URL override")
	if err := fs.Parse(args); err != nil {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "Usage: slpress2app update --check [--channel stable|beta] [--json]", false)
	}

	if strings.TrimSpace(setChannel) != "" {
		norm, ok := config.NormalizeUpdateChannel(setChannel)
		if !ok {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported channel %q.", setChannel), "Use stable or beta.", false)
		}
		if err := ensureDaemonRunning(false); err == nil {
			var res ipc.UpdateChannelResult
			if rpcErr := callRPC(5*time.Second, ipc.OpUpdateChannelSet, ipc.UpdateChannelSetParams{Channel: norm}, &res); rpcErr == nil {
				return res, nil
			}
		}
		homeRes, err := config.ResolveHome(true)
		if err != nil {
			return nil, err
		}
		paths := config.NewPaths(homeRes.Home)
		cfg, _ := config.LoadOrCreateGlobalConfig(paths.ConfigFile)
		cfg.UpdateChannel = norm
		if err := config.WriteGlobalConfig(paths.ConfigFile, cfg); err != nil {
			return nil, err
		}
		return ipc.UpdateChannelResult{Channel: norm}, nil
	}

	if !check && len(args) == 0 {
		check = true
	}
	if !check {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Specify --check or --set-channel.", "Usage: slpress2app update --check [--channel stable|beta] [--json]", false)
	}

	if channel != "" {
		if _, ok := config.NormalizeUpdateChannel(channel); !ok {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported channel %q.", channel), "Use stable or beta.", false)
		}
	}

	if err := ensureDaemonRunning(false); err == nil {
		var res updater.UpdateCheckResult
		if rpcErr := callRPC(10*time.Second, ipc.OpUpdateCheck, ipc.UpdateCheckParams{
			Force:      force,
			Channel:    channel,
			APIBaseURL: apiBase,
		}, &res); rpcErr == nil {
			return res, nil
		}
	}

	// Graceful standalone fallback if daemon binary is not adjacent.
	if homeRes, err := config.ResolveHome(false); err == nil {
		paths := config.NewPaths(homeRes.Home)
		if channel == "" {
			if cfg, cfgErr := config.LoadOrCreateGlobalConfig(paths.ConfigFile); cfgErr == nil {
				channel = cfg.UpdateChannel
			}
		}
		return updater.CheckWithCache(context.Background(), paths, Version, channel, apiBase, force, nil), nil
	}
	res, _ := updater.CheckGitHubRelease(context.Background(), Version, channel, apiBase, nil)
	return res, nil
}

func cmdCloud(args []string) (any, error) {
	if len(args) == 0 {
		return nil, ipc.NewError(ipc.CodeInvalidArgument, "Usage: slpress2app cloud <status|login|logout|build <slug> [--platform android|ios] [--profile preview|production]|refresh|cancel>", "", false)
	}
	if err := ensureDaemonRunning(false); err != nil {
		return nil, err
	}
	switch args[0] {
	case "status":
		var force bool
		fs := flag.NewFlagSet("cloud status", flag.ContinueOnError)
		fs.BoolVar(&force, "verify", false, "Force live verification with Expo Cloud")
		if err := fs.Parse(args[1:]); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "Usage: slpress2app cloud status [--verify]", false)
		}
		var acct map[string]any
		if err := callRPC(35*time.Second, ipc.OpCloudAccountStatus, ipc.CloudAccountStatusParams{Force: force}, &acct); err != nil {
			return nil, err
		}
		var build map[string]any
		_ = callRPC(10*time.Second, ipc.OpCloudBuildStatus, nil, &build)
		return map[string]any{"account": acct, "build": build}, nil
	case "login":
		var res map[string]any
		if err := callRPC(15*time.Second, ipc.OpCloudAccountLogin, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "logout":
		var res map[string]any
		if err := callRPC(20*time.Second, ipc.OpCloudAccountLogout, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "refresh":
		var res map[string]any
		if err := callRPC(30*time.Second, ipc.OpCloudBuildRefresh, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "cancel":
		var res map[string]any
		if err := callRPC(15*time.Second, ipc.OpCloudBuildCancel, nil, &res); err != nil {
			return nil, err
		}
		return res, nil
	case "build":
		if len(args) < 2 {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Usage: slpress2app cloud build <slug> [--platform android|ios] [--profile preview|production]", "", false)
		}
		slug := args[1]
		var platform, profile string
		fs := flag.NewFlagSet("cloud build", flag.ContinueOnError)
		fs.StringVar(&platform, "platform", "android", "Target platform: android or ios")
		fs.StringVar(&profile, "profile", "", "Build profile: preview or production")
		if err := fs.Parse(args[2:]); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
		}
		var res map[string]any
		if err := callRPC(20*time.Second, ipc.OpCloudBuildStart, ipc.CloudBuildStartParams{
			Slug:     slug,
			Platform: platform,
			Profile:  profile,
		}, &res); err != nil {
			return nil, err
		}
		return res, nil
	default:
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown cloud subcommand %q.", args[0]), "Use status, login, logout, build, refresh, or cancel.", false)
	}
}

func findSiblingBinary(name string) string {
	if self, err := os.Executable(); err == nil {
		candidate := filepath.Join(filepath.Dir(self), name)
		if fi, statErr := os.Stat(candidate); statErr == nil && !fi.IsDir() {
			return candidate
		}
	}
	if p, err := exec.LookPath(name); err == nil {
		return p
	}
	return ""
}

func pipeOpts() ipc.ClientOptions {
	return ipc.ClientOptions{
		PipeName:           ipc.DefaultPipeName,
		ExpectedServerPath: findSiblingBinary("slpress2appd.exe"),
		DialTimeout:        3 * time.Second,
	}
}

func callRPC(timeout time.Duration, op string, params any, out any) error {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	_, err := ipc.CallPipe(ctx, pipeOpts(), op, params, out)
	return err
}

func ensureDaemonRunning(trayMode bool) error {
	var st ipc.DaemonStatusInfo
	if callRPC(1500*time.Millisecond, ipc.OpDaemonStatus, nil, &st) == nil && st.Running {
		return nil
	}
	daemonExe := findSiblingBinary("slpress2appd.exe")
	if daemonExe == "" {
		return ipc.NewError(ipc.CodeRuntimeMissing, "slpress2appd.exe was not found next to slpress2app.exe.", "Keep all three SleekLocal Press2App binaries in the same folder.", false)
	}
	args := []string{"serve"}
	if trayMode {
		args = append(args, "--tray")
	}
	cmd := exec.Command(daemonExe, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW,
		HideWindow:    true,
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	_ = cmd.Process.Release()

	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if callRPC(500*time.Millisecond, ipc.OpDaemonStatus, nil, &st) == nil && st.Running {
			return nil
		}
		time.Sleep(120 * time.Millisecond)
	}
	return ipc.NewError(ipc.CodeDaemonUnreachable, "slpress2appd did not become ready in time.", "Retry `slpress2app daemon start`.", true)
}

func extractJSONFlag(args []string) (bool, []string) {
	jsonOut := false
	cleaned := make([]string, 0, len(args))
	for _, a := range args {
		if a == "--json" {
			jsonOut = true
			continue
		}
		cleaned = append(cleaned, a)
	}
	return jsonOut, cleaned
}

func printUsage(w io.Writer) {
	fmt.Fprintf(w, `SleekLocal Press2App CLI (%s) — Free Open-Source WordPress-to-Mobile App Studio

Usage:
  slpress2app [--json] <command> [args]

Commands:
  init [--home <dir>] Initialize portable data home (prefers D:\)
  doctor Check workspace, daemon RAM, and local SleekLocal Press sites
  daemon <start|stop|status> Manage slpress2appd background service
  apps <list|create|get|delete|lock> Manage mobile app projects (20 curated starter kits + custom kits)
  theme set <slug> [--drawer-style ...] Update app colors, navigation, tab bar, or slide-out drawer style
  kits <catalog|list|save|export|import> Inspect built-in kits/45 blocks/18 presets or manage custom kits (.p2akit.json)
  wp <diagnose|discover|fetch-preview|detect-legal|local-press> Diagnose WordPress sites, APIs, and legal pages
  export <slug> [--out <dir>] Export optimized React Native + Expo SDK 58 TypeScript project
  preview <start|stop|status|restart-clean> Control live Expo Go Wi-Fi QR preview server
  icon set <slug> <image_path> Set and resize custom 1024x1024 app icon
  bridge <generate|install-local> Generate MIT sleeklocal-press2app-bridge.zip or install locally
  compliance check <slug> Run 22-point App Store, Play Store & Global Legal pre-flight check
  android <check|build|status|cancel> Check offline Android SDK/JDK or run throttled local build
  cloud <status|login|logout|build|refresh|cancel> Connect Free Expo Cloud & build Android/iOS apps with 0%% local CPU
  update --check [--channel...] Check GitHub Releases (Stable/Beta) for Press2App updates
  mcp Start thin stdio MCP server (%d typed tools) for AI coding editors
  version Show CLI version
`, Version, len(mcp.AllTools()))
}

func isHelpFlag(arg string) bool {
	a := strings.ToLower(strings.TrimSpace(arg))
	return a == "-h" || a == "--help" || a == "help"
}

func printSubcommandUsage(w io.Writer, cmd string) {
	switch cmd {
	case "init":
		fmt.Fprintln(w, "Usage: slpress2app init [--home <dir>]")
	case "daemon":
		fmt.Fprintln(w, "Usage: slpress2app daemon <start|stop|status>")
	case "apps":
		fmt.Fprintln(w, "Usage: slpress2app apps <list|create|get|delete|lock> [args]")
	case "theme":
		fmt.Fprintln(w, "Usage: slpress2app theme set <slug> [--mode light|dark|system] [--primary #RRGGBB] [--nav-mode tabs|tabs_drawer|drawer_only] [--tab-style ...] [--drawer-style slide_over|floating_card|scale_reveal] [--drawer-side left|right]")
	case "kits", "templates":
		fmt.Fprintln(w, "Usage: slpress2app kits <catalog|list|save <app-slug> --name <name>|export <kit-slug> [--out <path>]|import <file>>")
	case "wp":
		fmt.Fprintln(w, "Usage: slpress2app wp <diagnose <url>|discover <url>|fetch-preview <url>|detect-legal <url>|local-press>")
	case "export":
		fmt.Fprintln(w, "Usage: slpress2app export <slug> [--out <dir>] [--ci=true|false] [--eas=true|false]")
	case "bridge":
		fmt.Fprintln(w, "Usage: slpress2app bridge <generate [--out <path>]|install-local <press-slug>>")
	case "compliance":
		fmt.Fprintln(w, "Usage: slpress2app compliance check <slug> [--dir <export_dir>]")
	case "preview":
		fmt.Fprintln(w, "Usage: slpress2app preview <start <slug>|stop|status|restart-clean <slug>>")
	case "icon":
		fmt.Fprintln(w, "Usage: slpress2app icon set <slug> <image_path>")
	case "android":
		fmt.Fprintln(w, "Usage: slpress2app android <check|build <slug> [--format apk|aab] [--debug]|status|cancel>")
	case "cloud":
		fmt.Fprintln(w, "Usage: slpress2app cloud <status [--verify]|login|logout|build <slug> [--platform android|ios] [--profile preview|production]|refresh|cancel>")
	case "update":
		fmt.Fprintln(w, "Usage: slpress2app update --check [--force] [--channel stable|beta] | --set-channel <stable|beta>")
	default:
		printUsage(w)
	}
}
