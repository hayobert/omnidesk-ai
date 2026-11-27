package contract

import (
	"encoding/json"
	"github.com/google/uuid"
	"time"
)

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
	APIConversation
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
	APICustomerSegment
	CustomerCount int64 `json:"customer_count"`
}

// SegmentCustomersResponse is a handler HTTP DTO.
type SegmentCustomersResponse struct {
	Items []APICustomer `json:"items"`
	Count int           `json:"count"`
	Limit int           `json:"limit"`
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
