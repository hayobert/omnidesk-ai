package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ChannelWebhookEventModel 对应 channel_webhook_events 表的持久化模型。
type ChannelWebhookEventModel struct {
	ID              uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID        uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	ChannelID       uuid.UUID       `gorm:"column:channel_id;type:uuid;not null" json:"channel_id"`
	Provider        string          `gorm:"column:provider;type:varchar(32);not null" json:"provider"`
	ProviderEventID string          `gorm:"column:provider_event_id;type:varchar(255);not null" json:"provider_event_id"`
	EventType       string          `gorm:"column:event_type;type:varchar(128);not null" json:"event_type"`
	Payload         json.RawMessage `gorm:"column:payload;type:jsonb;not null" json:"payload"`
	ProcessedAt     *time.Time      `gorm:"column:processed_at" json:"processed_at,omitempty"`
	CreatedAt       time.Time       `gorm:"column:created_at;not null" json:"created_at"`
}

func (ChannelWebhookEventModel) TableName() string { return "channel_webhook_events" }

// ChannelWebhookEventModelColumns 定义 ChannelWebhookEventModel 的列名，避免手写字符串。
var ChannelWebhookEventModelCol = struct {
	ID              string
	TenantID        string
	ChannelID       string
	Provider        string
	ProviderEventID string
	EventType       string
	Payload         string
	ProcessedAt     string
	CreatedAt       string
}{
	ID:              "id",
	TenantID:        "tenant_id",
	ChannelID:       "channel_id",
	Provider:        "provider",
	ProviderEventID: "provider_event_id",
	EventType:       "event_type",
	Payload:         "payload",
	ProcessedAt:     "processed_at",
	CreatedAt:       "created_at",
}

// NewChannelWebhookEventModel 构造 ChannelWebhookEventModel 的零值实例。
func NewChannelWebhookEventModel() *ChannelWebhookEventModel { return &ChannelWebhookEventModel{} }
