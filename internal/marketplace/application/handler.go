package application

import (
	"context"
	"errors"

	"github.com/samber/oops"

	"github.com/jacexh/fireman/internal/marketplace/domain"
)

// ─── Command Handlers ───

type CommandInstallPluginHandler struct {
	repo      domain.Repository
	validator ResourceValidator
}

func (h *CommandInstallPluginHandler) Handle(ctx context.Context, cmd *CommandInstallPlugin) error {
	if err := h.validator.ValidatePluginInstall(ctx, cmd.PluginID, cmd.PluginVersionID); err != nil {
		return err
	}

	existing, err := h.repo.GetByUserAndResource(ctx, cmd.UserID, domain.ResourceTypePlugin, cmd.PluginID)
	if err != nil {
		if !errors.Is(err, domain.ErrInstallationNotFound) {
			return oops.Wrap(err)
		}
		// Not found — create new installation
		inst, err := domain.NewInstallation(cmd.UserID, domain.ResourceTypePlugin, cmd.PluginID, cmd.PluginVersionID)
		if err != nil {
			return err
		}
		if err = h.repo.Save(ctx, inst); err != nil {
			return oops.Wrap(err)
		}
		return nil
	}

	// Found — upgrade
	if err = existing.Upgrade(cmd.PluginVersionID); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, existing); err != nil {
		return oops.Wrap(err)
	}
	return nil
}

type CommandUninstallPluginHandler struct {
	repo domain.Repository
}

func (h *CommandUninstallPluginHandler) Handle(ctx context.Context, cmd *CommandUninstallPlugin) error {
	existing, err := h.repo.GetByUserAndResource(ctx, cmd.UserID, domain.ResourceTypePlugin, cmd.PluginID)
	if err != nil {
		return err
	}
	return h.repo.Delete(ctx, existing.ID)
}

type CommandInstallAgentHandler struct {
	repo      domain.Repository
	validator ResourceValidator
}

func (h *CommandInstallAgentHandler) Handle(ctx context.Context, cmd *CommandInstallAgent) error {
	if err := h.validator.ValidateAgentInstall(ctx, cmd.AgentID, cmd.AgentVersionID); err != nil {
		return err
	}

	existing, err := h.repo.GetByUserAndResource(ctx, cmd.UserID, domain.ResourceTypeAgent, cmd.AgentID)
	if err != nil {
		if !errors.Is(err, domain.ErrInstallationNotFound) {
			return oops.Wrap(err)
		}
		inst, err := domain.NewInstallation(cmd.UserID, domain.ResourceTypeAgent, cmd.AgentID, cmd.AgentVersionID)
		if err != nil {
			return err
		}
		if err = h.repo.Save(ctx, inst); err != nil {
			return oops.Wrap(err)
		}
		return nil
	}

	if err = existing.Upgrade(cmd.AgentVersionID); err != nil {
		return err
	}
	if err = h.repo.Save(ctx, existing); err != nil {
		return oops.Wrap(err)
	}
	return nil
}

type CommandUninstallAgentHandler struct {
	repo domain.Repository
}

func (h *CommandUninstallAgentHandler) Handle(ctx context.Context, cmd *CommandUninstallAgent) error {
	existing, err := h.repo.GetByUserAndResource(ctx, cmd.UserID, domain.ResourceTypeAgent, cmd.AgentID)
	if err != nil {
		return err
	}
	return h.repo.Delete(ctx, existing.ID)
}

// ─── Query Handlers ───

type QueryListMarketplacePluginsHandler struct {
	qr QueryRepository
}

func (h *QueryListMarketplacePluginsHandler) Handle(ctx context.Context, q *QueryListMarketplacePlugins) ([]*MarketplacePluginDTO, int64, error) {
	return h.qr.ListMarketplacePlugins(ctx, q)
}

type QueryGetMarketplacePluginHandler struct {
	qr QueryRepository
}

func (h *QueryGetMarketplacePluginHandler) Handle(ctx context.Context, pluginID, userID string) (*MarketplacePluginDetailDTO, error) {
	return h.qr.GetMarketplacePlugin(ctx, pluginID, userID)
}

type QueryListMarketplaceAgentsHandler struct {
	qr QueryRepository
}

func (h *QueryListMarketplaceAgentsHandler) Handle(ctx context.Context, q *QueryListMarketplaceAgents) ([]*MarketplaceAgentDTO, int64, error) {
	return h.qr.ListMarketplaceAgents(ctx, q)
}

type QueryGetMarketplaceAgentHandler struct {
	qr QueryRepository
}

func (h *QueryGetMarketplaceAgentHandler) Handle(ctx context.Context, agentID, userID string) (*MarketplaceAgentDetailDTO, error) {
	return h.qr.GetMarketplaceAgent(ctx, agentID, userID)
}
