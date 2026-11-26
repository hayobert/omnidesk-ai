package contract

import (
	json "encoding/json"
	errors "errors"
	io "io"
	time "time"

	schema "github.com/cloudwego/eino/schema"
	uuid "github.com/google/uuid"
	model "github.com/hayobert/omnidesk-ai/internal/model"
)

type QualityScorecardResult struct {
	ID   uuid.UUID
	Name string
}

// QualityAssessmentFlag 是 AI 质检结果中的问题标记。

type QualityAssessmentFlag struct {
	Category       string `json:"category"`
	Severity       string `json:"severity"`
	Evidence       string `json:"evidence"`
	Recommendation string `json:"recommendation"`
}

// QualityAssessmentCriterion 是 AI 质检结果中的评分项。

type QualityAssessmentCriterion struct {
	Name     string `json:"name"`
	Score    int    `json:"score"`
	Feedback string `json:"feedback"`
}

// QualityAssessment 是 AI 质检评估结果；字段名必须与 AI prompt 约定的 JSON 线格式一致。

type QualityAssessment struct {
	OverallScore int                          `json:"overall_score"`
	Summary      string                       `json:"summary"`
	Strengths    []string                     `json:"strengths"`
	Improvements []string                     `json:"improvements"`
	Flags        []QualityAssessmentFlag      `json:"flags"`
	Criteria     []QualityAssessmentCriterion `json:"criteria"`
}

// QualityDashboard 是质检概览。

type QualityDashboard struct {
	Total     int64
	Average   float64
	Low       int64
	OpenFlags int64
	Recent    []map[string]any
}

// QualityFlagUpdate 是问题标记状态更新输入。

type QualityConversationReview struct {
	Conversation *model.ConversationModel
	Messages     []model.MessageModel
}

// QualityReviewResult 是质检评估结果（同时用于响应）。

type QualityReviewResult struct {
	ID                uuid.UUID
	OverallScore      int
	QualityAssessment QualityAssessment
}

type CustomerCustomerDetail struct {
	Customer   model.CustomerModel
	Identities []model.CustomerIdentityModel
}

// CustomerCustomerSearchFilters 是客户搜索条件（logic → repo）。

type CustomerCustomerContactLookupRow struct {
	ContactID   uuid.UUID `gorm:"column:contact_id"`
	CustomerID  uuid.UUID `gorm:"column:customer_id"`
	DisplayName *string   `gorm:"column:display_name"`
	Email       *string   `gorm:"column:email"`
	Phone       *string   `gorm:"column:phone"`
	ContactType string    `gorm:"column:contact_type"`
	Value       string    `gorm:"column:value"`
	IsPrimary   bool      `gorm:"column:is_primary"`
	IsVerified  bool      `gorm:"column:is_verified"`
}

// CustomerCustomerIdentityListRow 是客户身份列表查询结果（repo → logic → handler）。

type CustomerCustomerIdentityListRow struct {
	model.CustomerIdentityModel
	ChannelName string `gorm:"column:channel_name"`
	ChannelType string `gorm:"column:channel_type"`
}

// CustomerCustomerIdentityResolvedRow 是渠道身份解析查询结果（repo → logic → handler）。

type CustomerCustomerIdentityResolvedRow struct {
	model.CustomerIdentityModel
	ChannelName string  `gorm:"column:channel_name"`
	ChannelType string  `gorm:"column:channel_type"`
	DisplayName *string `gorm:"column:display_name"`
	Email       *string `gorm:"column:email"`
	Phone       *string `gorm:"column:phone"`
}

// CustomerAttachedIdentity 是附加渠道身份的结果（logic → handler）。

type CustomerAttachedIdentity struct {
	Item    model.CustomerIdentityModel
	Channel model.ChannelModel
	Created bool
}

// CustomerResolvedIdentity 是渠道身份解析的结果（logic → handler）。

type CustomerResolvedIdentity struct {
	Row     CustomerCustomerIdentityResolvedRow
	Channel model.ChannelModel
}

// ---- merged from errors.go ----

// 跨层共享的哨兵错误。repo 与 logic 都依赖本包，因此错误定义在此处，
// 避免 repo 反向依赖 logic。错误文案与历史 API 保持一致。
var (
	CustomerErrInvalidInput                    = errors.New("invalid customer input")
	CustomerErrInvalidContact                  = errors.New("invalid customer contact")
	CustomerErrCustomerNotFound                = errors.New("customer not found")
	CustomerErrDuplicateContact                = errors.New("customer contact already exists")
	CustomerErrInvalidCustomerIdentity         = errors.New("channel_id and a valid external_id are required")
	CustomerErrCustomerIdentityNotFound        = errors.New("customer identity not found")
	CustomerErrCustomerIdentityLinkedElsewhere = errors.New("external identity is already linked to another customer")
	CustomerErrCustomerIdentityChannelNotFound = errors.New("active channel not found")
	CustomerErrInvalidCustomerNote             = errors.New("note content is required and must not exceed 20000 characters")
	CustomerErrInvalidTag                      = errors.New("invalid customer tag")
	CustomerErrTagNotFound                     = errors.New("customer tag not found")
	CustomerErrInvalidCustomerSearch           = errors.New("invalid customer search filters")
)

