package contract

import (
	"encoding/json"
	"github.com/google/uuid"
	"time"
)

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

// TicketCreateRequest is a handler HTTP DTO.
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
