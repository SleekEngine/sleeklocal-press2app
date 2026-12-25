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

var validToggleModules = map[string]bool{
	"tts":        true,
	"barcode":    true,
	"biometric":  true,
	"haptics":    true,
	"sharing":    true,
	"push":       true,
	"audio":      true,
	"flash_list": true,
}

func validatePatchOps(proj project.AppProject, ops []PatchOp, enforceLock bool) ([]string, error) {
	validBlocks := map[string]bool{}
	for _, b := range project.BuiltInBlockCatalog() {
		validBlocks[b.Type] = true
	}
	validPresets := map[string]bool{}
	for _, p := range project.BuiltInSectionPresets() {
		validPresets[p.ID] = true
	}

	// Deep-clone proj so multi-op batches are validated sequentially against the mutating state
	// (prevents batch lock bypasses such as delete_block + reorder_blocks or add_block before a locked block).
	var working project.AppProject
	if rawProj, err := json.Marshal(proj); err != nil {
		return nil, err
	} else if err := json.Unmarshal(rawProj, &working); err != nil {
		return nil, err
	}

	resolvedScreenIDs := make([]string, len(ops))
	for i, op := range ops {
		targetScreenID := ""
		switch op.Op {
		case "add_block", "update_block", "delete_block", "reorder_blocks", "apply_preset":
			targetScreenID = resolveTargetScreenID(working, op)
		default:
			targetScreenID = strings.TrimSpace(op.ScreenID)
		}
		resolvedScreenIDs[i] = targetScreenID

		if enforceLock {
			if err := project.CheckAgentWriteAllowed(working, targetScreenID, op.BlockID, true); err != nil {
				return nil, err
			}
			if op.Op == "reorder_blocks" && targetScreenID != "" {
				for _, scr := range working.Screens {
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
							return nil, err
						}
						break
					}
				}
			}
			if op.Op == "add_block" && op.Position != nil && targetScreenID != "" {
				for _, scr := range working.Screens {
					if scr.ID == targetScreenID {
						blocks := scr.Blocks
						pos := *op.Position
						if pos >= 0 && pos < len(blocks) {
							candidate := make([]project.Block, 0, len(blocks)+1)
							candidate = append(candidate, blocks[:pos]...)
							candidate = append(candidate, project.Block{ID: "__pending_insert__"})
							candidate = append(candidate, blocks[pos:]...)
							if err := project.CheckReorderRespectsBlockLocks(blocks, candidate, scr.ID, true); err != nil {
								return nil, err
							}
						}
						break
					}
				}
			}
		}

		// Anti-slop secret guard across all text fields & props
		rawOp, _ := json.Marshal(op)
		if ipc.ContainsAnySecret(string(rawOp)) {
			return nil, ipc.NewError(ipc.CodeSecretRejected, "AI proposed a forbidden secret or API key — blocked.", "Never place API keys or admin credentials inside app blocks.", false)
		}

		switch op.Op {
		case "add_block":
			if !validBlocks[op.BlockType] {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d uses unknown block type %q.", i+1, op.BlockType), "Use a valid Press2App block type from the catalog.", false)
			}
			if op.Accent != "" && !hexColorRe.MatchString(op.Accent) {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d has invalid accent hex %q.", i+1, op.Accent), "Use 6-digit hex like #0284C7.", false)
			}
		case "update_block":
			if strings.TrimSpace(op.BlockID) == "" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d update_block missing block_id.", i+1), "", false)
			}
			if op.Accent != "" && !hexColorRe.MatchString(op.Accent) {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d has invalid accent hex %q.", i+1, op.Accent), "Use 6-digit hex like #0284C7.", false)
			}
		case "delete_block":
			if strings.TrimSpace(op.BlockID) == "" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d delete_block missing block_id.", i+1), "", false)
			}
		case "reorder_blocks":
			if len(op.BlockIDs) == 0 {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d reorder_blocks requires block_ids.", i+1), "", false)
			}
		case "add_screen":
			if strings.TrimSpace(op.ScreenTitle) == "" && strings.TrimSpace(op.Title) == "" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d add_screen requires screen_title.", i+1), "", false)
			}
			rawID := strings.TrimSpace(nonEmptyStr(op.ScreenID, nonEmptyStr(op.ScreenTitle, op.Title)))
			canonID := sanitizeID(rawID)
			if project.IsReservedScreenID(rawID) || project.IsReservedScreenID(canonID) {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d uses reserved screen ID %q.", i+1, rawID), "Use a normal screen name like Offers or About.", false)
			}
		case "update_theme":
			if op.PrimaryHex != "" && !hexColorRe.MatchString(op.PrimaryHex) {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid primary_hex %q.", i+1, op.PrimaryHex), "Use 6-digit hex like #0284C7.", false)
			}
			if op.DarkHex != "" && !hexColorRe.MatchString(op.DarkHex) {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid dark_hex %q.", i+1, op.DarkHex), "Use 6-digit hex like #38BDF8.", false)
			}
			if op.GradientEndHex != "" && !hexColorRe.MatchString(op.GradientEndHex) {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid gradient_end_hex %q.", i+1, op.GradientEndHex), "Use 6-digit hex like #C2410C.", false)
			}
			if op.ColorStyle != "" && op.ColorStyle != "solid" && op.ColorStyle != "gradient" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid color_style %q.", i+1, op.ColorStyle), "Use solid or gradient.", false)
			}
			if op.ThemeMode != "" && op.ThemeMode != "light" && op.ThemeMode != "dark" && op.ThemeMode != "system" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid theme_mode %q.", i+1, op.ThemeMode), "Use light, dark, or system.", false)
			}
			if op.Radius != "" && op.Radius != "sharp" && op.Radius != "soft" && op.Radius != "pill" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid radius %q.", i+1, op.Radius), "Use sharp, soft, or pill.", false)
			}
			if op.SurfaceMood != "" {
				if _, ok := normalizeAISurfaceMood(op.SurfaceMood); !ok {
					return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid surface_mood %q.", i+1, op.SurfaceMood), "Use clean, tinted, warm_paper, or midnight.", false)
				}
			}
			if op.Density != "" && op.Density != "compact" && op.Density != "balanced" && op.Density != "airy" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid density %q.", i+1, op.Density), "Use compact, balanced, or airy.", false)
			}
			if op.NavigationMode != "" && op.NavigationMode != "tabs" && op.NavigationMode != "tabs_drawer" && op.NavigationMode != "drawer_only" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid navigation_mode %q.", i+1, op.NavigationMode), "Use tabs, tabs_drawer, or drawer_only.", false)
			}
			if op.TabBarStyle != "" {
				if _, ok := normalizeAITabBarStyle(op.TabBarStyle); !ok {
					return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid tab_bar_style %q.", i+1, op.TabBarStyle), "Use standard, floating_pill, active_pill, top_line, dot, or center_action.", false)
				}
			}
			if op.TabBarSurface != "" && op.TabBarSurface != "auto" && op.TabBarSurface != "dark" && op.TabBarSurface != "brand" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid tab_bar_surface %q.", i+1, op.TabBarSurface), "Use auto, dark, or brand.", false)
			}
			if op.TabBarLabels != "" && op.TabBarLabels != "always" && op.TabBarLabels != "active_only" && op.TabBarLabels != "icons_only" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid tab_bar_labels %q.", i+1, op.TabBarLabels), "Use always, active_only, or icons_only.", false)
			}
			if op.DrawerHeaderStyle != "" && op.DrawerHeaderStyle != "brand" && op.DrawerHeaderStyle != "profile" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid drawer_header_style %q.", i+1, op.DrawerHeaderStyle), "Use brand or profile.", false)
			}
			if op.DrawerLogoDisplay != "" && op.DrawerLogoDisplay != "logo_text" && op.DrawerLogoDisplay != "logo_only" && op.DrawerLogoDisplay != "text_only" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid drawer_logo_display %q.", i+1, op.DrawerLogoDisplay), "Use logo_text, logo_only, or text_only.", false)
			}
			if op.DrawerLogoURL != nil {
				lu := strings.TrimSpace(*op.DrawerLogoURL)
				if lu != "" && !strings.HasPrefix(lu, "local-asset:") && !strings.HasPrefix(lu, "https://") && !strings.HasPrefix(lu, "http://") {
					return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid drawer_logo_url %q.", i+1, lu), "Use a local-asset: image or an https:// URL.", false)
				}
			}
			if op.DrawerSide != "" && op.DrawerSide != "left" && op.DrawerSide != "right" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid drawer_side %q.", i+1, op.DrawerSide), "Use left or right.", false)
			}
			if op.DrawerStyle != "" && op.DrawerStyle != "slide_over" && op.DrawerStyle != "floating_card" && op.DrawerStyle != "scale_reveal" {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d invalid drawer_style %q.", i+1, op.DrawerStyle), "Use slide_over, floating_card, or scale_reveal.", false)
			}
		case "toggle_module":
			if op.Enabled == nil {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d toggle_module requires enabled boolean.", i+1), "", false)
			}
			modName := strings.ToLower(strings.TrimSpace(op.Module))
			if !validToggleModules[modName] {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d uses unknown module %q.", i+1, op.Module), "Valid modules: tts, barcode, biometric, haptics, sharing, push, audio, flash_list.", false)
			}
		case "apply_preset":
			if !validPresets[op.PresetID] {
				return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Op #%d unknown preset_id %q.", i+1, op.PresetID), "", false)
			}
		default:
			return nil, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unsupported AI patch op %q.", op.Op), "", false)
		}

		// Apply each op sequentially to the cloned working copy so subsequent ops in the batch
		// validate against the updated project state.
		if _, applyErr := applySingleOp(&working, op, targetScreenID); applyErr != nil {
			return nil, applyErr
		}
	}

	if enforceLock {
		if err := project.CheckProjectDiffRespectsLocks(proj, working); err != nil {
			return nil, err
		}
	}
	return resolvedScreenIDs, nil
}

