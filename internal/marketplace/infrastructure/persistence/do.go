package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type InstallationDO struct {
	ID           string             `xorm:"id pk"`
	UserID       string             `xorm:"user_id"`
	ResourceType int8               `xorm:"resource_type"`
	ResourceID   string             `xorm:"resource_id"`
	VersionID    string             `xorm:"version_id"`
	Version      int                `xorm:"version"`
	CreatedAt    database.Timestamp `xorm:"created_at"`
	UpdatedAt    database.Timestamp `xorm:"updated_at"`
	DeletedAt    database.Timestamp `xorm:"deleted_at"`
}

func (InstallationDO) TableName() string { return "installation" }
