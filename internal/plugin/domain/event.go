package domain

import "github.com/go-jimu/components/mediator"

const EventKindPluginPublished mediator.EventKind = "plugin.published"

type EventPluginPublished struct {
	ID     string
	UserID string
	Name   string
	Type   PluginType
}

func (e EventPluginPublished) Kind() mediator.EventKind { return EventKindPluginPublished }
