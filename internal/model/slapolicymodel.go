package model

import (
	"time"

	"github.com/google/uuid"
)

// SLAPolicyModel 对应 sla_policies 表的持久化模型。
type SLAPolicyModel struct {
	ID                   uuid.UUID `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID             uuid.UUID `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Name                 string    `gorm:"column:name;type:varchar(120);not null" json:"name"`
	FirstResponseSeconds int       `gorm:"column:first_response_seconds;not null" json:"first_response_seconds"`
	ResolutionSeconds    int       `gorm:"column:resolution_seconds;not null" json:"resolution_seconds"`
	Enabled              bool      `gorm:"column:enabled;not null" json:"enabled"`
	IsDefault            bool      `gorm:"column:is_default;not null" json:"is_default"`
	CreatedAt            time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt            time.Time `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (SLAPolicyModel) TableName() string { return "sla_policies" }

// SLAPolicyModelColumns 定义 SLAPolicyModel 的列名，避免手写字符串。
var SLAPolicyModelCol = struct {
	ID                   string
	TenantID             string
	Name                 string
	FirstResponseSeconds string
	ResolutionSeconds    string
	Enabled              string
	IsDefault            string
	CreatedAt            string
	UpdatedAt            string
}{
	ID:                   "id",
	TenantID:             "tenant_id",
	Name:                 "name",
	FirstResponseSeconds: "first_response_seconds",
	ResolutionSeconds:    "resolution_seconds",
	Enabled:              "enabled",
	IsDefault:            "is_default",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
}

// NewSLAPolicyModel 构造 SLAPolicyModel 的零值实例。
func NewSLAPolicyModel() *SLAPolicyModel { return &SLAPolicyModel{} }
