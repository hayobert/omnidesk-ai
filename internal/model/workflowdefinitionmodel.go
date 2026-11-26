package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// WorkflowDefinitionModel 对应 workflow_definitions 表的持久化模型。
type WorkflowDefinitionModel struct {
	ID          uuid.UUID       `gorm:"column:id;type:uuid;primaryKey" json:"id"`
	TenantID    uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	Name        string          `gorm:"column:name;type:varchar(160);not null" json:"name"`
	Description *string         `gorm:"column:description;type:varchar(1000)" json:"description,omitempty"`
	Status      string          `gorm:"column:status;type:varchar(16);not null" json:"status"`
	TriggerType string          `gorm:"column:trigger_type;type:varchar(64);not null" json:"trigger_type"`
	Conditions  json.RawMessage `gorm:"column:conditions;type:jsonb;not null" json:"conditions"`
	Actions     json.RawMessage `gorm:"column:actions;type:jsonb;not null" json:"actions"`
	Version     int             `gorm:"column:version;not null" json:"version"`
	CreatedBy   uuid.UUID       `gorm:"column:created_by;type:uuid;not null" json:"created_by"`
	UpdatedBy   uuid.UUID       `gorm:"column:updated_by;type:uuid;not null" json:"updated_by"`
	CreatedAt   time.Time       `gorm:"column:created_at;not null" json:"created_at"`
	UpdatedAt   time.Time       `gorm:"column:updated_at;not null" json:"updated_at"`
}

func (WorkflowDefinitionModel) TableName() string { return "workflow_definitions" }

// WorkflowDefinitionModelColumns 定义 WorkflowDefinitionModel 的列名，避免手写字符串。
var WorkflowDefinitionModelCol = struct {
	ID          string
	TenantID    string
	Name        string
	Description string
	Status      string
	TriggerType string
	Conditions  string
	Actions     string
	Version     string
	CreatedBy   string
	UpdatedBy   string
	CreatedAt   string
	UpdatedAt   string
}{
	ID:          "id",
	TenantID:    "tenant_id",
	Name:        "name",
	Description: "description",
	Status:      "status",
	TriggerType: "trigger_type",
	Conditions:  "conditions",
	Actions:     "actions",
	Version:     "version",
	CreatedBy:   "created_by",
	UpdatedBy:   "updated_by",
	CreatedAt:   "created_at",
	UpdatedAt:   "updated_at",
}

// NewWorkflowDefinitionModel 构造 WorkflowDefinitionModel 的零值实例。
func NewWorkflowDefinitionModel() *WorkflowDefinitionModel { return &WorkflowDefinitionModel{} }
