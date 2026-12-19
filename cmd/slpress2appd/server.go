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
	"runtime"
	"runtime/debug"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ai"
	"github.com/SleekEngine/sleeklocal-press2app/internal/androidbuild"
	"github.com/SleekEngine/sleeklocal-press2app/internal/bridgegen"
	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/mcp"
	"github.com/SleekEngine/sleeklocal-press2app/internal/project"
	"github.com/SleekEngine/sleeklocal-press2app/internal/state"
	"github.com/SleekEngine/sleeklocal-press2app/internal/supervisor"
	"github.com/SleekEngine/sleeklocal-press2app/internal/tray"
	"github.com/SleekEngine/sleeklocal-press2app/internal/updater"
	"github.com/SleekEngine/sleeklocal-press2app/internal/wpbridge"
	"golang.org/x/sys/windows"
)

type daemonServer struct {
	mu                sync.Mutex
	homeRes           config.HomeResolution
	paths             config.Paths
	cfg               config.GlobalConfig
	store             *state.Store
	projects          *project.Manager
	vault             *supervisor.SecretVault
	aiEngine          *ai.Engine
	job               *supervisor.Job
	preview           *supervisor.PreviewManager
	android           *androidbuild.BuildManager
	trayMode          bool
	startedAt         time.Time
	cancelFn          context.CancelFunc
	callerExeResolver func(uint32) string
}

func newDaemonServer(homeRes config.HomeResolution, paths config.Paths, cfg config.GlobalConfig, store *state.Store, trayMode bool) (*daemonServer, error) {
	job, err := supervisor.NewJob()
	if err != nil {
		return nil, err
	}
	projects := project.NewManager(paths.AppsDir, paths.ExportsDir)
	vault := supervisor.NewSecretVault(paths.SecretsFile)
	aiEng := ai.NewEngine(projects, vault)
	previewMgr := supervisor.NewPreviewManager(paths, func(slug, targetDir string, hotSyncOnly bool) error {
		if hotSyncOnly {
			return projects.HotSyncPreviewFiles(slug, targetDir)
		}
		_, expErr := projects.ExportExpoProject(ipc.ExportExpoParams{
			Slug:       slug,
			OutputDir:  targetDir,
			IncludeCI:  false,
			IncludeEAS: false,
		})
		return expErr
	})
	androidMgr := androidbuild.NewBuildManager(paths, func(slug, targetDir string) error {
		_, expErr := projects.ExportExpoProject(ipc.ExportExpoParams{
			Slug:       slug,
			OutputDir:  targetDir,
			IncludeCI:  false,
			IncludeEAS: false,
		})
		return expErr
	})
	srv := &daemonServer{
		homeRes:           homeRes,
		paths:             paths,
		cfg:               cfg,
		store:             store,
		projects:          projects,
		vault:             vault,
		aiEngine:          aiEng,
		job:               job,
		preview:           previewMgr,
		android:           androidMgr,
		trayMode:          trayMode,
		startedAt:         time.Now(),
		callerExeResolver: queryProcessExeFullPath,
	}
	srv.syncDiskProjectsToDB(context.Background())
	return srv, nil
}

func queryProcessExeFullPath(pid uint32) string {
	if pid == 0 {
		return ""
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return ""
	}
	defer windows.CloseHandle(h)
	buf := make([]uint16, 1024)
	size := uint32(len(buf))
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &size); err != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(windows.UTF16ToString(buf[:size])))
}

func (s *daemonServer) callerExe(callerPID uint32) string {
	if callerPID == 0 {
		return ""
	}
	if s.callerExeResolver != nil {
		return strings.ToLower(strings.TrimSpace(s.callerExeResolver(callerPID)))
	}
	return queryProcessExeFullPath(callerPID)
}

func (s *daemonServer) callerInSameInstallDir(fullExePath string) bool {
	if !filepath.IsAbs(fullExePath) {
		// Basename-only mock in unit tests.
		return true
	}
	self, err := os.Executable()
	if err != nil {
		return false
	}
	return strings.EqualFold(filepath.Clean(filepath.Dir(fullExePath)), filepath.Clean(filepath.Dir(self)))
}

