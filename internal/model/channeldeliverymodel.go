package model

import (
	"time"

	"github.com/google/uuid"
)

// ChannelDeliveryModel 对应 channel_deliveries 表的持久化模型。
type ChannelDeliveryModel struct {
	ID                uuid.UUID  `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID          uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	ChannelID         uuid.UUID  `gorm:"column:channel_id;type:uuid;not null" json:"channel_id"`
	ConversationID    uuid.UUID  `gorm:"column:conversation_id;type:uuid;not null" json:"conversation_id"`
	MessageID         uuid.UUID  `gorm:"column:message_id;type:uuid;not null" json:"message_id"`
	Provider          string     `gorm:"column:provider;type:varchar(32);not null" json:"provider"`
	ProviderMessageID *string    `gorm:"column:provider_message_id;type:varchar(255)" json:"provider_message_id,omitempty"`
	IdempotencyKey    string     `gorm:"column:idempotency_key;type:varchar(255);not null" json:"idempotency_key"`
	Status            string     `gorm:"column:status;type:varchar(20);not null" json:"status"`
	AttemptCount      int32      `gorm:"column:attempt_count;not null" json:"attempt_count"`
	NextAttemptAt     time.Time  `gorm:"column:next_attempt_at;not null" json:"next_attempt_at"`
	LastError         *string    `gorm:"column:last_error;type:text" json:"last_error,omitempty"`
	SentAt            *time.Time `gorm:"column:sent_at" json:"sent_at,omitempty"`
	DeliveredAt       *time.Time `gorm:"column:delivered_at" json:"delivered_at,omitempty"`
	ReadAt            *time.Time `gorm:"column:read_at" json:"read_at,omitempty"`
	CreatedAt         time.Time  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (ChannelDeliveryModel) TableName() string { return "channel_deliveries" }

// ChannelDeliveryModelColumns 定义 ChannelDeliveryModel 的列名，避免手写字符串。
var ChannelDeliveryModelCol = struct {
	ID                string
	TenantID          string
	ChannelID         string
	ConversationID    string
	MessageID         string
	Provider          string
	ProviderMessageID string
	IdempotencyKey    string
	Status            string
	AttemptCount      string
	NextAttemptAt     string
	LastError         string
	SentAt            string
	DeliveredAt       string
	ReadAt            string
	CreatedAt         string
	UpdatedAt         string
}{
	ID:                "id",
	TenantID:          "tenant_id",
	ChannelID:         "channel_id",
	ConversationID:    "conversation_id",
	MessageID:         "message_id",
	Provider:          "provider",
	ProviderMessageID: "provider_message_id",
	IdempotencyKey:    "idempotency_key",
	Status:            "status",
	AttemptCount:      "attempt_count",
	NextAttemptAt:     "next_attempt_at",
	LastError:         "last_error",
	SentAt:            "sent_at",
	DeliveredAt:       "delivered_at",
	ReadAt:            "read_at",
	CreatedAt:         "created_at",
	UpdatedAt:         "updated_at",
}

// NewChannelDeliveryModel 构造 ChannelDeliveryModel 的零值实例。
func NewChannelDeliveryModel() *ChannelDeliveryModel { return &ChannelDeliveryModel{} }
