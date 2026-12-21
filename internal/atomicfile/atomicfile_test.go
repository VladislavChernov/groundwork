package atomicfile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWriteFileWritesAndReplacesTarget(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "result.json")

	if err := WriteFile(path, []byte("first\n"), 0o644); err != nil {
		t.Fatalf("WriteFile first: %v", err)
	}
	if err := WriteFile(path, []byte("second\n"), 0o644); err != nil {
		t.Fatalf("WriteFile second: %v", err)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read target: %v", err)
	}
	if string(data) != "second\n" {
		t.Fatalf("target=%q, want second", data)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "result.json" {
		t.Fatalf("unexpected leftovers after atomic write: %v", entries)
	}
}

func TestWriteFileRequiresPath(t *testing.T) {
	if err := WriteFile("", []byte("data"), 0o644); err == nil {
		t.Fatal("expected empty path error")
	}
}

func TestWriteFileReportsMissingDirectory(t *testing.T) {
	dir := t.TempDir()
	err := WriteFile(filepath.Join(dir, "missing", "result.json"), []byte("data"), 0o644)
	if err == nil {
		t.Fatal("expected error for missing target directory")
	}
	if !strings.Contains(err.Error(), "create temp file") {
		t.Fatalf("error=%v, want wrapped temp-file creation error", err)
	}
}
