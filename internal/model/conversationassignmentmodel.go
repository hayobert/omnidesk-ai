package model

import (
	"time"

	"github.com/google/uuid"
)

// ConversationAssignmentModel maps to the public.conversation_assignments table.
type ConversationAssignmentModel struct {
	ID             uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	ConversationID uuid.UUID  `gorm:"column:conversation_id;type:uuid;not null" json:"conversation_id"`
	AgentID        uuid.UUID  `gorm:"column:agent_id;type:uuid;not null" json:"agent_id"`
	AssignedBy     *uuid.UUID `gorm:"column:assigned_by;type:uuid" json:"assigned_by"`
	AssignedAt     time.Time  `gorm:"column:assigned_at;type:timestamptz;not null;default:now()" json:"assigned_at"`
	UnassignedAt   *time.Time `gorm:"column:unassigned_at;type:timestamptz" json:"unassigned_at"`
}

func (ConversationAssignmentModel) TableName() string { return "conversation_assignments" }

// ConversationAssignmentModelColumns 定义 ConversationAssignmentModel 的列名，避免手写字符串。
var ConversationAssignmentModelCol = struct {
	ID             string
	TenantID       string
	ConversationID string
	AgentID        string
	AssignedBy     string
	AssignedAt     string
	UnassignedAt   string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	ConversationID: "conversation_id",
	AgentID:        "agent_id",
	AssignedBy:     "assigned_by",
	AssignedAt:     "assigned_at",
	UnassignedAt:   "unassigned_at",
}

// NewConversationAssignmentModel 构造 ConversationAssignmentModel 的零值实例。
func NewConversationAssignmentModel() *ConversationAssignmentModel {
	return &ConversationAssignmentModel{}
}
