package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type TaskDO struct {
	ID             string             `xorm:"id pk"`
	UserID         string             `xorm:"user_id"`
	AgentVersionID string             `xorm:"agent_version_id"`
	Name           string             `xorm:"name"`
	Status         int8               `xorm:"status"`
	PodName        string             `xorm:"pod_name"`
	VolumeName     string             `xorm:"volume_name"`
	ExpiresAt      database.Timestamp `xorm:"expires_at"`
	Version        int                `xorm:"version"`
	CreatedAt      database.Timestamp `xorm:"created_at"`
	UpdatedAt      database.Timestamp `xorm:"updated_at"`
	DeletedAt      database.Timestamp `xorm:"deleted_at"`
}

func (TaskDO) TableName() string { return "task" }

type TaskPluginDO struct {
	ID              string             `xorm:"id pk"`
	TaskID          string             `xorm:"task_id"`
	PluginVersionID string             `xorm:"plugin_version_id"`
	CreatedAt       database.Timestamp `xorm:"created_at"`
}

func (TaskPluginDO) TableName() string { return "task_plugin" }

type MessageDO struct {
	ID        string             `xorm:"id pk"`
	TaskID    string             `xorm:"task_id"`
	Role      int8               `xorm:"role"`
	Content   string             `xorm:"content"`
	Metadata  string             `xorm:"metadata"`
	CreatedAt database.Timestamp `xorm:"created_at"`
}

func (MessageDO) TableName() string { return "message" }
