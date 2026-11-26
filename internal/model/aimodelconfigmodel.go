package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AIModelConfigModel maps to the public.ai_model_configs table.
type AIModelConfigModel struct {
	ID                   uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID             uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Provider             string          `gorm:"column:provider;type:varchar(64);not null" json:"provider"`
	ModelName            string          `gorm:"column:model_name;type:varchar(128);not null" json:"model_name"`
	Purpose              string          `gorm:"column:purpose;type:varchar(32);not null" json:"purpose"`
	EncryptedCredentials []byte          `gorm:"column:encrypted_credentials;type:bytea" json:"-"`
	BaseURL              *string         `gorm:"column:base_url;type:text" json:"base_url"`
	Config               json.RawMessage `gorm:"column:config;type:jsonb;not null" json:"config"`
	IsDefault            bool            `gorm:"column:is_default;type:boolean;not null" json:"is_default"`
	Status               string          `gorm:"column:status;type:varchar(20);not null" json:"status"`
	CreatedAt            time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt            time.Time       `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (AIModelConfigModel) TableName() string { return "ai_model_configs" }

// AIModelConfigModelColumns 定义 AIModelConfigModel 的列名，避免手写字符串。
var AIModelConfigModelCol = struct {
	ID                   string
	TenantID             string
	Provider             string
	ModelName            string
	Purpose              string
	EncryptedCredentials string
	BaseURL              string
	Config               string
	IsDefault            string
	Status               string
	CreatedAt            string
	UpdatedAt            string
}{
	ID:                   "id",
	TenantID:             "tenant_id",
	Provider:             "provider",
	ModelName:            "model_name",
	Purpose:              "purpose",
	EncryptedCredentials: "encrypted_credentials",
	BaseURL:              "base_url",
	Config:               "config",
	IsDefault:            "is_default",
	Status:               "status",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
}

// NewAIModelConfigModel 构造 AIModelConfigModel 的零值实例。
func NewAIModelConfigModel() *AIModelConfigModel { return &AIModelConfigModel{} }
