//go:build windows

package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ai"
	"github.com/SleekEngine/sleeklocal-press2app/internal/androidbuild"
	"github.com/SleekEngine/sleeklocal-press2app/internal/cloudbuild"
	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/project"
	"github.com/SleekEngine/sleeklocal-press2app/internal/state"
	"github.com/SleekEngine/sleeklocal-press2app/internal/supervisor"
	"github.com/SleekEngine/sleeklocal-press2app/internal/tray"
	"golang.org/x/sys/windows"
)

var errUnhandledOp = errors.New("unhandled op")

type daemonServer struct {
	mu                sync.Mutex
	slugSyncMu        sync.Mutex
	slugSyncLocks     map[string]*slugSyncEntry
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
	cloud             *cloudbuild.Manager
	trayMode          bool
	startedAt         time.Time
	cancelFn          context.CancelFunc
	callerExeResolver func(uint32) string
}

type slugSyncEntry struct {
	mu   sync.Mutex
	refs int
}

func (s *daemonServer) lockSlugSync(slug string) func() {
	s.slugSyncMu.Lock()
	if s.slugSyncLocks == nil {
		s.slugSyncLocks = map[string]*slugSyncEntry{}
	}
	entry, ok := s.slugSyncLocks[slug]
	if !ok {
		entry = &slugSyncEntry{}
		s.slugSyncLocks[slug] = entry
	}
	entry.refs++
	s.slugSyncMu.Unlock()

	entry.mu.Lock()
	return func() {
		entry.mu.Unlock()
		s.slugSyncMu.Lock()
		entry.refs--
		if entry.refs == 0 && s.slugSyncLocks[slug] == entry {
			delete(s.slugSyncLocks, slug)
		}
		s.slugSyncMu.Unlock()
	}
}

func newDaemonServer(homeRes config.HomeResolution, paths config.Paths, cfg config.GlobalConfig, store *state.Store, trayMode bool) (*daemonServer, error) {
	job, err := supervisor.NewJob()
	if err != nil {
		return nil, err
	}
	projects := project.NewManager(paths.AppsDir, paths.ExportsDir)
	projects.SetTemplatesDir(paths.TemplatesDir)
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
	androidMgr := androidbuild.NewBuildManager(paths, func(ctx context.Context, slug, targetDir string) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		_, expErr := projects.ExportExpoProject(ipc.ExportExpoParams{
			Slug:       slug,
			OutputDir:  targetDir,
			IncludeCI:  false,
			IncludeEAS: false,
		})
		return expErr
	})
	cloudMgr := cloudbuild.NewManager(
		paths,
		func(slug, targetDir string) error {
			_, expErr := projects.ExportExpoProject(ipc.ExportExpoParams{
				Slug:       slug,
				OutputDir:  targetDir,
				IncludeCI:  false,
				IncludeEAS: true,
			})
			return expErr
		},
		func(slug string) string {
			if proj, loadErr := projects.Load(slug); loadErr == nil {
				return strings.TrimSpace(proj.Publish.EASProjectID)
			}
			return ""
		},
		func(slug, projectID string) error {
			return projects.ApplyWithLock(slug, func(tx *project.LockedProjectTx) error {
				proj, loadErr := tx.Load()
				if loadErr != nil {
					return loadErr
				}
				proj.Publish.EASProjectID = strings.TrimSpace(projectID)
				return tx.Save(proj)
			})
		},
	)
	srv := &daemonServer{
		slugSyncLocks: map[string]*slugSyncEntry{},
		homeRes:       homeRes,
		paths:         paths,
		cfg:           cfg,
		store:         store,
		projects:      projects,
		vault:         vault,
		aiEngine:      aiEng,
		job:           job,
		preview:       previewMgr,
		android:       androidMgr,
		cloud:         cloudMgr,
		trayMode:      trayMode,
		startedAt:     time.Now(),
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
		// Basename-only mock is permitted strictly when a unit-test resolver hook is installed.
		return s.callerExeResolver != nil
	}
	self, err := os.Executable()
	if err != nil {
		return false
	}
	resolvedCaller, err := filepath.EvalSymlinks(fullExePath)
	if err != nil {
		return false
	}
	resolvedSelf, err := filepath.EvalSymlinks(self)
	if err != nil {
		return false
	}
	return strings.EqualFold(filepath.Clean(filepath.Dir(resolvedCaller)), filepath.Clean(filepath.Dir(resolvedSelf)))
}

func (s *daemonServer) callerIsTrustedStudio(callerPID uint32) bool {
	if callerPID == 0 {
		return false
	}
	if callerPID == uint32(os.Getpid()) {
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
			if proj.Slug != e.Name() {
				fmt.Fprintf(os.Stderr, "Warning: skipping mismatched app directory %q (manifest slug %q) during startup sync\n", e.Name(), proj.Slug)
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
	unlock := s.lockSlugSync(proj.Slug)
	defer unlock()
	// Verify app still exists on disk under the per-slug sync lock so a concurrent delete
	// can never be resurrected in state.db by a lagging save summary upsert.
	if _, err := os.Stat(filepath.Join(s.paths.AppsDir, proj.Slug, "app.json")); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			_ = s.store.DeleteApp(ctx, proj.Slug)
			return nil
		}
	}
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
	defer s.cloud.Close()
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
	if res, err := s.handleAppRPC(ctx, callerPID, req); !errors.Is(err, errUnhandledOp) {
		return res, err
	}
	if res, err := s.handleTemplateRPC(ctx, callerPID, req); !errors.Is(err, errUnhandledOp) {
		return res, err
	}
	if res, err := s.handlePreviewBuildRPC(ctx, callerPID, req); !errors.Is(err, errUnhandledOp) {
		return res, err
	}
	if res, err := s.handleSystemRPC(ctx, callerPID, req); !errors.Is(err, errUnhandledOp) {
		return res, err
	}
	return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown operation %q.", req.Op), "", false)
}
