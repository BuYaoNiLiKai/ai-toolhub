package protocol

import (
	"encoding/json"
	"testing"
)

func TestNewRequest(t *testing.T) {
	msg, err := NewRequest(1, "tools/list", nil)
	if err != nil {
		t.Fatalf("NewRequest failed: %v", err)
	}

	if msg.JSONRPC != JSONRPCVersion {
		t.Errorf("expected jsonrpc %s, got %s", JSONRPCVersion, msg.JSONRPC)
	}
	if msg.ID == nil {
		t.Error("expected non-nil id")
	}
	if msg.Method != "tools/list" {
		t.Errorf("expected method tools/list, got %s", msg.Method)
	}
}

func TestNewRequestWithParams(t *testing.T) {
	params := map[string]string{"name": "test"}
	msg, err := NewRequest(1, "tools/call", params)
	if err != nil {
		t.Fatalf("NewRequest failed: %v", err)
	}

	var parsed map[string]string
	if err := json.Unmarshal(msg.Params, &parsed); err != nil {
		t.Fatalf("failed to unmarshal params: %v", err)
	}
	if parsed["name"] != "test" {
		t.Errorf("expected name=test, got %s", parsed["name"])
	}
}

func TestNewResponse(t *testing.T) {
	result := map[string]int{"count": 42}
	msg, err := NewResponse(1, result)
	if err != nil {
		t.Fatalf("NewResponse failed: %v", err)
	}

	if msg.ID == nil {
		t.Error("expected non-nil id")
	}

	var parsed map[string]int
	if err := json.Unmarshal(msg.Result, &parsed); err != nil {
		t.Fatalf("failed to unmarshal result: %v", err)
	}
	if parsed["count"] != 42 {
		t.Errorf("expected count=42, got %d", parsed["count"])
	}
}

func TestNewErrorResponse(t *testing.T) {
	msg := NewErrorResponse(1, -32600, "Invalid Request", nil)

	if msg.Error == nil {
		t.Fatal("expected error object")
	}
	if msg.Error.Code != -32600 {
		t.Errorf("expected code -32600, got %d", msg.Error.Code)
	}
}

func TestIsNotification(t *testing.T) {
	notif, _ := NewNotification("notifications/initialized", nil)
	if !notif.IsNotification() {
		t.Error("expected notification")
	}
	if notif.IsRequest() {
		t.Error("notification should not be request")
	}
}

func TestMarshalUnmarshal(t *testing.T) {
	original, _ := NewRequest(1, "ping", nil)
	data, err := original.Marshal()
	if err != nil {
		t.Fatalf("marshal failed: %v", err)
	}

	restored, err := UnmarshalMessage(data)
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if restored.Method != original.Method {
		t.Errorf("method mismatch: %s vs %s", restored.Method, original.Method)
	}
}
