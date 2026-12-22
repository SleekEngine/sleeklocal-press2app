// Package state owns the local SQLite registry (state.db) for SleekLocal Press2App.
// CRITICAL INVARIANT: This package MUST ONLY be imported by cmd/slpress2appd —
// NEVER by cmd/slpress2app or cmd/slpress2app-desktop.
package state

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const CurrentSchemaVersion = 1

var errCorruptStateDB = errors.New("corrupt sqlite state.db")

// Store wraps the pure-Go SQLite state database owned exclusively by slpress2appd.
type Store struct {
	db            *sql.DB
	path          string
	recoveredFrom string
}

// RecoveredFrom returns the quarantine path if Open had to quarantine and rebuild a corrupted state.db.
func (s *Store) RecoveredFrom() string {
	if s == nil {
		return ""
	}
	return s.recoveredFrom
}

const sqliteHeaderMagic = "SQLite format 3\x00"

func hasInvalidSQLiteHeader(dbPath string) bool {
	fi, err := os.Stat(dbPath)
	if err != nil || fi.IsDir() || fi.Size() == 0 {
		return false
	}
	f, err := os.Open(dbPath)
	if err != nil {
		return false
	}
	defer f.Close()
	var hdr [16]byte
	n, err := f.Read(hdr[:])
	if err != nil || n < len(sqliteHeaderMagic) {
		return true
	}
	return string(hdr[:]) != sqliteHeaderMagic
}

// Open initializes or opens <SLPRESS2APP_HOME>\state.db in WAL mode.
// If an existing state.db is corrupted (SQLITE_NOTADB / SQLITE_CORRUPT / failed quick_check),
// it automatically quarantines state.db (+ companion -wal/-shm) and opens a fresh rebuildable database.
func Open(dbPath string) (*Store, error) {
	if hasInvalidSQLiteHeader(dbPath) {
		quarantinePath := quarantineSQLiteFiles(dbPath)
		fmt.Fprintf(os.Stderr, "Warning: detected corrupted state.db (file is not a database); quarantined to %s and rebuilding fresh index.\n", quarantinePath)
		fresh, retryErr := openOnce(dbPath)
		if retryErr != nil {
			return nil, fmt.Errorf("rebuild state.db after quarantine (%s): %w", quarantinePath, retryErr)
		}
		fresh.recoveredFrom = quarantinePath
		return fresh, nil
	}

	s, err := openOnce(dbPath)
	if err == nil {
		return s, nil
	}
	if !isCorruptSQLiteError(err) {
		return nil, err
	}
	if _, statErr := os.Stat(dbPath); statErr != nil {
		return nil, err
	}

	quarantinePath := quarantineSQLiteFiles(dbPath)
	fmt.Fprintf(os.Stderr, "Warning: detected corrupted state.db (%v); quarantined to %s and rebuilding fresh index.\n", err, quarantinePath)

	fresh, retryErr := openOnce(dbPath)
	if retryErr != nil {
		return nil, fmt.Errorf("rebuild state.db after quarantine (%s): %w", quarantinePath, retryErr)
	}
	fresh.recoveredFrom = quarantinePath
	return fresh, nil
}

func openOnce(dbPath string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0o700); err != nil {
		return nil, fmt.Errorf("create state.db directory: %w", err)
	}
	escapedPath := filepath.ToSlash(dbPath)
	escapedPath = strings.ReplaceAll(escapedPath, "%", "%25")
	escapedPath = strings.ReplaceAll(escapedPath, "#", "%23")
	escapedPath = strings.ReplaceAll(escapedPath, "?", "%3F")
	dsn := fmt.Sprintf("file:%s?_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(ON)", escapedPath)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite state.db: %w", err)
	}
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite state.db: %w", err)
	}

	var qc string
	if err := db.QueryRowContext(context.Background(), `PRAGMA quick_check(1)`).Scan(&qc); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("quick_check sqlite state.db: %w", err)
	}
	if !strings.EqualFold(strings.TrimSpace(qc), "ok") {
		_ = db.Close()
		return nil, fmt.Errorf("%w: quick_check returned %q", errCorruptStateDB, qc)
	}

	s := &Store{db: db, path: dbPath}
	if err := s.migrate(context.Background()); err != nil {
		_ = db.Close()
		return nil, err
	}
	return s, nil
}

