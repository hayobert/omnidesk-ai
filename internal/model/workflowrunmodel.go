package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// WorkflowRunModel 对应 workflow_runs 表的持久化模型。
type WorkflowRunModel struct {
	ID                 uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID           uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	WorkflowID         uuid.UUID       `gorm:"column:workflow_id;type:uuid;not null" json:"workflow_id"`
	WorkflowVersion    int             `gorm:"column:workflow_version;not null" json:"workflow_version"`
	EventID            uuid.UUID       `gorm:"column:event_id;type:uuid;not null" json:"event_id"`
	EventType          string          `gorm:"column:event_type;type:varchar(64);not null" json:"event_type"`
	Status             string          `gorm:"column:status;type:varchar(16);not null" json:"status"`
	Attempts           int             `gorm:"column:attempts;not null" json:"attempts"`
	TriggerPayload     json.RawMessage `gorm:"column:trigger_payload;type:jsonb;not null" json:"trigger_payload"`
	DefinitionSnapshot json.RawMessage `gorm:"column:definition_snapshot;type:jsonb;not null" json:"-"`
	Result             json.RawMessage `gorm:"column:result;type:jsonb;not null" json:"result"`
	LastError          *string         `gorm:"column:last_error" json:"last_error,omitempty"`
	AvailableAt        time.Time       `gorm:"column:available_at;not null" json:"available_at"`
	LockedAt           *time.Time      `gorm:"column:locked_at" json:"locked_at,omitempty"`
	StartedAt          *time.Time      `gorm:"column:started_at" json:"started_at,omitempty"`
	CompletedAt        *time.Time      `gorm:"column:completed_at" json:"completed_at,omitempty"`
	CreatedAt          time.Time       `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt          time.Time       `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (WorkflowRunModel) TableName() string { return "workflow_runs" }

// WorkflowRunModelColumns 定义 WorkflowRunModel 的列名，避免手写字符串。
var WorkflowRunModelCol = struct {
	ID                 string
	TenantID           string
	WorkflowID         string
	WorkflowVersion    string
	EventID            string
	EventType          string
	Status             string
	Attempts           string
	TriggerPayload     string
	DefinitionSnapshot string
	Result             string
	LastError          string
	AvailableAt        string
	LockedAt           string
	StartedAt          string
	CompletedAt        string
	CreatedAt          string
	UpdatedAt          string
}{
	ID:                 "id",
	TenantID:           "tenant_id",
	WorkflowID:         "workflow_id",
	WorkflowVersion:    "workflow_version",
	EventID:            "event_id",
	EventType:          "event_type",
	Status:             "status",
	Attempts:           "attempts",
	TriggerPayload:     "trigger_payload",
	DefinitionSnapshot: "definition_snapshot",
	Result:             "result",
	LastError:          "last_error",
	AvailableAt:        "available_at",
	LockedAt:           "locked_at",
	StartedAt:          "started_at",
	CompletedAt:        "completed_at",
	CreatedAt:          "created_at",
	UpdatedAt:          "updated_at",
}

// NewWorkflowRunModel 构造 WorkflowRunModel 的零值实例。
func NewWorkflowRunModel() *WorkflowRunModel { return &WorkflowRunModel{} }
