package project

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

// CheckAgentWriteAllowed enforces app-level, screen-level, and block-level AI Lock.
func CheckAgentWriteAllowed(proj AppProject, screenID, blockID string, fromAgent bool) error {
	if !fromAgent {
		return nil
	}
	if proj.Locked {
		return ipc.NewError(
			ipc.CodeProtectedAppBlocked,
			fmt.Sprintf("App %q is protected from AI edits.", proj.Slug),
			"Turn off protection inside Press2App Studio (Design → Inspector) to allow AI edits.",
			false,
		)
	}
	// Check block-level locks across ALL screens even if screenID is empty.
	if blockID != "" {
		for _, scr := range proj.Screens {
			for _, blk := range scr.Blocks {
				if blk.ID == blockID {
					if scr.Locked {
						return ipc.NewError(
							ipc.CodeProtectedScreenBlocked,
							fmt.Sprintf("Page %q in app %q is protected from AI edits.", scr.ID, proj.Slug),
							"Unlock this page in Press2App Studio first.",
							false,
						)
					}
					if blk.Locked {
						return ipc.NewError(
							ipc.CodeProtectedScreenBlocked,
							fmt.Sprintf("Section %q on page %q is protected from AI edits.", blockID, scr.ID),
							"Unlock this section in Press2App Studio first.",
							false,
						)
					}
				}
			}
		}
	}
	if screenID != "" {
		for _, scr := range proj.Screens {
			if scr.ID == screenID && scr.Locked {
				return ipc.NewError(
					ipc.CodeProtectedScreenBlocked,
					fmt.Sprintf("Page %q in app %q is protected from AI edits.", screenID, proj.Slug),
					"Unlock this page in Press2App Studio first.",
					false,
				)
			}
		}
	}
	return nil
}

// CheckProjectDiffRespectsLocks blocks full-project saves from agent/CLI callers that modify or remove
// any AI-Locked screen or AI-Locked block.
func CheckProjectDiffRespectsLocks(onDisk, incoming AppProject) error {
	incomingScreens := make(map[string]Screen, len(incoming.Screens))
	for _, s := range incoming.Screens {
		sid := sanitizeScreenID(s.ID)
		if sid == "" {
			sid = strings.TrimSpace(s.ID)
		}
		if _, dup := incomingScreens[sid]; dup {
			return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Duplicate screen id %q.", sid), "Each screen must have a unique id.", false)
		}
		s.ID = sid
		incomingScreens[sid] = s
	}
	for _, oldScr := range onDisk.Screens {
		oldID := sanitizeScreenID(oldScr.ID)
		if oldID == "" {
			oldID = strings.TrimSpace(oldScr.ID)
		}
		newScr, exists := incomingScreens[oldID]
		if oldScr.Locked {
			if !exists {
				return ipc.NewError(ipc.CodeProtectedScreenBlocked, fmt.Sprintf("Screen %q in app %q is AI-Locked and cannot be deleted.", oldScr.ID, onDisk.Slug), "Unlock this screen in Press2App Studio first.", false)
			}
			oldCanon := oldScr
			oldCanon.ID = oldID
			oldBytes, _ := json.Marshal(oldCanon)
			newBytes, _ := json.Marshal(newScr)
			if string(oldBytes) != string(newBytes) {
				return ipc.NewError(ipc.CodeProtectedScreenBlocked, fmt.Sprintf("Screen %q in app %q is AI-Locked and cannot be modified.", oldScr.ID, onDisk.Slug), "Unlock this screen in Press2App Studio first.", false)
			}
			continue
		}
		if !exists {
			for _, oldBlk := range oldScr.Blocks {
				if oldBlk.Locked {
					return ipc.NewError(ipc.CodeProtectedScreenBlocked, fmt.Sprintf("Block %q on screen %q is AI-Locked and cannot be removed.", oldBlk.ID, oldScr.ID), "Unlock this block in Press2App Studio first.", false)
				}
			}
			continue
		}
		newBlocks := make(map[string]Block, len(newScr.Blocks))
		for _, nb := range newScr.Blocks {
			if nb.ID != "" {
				if _, dup := newBlocks[nb.ID]; dup {
					return ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Duplicate block id %q on screen %q.", nb.ID, oldID), "Each block on a screen must have a unique id.", false)
				}
			}
			newBlocks[nb.ID] = nb
		}
		for _, oldBlk := range oldScr.Blocks {
			if !oldBlk.Locked {
				continue
			}
			nb, ok := newBlocks[oldBlk.ID]
			if !ok {
				return ipc.NewError(ipc.CodeProtectedScreenBlocked, fmt.Sprintf("Block %q on screen %q is AI-Locked and cannot be deleted.", oldBlk.ID, oldScr.ID), "Unlock this block in Press2App Studio first.", false)
			}
			ob, _ := json.Marshal(oldBlk)
			nbj, _ := json.Marshal(nb)
			if string(ob) != string(nbj) {
				return ipc.NewError(ipc.CodeProtectedScreenBlocked, fmt.Sprintf("Block %q on screen %q is AI-Locked and cannot be modified.", oldBlk.ID, oldScr.ID), "Unlock this block in Press2App Studio first.", false)
			}
		}
		if err := CheckReorderRespectsBlockLocks(oldScr.Blocks, newScr.Blocks, oldScr.ID, true); err != nil {
			return err
		}
	}
	return nil
}

