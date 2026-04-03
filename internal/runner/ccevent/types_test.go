package ccevent

import (
	"encoding/json"
	"testing"
)

func TestParseAssistantText(t *testing.T) {
	raw := `{"type":"assistant","subtype":"text","text":"Hello","streaming":true}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != TypeAssistant {
		t.Fatalf("expected type %q, got %q", TypeAssistant, ev.Type)
	}
	if ev.Text != "Hello" {
		t.Fatalf("expected text %q, got %q", "Hello", ev.Text)
	}
	if !ev.Streaming {
		t.Fatal("expected streaming=true")
	}
}

func TestParseToolUse(t *testing.T) {
	raw := `{"type":"tool_use","tool":"Bash","input":"{\"command\":\"ls\"}","status":"running"}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != TypeToolUse {
		t.Fatalf("expected type %q, got %q", TypeToolUse, ev.Type)
	}
	if ev.Tool != "Bash" {
		t.Fatalf("expected tool %q, got %q", "Bash", ev.Tool)
	}
}

func TestParseToolResult(t *testing.T) {
	raw := `{"type":"tool_result","tool":"Bash","output":"file.go","status":"done"}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != TypeToolResult {
		t.Fatalf("expected type %q, got %q", TypeToolResult, ev.Type)
	}
	if ev.Output != "file.go" {
		t.Fatalf("expected output %q, got %q", "file.go", ev.Output)
	}
}

func TestParsePermissionRequest(t *testing.T) {
	raw := `{"type":"permission_request","request_id":"req-1","tool":"Bash","command":"rm -rf /"}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != TypePermissionRequest {
		t.Fatalf("expected type %q, got %q", TypePermissionRequest, ev.Type)
	}
	if ev.RequestID != "req-1" {
		t.Fatalf("expected request_id %q, got %q", "req-1", ev.RequestID)
	}
}

func TestParseFileChanged(t *testing.T) {
	raw := `{"type":"file_changed","path":"/workspace/main.go","action":"created"}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != TypeFileChanged {
		t.Fatalf("expected type %q, got %q", TypeFileChanged, ev.Type)
	}
	if ev.Path != "/workspace/main.go" {
		t.Fatalf("expected path %q, got %q", "/workspace/main.go", ev.Path)
	}
	if ev.Action != "created" {
		t.Fatalf("expected action %q, got %q", "created", ev.Action)
	}
}

func TestParseUnknownType(t *testing.T) {
	raw := `{"type":"unknown_future_event","data":"something"}`
	var ev Event
	if err := json.Unmarshal([]byte(raw), &ev); err != nil {
		t.Fatal(err)
	}
	if ev.Type != "unknown_future_event" {
		t.Fatalf("expected type preserved, got %q", ev.Type)
	}
}
