package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

// AIToolCallModel maps to the public.ai_tool_calls table.
type AIToolCallModel struct {
	ID            uuid.UUID       `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID      uuid.UUID       `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	AIRunID       uuid.UUID       `gorm:"column:ai_run_id;type:uuid;not null" json:"ai_run_id"`
	ToolName      string          `gorm:"column:tool_name;type:varchar(128);not null" json:"tool_name"`
	Arguments     json.RawMessage `gorm:"column:arguments;type:jsonb;not null" json:"arguments"`
	ResultSummary json.RawMessage `gorm:"column:result_summary;type:jsonb;not null" json:"result_summary"`
	Status        string          `gorm:"column:status;type:varchar(20);not null" json:"status"`
	DurationMs    *int64          `gorm:"column:duration_ms;type:bigint" json:"duration_ms"`
	CreatedAt     time.Time       `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
}

func (AIToolCallModel) TableName() string { return "ai_tool_calls" }

// AIToolCallModelColumns 定义 AIToolCallModel 的列名，避免手写字符串。
var AIToolCallModelCol = struct {
	ID            string
	TenantID      string
	AIRunID       string
	ToolName      string
	Arguments     string
	ResultSummary string
	Status        string
	DurationMs    string
	CreatedAt     string
}{
	ID:            "id",
	TenantID:      "tenant_id",
	AIRunID:       "ai_run_id",
	ToolName:      "tool_name",
	Arguments:     "arguments",
	ResultSummary: "result_summary",
	Status:        "status",
	DurationMs:    "duration_ms",
	CreatedAt:     "created_at",
}

// NewAIToolCallModel 构造 AIToolCallModel 的零值实例。
func NewAIToolCallModel() *AIToolCallModel { return &AIToolCallModel{} }
