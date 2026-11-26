package model

import (
	"time"

	"github.com/google/uuid"
)

// MemberInvitationModel 对应 member_invitations 表的持久化模型。
type MemberInvitationModel struct {
	ID         uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null" json:"id"`
	TenantID   uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	UserID     uuid.UUID  `gorm:"column:user_id;type:uuid;not null" json:"user_id"`
	Email      string     `gorm:"column:email;type:citext;not null" json:"email"`
	TokenHash  string     `gorm:"column:token_hash;type:char(64);not null" json:"-"`
	InvitedBy  uuid.UUID  `gorm:"column:invited_by;type:uuid;not null" json:"invited_by"`
	ExpiresAt  time.Time  `gorm:"column:expires_at;type:timestamptz;not null" json:"expires_at"`
	AcceptedAt *time.Time `gorm:"column:accepted_at;type:timestamptz" json:"accepted_at"`
	RevokedAt  *time.Time `gorm:"column:revoked_at;type:timestamptz" json:"revoked_at"`
	CreatedAt  time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (MemberInvitationModel) TableName() string { return "member_invitations" }

// MemberInvitationModelColumns 定义 MemberInvitationModel 的列名，避免手写字符串。
var MemberInvitationModelCol = struct {
	ID         string
	TenantID   string
	UserID     string
	Email      string
	TokenHash  string
	InvitedBy  string
	ExpiresAt  string
	AcceptedAt string
	RevokedAt  string
	CreatedAt  string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	UserID:     "user_id",
	Email:      "email",
	TokenHash:  "token_hash",
	InvitedBy:  "invited_by",
	ExpiresAt:  "expires_at",
	AcceptedAt: "accepted_at",
	RevokedAt:  "revoked_at",
	CreatedAt:  "created_at",
}

// NewMemberInvitationModel 构造 MemberInvitationModel 的零值实例。
func NewMemberInvitationModel() *MemberInvitationModel { return &MemberInvitationModel{} }
