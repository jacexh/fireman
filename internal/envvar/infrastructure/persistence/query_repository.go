package persistence

import (
	"context"
	"time"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/envvar/application"
	"github.com/jacexh/fireman/internal/envvar/domain"
)

var _ application.QueryRepository = (*envVarQueryRepository)(nil)

type envVarQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &envVarQueryRepository{db: db}
}

func (r *envVarQueryRepository) ListByUserID(ctx context.Context, userID string) ([]*application.EnvVarDTO, error) {
	var dos []EnvVariableDO
	err := r.db.Context(ctx).
		Where("user_id = ? AND deleted_at = 0", userID).
		OrderBy("created_at ASC").
		Find(&dos)
	if err != nil {
		return nil, oops.Wrap(err)
	}

	dtos := make([]*application.EnvVarDTO, len(dos))
	for i, do := range dos {
		dtos[i] = &application.EnvVarDTO{
			ID:          do.ID,
			Key:         do.KeyName,
			MaskedValue: maskValue(do.EncryptedValue),
			Scope:       domain.Scope(do.Scope).String(),
			CreatedAt:   do.CreatedAt.ToTime().Format(time.RFC3339),
			UpdatedAt:   do.UpdatedAt.ToTime().Format(time.RFC3339),
		}
	}
	return dtos, nil
}

func (r *envVarQueryRepository) ExistsByUserIDAndKey(ctx context.Context, userID, key string) (bool, error) {
	has, err := r.db.Context(ctx).Table("env_variable").
		Where("user_id = ? AND key_name = ? AND deleted_at = 0", userID, key).
		Exist()
	if err != nil {
		return false, oops.Wrap(err)
	}
	return has, nil
}

func maskValue(encrypted string) string {
	if len(encrypted) <= 8 {
		return "••••••••"
	}
	return encrypted[:4] + "••••••••"
}
