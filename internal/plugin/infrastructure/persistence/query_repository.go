package persistence

import (
	"context"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/plugin/application"
	"github.com/jacexh/fireman/internal/plugin/domain"
)

var _ application.QueryRepository = (*pluginQueryRepository)(nil)

type pluginQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &pluginQueryRepository{db: db}
}

func (r *pluginQueryRepository) ListPlugins(ctx context.Context, q *application.QueryListPlugins) ([]*application.PluginListItemDTO, int64, error) {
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

	var rows []PluginDO
	if err := session.Find(&rows); err != nil {
		return nil, 0, oops.Wrap(err)
	}

	total, err := r.db.Context(ctx).
		Where("user_id = ? AND deleted_at = 0", q.UserID).
		Count(&PluginDO{})
	if err != nil {
		return nil, 0, oops.Wrap(err)
	}

	dtos := make([]*application.PluginListItemDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.PluginListItemDTO{
			ID:          row.ID,
			UserID:      row.UserID,
			Name:        row.Name,
			Description: row.Description,
			Type:        domain.PluginType(row.Type),
			Visibility:  domain.Visibility(row.Visibility),
			PublishedAt: int64(row.PublishedAt),
			CreatedAt:   int64(row.CreatedAt),
			UpdatedAt:   int64(row.UpdatedAt),
		}
	}
	return dtos, total, nil
}

func (r *pluginQueryRepository) GetPlugin(ctx context.Context, id, userID string) (*application.PluginDTO, error) {
	var do PluginDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", id, userID).
		Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrPluginNotFound
	}
	return &application.PluginDTO{
		ID:          do.ID,
		UserID:      do.UserID,
		Name:        do.Name,
		Description: do.Description,
		Type:        domain.PluginType(do.Type),
		Visibility:  domain.Visibility(do.Visibility),
		PublishedAt: int64(do.PublishedAt),
		CreatedAt:   int64(do.CreatedAt),
		UpdatedAt:   int64(do.UpdatedAt),
	}, nil
}

func (r *pluginQueryRepository) ListPluginVersions(ctx context.Context, pluginID, userID string) ([]*application.PluginVersionDTO, error) {
	var p PluginDO
	has, err := r.db.Context(ctx).
		Where("id = ? AND user_id = ? AND deleted_at = 0", pluginID, userID).
		Get(&p)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, domain.ErrPluginNotFound
	}

	var rows []PluginVersionDO
	if err = r.db.Context(ctx).
		Where("plugin_id = ? AND deleted_at = 0", pluginID).
		OrderBy("version_number ASC").
		Find(&rows); err != nil {
		return nil, oops.Wrap(err)
	}

	dtos := make([]*application.PluginVersionDTO, len(rows))
	for i, row := range rows {
		dtos[i] = &application.PluginVersionDTO{
			ID:            row.ID,
			PluginID:      row.PluginID,
			VersionNumber: row.VersionNumber,
			Content:       row.Content,
			CreatedAt:     int64(row.CreatedAt),
		}
	}
	return dtos, nil
}
