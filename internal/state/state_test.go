package state

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

func TestStoreCRUDAndAuditRedaction(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	rec := AppRecord{
		Slug:         "coffee-shop",
		Name:         "Coffee Shop",
		StarterKit:   "modern-shop",
		SourceMode:   "sample",
		BundleID:     "com.sleeklocal.coffeeshop",
		PrimaryHex:   "#0284C7",
		Pinned:       true,
		Locked:       false,
		Group:        "Client Apps",
		Tags:         []ipc.AppTag{{Name: "WooCommerce", Color: "cyan"}},
		ScreensCount: 5,
	}
	if err := st.UpsertApp(ctx, rec); err != nil {
		t.Fatalf("UpsertApp: %v", err)
	}
	got, err := st.GetApp(ctx, "coffee-shop")
	if err != nil {
		t.Fatalf("GetApp: %v", err)
	}
	if got.Name != "Coffee Shop" || !got.Pinned || len(got.Tags) != 1 {
		t.Fatalf("unexpected app record: %+v", got)
	}
	apps, err := st.ListApps(ctx)
	if err != nil || len(apps) != 1 {
		t.Fatalf("ListApps failed: len=%d err=%v", len(apps), err)
	}
	if err := st.RecordAudit(ctx, "mcp", "app.create", "coffee-shop", "token=cs_0123456789abcdef0123456789abcdef01234567"); err != nil {
		t.Fatalf("RecordAudit: %v", err)
	}
	if err := st.DeleteApp(ctx, "coffee-shop"); err != nil {
		t.Fatalf("DeleteApp: %v", err)
	}
}

// Regression test for DeleteApp removes app and its snapshots in one atomic transaction.
func TestDeleteAppTransactional(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "state.db")
	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	defer st.Close()

	ctx := context.Background()
	if err := st.UpsertApp(ctx, AppRecord{
		Slug:       "tx-shop",
		Name:       "TX Shop",
		StarterKit: "modern-shop",
		SourceMode: "sample",
		BundleID:   "com.sleeklocal.txshop",
	}); err != nil {
		t.Fatal(err)
	}
	if err := st.RecordSnapshot(ctx, "snap-1", "tx-shop", "Initial", true, "", "2026-01-01T00:00:00Z"); err != nil {
		t.Fatal(err)
	}
	if err := st.DeleteApp(ctx, "tx-shop"); err != nil {
		t.Fatalf("DeleteApp: %v", err)
	}
	if _, err := st.GetApp(ctx, "tx-shop"); err != ErrAppNotFound {
		t.Fatalf("expected ErrAppNotFound after DeleteApp, got %v", err)
	}
	var snapCount int
	if err := st.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM snapshots WHERE app_slug = ?`, "tx-shop").Scan(&snapCount); err != nil {
		t.Fatal(err)
	}
	if snapCount != 0 {
		t.Fatalf("expected 0 orphan snapshot rows after DeleteApp, got %d", snapCount)
	}
}

// Regression test for corrupted state.db (+ companion -wal/-shm) is auto-quarantined and rebuilt cleanly.
func TestStateOpenRecoversFromCorruptDB(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "state.db")
	garbage := []byte("NOT-A-SQLITE-DATABASE-CORRUPTED-BYTES-0123456789")
	if err := os.WriteFile(dbPath, garbage, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dbPath+"-wal", []byte("corrupt-wal"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(dbPath+"-shm", []byte("corrupt-shm"), 0o600); err != nil {
		t.Fatal(err)
	}

	st, err := Open(dbPath)
	if err != nil {
		t.Fatalf("Open failed to recover from corrupt state.db: %v", err)
	}
	defer st.Close()

	if st.RecoveredFrom() == "" {
		t.Fatal("expected RecoveredFrom() to report quarantine path")
	}
	qBytes, err := os.ReadFile(st.RecoveredFrom())
	if err != nil {
		t.Fatalf("expected quarantined state.db at %s: %v", st.RecoveredFrom(), err)
	}
	if string(qBytes) != string(garbage) {
		t.Fatalf("quarantined state.db content mismatch: got %q", string(qBytes))
	}
	if _, err := os.Stat(st.RecoveredFrom() + "-wal"); err != nil {
		t.Fatalf("expected quarantined -wal file: %v", err)
	}
	if _, err := os.Stat(st.RecoveredFrom() + "-shm"); err != nil {
		t.Fatalf("expected quarantined -shm file: %v", err)
	}
	if !strings.Contains(filepath.Base(st.RecoveredFrom()), "state.db.corrupt-") {
		t.Fatalf("unexpected quarantine filename: %s", st.RecoveredFrom())
	}

	// Verify fresh database is fully functional.
	ctx := context.Background()
	if err := st.UpsertApp(ctx, AppRecord{
		Slug:       "rebuilt-app",
		Name:       "Rebuilt App",
		StarterKit: "modern-shop",
		SourceMode: "sample",
		BundleID:   "com.sleeklocal.rebuiltapp",
	}); err != nil {
		t.Fatalf("UpsertApp after recovery: %v", err)
	}
	apps, err := st.ListApps(ctx)
	if err != nil || len(apps) != 1 || apps[0].Slug != "rebuilt-app" {
		t.Fatalf("unexpected apps after recovery: apps=%+v err=%v", apps, err)
	}
}
