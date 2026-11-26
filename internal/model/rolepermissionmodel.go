package model

import (
	"time"

	"github.com/google/uuid"
)

// RolePermissionModel maps to the public.role_permissions table.
type RolePermissionModel struct {
	TenantID     uuid.UUID `gorm:"column:tenant_id;type:uuid;primaryKey;not null" json:"tenant_id"`
	RoleID       uuid.UUID `gorm:"column:role_id;type:uuid;primaryKey;not null" json:"role_id"`
	PermissionID uuid.UUID `gorm:"column:permission_id;type:uuid;primaryKey;not null" json:"permission_id"`
	CreatedAt    time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (RolePermissionModel) TableName() string { return "role_permissions" }

// RolePermissionModelColumns 定义 RolePermissionModel 的列名，避免手写字符串。
var RolePermissionModelCol = struct {
	TenantID     string
	RoleID       string
	PermissionID string
	CreatedAt    string
}{
	TenantID:     "tenant_id",
	RoleID:       "role_id",
	PermissionID: "permission_id",
	CreatedAt:    "created_at",
}

// NewRolePermissionModel 构造 RolePermissionModel 的零值实例。
func NewRolePermissionModel() *RolePermissionModel { return &RolePermissionModel{} }
