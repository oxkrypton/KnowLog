package agent

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLatestSessionFile(t *testing.T) {
	root := t.TempDir()
	oldPath := filepath.Join(root, "2026", "04", "26", "old.jsonl")
	newPath := filepath.Join(root, "2026", "04", "27", "new.jsonl")
	ignoredPath := filepath.Join(root, "2026", "04", "27", "ignored.txt")

	writeTestFile(t, oldPath)
	writeTestFile(t, newPath)
	writeTestFile(t, ignoredPath)

	oldTime := time.Date(2026, 4, 26, 10, 0, 0, 0, time.UTC)
	newTime := time.Date(2026, 4, 27, 10, 0, 0, 0, time.UTC)
	if err := os.Chtimes(oldPath, oldTime, oldTime); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(newPath, newTime, newTime); err != nil {
		t.Fatal(err)
	}

	latest, err := LatestSessionFile(root, &CodexReader{})
	if err != nil {
		t.Fatalf("LatestSessionFile() error = %v", err)
	}
	if latest.Path != newPath {
		t.Fatalf("latest.Path = %q, want %q", latest.Path, newPath)
	}
}

func TestLatestSessionFileNoFiles(t *testing.T) {
	_, err := LatestSessionFile(t.TempDir(), &CodexReader{})
	if err != ErrNoSessionFiles {
		t.Fatalf("LatestSessionFile() error = %v, want %v", err, ErrNoSessionFiles)
	}
}

func writeTestFile(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("{}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
}
