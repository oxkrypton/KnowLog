package agent

import "testing"

func TestCodexReaderParseLine(t *testing.T) {
	reader := &CodexReader{}

	tests := []struct {
		name      string
		line      string
		wantType  string
		wantText  string
		wantEvent bool
	}{
		{
			name:      "event user message",
			line:      `{"timestamp":"2026-04-27T14:00:00Z","type":"event_msg","payload":{"type":"user_message","message":"hello"}}`,
			wantType:  "user_message",
			wantText:  "hello",
			wantEvent: true,
		},
		{
			name:      "agent message",
			line:      `{"timestamp":"2026-04-27T14:00:00Z","type":"event_msg","payload":{"type":"agent_message","message":"done"}}`,
			wantType:  "assistant_text",
			wantText:  "done",
			wantEvent: true,
		},
		{
			name:      "response message skipped to avoid duplicates",
			line:      `{"timestamp":"2026-04-27T14:00:00Z","type":"response_item","payload":{"type":"message","role":"assistant","content":[{"type":"output_text","text":"done"}]}}`,
			wantEvent: false,
		},
		{
			name:      "tool call",
			line:      `{"timestamp":"2026-04-27T14:00:00Z","type":"response_item","payload":{"type":"function_call","name":"exec_command","arguments":"{\"cmd\":\"go test ./...\"}","call_id":"call_1"}}`,
			wantType:  "tool_call",
			wantText:  `exec_command({"cmd":"go test ./..."})`,
			wantEvent: true,
		},
		{
			name:      "tool result",
			line:      `{"timestamp":"2026-04-27T14:00:00Z","type":"response_item","payload":{"type":"function_call_output","call_id":"call_1","output":"ok"}}`,
			wantType:  "tool_result",
			wantText:  "ok",
			wantEvent: true,
		},
		{
			name:      "reasoning skipped",
			line:      `{"timestamp":"2026-04-27T14:00:00Z","type":"response_item","payload":{"type":"reasoning","encrypted_content":"abc"}}`,
			wantEvent: false,
		},
		{
			name:      "token count skipped",
			line:      `{"timestamp":"2026-04-27T14:00:00Z","type":"event_msg","payload":{"type":"token_count"}}`,
			wantEvent: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			event, err := reader.ParseLine([]byte(tt.line))
			if err != nil {
				t.Fatalf("ParseLine() error = %v", err)
			}
			if !tt.wantEvent {
				if event != nil {
					t.Fatalf("ParseLine() event = %#v, want nil", event)
				}
				return
			}
			if event == nil {
				t.Fatal("ParseLine() event = nil")
			}
			if event.Type != tt.wantType {
				t.Fatalf("event.Type = %q, want %q", event.Type, tt.wantType)
			}
			if event.Content != tt.wantText {
				t.Fatalf("event.Content = %q, want %q", event.Content, tt.wantText)
			}
		})
	}
}
