package model

import (
	"time"

	"github.com/google/uuid"
)

// SupportTeamModel 对应 support_teams 表的持久化模型。
type SupportTeamModel struct {
	ID          uuid.UUID `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID    uuid.UUID `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Name        string    `gorm:"column:name;type:varchar(120);not null" json:"name"`
	Description *string   `gorm:"column:description" json:"description"`
	IsDefault   bool      `gorm:"column:is_default;not null" json:"is_default"`
	CreatedAt   time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt   time.Time `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (SupportTeamModel) TableName() string { return "support_teams" }

// SupportTeamModelColumns 定义 SupportTeamModel 的列名，避免手写字符串。
var SupportTeamModelCol = struct {
	ID          string
	TenantID    string
	Name        string
	Description string
	IsDefault   string
	CreatedAt   string
	UpdatedAt   string
}{
	ID:          "id",
	TenantID:    "tenant_id",
	Name:        "name",
	Description: "description",
	IsDefault:   "is_default",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewSupportTeamModel 构造 SupportTeamModel 的零值实例。
func NewSupportTeamModel() *SupportTeamModel { return &SupportTeamModel{} }
