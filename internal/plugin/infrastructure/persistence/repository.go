package persistence

import (
	"context"
	"time"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/plugin/domain"
)

var _ domain.Repository = (*pluginRepository)(nil)
var _ domain.PluginVersionRepository = (*pluginVersionRepository)(nil)

type pluginRepository struct {
	db *xorm.Engine
}

func NewRepository(db *xorm.Engine) domain.Repository {
	return &pluginRepository{db: db}
}

func (r *pluginRepository) Get(ctx context.Context, id string) (*domain.Plugin, error) {
	var do PluginDO
	has, err := r.db.Context(ctx).Where("id = ? AND deleted_at = 0", id).Get(&do)
	if err != nil {
		return nil, oops.With("plugin_id", id).Wrap(err)
	}
	if !has {
		return nil, domain.ErrPluginNotFound
	}
	return toPluginEntity(&do), nil
}

func (r *pluginRepository) Save(ctx context.Context, p *domain.Plugin) error {
	do := toPluginDO(p)
	if p.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		return oops.Wrap(err)
	}
	do.Version = p.Version + 1
	affected, err := r.db.Context(ctx).
		Where("id = ? AND version = ? AND deleted_at = 0", p.ID, p.Version).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("plugin_id", p.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *pluginRepository) Delete(ctx context.Context, id string) error {
	now := database.NewTimestamp(time.Now())
	affected, err := r.db.Context(ctx).
		Where("id = ? AND deleted_at = 0", id).
		Cols("deleted_at", "updated_at").
		Update(&PluginDO{DeletedAt: now, UpdatedAt: now})
	if err != nil {
		return oops.With("plugin_id", id).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrPluginNotFound
	}
	return nil
}

type pluginVersionRepository struct {
	db *xorm.Engine
}

func NewPluginVersionRepository(db *xorm.Engine) domain.PluginVersionRepository {
	return &pluginVersionRepository{db: db}
}

func (r *pluginVersionRepository) Save(ctx context.Context, pv *domain.PluginVersion) error {
	do := toPluginVersionDO(pv)
	if pv.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		return oops.Wrap(err)
	}
	do.Version = pv.Version + 1
	affected, err := r.db.Context(ctx).
		Where("id = ? AND version = ? AND deleted_at = 0", pv.ID, pv.Version).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("plugin_version_id", pv.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *pluginVersionRepository) CountByPluginID(ctx context.Context, pluginID string) (int, error) {
	count, err := r.db.Context(ctx).
		Where("plugin_id = ? AND deleted_at = 0", pluginID).
		Count(&PluginVersionDO{})
	if err != nil {
		return 0, oops.With("plugin_id", pluginID).Wrap(err)
	}
	return int(count), nil
}
