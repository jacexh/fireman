package domain

import "errors"

var (
	ErrEmptyUserID          = errors.New("user ID cannot be empty")
	ErrEmptyResourceID      = errors.New("resource ID cannot be empty")
	ErrEmptyVersionID       = errors.New("version ID cannot be empty")
	ErrSameVersion          = errors.New("already installed at this version")
	ErrInstallationNotFound = errors.New("installation not found")
	ErrResourceNotFound     = errors.New("resource not found")
	ErrResourceNotPublic    = errors.New("resource is not public")
	ErrVersionNotFound      = errors.New("version not found")
)
