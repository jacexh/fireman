package domain

import "errors"

var (
	ErrAgentNotFound          = errors.New("agent not found")
	ErrNotOwner               = errors.New("not agent owner")
	ErrEmptyName              = errors.New("agent name cannot be empty")
	ErrEmptySystemPrompt      = errors.New("system prompt cannot be empty")
	ErrConcurrentModification = errors.New("concurrent modification")
	ErrNameAlreadyExists      = errors.New("agent name already exists")
)
