package persistence

import (
	"context"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/task/application"
	"github.com/jacexh/fireman/internal/task/domain"
)

var _ application.QueryRepository = (*taskQueryRepository)(nil)

type taskQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &taskQueryRepository{db: db}
}

func (r *taskQueryRepository) ListTasks(ctx context.Context, q *application.QueryListTasks) ([]*application.TaskListItemDTO, int64, error) {
	limit := q.Limit
	if limit <= 0 || limit > 100 {
		limit = 20
	}

	session := r.db.Context(ctx).
		Where("user_id = ? AND deleted_at = 0", q.UserID).
		OrderBy("id ASC").
		Limit(limit)

	if q.Cursor != "" {
		session = session.And("id > ?", q.Cursor)
	}

	var rows []TaskDO
	if err := session.Find(&rows); err != nil {
		return nil, 0, oops.Wrap(err)
	}

	total, err := r.db.Context(ctx).
		Where("user_id = ? AND deleted_at = 0", q.UserID).
		Count(&TaskDO{})
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}

	dtos := make([]*application.TaskListItemDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.TaskListItemDTO{
			ID:             row.ID,
			UserID:         row.UserID,
			AgentVersionID: row.AgentVersionID,
			Name:           row.Name,
			Status:         row.Status,
			ExpiresAt:      int64(row.ExpiresAt),
			CreatedAt:      int64(row.CreatedAt),
			UpdatedAt:      int64(row.UpdatedAt),
		}
	}
	return dtos, total, nil
}

func (r *taskQueryRepository) GetTask(ctx context.Context, id, userID string) (*application.TaskDTO, error) {
	var do TaskDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrTaskNotFound
	}

	// Load plugin bindings
	var bindings []TaskPluginDO
	if err = r.db.Context(ctx).Where("task_id = ?", id).Find(&bindings); err != nil {
		return nil, oops.Wrap(err)
	}
	pvIDs := make([]string, len(bindings))
	for i, b := range bindings {
		pvIDs[i] = b.PluginVersionID
	}

	return &application.TaskDTO{
		ID:               do.ID,
		UserID:           do.UserID,
		AgentVersionID:   do.AgentVersionID,
		Name:             do.Name,
		Status:           do.Status,
		PodName:          do.PodName,
		VolumeName:       do.VolumeName,
		PluginVersionIDs: pvIDs,
		ExpiresAt:        int64(do.ExpiresAt),
		CreatedAt:        int64(do.CreatedAt),
		UpdatedAt:        int64(do.UpdatedAt),
	}, nil
}

func (r *taskQueryRepository) ListMessages(ctx context.Context, taskID, userID string) ([]*application.MessageDTO, error) {
	// Verify task ownership
	var t TaskDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", taskID, userID).
		Get(&t)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrTaskNotFound
	}

	// Fetch messages
	var rows []MessageDO
	if err = r.db.Context(ctx).
		Where("task_id = ?", taskID).
		OrderBy("created_at ASC").
		Find(&rows); err != nil {
		return nil, oops.Wrap(err)
	}

	dtos := make([]*application.MessageDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.MessageDTO{
			ID:        row.ID,
			TaskID:    row.TaskID,
			Role:      row.Role,
			Content:   row.Content,
			Metadata:  row.Metadata,
			CreatedAt: int64(row.CreatedAt),
		}
	}
	return dtos, nil
}
