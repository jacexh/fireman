package domain

import "errors"

var (
	ErrInvalidEmail           = errors.New("invalid email format")
	ErrWeakPassword           = errors.New("password must be at least 8 characters")
	ErrEmptyUsername           = errors.New("username must not be empty")
	ErrIncorrectPassword      = errors.New("incorrect password")
	ErrConcurrentModification = errors.New("concurrent modification detected")
)
