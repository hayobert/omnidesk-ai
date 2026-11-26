package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// DocumentChunkModel maps to the public.document_chunks table.
type DocumentChunkModel struct {
	ID                 uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID           uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	KnowledgeBaseID    uuid.UUID       `gorm:"column:knowledge_base_id;type:uuid;not null" json:"knowledge_base_id"`
	DocumentID         uuid.UUID       `gorm:"column:document_id;type:uuid;not null" json:"document_id"`
	ChunkIndex         int32           `gorm:"column:chunk_index;type:integer;not null" json:"chunk_index"`
	Content            string          `gorm:"column:content;type:text;not null" json:"content"`
	Embedding          Vector          `gorm:"column:embedding;type:vector" json:"embedding"`
	EmbeddingModel     *string         `gorm:"column:embedding_model;type:varchar(128)" json:"embedding_model"`
	EmbeddingDimension *int32          `gorm:"column:embedding_dimension;type:integer" json:"embedding_dimension"`
	Metadata           json.RawMessage `gorm:"column:metadata;type:jsonb;not null" json:"metadata"`
	CreatedAt          time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (DocumentChunkModel) TableName() string { return "document_chunks" }

// DocumentChunkModelColumns 定义 DocumentChunkModel 的列名，避免手写字符串。
var DocumentChunkModelCol = struct {
	ID                 string
	TenantID           string
	KnowledgeBaseID    string
	DocumentID         string
	ChunkIndex         string
	Content            string
	Embedding          string
	EmbeddingModel     string
	EmbeddingDimension string
	Metadata           string
	CreatedAt          string
}{
	ID:                 "id",
	TenantID:           "tenant_id",
	KnowledgeBaseID:    "knowledge_base_id",
	DocumentID:         "document_id",
	ChunkIndex:         "chunk_index",
	Content:            "content",
	Embedding:          "embedding",
	EmbeddingModel:     "embedding_model",
	EmbeddingDimension: "embedding_dimension",
	Metadata:           "metadata",
	CreatedAt:          "created_at",
}

// NewDocumentChunkModel 构造 DocumentChunkModel 的零值实例。
func NewDocumentChunkModel() *DocumentChunkModel { return &DocumentChunkModel{} }
