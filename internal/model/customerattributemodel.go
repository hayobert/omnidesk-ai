package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CustomerAttributeModel 对应 customer_attributes 表的持久化模型。
type CustomerAttributeModel struct {
	ID           uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID     uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	CustomerID   uuid.UUID       `gorm:"column:customer_id;type:uuid;not null" json:"customer_id"`
	AttributeKey string          `gorm:"column:attribute_key;type:varchar(100);not null" json:"attribute_key"`
	Value        json.RawMessage `gorm:"column:value;type:jsonb;not null" json:"value"`
	CreatedBy    *uuid.UUID      `gorm:"column:created_by;type:uuid" json:"created_by,omitempty"`
	UpdatedBy    *uuid.UUID      `gorm:"column:updated_by;type:uuid" json:"updated_by,omitempty"`
	CreatedAt    time.Time       `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt    time.Time       `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (CustomerAttributeModel) TableName() string { return "customer_attributes" }

// CustomerAttributeModelColumns 定义 CustomerAttributeModel 的列名，避免手写字符串。
var CustomerAttributeModelCol = struct {
	ID           string
	TenantID     string
	CustomerID   string
	AttributeKey string
	Value        string
	CreatedBy    string
	UpdatedBy    string
	CreatedAt    string
	UpdatedAt    string
}{
	ID:           "id",
	TenantID:     "tenant_id",
	CustomerID:   "customer_id",
	AttributeKey: "attribute_key",
	Value:        "value",
	CreatedBy:    "created_by",
	UpdatedBy:    "updated_by",
	CreatedAt:    "created_at",
	UpdatedAt:    "updated_at",
}

// NewCustomerAttributeModel 构造 CustomerAttributeModel 的零值实例。
func NewCustomerAttributeModel() *CustomerAttributeModel { return &CustomerAttributeModel{} }
