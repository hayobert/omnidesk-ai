package model

import (
	"time"

	"github.com/google/uuid"
)

// AgentPresenceModel 对应 agent_presence 表的持久化模型。
type AgentPresenceModel struct {
	TenantID      uuid.UUID `gorm:"column:tenant_id;type:uuid;primaryKey" json:"tenant_id"`
	UserID        uuid.UUID `gorm:"column:user_id;type:uuid;primaryKey" json:"user_id"`
	Status        string    `gorm:"column:status;type:varchar(16);not null" json:"status"`
	MaxConcurrent int       `gorm:"column:max_concurrent;not null" json:"max_concurrent"`
	LastSeenAt    time.Time `gorm:"column:last_seen_at;not null" json:"last_seen_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (AgentPresenceModel) TableName() string { return "agent_presence" }

// AgentPresenceModelColumns 定义 AgentPresenceModel 的列名，避免手写字符串。
var AgentPresenceModelCol = struct {
	TenantID      string
	UserID        string
	Status        string
	MaxConcurrent string
	LastSeenAt    string
	UpdatedAt     string
}{
	TenantID:      "tenant_id",
	UserID:        "user_id",
	Status:        "status",
	MaxConcurrent: "max_concurrent",
	LastSeenAt:    "last_seen_at",
	UpdatedAt:     "updated_at",
}

// NewAgentPresenceModel 构造 AgentPresenceModel 的零值实例。
func NewAgentPresenceModel() *AgentPresenceModel { return &AgentPresenceModel{} }
