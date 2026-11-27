// Package contract 中的 API 值类型：与持久层模型字段一致，但不依赖 internal/model。
// 这些类型只描述 HTTP 契约；gorm 标签属于持久层，不应出现在这一层。
package contract

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
)

// APIBillingPlan 是 BillingPlanModel 的 API 侧值类型。
type APIBillingPlan struct {
	ID              uuid.UUID       `json:"id"`
	Code            string          `json:"code"`
	Name            string          `json:"name"`
	Description     *string         `json:"description,omitempty"`
	Currency        string          `json:"currency"`
	PriceMinor      int64           `json:"price_minor"`
	BillingInterval string          `json:"billing_interval"`
	Limits          json.RawMessage `json:"limits"`
	Features        json.RawMessage `json:"features"`
	IsActive        bool            `json:"is_active"`
	CreatedAt       time.Time       `json:"created_at"`
	UpdatedAt       time.Time       `json:"updated_at"`
}

// APIBillingSubscription 是 BillingSubscriptionModel 的 API 侧值类型。
type APIBillingSubscription struct {
	ID                     uuid.UUID `json:"id"`
	TenantID               uuid.UUID `json:"tenant_id"`
	PlanID                 uuid.UUID `json:"plan_id"`
	Status                 string    `json:"status"`
	Currency               string    `json:"currency"`
	CurrentPeriodStart     time.Time `json:"current_period_start"`
	CurrentPeriodEnd       time.Time `json:"current_period_end"`
	CancelAtPeriodEnd      bool      `json:"cancel_at_period_end"`
	ExternalCustomerID     *string   `json:"-"`
	ExternalSubscriptionID *string   `json:"-"`
	CreatedAt              time.Time `json:"created_at"`
	UpdatedAt              time.Time `json:"updated_at"`
}

// APIChannel 是 ChannelModel 的 API 侧值类型。
type APIChannel struct {
	ID             uuid.UUID       `json:"id"`
	TenantID       uuid.UUID       `json:"tenant_id"`
	Name           string          `json:"name"`
	Type           string          `json:"type"`
	PublicKey      string          `json:"public_key"`
	AllowedOrigins APIStringArray  `json:"allowed_origins"`
	Config         json.RawMessage `json:"config"`
	Status         string          `json:"status"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
}

// APIConversationAssignment 是 ConversationAssignmentModel 的 API 侧值类型。
type APIConversationAssignment struct {
	ID             uuid.UUID  `json:"id"`
	TenantID       uuid.UUID  `json:"tenant_id"`
	ConversationID uuid.UUID  `json:"conversation_id"`
	AgentID        uuid.UUID  `json:"agent_id"`
	AssignedBy     *uuid.UUID `json:"assigned_by"`
	AssignedAt     time.Time  `json:"assigned_at"`
	UnassignedAt   *time.Time `json:"unassigned_at"`
}

// APIConversation 是 ConversationModel 的 API 侧值类型。
type APIConversation struct {
	ID             uuid.UUID  `json:"id"`
	TenantID       uuid.UUID  `json:"tenant_id"`
	CustomerID     uuid.UUID  `json:"customer_id"`
	ChannelID      uuid.UUID  `json:"channel_id"`
	Subject        *string    `json:"subject"`
	Status         string     `json:"status"`
	HandlingMode   string     `json:"handling_mode"`
	Priority       int16      `json:"priority"`
	AssignedUserID *uuid.UUID `json:"assigned_user_id"`
	TeamID         *uuid.UUID `json:"team_id"`
	LastMessageAt  *time.Time `json:"last_message_at"`
	ClosedAt       *time.Time `json:"closed_at"`
	Version        int64      `json:"version"`
	CreatedAt      time.Time  `json:"created_at"`
	UpdatedAt      time.Time  `json:"updated_at"`
}

// APICustomerIdentity 是 CustomerIdentityModel 的 API 侧值类型。
type APICustomerIdentity struct {
	ID         uuid.UUID `json:"id"`
	TenantID   uuid.UUID `json:"tenant_id"`
	CustomerID uuid.UUID `json:"customer_id"`
	ChannelID  uuid.UUID `json:"channel_id"`
	ExternalID string    `json:"external_id"`
	CreatedAt  time.Time `json:"created_at"`
}

// APICustomer 是 CustomerModel 的 API 侧值类型。
type APICustomer struct {
	ID                 uuid.UUID       `json:"id"`
	TenantID           uuid.UUID       `json:"tenant_id"`
	DisplayName        *string         `json:"display_name"`
	Email              *string         `json:"email"`
	Phone              *string         `json:"phone"`
	Metadata           json.RawMessage `json:"metadata"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
	DeletedAt          *time.Time      `json:"deleted_at"`
	LifecycleStage     string          `json:"lifecycle_stage"`
	LifecycleUpdatedAt time.Time       `json:"lifecycle_updated_at"`
	OwnerUserID        *uuid.UUID      `json:"owner_user_id,omitempty"`
	LastContactAt      *time.Time      `json:"last_contact_at,omitempty"`
}

