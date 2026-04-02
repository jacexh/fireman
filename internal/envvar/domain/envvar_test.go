package domain

import "testing"

func TestNewEnvVariable_Success(t *testing.T) {
	ev, err := NewEnvVariable("user-123", "API_KEY", "secret-value", ScopeGlobal)
	if err != nil {
		t.Fatalf("NewEnvVariable() error = %v", err)
	}
	if ev.ID == "" {
		t.Error("expected non-empty ID")
	}
	if ev.UserID != "user-123" {
		t.Errorf("UserID = %q, want %q", ev.UserID, "user-123")
	}
	if ev.Key != "API_KEY" {
		t.Errorf("Key = %q, want %q", ev.Key, "API_KEY")
	}
	if ev.Value != "secret-value" {
		t.Errorf("Value = %q, want %q", ev.Value, "secret-value")
	}
	if ev.Scope != ScopeGlobal {
		t.Errorf("Scope = %v, want %v", ev.Scope, ScopeGlobal)
	}
	if ev.Version != 0 {
		t.Errorf("Version = %d, want 0", ev.Version)
	}
}

func TestNewEnvVariable_EmptyKey(t *testing.T) {
	_, err := NewEnvVariable("user-123", "", "value", ScopeGlobal)
	if err != ErrEmptyKey {
		t.Errorf("expected ErrEmptyKey, got %v", err)
	}
}

func TestNewEnvVariable_EmptyValue(t *testing.T) {
	_, err := NewEnvVariable("user-123", "KEY", "", ScopeGlobal)
	if err != ErrEmptyValue {
		t.Errorf("expected ErrEmptyValue, got %v", err)
	}
}

func TestEnvVariable_UpdateValue(t *testing.T) {
	ev, _ := NewEnvVariable("user-123", "KEY", "old-value", ScopeGlobal)
	err := ev.UpdateValue("new-value")
	if err != nil {
		t.Fatalf("UpdateValue() error = %v", err)
	}
	if ev.Value != "new-value" {
		t.Errorf("Value = %q, want %q", ev.Value, "new-value")
	}
}

func TestEnvVariable_UpdateValue_Empty(t *testing.T) {
	ev, _ := NewEnvVariable("user-123", "KEY", "value", ScopeGlobal)
	err := ev.UpdateValue("")
	if err != ErrEmptyValue {
		t.Errorf("expected ErrEmptyValue, got %v", err)
	}
}
