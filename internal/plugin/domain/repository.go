package domain

import "context"

type Repository interface {
	Get(ctx context.Context, id string) (*Plugin, error)
	Save(ctx context.Context, plugin *Plugin) error
	Delete(ctx context.Context, id string) error
}

type PluginVersionRepository interface {
	Save(ctx context.Context, pv *PluginVersion) error
	CountByPluginID(ctx context.Context, pluginID string) (int, error)
}
