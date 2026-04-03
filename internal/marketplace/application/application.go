package application

import "github.com/jacexh/fireman/internal/marketplace/domain"

type Commands struct {
	InstallPlugin   *CommandInstallPluginHandler
	UninstallPlugin *CommandUninstallPluginHandler
	InstallAgent    *CommandInstallAgentHandler
	UninstallAgent  *CommandUninstallAgentHandler
}

type Queries struct {
	ListMarketplacePlugins *QueryListMarketplacePluginsHandler
	GetMarketplacePlugin   *QueryGetMarketplacePluginHandler
	ListMarketplaceAgents  *QueryListMarketplaceAgentsHandler
	GetMarketplaceAgent    *QueryGetMarketplaceAgentHandler
}

type Application struct {
	Commands Commands
	Queries  Queries
}

func NewApplication(repo domain.Repository, qr QueryRepository, validator ResourceValidator) *Application {
	return &Application{
		Commands: Commands{
			InstallPlugin:   &CommandInstallPluginHandler{repo: repo, validator: validator},
			UninstallPlugin: &CommandUninstallPluginHandler{repo: repo},
			InstallAgent:    &CommandInstallAgentHandler{repo: repo, validator: validator},
			UninstallAgent:  &CommandUninstallAgentHandler{repo: repo},
		},
		Queries: Queries{
			ListMarketplacePlugins: &QueryListMarketplacePluginsHandler{qr: qr},
			GetMarketplacePlugin:   &QueryGetMarketplacePluginHandler{qr: qr},
			ListMarketplaceAgents:  &QueryListMarketplaceAgentsHandler{qr: qr},
			GetMarketplaceAgent:    &QueryGetMarketplaceAgentHandler{qr: qr},
		},
	}
}
