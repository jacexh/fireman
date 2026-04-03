package domain

import (
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/google/uuid"
)

type Task struct {
	ID               string
	UserID           string
	AgentVersionID   string
	Name             string
	Status           Status
	PodName          string
	VolumeName       string
	PluginVersionIDs []string
	ExpiresAt        time.Time
	Events           mediator.EventCollection
	Version          int
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func NewTask(userID, agentVersionID, name string, pluginVersionIDs []string, expiresIn time.Duration) (*Task, error) {
	if name == "" {
		return nil, ErrEmptyName
	}
	if agentVersionID == "" {
		return nil, ErrEmptyAgentVersionID
	}
	now := time.Now()
	t := &Task{
		ID:               uuid.Must(uuid.NewV7()).String(),
		UserID:           userID,
		AgentVersionID:   agentVersionID,
		Name:             name,
		Status:           StatusPending,
		PluginVersionIDs: pluginVersionIDs,
		ExpiresAt:        now.Add(expiresIn),
		Events:           mediator.NewEventCollection(),
		Version:          0,
		CreatedAt:        now,
		UpdatedAt:        now,
	}
	t.Events.Add(EventTaskCreated{
		ID:             t.ID,
		UserID:         t.UserID,
		AgentVersionID: t.AgentVersionID,
	})
	return t, nil
}

func (t *Task) Start(podName, volumeName string) error {
	if t.Status != StatusPending {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusRunning
	t.PodName = podName
	t.VolumeName = volumeName
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Task) Pause() error {
	if t.Status != StatusRunning {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusPaused
	t.PodName = ""
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Task) Resume(podName string) error {
	if t.Status != StatusPaused {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusRunning
	t.PodName = podName
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Task) Stop() error {
	if t.Status != StatusRunning && t.Status != StatusPaused {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusCompleted
	t.PodName = ""
	t.UpdatedAt = time.Now()
	return nil
}

func (t *Task) Expire() error {
	if t.Status == StatusCompleted || t.Status == StatusExpired {
		return ErrInvalidStatusTransition
	}
	t.Status = StatusExpired
	t.PodName = ""
	t.UpdatedAt = time.Now()
	return nil
}
