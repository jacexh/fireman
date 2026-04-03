package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/task/domain"
)

var _ domain.Repository = (*taskRepository)(nil)
var _ domain.MessageRepository = (*messageRepository)(nil)

type taskRepository struct {
	db *xorm.Engine
}

func NewRepository(db *xorm.Engine) domain.Repository {
	return &taskRepository{db: db}
}

func (r *taskRepository) Get(ctx context.Context, id string) (*domain.Task, error) {
	var do TaskDO
	has, err := r.db.Context(ctx).Where("id = ? AND deleted_at = 0", id).Get(&do)
	if err != nil {
		return nil, oops.With("task_id", id).Wrap(err)
	}
	if !has {
		return nil, domain.ErrTaskNotFound
	}

	// Load plugin bindings
	var bindings []TaskPluginDO
	if err = r.db.Context(ctx).Where("task_id = ?", id).Find(&bindings); err != nil {
		return nil, oops.With("task_id", id).Wrap(err)
	}
	pvIDs := make([]string, len(bindings))
	for i, b := range bindings {
		pvIDs[i] = b.PluginVersionID
	}

	return toTaskEntity(&do, pvIDs), nil
}

func (r *taskRepository) Save(ctx context.Context, t *domain.Task) error {
	do := toTaskDO(t)
	if t.Version == 0 {
		_, err := r.db.Context(ctx).Insert(do)
		if err != nil {
			return oops.Wrap(err)
		}
		// Insert junction rows for plugin bindings
		for _, pvID := range t.PluginVersionIDs {
			jdo := &TaskPluginDO{
				ID:              uuid.Must(uuid.NewV7()).String(),
				TaskID:          t.ID,
				PluginVersionID: pvID,
				CreatedAt:       database.NewTimestamp(t.CreatedAt),
			}
			if _, err = r.db.Context(ctx).Insert(jdo); err != nil {
				return oops.Wrap(err)
			}
		}
		return nil
	}
	affected, err := r.db.Context(ctx).
		Where("id = ? AND deleted_at = 0", t.ID).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("task_id", t.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *taskRepository) Delete(ctx context.Context, id string) error {
	now := database.NewTimestamp(time.Now())
	affected, err := r.db.Context(ctx).
		NoVersionCheck().
		Where("id = ? AND deleted_at = 0", id).
		Cols("deleted_at", "updated_at").
		Update(&TaskDO{DeletedAt: now, UpdatedAt: now})
	if err != nil {
		return oops.With("task_id", id).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrTaskNotFound
	}
	return nil
}

type messageRepository struct {
	db *xorm.Engine
}

func NewMessageRepository(db *xorm.Engine) domain.MessageRepository {
	return &messageRepository{db: db}
}

func (r *messageRepository) Save(ctx context.Context, msg *domain.Message) error {
	do := toMessageDO(msg)
	_, err := r.db.Context(ctx).Insert(do)
	return oops.Wrap(err)
}
