package persistence

import (
	"github.com/go-jimu/components/mediator"

	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/user/domain"
)

func toEntity(do *UserDO) *domain.User {
	return &domain.User{
		ID:           do.ID,
		Username:     do.Username,
		Email:        domain.Email(do.Email),
		PasswordHash: domain.RestoreHashedPassword(do.PasswordHash),
		Events:       mediator.NewEventCollection(),
		Version:      do.Version,
		CreatedAt:    do.CreatedAt.ToTime(),
		UpdatedAt:    do.UpdatedAt.ToTime(),
	}
}

func toDO(user *domain.User) *UserDO {
	return &UserDO{
		ID:           user.ID,
		Username:     user.Username,
		Email:        user.Email.String(),
		PasswordHash: user.PasswordHash,
		Version:      user.Version,
		CreatedAt:    database.NewTimestamp(user.CreatedAt),
		UpdatedAt:    database.NewTimestamp(user.UpdatedAt),
	}
}
