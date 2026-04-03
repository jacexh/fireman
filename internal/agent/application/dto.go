package application

import "github.com/jacexh/fireman/internal/agent/domain"

type AgentDTO struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Icon        string
	Visibility  domain.Visibility
	PublishedAt int64
	CreatedAt   int64
	UpdatedAt   int64
}

type AgentListItemDTO struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Icon        string
	Visibility  domain.Visibility
	PublishedAt int64
	CreatedAt   int64
	UpdatedAt   int64
}

type AgentVersionDTO struct {
	ID               string
	AgentID          string
	VersionNumber    int
	SystemPrompt     string
	PluginVersionIDs []string
	CreatedAt        int64
}
