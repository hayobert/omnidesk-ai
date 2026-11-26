package model

import (
	"time"

	"github.com/google/uuid"
)

// UserModel maps to the public.users table.
type UserModel struct {
	ID           uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	AccountID    *uuid.UUID `gorm:"column:account_id;type:uuid" json:"account_id,omitempty"`
	Email        string     `gorm:"column:email;type:citext;not null" json:"email"`
	PasswordHash string     `gorm:"column:password_hash;type:text;not null" json:"-"`
	DisplayName  string     `gorm:"column:display_name;type:varchar(128);not null" json:"display_name"`
	Avatar       string     `gorm:"column:avatar;type:text" json:"avatar"`
	Status       string     `gorm:"column:status;type:varchar(20);not null" json:"status"`
	LastLoginAt  *time.Time `gorm:"column:last_login_at;type:timestamptz" json:"last_login_at"`
	CreatedAt    time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt    time.Time  `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (UserModel) TableName() string { return "users" }

// UserModelColumns 定义 UserModel 的列名，避免手写字符串。
var UserModelCol = struct {
	ID           string
	TenantID     string
	Email        string
	PasswordHash string
	DisplayName  string
	Status       string
	LastLoginAt  string
	CreatedAt    string
	UpdatedAt    string
}{
	ID:           "id",
	TenantID:     "tenant_id",
	Email:        "email",
	PasswordHash: "password_hash",
	DisplayName:  "display_name",
	Status:       "status",
	LastLoginAt:  "last_login_at",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewUserModel 构造 UserModel 的零值实例。
func NewUserModel() *UserModel { return &UserModel{} }
