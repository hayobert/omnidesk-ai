package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// WorkflowRunStepModel 对应 workflow_run_steps 表的持久化模型。
type WorkflowRunStepModel struct {
	ID            uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID      uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	WorkflowRunID uuid.UUID       `gorm:"column:workflow_run_id;type:uuid;not null" json:"workflow_run_id"`
	StepOrder     int             `gorm:"column:step_order;not null" json:"step_order"`
	ActionType    string          `gorm:"column:action_type;type:varchar(64);not null" json:"action_type"`
	Status        string          `gorm:"column:status;type:varchar(16);not null" json:"status"`
	Input         json.RawMessage `gorm:"column:input;type:jsonb;not null" json:"input"`
	Output        json.RawMessage `gorm:"column:output;type:jsonb;not null" json:"output"`
	ErrorMessage  *string         `gorm:"column:error_message" json:"error_message,omitempty"`
	StartedAt     time.Time       `gorm:"column:started_at;not null" json:"started_at"`
	CompletedAt   time.Time       `gorm:"column:completed_at;not null" json:"completed_at"`
}

func (WorkflowRunStepModel) TableName() string { return "workflow_run_steps" }

// WorkflowRunStepModelColumns 定义 WorkflowRunStepModel 的列名，避免手写字符串。
var WorkflowRunStepModelCol = struct {
	ID            string
	TenantID      string
	WorkflowRunID string
	StepOrder     string
	ActionType    string
	Status        string
	Input         string
	Output        string
	ErrorMessage  string
	StartedAt     string
	CompletedAt   string
}{
	ID:            "id",
	TenantID:      "tenant_id",
	WorkflowRunID: "workflow_run_id",
	StepOrder:     "step_order",
	ActionType:    "action_type",
	Status:        "status",
	Input:         "input",
	Output:        "output",
	ErrorMessage:  "error_message",
	StartedAt:     "started_at",
	CompletedAt:   "completed_at",
}

// NewWorkflowRunStepModel 构造 WorkflowRunStepModel 的零值实例。
func NewWorkflowRunStepModel() *WorkflowRunStepModel { return &WorkflowRunStepModel{} }
