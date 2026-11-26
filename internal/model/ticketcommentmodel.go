package model

import (
	"time"

	"github.com/google/uuid"
)

// TicketCommentModel 对应 ticket_comments 表的持久化模型。
type TicketCommentModel struct {
	ID         uuid.UUID  `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID   uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	TicketID   uuid.UUID  `gorm:"column:ticket_id;type:uuid;not null" json:"ticket_id"`
	AuthorType string     `gorm:"column:author_type;type:varchar(20);not null" json:"author_type"`
	AuthorID   *uuid.UUID `gorm:"column:author_id;type:uuid" json:"author_id,omitempty"`
	Body       string     `gorm:"column:body;type:text;not null" json:"body"`
	IsInternal bool       `gorm:"column:is_internal;not null" json:"is_internal"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null" json:"created_at"`
}

func (TicketCommentModel) TableName() string { return "ticket_comments" }

// TicketCommentModelColumns 定义 TicketCommentModel 的列名，避免手写字符串。
var TicketCommentModelCol = struct {
	ID         string
	TenantID   string
	TicketID   string
	AuthorType string
	AuthorID   string
	Body       string
	IsInternal string
	CreatedAt  string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	TicketID:   "ticket_id",
	AuthorType: "author_type",
	AuthorID:   "author_id",
	Body:       "body",
	IsInternal: "is_internal",
	CreatedAt:  "created_at",
}

// NewTicketCommentModel 构造 TicketCommentModel 的零值实例。
func NewTicketCommentModel() *TicketCommentModel { return &TicketCommentModel{} }
