package application

import "context"

type QueryRepository interface {
	ListTasks(ctx context.Context, q *QueryListTasks) ([]*TaskListItemDTO, int64, error)
	GetTask(ctx context.Context, id, userID string) (*TaskDTO, error)
	ListMessages(ctx context.Context, taskID, userID string) ([]*MessageDTO, error)
}
