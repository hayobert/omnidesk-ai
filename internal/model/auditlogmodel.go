package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AuditLogModel maps to the public.audit_logs table.
type AuditLogModel struct {
	ID           uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID     uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	ActorType    string          `gorm:"column:actor_type;type:varchar(20);not null" json:"actor_type"`
	ActorID      *uuid.UUID      `gorm:"column:actor_id;type:uuid" json:"actor_id"`
	Action       string          `gorm:"column:action;type:varchar(128);not null" json:"action"`
	ResourceType *string         `gorm:"column:resource_type;type:varchar(64)" json:"resource_type"`
	ResourceID   *uuid.UUID      `gorm:"column:resource_id;type:uuid" json:"resource_id"`
	IPAddress    *string         `gorm:"column:ip_address;type:inet" json:"ip_address"`
	UserAgent    *string         `gorm:"column:user_agent;type:text" json:"user_agent"`
	RequestID    *string         `gorm:"column:request_id;type:varchar(128)" json:"request_id"`
	Details      json.RawMessage `gorm:"column:details;type:jsonb;not null" json:"details"`
	CreatedAt    time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (AuditLogModel) TableName() string { return "audit_logs" }

// AuditLogModelColumns 定义 AuditLogModel 的列名，避免手写字符串。
var AuditLogModelCol = struct {
	ID           string
	TenantID     string
	ActorType    string
	ActorID      string
	Action       string
	ResourceType string
	ResourceID   string
	IPAddress    string
	UserAgent    string
	RequestID    string
	Details      string
	CreatedAt    string
}{
	ID:           "id",
	TenantID:     "tenant_id",
	ActorType:    "actor_type",
	ActorID:      "actor_id",
	Action:       "action",
	ResourceType: "resource_type",
	ResourceID:   "resource_id",
	IPAddress:    "ip_address",
	UserAgent:    "user_agent",
	RequestID:    "request_id",
	Details:      "details",
	CreatedAt:    "created_at",
}

// NewAuditLogModel 构造 AuditLogModel 的零值实例。
func NewAuditLogModel() *AuditLogModel { return &AuditLogModel{} }
