package model

import (
	"time"

	"github.com/google/uuid"
)

// BillingInvoiceModel 对应 billing_invoices 表的持久化模型。
type BillingInvoiceModel struct {
	ID             uuid.UUID  `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID       uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	SubscriptionID *uuid.UUID `gorm:"column:subscription_id;type:uuid" json:"subscription_id,omitempty"`
	InvoiceNo      string     `gorm:"column:invoice_no;type:varchar(64);not null" json:"invoice_no"`
	Status         string     `gorm:"column:status;type:varchar(20);not null" json:"status"`
	Currency       string     `gorm:"column:currency;type:char(3);not null" json:"currency"`
	SubtotalMinor  int64      `gorm:"column:subtotal_minor;not null" json:"subtotal_minor"`
	TaxMinor       int64      `gorm:"column:tax_minor;not null" json:"tax_minor"`
	TotalMinor     int64      `gorm:"column:total_minor;not null" json:"total_minor"`
	PeriodStart    *time.Time `gorm:"column:period_start;type:date" json:"period_start,omitempty"`
	PeriodEnd      *time.Time `gorm:"column:period_end;type:date" json:"period_end,omitempty"`
	DueAt          *time.Time `gorm:"column:due_at" json:"due_at,omitempty"`
	PaidAt         *time.Time `gorm:"column:paid_at" json:"paid_at,omitempty"`
	CreatedAt      time.Time  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (BillingInvoiceModel) TableName() string { return "billing_invoices" }

// BillingInvoiceModelColumns 定义 BillingInvoiceModel 的列名，避免手写字符串。
var BillingInvoiceModelCol = struct {
	ID             string
	TenantID       string
	SubscriptionID string
	InvoiceNo      string
	Status         string
	Currency       string
	SubtotalMinor  string
	TaxMinor       string
	TotalMinor     string
	PeriodStart    string
	PeriodEnd      string
	DueAt          string
	PaidAt         string
	CreatedAt      string
	UpdatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	SubscriptionID: "subscription_id",
	InvoiceNo:      "invoice_no",
	Status:         "status",
	Currency:       "currency",
	SubtotalMinor:  "subtotal_minor",
	TaxMinor:       "tax_minor",
	TotalMinor:     "total_minor",
	PeriodStart:    "period_start",
	PeriodEnd:      "period_end",
	DueAt:          "due_at",
	PaidAt:         "paid_at",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewBillingInvoiceModel 构造 BillingInvoiceModel 的零值实例。
func NewBillingInvoiceModel() *BillingInvoiceModel { return &BillingInvoiceModel{} }
