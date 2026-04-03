package application

import "context"

type QueryRepository interface {
	ListMarketplacePlugins(ctx context.Context, q *QueryListMarketplacePlugins) ([]*MarketplacePluginDTO, int64, error)
	GetMarketplacePlugin(ctx context.Context, pluginID, userID string) (*MarketplacePluginDetailDTO, error)
	ListMarketplaceAgents(ctx context.Context, q *QueryListMarketplaceAgents) ([]*MarketplaceAgentDTO, int64, error)
	GetMarketplaceAgent(ctx context.Context, agentID, userID string) (*MarketplaceAgentDetailDTO, error)
}

// ResourceValidator validates cross-context resource existence and visibility.
// Implementation queries plugin/agent tables (cross-context per ADR-011).
type ResourceValidator interface {
	ValidatePluginInstall(ctx context.Context, pluginID, versionID string) error
	ValidateAgentInstall(ctx context.Context, agentID, versionID string) error
}
