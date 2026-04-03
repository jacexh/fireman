package domain

type Status int8

const (
	StatusPending   Status = 0
	StatusRunning   Status = 1
	StatusPaused    Status = 2
	StatusCompleted Status = 3
	StatusExpired   Status = 4
)

type Role int8

const (
	RoleUser      Role = 0
	RoleAssistant Role = 1
	RoleSystem    Role = 2
)