type SupportOpsPresence struct {
	Status        string
	MaxConcurrent int
	LastSeenAt    time.Time
}

// SupportOpsAgentRow 是客服列表的一行。

type SupportOpsAgentRow struct {
	ID                      uuid.UUID `gorm:"column:id"`
	Email                   string    `gorm:"column:email"`
	DisplayName             string    `gorm:"column:display_name"`
	Avatar                  string    `gorm:"column:avatar"`
	Status                  string    `gorm:"column:status"`
	SupportOpsPresence      string    `gorm:"column:presence"`
	MaxConcurrent           int       `gorm:"column:max_concurrent"`
	ActiveConversations     int       `gorm:"column:active_conversations"`
	ResolvedToday           int       `gorm:"column:resolved_today"`
	AvgFirstResponseSeconds float64   `gorm:"column:avg_first_response_seconds"`
}

// SupportOpsTeamRow 是团队列表的一行。

type SupportOpsTeamRow struct {
	ID          uuid.UUID `gorm:"column:id"`
	Name        string    `gorm:"column:name"`
	Description *string   `gorm:"column:description"`
	IsDefault   bool      `gorm:"column:is_default"`
	MemberCount int       `gorm:"column:member_count"`
	CreatedAt   time.Time `gorm:"column:created_at"`
}

// SupportOpsTeamMemberRow 是团队成员列表的一行。

type SupportOpsTeamMemberRow struct {
	UserID             uuid.UUID `gorm:"column:user_id"`
	Email              string    `gorm:"column:email"`
	DisplayName        string    `gorm:"column:display_name"`
	Avatar             string    `gorm:"column:avatar"`
	SupportOpsPresence string    `gorm:"column:presence"`
	CreatedAt          time.Time `gorm:"column:created_at"`
}

// SupportOpsNoteRow 是内部备注列表的一行。

