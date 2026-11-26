package model

import (
	"time"

	"github.com/google/uuid"
)

// ConversationInternalNoteModel 对应 conversation_internal_notes 表的持久化模型。
type ConversationInternalNoteModel struct {
	ID             uuid.UUID `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID       uuid.UUID `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	ConversationID uuid.UUID `gorm:"column:conversation_id;type:uuid;not null" json:"conversation_id"`
	AuthorID       uuid.UUID `gorm:"column:author_id;type:uuid;not null" json:"author_id"`
	Body           string    `gorm:"column:body;type:text;not null" json:"body"`
	CreatedAt      time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (ConversationInternalNoteModel) TableName() string { return "conversation_internal_notes" }

// ConversationInternalNoteModelColumns 定义 ConversationInternalNoteModel 的列名，避免手写字符串。
var ConversationInternalNoteModelCol = struct {
	ID             string
	TenantID       string
	ConversationID string
	AuthorID       string
	Body           string
	CreatedAt      string
	UpdatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	ConversationID: "conversation_id",
	AuthorID:       "author_id",
	Body:           "body",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewConversationInternalNoteModel 构造 ConversationInternalNoteModel 的零值实例。
func NewConversationInternalNoteModel() *ConversationInternalNoteModel {
	return &ConversationInternalNoteModel{}
}
