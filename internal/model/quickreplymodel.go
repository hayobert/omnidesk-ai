package model

import (
	"time"

	"github.com/google/uuid"
)

// QuickReplyModel 对应 quick_replies 表的持久化模型。
type QuickReplyModel struct {
	ID         uuid.UUID  `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID   uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Shortcut   string     `gorm:"column:shortcut;type:varchar(64);not null" json:"shortcut"`
	Title      string     `gorm:"column:title;type:varchar(160);not null" json:"title"`
	Content    string     `gorm:"column:content;type:text;not null" json:"content"`
	Visibility string     `gorm:"column:visibility;type:varchar(16);not null" json:"visibility"`
	CreatedBy  uuid.UUID  `gorm:"column:created_by;type:uuid;not null" json:"created_by"`
	UpdatedBy  uuid.UUID  `gorm:"column:updated_by;type:uuid;not null" json:"updated_by"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at;not null" json:"updated_at"`
	ArchivedAt *time.Time `gorm:"column:archived_at" json:"archived_at,omitempty"`
}

func (QuickReplyModel) TableName() string { return "quick_replies" }

// QuickReplyModelColumns 定义 QuickReplyModel 的列名，避免手写字符串。
var QuickReplyModelCol = struct {
	ID         string
	TenantID   string
	Shortcut   string
	Title      string
	Content    string
	Visibility string
	CreatedBy  string
	UpdatedBy  string
	CreatedAt  string
	UpdatedAt  string
	ArchivedAt string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	Shortcut:   "shortcut",
	Title:      "title",
	Content:    "content",
	Visibility: "visibility",
	CreatedBy:  "created_by",
	UpdatedBy:  "updated_by",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	ArchivedAt: "archived_at",
}

// NewQuickReplyModel 构造 QuickReplyModel 的零值实例。
func NewQuickReplyModel() *QuickReplyModel { return &QuickReplyModel{} }
