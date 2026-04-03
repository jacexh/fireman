package persistence

import (
	"github.com/go-jimu/components/mediator"

	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/plugin/domain"
)

func toPluginEntity(do *PluginDO) *domain.Plugin {
	return &domain.Plugin{
		ID:          do.ID,
		UserID:      do.UserID,
		Name:        do.Name,
		Description: do.Description,
		Type:        domain.PluginType(do.Type),
		Visibility:  domain.Visibility(do.Visibility),
		PublishedAt: do.PublishedAt.ToTime(),
		Events:      mediator.NewEventCollection(),
		Version:     do.Version,
		CreatedAt:   do.CreatedAt.ToTime(),
		UpdatedAt:   do.UpdatedAt.ToTime(),
	}
}

func toPluginDO(p *domain.Plugin) *PluginDO {
	return &PluginDO{
		ID:          p.ID,
		UserID:      p.UserID,
		Name:        p.Name,
		Description: p.Description,
		Type:        int8(p.Type),
		Visibility:  int8(p.Visibility),
		PublishedAt: database.NewTimestamp(p.PublishedAt),
		Version:     p.Version,
		CreatedAt:   database.NewTimestamp(p.CreatedAt),
		UpdatedAt:   database.NewTimestamp(p.UpdatedAt),
	}
}

func toPluginVersionDO(pv *domain.PluginVersion) *PluginVersionDO {
	return &PluginVersionDO{
		ID:            pv.ID,
		PluginID:      pv.PluginID,
		VersionNumber: pv.VersionNumber,
		Content:       pv.Content,
		Version:       pv.Version,
		CreatedAt:     database.NewTimestamp(pv.CreatedAt),
		UpdatedAt:     database.NewTimestamp(pv.UpdatedAt),
	}
}
