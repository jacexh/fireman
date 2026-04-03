package persistence

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/agent/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

var _ domain.Repository = (*agentRepository)(nil)
var _ domain.AgentVersionRepository = (*agentVersionRepository)(nil)

type agentRepository struct {
	db *xorm.Engine
}

func NewRepository(db *xorm.Engine) domain.Repository {
	return &agentRepository{db: db}
}

func (r *agentRepository) Get(ctx context.Context, id string) (*domain.Agent, error) {
	var do AgentDO
	has, err := r.db.Context(ctx).Where("id = ? AND deleted_at = 0", id).Get(&do)
	if err != nil {
		return nil, oops.With("agent_id", id).Wrap(err)
	}
	if !has {
		return nil, domain.ErrAgentNotFound
	}
	return toAgentEntity(&do), nil
}

func (r *agentRepository) Save(ctx context.Context, a *domain.Agent) error {
	do := toAgentDO(a)
	if a.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		return oops.Wrap(err)
	}
	do.Version = a.Version + 1
	affected, err := r.db.Context(ctx).
		Where("id = ? AND version = ? AND deleted_at = 0", a.ID, a.Version).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("agent_id", a.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *agentRepository) Delete(ctx context.Context, id string) error {
	now := database.NewTimestamp(time.Now())
	affected, err := r.db.Context(ctx).
		Where("id = ? AND deleted_at = 0", id).
		Cols("deleted_at", "updated_at").
		Update(&AgentDO{DeletedAt: now, UpdatedAt: now})
	if err != nil {
		return oops.With("agent_id", id).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrAgentNotFound
	}
	return nil
}

type agentVersionRepository struct {
	db *xorm.Engine
}

func NewAgentVersionRepository(db *xorm.Engine) domain.AgentVersionRepository {
	return &agentVersionRepository{db: db}
}

func (r *agentVersionRepository) Save(ctx context.Context, av *domain.AgentVersion) error {
	do := toAgentVersionDO(av)
	if av.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		if err != nil {
			return oops.Wrap(err)
		}
		// Insert junction rows for plugin bindings
		for _, pvID := range av.PluginVersionIDs {
			jdo := &AgentVersionPluginDO{
				ID:              uuid.Must(uuid.NewV7()).String(),
				AgentVersionID:  av.ID,
				PluginVersionID: pvID,
				CreatedAt:       database.NewTimestamp(av.CreatedAt),
			}
			if _, err = r.db.Context(ctx).Insert(jdo); err != nil {
				return oops.Wrap(err)
			}
		}
		return nil
	}
	do.Version = av.Version + 1
	affected, err := r.db.Context(ctx).
		Where("id = ? AND version = ? AND deleted_at = 0", av.ID, av.Version).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("agent_version_id", av.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *agentVersionRepository) CountByAgentID(ctx context.Context, agentID string) (int, error) {
	count, err := r.db.Context(ctx).
		Where("agent_id = ? AND deleted_at = 0", agentID).
		Count(&AgentVersionDO{})
	if err != nil {
		return 0, oops.With("agent_id", agentID).Wrap(err)
	}
	return int(count), nil
}