func (s *daemonServer) callerIsTrustedStudio(callerPID uint32) bool {
	if callerPID == 0 || callerPID == uint32(os.Getpid()) {
		return true
	}
	exe := s.callerExe(callerPID)
	base := strings.ToLower(filepath.Base(exe))
	if base != "slpress2app-desktop.exe" && base != "slpress2app-desktop" {
		return false
	}
	return s.callerInSameInstallDir(exe)
}

func (s *daemonServer) callerIsTrustedCLI(callerPID uint32) bool {
	if callerPID == 0 || callerPID == uint32(os.Getpid()) {
		return false
	}
	exe := s.callerExe(callerPID)
	base := strings.ToLower(filepath.Base(exe))
	if base != "slpress2app.exe" && base != "slpress2app" {
		return false
	}
	return s.callerInSameInstallDir(exe)
}

// callerIsUntrustedForLock uses a strict allowlist: any caller other than the trusted sibling
// slpress2app-desktop.exe (or in-process daemon calls) is treated as an untrusted/agent caller
// for AI Lock enforcement, preventing bypass via renamed binaries or custom scripts.
func (s *daemonServer) callerIsUntrustedForLock(callerPID uint32) bool {
	return !s.callerIsTrustedStudio(callerPID)
}

func (s *daemonServer) syncDiskProjectsToDB(ctx context.Context) {
	validOnDisk := map[string]bool{}
	if entries, err := os.ReadDir(s.paths.AppsDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() {
				continue
			}
			proj, err := s.projects.Load(e.Name())
			if err != nil {
				fmt.Fprintf(os.Stderr, "Warning: skipping unreadable app %q during startup sync: %v\n", e.Name(), err)
				continue
			}
			validOnDisk[proj.Slug] = true
			_ = s.upsertProjectSummary(ctx, proj)
		}
	}
	// Prune orphan or corrupt SQLite rows whose on-disk app.json cannot be loaded.
	if recs, err := s.store.ListApps(ctx); err == nil {
		for _, r := range recs {
			if !validOnDisk[r.Slug] {
				_ = s.store.DeleteApp(ctx, r.Slug)
			}
		}
	}
}

func (s *daemonServer) upsertProjectSummary(ctx context.Context, proj project.AppProject) error {
	return s.store.UpsertApp(ctx, state.AppRecord{
		Slug:         proj.Slug,
		Name:         proj.Name,
		StarterKit:   proj.StarterKit,
		SourceMode:   proj.Source.Mode,
		WPURL:        proj.Source.WPURL,
		BundleID:     proj.Publish.BundleID,
		PrimaryHex:   proj.Theme.PrimaryHex,
		Pinned:       proj.Pinned,
		Locked:       proj.Locked,
		Group:        proj.Group,
		Tags:         proj.Tags,
		ScreensCount: len(proj.Screens),
		CreatedAt:    proj.CreatedAt,
		UpdatedAt:    proj.UpdatedAt,
	})
}

func (s *daemonServer) Run(parentCtx context.Context) error {
	ctx, cancel := context.WithCancel(parentCtx)
	s.cancelFn = cancel
	defer cancel()
	defer s.android.Close()
	defer s.preview.Stop()
	defer s.job.Close()

	pipeSrv, err := ipc.NewPipeServer(ipc.DefaultPipeName, s.handleRPC)
	if err != nil {
		return err
	}
	defer pipeSrv.Destroy()

	if err := pipeSrv.Bind(); err != nil {
		return err
	}

	var trayHost *tray.Host
	if s.trayMode {
		trayHost, _ = tray.Start(tray.Callbacks{
			OnOpenStudio: func() { s.launchDesktopUI() },
			OnQuit:       func() { cancel() },
		})
		if trayHost != nil {
			defer trayHost.Stop()
		}
	}

	ready := make(chan struct{})
	return pipeSrv.Serve(ctx, ready)
}

