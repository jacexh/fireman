package domain

import (
	"time"

	"github.com/google/uuid"

	"github.com/jacexh/fireman/internal/pkg/database"
)

type PluginVersion struct {
	ID            string
	PluginID      string
	VersionNumber int
	Content       string
	Version       int
	CreatedAt     database.Timestamp
	UpdatedAt     database.Timestamp
}

func NewPluginVersion(pluginID string, versionNumber int, content string) (*PluginVersion, error) {
	if content == "" {
		return nil, ErrEmptyContent
	}
	now := database.NewTimestamp(time.Now())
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
