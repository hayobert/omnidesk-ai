package model

import (
	"time"

	"github.com/google/uuid"
)

// CustomerLifecycleEventModel 对应 customer_lifecycle_events 表的持久化模型。
type CustomerLifecycleEventModel struct {
	ID         uuid.UUID  `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID   uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	CustomerID uuid.UUID  `gorm:"column:customer_id;type:uuid;not null" json:"customer_id"`
	FromStage  *string    `gorm:"column:from_stage;type:varchar(24)" json:"from_stage,omitempty"`
	ToStage    string     `gorm:"column:to_stage;type:varchar(24);not null" json:"to_stage"`
	Reason     string     `gorm:"column:reason;type:varchar(255);not null" json:"reason"`
	ChangedBy  *uuid.UUID `gorm:"column:changed_by;type:uuid" json:"changed_by,omitempty"`
	CreatedAt  time.Time  `gorm:"column:created_at;not null" json:"created_at"`
}

func (CustomerLifecycleEventModel) TableName() string { return "customer_lifecycle_events" }

// CustomerLifecycleEventModelColumns 定义 CustomerLifecycleEventModel 的列名，避免手写字符串。
var CustomerLifecycleEventModelCol = struct {
	ID         string
	TenantID   string
	CustomerID string
	FromStage  string
	ToStage    string
	Reason     string
	ChangedBy  string
	CreatedAt  string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	CustomerID: "customer_id",
	FromStage:  "from_stage",
	ToStage:    "to_stage",
	Reason:     "reason",
	ChangedBy:  "changed_by",
	CreatedAt:  "created_at",
}

// NewCustomerLifecycleEventModel 构造 CustomerLifecycleEventModel 的零值实例。
func NewCustomerLifecycleEventModel() *CustomerLifecycleEventModel {
	return &CustomerLifecycleEventModel{}
}
