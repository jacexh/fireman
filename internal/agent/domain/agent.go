package domain

import (
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/google/uuid"
)

type Agent struct {
	ID          string
	UserID      string
	Name        string
	Description string
	Icon        string
	Visibility  Visibility
	PublishedAt time.Time
	Events      mediator.EventCollection
	Version     int
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func NewAgent(userID, name, description, icon string) (*Agent, error) {
	if name == "" {
		return nil, ErrEmptyName
	}
	now := time.Now()
	return &Agent{
		ID:          uuid.Must(uuid.NewV7()).String(),
		UserID:      userID,
		Name:        name,
		Description: description,
		Icon:        icon,
		Visibility:  VisibilityPrivate,
		Events:      mediator.NewEventCollection(),
		Version:     0,
		CreatedAt:   now,
		UpdatedAt:   now,
	}, nil
}

func (a *Agent) UpdateInfo(name, description, icon string) error {
	if name == "" {
		return ErrEmptyName
	}
	a.Name = name
	a.Description = description
	a.Icon = icon
	a.UpdatedAt = time.Now()
	return nil
}

func (a *Agent) Publish() {
	if a.PublishedAt.IsZero() {
		a.PublishedAt = time.Now()
		a.Events.Add(EventAgentPublished{
			ID:     a.ID,
			UserID: a.UserID,
			Name:   a.Name,
		})
	}
	a.Visibility = VisibilityPublic
	a.UpdatedAt = time.Now()
}

func (a *Agent) Unpublish() {
	a.Visibility = VisibilityPrivate
	a.UpdatedAt = time.Now()
}
