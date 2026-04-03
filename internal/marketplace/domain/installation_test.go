package domain

import (
	"testing"
	"time"
)

func TestNewInstallation(t *testing.T) {
	userID := "user-123"
	resourceType := ResourceTypePlugin
	resourceID := "plugin-456"
	versionID := "v1.0.0"

	inst, err := NewInstallation(userID, resourceType, resourceID, versionID)

	if err != nil {
		t.Fatalf("NewInstallation failed: %v", err)
	}

	if inst.ID == "" {
		t.Error("ID should not be empty")
	}
	if inst.UserID != userID {
		t.Errorf("UserID: got %q, want %q", inst.UserID, userID)
	}
	if inst.ResourceType != resourceType {
		t.Errorf("ResourceType: got %d, want %d", inst.ResourceType, resourceType)
	}
	if inst.ResourceID != resourceID {
		t.Errorf("ResourceID: got %q, want %q", inst.ResourceID, resourceID)
	}
	if inst.VersionID != versionID {
		t.Errorf("VersionID: got %q, want %q", inst.VersionID, versionID)
	}
	if inst.Version != 0 {
		t.Errorf("Version: got %d, want 0", inst.Version)
	}
	if inst.CreatedAt.IsZero() {
		t.Error("CreatedAt should not be zero")
	}
	if inst.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should not be zero")
	}
	if inst.CreatedAt != inst.UpdatedAt {
		t.Errorf("CreatedAt and UpdatedAt should be equal on creation")
	}
}

func TestNewInstallation_EmptyUserID(t *testing.T) {
	_, err := NewInstallation("", ResourceTypePlugin, "plugin-456", "v1.0.0")

	if err != ErrEmptyUserID {
		t.Errorf("expected ErrEmptyUserID, got %v", err)
	}
}

func TestNewInstallation_EmptyResourceID(t *testing.T) {
	_, err := NewInstallation("user-123", ResourceTypePlugin, "", "v1.0.0")

	if err != ErrEmptyResourceID {
		t.Errorf("expected ErrEmptyResourceID, got %v", err)
	}
}

func TestNewInstallation_EmptyVersionID(t *testing.T) {
	_, err := NewInstallation("user-123", ResourceTypePlugin, "plugin-456", "")

	if err != ErrEmptyVersionID {
		t.Errorf("expected ErrEmptyVersionID, got %v", err)
	}
}

func TestInstallation_Upgrade(t *testing.T) {
	inst, _ := NewInstallation("user-123", ResourceTypePlugin, "plugin-456", "v1.0.0")
	originalCreatedAt := inst.CreatedAt
	originalVersionID := inst.VersionID

	// Small delay to ensure UpdatedAt is different
	time.Sleep(1 * time.Millisecond)

	newVersionID := "v2.0.0"
	err := inst.Upgrade(newVersionID)

	if err != nil {
		t.Fatalf("Upgrade failed: %v", err)
	}

	if inst.VersionID != newVersionID {
		t.Errorf("VersionID: got %q, want %q", inst.VersionID, newVersionID)
	}
	if inst.VersionID == originalVersionID {
		t.Error("VersionID should have changed")
	}
	if inst.CreatedAt != originalCreatedAt {
		t.Error("CreatedAt should not change on upgrade")
	}
	if inst.UpdatedAt.Before(originalCreatedAt) {
		t.Error("UpdatedAt should be >= CreatedAt after upgrade")
	}
}

func TestInstallation_Upgrade_EmptyVersionID(t *testing.T) {
	inst, _ := NewInstallation("user-123", ResourceTypePlugin, "plugin-456", "v1.0.0")
	originalVersionID := inst.VersionID

	err := inst.Upgrade("")

	if err != ErrEmptyVersionID {
		t.Errorf("expected ErrEmptyVersionID, got %v", err)
	}
	if inst.VersionID != originalVersionID {
		t.Error("VersionID should not change when upgrade fails")
	}
}

func TestInstallation_Upgrade_SameVersion(t *testing.T) {
	inst, _ := NewInstallation("user-123", ResourceTypePlugin, "plugin-456", "v1.0.0")
	originalVersionID := inst.VersionID

	err := inst.Upgrade(originalVersionID)

	if err != ErrSameVersion {
		t.Errorf("expected ErrSameVersion, got %v", err)
	}
	if inst.VersionID != originalVersionID {
		t.Error("VersionID should not change when upgrading to same version")
	}
}
