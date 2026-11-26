package model

import (
	"time"

	"github.com/google/uuid"
)

// KnowledgeIndexJobModel 对应 knowledge_index_jobs 表的持久化模型。
type KnowledgeIndexJobModel struct {
	ID              uuid.UUID  `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID        uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	KnowledgeBaseID uuid.UUID  `gorm:"column:knowledge_base_id;type:uuid;not null" json:"knowledge_base_id"`
	DocumentID      uuid.UUID  `gorm:"column:document_id;type:uuid;not null" json:"document_id"`
	Status          string     `gorm:"column:status;type:varchar(20);not null" json:"status"`
	Attempts        int32      `gorm:"column:attempts;not null" json:"attempts"`
	AvailableAt     time.Time  `gorm:"column:available_at;not null" json:"available_at"`
	LockedAt        *time.Time `gorm:"column:locked_at" json:"locked_at,omitempty"`
	LastError       *string    `gorm:"column:last_error;type:text" json:"last_error,omitempty"`
	StartedAt       *time.Time `gorm:"column:started_at" json:"started_at,omitempty"`
	CompletedAt     *time.Time `gorm:"column:completed_at" json:"completed_at,omitempty"`
	CreatedAt       time.Time  `gorm:"column:created_at;not null" json:"created_at"`
}

func (KnowledgeIndexJobModel) TableName() string { return "knowledge_index_jobs" }

// KnowledgeIndexJobModelColumns 定义 KnowledgeIndexJobModel 的列名，避免手写字符串。
var KnowledgeIndexJobModelCol = struct {
	ID              string
	TenantID        string
	KnowledgeBaseID string
	DocumentID      string
	Status          string
	Attempts        string
	AvailableAt     string
	LockedAt        string
	LastError       string
	StartedAt       string
	CompletedAt     string
	CreatedAt       string
}{
	ID:              "id",
	TenantID:        "tenant_id",
	KnowledgeBaseID: "knowledge_base_id",
	DocumentID:      "document_id",
	Status:          "status",
	Attempts:        "attempts",
	AvailableAt:     "available_at",
	LockedAt:        "locked_at",
	LastError:       "last_error",
	StartedAt:       "started_at",
	CompletedAt:     "completed_at",
	CreatedAt:       "created_at",
}

// NewKnowledgeIndexJobModel 构造 KnowledgeIndexJobModel 的零值实例。
func NewKnowledgeIndexJobModel() *KnowledgeIndexJobModel { return &KnowledgeIndexJobModel{} }
