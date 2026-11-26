package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// BillingPlanModel 对应 billing_plans 表的持久化模型。
type BillingPlanModel struct {
	ID              uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	Code            string          `gorm:"column:code;type:varchar(64);not null" json:"code"`
	Name            string          `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Description     *string         `gorm:"column:description;type:text" json:"description,omitempty"`
	Currency        string          `gorm:"column:currency;type:char(3);not null" json:"currency"`
	PriceMinor      int64           `gorm:"column:price_minor;not null" json:"price_minor"`
	BillingInterval string          `gorm:"column:billing_interval;type:varchar(16);not null" json:"billing_interval"`
	Limits          json.RawMessage `gorm:"column:limits;type:jsonb;not null" json:"limits"`
	Features        json.RawMessage `gorm:"column:features;type:jsonb;not null" json:"features"`
	IsActive        bool            `gorm:"column:is_active;not null" json:"is_active"`
	CreatedAt       time.Time       `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt       time.Time       `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (BillingPlanModel) TableName() string { return "billing_plans" }

// BillingPlanModelColumns 定义 BillingPlanModel 的列名，避免手写字符串。
var BillingPlanModelCol = struct {
	ID              string
	Code            string
	Name            string
	Description     string
	Currency        string
	PriceMinor      string
	BillingInterval string
	Limits          string
	Features        string
	IsActive        string
	CreatedAt       string
	UpdatedAt       string
}{
	ID:              "id",
	Code:            "code",
	Name:            "name",
	Description:     "description",
	Currency:        "currency",
	PriceMinor:      "price_minor",
	BillingInterval: "billing_interval",
	Limits:          "limits",
	Features:        "features",
	IsActive:        "is_active",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
}

// NewBillingPlanModel 构造 BillingPlanModel 的零值实例。
func NewBillingPlanModel() *BillingPlanModel { return &BillingPlanModel{} }