// CheckReorderRespectsBlockLocks refuses reordering that changes the position of any locked block when fromAgent is true.
func CheckReorderRespectsBlockLocks(orig, reordered []Block, screenID string, fromAgent bool) error {
	if !fromAgent {
		return nil
	}
	origPos := make(map[string]int, len(orig))
	for i, b := range orig {
		origPos[b.ID] = i
	}
	for newIdx, b := range reordered {
		if b.Locked && origPos[b.ID] != newIdx {
			return ipc.NewError(
				ipc.CodeProtectedScreenBlocked,
				fmt.Sprintf("Block %q on screen %q is AI-Locked and cannot be reordered.", b.ID, screenID),
				"Unlock this block in Press2App Studio before letting an AI agent reorder it.",
				false,
			)
		}
	}
	return nil
}

// IsReservedScreenID reports whether a screen name or slug collides with an Expo Router special or built-in route.


type snapshotFile struct {
	Meta    SnapshotMeta `json:"meta"`
	Project AppProject   `json:"project"`
}

// CreateSnapshot saves a full restorable snapshot of the app project on disk.
func (m *Manager) CreateSnapshot(slug, label string, auto bool) (SnapshotMeta, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return SnapshotMeta{}, err
	}
	unlock := m.lockSlug(slug)
	defer unlock()
	return m.createSnapshotUnlocked(slug, label, auto)
}

func (m *Manager) createSnapshotUnlocked(slug, label string, auto bool) (SnapshotMeta, error) {
	proj, err := m.loadUnlocked(slug)
	if err != nil {
		return SnapshotMeta{}, err
	}
	if strings.TrimSpace(label) == "" {
		label = "Manual backup"
	}
	now := time.Now().UTC()
	id := fmt.Sprintf("snap-%s-%s", now.Format("20060102-150405"), randomHex(2))
	blockCount := 0
	for _, s := range proj.Screens {
		blockCount += len(s.Blocks)
	}
	meta := SnapshotMeta{
		ID:          id,
		AppSlug:     slug,
		Label:       strings.TrimSpace(label),
		Auto:        auto,
		CreatedAt:   now.Format(time.RFC3339),
		ScreenCount: len(proj.Screens),
		BlockCount:  blockCount,
	}
	sf := snapshotFile{Meta: meta, Project: proj}
	snapPath := filepath.Join(m.snapshotsDir(slug), id+".json")
	if err := writeJSONAtomic(snapPath, sf); err != nil {
		return SnapshotMeta{}, err
	}
	if fi, err := os.Stat(snapPath); err == nil {
		meta.SizeBytes = fi.Size()
	}
	return meta, nil
}

// ListSnapshots returns all snapshots for an app ordered newest first.
func (m *Manager) ListSnapshots(slug string) ([]SnapshotMeta, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return nil, err
	}
	unlock := m.lockSlug(slug)
	defer unlock()

	entries, err := os.ReadDir(m.snapshotsDir(slug))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return []SnapshotMeta{}, nil
		}
		return nil, err
	}
	out := make([]SnapshotMeta, 0, len(entries))
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		p := filepath.Join(m.snapshotsDir(slug), e.Name())
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
		var sf snapshotFile
		if json.Unmarshal(b, &sf) == nil {
			if fi, sErr := os.Stat(p); sErr == nil {
				sf.Meta.SizeBytes = fi.Size()
			}
			if sf.Meta.ScreenCount == 0 && len(sf.Project.Screens) > 0 {
				sf.Meta.ScreenCount = len(sf.Project.Screens)
			}
			if sf.Meta.BlockCount == 0 && len(sf.Project.Screens) > 0 {
				totalBlocks := 0
				for _, s := range sf.Project.Screens {
					totalBlocks += len(s.Blocks)
				}
				sf.Meta.BlockCount = totalBlocks
			}
			out = append(out, sf.Meta)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt > out[j].CreatedAt
	})
	return out, nil
}

