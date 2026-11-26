package model

import (
	"time"

	"github.com/google/uuid"
)

// RefreshTokenModel maps to the public.refresh_tokens table.
type RefreshTokenModel struct {
	ID         uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	UserID     uuid.UUID  `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	TokenHash  string     `gorm:"column:token_hash;type:text;not null" json:"-"`
	FamilyID   uuid.UUID  `gorm:"column:family_id;type:uuid;not null" json:"family_id"`
	ExpiresAt  time.Time  `gorm:"column:expires_at;type:timestamptz;not null" json:"expires_at"`
	RevokedAt  *time.Time `gorm:"column:revoked_at;type:timestamptz" json:"revoked_at"`
	ReplacedBy *uuid.UUID `gorm:"column:replaced_by;type:uuid" json:"replaced_by"`
	UserAgent  *string    `gorm:"column:user_agent;type:text" json:"user_agent"`
	IPAddress  *string    `gorm:"column:ip_address;type:inet" json:"ip_address"`
	CreatedAt  time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (RefreshTokenModel) TableName() string { return "refresh_tokens" }

// RefreshTokenModelColumns 定义 RefreshTokenModel 的列名，避免手写字符串。
var RefreshTokenModelCol = struct {
	ID         string
	TenantID   string
	UserID     string
	TokenHash  string
	FamilyID   string
	ExpiresAt  string
	RevokedAt  string
	ReplacedBy string
	UserAgent  string
	IPAddress  string
	CreatedAt  string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	UserID:     "user_id",
	TokenHash:  "token_hash",
	FamilyID:   "family_id",
	ExpiresAt:  "expires_at",
	RevokedAt:  "revoked_at",
	ReplacedBy: "replaced_by",
	UserAgent:  "user_agent",
	IPAddress:  "ip_address",
	CreatedAt:  "created_at",
}

// NewRefreshTokenModel 构造 RefreshTokenModel 的零值实例。
func NewRefreshTokenModel() *RefreshTokenModel { return &RefreshTokenModel{} }
