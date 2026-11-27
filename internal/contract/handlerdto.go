// 本文件集中定义 handler 层的 HTTP 请求/响应 DTO。
// 类型按模块顺序排列（ai、analytics、auth、channel、conversation、crm、customer、
// integration、knowledge、marketing、member、observability、platform、quality、
// realtime、supportops、ticket、workflow 等），与 internal/handler 下的模块一一对应。
// logic 与 repo 之间复用的输入/输出结构仍放在 requestcontract.go / responsecontract.go。
package contract

import (
	"encoding/json"
	"github.com/google/uuid"
	"time"
)

// ModelConfigRequest is a handler HTTP DTO.
type ModelConfigRequest struct {
	Provider  string          `json:"provider" binding:"required"`
	ModelName string          `json:"model_name" binding:"required"`
	Purpose   string          `json:"purpose"`
	APIKey    string          `json:"api_key"`
	BaseURL   string          `json:"base_url"`
	Config    json.RawMessage `json:"config"`
	IsDefault bool            `json:"is_default"`
}

// UpdateModelConfigRequest is a handler HTTP DTO.
type UpdateModelConfigRequest struct {
	ModelName *string         `json:"model_name"`
	APIKey    *string         `json:"api_key"`
	BaseURL   *string         `json:"base_url"`
	Config    json.RawMessage `json:"config"`
	Status    *string         `json:"status"`
	IsDefault *bool           `json:"is_default"`
}

// PromptRequest is a handler HTTP DTO.
type PromptRequest struct {
	Name      string          `json:"name" binding:"required"`
	Content   string          `json:"content" binding:"required"`
	Variables json.RawMessage `json:"variables"`
}

// HandlingModeRequest is a handler HTTP DTO.
type HandlingModeRequest struct {
	Mode string `json:"mode" binding:"required"`
}

// ModelConfigItemResponse is a handler HTTP DTO.
type ModelConfigItemResponse struct {
	ID               uuid.UUID       `json:"id"`
	Provider         string          `json:"provider"`
	ModelName        string          `json:"model_name"`
	Purpose          string          `json:"purpose"`
	BaseURL          *string         `json:"base_url"`
	Config           json.RawMessage `json:"config"`
	IsDefault        bool            `json:"is_default"`
	Status           string          `json:"status"`
	APIKeyConfigured bool            `json:"api_key_configured"`
	CreatedAt        time.Time       `json:"created_at"`
	UpdatedAt        time.Time       `json:"updated_at"`
}

// AiStatusResponse is a handler HTTP DTO.
type AiStatusResponse struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status"`
}

// AiDeletedResponse is a handler HTTP DTO.
type AiDeletedResponse struct {
	ID      uuid.UUID `json:"id"`
	Deleted bool      `json:"deleted"`
}

// TestModelResponse is a handler HTTP DTO.
type TestModelResponse struct {
	Success   bool   `json:"success"`
	Provider  string `json:"provider"`
	ModelName string `json:"model_name"`
	Response  string `json:"response"`
	LatencyMS int64  `json:"latency_ms"`
	Usage     *any   `json:"usage"`
}

// SavedReportRequest is a handler HTTP DTO.
type SavedReportRequest struct {
	Name       string          `json:"name" binding:"required"`
	ReportType string          `json:"report_type" binding:"required"`
	Config     json.RawMessage `json:"config"`
}

// TrendItemResponse is a handler HTTP DTO.
type TrendItemResponse struct {
	Date     time.Time `json:"date"`
	Created  int64     `json:"created"`
	Resolved int64     `json:"resolved"`
	Messages int64     `json:"messages"`
}

// ChannelMetricResponse is a handler HTTP DTO.
type ChannelMetricResponse struct {
	Name          string `json:"name"`
	Type          string `json:"type"`
	Conversations int64  `json:"conversations"`
	Resolved      int64  `json:"resolved"`
	Messages      int64  `json:"messages"`
	Customers     int64  `json:"customers"`
}

// AgentMetricResponse is a handler HTTP DTO.
type AgentMetricResponse struct {
	AgentID                 uuid.UUID `json:"agent_id"`
	Name                    string    `json:"name"`
	Email                   string    `json:"email"`
	Assigned                int64     `json:"assigned"`
	Resolved                int64     `json:"resolved"`
	Active                  int64     `json:"active"`
	Messages                int64     `json:"messages"`
	AvgFirstResponseSeconds float64   `json:"avg_first_response_seconds"`
}

// AiUsageItemResponse is a handler HTTP DTO.
type AiUsageItemResponse struct {
	Provider     string  `json:"provider"`
	Model        string  `json:"model"`
	Runs         int64   `json:"runs"`
	Succeeded    int64   `json:"succeeded"`
	Failed       int64   `json:"failed"`
	InputTokens  int64   `json:"input_tokens"`
	OutputTokens int64   `json:"output_tokens"`
	AvgLatencyMS float64 `json:"avg_latency_ms"`
}