func (s *daemonServer) launchDesktopUI() {
	self, err := os.Executable()
	if err != nil {
		return
	}
	desktopExe := filepath.Join(filepath.Dir(self), "slpress2app-desktop.exe")
	if _, err := os.Stat(desktopExe); err != nil {
		return
	}
	cmd := exec.Command(desktopExe)
	cmd.Dir = s.paths.Home
	cmd.SysProcAttr = &syscall.SysProcAttr{
		CreationFlags: windows.DETACHED_PROCESS | windows.CREATE_NEW_PROCESS_GROUP,
	}
	if err := cmd.Start(); err == nil && cmd.Process != nil {
		_ = cmd.Process.Release()
	}
}

func (s *daemonServer) handleRPC(ctx context.Context, callerPID uint32, req ipc.RPCRequest) (any, error) {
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

	case ipc.OpAppList:
		recs, err := s.store.ListApps(ctx)
		if err != nil {
			return nil, err
		}
		out := make([]ipc.AppSummary, 0, len(recs))
		for _, r := range recs {
			out = append(out, r.ToSummary())
		}
		return out, nil

	case ipc.OpAppGet:
		var p ipc.AppSlugParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return s.projects.Load(p.Slug)

	case ipc.OpAppCreate:
		var p ipc.AppCreateParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		proj, err := s.projects.Create(p)
		if err != nil {
			return nil, err
		}
		if err := s.upsertProjectSummary(ctx, proj); err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "app.create", proj.Slug, proj.StarterKit)
		return proj, nil

	case ipc.OpAppSave:
		var proj project.AppProject
		if err := json.Unmarshal(req.Params, &proj); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Invalid app payload: %v", err), "", false)
		}
		saved, err := s.projects.SaveFromStudio(proj, s.callerIsUntrustedForLock(callerPID))
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, saved)
		s.preview.ScheduleHotSync(saved.Slug)
		return saved, nil

	case ipc.OpAppDelete:
		var p ipc.AppSlugParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		// Block deleting an AI-Locked app from non-Studio callers (CLI/MCP/external processes).
		if proj, loadErr := s.projects.Load(p.Slug); loadErr == nil && proj.Locked {
			if s.callerIsUntrustedForLock(callerPID) {
				return nil, ipc.NewError(
					ipc.CodeProtectedAppBlocked,
					fmt.Sprintf("App %q is AI-Locked and cannot be deleted outside Press2App Studio.", p.Slug),
					"Unlock and delete the app inside SleekLocal Press2App Studio.",
					false,
				)
			}
		}
		if err := s.projects.Delete(p.Slug); err != nil {
			return nil, err
		}
		if err := s.store.DeleteApp(ctx, p.Slug); err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "app.delete", p.Slug, "")
		return map[string]any{"deleted": p.Slug}, nil

	case ipc.OpAppClone:
		var p ipc.AppCloneParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		proj, err := s.projects.Clone(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		return proj, nil

	case ipc.OpAppMetaUpdate:
		var p ipc.AppMetaUpdateParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if proj, loadErr := s.projects.Load(p.Slug); loadErr == nil && proj.Locked && s.callerIsUntrustedForLock(callerPID) {
			return nil, ipc.NewError(
				ipc.CodeProtectedAppBlocked,
				fmt.Sprintf("App %q is locked; metadata cannot be changed outside Press2App Studio.", p.Slug),
				"Unlock the app inside SleekLocal Press2App Studio.",
				false,
			)
		}
		proj, err := s.projects.UpdateMeta(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		return proj, nil

	case ipc.OpAppLock:
		var p ipc.AppLockParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if !p.Locked && !s.callerIsTrustedStudio(callerPID) {
			// Unlock strictly requires the trusted sibling slpress2app-desktop.exe or an explicit
			// user-confirmed command from the trusted sibling slpress2app.exe CLI binary.
			if !(s.callerIsTrustedCLI(callerPID) && p.CLIUserConfirmed) {
				return nil, ipc.NewError(
					ipc.CodeProtectedAppBlocked,
					"External processes and AI/MCP clients cannot unlock a locked app.",
					"Unlock this app manually inside SleekLocal Press2App Studio (Design -> Inspector -> Screen Lock).",
					false,
				)
			}
		}
		proj, err := s.projects.SetAppLock(p.Slug, p.Locked)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		actor := "studio"
		if s.callerIsUntrustedForLock(callerPID) {
			actor = "cli"
		}
		_ = s.store.RecordAudit(ctx, actor, "app.lock", p.Slug, fmt.Sprintf("locked=%t", p.Locked))
		return proj, nil

	case ipc.OpScreenList:
		var p ipc.AppSlugParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		proj, err := s.projects.Load(p.Slug)
		if err != nil {
			return nil, err
		}
		return proj.Screens, nil

	case ipc.OpScreenAdd:
		var p ipc.ScreenAddParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if s.callerIsUntrustedForLock(callerPID) {
			p.FromAgent = true
		}
		proj, err := s.projects.AddScreen(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		s.preview.ScheduleHotSync(proj.Slug)
		return proj, nil

	case ipc.OpScreenLock:
		var p ipc.ScreenLockParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if !p.Locked && s.callerIsUntrustedForLock(callerPID) {
			return nil, ipc.NewError(
				ipc.CodeProtectedScreenBlocked,
				"External processes and AI/MCP clients cannot unlock a protected screen.",
				"Unlock the screen inside Press2App Studio.",
				false,
			)
		}
		proj, err := s.projects.SetScreenLock(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		return proj, nil

	case ipc.OpBlockAdd:
		var p ipc.BlockAddParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if s.callerIsUntrustedForLock(callerPID) {
			p.FromAgent = true
		}
		proj, blk, err := s.projects.AddBlock(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		s.preview.ScheduleHotSync(proj.Slug)
		return map[string]any{"project": proj, "block": blk}, nil

	case ipc.OpBlockUpdate:
		var p ipc.BlockUpdateParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if s.callerIsUntrustedForLock(callerPID) {
			p.FromAgent = true
		}
		proj, blk, err := s.projects.UpdateBlock(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		s.preview.ScheduleHotSync(proj.Slug)
		return map[string]any{"project": proj, "block": blk}, nil

	case ipc.OpBlockReorder:
		var p ipc.BlockReorderParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if s.callerIsUntrustedForLock(callerPID) {
			p.FromAgent = true
		}
		proj, err := s.projects.ReorderBlocks(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		s.preview.ScheduleHotSync(proj.Slug)
		return proj, nil

	case ipc.OpBlockDelete:
		var p ipc.BlockDeleteParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if s.callerIsUntrustedForLock(callerPID) {
			p.FromAgent = true
		}
		proj, err := s.projects.DeleteBlock(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		s.preview.ScheduleHotSync(proj.Slug)
		return proj, nil

	case ipc.OpThemeUpdate:
		var p ipc.ThemeUpdateParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if s.callerIsUntrustedForLock(callerPID) {
			p.FromAgent = true
		}
		proj, err := s.projects.UpdateTheme(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		s.preview.ScheduleHotSync(proj.Slug)
		return proj, nil

	case ipc.OpSnapshotList:
		var p ipc.AppSlugParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return s.projects.ListSnapshots(p.Slug)

	case ipc.OpSnapshotCreate:
		var p ipc.SnapshotCreateParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		meta, err := s.projects.CreateSnapshot(p.Slug, p.Label, p.Auto)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordSnapshot(ctx, meta.ID, p.Slug, meta.Label, meta.Auto, "", meta.CreatedAt)
		return meta, nil

	case ipc.OpSnapshotRestore:
		var p ipc.SnapshotRestoreParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if s.callerIsUntrustedForLock(callerPID) {
			p.FromAgent = true
		}
		proj, err := s.projects.RestoreSnapshot(p.Slug, p.SnapshotID, p.FromAgent)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		s.preview.ScheduleHotSync(proj.Slug)
		return proj, nil

	case ipc.OpSnapshotDelete:
		var p ipc.SnapshotDeleteParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		// Block deleting snapshots of a locked app from non-Studio callers.
		if proj, loadErr := s.projects.Load(p.Slug); loadErr == nil && proj.Locked {
			if s.callerIsUntrustedForLock(callerPID) {
				return nil, ipc.NewError(
					ipc.CodeProtectedAppBlocked,
					fmt.Sprintf("App %q is locked; snapshots cannot be deleted outside Press2App Studio.", p.Slug),
					"Manage snapshots inside SleekLocal Press2App Studio.",
					false,
				)
			}
		}
		if err := s.projects.DeleteSnapshot(p.Slug, p.SnapshotID); err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "snapshot.delete", p.Slug, p.SnapshotID)
		return map[string]any{"deleted": p.SnapshotID}, nil

	case ipc.OpExportExpo:
		var p ipc.ExportExpoParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		res, err := s.projects.ExportExpoProject(p)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "export.expo", p.Slug, res.OutputDir)
		go func() {
			runtime.GC()
			debug.FreeOSMemory()
		}()
		return res, nil

	case ipc.OpPreviewQRStatus:
		return s.preview.Status(), nil

	case ipc.OpPreviewQRStart:
		var p ipc.PreviewQRStartParams
		_ = json.Unmarshal(req.Params, &p)
		return s.preview.Start(p.Slug, p.CleanCache), nil

	case ipc.OpPreviewQRStop:
		return s.preview.Stop(), nil

	case ipc.OpPreviewQRRestart:
		var p ipc.AppSlugParams
		_ = json.Unmarshal(req.Params, &p)
		return s.preview.RestartClean(p.Slug), nil

	case ipc.OpAppIconSet:
		var p ipc.AppIconSetParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if proj, loadErr := s.projects.Load(p.Slug); loadErr == nil && proj.Locked && s.callerIsUntrustedForLock(callerPID) {
			return nil, ipc.NewError(
				ipc.CodeProtectedAppBlocked,
				fmt.Sprintf("App %q is locked; app icon cannot be changed outside Press2App Studio.", p.Slug),
				"Unlock the app inside SleekLocal Press2App Studio.",
				false,
			)
		}
		info, err := s.projects.SetCustomIcon(p.Slug, p.SourcePath)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "app.icon.set", p.Slug, fmt.Sprintf("%dx%d", info.Width, info.Height))
		go func() {
			runtime.GC()
			debug.FreeOSMemory()
		}()
		return info, nil

	case ipc.OpAppIconGet:
		var p ipc.AppSlugParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return s.projects.GetCustomIcon(p.Slug)

	case ipc.OpAppIconClear:
		var p ipc.AppSlugParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if proj, loadErr := s.projects.Load(p.Slug); loadErr == nil && proj.Locked && s.callerIsUntrustedForLock(callerPID) {
			return nil, ipc.NewError(
				ipc.CodeProtectedAppBlocked,
				fmt.Sprintf("App %q is locked; app icon cannot be cleared outside Press2App Studio.", p.Slug),
				"Unlock the app inside SleekLocal Press2App Studio.",
				false,
			)
		}
		if err := s.projects.ClearCustomIcon(p.Slug); err != nil {
			return nil, err
		}
		return project.CustomIconInfo{Configured: false}, nil

	case ipc.OpAppScreenshot:
		var p ipc.AppScreenshotParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return s.projects.CaptureScreenScreenshot(p.Slug, p.ScreenID, p.Theme, s.paths.TmpScreenshots, 430, 932)

	case ipc.OpAppScreenshotPack:
		var p ipc.AppScreenshotPackParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		res, err := s.projects.ExportStoreScreenshotPack(p.Slug, p.Theme)
		go func() {
			runtime.GC()
			debug.FreeOSMemory()
		}()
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

	case ipc.OpAIChat:
		var p ai.ChatRequest
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		res, err := s.aiEngine.Run(ctx, p)
		if err != nil {
			return nil, err
		}
		if res.Project != nil {
			_ = s.upsertProjectSummary(ctx, *res.Project)
			s.preview.ScheduleHotSync(res.Project.Slug)
			_ = s.store.RecordAudit(ctx, "ai", "ai.build", res.Project.Slug, fmt.Sprintf("provider=%s changes=%d", res.Provider, len(res.Changes)))
		}
		return res, nil

	case ipc.OpAIApplyPlan:
		var p ai.ApplyPlanRequest
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		updated, snapID, changes, err := s.aiEngine.ApplyOps(p.Slug, p.Label, p.Ops)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, updated)
		s.preview.ScheduleHotSync(updated.Slug)
		_ = s.store.RecordAudit(ctx, "ai", "ai.apply_plan", updated.Slug, fmt.Sprintf("changes=%d", len(changes)))
		return ai.ChatResponse{
			Mode:       "build",
			Summary:    fmt.Sprintf("Applied %d planned change(s).", len(changes)),
			Changes:    changes,
			SnapshotID: snapID,
			Project:    &updated,
		}, nil

	case ipc.OpAICancel:
		var p ipc.AICancelParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return map[string]any{"cancelled": s.aiEngine.Cancel(p.RequestID)}, nil

	case ipc.OpAIFixError:
		var p ai.FixErrorRequest
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return s.aiEngine.FixError(ctx, p)

	case ipc.OpAITestConnection:
		var p ai.TestConnectionRequest
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return s.aiEngine.TestConnection(ctx, p), nil

	case ipc.OpAIOllamaModels:
		return s.aiEngine.DiscoverOllamaModels(ctx), nil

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

	case ipc.OpAppComplianceCheck:
		var p ipc.ComplianceCheckParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		proj, err := s.projects.Load(p.Slug)
		if err != nil {
			return nil, err
		}
		return project.CheckCompliance(proj, p.ExportDir), nil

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

	case ipc.OpAndroidToolchain:
		return s.android.DetectToolchain(), nil

	case ipc.OpAndroidBuildStart:
		var p ipc.AndroidBuildStartParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, ipc.NewError(ipc.CodeInvalidArgument, err.Error(), "", false)
		}
		var signing *androidbuild.ReleaseSigningConfig
		if !p.Debug {
			if proj, loadErr := s.projects.Load(p.Slug); loadErr == nil {
				storePass, _, _ := s.vault.GetSecret("android_keystore_store_pass:" + proj.Slug)
				keyPass, _, _ := s.vault.GetSecret("android_keystore_key_pass:" + proj.Slug)
				if proj.Publish.AndroidKeystorePath != "" || proj.Publish.AndroidKeyAlias != "" || storePass != "" || keyPass != "" {
					signing = &androidbuild.ReleaseSigningConfig{
						KeystorePath:  proj.Publish.AndroidKeystorePath,
						KeyAlias:      proj.Publish.AndroidKeyAlias,
						StorePassword: storePass,
						KeyPassword:   keyPass,
					}
				}
			}
		}
		res, err := s.android.Start(androidbuild.BuildRequest{
			Slug:      p.Slug,
			Format:    p.Format,
			Debug:     p.Debug,
			ExportDir: p.ExportDir,
			Signing:   signing,
		})
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "android.build.start", p.Slug, fmt.Sprintf("format=%s debug=%t", res.Format, res.Debug))
		return res, nil

	case ipc.OpAndroidBuildStatus:
		return s.android.Status(), nil

	case ipc.OpAndroidBuildCancel:
		res := s.android.Cancel()
		_ = s.store.RecordAudit(ctx, "studio", "android.build.cancel", res.Slug, res.Phase)
		return res, nil

	default:
		return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown operation %q.", req.Op), "", false)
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
