package domain

import "errors"

var (
	ErrPluginNotFound         = errors.New("plugin not found")
	ErrNotOwner               = errors.New("not plugin owner")
	ErrEmptyName              = errors.New("plugin name cannot be empty")
	ErrEmptyContent           = errors.New("plugin content cannot be empty")
	ErrConcurrentModification = errors.New("concurrent modification")
	ErrNameAlreadyExists      = errors.New("plugin name already exists")
)
