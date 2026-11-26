package model

import (
	"time"

	"github.com/google/uuid"
)

// CustomerNoteModel 对应 customer_notes 表的持久化模型。
type CustomerNoteModel struct {
	ID         uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	CustomerID uuid.UUID  `gorm:"column:customer_id;type:uuid;not null" json:"customer_id"`
	AuthorID   uuid.UUID  `gorm:"column:author_id;type:uuid;not null" json:"author_id"`
	Content    string     `gorm:"column:content;type:text;not null" json:"content"`
	CreatedAt  time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt  time.Time  `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt  *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"deleted_at,omitempty"`
}

func (CustomerNoteModel) TableName() string { return "customer_notes" }

// CustomerNoteModelColumns 定义 CustomerNoteModel 的列名，避免手写字符串。
var CustomerNoteModelCol = struct {
	ID         string
	TenantID   string
	CustomerID string
	AuthorID   string
	Content    string
	CreatedAt  string
	UpdatedAt  string
	DeletedAt  string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	CustomerID: "customer_id",
	AuthorID:   "author_id",
	Content:    "content",
	CreatedAt:  "created_at",
	UpdatedAt:  "updated_at",
	DeletedAt:  "deleted_at",
}

// NewCustomerNoteModel 构造 CustomerNoteModel 的零值实例。
func NewCustomerNoteModel() *CustomerNoteModel { return &CustomerNoteModel{} }
