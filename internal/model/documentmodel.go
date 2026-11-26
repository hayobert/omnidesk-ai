package model

import (
	"time"

	"github.com/google/uuid"
)

// DocumentModel maps to the public.documents table.
type DocumentModel struct {
	ID              uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	KnowledgeBaseID uuid.UUID  `gorm:"column:knowledge_base_id;type:uuid;not null" json:"knowledge_base_id"`
	Filename        string     `gorm:"column:filename;type:varchar(255);not null" json:"filename"`
	StorageKey      string     `gorm:"column:storage_key;type:text;not null" json:"-"`
	ExtractedText   *string    `gorm:"column:extracted_text;type:text" json:"-"`
	MimeType        string     `gorm:"column:mime_type;type:varchar(128);not null" json:"mime_type"`
	FileSize        int64      `gorm:"column:file_size;type:bigint;not null" json:"file_size"`
	ChecksumSha256  *string    `gorm:"column:checksum_sha256;type:char(64)" json:"checksum_sha256"`
	Status          string     `gorm:"column:status;type:varchar(20);not null" json:"status"`
	ErrorMessage    *string    `gorm:"column:error_message;type:text" json:"error_message"`
	Version         int32      `gorm:"column:version;type:integer;not null" json:"version"`
	CreatedAt       time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time  `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt       *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"deleted_at"`
}

func (DocumentModel) TableName() string { return "documents" }

// DocumentModelColumns 定义 DocumentModel 的列名，避免手写字符串。
var DocumentModelCol = struct {
	ID              string
	TenantID        string
	KnowledgeBaseID string
	Filename        string
	StorageKey      string
	ExtractedText   string
	MimeType        string
	FileSize        string
	ChecksumSha256  string
	Status          string
	ErrorMessage    string
	Version         string
	CreatedAt       string
	UpdatedAt       string
	DeletedAt       string
}{
	ID:              "id",
	TenantID:        "tenant_id",
	KnowledgeBaseID: "knowledge_base_id",
	Filename:        "filename",
	StorageKey:      "storage_key",
	ExtractedText:   "extracted_text",
	MimeType:        "mime_type",
	FileSize:        "file_size",
	ChecksumSha256:  "checksum_sha256",
	Status:          "status",
	ErrorMessage:    "error_message",
	Version:         "version",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	DeletedAt:       "deleted_at",
}

// NewDocumentModel 构造 DocumentModel 的零值实例。
func NewDocumentModel() *DocumentModel { return &DocumentModel{} }