// CustomerSummaryResponse is a handler HTTP DTO.
type CustomerSummaryResponse struct {
	NewCustomers    int64 `json:"new_customers"`
	ActiveCustomers int64 `json:"active_customers"`
	RepeatCustomers int64 `json:"repeat_customers"`
}

// TopCustomerResponse is a handler HTTP DTO.
type TopCustomerResponse struct {
	CustomerID    uuid.UUID `json:"customer_id"`
	Name          string    `json:"name"`
	Email         string    `json:"email"`
	Conversations int64     `json:"conversations"`
	LastContact   time.Time `json:"last_contact"`
}

// CustomersDataResponse is a handler HTTP DTO.
type CustomersDataResponse struct {
	Range        map[string]any          `json:"range"`
	Summary      CustomerSummaryResponse `json:"summary"`
	TopCustomers []TopCustomerResponse   `json:"top_customers"`
}

// AttachmentItemResponse is a handler HTTP DTO.
type AttachmentItemResponse struct {
	ID        uuid.UUID `json:"id"`
	MessageID uuid.UUID `json:"message_id"`
	Filename  string    `json:"filename"`
	MimeType  string    `json:"mime_type"`
	FileSize  int64     `json:"file_size"`
	CreatedAt time.Time `json:"created_at"`
}

// UploadResponse is a handler HTTP DTO.
type UploadResponse struct {
	ID             uuid.UUID `json:"id"`
	MessageID      uuid.UUID `json:"message_id"`
	Filename       string    `json:"filename"`
	MimeType       string    `json:"mime_type"`
	FileSize       int64     `json:"file_size"`
	ChecksumSHA256 string    `json:"checksum_sha256"`
}

// RegisterRequest is a handler HTTP DTO.
type RegisterRequest struct {
	TenantName  string `json:"tenant_name" binding:"required"`
	TenantSlug  string `json:"tenant_slug" binding:"required"`
	DisplayName string `json:"display_name" binding:"required"`
	Email       string `json:"email" binding:"required"`
	Password    string `json:"password" binding:"required"`
}

// LoginRequest is a handler HTTP DTO.
// TenantSlug is optional: when omitted, the login flow resolves the account's
// default workspace (personal space preferred, then first joined space).
type LoginRequest struct {
	TenantSlug string `json:"tenant_slug"`
	Email      string `json:"email" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

// RefreshRequest is a handler HTTP DTO.
type RefreshRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// LogoutRequest is a handler HTTP DTO.
type LogoutRequest struct {
	RefreshToken string `json:"refresh_token" binding:"required"`
}

// AuthResponse is a handler HTTP DTO.
type AuthResponse struct {
	AccessToken  string         `json:"access_token"`
	RefreshToken string         `json:"refresh_token"`
	TokenType    string         `json:"token_type"`
	ExpiresIn    int64          `json:"expires_in"`
	User         UserResponse   `json:"user"`
	Tenant       TenantResponse `json:"tenant"`
}

// UserResponse is a handler HTTP DTO.
type UserResponse struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"display_name"`
	Avatar      string `json:"avatar"`
	Status      string `json:"status"`
}

// TenantResponse is a handler HTTP DTO.
type TenantResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

// MeResponse is a handler HTTP DTO.
type MeResponse struct {
	User   UserResponse   `json:"user"`
	Tenant TenantResponse `json:"tenant"`
}

// ProfileUpdateRequest is a handler HTTP DTO.
type ProfileUpdateRequest struct {
	DisplayName *string `json:"display_name"`
	Avatar      *string `json:"avatar"`
}

// PasswordChangeRequest is a handler HTTP DTO.
type PasswordChangeRequest struct {
	CurrentPassword string `json:"current_password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
}

// WorkspaceRenameRequest is a handler HTTP DTO.
type WorkspaceRenameRequest struct {
	Name string `json:"name" binding:"required"`
}

// AvatarUploadResponse is a handler HTTP DTO.
type AvatarUploadResponse struct {
	Avatar string `json:"avatar"`
}

// SubscriptionResponse is a handler HTTP DTO.
type SubscriptionResponse struct {
	Subscription *APIBillingSubscription `json:"subscription"`
	Plan         APIBillingPlan          `json:"plan"`
	Status       string                  `json:"status,omitempty"`
}

// UsageResponse is a handler HTTP DTO.
type UsageResponse struct {
	PeriodStart string              `json:"period_start"`
	PeriodEnd   string              `json:"period_end"`
	Items       []UsageItemResponse `json:"items"`
	Limits      json.RawMessage     `json:"limits"`
}

// UsageItemResponse is a handler HTTP DTO.
type UsageItemResponse struct {
	Metric   string `json:"metric"`
	Quantity int64  `json:"quantity"`
	Unit     string `json:"unit"`
}