func isCorruptSQLiteError(err error) bool {
	if err == nil {
		return false
	}
	if errors.Is(err, errCorruptStateDB) {
		return true
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "file is not a database") ||
		strings.Contains(msg, "database disk image is malformed") ||
		strings.Contains(msg, "sqlite_notadb") ||
		strings.Contains(msg, "sqlite_corrupt") ||
		strings.Contains(msg, "malformed")
}

func quarantineSQLiteFiles(dbPath string) string {
	ts := time.Now().UTC().Format("20060102-150405")
	qBase := fmt.Sprintf("%s.corrupt-%s", dbPath, ts)
	if _, err := os.Stat(qBase); err == nil {
		qBase = fmt.Sprintf("%s.corrupt-%s-%d", dbPath, ts, time.Now().UnixNano()%100000)
	}
	renameWithRetry(dbPath, qBase)
	for _, suffix := range []string{"-wal", "-shm"} {
		src := dbPath + suffix
		if _, err := os.Stat(src); err == nil {
			renameWithRetry(src, qBase+suffix)
		}
	}
	return qBase
}

func renameWithRetry(src, dst string) {
	for attempt := 0; attempt < 12; attempt++ {
		err := os.Rename(src, dst)
		if err == nil || errors.Is(err, os.ErrNotExist) {
			return
		}
		time.Sleep(time.Duration(10*(attempt+1)) * time.Millisecond)
	}
}

func (s *Store) migrate(ctx context.Context) error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS meta (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS apps (
			slug TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			starter_kit TEXT NOT NULL DEFAULT 'modern-shop',
			source_mode TEXT NOT NULL DEFAULT 'sample',
			wp_url TEXT NOT NULL DEFAULT '',
			bundle_id TEXT NOT NULL DEFAULT '',
			primary_hex TEXT NOT NULL DEFAULT '#0284C7',
			pinned INTEGER NOT NULL DEFAULT 0,
			locked INTEGER NOT NULL DEFAULT 0,
			app_group TEXT NOT NULL DEFAULT '',
			tags_json TEXT NOT NULL DEFAULT '[]',
			screens_count INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL,
			updated_at TEXT NOT NULL
		);`,
		`CREATE TABLE IF NOT EXISTS snapshots (
			id TEXT PRIMARY KEY,
			app_slug TEXT NOT NULL,
			label TEXT NOT NULL,
			auto_created INTEGER NOT NULL DEFAULT 0,
			file_path TEXT NOT NULL,
			created_at TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_snapshots_app ON snapshots(app_slug, created_at DESC);`,
		`CREATE TABLE IF NOT EXISTS audit_log (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			actor TEXT NOT NULL,
			action TEXT NOT NULL,
			app_slug TEXT NOT NULL DEFAULT '',
			detail TEXT NOT NULL DEFAULT '',
			created_at TEXT NOT NULL
		);`,
		`CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_log(created_at DESC);`,
	}

	for _, stmt := range stmts {
		if _, err := s.db.ExecContext(ctx, stmt); err != nil {
			return fmt.Errorf("migrate state.db: %w", err)
		}
	}

	_, err := s.db.ExecContext(ctx, `INSERT OR REPLACE INTO meta(key, value) VALUES ('schema_version', ?)`, fmt.Sprintf("%d", CurrentSchemaVersion))
	if err != nil {
		return fmt.Errorf("record schema_version: %w", err)
	}
	return nil
}

// Ping checks SQLite availability.
func (s *Store) Ping(ctx context.Context) error {
	return s.db.PingContext(ctx)
}

// Close closes the SQLite connection cleanly.
func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}
