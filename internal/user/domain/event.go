package domain

import "github.com/go-jimu/components/mediator"

const (
	EventKindUserRegistered mediator.EventKind = "user.registered"
)

type EventUserRegistered struct {
	ID       string
	Username string
	Email    string
}

func (e EventUserRegistered) Kind() mediator.EventKind { return EventKindUserRegistered }
