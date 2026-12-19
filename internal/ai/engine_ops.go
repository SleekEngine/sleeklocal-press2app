package ai

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"regexp"
	"strings"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/project"
)

var (
	hexColorRe = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
)

// Engine orchestrates built-in BYOK AI Helper requests inside slpress2appd.

func resolveTargetScreenID(proj project.AppProject, op PatchOp) string {
	sid := strings.TrimSpace(op.ScreenID)
	if sid != "" {
		return sid
	}
	if op.BlockID != "" {
		for _, scr := range proj.Screens {
			for _, blk := range scr.Blocks {
				if blk.ID == op.BlockID {
					return scr.ID
				}
			}
		}
	}
	if len(proj.Screens) > 0 {
		return proj.Screens[0].ID
	}
	return ""
}

func validatePatchOps(proj project.AppProject, ops []PatchOp, enforceLock bool) error {
	validBlocks := map[string]bool{}
	for _, b := range project.BuiltInBlockCatalog() {
		validBlocks[b.Type] = true
	}
	validPresets := map[string]bool{}
	for _, p := range project.BuiltInSectionPresets() {
		validPresets[p.ID] = true
	}

	for i, op := range ops {
		targetScreenID := ""
		switch op.Op {
		case "add_block", "update_block", "delete_block", "reorder_blocks", "apply_preset":
			targetScreenID = resolveTargetScreenID(proj, op)
		default:
			targetScreenID = strings.TrimSpace(op.ScreenID)
		}

		if enforceLock {
			if err := project.CheckAgentWriteAllowed(proj, targetScreenID, op.BlockID, true); err != nil {
				return err
			}
			if op.Op == "reorder_blocks" && targetScreenID != "" {
				for _, scr := range proj.Screens {
					if scr.ID == targetScreenID {
						byID := map[string]project.Block{}
						for _, b := range scr.Blocks {
							byID[b.ID] = b
						}
						reordered := make([]project.Block, 0, len(scr.Blocks))
						seen := map[string]bool{}
						for _, id := range op.BlockIDs {
							if blk, ok := byID[id]; ok && !seen[id] {
								reordered = append(reordered, blk)
								seen[id] = true
							}
						}
						for _, b := range scr.Blocks {
							if !seen[b.ID] {
								reordered = append(reordered, b)
							}
						}
						if err := project.CheckReorderRespectsBlockLocks(scr.Blocks, reordered, scr.ID, true); err != nil {
							return err
						}
						break
					}
				}
			}
		}

		// Anti-slop secret guard across all text fields & props
		rawOp, _ := json.Marshal(op)
		if ipc.ContainsWooAdminSecret(string(rawOp)) {
			return ipc.NewError(ipc.CodeSecretRejected, "AI proposed a WooCommerce ck_/cs_ secret — blocked.", "Press2App uses Store API without admin secrets.", false)
		}

		switch op.Op {
		case "add_block":
			if !validBlocks[op.BlockType] {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d uses unknown block type %q.", i+1, op.BlockType), "Use a valid Press2App block type from the catalog.", false)
			}
			if op.Accent != "" && !hexColorRe.MatchString(op.Accent) {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d has invalid accent hex %q.", i+1, op.Accent), "Use 6-digit hex like #0284C7.", false)
			}
		case "update_block":
			if strings.TrimSpace(op.BlockID) == "" {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d update_block missing block_id.", i+1), "", false)
			}
			if op.Accent != "" && !hexColorRe.MatchString(op.Accent) {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d has invalid accent hex %q.", i+1, op.Accent), "Use 6-digit hex like #0284C7.", false)
			}
		case "delete_block":
			if strings.TrimSpace(op.BlockID) == "" {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d delete_block missing block_id.", i+1), "", false)
			}
		case "reorder_blocks":
			if len(op.BlockIDs) == 0 {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d reorder_blocks requires block_ids.", i+1), "", false)
			}
		case "add_screen":
			if strings.TrimSpace(op.ScreenTitle) == "" && strings.TrimSpace(op.Title) == "" {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d add_screen requires screen_title.", i+1), "", false)
			}
		case "update_theme":
			if op.PrimaryHex != "" && !hexColorRe.MatchString(op.PrimaryHex) {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid primary_hex %q.", i+1, op.PrimaryHex), "Use 6-digit hex like #0284C7.", false)
			}
			if op.DarkHex != "" && !hexColorRe.MatchString(op.DarkHex) {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid dark_hex %q.", i+1, op.DarkHex), "Use 6-digit hex like #38BDF8.", false)
			}
			if op.ThemeMode != "" && op.ThemeMode != "light" && op.ThemeMode != "dark" && op.ThemeMode != "system" {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid theme_mode %q.", i+1, op.ThemeMode), "Use light, dark, or system.", false)
			}
			if op.Radius != "" && op.Radius != "sharp" && op.Radius != "soft" && op.Radius != "pill" {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid radius %q.", i+1, op.Radius), "Use sharp, soft, or pill.", false)
			}
		case "toggle_module":
			if op.Enabled == nil {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d toggle_module requires enabled boolean.", i+1), "", false)
			}
		case "apply_preset":
			if !validPresets[op.PresetID] {
				return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d unknown preset_id %q.", i+1, op.PresetID), "", false)
			}
		default:
			return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported AI patch op %q.", op.Op), "", false)
		}
	}
	return nil
}

