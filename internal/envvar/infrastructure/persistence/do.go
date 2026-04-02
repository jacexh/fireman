package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type EnvVariableDO struct {
	ID             string             `xorm:"'id' pk"`
	UserID         string             `xorm:"'user_id'"`
	KeyName        string             `xorm:"'key_name'"`
	EncryptedValue string             `xorm:"'encrypted_value'"`
	Scope          int                `xorm:"'scope'"`
	Version        int                `xorm:"'version'"`
	CreatedAt      database.Timestamp `xorm:"'created_at'"`
	UpdatedAt      database.Timestamp `xorm:"'updated_at'"`
	DeletedAt      database.Timestamp `xorm:"'deleted_at' deleted"`
}

func (EnvVariableDO) TableName() string {
	return "env_variable"
}
