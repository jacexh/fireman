package application

import "github.com/jacexh/fireman/internal/plugin/domain"

type CommandCreatePlugin struct {
	UserID      string
	Name        string
	Description string
	Type        domain.PluginType
}

type CommandUpdatePlugin struct {
	ID          string
	UserID      string
	Name        string
	Description string
}

type CommandDeletePlugin struct {
	ID     string
	UserID string
}

type CommandCreatePluginVersion struct {
	PluginID string
	UserID   string
	Content  string
}

type CommandUpdateVisibility struct {
	ID         string
	UserID     string
	Visibility domain.Visibility
}