var snapshotIDPattern = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// RestoreSnapshot restores an app project cleanly from a saved snapshot ID.
// When fromAgent is true, blocks restore if the app or ANY screen/block is AI-Locked.
// Even for human restores, preserves the current app-level Locked flag so restoring an old
// snapshot never silently unlocks a locked app.
func (m *Manager) RestoreSnapshot(slug, snapshotID string, fromAgent ...bool) (AppProject, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return AppProject{}, err
	}
	if !snapshotIDPattern.MatchString(snapshotID) {
		return AppProject{}, ipc.NewError(ipc.CodeInvalidArgument, "Invalid backup ID.", "", false)
	}
	isAgent := len(fromAgent) > 0 && fromAgent[0]

	unlock := m.lockSlug(slug)
	defer unlock()

	currentProj, hasCurrentErr := m.loadUnlocked(slug)
	if hasCurrentErr == nil {
		if isAgent {
			if err := CheckAgentWriteAllowed(currentProj, "", "", true); err != nil {
				return AppProject{}, err
			}
			for _, scr := range currentProj.Screens {
				if scr.Locked {
					return AppProject{}, ipc.NewError(
						ipc.CodeProtectedScreenBlocked,
						fmt.Sprintf("Screen %q in app %q is AI-Locked; AI agents cannot restore snapshots over locked screens.", scr.ID, slug),
						"Unlock the screen in Press2App Studio first.",
						false,
					)
				}
				for _, blk := range scr.Blocks {
					if blk.Locked {
						return AppProject{}, ipc.NewError(
							ipc.CodeProtectedScreenBlocked,
							fmt.Sprintf("Block %q on screen %q is AI-Locked; AI agents cannot restore snapshots over locked blocks.", blk.ID, scr.ID),
							"Unlock the block in Press2App Studio first.",
							false,
						)
					}
				}
			}
		}
	} else if isAgent {
		return AppProject{}, hasCurrentErr
	}

	p := filepath.Join(m.snapshotsDir(slug), snapshotID+".json")
	b, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return AppProject{}, ipc.NewError(ipc.CodeSnapshotNotFound, fmt.Sprintf("Backup %q was not found.", snapshotID), "", false)
		}
		return AppProject{}, err
	}
	b = bytes.TrimPrefix(b, []byte{0xEF, 0xBB, 0xBF})
	var sf snapshotFile
	if err := json.Unmarshal(b, &sf); err != nil {
		return AppProject{}, err
	}
	sf.Project.Slug = slug
	if hasCurrentErr == nil {
		// Preserve current app-level AI Lock flag even for human restores.
		sf.Project.Locked = currentProj.Locked
	}
	if err := m.saveUnlocked(sf.Project); err != nil {
		return AppProject{}, err
	}
	return m.loadUnlocked(slug)
}

// DeleteSnapshot deletes one saved snapshot file from disk.
func (m *Manager) DeleteSnapshot(slug, snapshotID string, fromAgent ...bool) error {
	if err := config.ValidateSlug(slug); err != nil {
		return err
	}
	if !snapshotIDPattern.MatchString(snapshotID) {
		return ipc.NewError(ipc.CodeInvalidArgument, "Invalid backup ID.", "", false)
	}
	isAgent := len(fromAgent) > 0 && fromAgent[0]
	unlock := m.lockSlug(slug)
	defer unlock()

	if isAgent {
		if err := m.checkAgentAppLockUnlocked(slug, "modified (snapshot deleted)"); err != nil {
			return err
		}
	}

	p := filepath.Join(m.snapshotsDir(slug), snapshotID+".json")
	if err := os.Remove(p); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ipc.NewError(ipc.CodeSnapshotNotFound, fmt.Sprintf("Backup %q was not found.", snapshotID), "", false)
		}
		return err
	}
	return nil
}

func findScreenIdx(screens []Screen, id string) int {
	for i, s := range screens {
		if s.ID == id {
			return i
		}
	}
	return -1
}

func sanitizeScreenID(raw string) string {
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

func randomHex(nBytes int) string {
	buf := make([]byte, nBytes)
	_, _ = rand.Read(buf)
	return hex.EncodeToString(buf)
}

func writeJSONAtomic(path string, v any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	b, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	f, err := os.CreateTemp(dir, filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	tmpPath := f.Name()
	cleanupTmp := true
	defer func() {
		if cleanupTmp {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := f.Write(append(b, '\n')); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		_ = f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	// Bounded retry on transient Windows sharing violations (AV scanners / concurrent readers).
	var renameErr error
	for attempt := 0; attempt < 12; attempt++ {
		renameErr = os.Rename(tmpPath, path)
		if renameErr == nil {
			cleanupTmp = false
			return nil
		}
		time.Sleep(time.Duration(10*(attempt+1)) * time.Millisecond)
	}
	return renameErr
}
