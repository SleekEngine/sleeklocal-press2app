//go:build windows

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/bridgegen"
	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/mcp"
	"github.com/SleekEngine/sleeklocal-press2app/internal/project"
	"github.com/SleekEngine/sleeklocal-press2app/internal/supervisor"
	"github.com/SleekEngine/sleeklocal-press2app/internal/updater"
	"github.com/SleekEngine/sleeklocal-press2app/internal/wpbridge"
)

func (s *daemonServer) handleSystemRPC(ctx context.Context, callerPID uint32, req ipc.RPCRequest) (any, error) {
	switch req.Op {
	case ipc.OpDaemonStatus:
		apps, _ := s.store.ListApps(ctx)
		s.mu.Lock()
		theme := s.cfg.Theme
		updateChannel := s.cfg.UpdateChannel
		s.mu.Unlock()
		return ipc.DaemonStatusInfo{
			Running:       true,
			PID:           os.Getpid(),
			Version:       Version,
			Home:          s.paths.Home,
			PipeName:      ipc.DefaultPipeName,
			UptimeSeconds: int64(time.Since(s.startedAt).Seconds()),
			MemoryMB:      supervisor.CurrentProcessMemoryMB(),
			AppsCount:     len(apps),
			Theme:         theme,
			UpdateChannel: updateChannel,
		}, nil

	case ipc.OpDaemonStop:
		if s.cancelFn != nil {
			go func() {
				time.Sleep(120 * time.Millisecond)
				s.cancelFn()
			}()
		}
		return map[string]any{"stopping": true}, nil

	case ipc.OpConfigGet:
		s.mu.Lock()
		cfg := s.cfg
		s.mu.Unlock()
		return cfg, nil

	case ipc.OpConfigThemeSet:
		var p ipc.ConfigThemeParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
		}
		norm, ok := config.NormalizeTheme(p.Theme)
		if !ok {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported theme %q.", p.Theme), "Use light, dark, or system.", false)
		}
		s.mu.Lock()
		s.cfg.Theme = norm
		err := config.WriteGlobalConfig(s.paths.ConfigFile, s.cfg)
		s.mu.Unlock()
		if err != nil {
			return nil, err
		}
		return ipc.ConfigThemeResult{Theme: norm}, nil

	case ipc.OpConfigCustomDevicesList:
		s.mu.Lock()
		devs := append([]ipc.CustomDevice(nil), s.cfg.CustomDevices...)
		s.mu.Unlock()
		if devs == nil {
			devs = []ipc.CustomDevice{}
		}
		return devs, nil

	case ipc.OpConfigCustomDevicesSave:
		var p ipc.CustomDevicesSaveParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
		}
		clean := config.SanitizeCustomDevices(p.Devices)
		s.mu.Lock()
		s.cfg.CustomDevices = clean
		err := config.WriteGlobalConfig(s.paths.ConfigFile, s.cfg)
		s.mu.Unlock()
		if err != nil {
			return nil, err
		}
		return clean, nil

	case ipc.OpSecretSet:
		var p ipc.SecretSetParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if err := s.vault.Set(p.Provider, p.Value); err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "user", "secret.set", "", "provider="+p.Provider)
		return s.vault.Status()

	case ipc.OpSecretDelete:
		var p ipc.SecretDeleteParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if err := s.vault.Delete(p.Provider); err != nil {
			return nil, err
		}
		return s.vault.Status()

	case ipc.OpSecretStatus:
		return s.vault.Status()

	case ipc.OpStarterList:
		return map[string]any{
			"starters":        project.BuiltInStarterKits(),
			"blocks":          project.BuiltInBlockCatalog(),
			"section_presets": project.BuiltInSectionPresets(),
		}, nil

	case ipc.OpLocalPressSites:
		return wpbridge.DiscoverLocalPressSites(), nil

	case ipc.OpWPDiagnose:
		var p ipc.WPURLParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return wpbridge.DiagnoseSite(ctx, p.URL)

	case ipc.OpWPDiscoverAPIs:
		var p ipc.WPURLParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return wpbridge.DiscoverAPIs(ctx, p.URL)

	case ipc.OpWPFetchPreview:
		var p ipc.WPURLParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		u := strings.TrimSpace(p.URL)
		if u == "" || strings.HasPrefix(u, "offline://") || strings.HasPrefix(u, "sample:") {
			kit := strings.TrimPrefix(u, "sample:")
			return wpbridge.SamplePreviewData(kit), nil
		}
		res, err := wpbridge.FetchPreviewData(ctx, u)
		if err == nil && res.Live {
			s.projects.SavePreviewCacheForURL(u, res)
		}
		return res, err


	case ipc.OpAppLogs:
		var p ipc.AppLogsParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return s.collectAppLogs(p), nil

	case ipc.OpProjectStatus:
		return s.buildProjectStatus(ctx), nil

	case ipc.OpPressDualStatus:
		return s.buildPressDualStatus(ctx), nil


	case ipc.OpMCPEditorsList:
		return mcp.DetectEditors("", ""), nil

	case ipc.OpMCPEditorConnect:
		var p ipc.MCPEditorConnectParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		res, err := mcp.ConnectEditor(p.EditorID, mcp.ResolveCLIPath(), "", "")
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "mcp.editor.connect", "", p.EditorID)
		return res, nil

	case ipc.OpBridgeGenerate:
		var p ipc.BridgeGenerateParams
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &p); err != nil {
				return nil, err
			}
		}
		res, err := bridgegen.GenerateZip(p.OutputPath, s.paths.ExportsDir)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "bridge.generate", "", res.Path)
		return res, nil

	case ipc.OpBridgeInstallLocal:
		var p ipc.BridgeInstallLocalParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		res, err := bridgegen.InstallToLocalPressSite(p.PressSlug)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "bridge.install_local", p.PressSlug, res.PluginDir)
		return res, nil


	case ipc.OpUpdateCheck:
		var p ipc.UpdateCheckParams
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &p); err != nil {
				return nil, err
			}
		}
		s.mu.Lock()
		ch := s.cfg.UpdateChannel
		s.mu.Unlock()
		if strings.TrimSpace(p.Channel) != "" {
			if norm, ok := config.NormalizeUpdateChannel(p.Channel); ok {
				ch = norm
			}
		}
		// Never accept arbitrary api_base_url over RPC in production.
		res := updater.CheckWithCache(ctx, s.paths, Version, ch, "", p.Force, nil)
		return res, nil

	case ipc.OpUpdateChannelSet:
		var p ipc.UpdateChannelSetParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
		}
		norm, ok := config.NormalizeUpdateChannel(p.Channel)
		if !ok {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported update channel %q.", p.Channel), "Use stable or beta.", false)
		}
		s.mu.Lock()
		s.cfg.UpdateChannel = norm
		err := config.WriteGlobalConfig(s.paths.ConfigFile, s.cfg)
		s.mu.Unlock()
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "update.channel.set", "", "channel="+norm)
		return ipc.UpdateChannelResult{Channel: norm}, nil

	case ipc.OpUpdateStage:
		var p ipc.UpdateStageParams
		if len(req.Params) > 0 {
			if err := json.Unmarshal(req.Params, &p); err != nil {
				return nil, err
			}
		}
		res, err := updater.VerifyAndStageUpdateForVersion(ctx, s.paths, Version, p.ReleaseBaseURL, p.AssetName, nil, nil)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "update.stage", "", res.AssetName)
		return res, nil

	case ipc.OpUpdateOpenRelease:
		var p ipc.UpdateOpenReleaseParams
		if len(req.Params) > 0 {
			_ = json.Unmarshal(req.Params, &p)
		}
		target := strings.TrimSpace(p.URL)
		if target == "" {
			target = updater.DefaultReleasesURL
		}
		if !isAllowedReleaseURL(target) {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, "Refusing untrusted release URL.", "Only official SleekEngine GitHub release URLs are permitted.", false)
		}
		return map[string]any{"url": target}, nil

	default:
		return nil, errUnhandledOp
	}
}

