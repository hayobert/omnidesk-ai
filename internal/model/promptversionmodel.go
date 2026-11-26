package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// PromptVersionModel maps to the public.prompt_versions table.
type PromptVersionModel struct {
	ID        uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Name      string          `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Version   int32           `gorm:"column:version;type:integer;not null" json:"version"`
	Content   string          `gorm:"column:content;type:text;not null" json:"content"`
	Variables json.RawMessage `gorm:"column:variables;type:jsonb;not null" json:"variables"`
	Status    string          `gorm:"column:status;type:varchar(20);not null" json:"status"`
	CreatedAt time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (PromptVersionModel) TableName() string { return "prompt_versions" }

// PromptVersionModelColumns 定义 PromptVersionModel 的列名，避免手写字符串。
var PromptVersionModelCol = struct {
	ID        string
	TenantID  string
	Name      string
	Version   string
	Content   string
	Variables string
	Status    string
	CreatedAt string
}{
	ID:        "id",
	TenantID:  "tenant_id",
	Name:      "name",
	Version:   "version",
	Content:   "content",
	Variables: "variables",
	Status:    "status",
	CreatedAt: "created_at",
}

// NewPromptVersionModel 构造 PromptVersionModel 的零值实例。
func NewPromptVersionModel() *PromptVersionModel { return &PromptVersionModel{} }
