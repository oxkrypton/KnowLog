package tail

import (
	"os"
	"path/filepath"
	"testing"

	"knowlog/internal/agent"
)

func TestReplayCopiesRawAndEvents(t *testing.T) {
	path := filepath.Join(t.TempDir(), "session.jsonl")
	content := "" +
		`{"timestamp":"2026-04-27T14:00:00Z","type":"event_msg","payload":{"type":"user_message","message":"hello"}}` + "\n" +
		`{"timestamp":"2026-04-27T14:00:01Z","type":"event_msg","payload":{"type":"token_count"}}` + "\n"
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}

	var raws [][]byte
	var events []agent.Event
	offset, err := Replay(path, &agent.CodexReader{}, func(raw []byte, event *agent.Event) error {
		raws = append(raws, raw)
		if event != nil {
			events = append(events, *event)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Replay() error = %v", err)
	}
	if offset == 0 {
		t.Fatal("Replay() offset = 0")
	}
	if len(raws) != 2 {
		t.Fatalf("raw count = %d, want 2", len(raws))
	}
	if len(events) != 1 {
		t.Fatalf("event count = %d, want 1", len(events))
	}
	if events[0].Content != "hello" {
		t.Fatalf("event content = %q, want hello", events[0].Content)
	}
}
