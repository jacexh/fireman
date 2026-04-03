package application

import "github.com/jacexh/fireman/internal/agent/domain"

type CommandCreateAgent struct {
	UserID      string
	Name        string
	Description string
	Icon        string
}

type CommandUpdateAgent struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Icon        string
}

type CommandDeleteAgent struct {
	ID     string
	UserID string
}

type CommandCreateAgentVersion struct {
	AgentID          string
	UserID           string
	SystemPrompt     string
	PluginVersionIDs []string
}

type CommandUpdateVisibility struct {
	ID         string
	UserID     string
	Visibility domain.Visibility
}
