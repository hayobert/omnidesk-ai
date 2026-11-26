package model

import (
	"time"

	"github.com/google/uuid"
)

// BillingSubscriptionModel 对应 billing_subscriptions 表的持久化模型。
type BillingSubscriptionModel struct {
	ID                     uuid.UUID `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID               uuid.UUID `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	PlanID                 uuid.UUID `gorm:"column:plan_id;type:uuid;not null" json:"plan_id"`
	Status                 string    `gorm:"column:status;type:varchar(20);not null" json:"status"`
	Currency               string    `gorm:"column:currency;type:char(3);not null" json:"currency"`
	CurrentPeriodStart     time.Time `gorm:"column:current_period_start;not null" json:"current_period_start"`
	CurrentPeriodEnd       time.Time `gorm:"column:current_period_end;not null" json:"current_period_end"`
	CancelAtPeriodEnd      bool      `gorm:"column:cancel_at_period_end;not null" json:"cancel_at_period_end"`
	ExternalCustomerID     *string   `gorm:"column:external_customer_id;type:varchar(255)" json:"-"`
	ExternalSubscriptionID *string   `gorm:"column:external_subscription_id;type:varchar(255)" json:"-"`
	CreatedAt              time.Time `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt              time.Time `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (BillingSubscriptionModel) TableName() string { return "billing_subscriptions" }

// BillingSubscriptionModelColumns 定义 BillingSubscriptionModel 的列名，避免手写字符串。
var BillingSubscriptionModelCol = struct {
	ID                     string
	TenantID               string
	PlanID                 string
	Status                 string
	Currency               string
	CurrentPeriodStart     string
	CurrentPeriodEnd       string
	CancelAtPeriodEnd      string
	ExternalCustomerID     string
	ExternalSubscriptionID string
	CreatedAt              string
	UpdatedAt              string
}{
	ID:                     "id",
	TenantID:               "tenant_id",
	PlanID:                 "plan_id",
	Status:                 "status",
	Currency:               "currency",
	CurrentPeriodStart:     "current_period_start",
	CurrentPeriodEnd:       "current_period_end",
	CancelAtPeriodEnd:      "cancel_at_period_end",
	ExternalCustomerID:     "external_customer_id",
	ExternalSubscriptionID: "external_subscription_id",
	CreatedAt:              "created_at",
	UpdatedAt:              "updated_at",
}

// NewBillingSubscriptionModel 构造 BillingSubscriptionModel 的零值实例。
func NewBillingSubscriptionModel() *BillingSubscriptionModel { return &BillingSubscriptionModel{} }
