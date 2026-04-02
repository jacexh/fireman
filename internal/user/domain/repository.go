package domain

import "context"

type Repository interface {
	Get(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, email Email) (*User, error)
	Save(ctx context.Context, user *User) error
}
