//go:build windows

package main

import (
	"context"
	"encoding/json"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func (s *daemonServer) handleTemplateRPC(ctx context.Context, _ uint32, req ipc.RPCRequest) (any, error) {
	switch req.Op {
	case ipc.OpTemplateSave:
		var p ipc.TemplateSaveParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		meta, err := s.projects.SaveAsTemplate(p)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "template.save", p.AppSlug, meta.Slug)
		return meta, nil

	case ipc.OpTemplateList:
		return s.projects.ListTemplates()

	case ipc.OpTemplateDelete:
		var p ipc.TemplateDeleteParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		if err := s.projects.DeleteTemplate(p.Slug); err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "template.delete", "", p.Slug)
		return map[string]any{"deleted": p.Slug}, nil

	case ipc.OpTemplateExportFile:
		var p ipc.TemplateExportFileParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		res, err := s.projects.ExportTemplateFile(p.Slug, p.OutputPath)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "template.export_file", "", res.OutputPath)
		return res, nil

	case ipc.OpTemplateImportFile:
		var p ipc.TemplateImportFileParams
		if err := json.Unmarshal(req.Params, &p); err != nil {
			return nil, err
		}
		meta, err := s.projects.ImportTemplateFile(p.SourcePath)
		if err != nil {
			return nil, err
		}
		_ = s.store.RecordAudit(ctx, "studio", "template.import_file", "", meta.Slug)
		return meta, nil

	default:
		return nil, errUnhandledOp
	}
}
