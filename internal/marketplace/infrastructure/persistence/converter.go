package persistence

import (
	"github.com/go-jimu/components/mediator"
	"github.com/jacexh/fireman/internal/marketplace/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

func toInstallationEntity(do *InstallationDO) *domain.Installation {
	return &domain.Installation{
		ID:           do.ID,
		UserID:       do.UserID,
		ResourceType: domain.ResourceType(do.ResourceType),
		ResourceID:   do.ResourceID,
		VersionID:    do.VersionID,
		Version:      do.Version,
		Events:       mediator.NewEventCollection(),
		CreatedAt:    do.CreatedAt.ToTime(),
		UpdatedAt:    do.UpdatedAt.ToTime(),
	}
}

func toInstallationDO(inst *domain.Installation) *InstallationDO {
	return &InstallationDO{
		ID:           inst.ID,
		UserID:       inst.UserID,
		ResourceType: int8(inst.ResourceType),
		ResourceID:   inst.ResourceID,
		VersionID:    inst.VersionID,
		Version:      inst.Version,
		CreatedAt:    database.NewTimestamp(inst.CreatedAt),
		UpdatedAt:    database.NewTimestamp(inst.UpdatedAt),
	}
}
