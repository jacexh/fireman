package application

import "github.com/jacexh/fireman/internal/agent/domain"

type Commands struct {
	CreateAgent        *CommandCreateAgentHandler
	UpdateAgent        *CommandUpdateAgentHandler
	DeleteAgent        *CommandDeleteAgentHandler
	CreateAgentVersion *CommandCreateAgentVersionHandler
	UpdateVisibility   *CommandUpdateVisibilityHandler
}

type Queries struct {
	ListAgents        *QueryListAgentsHandler
	GetAgent          *QueryGetAgentHandler
	ListAgentVersions *QueryListAgentVersionsHandler
}

type Application struct {
	Commands Commands
	Queries  Queries
}

func NewApplication(
	repo domain.Repository,
	versionRepo domain.AgentVersionRepository,
	qr QueryRepository,
) *Application {
	return &Application{
		Commands: Commands{
			CreateAgent:        &CommandCreateAgentHandler{repo: repo},
			UpdateAgent:        &CommandUpdateAgentHandler{repo: repo},
			DeleteAgent:        &CommandDeleteAgentHandler{repo: repo},
			CreateAgentVersion: &CommandCreateAgentVersionHandler{repo: repo, versionRepo: versionRepo},
			UpdateVisibility:   &CommandUpdateVisibilityHandler{repo: repo},
		},
		Queries: Queries{
			ListAgents:        &QueryListAgentsHandler{qr: qr},
			GetAgent:          &QueryGetAgentHandler{qr: qr},
			ListAgentVersions: &QueryListAgentVersionsHandler{qr: qr},
		},
	}
}
