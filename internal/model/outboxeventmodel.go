package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// OutboxEventModel is written in the same transaction as a business event.
// A background publisher moves it to Redis Streams with at-least-once delivery.
type OutboxEventModel struct {
	ID            uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID      uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	AggregateType string          `gorm:"column:aggregate_type;type:varchar(64);not null" json:"aggregate_type"`
	AggregateID   uuid.UUID       `gorm:"column:aggregate_id;type:uuid;not null" json:"aggregate_id"`
	EventType     string          `gorm:"column:event_type;type:varchar(128);not null" json:"event_type"`
	Payload       json.RawMessage `gorm:"column:payload;type:jsonb;not null" json:"payload"`
	Status        string          `gorm:"column:status;type:varchar(20);not null" json:"status"`
	Attempts      int             `gorm:"column:attempts;not null" json:"attempts"`
	AvailableAt   time.Time       `gorm:"column:available_at;type:timestamptz;not null" json:"available_at"`
	LockedAt      *time.Time      `gorm:"column:locked_at;type:timestamptz" json:"locked_at"`
	PublishedAt   *time.Time      `gorm:"column:published_at;type:timestamptz" json:"published_at"`
	LastError     *string         `gorm:"column:last_error;type:text" json:"last_error"`
	CreatedAt     time.Time       `gorm:"column:created_at;type:timestamptz;not null" json:"created_at"`
}

func (OutboxEventModel) TableName() string { return "outbox_events" }

// OutboxEventModelColumns 定义 OutboxEventModel 的列名，避免手写字符串。
var OutboxEventModelCol = struct {
	ID            string
	TenantID      string
	AggregateType string
	AggregateID   string
	EventType     string
	Payload       string
	Status        string
	Attempts      string
	AvailableAt   string
	LockedAt      string
	PublishedAt   string
	LastError     string
	CreatedAt     string
}{
	ID:            "id",
	TenantID:      "tenant_id",
	AggregateType: "aggregate_type",
	AggregateID:   "aggregate_id",
	EventType:     "event_type",
	Payload:       "payload",
	Status:        "status",
	Attempts:      "attempts",
	AvailableAt:   "available_at",
	LockedAt:      "locked_at",
	PublishedAt:   "published_at",
	LastError:     "last_error",
	CreatedAt:     "created_at",
}

// NewOutboxEventModel 构造 OutboxEventModel 的零值实例。
func NewOutboxEventModel() *OutboxEventModel { return &OutboxEventModel{} }
