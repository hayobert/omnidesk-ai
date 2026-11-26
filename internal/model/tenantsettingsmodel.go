package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// TenantSettingsModel maps to the public.tenant_settings table.
type TenantSettingsModel struct {
	TenantID  uuid.UUID       `gorm:"column:tenant_id;type:uuid;primaryKey;not null" json:"tenant_id"`
	Settings  json.RawMessage `gorm:"column:settings;type:jsonb;not null" json:"settings"`
	CreatedAt time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt time.Time       `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (TenantSettingsModel) TableName() string { return "tenant_settings" }

// TenantSettingsModelColumns 定义 TenantSettingsModel 的列名，避免手写字符串。
var TenantSettingsModelCol = struct {
	TenantID  string
	Settings  string
	CreatedAt string
	UpdatedAt string
}{
	TenantID:  "tenant_id",
	Settings:  "settings",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewTenantSettingsModel 构造 TenantSettingsModel 的零值实例。
func NewTenantSettingsModel() *TenantSettingsModel { return &TenantSettingsModel{} }
