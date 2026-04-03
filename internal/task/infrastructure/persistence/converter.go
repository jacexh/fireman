package persistence

import (
	"github.com/go-jimu/components/mediator"

	"github.com/jacexh/fireman/internal/pkg/database"
	"github.com/jacexh/fireman/internal/task/domain"
)

func toTaskEntity(do *TaskDO, pluginVersionIDs []string) *domain.Task {
	return &domain.Task{
		ID:               do.ID,
		UserID:           do.UserID,
		AgentVersionID:   do.AgentVersionID,
		Name:             do.Name,
		Status:           domain.Status(do.Status),
		PodName:          do.PodName,
		VolumeName:       do.VolumeName,
		PluginVersionIDs: pluginVersionIDs,
		ExpiresAt:        do.ExpiresAt.ToTime(),
		Events:           mediator.NewEventCollection(),
		Version:          do.Version,
		CreatedAt:        do.CreatedAt.ToTime(),
		UpdatedAt:        do.UpdatedAt.ToTime(),
	}
}

func toTaskDO(t *domain.Task) *TaskDO {
	return &TaskDO{
		ID:             t.ID,
		UserID:         t.UserID,
		AgentVersionID: t.AgentVersionID,
		Name:           t.Name,
		Status:         int8(t.Status),
		PodName:        t.PodName,
		VolumeName:     t.VolumeName,
		ExpiresAt:      database.NewTimestamp(t.ExpiresAt),
		Version:        t.Version,
		CreatedAt:      database.NewTimestamp(t.CreatedAt),
		UpdatedAt:      database.NewTimestamp(t.UpdatedAt),
	}
}

func toMessageDO(m *domain.Message) *MessageDO {
	return &MessageDO{
		ID:        m.ID,
		TaskID:    m.TaskID,
		Role:      int8(m.Role),
		Content:   m.Content,
		Metadata:  m.Metadata,
		CreatedAt: database.NewTimestamp(m.CreatedAt),
	}
}
