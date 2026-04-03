package application

import (
	"time"

	"github.com/jacexh/fireman/internal/task/domain"
)

type Commands struct {
	CreateTask *CommandCreateTaskHandler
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
) *Application {
	return &Application{
		Commands: Commands{
			CreateTask: &CommandCreateTaskHandler{repo: repo, expiresIn: defaultExpiry},
			DeleteTask: &CommandDeleteTaskHandler{repo: repo},
			PauseTask:  &CommandPauseTaskHandler{repo: repo},
			ResumeTask: &CommandResumeTaskHandler{repo: repo},
			StopTask:   &CommandStopTaskHandler{repo: repo},
		},
		Queries: Queries{
			ListTasks:    &QueryListTasksHandler{qr: qr},
			GetTask:      &QueryGetTaskHandler{qr: qr},
			ListMessages: &QueryListMessagesHandler{qr: qr},
		},
	}
}
