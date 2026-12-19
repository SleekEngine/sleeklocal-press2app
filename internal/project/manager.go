package project

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/config"
	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
	"github.com/SleekEngine/sleeklocal-press2app/internal/wpbridge"
)

type slugLockEntry struct {
	mu   sync.Mutex
	refs int
}

// Manager manages structured Press2App projects under <SLPRESS2APP_HOME>\apps\<slug>\.
type Manager struct {
	appsDir    string
	exportsDir string

	mu        sync.Mutex
	slugLocks map[string]*slugLockEntry
}

// NewManager creates a project manager anchored to appsDir and exportsDir.
func NewManager(appsDir, exportsDir string) *Manager {
	return &Manager{
		appsDir:    appsDir,
		exportsDir: exportsDir,
		slugLocks:  map[string]*slugLockEntry{},
	}
}

func (m *Manager) lockSlug(slug string) func() {
	m.mu.Lock()
	if m.slugLocks == nil {
		m.slugLocks = map[string]*slugLockEntry{}
	}
	entry, ok := m.slugLocks[slug]
	if !ok {
		entry = &slugLockEntry{}
		m.slugLocks[slug] = entry
	}
	entry.refs++
	m.mu.Unlock()

	entry.mu.Lock()
	return func() {
		entry.mu.Unlock()
		m.mu.Lock()
		entry.refs--
		if entry.refs == 0 && m.slugLocks[slug] == entry {
			delete(m.slugLocks, slug)
		}
		m.mu.Unlock()
	}
}

func (m *Manager) lockTwoSlugs(a, b string) func() {
	if a == b {
		return m.lockSlug(a)
	}
	if a < b {
		u1 := m.lockSlug(a)
		u2 := m.lockSlug(b)
		return func() {
			u2()
			u1()
		}
	}
	u1 := m.lockSlug(b)
	u2 := m.lockSlug(a)
	return func() {
		u2()
		u1()
	}
}

// LockedProjectTx exposes unlocked project persistence primitives while the per-slug mutex is held.
type LockedProjectTx struct {
	m    *Manager
	slug string
}

func (tx *LockedProjectTx) Load() (AppProject, error) {
	return tx.m.loadUnlocked(tx.slug)
}

func (tx *LockedProjectTx) Save(proj AppProject) error {
	if proj.Slug != tx.slug {
		return ipc.NewError(ipc.CodeInvalidArgument, "Locked transaction slug mismatch.", "", false)
	}
	return tx.m.saveUnlocked(proj)
}

func (tx *LockedProjectTx) CreateSnapshot(label string, auto bool) (SnapshotMeta, error) {
	return tx.m.createSnapshotUnlocked(tx.slug, label, auto)
}

// ApplyWithLock executes fn while holding the per-slug mutex across load -> mutate -> snapshot -> save.
func (m *Manager) ApplyWithLock(slug string, fn func(tx *LockedProjectTx) error) error {
	if err := config.ValidateSlug(slug); err != nil {
		return err
	}
	unlock := m.lockSlug(slug)
	defer unlock()
	return fn(&LockedProjectTx{m: m, slug: slug})
}

type appManifestDisk struct {
	Schema     int              `json:"schema"`
	Slug       string           `json:"slug"`
	Name       string           `json:"name"`
	StarterKit string           `json:"starter_kit"`
	Pinned     bool             `json:"pinned"`
	Locked     bool             `json:"locked"`
	Group      string           `json:"group,omitempty"`
	Tags       []ipc.AppTag     `json:"tags,omitempty"`
	Theme      ThemeConfig      `json:"theme"`
	Source     DataSourceConfig `json:"source"`
	Publish    PublishConfig    `json:"publish"`
	BottomTabs []BottomTab      `json:"bottom_tabs"`
	ScreenIDs  []string         `json:"screen_ids"`
	CreatedAt  string           `json:"created_at"`
	UpdatedAt  string           `json:"updated_at"`
}

func (m *Manager) appRoot(slug string) string {
	return filepath.Join(m.appsDir, slug)
}

func (m *Manager) screensDir(slug string) string {
	return filepath.Join(m.appRoot(slug), "screens")
}

func (m *Manager) snapshotsDir(slug string) string {
	return filepath.Join(m.appRoot(slug), "snapshots")
}

