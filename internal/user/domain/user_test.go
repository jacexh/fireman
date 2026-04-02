package domain

import (
	"testing"
)

func TestNewUser_Success(t *testing.T) {
	user, err := NewUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("NewUser() error = %v", err)
	}
	if user.ID == "" {
		t.Error("expected non-empty ID")
	}
	if user.Username != "testuser" {
		t.Errorf("Username = %q, want %q", user.Username, "testuser")
	}
	if user.Email.String() != "test@example.com" {
		t.Errorf("Email = %q, want %q", user.Email, "test@example.com")
	}
	if user.Version != 0 {
		t.Errorf("Version = %d, want 0", user.Version)
	}
	if user.CreatedAt.IsZero() {
		t.Error("expected non-zero CreatedAt")
	}
}

func TestNewUser_InvalidEmail(t *testing.T) {
	_, err := NewUser("testuser", "invalid-email", "password123")
	if err != ErrInvalidEmail {
		t.Errorf("expected ErrInvalidEmail, got %v", err)
	}
}

func TestNewUser_WeakPassword(t *testing.T) {
	_, err := NewUser("testuser", "test@example.com", "short")
	if err != ErrWeakPassword {
		t.Errorf("expected ErrWeakPassword, got %v", err)
	}
}

func TestNewUser_EmptyUsername(t *testing.T) {
	_, err := NewUser("", "test@example.com", "password123")
	if err != ErrEmptyUsername {
		t.Errorf("expected ErrEmptyUsername, got %v", err)
	}
}

func TestUser_VerifyPassword(t *testing.T) {
	user, err := NewUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("NewUser() error = %v", err)
	}
	if !user.PasswordHash.Verify("password123") {
		t.Error("VerifyPassword should return true for correct password")
	}
	if user.PasswordHash.Verify("wrongpassword") {
		t.Error("VerifyPassword should return false for wrong password")
	}
}

func TestNewUser_HasEventCollection(t *testing.T) {
	user, err := NewUser("testuser", "test@example.com", "password123")
	if err != nil {
		t.Fatalf("NewUser() error = %v", err)
	}
	if user.Events == nil {
		t.Error("expected non-nil Events collection")
	}
}
