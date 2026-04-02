package persistence

import (
	"context"
	"database/sql"
	"time"

	"github.com/samber/oops"
	"xorm.io/xorm"

	"github.com/jacexh/fireman/internal/envvar/application"
	"github.com/jacexh/fireman/internal/envvar/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

var _ domain.Repository = (*envVarRepository)(nil)

type envVarRepository struct {
	db        *xorm.Engine
	encryptor application.Encryptor
}

func NewRepository(db *xorm.Engine, enc application.Encryptor) domain.Repository {
	return &envVarRepository{db: db, encryptor: enc}
}

func (r *envVarRepository) Get(ctx context.Context, id string) (*domain.EnvVariable, error) {
	var do EnvVariableDO
	has, err := r.db.Context(ctx).ID(id).Where("deleted_at = 0").Get(&do)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	if !has {
		return nil, oops.With("id", id).Wrap(sql.ErrNoRows)
	}
	plaintext, err := r.encryptor.Decrypt(do.EncryptedValue)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	return toEntity(&do, plaintext), nil
}

func (r *envVarRepository) Save(ctx context.Context, ev *domain.EnvVariable) error {
	encrypted, err := r.encryptor.Encrypt(ev.Value)
	if err != nil {
		return oops.Wrap(err)
	}
	do := toDO(ev, encrypted)

	if ev.Version == 0 {
		do.Version = 1
		_, err := r.db.Context(ctx).Insert(do)
		return oops.Wrap(err)
	}

	do.Version = ev.Version + 1
	affected, err := r.db.Context(ctx).
		Where("version = ? AND deleted_at = 0", ev.Version).
		ID(ev.ID).
		Cols("key_name", "encrypted_value", "scope", "version", "updated_at").
		Update(do)
	if err != nil {
		return oops.Wrap(err)
	}
	if affected == 0 {
		return domain.ErrConcurrentModification
	}
	return nil
}

func (r *envVarRepository) Delete(ctx context.Context, id string) error {
	now := database.NewTimestamp(time.Now())
	_, err := r.db.Context(ctx).
		ID(id).
		Where("deleted_at = 0").
		Cols("deleted_at").
		Update(&EnvVariableDO{DeletedAt: now})
	return oops.Wrap(err)
}
