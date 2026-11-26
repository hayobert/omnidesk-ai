package model

import (
	"time"

	"github.com/google/uuid"
)

// WorkspaceInviteLinkModel 对应可分享的工作空间邀请链接。
// 与旧的 member_invitations 不同，它不预建某个邮箱的用户，角色绑定在链接上。
type WorkspaceInviteLinkModel struct {
	ID        uuid.UUID   `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID  uuid.UUID   `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	TokenHash string      `gorm:"column:token_hash;type:char(64);not null;uniqueIndex" json:"-"`
	RoleIDs   StringArray `gorm:"column:role_ids;type:text[];not null" json:"role_ids"`
	InvitedBy uuid.UUID   `gorm:"column:invited_by;type:uuid;not null" json:"invited_by"`
	ExpiresAt time.Time   `gorm:"column:expires_at;type:timestamptz;not null" json:"expires_at"`
	UsedCount int64       `gorm:"column:used_count;type:bigint;not null;default:0" json:"used_count"`
	MaxUses   int64       `gorm:"column:max_uses;type:bigint;not null;default:0" json:"max_uses"`
	RevokedAt *time.Time  `gorm:"column:revoked_at;type:timestamptz" json:"revoked_at"`
	CreatedAt time.Time   `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (WorkspaceInviteLinkModel) TableName() string { return "workspace_invite_links" }
