package persistence

import (
	"context"
	"time"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/marketplace/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

var _ domain.Repository = (*installationRepository)(nil)

type installationRepository struct {
	db *xorm.Engine
}

func NewRepository(db *xorm.Engine) domain.Repository {
	return &installationRepository{db: db}
}

func (r *installationRepository) GetByUserAndResource(ctx context.Context, userID string, resourceType domain.ResourceType, resourceID string) (*domain.Installation, error) {
	var do InstallationDO
	has, err := r.db.Context(ctx).
		Where("user_id = ? AND resource_type = ? AND resource_id = ? AND deleted_at = 0", userID, int8(resourceType), resourceID).
		Get(&do)
	if err != nil {
		return nil, oops.With("user_id", userID).With("resource_type", int8(resourceType)).With("resource_id", resourceID).Wrap(err)
	}
	if !has {
		return nil, domain.ErrInstallationNotFound
	}
	return toInstallationEntity(&do), nil
}

func (r *installationRepository) Save(ctx context.Context, inst *domain.Installation) error {
	do := toInstallationDO(inst)
	if inst.Version == 0 {
		_, err := r.db.Context(ctx).Insert(do)
		return oops.Wrap(err)
	}
	affected, err := r.db.Context(ctx).
		Where("id = ? AND deleted_at = 0", inst.ID).
		AllCols().
		Update(do)
	if err != nil {
		return oops.With("installation_id", inst.ID).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrInstallationNotFound
	}
	return nil
}

func (r *installationRepository) Delete(ctx context.Context, id string) error {
	now := database.NewTimestamp(time.Now())
	affected, err := r.db.Context(ctx).
		NoVersionCheck().
		Where("id = ? AND deleted_at = 0", id).
		Cols("deleted_at", "updated_at").
		Update(&InstallationDO{DeletedAt: now, UpdatedAt: now})
	if err != nil {
		return oops.With("installation_id", id).Wrap(err)
	}
	if affected == 0 {
		return domain.ErrInstallationNotFound
	}
	return nil
}
