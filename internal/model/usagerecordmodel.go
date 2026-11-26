package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// UsageRecordModel maps to the public.usage_records table.
type UsageRecordModel struct {
	ID         uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Metric     string          `gorm:"column:metric;type:varchar(64);not null" json:"metric"`
	Quantity   int64           `gorm:"column:quantity;type:bigint;not null" json:"quantity"`
	Unit       string          `gorm:"column:unit;type:varchar(32);not null" json:"unit"`
	SourceType *string         `gorm:"column:source_type;type:varchar(64)" json:"source_type"`
	SourceID   *uuid.UUID      `gorm:"column:source_id;type:uuid" json:"source_id"`
	RecordedAt time.Time       `gorm:"column:recorded_at;type:timestamptz;not null;default:now()" json:"recorded_at"`
	Metadata   json.RawMessage `gorm:"column:metadata;type:jsonb;not null" json:"metadata"`
}

func (UsageRecordModel) TableName() string { return "usage_records" }

// UsageRecordModelColumns 定义 UsageRecordModel 的列名，避免手写字符串。
var UsageRecordModelCol = struct {
	ID         string
	TenantID   string
	Metric     string
	Quantity   string
	Unit       string
	SourceType string
	SourceID   string
	RecordedAt string
	Metadata   string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	Metric:     "metric",
	Quantity:   "quantity",
	Unit:       "unit",
	SourceType: "source_type",
	SourceID:   "source_id",
	RecordedAt: "recorded_at",
	Metadata:   "metadata",
}

// NewUsageRecordModel 构造 UsageRecordModel 的零值实例。
func NewUsageRecordModel() *UsageRecordModel { return &UsageRecordModel{} }
