package application

import (
	"context"
	"log/slog"
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/task/domain"
)

func timeToMilli(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// ─── Command Handlers ───

type CommandCreateTaskHandler struct {
	repo      domain.Repository
	expiresIn time.Duration
}

func (h *CommandCreateTaskHandler) Handle(ctx context.Context, cmd *CommandCreateTask) (*TaskDTO, error) {
	t, err := domain.NewTask(cmd.UserID, cmd.AgentVersionID, cmd.Name, cmd.PluginVersionIDs, h.expiresIn)
	if err != nil {
		return nil, err
	}
	if err = h.repo.Save(ctx, t); err != nil {
		return nil, oops.Wrap(err)
	}
	if m := mediator.Default(); m != nil {
		t.Events.Raise(m)
	}
	return &TaskDTO{
		ID:               t.ID,
		UserID:           t.UserID,
		AgentVersionID:   t.AgentVersionID,
		Name:             t.Name,
		Status:           int8(t.Status),
		PodName:          t.PodName,
		VolumeName:       t.VolumeName,
		PluginVersionIDs: t.PluginVersionIDs,
		ExpiresAt:        timeToMilli(t.ExpiresAt),
		CreatedAt:        timeToMilli(t.CreatedAt),
		UpdatedAt:        timeToMilli(t.UpdatedAt),
	}, nil
}

type CommandStartTaskHandler struct {
	repo      domain.Repository
	orch      Orchestrator
	bootstrap BootstrapFetcher
}

func (h *CommandStartTaskHandler) Handle(ctx context.Context, cmd *CommandStartTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}

	data, err := h.bootstrap.FetchBootstrapData(ctx, t.UserID, t.AgentVersionID, t.PluginVersionIDs)
	if err != nil {
		return oops.Wrap(err)
	}

	podName, volumeName, err := h.orch.Provision(ctx, t.ID, data.EnvVars)
	if err != nil {
		return oops.Wrap(err)
	}

	if err = t.Start(podName, volumeName); err != nil {
		h.orch.Cleanup(ctx, t.ID)
		return err
	}

	if err = h.repo.Save(ctx, t); err != nil {
		h.orch.Cleanup(ctx, t.ID)
		return oops.Wrap(err)
	}
	return nil
}

type CommandDeleteTaskHandler struct {
	repo domain.Repository
	orch Orchestrator
}

func (h *CommandDeleteTaskHandler) Handle(ctx context.Context, cmd *CommandDeleteTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = h.repo.Delete(ctx, cmd.ID); err != nil {
		return err
	}
	if err = h.orch.Cleanup(ctx, t.ID); err != nil {
		slog.Error("cleanup failed", slog.Any("error", err), slog.String("task_id", t.ID))
	}
	return nil
}

type CommandPauseTaskHandler struct {
	repo domain.Repository
	orch Orchestrator
}

func (h *CommandPauseTaskHandler) Handle(ctx context.Context, cmd *CommandPauseTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = t.Pause(); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, t); err != nil {
		return oops.Wrap(err)
	}
	if err = h.orch.Deprovision(ctx, t.ID); err != nil {
		slog.Error("deprovision pod failed", slog.Any("error", err), slog.String("task_id", t.ID))
	}
	return nil
}

type CommandResumeTaskHandler struct {
	repo      domain.Repository
	orch      Orchestrator
	bootstrap BootstrapFetcher
}

func (h *CommandResumeTaskHandler) Handle(ctx context.Context, cmd *CommandResumeTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}

	data, err := h.bootstrap.FetchBootstrapData(ctx, t.UserID, t.AgentVersionID, t.PluginVersionIDs)
	if err != nil {
		return oops.Wrap(err)
	}

	podName, err := h.orch.Reprovision(ctx, t.ID, t.VolumeName, data.EnvVars)
	if err != nil {
		return oops.Wrap(err)
	}

	if err = t.Resume(podName); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, t); err != nil {
		return oops.Wrap(err)
	}
	return nil
}

type CommandStopTaskHandler struct {
	repo domain.Repository
	orch Orchestrator
}

func (h *CommandStopTaskHandler) Handle(ctx context.Context, cmd *CommandStopTask) error {
	t, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if t.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = t.Stop(); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, t); err != nil {
		return oops.Wrap(err)
	}
	if err = h.orch.Deprovision(ctx, t.ID); err != nil {
		slog.Error("deprovision pod failed", slog.Any("error", err), slog.String("task_id", t.ID))
	}
	return nil
}

// ─── Query Handlers ───

type QueryListTasksHandler struct {
	qr QueryRepository
}

func (h *QueryListTasksHandler) Handle(ctx context.Context, q *QueryListTasks) ([]*TaskListItemDTO, int64, error) {
	return h.qr.ListTasks(ctx, q)
}

type QueryGetTaskHandler struct {
	qr QueryRepository
}

func (h *QueryGetTaskHandler) Handle(ctx context.Context, id, userID string) (*TaskDTO, error) {
	return h.qr.GetTask(ctx, id, userID)
}

type QueryListMessagesHandler struct {
	qr QueryRepository
}

func (h *QueryListMessagesHandler) Handle(ctx context.Context, taskID, userID string) ([]*MessageDTO, error) {
	return h.qr.ListMessages(ctx, taskID, userID)
}
