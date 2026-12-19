package project

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"os"
	"path/filepath"
	"testing"

	"github.com/SleekEngine/sleeklocal-press2app/internal/ipc"
)

// craftTinyDecompressionBombPNG builds a ~100-byte valid PNG header declaring huge width x height
// without allocating any actual pixel buffer.
func craftTinyDecompressionBombPNG(w, h uint32) []byte {
	var buf bytes.Buffer
	buf.Write([]byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})

	var ihdr bytes.Buffer
	_ = binary.Write(&ihdr, binary.BigEndian, w)
	_ = binary.Write(&ihdr, binary.BigEndian, h)
	ihdr.Write([]byte{8, 2, 0, 0, 0}) // 8-bit RGB

	writeChunk := func(typ string, data []byte) {
		_ = binary.Write(&buf, binary.BigEndian, uint32(len(data)))
		buf.WriteString(typ)
		buf.Write(data)
		crc := crc32.NewIEEE()
		_, _ = crc.Write([]byte(typ))
		_, _ = crc.Write(data)
		_ = binary.Write(&buf, binary.BigEndian, crc.Sum32())
	}
	writeChunk("IHDR", ihdr.Bytes())
	writeChunk("IEND", nil)
	return buf.Bytes()
}

// Regression test for SetCustomIcon rejects decompression bombs via DecodeConfig before image.Decode.
func TestSetCustomIconRejectsHugeDimensions(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	if _, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "bomb-test",
		Name:       "Bomb Test",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	}); err != nil {
		t.Fatal(err)
	}

	bombPath := filepath.Join(tmp, "bomb-50000x50000.png")
	if err := os.WriteFile(bombPath, craftTinyDecompressionBombPNG(50000, 50000), 0o600); err != nil {
		t.Fatal(err)
	}

	if _, err := mgr.SetCustomIcon("bomb-test", bombPath); err == nil {
		t.Fatal("SetCustomIcon accepted a 50000x50000 decompression bomb PNG")
	}
}

// Regression test for ExportExpoProject refuses to overwrite non-empty foreign directories.
func TestExportRefusesNonEmptyForeignDir(t *testing.T) {
	tmp := t.TempDir()
	mgr := NewManager(filepath.Join(tmp, "apps"), filepath.Join(tmp, "exports"))
	if _, err := mgr.Create(ipc.AppCreateParams{
		Slug:       "safe-export",
		Name:       "Safe Export",
		StarterKit: "modern-shop",
		SourceMode: "sample",
	}); err != nil {
		t.Fatal(err)
	}

	foreignRepo := filepath.Join(tmp, "my-real-repo")
	if err := os.MkdirAll(foreignRepo, 0o755); err != nil {
		t.Fatal(err)
	}
	origPkg := `{"name":"my-real-repo"}`
	if err := os.WriteFile(filepath.Join(foreignRepo, "package.json"), []byte(origPkg), 0o644); err != nil {
		t.Fatal(err)
	}

	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      "safe-export",
		OutputDir: foreignRepo,
	}); err == nil {
		t.Fatal("ExportExpoProject overwrote a non-empty foreign user directory")
	}
	got, _ := os.ReadFile(filepath.Join(foreignRepo, "package.json"))
	if string(got) != origPkg {
		t.Fatal("foreign package.json was modified")
	}

	// Exporting into a fresh empty folder succeeds and writes.press2app-export.json, allowing re-exports!
	cleanDir := filepath.Join(tmp, "press2app-out")
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      "safe-export",
		OutputDir: cleanDir,
	}); err != nil {
		t.Fatalf("first export failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(cleanDir, ExportMarkerFile)); err != nil {
		t.Fatalf("expected %s marker after export: %v", ExportMarkerFile, err)
	}
	if _, err := mgr.ExportExpoProject(ipc.ExportExpoParams{
		Slug:      "safe-export",
		OutputDir: cleanDir,
	}); err != nil {
		t.Fatalf("re-export into marked Press2App dir should succeed, got %v", err)
	}
}
