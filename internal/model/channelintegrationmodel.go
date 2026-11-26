package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ChannelIntegrationModel 对应 channel_integrations 表的持久化模型。
type ChannelIntegrationModel struct {
	ID                   uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID             uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	ChannelID            uuid.UUID       `gorm:"column:channel_id;type:uuid;not null" json:"channel_id"`
	Provider             string          `gorm:"column:provider;type:varchar(32);not null" json:"provider"`
	ExternalAccountID    *string         `gorm:"column:external_account_id;type:varchar(255)" json:"external_account_id,omitempty"`
	EncryptedCredentials []byte          `gorm:"column:encrypted_credentials;type:bytea;not null" json:"-"`
	WebhookSecretHash    *string         `gorm:"column:webhook_secret_hash;type:char(64)" json:"-"`
	Config               json.RawMessage `gorm:"column:config;type:jsonb;not null" json:"config"`
	Status               string          `gorm:"column:status;type:varchar(20);not null" json:"status"`
	LastWebhookAt        *time.Time      `gorm:"column:last_webhook_at;type:timestamptz" json:"last_webhook_at,omitempty"`
	CreatedAt            time.Time       `gorm:"column:created_at;type:timestamptz;not null" json:"created_at"`
	UpdatedAt            time.Time       `gorm:"column:updated_at;type:timestamptz;not null" json:"updated_at"`
}

func (ChannelIntegrationModel) TableName() string { return "channel_integrations" }

// ChannelIntegrationModelColumns 定义 ChannelIntegrationModel 的列名，避免手写字符串。
var ChannelIntegrationModelCol = struct {
	ID                   string
	TenantID             string
	ChannelID            string
	Provider             string
	ExternalAccountID    string
	EncryptedCredentials string
	WebhookSecretHash    string
	Config               string
	Status               string
	LastWebhookAt        string
	CreatedAt            string
	UpdatedAt            string
}{
	ID:                   "id",
	TenantID:             "tenant_id",
	ChannelID:            "channel_id",
	Provider:             "provider",
	ExternalAccountID:    "external_account_id",
	EncryptedCredentials: "encrypted_credentials",
	WebhookSecretHash:    "webhook_secret_hash",
	Config:               "config",
	Status:               "status",
	LastWebhookAt:        "last_webhook_at",
	CreatedAt:            "created_at",
	UpdatedAt:            "updated_at",
}

// NewChannelIntegrationModel 构造 ChannelIntegrationModel 的零值实例。
func NewChannelIntegrationModel() *ChannelIntegrationModel { return &ChannelIntegrationModel{} }
