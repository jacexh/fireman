package domain

type PluginType int8

const (
	PluginTypeSkill   PluginType = 0
	PluginTypeHook    PluginType = 1
	PluginTypeCommand PluginType = 2
	PluginTypeRule    PluginType = 3
)

type Visibility int8

const (
	VisibilityPrivate Visibility = 0
	VisibilityPublic  Visibility = 1
)
