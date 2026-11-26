package model

import (
	"time"

	"github.com/google/uuid"
)

// CustomerFollowupModel 对应 customer_followups 表的持久化模型。
type CustomerFollowupModel struct {
	ID             uuid.UUID  `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID       uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	CustomerID     uuid.UUID  `gorm:"column:customer_id;type:uuid;not null" json:"customer_id"`
	AssignedUserID *uuid.UUID `gorm:"column:assigned_user_id;type:uuid" json:"assigned_user_id,omitempty"`
	Title          string     `gorm:"column:title;type:varchar(180);not null" json:"title"`
	Description    string     `gorm:"column:description;type:text;not null" json:"description"`
	Status         string     `gorm:"column:status;type:varchar(20);not null" json:"status"`
	Priority       string     `gorm:"column:priority;type:varchar(16);not null" json:"priority"`
	DueAt          *time.Time `gorm:"column:due_at" json:"due_at,omitempty"`
	CompletedAt    *time.Time `gorm:"column:completed_at" json:"completed_at,omitempty"`
	CreatedBy      uuid.UUID  `gorm:"column:created_by;type:uuid;not null" json:"created_by"`
	CreatedAt      time.Time  `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (CustomerFollowupModel) TableName() string { return "customer_followups" }

// CustomerFollowupModelColumns 定义 CustomerFollowupModel 的列名，避免手写字符串。
var CustomerFollowupModelCol = struct {
	ID             string
	TenantID       string
	CustomerID     string
	AssignedUserID string
	Title          string
	Description    string
	Status         string
	Priority       string
	DueAt          string
	CompletedAt    string
	CreatedBy      string
	CreatedAt      string
	UpdatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	CustomerID:     "customer_id",
	AssignedUserID: "assigned_user_id",
	Title:          "title",
	Description:    "description",
	Status:         "status",
	Priority:       "priority",
	DueAt:          "due_at",
	CompletedAt:    "completed_at",
	CreatedBy:      "created_by",
	CreatedAt:      "created_at",
	UpdatedAt:      "updated_at",
}

// NewCustomerFollowupModel 构造 CustomerFollowupModel 的零值实例。
func NewCustomerFollowupModel() *CustomerFollowupModel { return &CustomerFollowupModel{} }
