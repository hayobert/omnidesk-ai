package model

import (
	"time"

	"github.com/google/uuid"
)

// TicketModel 对应 tickets 表的持久化模型。
type TicketModel struct {
	ID             uuid.UUID  `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID       uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	TicketNo       int64      `gorm:"column:ticket_no;->;autoIncrement" json:"ticket_no"`
	CustomerID     uuid.UUID  `gorm:"column:customer_id;type:uuid;not null" json:"customer_id"`
	ConversationID *uuid.UUID `gorm:"column:conversation_id;type:uuid" json:"conversation_id,omitempty"`
	Subject        string     `gorm:"column:subject;type:varchar(255);not null" json:"subject"`
	Description    string     `gorm:"column:description;type:text;not null" json:"description"`
	Status         string     `gorm:"column:status;type:varchar(20);not null" json:"status"`
	Priority       string     `gorm:"column:priority;type:varchar(16);not null" json:"priority"`
	Source         string     `gorm:"column:source;type:varchar(32);not null" json:"source"`
	AssignedUserID *uuid.UUID `gorm:"column:assigned_user_id;type:uuid" json:"assigned_user_id,omitempty"`
	AssignedTeamID *uuid.UUID `gorm:"column:assigned_team_id;type:uuid" json:"assigned_team_id,omitempty"`
	DueAt          *time.Time `gorm:"column:due_at" json:"due_at,omitempty"`
	ResolvedAt     *time.Time `gorm:"column:resolved_at" json:"resolved_at,omitempty"`
	ClosedAt       *time.Time `gorm:"column:closed_at" json:"closed_at,omitempty"`
	CreatedBy      *uuid.UUID `gorm:"column:created_by;type:uuid" json:"created_by,omitempty"`
	CreatedAt      time.Time  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (TicketModel) TableName() string { return "tickets" }

// TicketModelColumns 定义 TicketModel 的列名，避免手写字符串。
var TicketModelCol = struct {
	ID             string
	TenantID       string
	TicketNo       string
	CustomerID     string
	ConversationID string
	Subject        string
	Description    string
	Status         string
	Priority       string
	Source         string
	AssignedUserID string
	AssignedTeamID string
	DueAt          string
	ResolvedAt     string
	ClosedAt       string
	CreatedBy      string
	CreatedAt      string
	UpdatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	TicketNo:       "ticket_no",
	CustomerID:     "customer_id",
	ConversationID: "conversation_id",
	Subject:        "subject",
	Description:    "description",
	Status:         "status",
	Priority:       "priority",
	Source:         "source",
	AssignedUserID: "assigned_user_id",
	AssignedTeamID: "assigned_team_id",
	DueAt:          "due_at",
	ResolvedAt:     "resolved_at",
	ClosedAt:       "closed_at",
	CreatedBy:      "created_by",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewTicketModel 构造 TicketModel 的零值实例。
func NewTicketModel() *TicketModel { return &TicketModel{} }
