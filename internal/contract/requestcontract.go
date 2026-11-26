// Package contract defines stable API and cross-layer data contracts.
package contract

import (
	json "encoding/json"
	time "time"

	uuid "github.com/google/uuid"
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

// QualityScorecardResult 是创建评分卡的返回结果。

type QualityFlagUpdate struct {
	Status         string
	ResolutionNote string
}

// QualityConversationReview 是评估会话所需的会话与消息。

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
	RoleID uuid.UUID `gorm:"column:role_id"`
	Code   string    `gorm:"column:code"`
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

// CustomerCustomerDetail 是客户详情视图（logic → handler）。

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

// CustomerCustomerContactLookupRow 是联系人反查的聚合查询结果（repo → logic → handler）。

type SupportOpsPresenceUpdate struct {
	Status        string
	MaxConcurrent int
}

// SupportOpsTeamCreated 是团队创建结果。

type SupportOpsMemberInput struct {
	UserID uuid.UUID
}

// SupportOpsNoteInput 是内部备注输入。

type SupportOpsNoteInput struct {
	Body string
}

// SupportOpsNoteCreated 是内部备注创建结果。

type SupportOpsQuickReplyInput struct {
	Shortcut   string
	Title      string
	Content    string
	Visibility string
}

// SupportOpsQuickReplyCreated 是快捷回复创建结果。

type SupportOpsSLAInput struct {
	Name                 string
	FirstResponseSeconds int
	ResolutionSeconds    int
	Enabled              bool
	IsDefault            bool
}

// SupportOpsSLACreated 是 SLA 策略创建结果。

type SupportOpsAutoAssignInput struct {
	TeamID *uuid.UUID
}

// SupportOpsAssignmentResult 是会话认领/自动分配结果。

type AIModelConfigUpdate struct {
	ModelName *string
	APIKey    *string
	BaseURL   *string
	Config    json.RawMessage
	Status    *string
	IsDefault *bool
}

// AIModelConfigItem 是模型配置的跨层视图（logic → handler）。

type AIPromptInput struct {
	Name      string
	Content   string
	Variables json.RawMessage
}

// AIPromptSaveResult 表示提示词保存结果，Created 为 true 时新建了版本。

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

// IntegrationRetryResult 是重投请求的处理结果。

type IntegrationDeliveryUpdate struct {
	TenantID          uuid.UUID
	ProviderMessageID string
	ProviderStatus    string
}

// IntegrationWhatsAppPayload 是 WhatsApp webhook 的业务载荷。

type IntegrationWhatsAppPayload struct {
	Entry []IntegrationWhatsAppEntry
}

type IntegrationTelegramUpdate struct {
	UpdateID int64
	Message  IntegrationTelegramMessage
}

type TicketListFilter struct {
	Status         string
	Priority       string
	CustomerID     string
	AssignedUserID string
	Page           int
	Size           int
}

// TicketCreateInput 是创建工单的输入。

type TicketCreateInput struct {
	CustomerID     string
	ConversationID *string
	Subject        string
	Description    string
	Priority       string
	AssignedUserID *string
	DueAt          *time.Time
}

// TicketUpdateInput 是工单更新输入。

type TicketUpdateInput struct {
	Subject        *string
	Description    *string
	Status         *string
	Priority       *string
	AssignedUserID *string
	DueAt          *time.Time
}

// TicketCommentInput 是创建工单评论的输入。

type TicketCommentInput struct {
	Body       string
	IsInternal bool
}

type MarketingAudienceFilter struct {
	Channel           string
	SegmentID         uuid.UUID
	LifecycleStage    string
	EmailPresent      *bool
	TagID             string
	CreatedWithinDays int
	InactiveDays      int
}

type MarketingCampaignInput struct {
	Channel    string
	Name       string
	Subject    string
	BodyHTML   string
	BodyText   string
	SegmentID  string
	ProviderID string
}

type MarketingTemplateInput struct {
	Channel    string
	Name       string
	Category   string
	Subject    string
	BodyHTML   string
	BodyText   string
	ProviderID string
}

type MarketingConsentInput struct {
	CustomerID string
	Channel    string
	Status     string
	Source     string
}

type MarketingProviderInput struct {
	Channel     string
	Provider    string
	DisplayName string
	Config      json.RawMessage
	Enabled     bool
}

type ChannelCreateChannelInput struct {
	Name           string
	Type           string
	AllowedOrigins []string
	Config         json.RawMessage
}

// ChannelUpdateChannelInput 是更新频道的业务输入。

type ChannelUpdateChannelInput struct {
	Name           *string
	AllowedOrigins *[]string
	Config         json.RawMessage
	Status         *string
}

// ChannelCreateAPIKeyInput 是创建 API Key 的业务输入。

type ChannelCreateAPIKeyInput struct {
	Name      string
	Scopes    []string
	ExpiresAt *time.Time
}

// ChannelInboundMessageInput 是入站消息的持久化输入。

type ChannelInboundMessageInput struct {
	TenantID        uuid.UUID
	ChannelID       uuid.UUID
	ConversationID  uuid.UUID
	CustomerID      uuid.UUID
	Content         string
	ClientMessageID *string
	ChannelType     string

	// 以下字段仅用于 API 入站场景的客户身份解析，持久化阶段不使用。
	ExternalCustomerID string
	DisplayName        *string
	Email              *string
	Subject            *string
}

// ChannelIngestResult 是 API 入站消息处理结果。

type ChannelAuditContext struct {
	ClientIP  string
	UserAgent string
	RequestID string
}

type CRMSegmentCriteria struct {
	LifecycleStage    string
	EmailPresent      *bool
	TagID             string
	CreatedWithinDays int
	InactiveDays      int
}

// CRMSegmentInput 是创建客户分群的输入。

type CRMSegmentInput struct {
	Name        string
	Description string
	Criteria    CRMSegmentCriteria
}

// CRMSegmentView 是分群列表项（含命中的客户数）。

type CRMFollowupInput struct {
	CustomerID     string
	AssignedUserID string
	Title          string
	Description    string
	Priority       string
	DueAt          *time.Time
}

// CRMFollowupStatusInput 是跟进状态更新输入。

type CRMFollowupStatusInput struct {
	Status string
}

// CRMLifecycleInput 是客户生命周期阶段更新输入。

type CRMLifecycleInput struct {
	Stage  string
	Reason string
}

// CRMOwnerInput 是客户负责人分配输入。

type CRMOwnerInput struct {
	OwnerUserID string
}

// CRMAttributeInput 是客户属性写入输入。

type CRMAttributeInput struct {
	Value json.RawMessage
}

// CRMStageCount 是生命周期阶段汇总。

type WorkflowCondition struct {
	Field    string
	Operator string
	Value    json.RawMessage
}

// WorkflowAction 是工作流动作（类型/配置）。

type WorkflowAction struct {
	Type   string
	Config json.RawMessage
}

// WorkflowDefinitionInput 是创建/更新工作流的业务输入。

type WorkflowDefinitionInput struct {
	Name        string
	Description string
	Status      string
	TriggerType string
	Conditions  []WorkflowCondition
	Actions     []WorkflowAction
}

// WorkflowTestResult 是工作流条件测试的结果。

type MemberMemberFilter struct {
	TenantID uuid.UUID
	Status   string
	Search   string
	Page     int
	Size     int
}

// MemberRequestInfo 携带审计记录需要的 HTTP 请求元信息。

type MemberRequestInfo struct {
	IP        string
	UserAgent string
	RequestID string
}

// MemberInviteInput 是邀请成员的业务输入。

type MemberInviteInput struct {
	Email       string
	DisplayName string
	RoleIDs     []string
}

// MemberInviteResult 是邀请成功后返回给 HTTP 层的数据。

type MemberAcceptInput struct {
	Token       string
	DisplayName string
	Password    string
}

type MemberStatusInput struct {
	Status string
}

// MemberRoleGrant 是角色授权项。

type MemberRoleGrant struct {
	RoleID uuid.UUID
	Code   string
}

type KnowledgeVersionUploadInput struct {
	TenantID        uuid.UUID
	KnowledgeBaseID uuid.UUID
	DocumentID      uuid.UUID
	Filename        string
	StorageKey      string
	MimeType        string
	FileSize        int
	Checksum        string
	Content         string
	Now             time.Time
}

// KnowledgeIndexContext 是 worker 处理任务时读取的租户内上下文。

type ObservabilityRequestMetric struct {
	Method string
	Route  string
	Status int
	Count  uint64
	Total  time.Duration
}

type ObservabilityGauge struct {
	Name   string
	Labels string
	Value  float64
}

type ConversationCreateInput struct {
	CustomerID   uuid.UUID
	ChannelID    uuid.UUID
	Subject      *string
	Priority     int16
	HandlingMode string
}

type ConversationStatusInput struct {
	Status        string
	CloseShortcut bool
}

type ConversationPriorityInput struct {
	Priority int16
}

type ConversationAssignInput struct {
	AgentID uuid.UUID
}

type ConversationSendMessageInput struct {
	Content         string
	ClientMessageID *string
	Metadata        map[string]any
}

type ConversationConversationFilter struct {
	TenantID       uuid.UUID
	ActorID        uuid.UUID
	Status         string
	Assignment     string
	HandlingMode   string
	Priority       *int
	CustomerID     *uuid.UUID
	ChannelID      *uuid.UUID
	AssignedUserID *uuid.UUID
	Search         string
	Page           int
	Size           int
	SortColumn     string
	Direction      string
}

type ConversationRequestInfo struct {
	IP        string
	UserAgent string
	RequestID string
}

type ConversationAudit struct {
	TenantID   uuid.UUID
	ActorID    uuid.UUID
	ResourceID uuid.UUID
	Action     string
	Details    any
	IP         string
	UserAgent  string
	RequestID  string
}

type AuthRegisterInput struct {
	TenantName  string
	TenantSlug  string
	DisplayName string
	Email       string
	Password    string
	UserAgent   string
	IPAddress   string
}

// AuthLoginInput 是登录业务输入。

type AuthLoginInput struct {
	TenantSlug string
	Email      string
	Password   string
	UserAgent  string
	IPAddress  string
}

// AuthProfileUpdateInput 是当前成员个人资料更新输入。
type AuthProfileUpdateInput struct {
	AccountID   uuid.UUID
	DisplayName *string
	Avatar      *string
}

// AuthPasswordChangeInput 是当前成员修改密码输入。
type AuthPasswordChangeInput struct {
	AccountID       uuid.UUID
	TenantID        uuid.UUID
	UserID          uuid.UUID
	CurrentPassword string
	NewPassword     string
}

// AuthRefreshInput 是刷新令牌业务输入。

type AuthRefreshInput struct {
	RefreshToken string
	UserAgent    string
	IPAddress    string
}

// AuthSwitchTenantInput 是切换工作空间的业务输入。
type AuthSwitchTenantInput struct {
	AccountID uuid.UUID
	TenantID  uuid.UUID
	UserAgent string
	IPAddress string
}

// MemberInviteLinkInput 是创建角色绑定邀请链接的业务输入。
type MemberInviteLinkInput struct {
	RoleIDs []string
}

// MemberInvitationPreviewInput 是公开预览邀请链接的业务输入。
type MemberInvitationPreviewInput struct {
	Token string
}

// MemberRedeemInput 是未登录用户通过邀请链接自助注册并加入空间的输入。
type MemberRedeemInput struct {
	Token       string
	Email       string
	DisplayName string
	Password    string
	UserAgent   string
	IPAddress   string
}

// MemberBindInput 是已登录用户通过邀请链接加入空间的输入。
type MemberBindInput struct {
	Token     string
	AccountID uuid.UUID
	UserAgent string
	IPAddress string
}

// AuthUserView 是用户视图（logic → handler）。
