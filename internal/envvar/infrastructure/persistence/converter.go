package persistence

import (
	"github.com/jacexh/fireman/internal/envvar/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

func toEntity(do *EnvVariableDO, decryptedValue string) *domain.EnvVariable {
	return &domain.EnvVariable{
		ID:        do.ID,
		UserID:    do.UserID,
		Key:       do.KeyName,
		Value:     decryptedValue,
		Scope:     domain.Scope(do.Scope),
		Version:   do.Version,
		CreatedAt: do.CreatedAt.ToTime(),
		UpdatedAt: do.UpdatedAt.ToTime(),
	}
}

func toDO(ev *domain.EnvVariable, encryptedValue string) *EnvVariableDO {
	return &EnvVariableDO{
		ID:             ev.ID,
		UserID:         ev.UserID,
		KeyName:        ev.Key,
		EncryptedValue: encryptedValue,
		Scope:          int(ev.Scope),
		Version:        ev.Version,
		CreatedAt:      database.NewTimestamp(ev.CreatedAt),
		UpdatedAt:      database.NewTimestamp(ev.UpdatedAt),
	}
}