// Create creates a new structured AppProject on disk from a starter kit.
func (m *Manager) Create(p ipc.AppCreateParams) (AppProject, error) {
	slug := strings.TrimSpace(p.Slug)
	if slug == "" {
		if strings.TrimSpace(p.Name) != "" {
			slug = config.Slugify(p.Name)
		} else if strings.TrimSpace(p.WPURL) != "" {
			slug = config.Slugify(p.WPURL)
		} else {
			slug = config.Slugify(p.StarterKit)
		}
	}
	if err := config.ValidateSlug(slug); err != nil {
		return AppProject{}, err
	}
	if ipc.ContainsWooAdminSecret(p.WPURL) {
		return AppProject{}, ipc.NewError(ipc.CodeSecretRejected, "WooCommerce ck_/cs_ secrets are never allowed in Press2App URLs.", "Provide only the base site URL.", false)
	}
	if strings.TrimSpace(p.WPURL) != "" {
		normURL, urlErr := wpbridge.NormalizeSiteURL(p.WPURL)
		if urlErr != nil {
			return AppProject{}, urlErr
		}
		p.WPURL = normURL
		if strings.TrimSpace(p.SourceMode) == "" || p.SourceMode == "sample" {
			if strings.TrimSpace(p.PressSlug) != "" {
				p.SourceMode = "press_local"
			} else {
				p.SourceMode = "wp_live"
			}
		}
	}
	unlock := m.lockSlug(slug)
	defer unlock()

	if _, err := os.Stat(filepath.Join(m.appRoot(slug), "app.json")); err == nil {
		return AppProject{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("An app with slug %q already exists.", slug), "Choose another app name or slug.", false)
	}

	proj := BuildFromStarterKit(slug, p.Name, p.StarterKit, p.SourceMode, p.WPURL, p.PressSlug, p.BundleID)
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, err
	}
	_, _ = m.createSnapshotUnlocked(slug, "Initial setup", true)
	return m.loadUnlocked(slug)
}

// Load reads <appsDir>/<slug>/app.json and every screens/<id>.blocks.json file.
func (m *Manager) Load(slug string) (AppProject, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return AppProject{}, err
	}
	unlock := m.lockSlug(slug)
	defer unlock()
	return m.loadUnlocked(slug)
}

func (m *Manager) loadUnlocked(slug string) (AppProject, error) {
	manifestPath := filepath.Join(m.appRoot(slug), "app.json")
	raw, err := os.ReadFile(manifestPath)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return AppProject{}, ipc.NewError(ipc.CodeAppNotFound, fmt.Sprintf("App %q was not found.", slug), "Check available apps via `slpress2app apps list`.", false)
		}
		return AppProject{}, err
	}
	var disk appManifestDisk
	if err := json.Unmarshal(raw, &disk); err != nil {
		return AppProject{}, fmt.Errorf("parse %s: %w", manifestPath, err)
	}

	proj := AppProject{
		Schema:     disk.Schema,
		Slug:       disk.Slug,
		Name:       disk.Name,
		StarterKit: disk.StarterKit,
		Pinned:     disk.Pinned,
		Locked:     disk.Locked,
		Group:      disk.Group,
		Tags:       disk.Tags,
		Theme:      disk.Theme,
		Source:     disk.Source,
		Publish:    disk.Publish,
		BottomTabs: disk.BottomTabs,
		Screens:    make([]Screen, 0, len(disk.ScreenIDs)),
		CreatedAt:  disk.CreatedAt,
		UpdatedAt:  disk.UpdatedAt,
	}

	for _, sid := range disk.ScreenIDs {
		sPath := filepath.Join(m.screensDir(slug), sid+".blocks.json")
		sb, err := os.ReadFile(sPath)
		if err != nil {
			return AppProject{}, fmt.Errorf("read screen %q (%s): %w", sid, sPath, err)
		}
		var scr Screen
		if err := json.Unmarshal(sb, &scr); err != nil {
			return AppProject{}, fmt.Errorf("parse screen %q (%s): %w", sid, sPath, err)
		}
		if scr.Blocks == nil {
			scr.Blocks = []Block{}
		}
		proj.Screens = append(proj.Screens, scr)
	}
	return proj, nil
}

