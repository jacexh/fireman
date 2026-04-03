package domain

import "errors"

var (
	ErrTaskNotFound            = errors.New("task not found")
	ErrNotOwner                = errors.New("not task owner")
	ErrEmptyName               = errors.New("task name cannot be empty")
	ErrEmptyAgentVersionID     = errors.New("agent version ID cannot be empty")
	ErrInvalidStatusTransition = errors.New("invalid status transition")
	ErrConcurrentModification  = errors.New("concurrent modification")
	ErrEmptyContent            = errors.New("message content cannot be empty")
)
