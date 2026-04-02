package domain

import (
	"strings"
	"time"

	"github.com/google/uuid"
)

type EnvVariable struct {
	ID        string
	UserID    string
	Key       string
	Value     string // plaintext; encryption is an infrastructure concern
	Scope     Scope
	Version   int
	CreatedAt time.Time
	UpdatedAt time.Time
}

func NewEnvVariable(userID, key, value string, scope Scope) (*EnvVariable, error) {
	key = strings.TrimSpace(key)
	if key == "" {
		return nil, ErrEmptyKey
	}
	if value == "" {
		return nil, ErrEmptyValue
	}

	now := time.Now()
	return &EnvVariable{
		ID:        uuid.Must(uuid.NewV7()).String(),
		UserID:    userID,
		Key:       key,
		Value:     value,
		Scope:     scope,
		Version:   0,
		CreatedAt: now,
		UpdatedAt: now,
	}, nil
}

func (e *EnvVariable) UpdateValue(value string) error {
	if value == "" {
		return ErrEmptyValue
	}
	e.Value = value
	e.UpdatedAt = time.Now()
	return nil
}

func (e *EnvVariable) UpdateScope(scope Scope) {
	e.Scope = scope
	e.UpdatedAt = time.Now()
}
