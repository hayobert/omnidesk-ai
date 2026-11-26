// 本文件集中定义 handler 层的 HTTP 请求/响应 DTO。
// 类型按模块顺序排列（ai、analytics、auth、channel、conversation、crm、customer、
// integration、knowledge、marketing、member、observability、platform、quality、
// realtime、supportops、ticket、workflow 等），与 internal/handler 下的模块一一对应。
// logic 与 repo 之间复用的输入/输出结构仍放在 requestcontract.go / responsecontract.go。
package contract

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/model"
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
	Subscription *model.BillingSubscriptionModel `json:"subscription"`
	Plan         model.BillingPlanModel          `json:"plan"`
	Status       string                          `json:"status,omitempty"`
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

// CreateChannelRequest is a handler HTTP DTO.
type CreateChannelRequest struct {
	Name           string          `json:"name" binding:"required"`
	Type           string          `json:"type" binding:"required"`
	AllowedOrigins []string        `json:"allowed_origins"`
	Config         json.RawMessage `json:"config"`
}

// UpdateChannelRequest is a handler HTTP DTO.
type UpdateChannelRequest struct {
	Name           *string         `json:"name"`
	AllowedOrigins *[]string       `json:"allowed_origins"`
	Config         json.RawMessage `json:"config"`
	Status         *string         `json:"status"`
}

// CreateAPIKeyRequest is a handler HTTP DTO.
type CreateAPIKeyRequest struct {
	Name      string     `json:"name" binding:"required"`
	Scopes    []string   `json:"scopes" binding:"required"`
	ExpiresAt *time.Time `json:"expires_at"`
}

// ApiInboundMessageRequest is a handler HTTP DTO.
type ApiInboundMessageRequest struct {
	ExternalCustomerID string  `json:"external_customer_id" binding:"required"`
	DisplayName        *string `json:"display_name"`
	Email              *string `json:"email"`
	Subject            *string `json:"subject"`
	Content            string  `json:"content" binding:"required"`
	ClientMessageID    *string `json:"client_message_id"`
}

// WebSessionRequest is a handler HTTP DTO.
type WebSessionRequest struct {
	DisplayName *string `json:"display_name"`
	Email       *string `json:"email"`
}

// VisitorMessageRequest is a handler HTTP DTO.
type VisitorMessageRequest struct {
	Content         string  `json:"content" binding:"required"`
	ClientMessageID *string `json:"client_message_id"`
}

// ChannelMessageItem is a handler HTTP DTO.
type ChannelMessageItem struct {
	ID              uuid.UUID `json:"id"`
	ConversationID  uuid.UUID `json:"conversation_id"`
	SenderType      string    `json:"sender_type"`
	MessageType     string    `json:"message_type"`
	Content         *string   `json:"content"`
	SequenceNo      int64     `json:"sequence_no"`
	Status          string    `json:"status"`
	ClientMessageID *string   `json:"client_message_id,omitempty"`
	CreatedAt       time.Time `json:"created_at"`
}

// BootstrapResponse is a handler HTTP DTO.
type BootstrapResponse struct {
	ChannelID uuid.UUID       `json:"channel_id"`
	Type      string          `json:"type"`
	Config    json.RawMessage `json:"config"`
}

// VisitorSessionResponse is a handler HTTP DTO.
type VisitorSessionResponse struct {
	VisitorID      string    `json:"visitor_id"`
	CustomerID     uuid.UUID `json:"customer_id"`
	ConversationID uuid.UUID `json:"conversation_id"`
	AccessToken    string    `json:"access_token"`
	TokenType      string    `json:"token_type"`
	ExpiresAt      time.Time `json:"expires_at"`
}

// ApiKeyCreatedResponse is a handler HTTP DTO.
type ApiKeyCreatedResponse struct {
	ID        uuid.UUID  `json:"id"`
	Name      string     `json:"name"`
	KeyPrefix string     `json:"key_prefix"`
	Scopes    []string   `json:"scopes"`
	ExpiresAt *time.Time `json:"expires_at"`
	CreatedAt time.Time  `json:"created_at"`
	APIKey    string     `json:"api_key"`
}

