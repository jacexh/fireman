package application

import (
	"time"

	"github.com/jacexh/fireman/internal/task/domain"
)

type Commands struct {
	CreateTask *CommandCreateTaskHandler
	StartTask  *CommandStartTaskHandler
	DeleteTask *CommandDeleteTaskHandler
	PauseTask  *CommandPauseTaskHandler
	ResumeTask *CommandResumeTaskHandler
	StopTask   *CommandStopTaskHandler
}

type Queries struct {
	ListTasks    *QueryListTasksHandler
	GetTask      *QueryGetTaskHandler
	ListMessages *QueryListMessagesHandler
}

type Application struct {
	Commands Commands
	Queries  Queries
}

func NewApplication(
	repo domain.Repository,
	msgRepo domain.MessageRepository,
	qr QueryRepository,
	defaultExpiry time.Duration,
	orch Orchestrator,
	bootstrap BootstrapFetcher,
) *Application {
	return &Application{
		Commands: Commands{
			CreateTask: &CommandCreateTaskHandler{repo: repo, expiresIn: defaultExpiry},
			StartTask:  &CommandStartTaskHandler{repo: repo, orch: orch, bootstrap: bootstrap},
			DeleteTask: &CommandDeleteTaskHandler{repo: repo, orch: orch},
			PauseTask:  &CommandPauseTaskHandler{repo: repo, orch: orch},
			ResumeTask: &CommandResumeTaskHandler{repo: repo, orch: orch, bootstrap: bootstrap},
			StopTask:   &CommandStopTaskHandler{repo: repo, orch: orch},
		},
		Queries: Queries{
			ListTasks:    &QueryListTasksHandler{qr: qr},
			GetTask:      &QueryGetTaskHandler{qr: qr},
			ListMessages: &QueryListMessagesHandler{qr: qr},
		},
	}
}
