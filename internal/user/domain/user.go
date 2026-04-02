package domain

import (
	"strings"
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/google/uuid"
)

type User struct {
	ID           string
	Username     string
	Email        Email
	PasswordHash HashedPassword
	Events       mediator.EventCollection
	Version      int
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func NewUser(username, rawEmail, rawPassword string) (*User, error) {
	username = strings.TrimSpace(username)
	if username == "" {
		return nil, ErrEmptyUsername
	}

	email, err := NewEmail(rawEmail)
	if err != nil {
		return nil, err
	}

	hash, err := NewHashedPassword(rawPassword)
	if err != nil {
		return nil, err
	}

	now := time.Now()
	user := &User{
		ID:           uuid.Must(uuid.NewV7()).String(),
		Username:     username,
		Email:        email,
		PasswordHash: hash,
		Events:       mediator.NewEventCollection(),
		Version:      0,
		CreatedAt:    now,
		UpdatedAt:    now,
	}

	user.Events.Add(EventUserRegistered{
		ID:       user.ID,
		Username: username,
		Email:    email.String(),
	})

	return user, nil
}
