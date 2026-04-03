package persistence

import (
	"github.com/go-jimu/components/mediator"

	"github.com/jacexh/fireman/internal/agent/domain"
	"github.com/jacexh/fireman/internal/pkg/database"
)

func toAgentEntity(do *AgentDO) *domain.Agent {
	return &domain.Agent{
		ID:          do.ID,
		UserID:      do.UserID,
		Name:        do.Name,
		Description: do.Description,
		Icon:        do.Icon,
		Visibility:  domain.Visibility(do.Visibility),
		PublishedAt: do.PublishedAt.ToTime(),
		Events:      mediator.NewEventCollection(),
		Version:     do.Version,
		CreatedAt:   do.CreatedAt.ToTime(),
		UpdatedAt:   do.UpdatedAt.ToTime(),
	}
}

func toAgentDO(a *domain.Agent) *AgentDO {
	return &AgentDO{
		ID:          a.ID,
		UserID:      a.UserID,
		Name:        a.Name,
		Description: a.Description,
		Icon:        a.Icon,
		Visibility:  int8(a.Visibility),
		PublishedAt: database.NewTimestamp(a.PublishedAt),
		Version:     a.Version,
		CreatedAt:   database.NewTimestamp(a.CreatedAt),
		UpdatedAt:   database.NewTimestamp(a.UpdatedAt),
	}
}

func toAgentVersionDO(av *domain.AgentVersion) *AgentVersionDO {
	return &AgentVersionDO{
		ID:            av.ID,
		AgentID:       av.AgentID,
		VersionNumber: av.VersionNumber,
		SystemPrompt:  av.SystemPrompt,
		Version:       av.Version,
		CreatedAt:     database.NewTimestamp(av.CreatedAt),
		UpdatedAt:     database.NewTimestamp(av.UpdatedAt),
	}
}