func applySingleOp(proj *project.AppProject, op PatchOp, resolvedScreenID string) (AppliedChange, error) {
	findScreen := func(id string) int {
		if id == "" {
			return -1
		}
		for i, s := range proj.Screens {
			if s.ID == id {
				return i
			}
		}
		return -1
	}

	switch op.Op {
	case "add_block":
		sIdx := findScreen(resolvedScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", resolvedScreenID), "", false)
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
		return AppliedChange{Op: op.Op, Target: proj.Screens[sIdx].ID, Detail: fmt.Sprintf("Added \"%s\" to %s", blk.Title, nonEmptyStr(proj.Screens[sIdx].Title, proj.Screens[sIdx].ID))}, nil

	case "update_block":
		sIdx := findScreen(resolvedScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", resolvedScreenID), "", false)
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
				return AppliedChange{Op: op.Op, Target: op.BlockID, Detail: fmt.Sprintf("Updated \"%s\" section", blk.Title)}, nil
			}
		}
		return AppliedChange{}, ipc.NewError(ipc.CodeBlockNotFound, fmt.Sprintf("Block %q not found.", op.BlockID), "", false)

	case "delete_block":
		sIdx := findScreen(resolvedScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", resolvedScreenID), "", false)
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
		return AppliedChange{Op: op.Op, Target: op.BlockID, Detail: fmt.Sprintf("Removed a section from %s", nonEmptyStr(proj.Screens[sIdx].Title, proj.Screens[sIdx].ID))}, nil

	case "reorder_blocks":
		sIdx := findScreen(resolvedScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", resolvedScreenID), "", false)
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
		return AppliedChange{Op: op.Op, Target: proj.Screens[sIdx].ID, Detail: fmt.Sprintf("Reordered %d sections on %s", len(reordered), nonEmptyStr(proj.Screens[sIdx].Title, proj.Screens[sIdx].ID))}, nil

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
		return AppliedChange{Op: op.Op, Target: sid, Detail: fmt.Sprintf("Added \"%s\" page", title)}, nil

	case "update_theme":
		parts := []string{}
		addThemePart := func(label string) {
			for _, existing := range parts {
				if existing == label {
					return
				}
			}
			parts = append(parts, label)
		}
		if op.PrimaryHex != "" {
			proj.Theme.PrimaryHex = op.PrimaryHex
			proj.Publish.IconAccentHex = op.PrimaryHex
			addThemePart("brand color")
		}
		if op.DarkHex != "" {
			proj.Theme.DarkHex = op.DarkHex
			addThemePart("dark mode color")
		}
		if op.ThemeMode != "" {
			proj.Theme.Mode = op.ThemeMode
			addThemePart("appearance mode")
		}
		if op.FontPreset != "" {
			proj.Theme.FontPreset = op.FontPreset
			addThemePart("font style")
		}
		if op.Radius != "" {
			proj.Theme.Radius = op.Radius
			addThemePart("corner style")
		}
		if op.ColorStyle != "" {
			proj.Theme.ColorStyle = op.ColorStyle
			addThemePart("color style")
		}
		if op.GradientEndHex != "" {
			proj.Theme.GradientEndHex = op.GradientEndHex
			addThemePart("gradient colors")
		}
		if op.GradientAngle != nil {
			proj.Theme.GradientAngle = *op.GradientAngle
			addThemePart("gradient direction")
		}
		if op.SurfaceMood != "" {
			if normMood, ok := normalizeAISurfaceMood(op.SurfaceMood); ok {
				proj.Theme.SurfaceMood = normMood
				addThemePart("background style")
			}
		}
		if op.Density != "" {
			proj.Theme.Density = op.Density
			addThemePart("spacing density")
		}
		if op.NavigationMode != "" {
			proj.Theme.NavigationMode = op.NavigationMode
			if op.NavigationMode == "tabs" && op.DrawerEnabled == nil {
				proj.Theme.DrawerEnabled = false
			}
			addThemePart("navigation layout")
		}
		if op.TabBarStyle != "" {
			if normStyle, ok := normalizeAITabBarStyle(op.TabBarStyle); ok {
				proj.Theme.TabBarStyle = normStyle
				addThemePart("bottom tab bar style")
			}
		}
		if op.TabBarSurface != "" {
			proj.Theme.TabBarSurface = op.TabBarSurface
			addThemePart("bottom tab bar color")
		}
		if op.TabBarLabels != "" {
			proj.Theme.TabBarLabels = op.TabBarLabels
			addThemePart("bottom tab labels")
		}
		if op.DrawerEnabled != nil {
			proj.Theme.DrawerEnabled = *op.DrawerEnabled
			if !*op.DrawerEnabled && op.NavigationMode == "" {
				proj.Theme.NavigationMode = "tabs"
			}
			addThemePart("slide-out menu")
		}
		if op.DrawerHeaderStyle != "" {
			proj.Theme.DrawerHeaderStyle = op.DrawerHeaderStyle
			addThemePart("slide-out menu header")
		}
		if op.DrawerLogoDisplay != "" {
			proj.Theme.DrawerLogoDisplay = op.DrawerLogoDisplay
			addThemePart("slide-out menu logo")
		}
		if op.DrawerLogoURL != nil {
			proj.Theme.DrawerLogoURL = strings.TrimSpace(*op.DrawerLogoURL)
			addThemePart("slide-out menu logo")
		}
		if op.DrawerSide != "" {
			proj.Theme.DrawerSide = op.DrawerSide
			addThemePart("slide-out menu position")
		}
		if op.DrawerStyle != "" {
			proj.Theme.DrawerStyle = op.DrawerStyle
			addThemePart("slide-out menu style")
		}
		if op.DrawerShowCategories != nil {
			proj.Theme.DrawerShowCategories = *op.DrawerShowCategories
			addThemePart("slide-out menu categories")
		}
		proj.Theme = project.NormalizeThemeConfig(proj.Theme)
		detail := "Updated app theme"
		if len(parts) == 1 {
			detail = "Updated " + parts[0]
		} else if len(parts) == 2 {
			detail = "Updated " + parts[0] + " and " + parts[1]
		} else if len(parts) > 2 {
			detail = "Updated " + strings.Join(parts[:len(parts)-1], ", ") + ", and " + parts[len(parts)-1]
		}
		return AppliedChange{Op: op.Op, Target: "theme", Detail: detail}, nil

	case "toggle_module":
		en := *op.Enabled
		friendlyMod := op.Module
		switch strings.ToLower(strings.TrimSpace(op.Module)) {
		case "tts":
			proj.Publish.EnableTTS = en
			friendlyMod = "Read Aloud Audio"
		case "barcode":
			proj.Publish.EnableBarcode = en
			friendlyMod = "Barcode Scanner"
		case "biometric":
			proj.Publish.EnableBiometric = en
			friendlyMod = "Face ID / Fingerprint Lock"
		case "haptics":
			proj.Publish.EnableHaptics = en
			friendlyMod = "Haptic Touch Feedback"
		case "sharing":
			proj.Publish.EnableSharing = en
			friendlyMod = "Share Button"
		case "push":
			proj.Publish.EnablePush = en
			friendlyMod = "Push Notifications"
		case "audio":
			proj.Publish.EnableAudio = en
			friendlyMod = "Audio Player"
		case "flash_list":
			proj.Publish.EnableFlashList = en
			friendlyMod = "Fast Catalog Scrolling"
		default:
			return AppliedChange{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Unknown feature %q.", op.Module), "", false)
		}
		verb := "Turned off"
		if en {
			verb = "Turned on"
		}
		return AppliedChange{Op: op.Op, Target: op.Module, Detail: fmt.Sprintf("%s %s", verb, friendlyMod)}, nil

	case "apply_preset":
		sIdx := findScreen(resolvedScreenID)
		if sIdx < 0 {
			return AppliedChange{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Page %q not found.", resolvedScreenID), "", false)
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
				return AppliedChange{Op: op.Op, Target: proj.Screens[sIdx].ID, Detail: fmt.Sprintf("Added \"%s\" (%d sections)", preset.Name, len(preset.Blocks))}, nil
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
Valid block types (%d total): %s
Valid section presets (%d total): %s
Valid patch ops: add_block, update_block, delete_block, reorder_blocks, add_screen, update_theme, toggle_module, apply_preset.
Theme fields for update_theme: primary_hex, dark_hex, theme_mode (light|dark|system), font_preset (Inter Clean|Editorial Serif|Geometric Sans), radius (sharp|soft|pill), color_style (solid|gradient), gradient_end_hex, gradient_angle (90|135|180), surface_mood (clean|tinted|warm_paper|midnight), density (compact|balanced|airy), navigation_mode (tabs|tabs_drawer|drawer_only), tab_bar_style (standard|floating_pill|active_pill|top_line|dot|center_action), tab_bar_surface (auto|dark|brand), tab_bar_labels (always|active_only|icons_only), drawer_enabled (bool), drawer_header_style (brand|profile), drawer_logo_display (logo_text|logo_only|text_only), drawer_logo_url (optional local-asset: or https:// URL), drawer_side (left|right), drawer_style (slide_over|floating_card|scale_reveal), drawer_show_categories (bool).
Key layout & block presets inside props:
- header: props.header_style ("standard"|"search"|"editorial"), props.logo_display ("text"|"logo_text"|"logo_only"), props.logo_url (optional local-asset: or https:// URL), props.subtitle, props.right_badge, props.search_placeholder
- hero_slider: props.hero_style ("card"|"full_bleed"|"split_promo"), props.badge, props.subtitle, props.cta_label, props.photo
- product_grid / posts_feed: props.pagination_style ("infinite"|"load_more"|"numbered"), props.per_page (4-40), product_grid props.show_filter_sheet (bool — multi-attribute filter bottom sheet)
- product_detail: props.pdp_preset ("classic"|"editorial"|"compact"), props.details_style ("tabs"|"accordion"), props.show_size_guide (bool), props.size_guide_slug (WP page slug e.g. "size-guide")
- category_grid: data_binding ("woo:categories"|"wp:categories"), props.columns (2|3), props.card_style ("photo_overlay"|"clean_tile"), props.show_count (bool), props.show_subcategories (bool)
- image_gallery: props.layout ("grid_2"|"grid_3"|"strip"), props.aspect ("square"|"portrait"|"wide"), props.items ([{photo, image_url, caption}])
- menu_list: data_binding ("custom"|"woo:all"), props.show_photos (bool), props.button_action ("quick_add"|"book"), props.items ([{title, price, tag, desc, photo, image_url}])
- newsletter_card: props.incentive, props.button_label, props.card_style ("soft_tint"|"brand_gradient")
- order_status_card: data_binding ("woo:orders"), props.show_on_home (bool), props.label, props.preview_state ("processing"|"shipped"|"hidden")
- before_after: props.before_photo, props.after_photo, props.before_label, props.after_label, props.caption
- quick_action_grid: props.columns (3|4), props.items ([{label, icon, target, color}])
- listing_cards: data_binding ("custom"|"woo:all"|"woo:featured"|"wp:latest_posts"|"wp:cpt"), props.cpt_slug (REST slug e.g. "properties" when wp:cpt), props.limit, props.layout ("stack"|"compact"), props.subtitle, props.items ([{badge, price, title, location, specs[], photo}])
- loyalty_card: data_binding ("custom"|"woo:orders"), props.sync_orders (bool), props.points_source ("custom"|"orders"|"woo_points"), props.program_name, props.tier, props.stamps_total, props.reward_label, props.code
- props.style: {"bg_color":"#RRGGBB"|"transparent", "text_color":"#RRGGBB", "font_preset":"inter"|"serif"|"geometric", "font_size":"sm"|"md"|"lg", "text_align":"left"|"center", "radius":"sharp"|"soft"|"pill", "card_style":"flat"|"soft"|"elevated"|"outlined"}
- props.spacing: {"preset":"tight"|"normal"|"roomy", "full_bleed":true|false, "mt":0, "mb":0, "py":0, "px":0}
Strict rules:
- NEVER include WooCommerce ck_/cs_ admin keys or secrets.
- Always use valid 6-digit hex colors (#RRGGBB) with legible contrast.
- Respect locked apps/screens/blocks.
- Never use reserved screen names (_layout, +not-found, welcome, legal, account, checkout, product, post).
- Return ONLY raw JSON with no markdown fences.`, len(blockTypes), strings.Join(blockTypes, ", "), len(presetIDs), strings.Join(presetIDs, ", "))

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

func stripThinkingTags(raw string) string {
	out := raw
	for {
		lower := strings.ToLower(out)
		start := strings.Index(lower, "<think>")
		if start < 0 {
			break
		}
		endRel := strings.Index(lower[start+7:], "</think>")
		if endRel < 0 {
			out = strings.TrimSpace(out[:start])
			break
		}
		out = out[:start] + out[start+7+endRel+8:]
	}
	return strings.TrimSpace(out)
}

func extractJSONBlock(raw string) string {
	s := stripThinkingTags(raw)
	if s == "" {
		return s
	}
	// Prefer JSON inside fenced markdown blocks (```json ... ``` or ``` ... ```) if present.
	search := s
	for {
		openIdx := strings.Index(search, "```")
		if openIdx < 0 {
			break
		}
		afterFence := search[openIdx+3:]
		nl := strings.IndexByte(afterFence, '\n')
		if nl < 0 {
			break
		}
		body := afterFence[nl+1:]
		closeIdx := strings.Index(body, "```")
		block := body
		if closeIdx >= 0 {
			block = body[:closeIdx]
		}
		if obj, ok := scanBalancedJSONObject(block); ok {
			return obj
		}
		if closeIdx < 0 {
			break
		}
		search = body[closeIdx+3:]
	}
	if obj, ok := scanBalancedJSONObject(s); ok {
		return obj
	}
	return s
}

func scanBalancedJSONObject(s string) (string, bool) {
	for start := 0; start < len(s); start++ {
		if s[start] != '{' {
			continue
		}
		depth := 0
		inString := false
		escaped := false
		for i := start; i < len(s); i++ {
			c := s[i]
			if inString {
				if escaped {
					escaped = false
				} else if c == '\\' {
					escaped = true
				} else if c == '"' {
					inString = false
				}
				continue
			}
			switch c {
			case '"':
				inString = true
			case '{':
				depth++
			case '}':
				depth--
				if depth == 0 {
					cand := s[start : i+1]
					if json.Valid([]byte(cand)) {
						return cand, true
					}
					break
				}
			}
		}
	}
	return "", false
}

func offlineDiagnoseError(logs, source string, attempt, maxRetries int) FixErrorResponse {
	lower := strings.ToLower(logs)
	switch {
	case strings.Contains(lower, "node.js") || strings.Contains(lower, "not recognized") || strings.Contains(lower, "enoent"):
		return FixErrorResponse{
			Diagnosis:    "One-time free helper needed (Node.js)",
			PlainCause:   "Live phone preview needs Node.js installed on this PC to stream your app over Wi-Fi.",
			SuggestedFix: "Install official Node.js LTS from nodejs.org, restart Press2App, and start phone preview again.",
			SafeAction:   "install_node",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     false,
		}
	case strings.Contains(lower, "eaddrinuse") || strings.Contains(lower, "metro") || strings.Contains(lower, "unable to resolve module") || strings.Contains(lower, "cache"):
		return FixErrorResponse{
			Diagnosis:    "Phone preview needs a fresh restart",
			PlainCause:   "The phone preview server hit a busy port or stale preview cache.",
			SuggestedFix: "Click Refresh Preview to clear the preview cache and restart cleanly.",
			SafeAction:   "restart_clean",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     attempt < maxRetries,
		}
	case strings.Contains(lower, "cors") || strings.Contains(lower, "wp-json") || strings.Contains(lower, "404") || strings.Contains(lower, "connection refused") || source == "doctor":
		return FixErrorResponse{
			Diagnosis:    "WordPress site connection issue",
			PlainCause:   "Your WordPress site did not respond cleanly to the app content feed or blocked app access.",
			SuggestedFix: "Check your website URL in 1. Connect, set Permalinks to 'Post name', or install the free WordPress Companion Plugin.",
			SafeAction:   "check_wp_url",
			RetryCount:   attempt,
			MaxRetries:   maxRetries,
			CanRetry:     attempt < maxRetries,
		}
	default:
		return FixErrorResponse{
			Diagnosis:    "Phone preview stopped unexpectedly",
			PlainCause:   "The phone preview server ran into a startup error.",
			SuggestedFix: "Click Refresh Preview to restart cleanly, or check your WordPress URL in 1. Connect.",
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

func normalizeAISurfaceMood(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "clean", "crisp":
		return "clean", true
	case "tinted":
		return "tinted", true
	case "warm_paper", "warm":
		return "warm_paper", true
	case "midnight", "slate":
		return "midnight", true
	default:
		return "", false
	}
}

func normalizeAITabBarStyle(raw string) (string, bool) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "standard", "classic":
		return "standard", true
	case "floating_pill", "pill":
		return "floating_pill", true
	case "active_pill":
		return "active_pill", true
	case "top_line", "minimal":
		return "top_line", true
	case "dot":
		return "dot", true
	case "center_action":
		return "center_action", true
	default:
		return "", false
	}
}

func randomHexBytes(n int) string {
	buf := make([]byte, n)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}
