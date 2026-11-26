package model

import (
	"time"

	"github.com/google/uuid"
)

// KnowledgeBaseModel maps to the public.knowledge_bases table.
type KnowledgeBaseModel struct {
	ID                 uuid.UUID `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID           uuid.UUID `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Name               string    `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Description        *string   `gorm:"column:description;type:text" json:"description"`
	EmbeddingProvider  *string   `gorm:"column:embedding_provider;type:varchar(64)" json:"embedding_provider"`
	EmbeddingModel     *string   `gorm:"column:embedding_model;type:varchar(128)" json:"embedding_model"`
	EmbeddingDimension *int32    `gorm:"column:embedding_dimension;type:integer" json:"embedding_dimension"`
	Status             string    `gorm:"column:status;type:varchar(20);not null" json:"status"`
	CreatedAt          time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt          time.Time `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (KnowledgeBaseModel) TableName() string { return "knowledge_bases" }

// KnowledgeBaseModelColumns 定义 KnowledgeBaseModel 的列名，避免手写字符串。
var KnowledgeBaseModelCol = struct {
	ID                 string
	TenantID           string
	Name               string
	Description        string
	EmbeddingProvider  string
	EmbeddingModel     string
	EmbeddingDimension string
	Status             string
	CreatedAt          string
	UpdatedAt          string
}{
	ID:                 "id",
	TenantID:           "tenant_id",
	Name:               "name",
	Description:        "description",
	EmbeddingProvider:  "embedding_provider",
	EmbeddingModel:     "embedding_model",
	EmbeddingDimension: "embedding_dimension",
	Status:             "status",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
}

// NewKnowledgeBaseModel 构造 KnowledgeBaseModel 的零值实例。
func NewKnowledgeBaseModel() *KnowledgeBaseModel { return &KnowledgeBaseModel{} }