// APICustomerSegment 是 CustomerSegmentModel 的 API 侧值类型。
type APICustomerSegment struct {
	ID          uuid.UUID       `json:"id"`
	TenantID    uuid.UUID       `json:"tenant_id"`
	Name        string          `json:"name"`
	Description string          `json:"description"`
	Criteria    json.RawMessage `json:"criteria"`
	CreatedBy   *uuid.UUID      `json:"created_by,omitempty"`
	CreatedAt   time.Time       `json:"created_at"`
	UpdatedAt   time.Time       `json:"updated_at"`
	DeletedAt   *time.Time      `json:"deleted_at,omitempty"`
}

// APIDocument 是 DocumentModel 的 API 侧值类型。
type APIDocument struct {
	ID              uuid.UUID  `json:"id"`
	TenantID        uuid.UUID  `json:"tenant_id"`
	KnowledgeBaseID uuid.UUID  `json:"knowledge_base_id"`
	Filename        string     `json:"filename"`
	StorageKey      string     `json:"-"`
	ExtractedText   *string    `json:"-"`
	MimeType        string     `json:"mime_type"`
	FileSize        int64      `json:"file_size"`
	ChecksumSha256  *string    `json:"checksum_sha256"`
	Status          string     `json:"status"`
	ErrorMessage    *string    `json:"error_message"`
	Version         int32      `json:"version"`
	CreatedAt       time.Time  `json:"created_at"`
	UpdatedAt       time.Time  `json:"updated_at"`
	DeletedAt       *time.Time `json:"deleted_at"`
}

// APIDocumentVersion 是 DocumentVersionModel 的 API 侧值类型。
type APIDocumentVersion struct {
	ID             uuid.UUID `json:"id"`
	TenantID       uuid.UUID `json:"tenant_id"`
	DocumentID     uuid.UUID `json:"document_id"`
	Version        int32     `json:"version"`
	Filename       string    `json:"filename"`
	StorageKey     string    `json:"-"`
	MimeType       string    `json:"mime_type"`
	FileSize       int64     `json:"file_size"`
	ChecksumSha256 *string   `json:"checksum_sha256"`
	ExtractedText  *string   `json:"-"`
	CreatedAt      time.Time `json:"created_at"`
}