// Save atomically persists app.json and screens/<id>.blocks.json for each screen.
func (m *Manager) Save(proj AppProject) error {
	if err := config.ValidateSlug(proj.Slug); err != nil {
		return err
	}
	unlock := m.lockSlug(proj.Slug)
	defer unlock()
	return m.saveUnlocked(proj)
}

// SaveFromStudio persists a full-project save from Studio while preserving the on-disk Locked flag
// and rejecting stale concurrent writes when expected_updated_at mismatches.
func (m *Manager) SaveFromStudio(proj AppProject, fromAgent bool) (AppProject, error) {
	if err := config.ValidateSlug(proj.Slug); err != nil {
		return AppProject{}, err
	}
	unlock := m.lockSlug(proj.Slug)
	defer unlock()

	if _, err := os.Stat(filepath.Join(m.appRoot(proj.Slug), "app.json")); err == nil {
		onDisk, loadErr := m.loadUnlocked(proj.Slug)
		if loadErr != nil {
			return AppProject{}, loadErr
		}
		if fromAgent {
			if err := CheckAgentWriteAllowed(onDisk, "", "", true); err != nil {
				return AppProject{}, err
			}
			// Enforce screen-level and block-level AI Locks on full-project app.save from non-Studio/agent callers!
			if err := CheckProjectDiffRespectsLocks(onDisk, proj); err != nil {
				return AppProject{}, err
			}
		}
		if proj.ExpectedUpdatedAt != "" && onDisk.UpdatedAt != "" && proj.ExpectedUpdatedAt != onDisk.UpdatedAt {
			return AppProject{}, ipc.NewError(
				ipc.CodeInvalidArgument,
				"Project was modified concurrently on disk.",
				"Reload the app before saving so recent edits or lock changes are not overwritten.",
				true,
			)
		}
		// Lock state ONLY changes via app.lock — never let a full-project app.save revert Locked!
		proj.Locked = onDisk.Locked
	}
	proj.ExpectedUpdatedAt = ""
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, err
	}
	return m.loadUnlocked(proj.Slug)
}

// SetAppLock atomically updates an app's AI Lock flag under the per-slug mutex.
func (m *Manager) SetAppLock(slug string, locked bool) (AppProject, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return AppProject{}, err
	}
	unlock := m.lockSlug(slug)
	defer unlock()

	proj, err := m.loadUnlocked(slug)
	if err != nil {
		return AppProject{}, err
	}
	proj.Locked = locked
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, err
	}
	return m.loadUnlocked(slug)
}

// UpdateMeta atomically updates name, pinned, group, and/or tags under the per-slug mutex.
func (m *Manager) UpdateMeta(p ipc.AppMetaUpdateParams) (AppProject, error) {
	if err := config.ValidateSlug(p.Slug); err != nil {
		return AppProject{}, err
	}
	unlock := m.lockSlug(p.Slug)
	defer unlock()

	proj, err := m.loadUnlocked(p.Slug)
	if err != nil {
		return AppProject{}, err
	}
	if p.Name != nil && strings.TrimSpace(*p.Name) != "" {
		proj.Name = strings.TrimSpace(*p.Name)
	}
	if p.Pinned != nil {
		proj.Pinned = *p.Pinned
	}
	if p.Group != nil {
		proj.Group = strings.TrimSpace(*p.Group)
	}
	if p.Tags != nil {
		proj.Tags = *p.Tags
	}
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, err
	}
	return m.loadUnlocked(p.Slug)
}

