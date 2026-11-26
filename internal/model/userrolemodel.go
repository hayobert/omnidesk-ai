package model

import (
	"time"

	"github.com/google/uuid"
)

// UserRoleModel maps to the public.user_roles table.
type UserRoleModel struct {
	TenantID  uuid.UUID `gorm:"column:tenant_id;type:uuid;primaryKey;not null" json:"tenant_id"`
	UserID    uuid.UUID `gorm:"column:user_id;type:uuid;primaryKey;not null" json:"user_id"`
	RoleID    uuid.UUID `gorm:"column:role_id;type:uuid;primaryKey;not null" json:"role_id"`
	CreatedAt time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (UserRoleModel) TableName() string { return "user_roles" }

// UserRoleModelColumns 定义 UserRoleModel 的列名，避免手写字符串。
var UserRoleModelCol = struct {
	TenantID  string
	UserID    string
	RoleID    string
	CreatedAt string
}{
	TenantID:  "tenant_id",
	UserID:    "user_id",
	RoleID:    "role_id",
	CreatedAt: "created_at",
}

// NewUserRoleModel 构造 UserRoleModel 的零值实例。
func NewUserRoleModel() *UserRoleModel { return &UserRoleModel{} }
