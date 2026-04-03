package application

import "github.com/jacexh/fireman/internal/plugin/domain"

type PluginDTO struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Type        domain.PluginType
	Visibility  domain.Visibility
	PublishedAt int64
	CreatedAt   int64
	UpdatedAt   int64
}

type PluginListItemDTO struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Type        domain.PluginType
	Visibility  domain.Visibility
	PublishedAt int64
	CreatedAt   int64
	UpdatedAt   int64
}

type PluginVersionDTO struct {
	ID            string
	PluginID      string
	VersionNumber int
	Content       string
	CreatedAt     int64
}