func applySingleOp(proj *project.AppProject, op PatchOp) (AppliedChange, error) {
	findScreen := func(id string) int {
		for i, s := range proj.Screens {
			if s.ID == id {
				return i
			}
		}
		if len(proj.Screens) > 0 && id == "" {
			return 0
		}
		return -1
	}

	switch op.Op {
	case "add_block":
		sIdx := findScreen(op.ScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", op.ScreenID), "", false)
		}
		blk := project.DefaultBlockForType("blk-"+randomHexBytes(4), op.BlockType, op.Title)
		if op.StylePreset != "" {
			blk.StylePreset = op.StylePreset
		}
		if op.DataBinding != "" {
			blk.DataBinding = op.DataBinding
		}
		if op.Accent != "" {
			blk.Accent = op.Accent
		}
		if len(op.Action) > 0 {
			if t, ok := op.Action["type"].(string); ok {
				blk.Action.Type = t
			}
			if tgt, ok := op.Action["target"].(string); ok {
				blk.Action.Target = tgt
			}
		}
		if len(op.Props) > 0 {
			if blk.Props == nil {
				blk.Props = map[string]any{}
			}
			for k, v := range op.Props {
				blk.Props[k] = v
			}
		}
		blocks := proj.Screens[sIdx].Blocks
		if op.Position != nil && *op.Position >= 0 && *op.Position < len(blocks) {
			pos := *op.Position
			blocks = append(blocks[:pos], append([]project.Block{blk}, blocks[pos:]...)...)
		} else {
			blocks = append(blocks, blk)
		}
		proj.Screens[sIdx].Blocks = blocks
		return AppliedChange{Op: op.Op, Target: proj.Screens[sIdx].ID, Detail: fmt.Sprintf("Added %s (%s)", blk.Title, blk.Type)}, nil

	case "update_block":
		sIdx := findScreen(op.ScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", op.ScreenID), "", false)
		}
		for bi := range proj.Screens[sIdx].Blocks {
			if proj.Screens[sIdx].Blocks[bi].ID == op.BlockID {
				blk := proj.Screens[sIdx].Blocks[bi]
				if op.Title != "" {
					blk.Title = op.Title
				}
				if op.StylePreset != "" {
					blk.StylePreset = op.StylePreset
				}
				if op.DataBinding != "" {
					blk.DataBinding = op.DataBinding
				}
				if op.Accent != "" {
					blk.Accent = op.Accent
				}
				if len(op.Action) > 0 {
					if t, ok := op.Action["type"].(string); ok {
						blk.Action.Type = t
					}
					if tgt, ok := op.Action["target"].(string); ok {
						blk.Action.Target = tgt
					}
				}
				if len(op.Props) > 0 {
					if blk.Props == nil {
						blk.Props = map[string]any{}
					}
					for k, v := range op.Props {
						blk.Props[k] = v
					}
				}
				proj.Screens[sIdx].Blocks[bi] = blk
				return AppliedChange{Op: op.Op, Target: op.BlockID, Detail: fmt.Sprintf("Updated block %q", blk.Title)}, nil
			}
		}
		return AppliedChange{}, ipc.NewError(ipc.CodeBlockNotFound, fmt.Sprintf("Block %q not found.", op.BlockID), "", false)

	case "delete_block":
		sIdx := findScreen(op.ScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", op.ScreenID), "", false)
		}
		out := make([]project.Block, 0, len(proj.Screens[sIdx].Blocks))
		found := false
		for _, b := range proj.Screens[sIdx].Blocks {
			if b.ID == op.BlockID {
				found = true
				continue
			}
			out = append(out, b)
		}
		if !found {
			return AppliedChange{}, ipc.NewError(ipc.CodeBlockNotFound, fmt.Sprintf("Block %q not found.", op.BlockID), "", false)
		}
		proj.Screens[sIdx].Blocks = out
		return AppliedChange{Op: op.Op, Target: op.BlockID, Detail: fmt.Sprintf("Removed block %s from %s", op.BlockID, proj.Screens[sIdx].ID)}, nil

	case "reorder_blocks":
		sIdx := findScreen(op.ScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", op.ScreenID), "", false)
		}
		byID := map[string]project.Block{}
		for _, b := range proj.Screens[sIdx].Blocks {
			byID[b.ID] = b
		}
		reordered := make([]project.Block, 0, len(proj.Screens[sIdx].Blocks))
		seen := map[string]bool{}
		for _, id := range op.BlockIDs {
			if blk, ok := byID[id]; ok && !seen[id] {
				reordered = append(reordered, blk)
				seen[id] = true
			}
		}
		for _, b := range proj.Screens[sIdx].Blocks {
			if !seen[b.ID] {
				reordered = append(reordered, b)
			}
		}
		proj.Screens[sIdx].Blocks = reordered
		return AppliedChange{Op: op.Op, Target: proj.Screens[sIdx].ID, Detail: fmt.Sprintf("Reordered %d blocks", len(reordered))}, nil

	case "add_screen":
		title := nonEmptyStr(op.ScreenTitle, op.Title)
		sid := sanitizeID(nonEmptyStr(op.ScreenID, title))
		if sid == "" {
			sid = "screen_" + randomHexBytes(3)
		}
		for _, s := range proj.Screens {
			if s.ID == sid {
				sid = sid + "_" + randomHexBytes(2)
				break
			}
		}
		kind := op.ScreenKind
		if kind != "detail" {
			kind = "tab"
		}
		icon := nonEmptyStr(op.ScreenIcon, "layers")
		proj.Screens = append(proj.Screens, project.Screen{
			ID:     sid,
			Title:  title,
			Icon:   icon,
			Kind:   kind,
			Blocks: []project.Block{project.DefaultBlockForType("blk-"+randomHexBytes(4), "header", title)},
		})
		if kind == "tab" && len(proj.BottomTabs) < 5 {
			proj.BottomTabs = append(proj.BottomTabs, project.BottomTab{ScreenID: sid, Label: title, Icon: icon})
		}
		return AppliedChange{Op: op.Op, Target: sid, Detail: fmt.Sprintf("Added screen %q", title)}, nil

	case "update_theme":
		parts := []string{}
		if op.PrimaryHex != "" {
			proj.Theme.PrimaryHex = op.PrimaryHex
			proj.Publish.IconAccentHex = op.PrimaryHex
			parts = append(parts, "primary="+op.PrimaryHex)
		}
		if op.DarkHex != "" {
			proj.Theme.DarkHex = op.DarkHex
			parts = append(parts, "dark="+op.DarkHex)
		}
		if op.ThemeMode != "" {
			proj.Theme.Mode = op.ThemeMode
			parts = append(parts, "mode="+op.ThemeMode)
		}
		if op.FontPreset != "" {
			proj.Theme.FontPreset = op.FontPreset
			parts = append(parts, "font="+op.FontPreset)
		}
		if op.Radius != "" {
			proj.Theme.Radius = op.Radius
			parts = append(parts, "radius="+op.Radius)
		}
		return AppliedChange{Op: op.Op, Target: "theme", Detail: "Updated theme (" + strings.Join(parts, ", ") + ")"}, nil

	case "toggle_module":
		en := *op.Enabled
		switch strings.ToLower(strings.TrimSpace(op.Module)) {
		case "tts":
			proj.Publish.EnableTTS = en
		case "barcode":
			proj.Publish.EnableBarcode = en
		case "biometric":
			proj.Publish.EnableBiometric = en
		case "haptics":
			proj.Publish.EnableHaptics = en
		case "sharing":
			proj.Publish.EnableSharing = en
		case "push":
			proj.Publish.EnablePush = en
		case "audio":
			proj.Publish.EnableAudio = en
		case "flash_list":
			proj.Publish.EnableFlashList = en
		default:
			return AppliedChange{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown module %q.", op.Module), "", false)
		}
		return AppliedChange{Op: op.Op, Target: op.Module, Detail: fmt.Sprintf("Set %s=%t", op.Module, en)}, nil

	case "apply_preset":
		sIdx := findScreen(op.ScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", op.ScreenID), "", false)
		}
		for _, preset := range project.BuiltInSectionPresets() {
			if preset.ID == op.PresetID {
				for _, tpl := range preset.Blocks {
					b := tpl
					b.ID = "blk-" + randomHexBytes(4)
					b.Visible = true
					b.Locked = false
					proj.Screens[sIdx].Blocks = append(proj.Screens[sIdx].Blocks, b)
				}
				return AppliedChange{Op: op.Op, Target: proj.Screens[sIdx].ID, Detail: fmt.Sprintf("Inserted preset %q (%d blocks)", preset.Name, len(preset.Blocks))}, nil
			}
		}
		return AppliedChange{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Preset %q not found.", op.PresetID), "", false)
	}
	return AppliedChange{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported op %q.", op.Op), "", false)
}

func buildSystemPrompt(mode string) string {
	blockTypes := []string{}
	for _, b := range project.BuiltInBlockCatalog() {
		blockTypes = append(blockTypes, b.Type)
	}
	presetIDs := []string{}
	for _, p := range project.BuiltInSectionPresets() {
		presetIDs = append(presetIDs, p.ID)
	}
	common := fmt.Sprintf(`You are SleekLocal Press2App's built-in Native Mobile App Designer AI.
Valid block types: %s
Valid section presets: %s
Valid patch ops: add_block, update_block, delete_block, reorder_blocks, add_screen, update_theme, toggle_module, apply_preset.
Strict rules:
- NEVER include WooCommerce ck_/cs_ admin keys or secrets.
- Always use valid 6-digit hex colors (#RRGGBB).
- Respect locked apps/screens/blocks.
- Return ONLY raw JSON with no markdown fences.`, strings.Join(blockTypes, ", "), strings.Join(presetIDs, ", "))

	if mode == "plan" {
		return common + `
Output JSON schema:
{
  "summary": "1 concise sentence summarizing the plan",
  "steps": [{"action": "add_block|update_theme|...", "target": "screen_id or theme", "rationale": "short user-facing reason"}],
  "ops": [{"op": "add_block", "screen_id": "home", "block_type": "cta_banner", "title": "..."}]
}`
	}
	return common + `
Output JSON schema:
{
  "summary": "1 concise sentence describing what was changed",
  "ops": [
    {"op": "add_block", "screen_id": "home", "block_type": "cta_banner", "title": "...", "props": {"subtitle": "...", "cta_label": "..."}}
  ]
}`
}

func buildUserContextPrompt(proj project.AppProject, activeScreenID, userPrompt string) string {
	type blockBrief struct {
		ID     string `json:"id"`
		Type   string `json:"type"`
		Title  string `json:"title"`
		Locked bool   `json:"locked,omitempty"`
	}
	type screenBrief struct {
		ID     string       `json:"id"`
		Title  string       `json:"title"`
		Locked bool         `json:"locked,omitempty"`
		Blocks []blockBrief `json:"blocks"`
	}
	screens := make([]screenBrief, 0, len(proj.Screens))
	for _, s := range proj.Screens {
		blks := make([]blockBrief, 0, len(s.Blocks))
		for _, b := range s.Blocks {
			blks = append(blks, blockBrief{ID: b.ID, Type: b.Type, Title: b.Title, Locked: b.Locked})
		}
		screens = append(screens, screenBrief{ID: s.ID, Title: s.Title, Locked: s.Locked, Blocks: blks})
	}
	ctxObj := map[string]any{
		"app_name":         proj.Name,
		"starter_kit":      proj.StarterKit,
		"active_screen_id": activeScreenID,
		"theme":            proj.Theme,
		"screens":          screens,
	}
	b, _ := json.Marshal(ctxObj)
	return fmt.Sprintf("Current app context:\n%s\n\nUser request:\n%s", string(b), userPrompt)
}

func extractJSONBlock(raw string) string {
	s := strings.TrimSpace(raw)
	if strings.HasPrefix(s, "```") {
		if idx := strings.IndexByte(s, '\n'); idx >= 0 {
			s = s[idx+1:]
		}
		if end := strings.LastIndex(s, "```"); end >= 0 {
			s = s[:end]
		}
		s = strings.TrimSpace(s)
	}
	start := strings.IndexByte(s, '{')
	end := strings.LastIndexByte(s, '}')
	if start >= 0 && end > start {
		return s[start : end+1]
	}
	return s
}

func offlineDiagnoseError(logs, source string, attempt, maxRetries int) FixErrorResponse {
	lower := strings.ToLower(logs)
	switch {
	case strings.Contains(lower, "node.js") || strings.Contains(lower, "not recognized") || strings.Contains(lower, "enoent"):
		return FixErrorResponse{
			Diagnosis:    "Node.js or npm is missing on PATH",
			PlainCause:   "Live Expo Go QR preview needs Node.js LTS to run Metro bundler locally.",
			SuggestedFix: "Install official Node.js LTS from nodejs.org, restart Press2App, and click Start Live Phone Preview.",
			SafeAction:   "install_node",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     false,
		}
	case strings.Contains(lower, "eaddrinuse") || strings.Contains(lower, "metro") || strings.Contains(lower, "unable to resolve module") || strings.Contains(lower, "cache"):
		return FixErrorResponse{
			Diagnosis:    "Metro bundler cache or port conflict",
			PlainCause:   "Expo Metro hit a stale transform cache or busy port while bundling your preview.",
			SuggestedFix: "Click Restart Clean to clear .metro-cache without wiping node_modules and rebind a free port.",
			SafeAction:   "restart_clean",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     attempt < maxRetries,
		}
	case strings.Contains(lower, "cors") || strings.Contains(lower, "wp-json") || strings.Contains(lower, "404") || strings.Contains(lower, "connection refused") || source == "doctor":
		return FixErrorResponse{
			Diagnosis:    "WordPress REST / Store API unreachable",
			PlainCause:   "Your site did not respond cleanly to /wp-json/ or blocked cross-origin mobile requests.",
			SuggestedFix: "Verify the site URL in 1. Connect, enable Permalinks (Post name), or install the free MIT Press2App Bridge plugin.",
			SafeAction:   "check_wp_url",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     attempt < maxRetries,
		}
	default:
		return FixErrorResponse{
			Diagnosis:    "Preview bundler exited unexpectedly",
			PlainCause:   "Metro reported a runtime error during startup.",
			SuggestedFix: "Try Restart Clean (preserves node_modules) or configure a BYOK AI key for deep log analysis.",
			SafeAction:   "restart_clean",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     attempt < maxRetries,
		}
	}
}

func normalizeSafeAction(s string) string {
	switch strings.ToLower(strings.TrimSpace(s)) {
	case "restart_clean", "install_node", "check_wp_url", "manual":
		return strings.ToLower(strings.TrimSpace(s))
	default:
		return "manual"
	}
}

func nonEmptyStr(a, b string) string {
	if strings.TrimSpace(a) != "" {
		return strings.TrimSpace(a)
	}
	return b
}

func sanitizeID(raw string) string {
	s := strings.ToLower(strings.TrimSpace(raw))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		} else if r == ' ' {
			b.WriteByte('_')
		}
	}
	return strings.Trim(b.String(), "_-")
}

func randomHexBytes(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
