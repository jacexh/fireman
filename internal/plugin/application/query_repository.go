package application

import "context"

type QueryRepository interface {
	ListPlugins(ctx context.Context, q *QueryListPlugins) ([]*PluginListItemDTO, int64, error)
	GetPlugin(ctx context.Context, id, userID string) (*PluginDTO, error)
	ListPluginVersions(ctx context.Context, pluginID, userID string) ([]*PluginVersionDTO, error)
}
