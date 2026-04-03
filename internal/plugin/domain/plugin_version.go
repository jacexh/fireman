package domain

import (
	"time"

	"github.com/google/uuid"
)

// PluginVersion is an immutable content snapshot of a Plugin.
// VersionNumber is sequential per plugin, starting at 1.
type PluginVersion struct {
	ID            string
	PluginID      string
	VersionNumber int
	Content       string
	Version       int // optimistic lock token
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

// NewPluginVersion creates a new immutable version snapshot. Content must not be empty.
func NewPluginVersion(pluginID string, versionNumber int, content string) (*PluginVersion, error) {
	if content == "" {
		return nil, ErrEmptyContent
	}
	now := time.Now()
	return &PluginVersion{
		ID:            uuid.Must(uuid.NewV7()).String(),
		PluginID:      pluginID,
		VersionNumber: versionNumber,
		Content:       content,
		Version:       0,
		CreatedAt:     now,
		UpdatedAt:     now,
	}, nil
}
