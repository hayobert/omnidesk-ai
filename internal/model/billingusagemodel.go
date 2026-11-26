package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// BillingUsageModel 对应 billing_usage 表的持久化模型。
type BillingUsageModel struct {
	ID             uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID       uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	SubscriptionID *uuid.UUID      `gorm:"column:subscription_id;type:uuid" json:"subscription_id,omitempty"`
	Metric         string          `gorm:"column:metric;type:varchar(64);not null" json:"metric"`
	Quantity       int64           `gorm:"column:quantity;not null" json:"quantity"`
	Unit           string          `gorm:"column:unit;type:varchar(32);not null" json:"unit"`
	SourceType     *string         `gorm:"column:source_type;type:varchar(64)" json:"source_type,omitempty"`
	SourceID       *uuid.UUID      `gorm:"column:source_id;type:uuid" json:"source_id,omitempty"`
	IdempotencyKey string          `gorm:"column:idempotency_key;type:varchar(255);not null" json:"idempotency_key"`
	PeriodStart    time.Time       `gorm:"column:period_start;type:date;not null" json:"period_start"`
	PeriodEnd      time.Time       `gorm:"column:period_end;type:date;not null" json:"period_end"`
	Metadata       json.RawMessage `gorm:"column:metadata;type:jsonb;not null" json:"metadata"`
	RecordedAt     time.Time       `gorm:"column:recorded_at;not null" json:"recorded_at"`
}

func (BillingUsageModel) TableName() string { return "billing_usage" }

// BillingUsageModelColumns 定义 BillingUsageModel 的列名，避免手写字符串。
var BillingUsageModelCol = struct {
	ID             string
	TenantID       string
	SubscriptionID string
	Metric         string
	Quantity       string
	Unit           string
	SourceType     string
	SourceID       string
	IdempotencyKey string
	PeriodStart    string
	PeriodEnd      string
	Metadata       string
	RecordedAt     string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	SubscriptionID: "subscription_id",
	Metric:         "metric",
	Quantity:       "quantity",
	Unit:           "unit",
	SourceType:     "source_type",
	SourceID:       "source_id",
	IdempotencyKey: "idempotency_key",
	PeriodStart:    "period_start",
	PeriodEnd:      "period_end",
	Metadata:       "metadata",
	RecordedAt:     "recorded_at",
}

// NewBillingUsageModel 构造 BillingUsageModel 的零值实例。
func NewBillingUsageModel() *BillingUsageModel { return &BillingUsageModel{} }
