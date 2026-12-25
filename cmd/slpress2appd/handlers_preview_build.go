//go:build windows

package main

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ai"
	"github.com/SleekEngine/sleeklocal-press2app/internal/androidbuild"
	"github.com/SleekEngine/sleeklocal-press2app/internal/cloudbuild"
	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func (s *daemonServer) handlePreviewBuildRPC(ctx context.Context, callerPID uint32, req ipc.RPCRequest) (any, error) {
	switch req.Op {
	case ipc.OpPreviewQRStatus:
		return s.preview.Status(), nil

	case ipc.OpPreviewQRStart:
		var p ipc.PreviewQRStartParams
		if err := decodeRPCParams(req.Params, &p); err != nil {
			return nil, err
		}
		if err := config.ValidateSlug(p.Slug); err != nil {
			return nil, err
		}
		proj, err := s.projects.Load(p.Slug)
		if err != nil {
			return nil, err
		}
		if !s.callerIsTrustedStudio(callerPID) && proj.Locked {
			return nil, ipc.NewError(
				ipc.CodeProtectedAppBlocked,
				fmt.Sprintf("App %q is protected from AI edits; live preview can only be started from Press2App Studio.", p.Slug),
				"Start preview or turn off protection inside SleekLocal Press2App Studio.",
				false,
			)
		}
		return s.preview.Start(p.Slug, p.CleanCache), nil

	case ipc.OpPreviewQRStop:
		return s.preview.Stop(), nil

	case ipc.OpPreviewQRRestart:
		var p ipc.AppSlugParams
		if err := decodeRPCParams(req.Params, &p); err != nil {
			return nil, err
		}
		if err := config.ValidateSlug(p.Slug); err != nil {
			return nil, err
		}
		proj, err := s.projects.Load(p.Slug)
		if err != nil {
			return nil, err
		}
		if !s.callerIsTrustedStudio(callerPID) && proj.Locked {
			return nil, ipc.NewError(
				ipc.CodeProtectedAppBlocked,
				fmt.Sprintf("App %q is protected from AI edits; live preview can only be restarted from Press2App Studio.", p.Slug),
				"Restart preview or turn off protection inside SleekLocal Press2App Studio.",
				false,
			)
		}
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

	case ipc.OpAIModels:
		var p ai.DiscoverModelsRequest
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		return s.aiEngine.DiscoverModels(ctx, p.Provider), nil


	case ipc.OpAndroidToolchain:
		return s.android.DetectToolchain(), nil

	case ipc.OpAndroidBuildStart:
		var p ipc.AndroidBuildStartParams
		if err := decodeRPCParams(req.Params, &p); err != nil {
			return nil, err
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

	case ipc.OpCloudAccountStatus:
		var p ipc.CloudAccountStatusParams
		_ = json.Unmarshal(req.Params, &p)
		expoToken, _, _ := s.vault.GetSecret("expo_token")
		return s.cloud.AccountStatus(ctx, expoToken, p.Force), nil

	case ipc.OpCloudAccountLogin:
		res, err := s.cloud.StartBrowserLogin()
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "cloud.account.login", "", "browser_oauth")
		return res, nil

	case ipc.OpCloudAccountLogout:
		_ = s.vault.Delete("expo_token")
		res := s.cloud.Logout(ctx)
		_ = s.store.RecordAudit(ctx, "studio", "cloud.account.logout", "", "signed_out")
		return res, nil

	case ipc.OpCloudBuildStart:
		var p ipc.CloudBuildStartParams
		if err := decodeRPCParams(req.Params, &p); err != nil {
			return nil, err
		}
		expoToken, _, _ := s.vault.GetSecret("expo_token")
		res, err := s.cloud.StartBuild(cloudbuild.CloudBuildRequest{
			Slug:     p.Slug,
			Platform: p.Platform,
			Profile:  p.Profile,
		}, expoToken)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "cloud.build.start", p.Slug, fmt.Sprintf("platform=%s profile=%s", res.Platform, res.Profile))
		return res, nil

	case ipc.OpCloudBuildStatus:
		return s.cloud.Status(), nil

	case ipc.OpCloudBuildRefresh:
		expoToken, _, _ := s.vault.GetSecret("expo_token")
		return s.cloud.RefreshStatus(ctx, expoToken), nil

	case ipc.OpCloudBuildCancel:
		res := s.cloud.CancelBuild()
		_ = s.store.RecordAudit(ctx, "studio", "cloud.build.cancel", res.Slug, res.Phase)
		return res, nil

	case ipc.OpCloudSigningSetup:
		var p ipc.CloudSigningSetupParams
		if err := decodeRPCParams(req.Params, &p); err != nil {
			return nil, err
		}
		expoToken, _, _ := s.vault.GetSecret("expo_token")
		res, err := s.cloud.OpenSigningSetup(p.Slug, p.Platform, p.Profile, expoToken)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "cloud.signing.setup", p.Slug, fmt.Sprintf("platform=%s profile=%s", p.Platform, p.Profile))
		return res, nil

	default:
		return nil, errUnhandledOp
	}
}
