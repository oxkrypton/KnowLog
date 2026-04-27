package agent

import (
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

type CodexReader struct{}

func (r *CodexReader) Extensions() []string {
	return []string{".jsonl"}
}

func (r *CodexReader) ParseLine(line []byte) (*Event, error) {
	line = []byte(strings.TrimSpace(string(line)))
	if len(line) == 0 {
		return nil, nil
	}

	var raw struct {
		Timestamp string          `json:"timestamp"`
		Type      string          `json:"type"`
		Payload   json.RawMessage `json:"payload"`
	}
	if err := json.Unmarshal(line, &raw); err != nil {
		return nil, err
	}
	if len(raw.Payload) == 0 {
		return nil, nil
	}

	timestamp, _ := time.Parse(time.RFC3339Nano, raw.Timestamp)

	switch raw.Type {
	case "event_msg":
		return parseCodexEventMessage(timestamp, raw.Payload)
	case "response_item":
		return parseCodexResponseItem(timestamp, raw.Payload)
	default:
		return nil, nil
	}
}

func parseCodexEventMessage(timestamp time.Time, payload json.RawMessage) (*Event, error) {
	var item struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	}
	if err := json.Unmarshal(payload, &item); err != nil {
		return nil, err
	}

	switch item.Type {
	case "user_message":
		return textEvent(timestamp, "user_message", item.Message, nil), nil
	case "agent_message":
		return textEvent(timestamp, "assistant_text", item.Message, nil), nil
	default:
		return nil, nil
	}
}

func parseCodexResponseItem(timestamp time.Time, payload json.RawMessage) (*Event, error) {
	var item struct {
		Type      string          `json:"type"`
		Role      string          `json:"role"`
		Content   json.RawMessage `json:"content"`
		Name      string          `json:"name"`
		Arguments string          `json:"arguments"`
		CallID    string          `json:"call_id"`
		Output    string          `json:"output"`
	}
	if err := json.Unmarshal(payload, &item); err != nil {
		return nil, err
	}

	switch item.Type {
	case "message":
		return nil, nil
	case "function_call":
		metadata := map[string]string{
			"tool":    item.Name,
			"call_id": item.CallID,
		}
		content := item.Name
		if item.Arguments != "" {
			content = fmt.Sprintf("%s(%s)", item.Name, item.Arguments)
		}
		return textEvent(timestamp, "tool_call", content, metadata), nil
	case "function_call_output":
		metadata := map[string]string{"call_id": item.CallID}
		return textEvent(timestamp, "tool_result", item.Output, metadata), nil
	case "output_text":
		return textEvent(timestamp, "assistant_text", item.Output, nil), nil
	default:
		return nil, nil
	}
}

func textEvent(timestamp time.Time, eventType string, content string, metadata map[string]string) *Event {
	content = strings.TrimSpace(content)
	if content == "" {
		return nil
	}
	return &Event{
		Timestamp: timestamp,
		Type:      eventType,
		Content:   content,
		Metadata:  metadata,
	}
}
