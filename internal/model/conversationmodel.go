package model

import (
	"time"

	"github.com/google/uuid"
)

// ConversationModel maps to the public.conversations table.
type ConversationModel struct {
	ID             uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	CustomerID     uuid.UUID  `gorm:"column:customer_id;type:uuid;not null" json:"customer_id"`
	ChannelID      uuid.UUID  `gorm:"column:channel_id;type:uuid;not null" json:"channel_id"`
	Subject        *string    `gorm:"column:subject;type:varchar(255)" json:"subject"`
	Status         string     `gorm:"column:status;type:varchar(20);not null" json:"status"`
	HandlingMode   string     `gorm:"column:handling_mode;type:varchar(20);not null" json:"handling_mode"`
	Priority       int16      `gorm:"column:priority;type:smallint;not null" json:"priority"`
	AssignedUserID *uuid.UUID `gorm:"column:assigned_user_id;type:uuid" json:"assigned_user_id"`
	TeamID         *uuid.UUID `gorm:"column:team_id;type:uuid" json:"team_id"`
	LastMessageAt  *time.Time `gorm:"column:last_message_at;type:timestamptz" json:"last_message_at"`
	ClosedAt       *time.Time `gorm:"column:closed_at;type:timestamptz" json:"closed_at"`
	Version        int64      `gorm:"column:version;type:bigint;not null" json:"version"`
	CreatedAt      time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (ConversationModel) TableName() string { return "conversations" }

// ConversationModelColumns 定义 ConversationModel 的列名，避免手写字符串。
var ConversationModelCol = struct {
	ID             string
	TenantID       string
	CustomerID     string
	ChannelID      string
	Subject        string
	Status         string
	HandlingMode   string
	Priority       string
	AssignedUserID string
	TeamID         string
	LastMessageAt  string
	ClosedAt       string
	Version        string
	CreatedAt      string
	UpdatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	CustomerID:     "customer_id",
	ChannelID:      "channel_id",
	Subject:        "subject",
	Status:         "status",
	HandlingMode:   "handling_mode",
	Priority:       "priority",
	AssignedUserID: "assigned_user_id",
	TeamID:         "team_id",
	LastMessageAt:  "last_message_at",
	ClosedAt:       "closed_at",
	Version:        "version",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewConversationModel 构造 ConversationModel 的零值实例。
func NewConversationModel() *ConversationModel { return &ConversationModel{} }
