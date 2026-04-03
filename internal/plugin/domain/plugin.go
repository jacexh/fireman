package domain

import (
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/google/uuid"

	"github.com/jacexh/fireman/internal/pkg/database"
)

type Plugin struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Type        PluginType
	Visibility  Visibility
	PublishedAt database.Timestamp
	Events      mediator.EventCollection
	Version     int
	CreatedAt   database.Timestamp
	UpdatedAt   database.Timestamp
}

func NewPlugin(userID, name, description string, typ PluginType) (*Plugin, error) {
	if name == "" {
		return nil, ErrEmptyName
	}
	now := database.NewTimestamp(time.Now())
	return &Plugin{
		ID:          uuid.Must(uuid.NewV7()).String(),
		UserID:      userID,
		Name:        name,
		Description: description,
		Type:        typ,
		Visibility:  VisibilityPrivate,
		Events:      mediator.NewEventCollection(),
		Version:     0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (p *Plugin) UpdateInfo(name, description string) error {
	if name == "" {
		return ErrEmptyName
	}
	p.Name = name
	p.Description = description
	p.UpdatedAt = database.NewTimestamp(time.Now())
	return nil
}

func (p *Plugin) Publish() {
	if p.PublishedAt == 0 {
		p.PublishedAt = database.NewTimestamp(time.Now())
		p.Events.Add(EventPluginPublished{
			ID:     p.ID,
			UserID: p.UserID,
			Name:   p.Name,
			Type:   p.Type,
		})
	}
	p.Visibility = VisibilityPublic
	p.UpdatedAt = database.NewTimestamp(time.Now())
}

func (p *Plugin) Unpublish() {
	p.Visibility = VisibilityPrivate
	p.UpdatedAt = database.NewTimestamp(time.Now())
}
