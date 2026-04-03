package domain_test

import (
	"testing"

	"github.com/jacexh/fireman/internal/marketplace/domain"
)

func TestNewInstallation(t *testing.T) {
	userID := "user-123"
	resourceType := domain.ResourceTypePlugin
	resourceID := "plugin-456"
	versionID := "v1.0.0"

	inst, err := domain.NewInstallation(userID, resourceType, resourceID, versionID)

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
	_, err := domain.NewInstallation("", domain.ResourceTypePlugin, "plugin-456", "v1.0.0")

	if err != domain.ErrEmptyUserID {
		t.Errorf("expected ErrEmptyUserID, got %v", err)
	}
}

func TestNewInstallation_EmptyResourceID(t *testing.T) {
	_, err := domain.NewInstallation("user-123", domain.ResourceTypePlugin, "", "v1.0.0")

	if err != domain.ErrEmptyResourceID {
		t.Errorf("expected ErrEmptyResourceID, got %v", err)
	}
}

func TestNewInstallation_EmptyVersionID(t *testing.T) {
	_, err := domain.NewInstallation("user-123", domain.ResourceTypePlugin, "plugin-456", "")

	if err != domain.ErrEmptyVersionID {
		t.Errorf("expected ErrEmptyVersionID, got %v", err)
	}
}

func TestInstallation_Upgrade(t *testing.T) {
	inst, _ := domain.NewInstallation("user-123", domain.ResourceTypePlugin, "plugin-456", "v1.0.0")
	originalCreatedAt := inst.CreatedAt

	newVersionID := "version-2"
	err := inst.Upgrade(newVersionID)

	if err != nil {
		t.Fatalf("Upgrade failed: %v", err)
	}

	if inst.VersionID != "version-2" {
		t.Errorf("VersionID: got %q, want %q", inst.VersionID, "version-2")
	}
	if inst.UpdatedAt.IsZero() {
		t.Error("UpdatedAt should not be zero")
	}
	if inst.CreatedAt != originalCreatedAt {
		t.Error("CreatedAt should not change on upgrade")
	}
}

func TestInstallation_Upgrade_EmptyVersionID(t *testing.T) {
	inst, _ := domain.NewInstallation("user-123", domain.ResourceTypePlugin, "plugin-456", "v1.0.0")
	originalVersionID := inst.VersionID

	err := inst.Upgrade("")

	if err != domain.ErrEmptyVersionID {
		t.Errorf("expected ErrEmptyVersionID, got %v", err)
	}
	if inst.VersionID != originalVersionID {
		t.Error("VersionID should not change when upgrade fails")
	}
}

func TestInstallation_Upgrade_SameVersion(t *testing.T) {
	inst, _ := domain.NewInstallation("user-123", domain.ResourceTypePlugin, "plugin-456", "v1.0.0")
	originalVersionID := inst.VersionID

	err := inst.Upgrade(originalVersionID)

	if err != domain.ErrSameVersion {
		t.Errorf("expected ErrSameVersion, got %v", err)
	}
	if inst.VersionID != originalVersionID {
		t.Error("VersionID should not change when upgrading to same version")
	}
}
