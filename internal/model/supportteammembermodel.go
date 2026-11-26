package model

import (
	"time"

	"github.com/google/uuid"
)

// SupportTeamMemberModel 对应 support_team_members 表的持久化模型。
type SupportTeamMemberModel struct {
	TenantID  uuid.UUID `gorm:"column:tenant_id;type:uuid;primaryKey" json:"tenant_id"`
	TeamID    uuid.UUID `gorm:"column:team_id;type:uuid;primaryKey" json:"team_id"`
	UserID    uuid.UUID `gorm:"column:user_id;type:uuid;primaryKey" json:"user_id"`
	CreatedAt time.Time `gorm:"column:created_at;not null" json:"created_at"`
}

func (SupportTeamMemberModel) TableName() string { return "support_team_members" }

// SupportTeamMemberModelColumns 定义 SupportTeamMemberModel 的列名，避免手写字符串。
var SupportTeamMemberModelCol = struct {
	TenantID  string
	TeamID    string
	UserID    string
	CreatedAt string
}{
	TenantID:  "tenant_id",
	TeamID:    "team_id",
	UserID:    "user_id",
	CreatedAt: "created_at",
}

// NewSupportTeamMemberModel 构造 SupportTeamMemberModel 的零值实例。
func NewSupportTeamMemberModel() *SupportTeamMemberModel { return &SupportTeamMemberModel{} }
