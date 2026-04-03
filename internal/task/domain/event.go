package domain

import "github.com/go-jimu/components/mediator"

const EventKindTaskCreated mediator.EventKind = "task.created"

type EventTaskCreated struct {
	ID             string
	UserID         string
	AgentVersionID string
}

func (e EventTaskCreated) Kind() mediator.EventKind { return EventKindTaskCreated }
