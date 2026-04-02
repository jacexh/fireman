package persistence

import "github.com/jacexh/fireman/internal/pkg/database"

type UserDO struct {
	ID           string             `xorm:"'id' pk"`
	Username     string             `xorm:"'username'"`
	Email        string             `xorm:"'email'"`
	PasswordHash []byte             `xorm:"'password_hash'"`
	Version      int                `xorm:"'version'"`
	CreatedAt    database.Timestamp `xorm:"'created_at'"`
	UpdatedAt    database.Timestamp `xorm:"'updated_at'"`
	DeletedAt    database.Timestamp `xorm:"'deleted_at' deleted"`
}

func (UserDO) TableName() string {
	return "user"
}
