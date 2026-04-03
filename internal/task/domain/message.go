package domain

import (
	"time"

	"github.com/google/uuid"
)

type Message struct {
	ID        string
	TaskID    string
	Role      Role
	Content   string
	Metadata  string
	CreatedAt time.Time
}

func NewMessage(taskID string, role Role, content, metadata string) (*Message, error) {
	if content == "" {
		return nil, ErrEmptyContent
	}
	return &Message{
		ID:        uuid.Must(uuid.NewV7()).String(),
		TaskID:    taskID,
		Role:      role,
		Content:   content,
		Metadata:  metadata,
		CreatedAt: time.Now(),
	}, nil
}
