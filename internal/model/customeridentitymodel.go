package model

import (
	"time"

	"github.com/google/uuid"
)

// CustomerIdentityModel maps to the public.customer_identities table.
type CustomerIdentityModel struct {
	ID         uuid.UUID `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID   uuid.UUID `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	CustomerID uuid.UUID `gorm:"column:customer_id;type:uuid;not null" json:"customer_id"`
	ChannelID  uuid.UUID `gorm:"column:channel_id;type:uuid;not null" json:"channel_id"`
	ExternalID string    `gorm:"column:external_id;type:varchar(255);not null" json:"external_id"`
	CreatedAt  time.Time `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (CustomerIdentityModel) TableName() string { return "customer_identities" }

// CustomerIdentityModelColumns 定义 CustomerIdentityModel 的列名，避免手写字符串。
var CustomerIdentityModelCol = struct {
	ID         string
	TenantID   string
	CustomerID string
	ChannelID  string
	ExternalID string
	CreatedAt  string
}{
	ID:         "id",
	TenantID:   "tenant_id",
	CustomerID: "customer_id",
	ChannelID:  "channel_id",
	ExternalID: "external_id",
	CreatedAt:  "created_at",
}

// NewCustomerIdentityModel 构造 CustomerIdentityModel 的零值实例。
func NewCustomerIdentityModel() *CustomerIdentityModel { return &CustomerIdentityModel{} }
