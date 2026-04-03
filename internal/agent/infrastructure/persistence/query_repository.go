package persistence

import (
	"context"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/agent/application"
	"github.com/jacexh/fireman/internal/agent/domain"
)

var _ application.QueryRepository = (*agentQueryRepository)(nil)

type agentQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &agentQueryRepository{db: db}
}

func (r *agentQueryRepository) ListAgents(ctx context.Context, q *application.QueryListAgents) ([]*application.AgentListItemDTO, int64, error) {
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

	var rows []AgentDO
	if err := session.Find(&rows); err != nil {
		return nil, 0, oops.Wrap(err)
	}

	total, err := r.db.Context(ctx).
		Where("user_id = ? AND deleted_at = 0", q.UserID).
		Count(&AgentDO{})
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}

	dtos := make([]*application.AgentListItemDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.AgentListItemDTO{
			ID:          row.ID,
			UserID:      row.UserID,
			Name:        row.Name,
			Description: row.Description,
			Icon:        row.Icon,
			Visibility:  domain.Visibility(row.Visibility),
			PublishedAt: int64(row.PublishedAt),
			CreatedAt:   int64(row.CreatedAt),
			UpdatedAt:   int64(row.UpdatedAt),
		}
	}
	return dtos, total, nil
}

func (r *agentQueryRepository) GetAgent(ctx context.Context, id, userID string) (*application.AgentDTO, error) {
	var do AgentDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrAgentNotFound
	}
	return &application.AgentDTO{
		ID:          do.ID,
		UserID:      do.UserID,
		Name:        do.Name,
		Description: do.Description,
		Icon:        do.Icon,
		Visibility:  domain.Visibility(do.Visibility),
		PublishedAt: int64(do.PublishedAt),
		CreatedAt:   int64(do.CreatedAt),
		UpdatedAt:   int64(do.UpdatedAt),
	}, nil
}

func (r *agentQueryRepository) ListAgentVersions(ctx context.Context, agentID, userID string) ([]*application.AgentVersionDTO, error) {
	// Verify ownership
	var a AgentDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", agentID, userID).
		Get(&a)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrAgentNotFound
	}

	// Fetch versions
	var rows []AgentVersionDO
	if err = r.db.Context(ctx).
		Where("agent_id = ? AND deleted_at = 0", agentID).
		OrderBy("version_number ASC").
		Find(&rows); err != nil {
		return nil, oops.Wrap(err)
	}

	dtos := make([]*application.AgentVersionDTO, len(rows))
	for i, row := range rows {
		// Fetch plugin bindings for this version
		var bindings []AgentVersionPluginDO
		if err = r.db.Context(ctx).
			Where("agent_version_id = ?", row.ID).
			Find(&bindings); err != nil {
			return nil, oops.Wrap(err)
		}
		pvIDs := make([]string, len(bindings))
		for j, b := range bindings {
			pvIDs[j] = b.PluginVersionID
		}

		dtos[i] = &application.AgentVersionDTO{
			ID:               row.ID,
			AgentID:          row.AgentID,
			VersionNumber:    row.VersionNumber,
			SystemPrompt:     row.SystemPrompt,
			PluginVersionIDs: pvIDs,
			CreatedAt:        int64(row.CreatedAt),
		}
	}
	return dtos, nil
}
