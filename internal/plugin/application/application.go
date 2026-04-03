package application

import "github.com/jacexh/fireman/internal/plugin/domain"

type Commands struct {
	CreatePlugin        *CommandCreatePluginHandler
	UpdatePlugin        *CommandUpdatePluginHandler
	DeletePlugin        *CommandDeletePluginHandler
	CreatePluginVersion *CommandCreatePluginVersionHandler
	UpdateVisibility    *CommandUpdateVisibilityHandler
}

type Queries struct {
	ListPlugins        *QueryListPluginsHandler
	GetPlugin          *QueryGetPluginHandler
	ListPluginVersions *QueryListPluginVersionsHandler
}

type Application struct {
	Commands Commands
	Queries  Queries
}

func NewApplication(
	repo domain.Repository,
	versionRepo domain.PluginVersionRepository,
	qr QueryRepository,
) *Application {
	return &Application{
		Commands: Commands{
			CreatePlugin:        &CommandCreatePluginHandler{repo: repo},
			UpdatePlugin:        &CommandUpdatePluginHandler{repo: repo},
			DeletePlugin:        &CommandDeletePluginHandler{repo: repo},
			CreatePluginVersion: &CommandCreatePluginVersionHandler{repo: repo, versionRepo: versionRepo},
			UpdateVisibility:    &CommandUpdateVisibilityHandler{repo: repo},
		},
		Queries: Queries{
			ListPlugins:        &QueryListPluginsHandler{qr: qr},
			GetPlugin:          &QueryGetPluginHandler{qr: qr},
			ListPluginVersions: &QueryListPluginVersionsHandler{qr: qr},
		},
	}
}
