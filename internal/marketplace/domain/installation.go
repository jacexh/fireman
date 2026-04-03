package domain

import (
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/google/uuid"
)

type ResourceType int8

const (
	ResourceTypePlugin ResourceType = 0
	ResourceTypeAgent  ResourceType = 1
)

// Installation is the aggregate root for marketplace resource installations.
// It tracks which version of a plugin or agent is installed by a user.
type Installation struct {
	ID           string
	UserID       string
	ResourceType ResourceType
	ResourceID   string // plugin_id or agent_id
	VersionID    string // plugin_version_id or agent_version_id
	Version      int    // optimistic lock token
	Events       mediator.EventCollection
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// NewInstallation creates a new installation reference.
// Returns ErrEmptyUserID, ErrEmptyResourceID, or ErrEmptyVersionID on invalid input.
func NewInstallation(userID string, resourceType ResourceType, resourceID, versionID string) (*Installation, error) {
	if userID == "" {
		return nil, ErrEmptyUserID
	}
	if resourceID == "" {
		return nil, ErrEmptyResourceID
	}
	if versionID == "" {
		return nil, ErrEmptyVersionID
	}

	now := time.Now()
	return &Installation{
		ID:           uuid.Must(uuid.NewV7()).String(),
		UserID:       userID,
		ResourceType: resourceType,
		ResourceID:   resourceID,
		VersionID:    versionID,
		Version:      0,
		Events:       mediator.NewEventCollection(),
		CreatedAt:    now,
		UpdatedAt:    now,
	}, nil
}

// Upgrade changes the installed version.
// Returns ErrEmptyVersionID if newVersionID is empty.
// Returns ErrSameVersion if newVersionID == current VersionID.
func (i *Installation) Upgrade(newVersionID string) error {
	if newVersionID == "" {
		return ErrEmptyVersionID
	}
	if newVersionID == i.VersionID {
		return ErrSameVersion
	}

	i.VersionID = newVersionID
	i.UpdatedAt = time.Now()
	return nil
}
