package contract

import (
	"encoding/json"
	"github.com/google/uuid"
	"time"
)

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

// KnowledgeStatusRequest is a handler HTTP DTO.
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
	Items      []APIDocument      `json:"items"`
	Pagination PaginationResponse `json:"pagination"`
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
	CurrentVersion int32                `json:"current_version"`
	Items          []APIDocumentVersion `json:"items"`
}

// RestoreResponse is a handler HTTP DTO.
type RestoreResponse struct {
	DocumentID uuid.UUID `json:"document_id"`
	IndexJobID uuid.UUID `json:"index_job_id"`
	Status     string    `json:"status"`
	Version    int32     `json:"version"`
}
