package contract

import (
	"encoding/json"
	"github.com/google/uuid"
	"time"
)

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
	Role            APIRole  `json:"role"`
	PermissionCodes []string `json:"permission_codes"`
}

// UpdatedRolePermissionsResponse is a handler HTTP DTO.
type UpdatedRolePermissionsResponse struct {
	RoleID          uuid.UUID `json:"role_id"`
	PermissionCodes []string  `json:"permission_codes"`
}

// MemberRolesResponse is a handler HTTP DTO.
type MemberRolesResponse struct {
	MemberID uuid.UUID `json:"member_id"`
	Roles    []APIRole `json:"roles"`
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