type SupportOpsNoteRow struct {
	ID         uuid.UUID `gorm:"column:id"`
	Body       string    `gorm:"column:body"`
	AuthorID   uuid.UUID `gorm:"column:author_id"`
	AuthorName string    `gorm:"column:author_name"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

// SupportOpsQuickReplyRow 是快捷回复列表的一行。

type SupportOpsQuickReplyRow struct {
	ID         uuid.UUID `gorm:"column:id"`
	Shortcut   string    `gorm:"column:shortcut"`
	Title      string    `gorm:"column:title"`
	Content    string    `gorm:"column:content"`
	Visibility string    `gorm:"column:visibility"`
	CreatedBy  uuid.UUID `gorm:"column:created_by"`
	CreatedAt  time.Time `gorm:"column:created_at"`
}

// SupportOpsSLARow 是 SLA 策略列表的一行。

type SupportOpsSLARow struct {
	ID                   uuid.UUID `gorm:"column:id"`
	Name                 string    `gorm:"column:name"`
	FirstResponseSeconds int       `gorm:"column:first_response_seconds"`
	ResolutionSeconds    int       `gorm:"column:resolution_seconds"`
	Enabled              bool      `gorm:"column:enabled"`
	IsDefault            bool      `gorm:"column:is_default"`
	CreatedAt            time.Time `gorm:"column:created_at"`
}

// SupportOpsPresenceUpdate 是在线状态更新输入。

type SupportOpsTeamCreated struct {
	ID          uuid.UUID
	Name        string
	Description string
	IsDefault   bool
	CreatedAt   time.Time
}

// SupportOpsMemberInput 是团队成员添加输入。

type SupportOpsNoteCreated struct {
	ID         uuid.UUID
	Body       string
	AuthorID   uuid.UUID
	AuthorName string
	CreatedAt  time.Time
}

// SupportOpsQuickReplyInput 是快捷回复输入。

type SupportOpsQuickReplyCreated struct {
	ID         uuid.UUID
	Shortcut   string
	Title      string
	Content    string
	Visibility string
}

// SupportOpsSLAInput 是 SLA 策略输入。

type SupportOpsSLACreated struct {
	ID                   uuid.UUID
	Name                 string
	FirstResponseSeconds int
	ResolutionSeconds    int
	Enabled              bool
	IsDefault            bool
}

// SupportOpsOverview 是客服运营概览。

type SupportOpsOverview struct {
	Open                    int64
	Pending                 int64
	ResolvedToday           int64
	Unassigned              int64
	AvailableAgents         int64
	ActiveAgents            int64
	SLAAtRisk               int64
	SLABreached             int64
	AvgFirstResponseSeconds float64
}

// SupportOpsConversationSnapshot 是认领/自动分配时读取的会话快照。

type SupportOpsConversationSnapshot struct {
	ID             uuid.UUID  `gorm:"column:id"`
	Status         string     `gorm:"column:status"`
	AssignedUserID *uuid.UUID `gorm:"column:assigned_user_id"`
}

// SupportOpsAgentSnapshot 是可认领客服的快照。

type SupportOpsAgentSnapshot struct {
	ID uuid.UUID
}

// SupportOpsPresenceSnapshot 是带锁读取的在线状态。

type SupportOpsPresenceSnapshot struct {
	Status        string
	MaxConcurrent int
}

// SupportOpsAutoAssignInput 是自动分配输入。

type SupportOpsAssignmentResult struct {
	ConversationID        uuid.UUID
	AgentID               uuid.UUID
	Unchanged             bool
	Claimed               bool
	AutomaticallyAssigned bool
}

type AIModelConfig struct {
	Provider  string
	ModelName string
	Purpose   string
	APIKey    string
	BaseURL   string
	Config    json.RawMessage
	IsDefault bool
}

// AIModelConfigUpdate 是更新模型配置的输入；指针表示未提供/提供的区别。

type AIModelConfigItem struct {
	ID               uuid.UUID
	Provider         string
	ModelName        string
	Purpose          string
	BaseURL          *string
	Config           json.RawMessage
	IsDefault        bool
	Status           string
	APIKeyConfigured bool
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

// AITestModelResult 是模型连通性测试的结果。

type AITestModelResult struct {
	Success   bool
	Provider  string
	ModelName string
	Response  string
	LatencyMS int64
	Usage     *schema.TokenUsage
}

// AIPromptInput 是提示词创建/编辑的输入。

type AIPromptSaveResult struct {
	Version model.PromptVersionModel
	Created bool
}

// AIStatusResult 用于 id + status 形式的响应。

type AIStatusResult struct {
	ID     uuid.UUID
	Status string
}

// AIDeleteResult 用于 id + deleted 形式的响应。

type AIDeleteResult struct {
	ID      uuid.UUID
	Deleted bool
}

// AIModelOptions 是模型配置解析后的运行参数。

type IntegrationResolvedChannel struct {
	TenantID      uuid.UUID `gorm:"column:tenant_id"`
	ChannelID     uuid.UUID `gorm:"column:channel_id"`
	ChannelType   string    `gorm:"column:channel_type"`
	ChannelStatus string    `gorm:"column:channel_status"`
	TenantStatus  string    `gorm:"column:tenant_status"`
}

// IntegrationCreateInput 是创建/覆盖渠道集成的业务输入。

type IntegrationRetryResult struct {
	DeliveryID uuid.UUID
	Status     string
}

// IntegrationDeliveryUpdate 是渠道投递状态回执。

type IntegrationWhatsAppEntry struct {
	Changes []IntegrationWhatsAppChange
}

type IntegrationWhatsAppChange struct {
	Value IntegrationWhatsAppChangeValue
}

type IntegrationWhatsAppChangeValue struct {
	Messages []IntegrationWhatsAppMessage
	Statuses []IntegrationWhatsAppStatus
}

type IntegrationWhatsAppMessage struct {
	ID   string
	From string
	Type string
	Text struct {
		Body string
	}
}

type IntegrationWhatsAppStatus struct {
	ID        string
	Status    string
	Timestamp string
}

// IntegrationTelegramUpdate 是 Telegram webhook 的业务载荷。

type IntegrationTelegramMessage struct {
	MessageID int64
	Text      string
	From      IntegrationTelegramFrom
	Chat      IntegrationTelegramChat
}

type IntegrationTelegramFrom struct {
	ID        int64
	FirstName string
}

type IntegrationTelegramChat struct {
	ID int64
}

type MarketingOutboundMessage struct {
	TenantID    string
	CustomerID  string
	Destination string
	Subject     string
	Text        string
	TemplateID  string
}

type MarketingProviderResult struct {
	ProviderMessageID string
	Accepted          bool
}

type MarketingCampaign struct {
	ID          uuid.UUID
	TenantID    uuid.UUID
	Channel     string
	Name        string
	Subject     string
	BodyHTML    string
	BodyText    string
	SegmentID   *uuid.UUID
	ProviderID  *uuid.UUID
	Status      string
	ScheduledAt *time.Time
	StartedAt   *time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
	CreatedBy   *uuid.UUID
}

func (MarketingCampaign) TableName() string { return "marketing_campaigns" }

// MarketingRecipient 对应 marketing_recipients 表。

type MarketingRecipient struct {
	ID                uuid.UUID
	TenantID          uuid.UUID
	CampaignID        uuid.UUID
	CustomerID        uuid.UUID
	Email             string
	Phone             string
	ProviderMessageID string
	RecipientToken    uuid.UUID
	Status            string
	ErrorMessage      string
	SentAt            *time.Time
	OpenedAt          *time.Time
	ClickedAt         *time.Time
	AttemptCount      int
}

func (MarketingRecipient) TableName() string { return "marketing_recipients" }

// MarketingCampaignCounts 是活动列表中的收件人汇总。

type MarketingCampaignCounts struct {
	Total   int64
	Sent    int64
	Failed  int64
	Opened  int64
	Clicked int64
}

// MarketingCampaignListItem 带上汇总计数的活动列表项。

type MarketingCampaignListItem struct {
	MarketingCampaign MarketingCampaign
	Counts            MarketingCampaignCounts
}

// MarketingAudienceFilter 是受众/收件人查询的分群条件。

type MarketingAudienceCandidate struct {
	ID    uuid.UUID `gorm:"column:id"`
	Email string    `gorm:"column:email"`
	Phone string    `gorm:"column:phone"`
}

type MarketingAudienceItem struct {
	CustomerID uuid.UUID
	Email      string
	Phone      string
}

type MarketingAudienceView struct {
	Count int
	Items []MarketingAudienceItem
}

// MarketingConsentRecord 是客户当前邮件营销许可的记录，未授权客户也会返回（status=none）。
type MarketingConsentRecord struct {
	CustomerID   uuid.UUID  `gorm:"column:customer_id"`
	CustomerName string     `gorm:"column:customer_name"`
	Email        string     `gorm:"column:email"`
	Channel      string     `gorm:"column:channel"`
	Status       string     `gorm:"column:status"`
	Source       string     `gorm:"column:source"`
	CapturedAt   *time.Time `gorm:"column:captured_at"`
	WithdrawnAt  *time.Time `gorm:"column:withdrawn_at"`
	Suppressed   bool       `gorm:"column:suppressed"`
}

type MarketingPrepareResult struct {
	CampaignID uuid.UUID
	Queued     int
	Suppressed int
}

type MarketingSendResult struct {
	Sent      int
	Failed    int
	Remaining int64
	Status    string
}

// MarketingRecipientDetail 是活动详情中的单个收件人发送记录。
type MarketingRecipientDetail struct {
	ID           uuid.UUID  `gorm:"column:id"`
	Email        string     `gorm:"column:email"`
	Phone        string     `gorm:"column:phone"`
	Status       string     `gorm:"column:status"`
	AttemptCount int        `gorm:"column:attempt_count"`
	ErrorMessage *string    `gorm:"column:error_message"`
	QueuedAt     *time.Time `gorm:"column:queued_at"`
	SentAt       *time.Time `gorm:"column:sent_at"`
	OpenedAt     *time.Time `gorm:"column:opened_at"`
	ClickedAt    *time.Time `gorm:"column:clicked_at"`
}

type MarketingCampaignStats struct {
	Queued     int64
	Sent       int64
	Failed     int64
	Opened     int64
	Clicked    int64
	Suppressed int64
}

// MarketingProviderConfigRecord 是默认邮件服务商的加密配置记录。
type MarketingProviderConfigRecord struct {
	ID              uuid.UUID `gorm:"column:id"`
	DisplayName     string    `gorm:"column:display_name"`
	ConfigEncrypted string    `gorm:"column:config_encrypted"`
}

type MarketingProviderCreated struct {
	ID          any
	Channel     string
	Provider    string
	DisplayName string
	Enabled     bool
	IsDefault   bool
}

// MarketingProviderRecord 是服务商配置的完整数据库记录，用于详情查询与编辑回显。
type MarketingProviderRecord struct {
	ID              uuid.UUID `gorm:"column:id"`
	Channel         string    `gorm:"column:channel"`
	Provider        string    `gorm:"column:provider"`
	DisplayName     string    `gorm:"column:display_name"`
	Enabled         bool      `gorm:"column:enabled"`
	IsDefault       bool      `gorm:"column:is_default"`
	ConfigEncrypted string    `gorm:"column:config_encrypted"`
	CreatedAt       time.Time `gorm:"column:created_at"`
	UpdatedAt       time.Time `gorm:"column:updated_at"`
}

// MarketingDefaultProvider 是部署环境变量提供的默认 SMTP 配置；密码不回显。
type MarketingDefaultProvider struct {
	Host         string     `json:"host"`
	Port         string     `json:"port"`
	User         string     `json:"user"`
	PasswordSet  bool       `json:"password_set"`
	From         string     `json:"from"`
	Active       bool       `json:"active"`
	ProviderID   *uuid.UUID `json:"provider_id"`
	ProviderName string     `json:"provider_name"`
}

// MarketingProviderDetail 是对外暴露的服务商详情，凭据只回显非敏感字段。
type MarketingProviderDetail struct {
	ID           uuid.UUID `json:"id"`
	Channel      string    `json:"channel"`
	Provider     string    `json:"provider"`
	DisplayName  string    `json:"display_name"`
	Enabled      bool      `json:"enabled"`
	IsDefault    bool      `json:"is_default"`
	Host         string    `json:"host"`
	Port         string    `json:"port"`
	User         string    `json:"user"`
	PasswordSet  bool      `json:"password_set"`
	From         string    `json:"from"`
	AccessKey    string    `json:"access_key"`
	SecretSet    bool      `json:"secret_set"`
	SMSFrom      string    `json:"sms_from"`
	TemplateCode string    `json:"template_code"`
	Region       string    `json:"region"`
	Endpoint     string    `json:"endpoint"`
	AppID        string    `json:"app_id"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type MarketingScheduleResult struct {
	Scheduled   bool
	ScheduledAt time.Time
}

// MarketingDueCampaign 是 marketing_claim_due_campaigns(?) 的查询结果。

type MarketingDueCampaign struct {
	TenantID   uuid.UUID `gorm:"column:tenant_id"`
	CampaignID uuid.UUID `gorm:"column:campaign_id"`
}

var ChannelErrConversationClosed = errors.New("conversation is closed")

// ChannelResolvedChannel 对应 resolve_public_channel(?) 的查询结果。

type ChannelResolvedChannel struct {
	TenantID       uuid.UUID         `gorm:"column:tenant_id"`
	ChannelID      uuid.UUID         `gorm:"column:channel_id"`
	ChannelType    string            `gorm:"column:channel_type"`
	AllowedOrigins model.StringArray `gorm:"column:allowed_origins;type:text[]"`
	PublicConfig   json.RawMessage   `gorm:"column:public_config"`
	ChannelStatus  string            `gorm:"column:channel_status"`
	TenantStatus   string            `gorm:"column:tenant_status"`
}

// ChannelResolvedAPIKey 对应 resolve_api_key(?) 的查询结果。

type ChannelResolvedAPIKey struct {
	TenantID  uuid.UUID         `gorm:"column:tenant_id"`
	APIKeyID  uuid.UUID         `gorm:"column:api_key_id"`
	Scopes    model.StringArray `gorm:"column:scopes"`
	ExpiresAt *time.Time        `gorm:"column:expires_at"`
	RevokedAt *time.Time        `gorm:"column:revoked_at"`
}

// ChannelCreateChannelInput 是创建频道的业务输入。

type ChannelIngestResult struct {
	CustomerID     uuid.UUID
	ConversationID uuid.UUID
	Message        model.MessageModel
	Duplicate      bool
}

// ChannelMessageResult 是入站消息写入结果。

type ChannelMessageResult struct {
	Message   model.MessageModel
	Duplicate bool
}

// ChannelMessageList 是分页消息查询结果。

type ChannelMessageList struct {
	Items             []model.MessageModel
	NextAfterSequence int64
	HasMore           bool
}

// ChannelAPIKeyCreated 是 API Key 创建结果（包含明文，仅创建时返回一次）。

type ChannelAPIKeyCreated struct {
	ID        uuid.UUID
	Name      string
	KeyPrefix string
	Scopes    []string
	ExpiresAt *time.Time
	CreatedAt time.Time
	APIKey    string
}

// ChannelAPIKeyListItem 是 API Key 列表查询结果。

type ChannelAPIKeyListItem struct {
	ID         uuid.UUID  `gorm:"column:id"`
	Name       string     `gorm:"column:name"`
	KeyPrefix  string     `gorm:"column:key_prefix"`
	Scopes     []string   `gorm:"column:scopes"`
	LastUsedAt *time.Time `gorm:"column:last_used_at"`
	ExpiresAt  *time.Time `gorm:"column:expires_at"`
	RevokedAt  *time.Time `gorm:"column:revoked_at"`
	CreatedAt  time.Time  `gorm:"column:created_at"`
}

// ChannelVisitorSession 是 Web 访客会话创建结果。

type ChannelVisitorSession struct {
	VisitorID      string
	CustomerID     uuid.UUID
	ConversationID uuid.UUID
	AccessToken    string
	TokenType      string
	ExpiresAt      time.Time
}

// ChannelAuditContext 是写审计日志所需的 HTTP 请求上下文。

type CRMSegmentView struct {
	Segment       model.CustomerSegmentModel
	CustomerCount int64
}

// CRMSegmentCustomersView 是分群客户查询结果。

type CRMSegmentCustomersView struct {
	Items []model.CustomerModel
	Count int
	Limit int
}

// CRMFollowupInput 是创建跟进的输入。

type CRMStageCount struct {
	Stage string
	Count int64
}

// CRMFollowupStats 是跟进概览。

type CRMFollowupStats struct {
	Open      int64
	Overdue   int64
	Completed int64
}

// CRMEngagementStats 是客户互动概览。

type CRMEngagementStats struct {
	TotalCustomers     int64
	RecentlyContacted  int64
	RepeatCustomers    int64
	TotalConversations int64
}

// CRMOperationsOverview 是 CRM 运营概览。

type CRMOperationsOverview struct {
	Lifecycle  []CRMStageCount
	Followups  CRMFollowupStats
	Engagement CRMEngagementStats
}

// CRMLifecycleResult 是生命周期更新结果。

type CRMLifecycleResult struct {
	CustomerID     uuid.UUID
	LifecycleStage string
	UpdatedAt      time.Time
}

type WorkflowTestResult struct {
	Matched      bool
	Reason       string
	WouldExecute []string
}

// WorkflowClaimedRun 对应 claim_workflow_run(?) 的查询结果。

type WorkflowClaimedRun struct {
	ID       uuid.UUID `gorm:"column:id"`
	TenantID uuid.UUID `gorm:"column:tenant_id"`
}

// WorkflowConversationContext 是 loadEventContext 读取的会话上下文。

type WorkflowConversationContext struct {
	ID             uuid.UUID
	CustomerID     uuid.UUID
	ChannelID      uuid.UUID
	Status         string
	Priority       int
	HandlingMode   string
	AssignedUserID *uuid.UUID
}

// WorkflowMessageContext 是 loadEventContext 读取的消息上下文。

type WorkflowMessageContext struct {
	Content    string
	SenderType string
}

// WorkflowPickedAgent 是 auto_assign 选中的坐席。

type WorkflowPickedAgent struct {
	ID uuid.UUID `gorm:"column:id"`
}

type MemberRoleItem struct {
	ID       uuid.UUID
	Code     string
	Name     string
	IsSystem bool
}

// MemberMemberItem 是成员在层间传递的结构。

type MemberMemberItem struct {
	ID          uuid.UUID
	Email       string
	DisplayName string
	Avatar      string
	Status      string
	LastLoginAt *time.Time
	CreatedAt   time.Time
	Roles       []MemberRoleItem
}

// MemberInvitationItem 是邀请在层间传递的结构。

type MemberInvitationItem struct {
	ID        uuid.UUID
	Email     string
	UserID    uuid.UUID
	ExpiresAt time.Time
	CreatedAt time.Time
}

// MemberMemberFilter 是成员列表查询条件。

type MemberInviteResult struct {
	Invitation  model.MemberInvitationModel
	MemberID    uuid.UUID
	Email       string
	InviteToken string
}

// MemberInviteLinkResult 是可分享邀请链接的创建结果。
type MemberInviteLinkResult struct {
	InvitationID uuid.UUID
	InviteToken  string
	ExpiresAt    time.Time
	RoleIDs      []uuid.UUID
}

// MemberInvitationPreviewView 是邀请链接的公开预览信息。
type MemberInvitationPreviewView struct {
	TenantName string
	TenantSlug string
	RoleNames  []string
}

type BillingUsageItem struct {
	Metric   string
	Quantity int64
	Unit     string
}

// BillingUsage 是计费周期用量视图（logic → handler）。

type BillingUsage struct {
	PeriodStart time.Time
	PeriodEnd   time.Time
	Items       []BillingUsageItem
	Limits      json.RawMessage
}

// BillingSubscription 是订阅视图（logic → handler）。
// BillingSubscription 为 nil 表示未订阅，此时 Status 通常为 "free"。

type BillingSubscription struct {
	BillingSubscription *model.BillingSubscriptionModel
	Plan                model.BillingPlanModel
	Status              string
}

var KnowledgeErrIndexJobCancelled = errors.New("knowledge index job was cancelled")

// KnowledgeSearchResult 是知识库检索的跨层结果。

type KnowledgeSearchResult struct {
	KnowledgeBaseID   uuid.UUID
	KnowledgeBaseName string
	ChunkID           uuid.UUID
	DocumentID        uuid.UUID
	Filename          string
	Content           string
	Score             float64
	SemanticScore     float64
	LexicalScore      float64
	ChunkIndex        int32
	Source            string
}

// KnowledgeSearchCandidate 在 KnowledgeSearchResult 之上附加原始排名，供 RRF 融合使用。

type KnowledgeSearchCandidate struct {
	KnowledgeSearchResult
	Rank int
}

// KnowledgeStatusCount 是 group by status 的计数结果。

type KnowledgeStatusCount struct {
	Status string
	Count  int64
}

// KnowledgeIndexJobRow 是索引任务列表的跨层视图。

type KnowledgeIndexJobRow struct {
	ID          uuid.UUID
	DocumentID  uuid.UUID
	Filename    string
	Status      string
	Attempts    int32
	LastError   *string
	AvailableAt time.Time
	StartedAt   *time.Time
	CompletedAt *time.Time
	CreatedAt   time.Time
}

// KnowledgeSearchPage 是检索接口的结果集合。

type KnowledgeSearchPage struct {
	Items []KnowledgeSearchResult
	Query string
	TopK  int
	Mode  string
}

// KnowledgeDocumentPage 是文档列表的分页结果。

type KnowledgeDocumentPage struct {
	Items      []model.DocumentModel
	Page       int
	PageSize   int
	Total      int64
	TotalPages int64
}

// KnowledgeIndexJobsPage 是索引任务列表的分页结果。

type KnowledgeIndexJobsPage struct {
	Items      []KnowledgeIndexJobRow
	Page       int
	PageSize   int
	Total      int64
	TotalPages int64
}

// KnowledgeIndexStats 是知识库索引统计结果。

type KnowledgeIndexStats struct {
	KnowledgeBaseID uuid.UUID
	Documents       map[string]int64
	Jobs            map[string]int64
	Chunks          int64
}

// KnowledgeStatusResult 用于 id + status 形式的响应。

type KnowledgeStatusResult struct {
	ID     uuid.UUID
	Status string
}

// KnowledgeIngestTextResult 是纯文本入库的结果。

type KnowledgeIngestTextResult struct {
	DocumentID uuid.UUID
	Filename   string
	Status     string
	IndexJobID uuid.UUID
}

// KnowledgeUploadDocumentResult 是新文件上传的结果。

type KnowledgeUploadDocumentResult struct {
	DocumentID      uuid.UUID
	KnowledgeBaseID uuid.UUID
	Filename        string
	MimeType        string
	FileSize        int
	ChecksumSHA256  string
	Status          string
	IndexJobID      uuid.UUID
}

// KnowledgeUploadVersionResult 是新版本上传的结果。

type KnowledgeUploadVersionResult struct {
	DocumentID uuid.UUID
	Version    int32
	Filename   string
	Status     string
	IndexJobID uuid.UUID
}

// KnowledgeQueuedResult 是重新入队类操作的结果。

type KnowledgeQueuedResult struct {
	JobID      uuid.UUID
	DocumentID uuid.UUID
	Status     string
}

// KnowledgeRetryResult 是批量重试入队的结果。

type KnowledgeRetryResult struct {
	Queued int64
}

// KnowledgeDocumentVersionsResult 是版本列表的结果。

type KnowledgeDocumentVersionsResult struct {
	CurrentVersion int32
	Items          []model.DocumentVersionModel
}

// KnowledgeRestoreResult 是历史版本恢复的结果。

type KnowledgeRestoreResult struct {
	DocumentID uuid.UUID
	Version    int32
	IndexJobID uuid.UUID
	Status     string
}

// KnowledgeStoredObject 是对象存储读取句柄，logic 层负责 Stat 校验，handler 只负责流式拷贝。

type KnowledgeStoredObject struct {
	Body     io.ReadCloser
	MimeType string
	Filename string
	FileSize int64
}

// KnowledgeClaimedIndexJob 是 worker 从队列认领到的任务。

type KnowledgeClaimedIndexJob struct {
	ID              uuid.UUID
	TenantID        uuid.UUID
	KnowledgeBaseID uuid.UUID
	DocumentID      uuid.UUID
}

// KnowledgeVersionUploadInput 是版本替换写入所需的全部字段。

type KnowledgeIndexContext struct {
	Document model.DocumentModel
	Base     model.KnowledgeBaseModel
	Content  string
}

type ConversationConversationItem struct {
	model.ConversationModel
	CustomerName *string `gorm:"column:customer_name"`
	ChannelName  string  `gorm:"column:channel_name"`
	AssigneeName *string `gorm:"column:assignee_name"`
}

// ConversationRequestInfo 携带审计记录需要的 HTTP 请求元信息。

type ConversationAssignResult struct {
	ConversationID uuid.UUID
	AgentID        uuid.UUID
	Unchanged      bool
	Assignment     model.ConversationAssignmentModel
}

// ConversationSendMessageResult 区分新建消息与 client_message_id 命中的幂等返回。

type ConversationSendMessageResult struct {
	Message    model.MessageModel
	Idempotent bool
}

type ConversationMessagePage struct {
	Items             []model.MessageModel
	NextAfterSequence int64
	HasMore           bool
}

type AttachmentAttachmentItem struct {
	ID        uuid.UUID `gorm:"column:id"`
	MessageID uuid.UUID `gorm:"column:message_id"`
	Filename  string    `gorm:"column:filename"`
	MimeType  string    `gorm:"column:mime_type"`
	FileSize  int64     `gorm:"column:file_size"`
	CreatedAt time.Time `gorm:"column:created_at"`
}

// AttachmentUploadFile 是 handler 从 multipart 请求中解析出的文件内容。

type AttachmentUploadFile struct {
	File     io.ReadSeeker
	Filename string
	Size     int64
}

type AttachmentUploadResult struct {
	ID             uuid.UUID
	MessageID      uuid.UUID
	Filename       string
	MimeType       string
	FileSize       int64
	ChecksumSHA256 string
}

// AttachmentStoredObject 是对象存储中已打开的对象，logic 用 Stat 判断对象是否存在。

type AttachmentStoredObject struct {
	Body    io.ReadCloser
	statErr func() error
}

// AttachmentNewStoredObject 构造已打开的存储对象；statErr 用于校验远端对象是否存在。

func AttachmentNewStoredObject(body io.ReadCloser, statErr func() error) *AttachmentStoredObject {
	return &AttachmentStoredObject{Body: body, statErr: statErr}
}

func (o *AttachmentStoredObject) Read(p []byte) (int, error) { return o.Body.Read(p) }
func (o *AttachmentStoredObject) Close() error               { return o.Body.Close() }
func (o *AttachmentStoredObject) Stat() error {
	if o.statErr == nil {
		return nil
	}
	return o.statErr()
}

type AttachmentDownloadResult struct {
	Row    model.MessageAttachmentModel
	Object *AttachmentStoredObject
}

type AnalyticsDateRange struct {
	From time.Time
	To   time.Time
	End  time.Time
}

type AnalyticsConversationMetrics struct {
	Created   int64 `gorm:"column:created_conversation_count"`
	Resolved  int64 `gorm:"column:resolved_conversation_count"`
	Active    int64 `gorm:"column:active_conversation_count"`
	Customers int64 `gorm:"column:contacted_customer_count"`
}

type AnalyticsMessageMetrics struct {
	Total    int64 `gorm:"column:message_count"`
	Customer int64 `gorm:"column:customer_message_count"`
	Agent    int64 `gorm:"column:agent_message_count"`
	AI       int64 `gorm:"column:ai_message_count"`
}

type AnalyticsAIMetrics struct {
	Runs    int64   `gorm:"column:ai_run_count"`
	Failed  int64   `gorm:"column:failed_run_count"`
	Input   int64   `gorm:"column:input_token_count"`
	Output  int64   `gorm:"column:output_token_count"`
	Latency float64 `gorm:"column:average_latency_ms"`
}

type AnalyticsOverview struct {
	Conversations           AnalyticsConversationMetrics
	Messages                AnalyticsMessageMetrics
	AI                      AnalyticsAIMetrics
	AvgFirstResponseSeconds float64
}

type AnalyticsTrendItem struct {
	BucketDate    time.Time `gorm:"column:bucket_date"`
	CreatedCount  int64     `gorm:"column:created_count"`
	ResolvedCount int64     `gorm:"column:resolved_count"`
	MessageCount  int64     `gorm:"column:message_count"`
}

type AnalyticsChannelMetric struct {
	Name          string `gorm:"column:channel_name"`
	Type          string `gorm:"column:channel_type"`
	Conversations int64  `gorm:"column:conversation_count"`
	Resolved      int64  `gorm:"column:resolved_count"`
	Messages      int64  `gorm:"column:message_count"`
	Customers     int64  `gorm:"column:customer_count"`
}

type AnalyticsAgentMetric struct {
	AgentID                 uuid.UUID `gorm:"column:agent_id"`
	Name                    string    `gorm:"column:agent_name"`
	Email                   string    `gorm:"column:agent_email"`
	Assigned                int64     `gorm:"column:assigned_count"`
	Resolved                int64     `gorm:"column:resolved_count"`
	Active                  int64     `gorm:"column:active_count"`
	Messages                int64     `gorm:"column:agent_message_count"`
	AvgFirstResponseSeconds float64   `gorm:"column:avg_first_response_seconds"`
}

type AnalyticsAIUsageItem struct {
	Provider     string  `gorm:"column:provider_name"`
	Model        string  `gorm:"column:model_name"`
	Runs         int64   `gorm:"column:run_count"`
	Succeeded    int64   `gorm:"column:succeeded_count"`
	Failed       int64   `gorm:"column:failed_count"`
	InputTokens  int64   `gorm:"column:input_token_count"`
	OutputTokens int64   `gorm:"column:output_token_count"`
	AvgLatencyMS float64 `gorm:"column:average_latency_ms"`
}

type AnalyticsCustomerSummary struct {
	NewCustomers    int64 `gorm:"column:new_customer_count"`
	ActiveCustomers int64 `gorm:"column:active_customer_count"`
	RepeatCustomers int64 `gorm:"column:repeat_customer_count"`
}

type AnalyticsTopCustomer struct {
	CustomerID    uuid.UUID `gorm:"column:customer_id"`
	Name          string    `gorm:"column:customer_name"`
	Email         string    `gorm:"column:customer_email"`
	Conversations int64     `gorm:"column:conversation_count"`
	LastContact   time.Time `gorm:"column:last_contact_at"`
}

type AnalyticsCustomerMetrics struct {
	Summary AnalyticsCustomerSummary
	Top     []AnalyticsTopCustomer
}

type AnalyticsConversationExport struct {
	At       time.Time `gorm:"column:created_at"`
	Status   string    `gorm:"column:conversation_status"`
	Priority int       `gorm:"column:priority_level"`
	Channel  string    `gorm:"column:channel_name"`
	Mode     string    `gorm:"column:handling_mode"`
}

type AnalyticsChannelExport struct {
	Name          string `gorm:"column:channel_name"`
	Type          string `gorm:"column:channel_type"`
	Conversations int64  `gorm:"column:conversation_count"`
	Resolved      int64  `gorm:"column:resolved_count"`
	Messages      int64  `gorm:"column:message_count"`
}

type AnalyticsAgentExport struct {
	Name     string `gorm:"column:agent_name"`
	Email    string `gorm:"column:agent_email"`
	Assigned int64  `gorm:"column:assigned_count"`
	Resolved int64  `gorm:"column:resolved_count"`
	Active   int64  `gorm:"column:active_count"`
}

type AnalyticsAIUsageExport struct {
	Provider string `gorm:"column:provider_name"`
	Model    string `gorm:"column:model_name"`
	Status   string `gorm:"column:run_status"`
	Runs     int64  `gorm:"column:run_count"`
	Input    int64  `gorm:"column:input_token_count"`
	Output   int64  `gorm:"column:output_token_count"`
}

// AnalyticsExportRows 是导出查询的原始结果，由 HTTP 层格式化为 CSV。

type AnalyticsExportRows struct {
	Conversations []AnalyticsConversationExport
	Channels      []AnalyticsChannelExport
	Agents        []AnalyticsAgentExport
	AIUsage       []AnalyticsAIUsageExport
}

type RealtimeStreamError struct {
	Code    string
	TraceID string
}

type PlatformTenantRow struct {
	ID                 uuid.UUID
	Name               string
	Slug               string
	Status             string
	PlanCode           string
	CreatedAt          string
	UsersCount         int64
	CustomersCount     int64
	ConversationsCount int64
}

type AuthUserView struct {
	ID          string
	Email       string
	DisplayName string
	Avatar      string
	Status      string
}

// AuthTenantView 是租户视图（logic → handler）。

type AuthTenantView struct {
	ID   string
	Name string
	Slug string
}

// AuthAuthResult 是认证结果（logic → handler）。

type AuthAuthResult struct {
	AccessToken  string
	RefreshToken string
	TokenType    string
	ExpiresIn    int64
	User         AuthUserView
	Tenant       AuthTenantView
}

// AuthWorkspaceView 是某账号可切换的工作空间视图。
type AuthWorkspaceView struct {
	TenantID   uuid.UUID
	Name       string
	Slug       string
	MemberID   uuid.UUID
	IsPersonal bool
	RoleCodes  []string
}

// AuthIdentity 是从 access token 解析出的身份（logic → handler middleware）。

type AuthIdentity struct {
	UserID    uuid.UUID
	AccountID uuid.UUID
	TenantID  uuid.UUID
}
