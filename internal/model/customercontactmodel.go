package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// CustomerContactModel 对应 customer_contacts 表的持久化模型。
type CustomerContactModel struct {
	ID              uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	CustomerID      uuid.UUID       `gorm:"column:customer_id;type:uuid;not null" json:"customer_id"`
	ContactType     string          `gorm:"column:contact_type;type:varchar(20);not null" json:"contact_type"`
	Value           string          `gorm:"column:value;type:varchar(320);not null" json:"value"`
	NormalizedValue string          `gorm:"column:normalized_value;type:varchar(320);not null" json:"normalized_value"`
	Label           *string         `gorm:"column:label;type:varchar(64)" json:"label,omitempty"`
	IsPrimary       bool            `gorm:"column:is_primary;not null;default:false" json:"is_primary"`
	IsVerified      bool            `gorm:"column:is_verified;not null;default:false" json:"is_verified"`
	VerifiedAt      *time.Time      `gorm:"column:verified_at;type:timestamptz" json:"verified_at,omitempty"`
	Metadata        json.RawMessage `gorm:"column:metadata;type:jsonb;not null" json:"metadata"`
	CreatedAt       time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	UpdatedAt       time.Time       `gorm:"column:updated_at;type:timestamptz;not null;default:now()" json:"updated_at"`
	DeletedAt       *time.Time      `gorm:"column:deleted_at;type:timestamptz" json:"deleted_at,omitempty"`
}

func (CustomerContactModel) TableName() string { return "customer_contacts" }

// CustomerContactModelColumns 定义 CustomerContactModel 的列名，避免手写字符串。
var CustomerContactModelCol = struct {
	ID              string
	TenantID        string
	CustomerID      string
	ContactType     string
	Value           string
	NormalizedValue string
	Label           string
	IsPrimary       string
	IsVerified      string
	VerifiedAt      string
	Metadata        string
	CreatedAt       string
	UpdatedAt       string
	DeletedAt       string
}{
	ID:              "id",
	TenantID:        "tenant_id",
	CustomerID:      "customer_id",
	ContactType:     "contact_type",
	Value:           "value",
	NormalizedValue: "normalized_value",
	Label:           "label",
	IsPrimary:       "is_primary",
	IsVerified:      "is_verified",
	VerifiedAt:      "verified_at",
	Metadata:        "metadata",
	CreatedAt:       "created_at",
	UpdatedAt:       "updated_at",
	DeletedAt:       "deleted_at",
}

// NewCustomerContactModel 构造 CustomerContactModel 的零值实例。
func NewCustomerContactModel() *CustomerContactModel { return &CustomerContactModel{} }