func isAllowedReleaseURL(raw string) bool {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || u == nil || u.User != nil {
		return false
	}
	scheme := strings.ToLower(u.Scheme)
	host := strings.ToLower(u.Hostname())
	if scheme == "https" && host == "github.com" {
		return u.Path == "/SleekEngine/sleeklocal-press2app" ||
			strings.HasPrefix(u.Path, "/SleekEngine/sleeklocal-press2app/")
	}
	if scheme == "http" && (host == "127.0.0.1" || host == "localhost") {
		return true
	}
	return false
}

func (s *daemonServer) collectAppLogs(p ipc.AppLogsParams) map[string]any {
	maxLines := p.Lines
	if maxLines <= 0 || maxLines > 300 {
		maxLines = 40
	}
	src := strings.ToLower(strings.TrimSpace(p.Source))
	if src == "" {
		src = "all"
	}

	previewLines := []string{}
	if src == "all" || src == "preview" {
		st := s.preview.Status()
		if st.Slug == p.Slug && len(st.Logs) > 0 {
			previewLines = st.Logs
		} else if p.Slug != "" {
			previewLogPath := filepath.Join(s.paths.LogsDir, fmt.Sprintf("preview-%s.log", p.Slug))
			previewLines = readTailRedacted(previewLogPath, maxLines)
		}
	}
	auditLines := []string{}
	if src == "all" || src == "audit" {
		auditLines = readTailRedacted(s.paths.AuditLog, maxLines)
	}

	combined := append([]string{}, previewLines...)
	if src == "all" && len(auditLines) > 0 {
		combined = append(combined, auditLines...)
	} else if src == "audit" {
		combined = auditLines
	}
	if len(combined) > maxLines {
		combined = combined[len(combined)-maxLines:]
	}
	return map[string]any{
		"slug":          p.Slug,
		"source":        src,
		"lines":         combined,
		"preview_lines": previewLines,
		"log_file":      filepath.Join(s.paths.LogsDir, fmt.Sprintf("preview-%s.log", p.Slug)),
	}
}

