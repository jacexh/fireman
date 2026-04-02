package domain

import "errors"

var (
	ErrEmptyKey               = errors.New("key name must not be empty")
	ErrEmptyValue             = errors.New("value must not be empty")
	ErrInvalidScope           = errors.New("invalid scope")
	ErrConcurrentModification = errors.New("concurrent modification detected")
	ErrNotFound               = errors.New("env variable not found")
)
