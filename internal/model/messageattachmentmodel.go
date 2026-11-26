package model

import (
	"time"

	"github.com/google/uuid"
)

// MessageAttachmentModel maps to the public.message_attachments table.
type MessageAttachmentModel struct {
	ID             uuid.UUID `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	MessageID      uuid.UUID `gorm:"column:message_id;type:uuid;not null" json:"message_id"`
	StorageKey     string    `gorm:"column:storage_key;type:text;not null" json:"storage_key"`
	Filename       string    `gorm:"column:filename;type:varchar(255);not null" json:"filename"`
	MimeType       string    `gorm:"column:mime_type;type:varchar(128);not null" json:"mime_type"`
	FileSize       int64     `gorm:"column:file_size;type:bigint;not null" json:"file_size"`
	ChecksumSha256 *string   `gorm:"column:checksum_sha256;type:char(64)" json:"checksum_sha256"`
	CreatedAt      time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (MessageAttachmentModel) TableName() string { return "message_attachments" }

// MessageAttachmentModelColumns 定义 MessageAttachmentModel 的列名，避免手写字符串。
var MessageAttachmentModelCol = struct {
	ID             string
	TenantID       string
	MessageID      string
	StorageKey     string
	Filename       string
	MimeType       string
	FileSize       string
	ChecksumSha256 string
	CreatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	MessageID:      "message_id",
	StorageKey:     "storage_key",
	Filename:       "filename",
	MimeType:       "mime_type",
	FileSize:       "file_size",
	ChecksumSha256: "checksum_sha256",
	CreatedAt:      "created_at",
}

// NewMessageAttachmentModel 构造 MessageAttachmentModel 的零值实例。
func NewMessageAttachmentModel() *MessageAttachmentModel { return &MessageAttachmentModel{} }