func readTailRedacted(path string, maxLines int) []string {
	b, err := os.ReadFile(path)
	if err != nil || len(b) == 0 {
		return []string{}
	}
	rawLines := strings.Split(strings.ReplaceAll(string(b), "\r\n", "\n"), "\n")
	out := make([]string, 0, len(rawLines))
	for _, l := range rawLines {
		t := strings.TrimSpace(l)
		if t != "" {
			out = append(out, ipc.RedactString(t))
		}
	}
	if len(out) > maxLines {
		out = out[len(out)-maxLines:]
	}
	return out
}

func (s *daemonServer) buildProjectStatus(ctx context.Context) map[string]any {
	recs, _ := s.store.ListApps(ctx)
	press := wpbridge.DiscoverLocalPressSites()
	previewSt := s.preview.Status()
	secSt, _ := s.vault.Status()

	appSummaries := make([]map[string]any, 0, len(recs))
	for _, r := range recs {
		entry := map[string]any{
			"slug":        r.Slug,
			"name":        r.Name,
			"starter_kit": r.StarterKit,
			"source_mode": r.SourceMode,
			"wp_url":      r.WPURL,
			"locked":      r.Locked,
			"screens":     r.ScreensCount,
		}
		if proj, err := s.projects.Load(r.Slug); err == nil {
			rep := project.CheckCompliance(proj, proj.Publish.LastExportedDir)
			entry["bridge_plugin_ready"] = proj.Source.BridgePluginReady
			entry["woo_store_api_ready"] = proj.Source.WooStoreAPIReady
			entry["custom_icon"] = proj.Publish.CustomIconPath != ""
			entry["compliance_status"] = rep.OverallStatus
			entry["compliance_passed"] = fmt.Sprintf("%d/%d", rep.PassCount, len(rep.Checks))
		}
		appSummaries = append(appSummaries, entry)
	}

	return map[string]any{
		"healthy":          true,
		"version":          Version,
		"home":             s.paths.Home,
		"expo_sdk_target":  project.TargetExpoSDK,
		"android_api":      project.TargetAndroidAPI,
		"daemon_pid":       os.Getpid(),
		"daemon_memory_mb": supervisor.CurrentProcessMemoryMB(),
		"apps_count":       len(appSummaries),
		"apps":             appSummaries,
		"preview":          previewSt,
		"local_press":      press,
		"secrets":          secSt,
		"mcp_tools_count":  len(mcp.AllTools()),
	}
}

func (s *daemonServer) buildPressDualStatus(ctx context.Context) map[string]any {
	press := wpbridge.DiscoverLocalPressSites()
	recs, _ := s.store.ListApps(ctx)

	pairedByPressSlug := map[string][]string{}
	for _, r := range recs {
		if proj, err := s.projects.Load(r.Slug); err == nil {
			if proj.Source.PressSlug != "" {
				pairedByPressSlug[proj.Source.PressSlug] = append(pairedByPressSlug[proj.Source.PressSlug], proj.Slug)
			}
		}
	}

	siteMaps := make([]map[string]any, 0, len(press.Sites))
	bridgeInstalledCount := 0
	for _, site := range press.Sites {
		if site.HasBridgePlugin {
			bridgeInstalledCount++
		}
		siteMaps = append(siteMaps, map[string]any{
			"press_slug":        site.Slug,
			"name":              site.Name,
			"url":               site.URL,
			"domain":            site.Domain,
			"https_enabled":     site.HTTPSEnabled,
			"has_woocommerce":   site.HasWooCommerce,
			"has_bridge_plugin": site.HasBridgePlugin,
			"paired_apps":       pairedByPressSlug[site.Slug],
		})
	}

	_, slpressErr := exec.LookPath("slpress")
	return map[string]any{
		"dual_loop_ready":        press.Installed && len(press.Sites) > 0,
		"press_installed":        press.Installed,
		"press_home":             press.PressHome,
		"slpress_cli_detected":   slpressErr == nil,
		"sites_count":            len(press.Sites),
		"bridge_installed_count": bridgeInstalledCount,
		"sites":                  siteMaps,
		"press2app_apps_count":   len(recs),
		"workflow_hint":          "Coordinate WordPress plugin/REST edits via `slpress mcp` and native mobile screens via `slpress2app mcp` in the same editor session.",
	}
}
