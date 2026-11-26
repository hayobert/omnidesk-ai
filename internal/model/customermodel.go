package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CustomerModel maps to the public.customers table.
type CustomerModel struct {
	ID                 uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID           uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	DisplayName        *string         `gorm:"column:display_name;type:varchar(128)" json:"display_name"`
	Email              *string         `gorm:"column:email;type:citext" json:"email"`
	Phone              *string         `gorm:"column:phone;type:varchar(32)" json:"phone"`
	Metadata           json.RawMessage `gorm:"column:metadata;type:jsonb;not null" json:"metadata"`
	CreatedAt          time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt          time.Time       `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt          *time.Time      `gorm:"column:deleted_at;type:timestamptz" json:"deleted_at"`
	LifecycleStage     string          `gorm:"column:lifecycle_stage;type:varchar(24);not null;default:new" json:"lifecycle_stage"`
	LifecycleUpdatedAt time.Time       `gorm:"column:lifecycle_updated_at;not null;default:now()" json:"lifecycle_updated_at"`
	OwnerUserID        *uuid.UUID      `gorm:"column:owner_user_id;type:uuid" json:"owner_user_id,omitempty"`
	LastContactAt      *time.Time      `gorm:"column:last_contact_at;type:timestamptz" json:"last_contact_at,omitempty"`
}

func (CustomerModel) TableName() string { return "customers" }

// CustomerModelColumns 定义 CustomerModel 的列名，避免手写字符串。
var CustomerModelCol = struct {
	ID                 string
	TenantID           string
	DisplayName        string
	Email              string
	Phone              string
	Metadata           string
	CreatedAt          string
	UpdatedAt          string
	DeletedAt          string
	LifecycleStage     string
	LifecycleUpdatedAt string
	OwnerUserID        string
	LastContactAt      string
}{
	ID:                 "id",
	TenantID:           "tenant_id",
	DisplayName:        "display_name",
	Email:              "email",
	Phone:              "phone",
	Metadata:           "metadata",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
	DeletedAt:          "deleted_at",
	LifecycleStage:     "lifecycle_stage",
	LifecycleUpdatedAt: "lifecycle_updated_at",
	OwnerUserID:        "owner_user_id",
	LastContactAt:      "last_contact_at",
}

// NewCustomerModel 构造 CustomerModel 的零值实例。
func NewCustomerModel() *CustomerModel { return &CustomerModel{} }
