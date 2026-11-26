package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// ConversationEventModel maps to the public.conversation_events table.
type ConversationEventModel struct {
	ID             uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	ConversationID uuid.UUID       `gorm:"column:conversation_id;type:uuid;not null" json:"conversation_id"`
	ActorType      string          `gorm:"column:actor_type;type:varchar(20);not null" json:"actor_type"`
	ActorID        *uuid.UUID      `gorm:"column:actor_id;type:uuid" json:"actor_id"`
	EventType      string          `gorm:"column:event_type;type:varchar(64);not null" json:"event_type"`
	Payload        json.RawMessage `gorm:"column:payload;type:jsonb;not null" json:"payload"`
	CreatedAt      time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (ConversationEventModel) TableName() string { return "conversation_events" }

// ConversationEventModelColumns 定义 ConversationEventModel 的列名，避免手写字符串。
var ConversationEventModelCol = struct {
	ID             string
	TenantID       string
	ConversationID string
	ActorType      string
	ActorID        string
	EventType      string
	Payload        string
	CreatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	ConversationID: "conversation_id",
	ActorType:      "actor_type",
	ActorID:        "actor_id",
	EventType:      "event_type",
	Payload:        "payload",
	CreatedAt:      "created_at",
}

// NewConversationEventModel 构造 ConversationEventModel 的零值实例。
func NewConversationEventModel() *ConversationEventModel { return &ConversationEventModel{} }
