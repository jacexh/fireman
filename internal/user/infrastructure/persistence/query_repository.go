package persistence

import (
	"context"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/user/application"
)

var _ application.QueryRepository = (*userQueryRepository)(nil)

type userQueryRepository struct {
	db *xorm.Engine
}

func NewQueryRepository(db *xorm.Engine) application.QueryRepository {
	return &userQueryRepository{db: db}
}

func (r *userQueryRepository) ExistsByEmail(ctx context.Context, email string) (bool, error) {
	has, err := r.db.Context(ctx).Table("user").
		Where("email = ? AND deleted_at = 0", email).
		Exist()
	if err != nil {
		return false, oops.Wrap(err)
	}
	return has, nil
}

func (r *userQueryRepository) ExistsByUsername(ctx context.Context, username string) (bool, error) {
	has, err := r.db.Context(ctx).Table("user").
		Where("username = ? AND deleted_at = 0", username).
		Exist()
	if err != nil {
		return false, oops.Wrap(err)
	}
	return has, nil
}
