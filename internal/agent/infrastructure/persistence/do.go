package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type AgentDO struct {
	ID          string             `xorm:"id pk"`
	UserID      string             `xorm:"user_id"`
	Name        string             `xorm:"name"`
	Description string             `xorm:"description"`
	Icon        string             `xorm:"icon"`
	Visibility  int8               `xorm:"visibility"`
	PublishedAt database.Timestamp `xorm:"published_at"`
	Version     int                `xorm:"version"`
	CreatedAt   database.Timestamp `xorm:"created_at"`
	UpdatedAt   database.Timestamp `xorm:"updated_at"`
	DeletedAt   database.Timestamp `xorm:"deleted_at"`
}

func (AgentDO) TableName() string { return "agent" }

type AgentVersionDO struct {
	ID            string             `xorm:"id pk"`
	AgentID       string             `xorm:"agent_id"`
	VersionNumber int                `xorm:"version_number"`
	SystemPrompt  string             `xorm:"system_prompt"`
	Version       int                `xorm:"version"`
	CreatedAt     database.Timestamp `xorm:"created_at"`
	UpdatedAt     database.Timestamp `xorm:"updated_at"`
	DeletedAt     database.Timestamp `xorm:"deleted_at"`
}

func (AgentVersionDO) TableName() string { return "agent_version" }

type AgentVersionPluginDO struct {
	ID              string             `xorm:"id pk"`
	AgentVersionID  string             `xorm:"agent_version_id"`
	PluginVersionID string             `xorm:"plugin_version_id"`
	CreatedAt       database.Timestamp `xorm:"created_at"`
}

func (AgentVersionPluginDO) TableName() string { return "agent_version_plugin" }
