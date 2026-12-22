//go:build windows

package main

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"runtime/debug"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/project"
)

func decodeRPCParams(raw json.RawMessage, dst any) error {
	if err := json.Unmarshal(raw, dst); err != nil {
		return ipc.NewError(ipc.CodeInvalidArgument, "Could not read app data. Please refresh and try again.", "", false)
	}
	return nil
}

func (s *daemonServer) handleAppRPC(ctx context.Context, callerPID uint32, req ipc.RPCRequest) (any, error) {
	switch req.Op {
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
		if err := decodeRPCParams(req.Params, &proj); err != nil {
			return nil, err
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
		unlockSync := s.lockSlugSync(p.Slug)
		defer unlockSync()
		if err := s.projects.Delete(p.Slug, s.callerIsUntrustedForLock(callerPID)); err != nil {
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
		proj, err := s.projects.UpdateMeta(p, s.callerIsUntrustedForLock(callerPID))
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
					"External tools and AI assistants cannot unlock a protected app.",
					"Unlock this app inside SleekLocal Press2App Studio (Design → Inspector → App Protection).",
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
				"External tools and AI assistants cannot unlock a protected page.",
				"Unlock the page inside Press2App Studio.",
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

	case ipc.OpPresetApply:
		var p ipc.PresetApplyParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if s.callerIsUntrustedForLock(callerPID) {
			p.FromAgent = true
		}
		proj, err := s.projects.ApplySectionPreset(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		s.preview.ScheduleHotSync(proj.Slug)
		return proj, nil

	case ipc.OpTabsUpdate:
		var p ipc.TabsUpdateParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if s.callerIsUntrustedForLock(callerPID) {
			p.FromAgent = true
		}
		proj, err := s.projects.UpdateBottomTabs(p)
		if err != nil {
			return nil, err
		}
		_ = s.upsertProjectSummary(ctx, proj)
		s.preview.ScheduleHotSync(proj.Slug)
		return proj, nil

	case ipc.OpSystemScreensUpdate:
		var p ipc.SystemScreensUpdateParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if s.callerIsUntrustedForLock(callerPID) {
			p.FromAgent = true
		}
		proj, err := s.projects.UpdateSystemScreens(p)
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
		if err := s.projects.DeleteSnapshot(p.Slug, p.SnapshotID, s.callerIsUntrustedForLock(callerPID)); err != nil {
			return nil, err
		}
		_ = s.store.DeleteSnapshot(ctx, p.Slug, p.SnapshotID)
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


	case ipc.OpAppIconSet:
		var p ipc.AppIconSetParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		info, err := s.projects.SetCustomIcon(p.Slug, p.SourcePath, s.callerIsUntrustedForLock(callerPID))
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "app.icon.set", p.Slug, fmt.Sprintf("%dx%d", info.Width, info.Height))
		s.preview.ScheduleHotSync(p.Slug)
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
		if err := s.projects.ClearCustomIcon(p.Slug, s.callerIsUntrustedForLock(callerPID)); err != nil {
			return nil, err
		}
		s.preview.ScheduleHotSync(p.Slug)
		return project.CustomIconInfo{Configured: false}, nil

	case ipc.OpAppMediaImport:
		var p ipc.AppMediaImportParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		item, err := s.projects.ImportProjectMedia(p.Slug, p.SourcePath, s.callerIsUntrustedForLock(callerPID))
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "app.media.import", p.Slug, item.Filename)
		s.preview.ScheduleHotSync(p.Slug)
		return item, nil

	case ipc.OpAppMediaList:
		var p ipc.AppSlugParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return s.projects.ListProjectMedia(p.Slug)

	case ipc.OpAppMediaDelete:
		var p ipc.AppMediaDeleteParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if err := s.projects.DeleteProjectMedia(p.Slug, p.Filename, s.callerIsUntrustedForLock(callerPID)); err != nil {
			return nil, err
		}
		s.preview.ScheduleHotSync(p.Slug)
		return map[string]any{"deleted": p.Filename}, nil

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

	default:
		return nil, errUnhandledOp
	}
}
