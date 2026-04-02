package persistence

import (
	"context"
	"database/sql"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/user/domain"
)

var _ domain.Repository = (*userRepository)(nil)

type userRepository struct {
	db *xorm.Engine
}

func NewRepository(db *xorm.Engine) domain.Repository {
	return &userRepository{db: db}
}

func (r *userRepository) Get(ctx context.Context, id string) (*domain.User, error) {
	var do UserDO
	has, err := r.db.Context(ctx).ID(id).Where("deleted_at = 0").Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, oops.With("id", id).Wrap(sql.ErrNoRows)
	}
	return toEntity(&do), nil
}

func (r *userRepository) GetByEmail(ctx context.Context, email domain.Email) (*domain.User, error) {
	var do UserDO
	has, err := r.db.Context(ctx).Where("email = ? AND deleted_at = 0", email.String()).Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, oops.With("email", email).Wrap(sql.ErrNoRows)
	}
	return toEntity(&do), nil
}

func (r *userRepository) Save(ctx context.Context, user *domain.User) error {
	do := toDO(user)

	if user.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		if err != nil {
			return oops.Wrap(err)
		}
		return nil
	}

	do.Version = user.Version + 1
	affected, err := r.db.Context(ctx).
		Where("version = ? AND deleted_at = 0", user.Version).
		ID(user.ID).
		Cols("username", "email", "password_hash", "version", "updated_at").
		Update(do)
	if err != nil {
		return oops.Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}
