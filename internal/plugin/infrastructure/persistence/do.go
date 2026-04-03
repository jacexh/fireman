package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type PluginDO struct {
	ID          string             `xorm:"id pk"`
	UserID      string             `xorm:"user_id"`
	Name        string             `xorm:"name"`
	Description string             `xorm:"description"`
	Type        int8               `xorm:"type"`
	Visibility  int8               `xorm:"visibility"`
	PublishedAt database.Timestamp `xorm:"published_at"`
	Version     int                `xorm:"version"`
	CreatedAt   database.Timestamp `xorm:"created_at"`
	UpdatedAt   database.Timestamp `xorm:"updated_at"`
	DeletedAt   database.Timestamp `xorm:"deleted_at"`
}

func (PluginDO) TableName() string { return "plugin" }

type PluginVersionDO struct {
	ID            string             `xorm:"id pk"`
	PluginID      string             `xorm:"plugin_id"`
	VersionNumber int                `xorm:"version_number"`
	Content       string             `xorm:"content"`
	Version       int                `xorm:"version"`
	CreatedAt     database.Timestamp `xorm:"created_at"`
	UpdatedAt     database.Timestamp `xorm:"updated_at"`
	DeletedAt     database.Timestamp `xorm:"deleted_at"`
}

func (PluginVersionDO) TableName() string { return "plugin_version" }
