//go:build windows

package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ai"
	"github.com/SleekEngine/sleeklocal-press2app/internal/androidbuild"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func (s *daemonServer) handlePreviewBuildRPC(ctx context.Context, callerPID uint32, req ipc.RPCRequest) (any, error) {
	switch req.Op {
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
		return nil, errUnhandledOp
	}
}
