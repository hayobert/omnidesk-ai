package model

import (
	"github.com/google/uuid"
)

// PermissionModel maps to the public.permissions table.
type PermissionModel struct {
	ID          uuid.UUID `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	Code        string    `gorm:"column:code;type:varchar(128);not null" json:"code"`
	Description *string   `gorm:"column:description;type:text" json:"description"`
}

func (PermissionModel) TableName() string { return "permissions" }

// PermissionModelColumns 定义 PermissionModel 的列名，避免手写字符串。
var PermissionModelCol = struct {
	ID          string
	Code        string
	Description string
}{
	ID:          "id",
	Code:        "code",
	Description: "description",
}

// NewPermissionModel 构造 PermissionModel 的零值实例。
func NewPermissionModel() *PermissionModel { return &PermissionModel{} }