// ApiKeyListItemResponse is a handler HTTP DTO.
type ApiKeyListItemResponse struct {
	ID         uuid.UUID  `json:"id"`
	Name       string     `json:"name"`
	KeyPrefix  string     `json:"key_prefix"`
	Scopes     []string   `json:"scopes"`
	LastUsedAt *time.Time `json:"last_used_at"`
	ExpiresAt  *time.Time `json:"expires_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// RevokeAPIKeyResponse is a handler HTTP DTO.
type RevokeAPIKeyResponse struct {
	ID      uuid.UUID `json:"id"`
	Revoked bool      `json:"revoked"`
}

// MessageListResponse is a handler HTTP DTO.
type MessageListResponse struct {
	Items             []ChannelMessageItem `json:"items"`
	NextAfterSequence int64                `json:"next_after_sequence"`
	HasMore           bool                 `json:"has_more"`
}

// ApiIngestResponse is a handler HTTP DTO.
type ApiIngestResponse struct {
	CustomerID     uuid.UUID          `json:"customer_id"`
	ConversationID uuid.UUID          `json:"conversation_id"`
	Message        ChannelMessageItem `json:"message"`
}

// ApiIngestDuplicateResponse is a handler HTTP DTO.
type ApiIngestDuplicateResponse struct {
	CustomerID     uuid.UUID          `json:"customer_id"`
	ConversationID uuid.UUID          `json:"conversation_id"`
	Message        ChannelMessageItem `json:"message"`
	Duplicate      bool               `json:"duplicate"`
}

// CreateRequest is a handler HTTP DTO.
type CreateRequest struct {
	CustomerID   uuid.UUID `json:"customer_id" binding:"required"`
	ChannelID    uuid.UUID `json:"channel_id" binding:"required"`
	Subject      *string   `json:"subject"`
	Priority     int16     `json:"priority"`
	HandlingMode string    `json:"handling_mode"`
}

// StatusRequest is a handler HTTP DTO.
type StatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// PriorityRequest is a handler HTTP DTO.
type PriorityRequest struct {
	Priority int16 `json:"priority"`
}

// AssignRequest is a handler HTTP DTO.
type AssignRequest struct {
	AgentID uuid.UUID `json:"agent_id" binding:"required"`
}

// SendMessageRequest is a handler HTTP DTO.
type SendMessageRequest struct {
	Content         string         `json:"content" binding:"required"`
	ClientMessageID *string        `json:"client_message_id"`
	Metadata        map[string]any `json:"metadata"`
}

// ConversationItem is a handler HTTP DTO.
type ConversationItem struct {
	model.ConversationModel
	CustomerName *string `json:"customer_name"`
	ChannelName  string  `json:"channel_name"`
	AssigneeName *string `json:"assignee_name"`
}

// AttributeRequest is a handler HTTP DTO.
type AttributeRequest struct {
	Value json.RawMessage `json:"value" binding:"required"`
}

// CriteriaRequest is a handler HTTP DTO.
type CriteriaRequest struct {
	LifecycleStage    string `json:"lifecycle_stage"`
	EmailPresent      *bool  `json:"email_present"`
	TagID             string `json:"tag_id"`
	CreatedWithinDays int    `json:"created_within_days"`
	InactiveDays      int    `json:"inactive_days"`
}

// SegmentInput is a handler HTTP DTO.
type SegmentInput struct {
	Name        string          `json:"name" binding:"required"`
	Description string          `json:"description"`
	Criteria    CriteriaRequest `json:"criteria"`
}

// SegmentMembersRequest is a handler HTTP DTO.
type SegmentMembersRequest struct {
	CustomerIDs []string `json:"customer_ids" binding:"required"`
}

// SegmentMembersResponse is a handler HTTP DTO.
type SegmentMembersResponse struct {
	Updated int `json:"updated"`
}

// FollowupInput is a handler HTTP DTO.
type FollowupInput struct {
	CustomerID     string     `json:"customer_id"`
	AssignedUserID string     `json:"assigned_user_id"`
	Title          string     `json:"title" binding:"required"`
	Description    string     `json:"description"`
	Priority       string     `json:"priority"`
	DueAt          *time.Time `json:"due_at"`
}

// FollowupStatusRequest is a handler HTTP DTO.
type FollowupStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// LifecycleRequest is a handler HTTP DTO.
type LifecycleRequest struct {
	Stage  string `json:"stage" binding:"required"`
	Reason string `json:"reason"`
}

// OwnerRequest is a handler HTTP DTO.
type OwnerRequest struct {
	OwnerUserID string `json:"owner_user_id"`
}

// CrmDeletedResponse is a handler HTTP DTO.
type CrmDeletedResponse struct {
	Deleted bool `json:"deleted"`
}

// CrmArchivedResponse is a handler HTTP DTO.
type CrmArchivedResponse struct {
	Archived bool `json:"archived"`
}

// CrmUpdatedResponse is a handler HTTP DTO.
type CrmUpdatedResponse struct {
	Updated bool `json:"updated"`
}

// SegmentResponse is a handler HTTP DTO.
type SegmentResponse struct {
	model.CustomerSegmentModel
	CustomerCount int64 `json:"customer_count"`
}

// SegmentCustomersResponse is a handler HTTP DTO.
type SegmentCustomersResponse struct {
	Items []model.CustomerModel `json:"items"`
	Count int                   `json:"count"`
	Limit int                   `json:"limit"`
}

// LifecycleResultResponse is a handler HTTP DTO.
type LifecycleResultResponse struct {
	CustomerID     uuid.UUID `json:"customer_id"`
	LifecycleStage string    `json:"lifecycle_stage"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// StageCountResponse is a handler HTTP DTO.
type StageCountResponse struct {
	Stage string `json:"stage"`
	Count int64  `json:"count"`
}

// FollowupsResponse is a handler HTTP DTO.
type FollowupsResponse struct {
	Open      int64 `json:"open"`
	Overdue   int64 `json:"overdue"`
	Completed int64 `json:"completed"`
}

// EngagementResponse is a handler HTTP DTO.
type EngagementResponse struct {
	TotalCustomers     int64 `json:"total_customers"`
	RecentlyContacted  int64 `json:"recently_contacted_30d"`
	RepeatCustomers    int64 `json:"repeat_customers"`
	TotalConversations int64 `json:"total_conversations"`
}

// CrmOverviewResponse is a handler HTTP DTO.
type CrmOverviewResponse struct {
	Lifecycle  []StageCountResponse `json:"lifecycle"`
	Followups  FollowupsResponse    `json:"followups"`
	Engagement EngagementResponse   `json:"engagement"`
}

// OwnerResultResponse is a handler HTTP DTO.
type OwnerResultResponse struct {
	CustomerID  uuid.UUID `json:"customer_id"`
	OwnerUserID any       `json:"owner_user_id"`
}

// CreateCustomerRequest is a handler HTTP DTO.
type CreateCustomerRequest struct {
	DisplayName *string         `json:"display_name"`
	Email       *string         `json:"email"`
	Phone       *string         `json:"phone"`
	Metadata    json.RawMessage `json:"metadata"`
}

// UpdateCustomerRequest is a handler HTTP DTO.
type UpdateCustomerRequest struct {
	// Omitted or null fields remain unchanged. An empty string clears nullable fields.
	DisplayName *string          `json:"display_name"`
	Email       *string          `json:"email"`
	Phone       *string          `json:"phone"`
	Metadata    *json.RawMessage `json:"metadata"`
}

// CreateCustomerContactRequest is a handler HTTP DTO.
type CreateCustomerContactRequest struct {
	ContactType string          `json:"contact_type"`
	Value       string          `json:"value"`
	Label       *string         `json:"label"`
	IsPrimary   bool            `json:"is_primary"`
	Metadata    json.RawMessage `json:"metadata"`
}

// UpdateCustomerContactRequest is a handler HTTP DTO.
type UpdateCustomerContactRequest struct {
	Value    *string          `json:"value"`
	Label    *string          `json:"label"`
	Metadata *json.RawMessage `json:"metadata"`
}

// AttachCustomerIdentityRequest is a handler HTTP DTO.
type AttachCustomerIdentityRequest struct {
	ChannelID  uuid.UUID `json:"channel_id"`
	ExternalID string    `json:"external_id"`
}

// CreateCustomerNoteRequest is a handler HTTP DTO.
type CreateCustomerNoteRequest struct {
	Content string `json:"content"`
}

// UpdateCustomerNoteRequest is a handler HTTP DTO.
type UpdateCustomerNoteRequest struct {
	Content string `json:"content"`
}

// CreateCustomerTagRequest is a handler HTTP DTO.
type CreateCustomerTagRequest struct {
	Name        string  `json:"name"`
	Color       *string `json:"color"`
	Description *string `json:"description"`
}

// AttachCustomerTagsRequest is a handler HTTP DTO.
type AttachCustomerTagsRequest struct {
	TagIDs []uuid.UUID `json:"tag_ids"`
}

// CustomerResponse is a handler HTTP DTO.
type CustomerResponse struct {
	ID          uuid.UUID       `json:"id"`
	DisplayName *string         `json:"display_name,omitempty"`
	Email       *string         `json:"email,omitempty"`
	Phone       *string         `json:"phone,omitempty"`
	Metadata    json.RawMessage `json:"metadata"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// CustomerIdentityResponse is a handler HTTP DTO.
type CustomerIdentityResponse struct {
	ID         uuid.UUID `json:"id"`
	ChannelID  uuid.UUID `json:"channel_id"`
	ExternalID string    `json:"external_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// CustomerDetailResponse is a handler HTTP DTO.
type CustomerDetailResponse struct {
	CustomerResponse
	Identities []CustomerIdentityResponse `json:"identities"`
}

// CustomerContactResponse is a handler HTTP DTO.
type CustomerContactResponse struct {
	ID          uuid.UUID       `json:"id"`
	CustomerID  uuid.UUID       `json:"customer_id"`
	ContactType string          `json:"contact_type"`
	Value       string          `json:"value"`
	Label       *string         `json:"label,omitempty"`
	IsPrimary   bool            `json:"is_primary"`
	IsVerified  bool            `json:"is_verified"`
	VerifiedAt  *time.Time      `json:"verified_at,omitempty"`
	Metadata    json.RawMessage `json:"metadata"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
}

// CustomerContactLookupItem is a handler HTTP DTO.
type CustomerContactLookupItem struct {
	ContactID   uuid.UUID `json:"contact_id"`
	CustomerID  uuid.UUID `json:"customer_id"`
	DisplayName *string   `json:"display_name,omitempty"`
	Email       *string   `json:"email,omitempty"`
	Phone       *string   `json:"phone,omitempty"`
	ContactType string    `json:"contact_type"`
	Value       string    `json:"value"`
	IsPrimary   bool      `json:"is_primary"`
	IsVerified  bool      `json:"is_verified"`
}

// CustomerChannelIdentityResponse is a handler HTTP DTO.
type CustomerChannelIdentityResponse struct {
	ID          uuid.UUID `json:"id"`
	CustomerID  uuid.UUID `json:"customer_id"`
	ChannelID   uuid.UUID `json:"channel_id"`
	ChannelName string    `json:"channel_name"`
	ChannelType string    `json:"channel_type"`
	ExternalID  string    `json:"external_id"`
	CreatedAt   time.Time `json:"created_at"`
}

// IdentityCustomerSummary is a handler HTTP DTO.
type IdentityCustomerSummary struct {
	ID          uuid.UUID `json:"id"`
	DisplayName *string   `json:"display_name,omitempty"`
	Email       *string   `json:"email,omitempty"`
	Phone       *string   `json:"phone,omitempty"`
}

// ResolvedCustomerChannelIdentityResponse is a handler HTTP DTO.
type ResolvedCustomerChannelIdentityResponse struct {
	Identity CustomerChannelIdentityResponse `json:"identity"`
	Customer IdentityCustomerSummary         `json:"customer"`
}

// CustomerNoteResponse is a handler HTTP DTO.
type CustomerNoteResponse struct {
	ID         uuid.UUID `json:"id"`
	CustomerID uuid.UUID `json:"customer_id"`
	AuthorID   uuid.UUID `json:"author_id"`
	Content    string    `json:"content"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

// CustomerTagResponse is a handler HTTP DTO.
type CustomerTagResponse struct {
	ID          uuid.UUID  `json:"id"`
	Name        string     `json:"name"`
	Color       *string    `json:"color,omitempty"`
	Description *string    `json:"description,omitempty"`
	CreatedBy   *uuid.UUID `json:"created_by,omitempty"`
	CreatedAt   time.Time  `json:"created_at"`
	UpdatedAt   time.Time  `json:"updated_at"`
}

// CreateIntegrationRequest is a handler HTTP DTO.
type CreateIntegrationRequest struct {
	Provider          string            `json:"provider" binding:"required"`
	ExternalAccountID string            `json:"external_account_id"`
	Credentials       map[string]string `json:"credentials" binding:"required"`
	WebhookSecret     string            `json:"webhook_secret"`
}

// TelegramUpdate is a handler HTTP DTO.
type TelegramUpdate struct {
	UpdateID int64 `json:"update_id"`
	Message  struct {
		MessageID int64  `json:"message_id"`
		Text      string `json:"text"`
		From      struct {
			ID        int64  `json:"id"`
			FirstName string `json:"first_name"`
		} `json:"from"`
		Chat struct {
			ID int64 `json:"id"`
		} `json:"chat"`
	} `json:"message"`
}

// IntegrationResponse is a handler HTTP DTO.
type IntegrationResponse struct {
	ID                uuid.UUID `json:"id"`
	ChannelID         uuid.UUID `json:"channel_id"`
	Provider          string    `json:"provider"`
	ExternalAccountID *string   `json:"external_account_id,omitempty"`
	Status            string    `json:"status"`
	CreatedAt         time.Time `json:"created_at"`
	UpdatedAt         time.Time `json:"updated_at"`
}

// KbRequest is a handler HTTP DTO.
type KbRequest struct {
	Name        string  `json:"name" binding:"required"`
	Description *string `json:"description"`
}

// StatusRequest is a handler HTTP DTO.
type KnowledgeStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// TextDocumentRequest is a handler HTTP DTO.
type TextDocumentRequest struct {
	Filename string `json:"filename" binding:"required"`
	Content  string `json:"content" binding:"required"`
}

// SearchRequest is a handler HTTP DTO.
type SearchRequest struct {
	Query string `json:"query" binding:"required"`
	TopK  int    `json:"top_k"`
}

// KnowledgeStatusResponse is a handler HTTP DTO.
type KnowledgeStatusResponse struct {
	ID     uuid.UUID `json:"id"`
	Status string    `json:"status"`
}

// IngestTextResponse is a handler HTTP DTO.
type IngestTextResponse struct {
	DocumentID uuid.UUID `json:"document_id"`
	Filename   string    `json:"filename"`
	IndexJobID uuid.UUID `json:"index_job_id"`
	Status     string    `json:"status"`
}

// UploadDocumentResponse is a handler HTTP DTO.
type UploadDocumentResponse struct {
	ChecksumSHA256  string    `json:"checksum_sha256"`
	DocumentID      uuid.UUID `json:"document_id"`
	FileSize        int       `json:"file_size"`
	Filename        string    `json:"filename"`
	IndexJobID      uuid.UUID `json:"index_job_id"`
	KnowledgeBaseID uuid.UUID `json:"knowledge_base_id"`
	MimeType        string    `json:"mime_type"`
	Status          string    `json:"status"`
}

// UploadVersionResponse is a handler HTTP DTO.
type UploadVersionResponse struct {
	DocumentID uuid.UUID `json:"document_id"`
	Filename   string    `json:"filename"`
	IndexJobID uuid.UUID `json:"index_job_id"`
	Status     string    `json:"status"`
	Version    int32     `json:"version"`
}

// SearchItemResponse is a handler HTTP DTO.
type SearchItemResponse struct {
	KnowledgeBaseID   uuid.UUID `json:"knowledge_base_id"`
	KnowledgeBaseName string    `json:"knowledge_base_name"`
	ChunkID           uuid.UUID `json:"chunk_id"`
	DocumentID        uuid.UUID `json:"document_id"`
	Filename          string    `json:"filename"`
	Content           string    `json:"content"`
	Score             float64   `json:"score"`
	SemanticScore     float64   `json:"semantic_score"`
	LexicalScore      float64   `json:"lexical_score"`
	ChunkIndex        int32     `json:"chunk_index"`
	Source            string    `json:"source"`
}

// SearchPageResponse is a handler HTTP DTO.
type SearchPageResponse struct {
	Items []SearchItemResponse `json:"items"`
	Mode  string               `json:"mode"`
	Query string               `json:"query"`
	TopK  int                  `json:"top_k"`
}

// PaginationResponse is a handler HTTP DTO.
type PaginationResponse struct {
	Page       int   `json:"page"`
	PageSize   int   `json:"page_size"`
	Total      int64 `json:"total"`
	TotalPages int64 `json:"total_pages"`
}

// DocumentPageResponse is a handler HTTP DTO.
type DocumentPageResponse struct {
	Items      []model.DocumentModel `json:"items"`
	Pagination PaginationResponse    `json:"pagination"`
}

// IndexJobResponse is a handler HTTP DTO.
type IndexJobResponse struct {
	ID          uuid.UUID  `json:"id"`
	DocumentID  uuid.UUID  `json:"document_id"`
	Filename    string     `json:"filename"`
	Status      string     `json:"status"`
	Attempts    int32      `json:"attempts"`
	LastError   *string    `json:"last_error"`
	AvailableAt time.Time  `json:"available_at"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
}

// IndexJobsPageResponse is a handler HTTP DTO.
type IndexJobsPageResponse struct {
	Items      []IndexJobResponse `json:"items"`
	Pagination PaginationResponse `json:"pagination"`
}

// IndexStatsResponse is a handler HTTP DTO.
type IndexStatsResponse struct {
	Chunks          int64            `json:"chunks"`
	Documents       map[string]int64 `json:"documents"`
	Jobs            map[string]int64 `json:"jobs"`
	KnowledgeBaseID uuid.UUID        `json:"knowledge_base_id"`
}

// QueuedResponse is a handler HTTP DTO.
type QueuedResponse struct {
	DocumentID uuid.UUID `json:"document_id"`
	JobID      uuid.UUID `json:"job_id"`
	Status     string    `json:"status"`
}

// RetryResponse is a handler HTTP DTO.
type RetryResponse struct {
	Queued int64 `json:"queued"`
}

// DocumentVersionsResponse is a handler HTTP DTO.
type DocumentVersionsResponse struct {
	CurrentVersion int32                        `json:"current_version"`
	Items          []model.DocumentVersionModel `json:"items"`
}

// RestoreResponse is a handler HTTP DTO.
type RestoreResponse struct {
	DocumentID uuid.UUID `json:"document_id"`
	IndexJobID uuid.UUID `json:"index_job_id"`
	Status     string    `json:"status"`
	Version    int32     `json:"version"`
}

// CampaignInput is a handler HTTP DTO.
type CampaignInput struct {
	Channel    string `json:"channel"`
	Name       string `json:"name" binding:"required"`
	Subject    string `json:"subject" binding:"required"`
	BodyHTML   string `json:"body_html"`
	BodyText   string `json:"body_text"`
	SegmentID  string `json:"segment_id"`
	ProviderID string `json:"provider_id"`
}

// TemplateInput is a handler HTTP DTO.
type TemplateInput struct {
	Channel    string `json:"channel"`
	Name       string `json:"name" binding:"required"`
	Category   string `json:"category"`
	Subject    string `json:"subject"`
	BodyHTML   string `json:"body_html"`
	BodyText   string `json:"body_text"`
	ProviderID string `json:"provider_id"`
}

// ConsentInput is a handler HTTP DTO.
type ConsentInput struct {
	CustomerID string `json:"customer_id" binding:"required"`
	Channel    string `json:"channel" binding:"required"`
	Status     string `json:"status" binding:"required"`
	Source     string `json:"source"`
}

// ProviderInput is a handler HTTP DTO.
type ProviderInput struct {
	Channel     string          `json:"channel" binding:"required"`
	Provider    string          `json:"provider" binding:"required"`
	DisplayName string          `json:"display_name" binding:"required"`
	Config      json.RawMessage `json:"config" binding:"required"`
	Enabled     bool            `json:"enabled"`
}

// ProviderUpdateInput is a handler HTTP DTO for editing an existing provider.
type ProviderUpdateInput struct {
	DisplayName string          `json:"display_name" binding:"required"`
	Config      json.RawMessage `json:"config" binding:"required"`
	Enabled     bool            `json:"enabled"`
}

// ScheduleInput is a handler HTTP DTO.
type ScheduleInput struct {
	ScheduledAt time.Time `json:"scheduled_at" binding:"required"`
}

// CampaignResponse is a handler HTTP DTO.
type CampaignResponse struct {
	ID          uuid.UUID  `json:"id"`
	Channel     string     `json:"channel"`
	TenantID    uuid.UUID  `json:"tenant_id"`
	Name        string     `json:"name"`
	Subject     string     `json:"subject"`
	BodyHTML    string     `json:"body_html"`
	BodyText    string     `json:"body_text"`
	SegmentID   *uuid.UUID `json:"segment_id"`
	ProviderID  *uuid.UUID `json:"provider_id"`
	Status      string     `json:"status"`
	ScheduledAt *time.Time `json:"scheduled_at"`
	StartedAt   *time.Time `json:"started_at"`
	CompletedAt *time.Time `json:"completed_at"`
	CreatedAt   time.Time  `json:"created_at"`
	CreatedBy   *uuid.UUID `json:"created_by,omitempty"`
}

// CampaignListItem is a handler HTTP DTO.
type CampaignListItem struct {
	CampaignResponse
	Total   int64 `json:"total"`
	Sent    int64 `json:"sent"`
	Failed  int64 `json:"failed"`
	Opened  int64 `json:"opened"`
	Clicked int64 `json:"clicked"`
}

// AudienceItem is a handler HTTP DTO.
type AudienceItem struct {
	CustomerID uuid.UUID `json:"customer_id"`
	Email      string    `json:"email"`
	Phone      string    `json:"phone"`
}

// RecipientItem is a handler HTTP DTO.
type RecipientItem struct {
	ID           uuid.UUID  `json:"id"`
	Email        string     `json:"email"`
	Phone        string     `json:"phone"`
	Status       string     `json:"status"`
	AttemptCount int        `json:"attempt_count"`
	ErrorMessage string     `json:"error_message"`
	QueuedAt     *time.Time `json:"queued_at"`
	SentAt       *time.Time `json:"sent_at"`
	OpenedAt     *time.Time `json:"opened_at"`
	ClickedAt    *time.Time `json:"clicked_at"`
}

// ConsentItem is a handler HTTP DTO.
type ConsentItem struct {
	CustomerID   uuid.UUID  `json:"customer_id"`
	CustomerName string     `json:"customer_name"`
	Email        string     `json:"email"`
	Channel      string     `json:"channel"`
	Status       string     `json:"status"`
	Source       string     `json:"source"`
	CapturedAt   *time.Time `json:"captured_at"`
	WithdrawnAt  *time.Time `json:"withdrawn_at"`
	Suppressed   bool       `json:"suppressed"`
}

// StatsResponse is a handler HTTP DTO.
type StatsResponse struct {
	Queued     int64 `json:"queued"`
	Sent       int64 `json:"sent"`
	Failed     int64 `json:"failed"`
	Opened     int64 `json:"opened"`
	Clicked    int64 `json:"clicked"`
	Suppressed int64 `json:"suppressed"`
}

// InviteRequest is a handler HTTP DTO.
type InviteRequest struct {
	Email       string   `json:"email" binding:"required"`
	DisplayName string   `json:"display_name" binding:"required"`
	RoleIDs     []string `json:"role_ids" binding:"required"`
}

// InviteLinkRequest is a handler HTTP DTO.
type InviteLinkRequest struct {
	RoleIDs []string `json:"role_ids" binding:"required"`
}

// InviteLinkResponse is a handler HTTP DTO.
type InviteLinkResponse struct {
	InvitationID string    `json:"invitation_id"`
	InviteToken  string    `json:"invite_token"`
	InviteURL    string    `json:"invite_url"`
	ExpiresAt    time.Time `json:"expires_at"`
	RoleIDs      []string  `json:"role_ids"`
}

// InvitationPreviewResponse is a handler HTTP DTO.
type InvitationPreviewResponse struct {
	TenantName string   `json:"tenant_name"`
	TenantSlug string   `json:"tenant_slug"`
	RoleNames  []string `json:"role_names"`
}

// RedeemInvitationRequest is a handler HTTP DTO.
type RedeemInvitationRequest struct {
	Token       string `json:"token" binding:"required"`
	Email       string `json:"email" binding:"required"`
	DisplayName string `json:"display_name" binding:"required"`
	Password    string `json:"password" binding:"required"`
}

// BindInvitationRequest is a handler HTTP DTO.
type BindInvitationRequest struct {
	Token string `json:"token" binding:"required"`
}

// SwitchTenantRequest is a handler HTTP DTO.
type SwitchTenantRequest struct {
	TenantID string `json:"tenant_id" binding:"required"`
}

// WorkspaceItem is a handler HTTP DTO.
type WorkspaceItem struct {
	TenantID   string   `json:"tenant_id"`
	Name       string   `json:"name"`
	Slug       string   `json:"slug"`
	MemberID   string   `json:"member_id"`
	IsPersonal bool     `json:"is_personal"`
	RoleCodes  []string `json:"role_codes"`
}

// AcceptInvitationRequest is a handler HTTP DTO.
type AcceptInvitationRequest struct {
	Token       string `json:"token" binding:"required"`
	DisplayName string `json:"display_name" binding:"required"`
	Password    string `json:"password" binding:"required"`
}

// UpdateStatusRequest is a handler HTTP DTO.
type UpdateStatusRequest struct {
	Status string `json:"status" binding:"required"`
}

// RoleItem is a handler HTTP DTO.
type RoleItem struct {
	ID       uuid.UUID `json:"id"`
	Code     string    `json:"code"`
	Name     string    `json:"name"`
	IsSystem bool      `json:"is_system"`
}

// MemberItem is a handler HTTP DTO.
type MemberItem struct {
	ID          uuid.UUID  `json:"id"`
	Email       string     `json:"email"`
	DisplayName string     `json:"display_name"`
	Avatar      string     `json:"avatar"`
	Status      string     `json:"status"`
	LastLoginAt *time.Time `json:"last_login_at"`
	CreatedAt   time.Time  `json:"created_at"`
	Roles       []RoleItem `json:"roles"`
}

// InvitationItem is a handler HTTP DTO.
type InvitationItem struct {
	ID        uuid.UUID `json:"id"`
	Email     string    `json:"email"`
	UserID    uuid.UUID `json:"user_id"`
	ExpiresAt time.Time `json:"expires_at"`
	CreatedAt time.Time `json:"created_at"`
}

// UpdateTenantRequest is a handler HTTP DTO.
type UpdateTenantRequest struct {
	Status   string `json:"status" binding:"required"`
	PlanCode string `json:"plan_code" binding:"required"`
}

// TenantRowResponse is a handler HTTP DTO.
type TenantRowResponse struct {
	ID                 uuid.UUID `json:"id"`
	Name               string    `json:"name"`
	Slug               string    `json:"slug"`
	Status             string    `json:"status"`
	PlanCode           string    `json:"plan_code"`
	CreatedAt          string    `json:"created_at"`
	UsersCount         int64     `json:"users_count"`
	CustomersCount     int64     `json:"customers_count"`
	ConversationsCount int64     `json:"conversations_count"`
}

// CriterionRequest is a handler HTTP DTO.
type CriterionRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
	Weight      int    `json:"weight"`
	SortOrder   int    `json:"sort_order"`
}

// SettingsUpdateRequest is a handler HTTP DTO.
type SettingsUpdateRequest struct {
	Settings json.RawMessage `json:"settings" binding:"required"`
}

// SettingsResponse is a handler HTTP DTO.
type SettingsResponse struct {
	Settings  json.RawMessage `json:"settings"`
	CreatedAt time.Time       `json:"created_at"`
	UpdatedAt time.Time       `json:"updated_at"`
}

// ScorecardInput is a handler HTTP DTO.
type ScorecardInput struct {
	Name        string             `json:"name" binding:"required"`
	Description string             `json:"description"`
	Criteria    []CriterionRequest `json:"criteria" binding:"required,min=1"`
}

// FlagRequest is a handler HTTP DTO.
type FlagRequest struct {
	Status         string `json:"status" binding:"required"`
	ResolutionNote string `json:"resolution_note"`
}

// QualityUpdatedResponse is a handler HTTP DTO.
type QualityUpdatedResponse struct {
	Updated bool `json:"updated"`
}

// ScorecardResultResponse is a handler HTTP DTO.
type ScorecardResultResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

// DashboardResponse is a handler HTTP DTO.
type DashboardResponse struct {
	Total     int64            `json:"total_reviews"`
	Average   float64          `json:"average_score"`
	Low       int64            `json:"low_score_reviews"`
	OpenFlags int64            `json:"open_flags"`
	Recent    []map[string]any `json:"recent_reviews"`
}

// AssessmentFlagResponse is a handler HTTP DTO.
type AssessmentFlagResponse struct {
	Category       string `json:"category"`
	Severity       string `json:"severity"`
	Evidence       string `json:"evidence"`
	Recommendation string `json:"recommendation"`
}

// AssessmentCriterionResponse is a handler HTTP DTO.
type AssessmentCriterionResponse struct {
	Name     string `json:"name"`
	Score    int    `json:"score"`
	Feedback string `json:"feedback"`
}

// ReviewResultResponse is a handler HTTP DTO.
type ReviewResultResponse struct {
	ID           uuid.UUID                     `json:"id"`
	OverallScore int                           `json:"overall_score"`
	Summary      string                        `json:"summary"`
	Strengths    []string                      `json:"strengths"`
	Improvements []string                      `json:"improvements"`
	Flags        []AssessmentFlagResponse      `json:"flags"`
	Criteria     []AssessmentCriterionResponse `json:"criteria"`
}

// CreateRoleRequest is a handler HTTP DTO.
type CreateRoleRequest struct {
	Code        string `json:"code" binding:"required"`
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// UpdateRoleRequest is a handler HTTP DTO.
type UpdateRoleRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// UpdateRolePermissionsRequest is a handler HTTP DTO.
type UpdateRolePermissionsRequest struct {
	PermissionCodes []string `json:"permission_codes"`
}

// UpdateMemberRolesRequest is a handler HTTP DTO.
type UpdateMemberRolesRequest struct {
	RoleIDs []string `json:"role_ids" binding:"required"`
}

// PermissionsResponse is a handler HTTP DTO.
type PermissionsResponse struct {
	PermissionCodes []string `json:"permission_codes"`
}

// RolePermissionsResponse is a handler HTTP DTO.
type RolePermissionsResponse struct {
	Role            model.RoleModel `json:"role"`
	PermissionCodes []string        `json:"permission_codes"`
}

// UpdatedRolePermissionsResponse is a handler HTTP DTO.
type UpdatedRolePermissionsResponse struct {
	RoleID          uuid.UUID `json:"role_id"`
	PermissionCodes []string  `json:"permission_codes"`
}

// MemberRolesResponse is a handler HTTP DTO.
type MemberRolesResponse struct {
	MemberID uuid.UUID         `json:"member_id"`
	Roles    []model.RoleModel `json:"roles"`
}

// UpdatedMemberRolesResponse is a handler HTTP DTO.
type UpdatedMemberRolesResponse struct {
	MemberID uuid.UUID   `json:"member_id"`
	RoleIDs  []uuid.UUID `json:"role_ids"`
}

// StreamEventResponse is a handler HTTP DTO.
type StreamEventResponse struct {
	ID             uuid.UUID       `json:"id"`
	ConversationID uuid.UUID       `json:"conversation_id"`
	ActorType      string          `json:"actor_type"`
	ActorID        *uuid.UUID      `json:"actor_id"`
	EventType      string          `json:"event_type"`
	Payload        json.RawMessage `json:"payload"`
	CreatedAt      time.Time       `json:"created_at"`
	TraceID        string          `json:"traceId"`
}

// StreamErrorResponse is a handler HTTP DTO.
type StreamErrorResponse struct {
	Code    string `json:"code"`
	TraceID string `json:"traceId"`
}

// PresenceRequest is a handler HTTP DTO.
type PresenceRequest struct {
	Status        string `json:"status" binding:"required"`
	MaxConcurrent int    `json:"max_concurrent"`
}

// TeamRequest is a handler HTTP DTO.
type TeamRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

// MemberRequest is a handler HTTP DTO.
type MemberRequest struct {
	UserID uuid.UUID `json:"user_id" binding:"required"`
}

// NoteRequest is a handler HTTP DTO.
type NoteRequest struct {
	Body string `json:"body" binding:"required"`
}

// QuickReplyRequest is a handler HTTP DTO.
type QuickReplyRequest struct {
	Shortcut   string `json:"shortcut"`
	Title      string `json:"title" binding:"required"`
	Content    string `json:"content" binding:"required"`
	Visibility string `json:"visibility"`
}

// SlaRequest is a handler HTTP DTO.
type SlaRequest struct {
	Name                 string `json:"name" binding:"required"`
	FirstResponseSeconds int    `json:"first_response_seconds"`
	ResolutionSeconds    int    `json:"resolution_seconds"`
	Enabled              bool   `json:"enabled"`
	IsDefault            bool   `json:"is_default"`
}

// AutoAssignRequest is a handler HTTP DTO.
type AutoAssignRequest struct {
	TeamID *uuid.UUID `json:"team_id"`
}

// PresenceResponse is a handler HTTP DTO.
type PresenceResponse struct {
	Status        string    `json:"status"`
	MaxConcurrent int       `json:"max_concurrent"`
	LastSeenAt    time.Time `json:"last_seen_at"`
}

// AgentResponse is a handler HTTP DTO.
type AgentResponse struct {
	ID                      uuid.UUID `json:"id"`
	Email                   string    `json:"email"`
	DisplayName             string    `json:"display_name"`
	Avatar                  string    `json:"avatar"`
	Status                  string    `json:"status"`
	Presence                string    `json:"presence"`
	MaxConcurrent           int       `json:"max_concurrent"`
	ActiveConversations     int       `json:"active_conversations"`
	ResolvedToday           int       `json:"resolved_today"`
	AvgFirstResponseSeconds float64   `json:"avg_first_response_seconds"`
}

// TeamResponse is a handler HTTP DTO.
type TeamResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsDefault   bool      `json:"is_default"`
	MemberCount int       `json:"member_count"`
	CreatedAt   time.Time `json:"created_at"`
}

// TeamCreatedResponse is a handler HTTP DTO.
type TeamCreatedResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	IsDefault   bool      `json:"is_default"`
	CreatedAt   time.Time `json:"created_at"`
}

// TeamUpdatedResponse is a handler HTTP DTO.
type TeamUpdatedResponse struct {
	ID          uuid.UUID `json:"id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
}

// SupportopsDeletedResponse is a handler HTTP DTO.
type SupportopsDeletedResponse struct {
	Deleted bool `json:"deleted"`
}

// TeamMemberResponse is a handler HTTP DTO.
type TeamMemberResponse struct {
	UserID      uuid.UUID `json:"user_id"`
	Email       string    `json:"email"`
	DisplayName string    `json:"display_name"`
	Avatar      string    `json:"avatar"`
	Presence    string    `json:"presence"`
	CreatedAt   time.Time `json:"created_at"`
}

// TeamMemberResultResponse is a handler HTTP DTO.
type TeamMemberResultResponse struct {
	TeamID uuid.UUID `json:"team_id"`
	UserID uuid.UUID `json:"user_id"`
}

// RemovedResponse is a handler HTTP DTO.
type RemovedResponse struct {
	Removed bool `json:"removed"`
}

// NoteResponse is a handler HTTP DTO.
type NoteResponse struct {
	ID         uuid.UUID `json:"id"`
	Body       string    `json:"body"`
	AuthorID   uuid.UUID `json:"author_id"`
	AuthorName string    `json:"author_name"`
	CreatedAt  time.Time `json:"created_at"`
}

// QuickReplyResponse is a handler HTTP DTO.
type QuickReplyResponse struct {
	ID         uuid.UUID `json:"id"`
	Shortcut   string    `json:"shortcut"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Visibility string    `json:"visibility"`
	CreatedBy  uuid.UUID `json:"created_by"`
	CreatedAt  time.Time `json:"created_at"`
}

// QuickReplyCreatedResponse is a handler HTTP DTO.
type QuickReplyCreatedResponse struct {
	ID         uuid.UUID `json:"id"`
	Shortcut   string    `json:"shortcut"`
	Title      string    `json:"title"`
	Content    string    `json:"content"`
	Visibility string    `json:"visibility"`
}

// QuickReplyUpdatedResponse is a handler HTTP DTO.
type QuickReplyUpdatedResponse struct {
	ID      uuid.UUID `json:"id"`
	Updated bool      `json:"updated"`
}

// SupportopsArchivedResponse is a handler HTTP DTO.
type SupportopsArchivedResponse struct {
	Archived bool `json:"archived"`
}

// SlaResponse is a handler HTTP DTO.
type SlaResponse struct {
	ID                   uuid.UUID `json:"id"`
	Name                 string    `json:"name"`
	FirstResponseSeconds int       `json:"first_response_seconds"`
	ResolutionSeconds    int       `json:"resolution_seconds"`
	Enabled              bool      `json:"enabled"`
	IsDefault            bool      `json:"is_default"`
	CreatedAt            time.Time `json:"created_at"`
}

// SlaCreatedResponse is a handler HTTP DTO.
type SlaCreatedResponse struct {
	ID                   uuid.UUID `json:"id"`
	Name                 string    `json:"name"`
	FirstResponseSeconds int       `json:"first_response_seconds"`
	ResolutionSeconds    int       `json:"resolution_seconds"`
	Enabled              bool      `json:"enabled"`
	IsDefault            bool      `json:"is_default"`
}

// SlaUpdatedResponse is a handler HTTP DTO.
type SlaUpdatedResponse struct {
	ID      uuid.UUID `json:"id"`
	Updated bool      `json:"updated"`
}

// SupportopsOverviewResponse is a handler HTTP DTO.
type SupportopsOverviewResponse struct {
	Open                    int64   `json:"open"`
	Pending                 int64   `json:"pending"`
	ResolvedToday           int64   `json:"resolved_today"`
	Unassigned              int64   `json:"unassigned"`
	AvailableAgents         int64   `json:"available_agents"`
	ActiveAgents            int64   `json:"active_agents"`
	SLAAtRisk               int64   `json:"sla_at_risk"`
	SLABreached             int64   `json:"sla_breached"`
	AvgFirstResponseSeconds float64 `json:"avg_first_response_seconds"`
}

// AssignmentResponse is a handler HTTP DTO.
type AssignmentResponse struct {
	ConversationID        uuid.UUID `json:"conversation_id"`
	AgentID               uuid.UUID `json:"agent_id"`
	Unchanged             bool      `json:"unchanged,omitempty"`
	Claimed               bool      `json:"claimed,omitempty"`
	AutomaticallyAssigned bool      `json:"automatically_assigned,omitempty"`
}

// CreateRequest is a handler HTTP DTO.
type TicketCreateRequest struct {
	CustomerID     string     `json:"customer_id" binding:"required"`
	ConversationID *string    `json:"conversation_id"`
	Subject        string     `json:"subject" binding:"required"`
	Description    string     `json:"description"`
	Priority       string     `json:"priority"`
	AssignedUserID *string    `json:"assigned_user_id"`
	DueAt          *time.Time `json:"due_at"`
}

// UpdateRequest is a handler HTTP DTO.
type UpdateRequest struct {
	Subject        *string    `json:"subject"`
	Description    *string    `json:"description"`
	Status         *string    `json:"status"`
	Priority       *string    `json:"priority"`
	AssignedUserID *string    `json:"assigned_user_id"`
	DueAt          *time.Time `json:"due_at"`
}

// CommentRequest is a handler HTTP DTO.
type CommentRequest struct {
	Body       string `json:"body" binding:"required"`
	IsInternal bool   `json:"is_internal"`
}

// TicketItem is a handler HTTP DTO.
type TicketItem struct {
	ID             uuid.UUID  `json:"id"`
	TicketNo       int64      `json:"ticket_no"`
	CustomerID     uuid.UUID  `json:"customer_id"`
	ConversationID *uuid.UUID `json:"conversation_id,omitempty"`
	Subject        string     `json:"subject"`
	Description    string     `json:"description"`
	Status         string     `json:"status"`
	Priority       string     `json:"priority"`
	Source         string     `json:"source"`
	AssignedUserID *uuid.UUID `json:"assigned_user_id,omitempty"`
	DueAt          *time.Time `json:"due_at,omitempty"`
	ResolvedAt     *time.Time `json:"resolved_at,omitempty"`
	ClosedAt       *time.Time `json:"closed_at,omitempty"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// Condition is a handler HTTP DTO.
type Condition struct {
	Field    string          `json:"field"`
	Operator string          `json:"operator"`
	Value    json.RawMessage `json:"value"`
}

// Action is a handler HTTP DTO.
type Action struct {
	Type   string          `json:"type"`
	Config json.RawMessage `json:"config"`
}

// DefinitionRequest is a handler HTTP DTO.
type DefinitionRequest struct {
	Name        string      `json:"name" binding:"required"`
	Description string      `json:"description"`
	Status      string      `json:"status"`
	TriggerType string      `json:"trigger_type" binding:"required"`
	Conditions  []Condition `json:"conditions"`
	Actions     []Action    `json:"actions" binding:"required"`
}

// TestRequest is a handler HTTP DTO.
type TestRequest struct {
	Context map[string]any `json:"context"`
}
