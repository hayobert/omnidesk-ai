package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// TicketEventModel 对应 ticket_events 表的持久化模型。
type TicketEventModel struct {
	ID        uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID  uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	TicketID  uuid.UUID       `gorm:"column:ticket_id;type:uuid;not null" json:"ticket_id"`
	ActorID   *uuid.UUID      `gorm:"column:actor_id;type:uuid" json:"actor_id,omitempty"`
	EventType string          `gorm:"column:event_type;type:varchar(64);not null" json:"event_type"`
	Payload   json.RawMessage `gorm:"column:payload;type:jsonb;not null" json:"payload"`
	CreatedAt time.Time       `gorm:"column:created_at;not null" json:"created_at"`
}

func (TicketEventModel) TableName() string { return "ticket_events" }

// TicketEventModelColumns 定义 TicketEventModel 的列名，避免手写字符串。
var TicketEventModelCol = struct {
	ID        string
	TenantID  string
	TicketID  string
	ActorID   string
	EventType string
	Payload   string
	CreatedAt string
}{
	ID:        "id",
	TenantID:  "tenant_id",
	TicketID:  "ticket_id",
	ActorID:   "actor_id",
	EventType: "event_type",
	Payload:   "payload",
	CreatedAt: "created_at",
}

// NewTicketEventModel 构造 TicketEventModel 的零值实例。
func NewTicketEventModel() *TicketEventModel { return &TicketEventModel{} }
