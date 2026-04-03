package domain

import (
	"time"

	"github.com/google/uuid"
)

type AgentVersion struct {
	ID               string
	AgentID          string
	VersionNumber    int
	SystemPrompt     string
	PluginVersionIDs []string
	Version          int
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func NewAgentVersion(agentID string, versionNumber int, systemPrompt string, pluginVersionIDs []string) (*AgentVersion, error) {
	if systemPrompt == "" {
		return nil, ErrEmptySystemPrompt
	}
	now := time.Now()
	return &AgentVersion{
		ID:               uuid.Must(uuid.NewV7()).String(),
		AgentID:          agentID,
		VersionNumber:    versionNumber,
		SystemPrompt:     systemPrompt,
		PluginVersionIDs: pluginVersionIDs,
		Version:          0,
		CreatedAt:        now,
		UpdatedAt:        now,
	}, nil
}
