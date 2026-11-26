package model

import (
	"time"

	"github.com/google/uuid"
)

// TenantModel maps to the public.tenants table.
type TenantModel struct {
	ID                uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	PersonalAccountID *uuid.UUID `gorm:"column:personal_account_id;type:uuid" json:"personal_account_id,omitempty"`
	Name              string     `gorm:"column:name;type:varchar(128);not null" json:"name"`
	Slug              string     `gorm:"column:slug;type:varchar(64);not null" json:"slug"`
	Status            string     `gorm:"column:status;type:varchar(20);not null" json:"status"`
	PlanCode          string     `gorm:"column:plan_code;type:varchar(32);not null" json:"plan_code"`
	Timezone          string     `gorm:"column:timezone;type:varchar(64);not null" json:"timezone"`
	CreatedAt         time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
}

func (TenantModel) TableName() string { return "tenants" }

// TenantModelColumns 定义 TenantModel 的列名，避免手写字符串。
var TenantModelCol = struct {
	ID        string
	Name      string
	Slug      string
	Status    string
	PlanCode  string
	Timezone  string
	CreatedAt string
	UpdatedAt string
}{
	ID:        "id",
	Name:      "name",
	Slug:      "slug",
	Status:    "status",
	PlanCode:  "plan_code",
	Timezone:  "timezone",
	CreatedAt: "created_at",
	UpdatedAt: "updated_at",
}

// NewTenantModel 构造 TenantModel 的零值实例。
func NewTenantModel() *TenantModel { return &TenantModel{} }
