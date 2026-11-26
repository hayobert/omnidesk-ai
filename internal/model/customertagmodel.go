package model

import (
	"time"

	"github.com/google/uuid"
)

// CustomerTagModel 对应 customer_tags 表的持久化模型。
type CustomerTagModel struct {
	ID          uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID    uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Name        string     `gorm:"column:name;type:varchar(64);not null" json:"name"`
	Color       *string    `gorm:"column:color;type:varchar(16)" json:"color,omitempty"`
	Description *string    `gorm:"column:description;type:varchar(255)" json:"description,omitempty"`
	CreatedBy   *uuid.UUID `gorm:"column:created_by;type:uuid" json:"created_by,omitempty"`
	CreatedAt   time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt   *time.Time `gorm:"column:deleted_at;type:timestamptz" json:"deleted_at,omitempty"`
}

func (CustomerTagModel) TableName() string { return "customer_tags" }

// CustomerTagModelColumns 定义 CustomerTagModel 的列名，避免手写字符串。
var CustomerTagModelCol = struct {
	ID          string
	TenantID    string
	Name        string
	Color       string
	Description string
	CreatedBy   string
	CreatedAt   string
	UpdatedAt   string
	DeletedAt   string
}{
	ID:          "id",
	TenantID:    "tenant_id",
	Name:        "name",
	Color:       "color",
	Description: "description",
	CreatedBy:   "created_by",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
	DeletedAt:   "deleted_at",
}

// NewCustomerTagModel 构造 CustomerTagModel 的零值实例。
func NewCustomerTagModel() *CustomerTagModel { return &CustomerTagModel{} }
