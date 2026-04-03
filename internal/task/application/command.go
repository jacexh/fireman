package application

type CommandStartTask struct {
	ID     string
	UserID string
}

type CommandCreateTask struct {
	UserID           string
	AgentVersionID   string
	Name             string
	PluginVersionIDs []string
}

type CommandDeleteTask struct {
	ID     string
	UserID string
}

type CommandPauseTask struct {
	ID     string
	UserID string
}

type CommandResumeTask struct {
	ID     string
	UserID string
}

type CommandStopTask struct {
	ID     string
	UserID string
}
