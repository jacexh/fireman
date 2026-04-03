package application

type CommandInstallPlugin struct {
	UserID          string
	PluginID        string
	PluginVersionID string
}

type CommandUninstallPlugin struct {
	UserID   string
	PluginID string
}

type CommandInstallAgent struct {
	UserID         string
	AgentID        string
	AgentVersionID string
}

type CommandUninstallAgent struct {
	UserID  string
	AgentID string
}
