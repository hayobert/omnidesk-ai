package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ChannelModel maps to the public.channels table.
type ChannelModel struct {
	ID             uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Name           string          `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Type           string          `gorm:"column:type;type:varchar(32);not null" json:"type"`
	PublicKey      string          `gorm:"column:public_key;type:varchar(128);not null" json:"public_key"`
	AllowedOrigins StringArray     `gorm:"column:allowed_origins;type:text[];not null" json:"allowed_origins"`
	Config         json.RawMessage `gorm:"column:config;type:jsonb;not null" json:"config"`
	Status         string          `gorm:"column:status;type:varchar(20);not null" json:"status"`
	CreatedAt      time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt      time.Time       `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (ChannelModel) TableName() string { return "channels" }

// ChannelModelColumns 定义 ChannelModel 的列名，避免手写字符串。
var ChannelModelCol = struct {
	ID             string
	TenantID       string
	Name           string
	Type           string
	PublicKey      string
	AllowedOrigins string
	Config         string
	Status         string
	CreatedAt      string
	UpdatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	Name:           "name",
	Type:           "type",
	PublicKey:      "public_key",
	AllowedOrigins: "allowed_origins",
	Config:         "config",
	Status:         "status",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewChannelModel 构造 ChannelModel 的零值实例。
func NewChannelModel() *ChannelModel { return &ChannelModel{} }
