package domain

import "context"

type Repository interface {
	Get(ctx context.Context, id string) (*EnvVariable, error)
	Save(ctx context.Context, ev *EnvVariable) error
	Delete(ctx context.Context, id string) error
}
