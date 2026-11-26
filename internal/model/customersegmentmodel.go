package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CustomerSegmentModel 对应 customer_segments 表的持久化模型。
type CustomerSegmentModel struct {
	ID          uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID    uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Name        string          `gorm:"column:name;type:varchar(120);not null" json:"name"`
	Description string          `gorm:"column:description;type:varchar(500);not null" json:"description"`
	Criteria    json.RawMessage `gorm:"column:criteria;type:jsonb;not null" json:"criteria"`
	CreatedBy   *uuid.UUID      `gorm:"column:created_by;type:uuid" json:"created_by,omitempty"`
	CreatedAt   time.Time       `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt   time.Time       `gorm:"column:updated_at;not null" json:"updated_at"`
	DeletedAt   *time.Time      `gorm:"column:deleted_at" json:"deleted_at,omitempty"`
}

func (CustomerSegmentModel) TableName() string { return "customer_segments" }

// CustomerSegmentModelColumns 定义 CustomerSegmentModel 的列名，避免手写字符串。
var CustomerSegmentModelCol = struct {
	ID          string
	TenantID    string
	Name        string
	Description string
	Criteria    string
	CreatedBy   string
	CreatedAt   string
	UpdatedAt   string
	DeletedAt   string
}{
	ID:          "id",
	TenantID:    "tenant_id",
	Name:        "name",
	Description: "description",
	Criteria:    "criteria",
	CreatedBy:   "created_by",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewCustomerSegmentModel 构造 CustomerSegmentModel 的零值实例。
func NewCustomerSegmentModel() *CustomerSegmentModel { return &CustomerSegmentModel{} }
