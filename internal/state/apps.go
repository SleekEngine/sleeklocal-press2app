package state

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

// ErrAppNotFound is returned when an app slug does not exist in state.db.
var ErrAppNotFound = errors.New("app not found")

// AppRecord mirrors a row in the apps table.
type AppRecord struct {
	Slug         string
	Name         string
	StarterKit   string
	SourceMode   string
	WPURL        string
	BundleID     string
	PrimaryHex   string
	Pinned       bool
	Locked       bool
	Group        string
	Tags         []ipc.AppTag
	ScreensCount int
	CreatedAt    string
	UpdatedAt    string
}

// ToSummary converts an AppRecord to an ipc.AppSummary DTO.
func (r AppRecord) ToSummary() ipc.AppSummary {
	return ipc.AppSummary{
		Slug:       r.Slug,
		Name:       r.Name,
		StarterKit: r.StarterKit,
		SourceMode: r.SourceMode,
		WPURL:      r.WPURL,
		BundleID:   r.BundleID,
		PrimaryHex: r.PrimaryHex,
		Pinned:     r.Pinned,
		Locked:     r.Locked,
		Group:      r.Group,
		Tags:       r.Tags,
		Screens:    r.ScreensCount,
		CreatedAt:  r.CreatedAt,
		UpdatedAt:  r.UpdatedAt,
	}
}

// ListApps returns all apps ordered by pinned desc, updated_at desc.
func (s *Store) ListApps(ctx context.Context) ([]AppRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT slug, name, starter_kit, source_mode, wp_url, bundle_id, primary_hex,
		       pinned, locked, app_group, tags_json, screens_count, created_at, updated_at
		FROM apps
		ORDER BY pinned DESC, updated_at DESC, slug ASC
	`)
	if err != nil {
		return nil, fmt.Errorf("list apps: %w", err)
	}
	defer rows.Close()

	var out []AppRecord
	for rows.Next() {
		var r AppRecord
		var pinnedInt, lockedInt int
		var tagsJSON string
		if err := rows.Scan(
			&r.Slug, &r.Name, &r.StarterKit, &r.SourceMode, &r.WPURL, &r.BundleID,
			&r.PrimaryHex, &pinnedInt, &lockedInt, &r.Group, &tagsJSON, &r.ScreensCount,
			&r.CreatedAt, &r.UpdatedAt,
		); err != nil {
			return nil, fmt.Errorf("scan app: %w", err)
		}
		r.Pinned = pinnedInt != 0
		r.Locked = lockedInt != 0
		if tagsJSON != "" {
			_ = json.Unmarshal([]byte(tagsJSON), &r.Tags)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// GetApp retrieves one app metadata record by slug.
func (s *Store) GetApp(ctx context.Context, slug string) (AppRecord, error) {
	var r AppRecord
	var pinnedInt, lockedInt int
	var tagsJSON string
	err := s.db.QueryRowContext(ctx, `
		SELECT slug, name, starter_kit, source_mode, wp_url, bundle_id, primary_hex,
		       pinned, locked, app_group, tags_json, screens_count, created_at, updated_at
		FROM apps
		WHERE slug = ?
	`, slug).Scan(
		&r.Slug, &r.Name, &r.StarterKit, &r.SourceMode, &r.WPURL, &r.BundleID,
		&r.PrimaryHex, &pinnedInt, &lockedInt, &r.Group, &tagsJSON, &r.ScreensCount,
		&r.CreatedAt, &r.UpdatedAt,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return AppRecord{}, ErrAppNotFound
	}
	if err != nil {
		return AppRecord{}, fmt.Errorf("get app %q: %w", slug, err)
	}
	r.Pinned = pinnedInt != 0
	r.Locked = lockedInt != 0
	if tagsJSON != "" {
		_ = json.Unmarshal([]byte(tagsJSON), &r.Tags)
	}
	return r, nil
}

// UpsertApp inserts or updates an app metadata row.
func (s *Store) UpsertApp(ctx context.Context, r AppRecord) error {
	now := time.Now().UTC().Format(time.RFC3339)
	if r.CreatedAt == "" {
		r.CreatedAt = now
	}
	if r.UpdatedAt == "" {
		r.UpdatedAt = now
	}
	if r.PrimaryHex == "" {
		r.PrimaryHex = "#0284C7"
	}
	tagsBytes, _ := json.Marshal(r.Tags)
	if len(r.Tags) == 0 {
		tagsBytes = []byte("[]")
	}
	pinnedInt := 0
	if r.Pinned {
		pinnedInt = 1
	}
	lockedInt := 0
	if r.Locked {
		lockedInt = 1
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO apps (slug, name, starter_kit, source_mode, wp_url, bundle_id, primary_hex,
		                  pinned, locked, app_group, tags_json, screens_count, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(slug) DO UPDATE SET
			name = excluded.name,
			starter_kit = excluded.starter_kit,
			source_mode = excluded.source_mode,
			wp_url = excluded.wp_url,
			bundle_id = excluded.bundle_id,
			primary_hex = excluded.primary_hex,
			pinned = excluded.pinned,
			locked = excluded.locked,
			app_group = excluded.app_group,
			tags_json = excluded.tags_json,
			screens_count = excluded.screens_count,
			updated_at = excluded.updated_at
	`, r.Slug, r.Name, r.StarterKit, r.SourceMode, r.WPURL, r.BundleID, r.PrimaryHex,
		pinnedInt, lockedInt, r.Group, string(tagsBytes), r.ScreensCount, r.CreatedAt, r.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upsert app %q: %w", r.Slug, err)
	}
	return nil
}

