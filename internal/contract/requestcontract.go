// Package contract defines stable API and cross-layer data contracts.
package contract

import (
	json "encoding/json"
	uuid "github.com/google/uuid"
	time "time"
)

type QualityCriterionInput struct {
	Name        string
	Description string
	Weight      int
	SortOrder   int
}

// QualityScorecardInput 是创建评分卡的输入。
type QualityScorecardInput struct {
	Name        string
	Description string
	Criteria    []QualityCriterionInput
}

// QualityFlagUpdate 是问题标记状态更新输入。
type QualityFlagUpdate struct {
	Status         string
	ResolutionNote string
}

// RBACAuditRequest 携带 RBAC 审计所需的 HTTP 请求元信息（IP / User-Agent / RequestID）。
type RBACAuditRequest struct {
	ClientIP  string
	UserAgent string
	RequestID string
}

// RBACAuditLog 是审计日志写入参数。
type RBACAuditLog struct {
	TenantID     uuid.UUID
	ActorID      uuid.UUID
	Action       string
	ResourceType string
	ResourceID   *uuid.UUID
	Details      json.RawMessage
	ClientIP     string
	UserAgent    string
	RequestID    string
}

// RBACRoleGrant 是角色权限授予查询结果。
type RBACRoleGrant struct {
	RoleID uuid.UUID
	Code   string
}

type CustomerCreateCustomerInput struct {
	DisplayName *string
	Email       *string
	Phone       *string
	Metadata    json.RawMessage
}

type CustomerUpdateCustomerInput struct {
	DisplayName *string
	Email       *string
	Phone       *string
	Metadata    *json.RawMessage
}

type CustomerCreateContactInput struct {
	ContactType string
	Value       string
	Label       *string
	IsPrimary   bool
	Metadata    json.RawMessage
}

type CustomerUpdateContactInput struct {
	Value    *string
	Label    *string
	Metadata *json.RawMessage
}

type CustomerAttachIdentityInput struct {
	ChannelID  uuid.UUID
	ExternalID string
}

type CustomerNoteInput struct {
	Content string
}

type CustomerTagInput struct {
	Name        string
	Color       *string
	Description *string
}

type CustomerAttachTagsInput struct {
	TagIDs []uuid.UUID
}

// CustomerAuditContext 是 handler 从 HTTP 请求中提取的审计元数据，供 logic 写入审计记录。
type CustomerAuditContext struct {
	ClientIP  string
	UserAgent string
	RequestID string
}

// CustomerCustomerSearchFilters 是客户搜索条件（logic → repo）。
type CustomerCustomerSearchFilters struct {
	Keyword     string
	Email       string
	Phone       string
	ExternalID  string
	ChannelID   *uuid.UUID
	TagIDs      []uuid.UUID
	TagMatch    string
	HasEmail    *bool
	HasPhone    *bool
	CreatedFrom *time.Time
	CreatedTo   *time.Time
	UpdatedFrom *time.Time
	UpdatedTo   *time.Time
	SortBy      string
	Order       string
	Page        int
	PageSize    int
}

// SupportOpsPresenceUpdate 是在线状态更新输入。
type SupportOpsPresenceUpdate struct {
	Status        string
	MaxConcurrent int
}

// SupportOpsMemberInput 是团队成员添加输入。
type SupportOpsMemberInput struct {
	UserID uuid.UUID
}

// SupportOpsNoteInput 是内部备注输入。
type SupportOpsNoteInput struct {
	Body string
}

// SupportOpsQuickReplyInput 是快捷回复输入。
type SupportOpsQuickReplyInput struct {
	Shortcut   string
	Title      string
	Content    string
	Visibility string
}

// SupportOpsSLAInput 是 SLA 策略输入。
type SupportOpsSLAInput struct {
	Name                 string
	FirstResponseSeconds int
	ResolutionSeconds    int
	Enabled              bool
	IsDefault            bool
}

// SupportOpsAutoAssignInput 是自动分配输入。
type SupportOpsAutoAssignInput struct {
	TeamID *uuid.UUID
}

// AIModelConfigUpdate 是更新模型配置的输入；指针表示未提供/提供的区别。
type AIModelConfigUpdate struct {
	ModelName *string
	APIKey    *string
	BaseURL   *string
	Config    json.RawMessage
	Status    *string
	IsDefault *bool
}

// AIPromptInput 是提示词创建/编辑的输入。
type AIPromptInput struct {
	Name      string
	Content   string
	Variables json.RawMessage
}

// IntegrationCreateInput 是创建/覆盖渠道集成的业务输入。
type IntegrationCreateInput struct {
	ChannelID         uuid.UUID
	TenantID          uuid.UUID
	Provider          string
	ExternalAccountID string
	Credentials       map[string]string
	WebhookSecret     string
}

// IntegrationIngestInput 是入站消息的持久化输入。
type IntegrationIngestInput struct {
	TenantID     uuid.UUID
	ChannelID    uuid.UUID
	Provider     string
	EventID      string
	ExternalID   string
	ReplyAddress string
	Content      string
}

// IntegrationDeliveryUpdate 是渠道投递状态回执。
type IntegrationDeliveryUpdate struct {
	TenantID          uuid.UUID
	ProviderMessageID string
	ProviderStatus    string
}

// IntegrationWhatsAppPayload 是 WhatsApp webhook 的业务载荷。
type IntegrationWhatsAppPayload struct {
	Entry []IntegrationWhatsAppEntry
}

// IntegrationTelegramUpdate 是 Telegram webhook 的业务载荷。
type IntegrationTelegramUpdate struct {
	UpdateID int64
	Message  IntegrationTelegramMessage
}
