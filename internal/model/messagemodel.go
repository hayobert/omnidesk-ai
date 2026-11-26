package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// MessageModel maps to the public.messages table.
type MessageModel struct {
	ID              uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	ConversationID  uuid.UUID       `gorm:"column:conversation_id;type:uuid;not null" json:"conversation_id"`
	SenderType      string          `gorm:"column:sender_type;type:varchar(20);not null" json:"sender_type"`
	SenderID        *uuid.UUID      `gorm:"column:sender_id;type:uuid" json:"sender_id"`
	MessageType     string          `gorm:"column:message_type;type:varchar(20);not null" json:"message_type"`
	Content         *string         `gorm:"column:content;type:text" json:"content"`
	Metadata        json.RawMessage `gorm:"column:metadata;type:jsonb;not null" json:"metadata"`
	ClientMessageID *string         `gorm:"column:client_message_id;type:varchar(128)" json:"client_message_id"`
	SequenceNo      int64           `gorm:"column:sequence_no;type:bigint;not null" json:"sequence_no"`
	Status          string          `gorm:"column:status;type:varchar(20);not null" json:"status"`
	CreatedAt       time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (MessageModel) TableName() string { return "messages" }

// MessageModelColumns 定义 MessageModel 的列名，避免手写字符串。
var MessageModelCol = struct {
	ID              string
	TenantID        string
	ConversationID  string
	SenderType      string
	SenderID        string
	MessageType     string
	Content         string
	Metadata        string
	ClientMessageID string
	SequenceNo      string
	Status          string
	CreatedAt       string
}{
	ID:              "id",
	TenantID:        "tenant_id",
	ConversationID:  "conversation_id",
	SenderType:      "sender_type",
	SenderID:        "sender_id",
	MessageType:     "message_type",
	Content:         "content",
	Metadata:        "metadata",
	ClientMessageID: "client_message_id",
	SequenceNo:      "sequence_no",
	Status:          "status",
	CreatedAt:       "created_at",
}

// NewMessageModel 构造 MessageModel 的零值实例。
func NewMessageModel() *MessageModel { return &MessageModel{} }