// APIKnowledgeBase 是 KnowledgeBaseModel 的 API 侧值类型。
type APIKnowledgeBase struct {
	ID                 uuid.UUID `json:"id"`
	TenantID           uuid.UUID `json:"tenant_id"`
	Name               string    `json:"name"`
	Description        *string   `json:"description"`
	EmbeddingProvider  *string   `json:"embedding_provider"`
	EmbeddingModel     *string   `json:"embedding_model"`
	EmbeddingDimension *int32    `json:"embedding_dimension"`
	Status             string    `json:"status"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

// APIMemberInvitation 是 MemberInvitationModel 的 API 侧值类型。
type APIMemberInvitation struct {
	ID         uuid.UUID  `json:"id"`
	TenantID   uuid.UUID  `json:"tenant_id"`
	UserID     uuid.UUID  `json:"user_id"`
	Email      string     `json:"email"`
	TokenHash  string     `json:"-"`
	InvitedBy  uuid.UUID  `json:"invited_by"`
	ExpiresAt  time.Time  `json:"expires_at"`
	AcceptedAt *time.Time `json:"accepted_at"`
	RevokedAt  *time.Time `json:"revoked_at"`
	CreatedAt  time.Time  `json:"created_at"`
}

// APIMessageAttachment 是 MessageAttachmentModel 的 API 侧值类型。
type APIMessageAttachment struct {
	ID             uuid.UUID `json:"id"`
	TenantID       uuid.UUID `json:"tenant_id"`
	MessageID      uuid.UUID `json:"message_id"`
	StorageKey     string    `json:"storage_key"`
	Filename       string    `json:"filename"`
	MimeType       string    `json:"mime_type"`
	FileSize       int64     `json:"file_size"`
	ChecksumSha256 *string   `json:"checksum_sha256"`
	CreatedAt      time.Time `json:"created_at"`
}

// APIMessage 是 MessageModel 的 API 侧值类型。
type APIMessage struct {
	ID              uuid.UUID       `json:"id"`
	TenantID        uuid.UUID       `json:"tenant_id"`
	ConversationID  uuid.UUID       `json:"conversation_id"`
	SenderType      string          `json:"sender_type"`
	SenderID        *uuid.UUID      `json:"sender_id"`
	MessageType     string          `json:"message_type"`
	Content         *string         `json:"content"`
	Metadata        json.RawMessage `json:"metadata"`
	ClientMessageID *string         `json:"client_message_id"`
	SequenceNo      int64           `json:"sequence_no"`
	Status          string          `json:"status"`
	CreatedAt       time.Time       `json:"created_at"`
}

// APIPromptVersion 是 PromptVersionModel 的 API 侧值类型。
type APIPromptVersion struct {
	ID        uuid.UUID       `json:"id"`
	TenantID  uuid.UUID       `json:"tenant_id"`
	Name      string          `json:"name"`
	Version   int32           `json:"version"`
	Content   string          `json:"content"`
	Variables json.RawMessage `json:"variables"`
	Status    string          `json:"status"`
	CreatedAt time.Time       `json:"created_at"`
}

// APIRole 是 RoleModel 的 API 侧值类型。
type APIRole struct {
	ID          uuid.UUID `json:"id"`
	TenantID    uuid.UUID `json:"tenant_id"`
	Code        string    `json:"code"`
	Name        string    `json:"name"`
	Description *string   `json:"description"`
	IsSystem    bool      `json:"is_system"`
	CreatedAt   time.Time `json:"created_at"`
}

// APIStringArray is a PostgreSQL text[] value that also serializes as a JSON array.
// It avoids passing a Go []string as a scalar SQL parameter through GORM.
type APIStringArray []string

// Value implements driver.Valuer using PostgreSQL array-literal escaping.
func (a APIStringArray) Value() (driver.Value, error) {
	if a == nil {
		return "{}", nil
	}
	var b strings.Builder
	b.WriteByte('{')
	for i, value := range a {
		if i > 0 {
			b.WriteByte(',')
		}
		b.WriteByte('"')
		for _, r := range value {
			if r == '\\' || r == '"' {
				b.WriteByte('\\')
			}
			b.WriteRune(r)
		}
		b.WriteByte('"')
	}
	b.WriteByte('}')
	return b.String(), nil
}

// Scan implements sql.Scanner for PostgreSQL text[] values.
func (a *APIStringArray) Scan(src any) error {
	if a == nil {
		return errors.New("contract.APIStringArray: Scan on nil receiver")
	}
	if src == nil {
		*a = nil
		return nil
	}
	var raw string
	switch value := src.(type) {
	case string:
		raw = value
	case []byte:
		raw = string(value)
	default:
		return fmt.Errorf("contract.APIStringArray: cannot scan %T", src)
	}
	parsed, err := parseAPIPostgresTextArray(raw)
	if err != nil {
		return err
	}
	*a = APIStringArray(parsed)
	return nil
}

func parseAPIPostgresTextArray(raw string) ([]string, error) {
	if len(raw) < 2 || raw[0] != '{' || raw[len(raw)-1] != '}' {
		return nil, fmt.Errorf("contract.APIStringArray: invalid PostgreSQL array %q", raw)
	}
	body := raw[1 : len(raw)-1]
	if body == "" {
		return []string{}, nil
	}
	result := make([]string, 0)
	for i := 0; i < len(body); {
		var item strings.Builder
		quoted := body[i] == '"'
		if quoted {
			i++
		}
		closed := !quoted
		for i < len(body) {
			c := body[i]
			if c == '\\' {
				i++
				if i >= len(body) {
					return nil, errors.New("contract.APIStringArray: dangling escape in PostgreSQL array")
				}
				item.WriteByte(body[i])
				i++
				continue
			}
			if quoted && c == '"' {
				i++
				closed = true
				break
			}
			if !quoted && c == ',' {
				break
			}
			item.WriteByte(c)
			i++
		}
		if !closed {
			return nil, errors.New("contract.APIStringArray: unterminated quoted value in PostgreSQL array")
		}
		result = append(result, item.String())
		if i < len(body) {
			if body[i] != ',' {
				return nil, errors.New("contract.APIStringArray: invalid delimiter in PostgreSQL array")
			}
			i++
			if i == len(body) {
				return nil, errors.New("contract.APIStringArray: trailing delimiter in PostgreSQL array")
			}
		}
	}
	return result, nil
}
