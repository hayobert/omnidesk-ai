package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CustomerTimelineEventModel 对应 customer_timeline_events 表的持久化模型。
type CustomerTimelineEventModel struct {
	ID         uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID   uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	CustomerID uuid.UUID       `gorm:"column:customer_id;type:uuid;not null" json:"customer_id"`
	ActorType  string          `gorm:"column:actor_type;type:varchar(20);not null" json:"actor_type"`
	ActorID    *uuid.UUID      `gorm:"column:actor_id;type:uuid" json:"actor_id,omitempty"`
	EventType  string          `gorm:"column:event_type;type:varchar(64);not null" json:"event_type"`
	Title      string          `gorm:"column:title;type:varchar(255);not null" json:"title"`
	Payload    json.RawMessage `gorm:"column:payload;type:jsonb;not null" json:"payload"`
	OccurredAt time.Time       `gorm:"column:occurred_at;not null" json:"occurred_at"`
	CreatedAt  time.Time       `gorm:"column:created_at;not null" json:"created_at"`
}

func (CustomerTimelineEventModel) TableName() string { return "customer_timeline_events" }

// CustomerTimelineEventModelColumns 定义 CustomerTimelineEventModel 的列名，避免手写字符串。
var CustomerTimelineEventModelCol = struct {
	ID         string
	TenantID   string
	CustomerID string
	ActorType  string
	ActorID    string
	EventType  string
	Title      string
	Payload    string
	OccurredAt string
	CreatedAt  string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	CustomerID: "customer_id",
	ActorType:  "actor_type",
	ActorID:    "actor_id",
	EventType:  "event_type",
	Title:      "title",
	Payload:    "payload",
	OccurredAt: "occurred_at",
	CreatedAt:  "created_at",
}

// NewCustomerTimelineEventModel 构造 CustomerTimelineEventModel 的零值实例。
func NewCustomerTimelineEventModel() *CustomerTimelineEventModel {
	return &CustomerTimelineEventModel{}
}
