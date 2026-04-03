package application

type TaskDTO struct {
	ID               string
	UserID           string
	AgentVersionID   string
	Name             string
	Status           int8
	PodName          string
	VolumeName       string
	PluginVersionIDs []string
	ExpiresAt        int64
	CreatedAt        int64
	UpdatedAt        int64
}

type TaskListItemDTO struct {
	ID             string
	UserID         string
	AgentVersionID string
	Name           string
	Status         int8
	ExpiresAt      int64
	CreatedAt      int64
	UpdatedAt      int64
}

type MessageDTO struct {
	ID        string
	TaskID    string
	Role      int8
	Content   string
	Metadata  string
	CreatedAt int64
}
