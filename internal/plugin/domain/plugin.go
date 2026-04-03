package domain

import (
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/google/uuid"
)

// Plugin is the aggregate root for plugin management.
// It stores metadata; actual content lives in PluginVersion.
type Plugin struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Type        PluginType
	Visibility  Visibility
	PublishedAt time.Time // zero value means never published
	Events      mediator.EventCollection
	Version     int // optimistic lock token — Infrastructure increments via SQL
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

// NewPlugin creates a new private plugin owned by userID.
func NewPlugin(userID, name, description string, typ PluginType) (*Plugin, error) {
	if name == "" {
		return nil, ErrEmptyName
	}
	now := time.Now()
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

// UpdateInfo changes the plugin name and description. Name must not be empty.
func (p *Plugin) UpdateInfo(name, description string) error {
	if name == "" {
		return ErrEmptyName
	}
	p.Name = name
	p.Description = description
	p.UpdatedAt = time.Now()
	return nil
}

// Publish makes the plugin publicly visible.
// PublishedAt is set only on the first call; subsequent calls are idempotent.
// Emits EventPluginPublished on first publish only.
func (p *Plugin) Publish() {
	if p.PublishedAt.IsZero() {
		p.PublishedAt = time.Now()
		p.Events.Add(EventPluginPublished{
			ID:     p.ID,
			UserID: p.UserID,
			Name:   p.Name,
			Type:   p.Type,
		})
	}
	p.Visibility = VisibilityPublic
	p.UpdatedAt = time.Now()
}

// Unpublish reverts the plugin to private visibility.
func (p *Plugin) Unpublish() {
	p.Visibility = VisibilityPrivate
	p.UpdatedAt = time.Now()
}
