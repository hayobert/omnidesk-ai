package model

import (
	"time"

	"github.com/google/uuid"
)

// DocumentVersionModel stores an immutable snapshot of a document revision.
type DocumentVersionModel struct {
	ID             uuid.UUID `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID       uuid.UUID `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	DocumentID     uuid.UUID `gorm:"column:document_id;type:uuid;not null" json:"document_id"`
	Version        int32     `gorm:"column:version;not null" json:"version"`
	Filename       string    `gorm:"column:filename;type:varchar(255);not null" json:"filename"`
	StorageKey     string    `gorm:"column:storage_key;type:text;not null" json:"-"`
	MimeType       string    `gorm:"column:mime_type;type:varchar(128);not null" json:"mime_type"`
	FileSize       int64     `gorm:"column:file_size;not null" json:"file_size"`
	ChecksumSha256 *string   `gorm:"column:checksum_sha256;type:char(64)" json:"checksum_sha256"`
	ExtractedText  *string   `gorm:"column:extracted_text;type:text" json:"-"`
	CreatedAt      time.Time `gorm:"column:created_at;not null" json:"created_at"`
}

func (DocumentVersionModel) TableName() string { return "document_versions" }

// DocumentVersionModelColumns 定义 DocumentVersionModel 的列名，避免手写字符串。
var DocumentVersionModelCol = struct {
	ID             string
	TenantID       string
	DocumentID     string
	Version        string
	Filename       string
	StorageKey     string
	MimeType       string
	FileSize       string
	ChecksumSha256 string
	ExtractedText  string
	CreatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	DocumentID:     "document_id",
	Version:        "version",
	Filename:       "filename",
	StorageKey:     "storage_key",
	MimeType:       "mime_type",
	FileSize:       "file_size",
	ChecksumSha256: "checksum_sha256",
	ExtractedText:  "extracted_text",
	CreatedAt:      "created_at",
}

// NewDocumentVersionModel 构造 DocumentVersionModel 的零值实例。
func NewDocumentVersionModel() *DocumentVersionModel { return &DocumentVersionModel{} }
