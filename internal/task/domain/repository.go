package domain

import "context"

type Repository interface {
	Get(ctx context.Context, id string) (*Task, error)
	Save(ctx context.Context, task *Task) error
	Delete(ctx context.Context, id string) error
}

type MessageRepository interface {
	Save(ctx context.Context, msg *Message) error
}
