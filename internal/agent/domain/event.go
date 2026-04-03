package domain

import "github.com/go-jimu/components/mediator"

const EventKindAgentPublished mediator.EventKind = "agent.published"

type EventAgentPublished struct {
	ID     string
	UserID string
	Name   string
}

func (e EventAgentPublished) Kind() mediator.EventKind { return EventKindAgentPublished }
