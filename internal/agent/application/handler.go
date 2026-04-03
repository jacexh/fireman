package application

import (
	"context"
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/agent/domain"
)

func timeToMilli(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// ─── Command Handlers ───

type CommandCreateAgentHandler struct {
	repo domain.Repository
}

func (h *CommandCreateAgentHandler) Handle(ctx context.Context, cmd *CommandCreateAgent) (*AgentDTO, error) {
	a, err := domain.NewAgent(cmd.UserID, cmd.Name, cmd.Description, cmd.Icon)
	if err != nil {
		return nil, err
	}
	if err = h.repo.Save(ctx, a); err != nil {
		return nil, oops.Wrap(err)
	}
	if m := mediator.Default(); m != nil {
		a.Events.Raise(m)
	}
	return &AgentDTO{
		ID:          a.ID,
		UserID:      a.UserID,
		Name:        a.Name,
		Description: a.Description,
		Icon:        a.Icon,
		Visibility:  a.Visibility,
		PublishedAt: timeToMilli(a.PublishedAt),
		CreatedAt:   timeToMilli(a.CreatedAt),
		UpdatedAt:   timeToMilli(a.UpdatedAt),
	}, nil
}

type CommandUpdateAgentHandler struct {
	repo domain.Repository
}

func (h *CommandUpdateAgentHandler) Handle(ctx context.Context, cmd *CommandUpdateAgent) error {
	a, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if a.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = a.UpdateInfo(cmd.Name, cmd.Description, cmd.Icon); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, a); err != nil {
		return oops.Wrap(err)
	}
	return nil
}

type CommandDeleteAgentHandler struct {
	repo domain.Repository
}

func (h *CommandDeleteAgentHandler) Handle(ctx context.Context, cmd *CommandDeleteAgent) error {
	a, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if a.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	return h.repo.Delete(ctx, cmd.ID)
}

type CommandCreateAgentVersionHandler struct {
	repo        domain.Repository
	versionRepo domain.AgentVersionRepository
}

func (h *CommandCreateAgentVersionHandler) Handle(ctx context.Context, cmd *CommandCreateAgentVersion) (*AgentVersionDTO, error) {
	a, err := h.repo.Get(ctx, cmd.AgentID)
	if err != nil {
		return nil, err
	}
	if a.UserID != cmd.UserID {
		return nil, domain.ErrNotOwner
	}
	count, err := h.versionRepo.CountByAgentID(ctx, cmd.AgentID)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	av, err := domain.NewAgentVersion(cmd.AgentID, count+1, cmd.SystemPrompt, cmd.PluginVersionIDs)
	if err != nil {
		return nil, err
	}
	if err = h.versionRepo.Save(ctx, av); err != nil {
		return nil, oops.Wrap(err)
	}
	return &AgentVersionDTO{
		ID:               av.ID,
		AgentID:          av.AgentID,
		VersionNumber:    av.VersionNumber,
		SystemPrompt:     av.SystemPrompt,
		PluginVersionIDs: av.PluginVersionIDs,
		CreatedAt:        timeToMilli(av.CreatedAt),
	}, nil
}

type CommandUpdateVisibilityHandler struct {
	repo domain.Repository
}

func (h *CommandUpdateVisibilityHandler) Handle(ctx context.Context, cmd *CommandUpdateVisibility) error {
	a, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if a.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if cmd.Visibility == domain.VisibilityPublic {
		a.Publish()
	} else {
		a.Unpublish()
	}
	if err = h.repo.Save(ctx, a); err != nil {
		return oops.Wrap(err)
	}
	if m := mediator.Default(); m != nil {
		a.Events.Raise(m)
	}
	return nil
}

// ─── Query Handlers ───

type QueryListAgentsHandler struct {
	qr QueryRepository
}

func (h *QueryListAgentsHandler) Handle(ctx context.Context, q *QueryListAgents) ([]*AgentListItemDTO, int64, error) {
	return h.qr.ListAgents(ctx, q)
}

type QueryGetAgentHandler struct {
	qr QueryRepository
}

func (h *QueryGetAgentHandler) Handle(ctx context.Context, id, userID string) (*AgentDTO, error) {
	return h.qr.GetAgent(ctx, id, userID)
}

type QueryListAgentVersionsHandler struct {
	qr QueryRepository
}

func (h *QueryListAgentVersionsHandler) Handle(ctx context.Context, agentID, userID string) ([]*AgentVersionDTO, error) {
	return h.qr.ListAgentVersions(ctx, agentID, userID)
}
