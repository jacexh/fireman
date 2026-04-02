package application

import "github.com/jacexh/fireman/internal/envvar/domain"

type Application struct {
	Commands Commands
	Queries  Queries
}

type Commands struct {
	Create *CommandCreateEnvVarHandler
	Update *CommandUpdateEnvVarHandler
	Delete *CommandDeleteEnvVarHandler
}

type Queries struct {
	List *QueryListEnvVarsHandler
}

func NewApplication(repo domain.Repository, qr QueryRepository) *Application {
	return &Application{
		Commands: Commands{
			Create: NewCommandCreateEnvVarHandler(repo, qr),
			Update: NewCommandUpdateEnvVarHandler(repo),
			Delete: NewCommandDeleteEnvVarHandler(repo),
		},
		Queries: Queries{
			List: NewQueryListEnvVarsHandler(qr),
		},
	}
}
