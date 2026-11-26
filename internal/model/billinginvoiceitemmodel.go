package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// BillingInvoiceItemModel 对应 billing_invoice_items 表的持久化模型。
type BillingInvoiceItemModel struct {
	ID             uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID       uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	InvoiceID      uuid.UUID       `gorm:"column:invoice_id;type:uuid;not null" json:"invoice_id"`
	Description    string          `gorm:"column:description;type:varchar(255);not null" json:"description"`
	Metric         *string         `gorm:"column:metric;type:varchar(64)" json:"metric,omitempty"`
	Quantity       int64           `gorm:"column:quantity;not null" json:"quantity"`
	UnitPriceMinor int64           `gorm:"column:unit_price_minor;not null" json:"unit_price_minor"`
	AmountMinor    int64           `gorm:"column:amount_minor;not null" json:"amount_minor"`
	Metadata       json.RawMessage `gorm:"column:metadata;type:jsonb;not null" json:"metadata"`
	CreatedAt      time.Time       `gorm:"column:created_at;not null" json:"created_at"`
}

func (BillingInvoiceItemModel) TableName() string { return "billing_invoice_items" }

// BillingInvoiceItemModelColumns 定义 BillingInvoiceItemModel 的列名，避免手写字符串。
var BillingInvoiceItemModelCol = struct {
	ID             string
	TenantID       string
	InvoiceID      string
	Description    string
	Metric         string
	Quantity       string
	UnitPriceMinor string
	AmountMinor    string
	Metadata       string
	CreatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	InvoiceID:      "invoice_id",
	Description:    "description",
	Metric:         "metric",
	Quantity:       "quantity",
	UnitPriceMinor: "unit_price_minor",
	AmountMinor:    "amount_minor",
	Metadata:       "metadata",
	CreatedAt:      "created_at",
}

// NewBillingInvoiceItemModel 构造 BillingInvoiceItemModel 的零值实例。
func NewBillingInvoiceItemModel() *BillingInvoiceItemModel { return &BillingInvoiceItemModel{} }
