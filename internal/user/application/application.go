package application

import "github.com/jacexh/fireman/internal/user/domain"

type Application struct {
	Commands Commands
}

type Commands struct {
	Register *CommandRegisterUserHandler
	Login    *CommandLoginHandler
}

func NewApplication(
	repo domain.Repository,
	queryRepo QueryRepository,
	tokenSvc TokenService,
) *Application {
	return &Application{
		Commands: Commands{
			Register: NewCommandRegisterUserHandler(repo, queryRepo, tokenSvc),
			Login:    NewCommandLoginHandler(repo, tokenSvc),
		},
	}
}
