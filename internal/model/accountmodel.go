package model

import (
	"time"

	"github.com/google/uuid"
)

// AccountModel maps to the public.accounts table.
// 一个自然人账号可以加入多个工作空间；空间内成员仍使用 users.id。
type AccountModel struct {
	ID           uuid.UUID `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	Email        string    `gorm:"column:email;type:citext;not null;uniqueIndex" json:"email"`
	PasswordHash string    `gorm:"column:password_hash;type:text;not null" json:"-"`
	DisplayName  string    `gorm:"column:display_name;type:varchar(128);not null" json:"display_name"`
	Avatar       string    `gorm:"column:avatar;type:text" json:"avatar"`
	Status       string    `gorm:"column:status;type:varchar(20);not null;default:active" json:"status"`
	CreatedAt    time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt    time.Time `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (AccountModel) TableName() string { return "accounts" }
