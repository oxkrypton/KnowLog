package session

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCreateSessionFilesAndCurrentLink(t *testing.T) {
	baseDir := filepath.Join(t.TempDir(), ".knowlog")
	startedAt := time.Date(2026, 4, 27, 14, 0, 0, 123, time.UTC)

	s, err := Create(baseDir, startedAt, "/tmp/source.jsonl")
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	defer s.Close()

	for _, name := range []string{"raw.log", "plain.log", "session.txt"} {
		if _, err := os.Stat(filepath.Join(s.Dir, name)); err != nil {
			t.Fatalf("expected %s: %v", name, err)
		}
	}

	target, err := os.Readlink(filepath.Join(baseDir, "current"))
	if err != nil {
		t.Fatalf("Readlink() error = %v", err)
	}
	if target != s.Dir {
		t.Fatalf("current target = %q, want %q", target, s.Dir)
	}
}
