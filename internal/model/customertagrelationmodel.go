package model

import (
	"time"

	"github.com/google/uuid"
)

// CustomerTagRelationModel 对应 customer_tag_relations 表的持久化模型。
type CustomerTagRelationModel struct {
	ID         uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	CustomerID uuid.UUID  `gorm:"column:customer_id;type:uuid;not null" json:"customer_id"`
	TagID      uuid.UUID  `gorm:"column:tag_id;type:uuid;not null" json:"tag_id"`
	CreatedBy  *uuid.UUID `gorm:"column:created_by;type:uuid" json:"created_by,omitempty"`
	CreatedAt  time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (CustomerTagRelationModel) TableName() string { return "customer_tag_relations" }

// CustomerTagRelationModelColumns 定义 CustomerTagRelationModel 的列名，避免手写字符串。
var CustomerTagRelationModelCol = struct {
	ID         string
	TenantID   string
	CustomerID string
	TagID      string
	CreatedBy  string
	CreatedAt  string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	CustomerID: "customer_id",
	TagID:      "tag_id",
	CreatedBy:  "created_by",
	CreatedAt:  "created_at",
}

// NewCustomerTagRelationModel 构造 CustomerTagRelationModel 的零值实例。
func NewCustomerTagRelationModel() *CustomerTagRelationModel { return &CustomerTagRelationModel{} }
