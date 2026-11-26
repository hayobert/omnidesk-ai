package model

import (
	"time"

	"github.com/google/uuid"
)

// APIKeyModel maps to the public.api_keys table.
type APIKeyModel struct {
	ID         uuid.UUID   `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID   `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Name       string      `gorm:"column:name;type:varchar(128);not null" json:"name"`
	KeyPrefix  string      `gorm:"column:key_prefix;type:varchar(16);not null" json:"key_prefix"`
	KeyHash    string      `gorm:"column:key_hash;type:text;not null" json:"-"`
	Scopes     StringArray `gorm:"column:scopes;type:text[];not null" json:"scopes"`
	LastUsedAt *time.Time  `gorm:"column:last_used_at;type:timestamptz" json:"last_used_at"`
	ExpiresAt  *time.Time  `gorm:"column:expires_at;type:timestamptz" json:"expires_at"`
	RevokedAt  *time.Time  `gorm:"column:revoked_at;type:timestamptz" json:"revoked_at"`
	CreatedBy  *uuid.UUID  `gorm:"column:created_by;type:uuid" json:"created_by"`
	CreatedAt  time.Time   `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (APIKeyModel) TableName() string { return "api_keys" }

// APIKeyModelColumns 定义 APIKeyModel 的列名，避免手写字符串。
var APIKeyModelCol = struct {
	ID         string
	TenantID   string
	Name       string
	KeyPrefix  string
	KeyHash    string
	Scopes     string
	LastUsedAt string
	ExpiresAt  string
	RevokedAt  string
	CreatedBy  string
	CreatedAt  string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	Name:       "name",
	KeyPrefix:  "key_prefix",
	KeyHash:    "key_hash",
	Scopes:     "scopes",
	LastUsedAt: "last_used_at",
	ExpiresAt:  "expires_at",
	RevokedAt:  "revoked_at",
	CreatedBy:  "created_by",
	CreatedAt:  "created_at",
}

// NewAPIKeyModel 构造 APIKeyModel 的零值实例。
func NewAPIKeyModel() *APIKeyModel { return &APIKeyModel{} }
