package application

import (
	"context"
	"time"

	"github.com/go-jimu/components/mediator"
	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/plugin/domain"
)

func timeToMilli(t time.Time) int64 {
	if t.IsZero() {
		return 0
	}
	return t.UnixMilli()
}

// ─── Command Handlers ───

type CommandCreatePluginHandler struct {
	repo domain.Repository
}

func (h *CommandCreatePluginHandler) Handle(ctx context.Context, cmd *CommandCreatePlugin) (*PluginDTO, error) {
	p, err := domain.NewPlugin(cmd.UserID, cmd.Name, cmd.Description, cmd.Type)
	if err != nil {
		return nil, err
	}
	if err = h.repo.Save(ctx, p); err != nil {
		return nil, oops.Wrap(err)
	}
	if m := mediator.Default(); m != nil {
		p.Events.Raise(m)
	}
	return &PluginDTO{
		ID:          p.ID,
		UserID:      p.UserID,
		Name:        p.Name,
		Description: p.Description,
		Type:        p.Type,
		Visibility:  p.Visibility,
		PublishedAt: timeToMilli(p.PublishedAt),
		CreatedAt:   timeToMilli(p.CreatedAt),
		UpdatedAt:   timeToMilli(p.UpdatedAt),
	}, nil
}

type CommandUpdatePluginHandler struct {
	repo domain.Repository
}

func (h *CommandUpdatePluginHandler) Handle(ctx context.Context, cmd *CommandUpdatePlugin) error {
	p, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if p.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if err = p.UpdateInfo(cmd.Name, cmd.Description); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, p); err != nil {
		return oops.Wrap(err)
	}
	return nil
}

type CommandDeletePluginHandler struct {
	repo domain.Repository
}

func (h *CommandDeletePluginHandler) Handle(ctx context.Context, cmd *CommandDeletePlugin) error {
	p, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if p.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	return h.repo.Delete(ctx, cmd.ID)
}

type CommandCreatePluginVersionHandler struct {
	repo        domain.Repository
	versionRepo domain.PluginVersionRepository
}

func (h *CommandCreatePluginVersionHandler) Handle(ctx context.Context, cmd *CommandCreatePluginVersion) (*PluginVersionDTO, error) {
	p, err := h.repo.Get(ctx, cmd.PluginID)
	if err != nil {
		return nil, err
	}
	if p.UserID != cmd.UserID {
		return nil, domain.ErrNotOwner
	}
	count, err := h.versionRepo.CountByPluginID(ctx, cmd.PluginID)
	if err != nil {
		return nil, oops.Wrap(err)
	}
	pv, err := domain.NewPluginVersion(cmd.PluginID, count+1, cmd.Content)
	if err != nil {
		return nil, err
	}
	if err = h.versionRepo.Save(ctx, pv); err != nil {
		return nil, oops.Wrap(err)
	}
	return &PluginVersionDTO{
		ID:            pv.ID,
		PluginID:      pv.PluginID,
		VersionNumber: pv.VersionNumber,
		Content:       pv.Content,
		CreatedAt:     timeToMilli(pv.CreatedAt),
	}, nil
}

type CommandUpdateVisibilityHandler struct {
	repo domain.Repository
}

func (h *CommandUpdateVisibilityHandler) Handle(ctx context.Context, cmd *CommandUpdateVisibility) error {
	p, err := h.repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if p.UserID != cmd.UserID {
		return domain.ErrNotOwner
	}
	if cmd.Visibility == domain.VisibilityPublic {
		p.Publish()
	} else {
		p.Unpublish()
	}
	if err = h.repo.Save(ctx, p); err != nil {
		return oops.Wrap(err)
	}
	if m := mediator.Default(); m != nil {
		p.Events.Raise(m)
	}
	return nil
}

// ─── Query Handlers ───

type QueryListPluginsHandler struct {
	qr QueryRepository
}

func (h *QueryListPluginsHandler) Handle(ctx context.Context, q *QueryListPlugins) ([]*PluginListItemDTO, int64, error) {
	return h.qr.ListPlugins(ctx, q)
}

type QueryGetPluginHandler struct {
	qr QueryRepository
}

func (h *QueryGetPluginHandler) Handle(ctx context.Context, id, userID string) (*PluginDTO, error) {
	return h.qr.GetPlugin(ctx, id, userID)
}

type QueryListPluginVersionsHandler struct {
	qr QueryRepository
}

func (h *QueryListPluginVersionsHandler) Handle(ctx context.Context, pluginID, userID string) ([]*PluginVersionDTO, error) {
	return h.qr.ListPluginVersions(ctx, pluginID, userID)
}