func (m *Manager) saveUnlocked(proj AppProject) error {
	if err := ValidateProject(&proj); err != nil {
		return err
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if proj.CreatedAt == "" {
		proj.CreatedAt = now
	}
	proj.UpdatedAt = now
	if proj.Schema == 0 {
		proj.Schema = SchemaVersion
	}

	root := m.appRoot(proj.Slug)
	sDir := m.screensDir(proj.Slug)
	snapDir := m.snapshotsDir(proj.Slug)
	for _, d := range []string{root, sDir, snapDir} {
		if err := os.MkdirAll(d, 0o700); err != nil {
			return err
		}
	}

	screenIDs := make([]string, 0, len(proj.Screens))
	keepFiles := map[string]bool{}
	for _, scr := range proj.Screens {
		sid := sanitizeScreenID(scr.ID)
		scr.ID = sid
		if scr.Blocks == nil {
			scr.Blocks = []Block{}
		}
		screenIDs = append(screenIDs, sid)
		fname := sid + ".blocks.json"
		keepFiles[fname] = true
		if err := writeJSONAtomic(filepath.Join(sDir, fname), scr); err != nil {
			return err
		}
	}

	// Clean up removed screen files — NEVER delete unreadable or corrupted screen files!
	if entries, err := os.ReadDir(sDir); err == nil {
		for _, e := range entries {
			if !e.IsDir() && strings.HasSuffix(e.Name(), ".blocks.json") && !keepFiles[e.Name()] {
				stalePath := filepath.Join(sDir, e.Name())
				raw, readErr := os.ReadFile(stalePath)
				if readErr != nil {
					continue
				}
				var check Screen
				if json.Unmarshal(raw, &check) != nil {
					continue
				}
				_ = os.Remove(stalePath)
			}
		}
	}

	disk := appManifestDisk{
		Schema:     proj.Schema,
		Slug:       proj.Slug,
		Name:       proj.Name,
		StarterKit: proj.StarterKit,
		Pinned:     proj.Pinned,
		Locked:     proj.Locked,
		Group:      proj.Group,
		Tags:       proj.Tags,
		Theme:      proj.Theme,
		Source:     proj.Source,
		Publish:    proj.Publish,
		BottomTabs: proj.BottomTabs,
		ScreenIDs:  screenIDs,
		CreatedAt:  proj.CreatedAt,
		UpdatedAt:  proj.UpdatedAt,
	}
	return writeJSONAtomic(filepath.Join(root, "app.json"), disk)
}

// Delete removes an app directory completely.
func (m *Manager) Delete(slug string) error {
	if err := config.ValidateSlug(slug); err != nil {
		return err
	}
	unlock := m.lockSlug(slug)
	defer unlock()
	return os.RemoveAll(m.appRoot(slug))
}

// Clone duplicates an existing app under a new slug and name.
func (m *Manager) Clone(p ipc.AppCloneParams) (AppProject, error) {
	if err := config.ValidateSlug(p.SourceSlug); err != nil {
		return AppProject{}, err
	}
	targetSlug := strings.TrimSpace(p.TargetSlug)
	if targetSlug == "" {
		targetSlug = config.Slugify(p.TargetName)
	}
	if err := config.ValidateSlug(targetSlug); err != nil {
		return AppProject{}, err
	}
	unlock := m.lockTwoSlugs(p.SourceSlug, targetSlug)
	defer unlock()

	src, err := m.loadUnlocked(p.SourceSlug)
	if err != nil {
		return AppProject{}, err
	}
	if _, err := os.Stat(filepath.Join(m.appRoot(targetSlug), "app.json")); err == nil {
		return AppProject{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Target slug %q already exists.", targetSlug), "Pick a unique slug.", false)
	}
	src.Slug = targetSlug
	if strings.TrimSpace(p.TargetName) != "" {
		src.Name = strings.TrimSpace(p.TargetName)
	} else {
		src.Name = src.Name + " Copy"
	}
	src.Locked = false
	src.Pinned = false
	src.Publish.BundleID = DeriveBundleIDFromDomain(src.Source.WPURL, targetSlug)
	src.CreatedAt = time.Now().UTC().Format(time.RFC3339)
	if err := m.saveUnlocked(src); err != nil {
		return AppProject{}, err
	}
	_, _ = m.createSnapshotUnlocked(targetSlug, "Cloned from "+p.SourceSlug, true)
	return m.loadUnlocked(targetSlug)
}

// CheckAgentWriteAllowed enforces app-level, screen-level, and block-level AI Lock.
func CheckAgentWriteAllowed(proj AppProject, screenID, blockID string, fromAgent bool) error {
	if !fromAgent {
		return nil
	}
	if proj.Locked {
		return ipc.NewError(
			ipc.CodeProtectedAppBlocked,
			fmt.Sprintf("App %q is AI-Locked and cannot be modified by an AI agent.", proj.Slug),
			"Unlock this app manually inside Press2App Studio (Design -> Inspector -> AI Lock) to allow AI edits.",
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
							fmt.Sprintf("Screen %q in app %q is AI-Locked.", scr.ID, proj.Slug),
							"Unlock this screen in Press2App Studio's block outline or Inspector Advanced drawer.",
							false,
						)
					}
					if blk.Locked {
						return ipc.NewError(
							ipc.CodeProtectedScreenBlocked,
							fmt.Sprintf("Block %q on screen %q is AI-Locked.", blockID, scr.ID),
							"Unlock this block in Press2App Studio before letting an AI agent edit it.",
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
					fmt.Sprintf("Screen %q in app %q is AI-Locked.", screenID, proj.Slug),
					"Unlock this screen in Press2App Studio's block outline or Inspector Advanced drawer.",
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
		incomingScreens[s.ID] = s
	}
	for _, oldScr := range onDisk.Screens {
		newScr, exists := incomingScreens[oldScr.ID]
		if oldScr.Locked {
			if !exists {
				return ipc.NewError(ipc.CodeProtectedScreenBlocked, fmt.Sprintf("Screen %q in app %q is AI-Locked and cannot be deleted.", oldScr.ID, onDisk.Slug), "Unlock this screen in Press2App Studio first.", false)
			}
			oldBytes, _ := json.Marshal(oldScr)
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
// Checks leading '_' or '+' BEFORE any slug stripping so names like '_layout', '_sitemap', '+not-found', and '+html' are always rejected.
func IsReservedScreenID(id string) bool {
	trimmed := strings.ToLower(strings.TrimSpace(id))
	if trimmed == "" {
		return false
	}
	if strings.HasPrefix(trimmed, "_") || strings.HasPrefix(trimmed, "+") {
		return true
	}
	switch trimmed {
	case "index", "layout", "_layout", "_sitemap", "product", "post", "checkout", "login", "register", "account", "custom",
		"delete-account", "delete_account", "report-content", "report_content", "not-found", "not_found", "+not-found", "+html":
		return true
	default:
		return false
	}
}

// AddScreen appends a new screen to the project.
func (m *Manager) AddScreen(p ipc.ScreenAddParams) (AppProject, error) {
	if err := config.ValidateSlug(p.Slug); err != nil {
		return AppProject{}, err
	}
	unlock := m.lockSlug(p.Slug)
	defer unlock()

	proj, err := m.loadUnlocked(p.Slug)
	if err != nil {
		return AppProject{}, err
	}
	if err := CheckAgentWriteAllowed(proj, "", "", p.FromAgent); err != nil {
		return AppProject{}, err
	}
	if p.FromAgent {
		_, _ = m.createSnapshotUnlocked(proj.Slug, "Auto before AI add screen", true)
	}
	rawID := strings.ToLower(strings.TrimSpace(p.ID))
	rawTitle := strings.ToLower(strings.TrimSpace(p.Title))
	if IsReservedScreenID(rawID) || IsReservedScreenID(rawTitle) {
		return AppProject{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			"Screen names starting with '_' or '+' and reserved routes like '_layout' or 'index' cannot be used.",
			"Choose a different screen name (e.g., 'deals', 'about', 'catalog', or 'updates').",
			false,
		)
	}
	sid := sanitizeScreenID(p.ID)
	if sid == "" {
		sid = sanitizeScreenID(p.Title)
	}
	if IsReservedScreenID(sid) {
		return AppProject{}, ipc.NewError(
			ipc.CodeInvalidArgument,
			"Screen names starting with '_' or '+' and reserved routes like '_layout' or 'index' cannot be used.",
			"Choose a different screen name (e.g., 'deals', 'about', 'catalog', or 'updates').",
			false,
		)
	}
	if sid == "" {
		sid = "screen-" + randomHex(3)
	}
	for _, s := range proj.Screens {
		if s.ID == sid {
			return AppProject{}, ipc.NewError(ipc.CodeInvalidArgument, fmt.Sprintf("Screen %q already exists.", sid), "Use a different screen id.", false)
		}
	}
	title := strings.TrimSpace(p.Title)
	if title == "" {
		title = humanizeStarterName(sid, "")
	}
	kind := strings.TrimSpace(p.Kind)
	if kind != "detail" {
		kind = "tab"
	}
	icon := strings.TrimSpace(p.Icon)
	if icon == "" {
		icon = "layers"
	}
	newScreen := Screen{
		ID:    sid,
		Title: title,
		Icon:  icon,
		Kind:  kind,
		Blocks: []Block{
			DefaultBlockForType("blk-"+randomHex(4), "header", title),
		},
	}
	proj.Screens = append(proj.Screens, newScreen)
	if kind == "tab" && len(proj.BottomTabs) < 5 {
		proj.BottomTabs = append(proj.BottomTabs, BottomTab{ScreenID: sid, Label: title, Icon: icon})
	}
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, err
	}
	return m.loadUnlocked(p.Slug)
}

// SetScreenLock sets or clears AI Lock on a specific screen.
func (m *Manager) SetScreenLock(p ipc.ScreenLockParams) (AppProject, error) {
	if err := config.ValidateSlug(p.Slug); err != nil {
		return AppProject{}, err
	}
	unlock := m.lockSlug(p.Slug)
	defer unlock()

	proj, err := m.loadUnlocked(p.Slug)
	if err != nil {
		return AppProject{}, err
	}
	found := false
	for i := range proj.Screens {
		if proj.Screens[i].ID == p.ScreenID {
			proj.Screens[i].Locked = p.Locked
			found = true
			break
		}
	}
	if !found {
		return AppProject{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", p.ScreenID), "", false)
	}
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, err
	}
	return m.loadUnlocked(p.Slug)
}

// AddBlock inserts a visual block into a screen.
func (m *Manager) AddBlock(p ipc.BlockAddParams) (AppProject, Block, error) {
	if err := config.ValidateSlug(p.Slug); err != nil {
		return AppProject{}, Block{}, err
	}
	unlock := m.lockSlug(p.Slug)
	defer unlock()

	proj, err := m.loadUnlocked(p.Slug)
	if err != nil {
		return AppProject{}, Block{}, err
	}
	if err := CheckAgentWriteAllowed(proj, p.ScreenID, "", p.FromAgent); err != nil {
		return AppProject{}, Block{}, err
	}
	if p.FromAgent {
		_, _ = m.createSnapshotUnlocked(proj.Slug, "Auto before AI add block", true)
	}
	idx := findScreenIdx(proj.Screens, p.ScreenID)
	if idx < 0 {
		return AppProject{}, Block{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", p.ScreenID), "", false)
	}
	blk := DefaultBlockForType("blk-"+randomHex(4), p.Type, p.Title)
	for k, v := range p.Props {
		if blk.Props == nil {
			blk.Props = map[string]any{}
		}
		blk.Props[k] = v
	}
	blocks := proj.Screens[idx].Blocks
	if p.Position != nil && *p.Position >= 0 && *p.Position < len(blocks) {
		pos := *p.Position
		blocks = append(blocks[:pos], append([]Block{blk}, blocks[pos:]...)...)
	} else {
		blocks = append(blocks, blk)
	}
	proj.Screens[idx].Blocks = blocks
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, Block{}, err
	}
	saved, err := m.loadUnlocked(p.Slug)
	if err != nil {
		return AppProject{}, Block{}, err
	}
	return saved, blk, nil
}

// UpdateBlock modifies an existing block's visual settings.
func (m *Manager) UpdateBlock(p ipc.BlockUpdateParams) (AppProject, Block, error) {
	if err := config.ValidateSlug(p.Slug); err != nil {
		return AppProject{}, Block{}, err
	}
	unlock := m.lockSlug(p.Slug)
	defer unlock()

	proj, err := m.loadUnlocked(p.Slug)
	if err != nil {
		return AppProject{}, Block{}, err
	}
	if err := CheckAgentWriteAllowed(proj, p.ScreenID, p.BlockID, p.FromAgent); err != nil {
		return AppProject{}, Block{}, err
	}
	if p.FromAgent {
		_, _ = m.createSnapshotUnlocked(proj.Slug, "Auto before AI edit block", true)
	}
	sIdx := findScreenIdx(proj.Screens, p.ScreenID)
	if sIdx < 0 {
		return AppProject{}, Block{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", p.ScreenID), "", false)
	}
	bIdx := -1
	for i, b := range proj.Screens[sIdx].Blocks {
		if b.ID == p.BlockID {
			bIdx = i
			break
		}
	}
	if bIdx < 0 {
		return AppProject{}, Block{}, ipc.NewError(ipc.CodeBlockNotFound, fmt.Sprintf("Block %q not found on screen %q.", p.BlockID, p.ScreenID), "", false)
	}

	blk := proj.Screens[sIdx].Blocks[bIdx]
	if p.Title != nil {
		blk.Title = *p.Title
	}
	if p.DataBinding != nil {
		blk.DataBinding = *p.DataBinding
	}
	if p.StylePreset != nil {
		blk.StylePreset = *p.StylePreset
	}
	if p.Accent != nil {
		blk.Accent = *p.Accent
	}
	if p.Visible != nil {
		blk.Visible = *p.Visible
	}
	if p.Locked != nil && !p.FromAgent {
		blk.Locked = *p.Locked
	}
	if len(p.Action) > 0 {
		if t, ok := p.Action["type"].(string); ok {
			blk.Action.Type = t
		}
		if tgt, ok := p.Action["target"].(string); ok {
			blk.Action.Target = tgt
		}
	}
	if len(p.Props) > 0 {
		if blk.Props == nil {
			blk.Props = map[string]any{}
		}
		for k, v := range p.Props {
			blk.Props[k] = v
		}
	}
	proj.Screens[sIdx].Blocks[bIdx] = blk
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, Block{}, err
	}
	saved, err := m.loadUnlocked(p.Slug)
	if err != nil {
		return AppProject{}, Block{}, err
	}
	return saved, blk, nil
}

// ReorderBlocks reorders blocks on a screen according to blockIDs.
func (m *Manager) ReorderBlocks(p ipc.BlockReorderParams) (AppProject, error) {
	if err := config.ValidateSlug(p.Slug); err != nil {
		return AppProject{}, err
	}
	unlock := m.lockSlug(p.Slug)
	defer unlock()

	proj, err := m.loadUnlocked(p.Slug)
	if err != nil {
		return AppProject{}, err
	}
	if err := CheckAgentWriteAllowed(proj, p.ScreenID, "", p.FromAgent); err != nil {
		return AppProject{}, err
	}
	sIdx := findScreenIdx(proj.Screens, p.ScreenID)
	if sIdx < 0 {
		return AppProject{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", p.ScreenID), "", false)
	}
	origBlocks := proj.Screens[sIdx].Blocks
	byID := map[string]Block{}
	for _, b := range origBlocks {
		byID[b.ID] = b
	}
	reordered := make([]Block, 0, len(origBlocks))
	seen := map[string]bool{}
	for _, id := range p.BlockIDs {
		if blk, ok := byID[id]; ok && !seen[id] {
			reordered = append(reordered, blk)
			seen[id] = true
		}
	}
	for _, b := range origBlocks {
		if !seen[b.ID] {
			reordered = append(reordered, b)
		}
	}
	if err := CheckReorderRespectsBlockLocks(origBlocks, reordered, proj.Screens[sIdx].ID, p.FromAgent); err != nil {
		return AppProject{}, err
	}
	proj.Screens[sIdx].Blocks = reordered
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, err
	}
	return m.loadUnlocked(p.Slug)
}

// DeleteBlock removes one block from a screen.
func (m *Manager) DeleteBlock(p ipc.BlockDeleteParams) (AppProject, error) {
	if err := config.ValidateSlug(p.Slug); err != nil {
		return AppProject{}, err
	}
	unlock := m.lockSlug(p.Slug)
	defer unlock()

	proj, err := m.loadUnlocked(p.Slug)
	if err != nil {
		return AppProject{}, err
	}
	if err := CheckAgentWriteAllowed(proj, p.ScreenID, p.BlockID, p.FromAgent); err != nil {
		return AppProject{}, err
	}
	if p.FromAgent {
		_, _ = m.createSnapshotUnlocked(proj.Slug, "Auto before AI delete block", true)
	}
	sIdx := findScreenIdx(proj.Screens, p.ScreenID)
	if sIdx < 0 {
		return AppProject{}, ipc.NewError(ipc.CodeScreenNotFound, fmt.Sprintf("Screen %q not found.", p.ScreenID), "", false)
	}
	out := make([]Block, 0, len(proj.Screens[sIdx].Blocks))
	found := false
	for _, b := range proj.Screens[sIdx].Blocks {
		if b.ID == p.BlockID {
			found = true
			continue
		}
		out = append(out, b)
	}
	if !found {
		return AppProject{}, ipc.NewError(ipc.CodeBlockNotFound, fmt.Sprintf("Block %q not found.", p.BlockID), "", false)
	}
	proj.Screens[sIdx].Blocks = out
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, err
	}
	return m.loadUnlocked(p.Slug)
}

// UpdateTheme updates the app's brand color, mode, typography, or corner radius.
func (m *Manager) UpdateTheme(p ipc.ThemeUpdateParams) (AppProject, error) {
	if err := config.ValidateSlug(p.Slug); err != nil {
		return AppProject{}, err
	}
	unlock := m.lockSlug(p.Slug)
	defer unlock()

	proj, err := m.loadUnlocked(p.Slug)
	if err != nil {
		return AppProject{}, err
	}
	if err := CheckAgentWriteAllowed(proj, "", "", p.FromAgent); err != nil {
		return AppProject{}, err
	}
	if p.FromAgent {
		_, _ = m.createSnapshotUnlocked(proj.Slug, "Auto before AI theme update", true)
	}
	if strings.TrimSpace(p.PrimaryHex) != "" {
		proj.Theme.PrimaryHex = strings.TrimSpace(p.PrimaryHex)
		proj.Publish.IconAccentHex = proj.Theme.PrimaryHex
	}
	if strings.TrimSpace(p.Mode) != "" {
		proj.Theme.Mode = strings.TrimSpace(p.Mode)
	}
	if strings.TrimSpace(p.FontPreset) != "" {
		proj.Theme.FontPreset = strings.TrimSpace(p.FontPreset)
	}
	if strings.TrimSpace(p.Radius) != "" {
		proj.Theme.Radius = strings.TrimSpace(p.Radius)
	}
	if err := m.saveUnlocked(proj); err != nil {
		return AppProject{}, err
	}
	return m.loadUnlocked(p.Slug)
}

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
		label = "Manual snapshot"
	}
	now := time.Now().UTC()
	id := fmt.Sprintf("snap-%s-%s", now.Format("20060102-150405"), randomHex(2))
	meta := SnapshotMeta{
		ID:        id,
		AppSlug:   slug,
		Label:     strings.TrimSpace(label),
		Auto:      auto,
		CreatedAt: now.Format(time.RFC3339),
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
		var sf snapshotFile
		if json.Unmarshal(b, &sf) == nil {
			if fi, sErr := os.Stat(p); sErr == nil {
				sf.Meta.SizeBytes = fi.Size()
			}
			out = append(out, sf.Meta)
		}
	}
	sort.Slice(out, func(i, j int) bool {
		return out[i].CreatedAt > out[j].CreatedAt
	})
	return out, nil
}

// RestoreSnapshot restores an app project cleanly from a saved snapshot ID.
// When fromAgent is true, blocks restore if the app or ANY screen/block is AI-Locked.
// Even for human restores, preserves the current app-level Locked flag so restoring an old
// snapshot never silently unlocks a locked app.
func (m *Manager) RestoreSnapshot(slug, snapshotID string, fromAgent ...bool) (AppProject, error) {
	if err := config.ValidateSlug(slug); err != nil {
		return AppProject{}, err
	}
	if strings.ContainsAny(snapshotID, `/\..`) {
		return AppProject{}, ipc.NewError(ipc.CodeInvalidArgument, "Invalid snapshot ID.", "", false)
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
			return AppProject{}, ipc.NewError(ipc.CodeSnapshotNotFound, fmt.Sprintf("Snapshot %q not found.", snapshotID), "", false)
		}
		return AppProject{}, err
	}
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
func (m *Manager) DeleteSnapshot(slug, snapshotID string) error {
	if err := config.ValidateSlug(slug); err != nil {
		return err
	}
	if strings.TrimSpace(snapshotID) == "" || strings.ContainsAny(snapshotID, `/\..`) {
		return ipc.NewError(ipc.CodeInvalidArgument, "Invalid snapshot ID.", "", false)
	}
	unlock := m.lockSlug(slug)
	defer unlock()

	p := filepath.Join(m.snapshotsDir(slug), snapshotID+".json")
	if err := os.Remove(p); err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return ipc.NewError(ipc.CodeSnapshotNotFound, fmt.Sprintf("Snapshot %q not found.", snapshotID), "", false)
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
