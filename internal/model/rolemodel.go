package model

import (
	"time"

	"github.com/google/uuid"
)

// RoleModel maps to the public.roles table.
type RoleModel struct {
	ID          uuid.UUID `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Code        string    `gorm:"column:code;type:varchar(64);not null" json:"code"`
	Name        string    `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Description *string   `gorm:"column:description;type:text" json:"description"`
	IsSystem    bool      `gorm:"column:is_system;type:boolean;not null" json:"is_system"`
	CreatedAt   time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (RoleModel) TableName() string { return "roles" }

// RoleModelColumns 定义 RoleModel 的列名，避免手写字符串。
var RoleModelCol = struct {
	ID          string
	TenantID    string
	Code        string
	Name        string
	Description string
	IsSystem    string
	CreatedAt   string
}{
	ID:          "id",
	TenantID:    "tenant_id",
	Code:        "code",
	Name:        "name",
	Description: "description",
	IsSystem:    "is_system",
	CreatedAt:   "created_at",
}

// NewRoleModel 构造 RoleModel 的零值实例。
func NewRoleModel() *RoleModel { return &RoleModel{} }