// DeleteApp removes an app and its snapshot index rows from state.db inside a single transaction.
func (s *Store) DeleteApp(ctx context.Context, slug string) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin delete app %q: %w", slug, err)
	}
	defer func() {
		_ = tx.Rollback()
	}()
	if _, err := tx.ExecContext(ctx, `DELETE FROM snapshots WHERE app_slug = ?`, slug); err != nil {
		return fmt.Errorf("delete snapshots for %q: %w", slug, err)
	}
	if _, err := tx.ExecContext(ctx, `DELETE FROM apps WHERE slug = ?`, slug); err != nil {
		return fmt.Errorf("delete app %q: %w", slug, err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit delete app %q: %w", slug, err)
	}
	return nil
}

// RecordAudit writes a redacted audit trail entry.
func (s *Store) RecordAudit(ctx context.Context, actor, action, appSlug, detail string) error {
	safeDetail := ipc.RedactString(detail)
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO audit_log (actor, action, app_slug, detail, created_at)
		VALUES (?, ?, ?, ?, ?)
	`, actor, action, appSlug, safeDetail, time.Now().UTC().Format(time.RFC3339))
	return err
}

// RecordSnapshot indexes a created snapshot in state.db.
func (s *Store) RecordSnapshot(ctx context.Context, id, appSlug, label string, auto bool, filePath, createdAt string) error {
	autoInt := 0
	if auto {
		autoInt = 1
	}
	_, err := s.db.ExecContext(ctx, `
		INSERT OR REPLACE INTO snapshots (id, app_slug, label, auto_created, file_path, created_at)
		VALUES (?, ?, ?, ?, ?, ?)
	`, id, appSlug, label, autoInt, filePath, createdAt)
	return err
}

// DeleteSnapshot removes a deleted snapshot's index row from state.db.
func (s *Store) DeleteSnapshot(ctx context.Context, appSlug, snapID string) error {
	_, err := s.db.ExecContext(ctx, `DELETE FROM snapshots WHERE id = ? AND app_slug = ?`, snapID, appSlug)
	return err
}

// AuditEntry mirrors one redacted row in the audit_log table.
type AuditEntry struct {
	ID        int64  `json:"id"`
	Actor     string `json:"actor"`
	Action    string `json:"action"`
	AppSlug   string `json:"app_slug"`
	Detail    string `json:"detail"`
	CreatedAt string `json:"created_at"`
}

// ListAudit returns the most recent redacted audit log entries (filtered by appSlug when non-empty)
// ordered oldest-to-newest for log tail display.
func (s *Store) ListAudit(ctx context.Context, appSlug string, limit int) ([]AuditEntry, error) {
	if limit <= 0 || limit > 300 {
		limit = 40
	}
	slug := strings.TrimSpace(appSlug)
	var (
		rows *sql.Rows
		err  error
	)
	if slug != "" {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, actor, action, app_slug, detail, created_at
			FROM audit_log
			WHERE app_slug = ?
			ORDER BY id DESC
			LIMIT ?
		`, slug, limit)
	} else {
		rows, err = s.db.QueryContext(ctx, `
			SELECT id, actor, action, app_slug, detail, created_at
			FROM audit_log
			ORDER BY id DESC
			LIMIT ?
		`, limit)
	}
	if err != nil {
		return nil, fmt.Errorf("list audit: %w", err)
	}
	defer rows.Close()

	entries := make([]AuditEntry, 0, limit)
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.Actor, &e.Action, &e.AppSlug, &e.Detail, &e.CreatedAt); err != nil {
			return nil, fmt.Errorf("scan audit: %w", err)
		}
		e.Detail = ipc.RedactString(e.Detail)
		entries = append(entries, e)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Reverse to chronological order (oldest -> newest).
	for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
		entries[i], entries[j] = entries[j], entries[i]
	}
	return entries, nil
}
