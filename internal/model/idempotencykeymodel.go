package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// IdempotencyKeyModel maps to the public.idempotency_keys table.
type IdempotencyKeyModel struct {
	ID             uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID       uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	IdempotencyKey string          `gorm:"column:idempotency_key;type:varchar(255);not null" json:"idempotency_key"`
	RequestHash    string          `gorm:"column:request_hash;type:char(64);not null" json:"request_hash"`
	ResponseStatus *int32          `gorm:"column:response_status;type:integer" json:"response_status"`
	ResponseBody   json.RawMessage `gorm:"column:response_body;type:jsonb" json:"response_body"`
	State          string          `gorm:"column:state;type:varchar(20);not null" json:"state"`
	ExpiresAt      time.Time       `gorm:"column:expires_at;type:timestamptz;not null" json:"expires_at"`
	CreatedAt      time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (IdempotencyKeyModel) TableName() string { return "idempotency_keys" }

// IdempotencyKeyModelColumns 定义 IdempotencyKeyModel 的列名，避免手写字符串。
var IdempotencyKeyModelCol = struct {
	ID             string
	TenantID       string
	IdempotencyKey string
	RequestHash    string
	ResponseStatus string
	ResponseBody   string
	State          string
	ExpiresAt      string
	CreatedAt      string
}{
	ID:             "id",
	TenantID:       "tenant_id",
	IdempotencyKey: "idempotency_key",
	RequestHash:    "request_hash",
	ResponseStatus: "response_status",
	ResponseBody:   "response_body",
	State:          "state",
	ExpiresAt:      "expires_at",
	CreatedAt:      "created_at",
}

// NewIdempotencyKeyModel 构造 IdempotencyKeyModel 的零值实例。
func NewIdempotencyKeyModel() *IdempotencyKeyModel { return &IdempotencyKeyModel{} }
