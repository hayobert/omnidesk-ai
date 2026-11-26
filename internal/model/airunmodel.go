package model

import (
	"time"

	"github.com/google/uuid"
)

// AIRunModel maps to the public.ai_runs table.
type AIRunModel struct {
	ID              uuid.UUID  `gorm:"column:id;type:uuid;primaryKey;not null;default:gen_random_uuid()" json:"id"`
	TenantID        uuid.UUID  `gorm:"column:tenant_id;type:uuid;not null" json:"tenant_id"`
	ConversationID  uuid.UUID  `gorm:"column:conversation_id;type:uuid;not null" json:"conversation_id"`
	InputMessageID  uuid.UUID  `gorm:"column:input_message_id;type:uuid;not null" json:"input_message_id"`
	OutputMessageID *uuid.UUID `gorm:"column:output_message_id;type:uuid" json:"output_message_id"`
	ModelConfigID   *uuid.UUID `gorm:"column:model_config_id;type:uuid" json:"model_config_id"`
	PromptVersionID *uuid.UUID `gorm:"column:prompt_version_id;type:uuid" json:"prompt_version_id"`
	Provider        *string    `gorm:"column:provider;type:varchar(64)" json:"provider"`
	ModelName       *string    `gorm:"column:model_name;type:varchar(128)" json:"model_name"`
	Status          string     `gorm:"column:status;type:varchar(20);not null" json:"status"`
	AttemptCount    int32      `gorm:"column:attempt_count;not null" json:"attempt_count"`
	InputTokens     int32      `gorm:"column:input_tokens;type:integer;not null" json:"input_tokens"`
	OutputTokens    int32      `gorm:"column:output_tokens;type:integer;not null" json:"output_tokens"`
	LatencyMs       *int64     `gorm:"column:latency_ms;type:bigint" json:"latency_ms"`
	ErrorCode       *string    `gorm:"column:error_code;type:varchar(64)" json:"error_code"`
	ErrorMessage    *string    `gorm:"column:error_message;type:text" json:"error_message"`
	TraceID         *string    `gorm:"column:trace_id;type:varchar(64)" json:"trace_id"`
	CreatedAt       time.Time  `gorm:"column:created_at;type:timestamptz;not null;default:now()" json:"created_at"`
	CompletedAt     *time.Time `gorm:"column:completed_at;type:timestamptz" json:"completed_at"`
}

func (AIRunModel) TableName() string { return "ai_runs" }

// AIRunModelColumns 定义 AIRunModel 的列名，避免手写字符串。
var AIRunModelCol = struct {
	ID              string
	TenantID        string
	ConversationID  string
	InputMessageID  string
	OutputMessageID string
	ModelConfigID   string
	PromptVersionID string
	Provider        string
	ModelName       string
	Status          string
	AttemptCount    string
	InputTokens     string
	OutputTokens    string
	LatencyMs       string
	ErrorCode       string
	ErrorMessage    string
	TraceID         string
	CreatedAt       string
	CompletedAt     string
}{
	ID:              "id",
	TenantID:        "tenant_id",
	ConversationID:  "conversation_id",
	InputMessageID:  "input_message_id",
	OutputMessageID: "output_message_id",
	ModelConfigID:   "model_config_id",
	PromptVersionID: "prompt_version_id",
	Provider:        "provider",
	ModelName:       "model_name",
	Status:          "status",
	AttemptCount:    "attempt_count",
	InputTokens:     "input_tokens",
	OutputTokens:    "output_tokens",
	LatencyMs:       "latency_ms",
	ErrorCode:       "error_code",
	ErrorMessage:    "error_message",
	TraceID:         "trace_id",
	CreatedAt:       "created_at",
	CompletedAt:     "completed_at",
}

// NewAIRunModel 构造 AIRunModel 的零值实例。
func NewAIRunModel() *AIRunModel { return &AIRunModel{} }
