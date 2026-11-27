package contract

import (
	json "encoding/json"
	errors "errors"
	schema "github.com/cloudwego/eino/schema"
	uuid "github.com/google/uuid"
	time "time"
)

// QualityScorecardResult 是创建评分卡的返回结果。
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

// QualityConversationReview 是评估会话所需的会话与消息。
type QualityConversationReview struct {
	Conversation *APIConversation
	Messages     []APIMessage
}

// QualityReviewResult 是质检评估结果（同时用于响应）。
type QualityReviewResult struct {
	ID                uuid.UUID
	OverallScore      int
	QualityAssessment QualityAssessment
}

// CustomerCustomerDetail 是客户详情视图（logic → handler）。
type CustomerCustomerDetail struct {
	Customer   APICustomer
	Identities []APICustomerIdentity
}

// CustomerCustomerContactLookupRow 是联系人反查的聚合查询结果（repo → logic → handler）。
type CustomerCustomerContactLookupRow struct {
	ContactID   uuid.UUID
	CustomerID  uuid.UUID
	DisplayName *string
	Email       *string
	Phone       *string
	ContactType string
	Value       string
	IsPrimary   bool
	IsVerified  bool
}

// CustomerCustomerIdentityListRow 是客户身份列表查询结果（repo → logic → handler）。
type CustomerCustomerIdentityListRow struct {
	APICustomerIdentity
	ChannelName string
	ChannelType string
}

// CustomerCustomerIdentityResolvedRow 是渠道身份解析查询结果（repo → logic → handler）。
type CustomerCustomerIdentityResolvedRow struct {
	APICustomerIdentity
	ChannelName string
	ChannelType string
	DisplayName *string
	Email       *string
	Phone       *string
}

// CustomerAttachedIdentity 是附加渠道身份的结果（logic → handler）。
type CustomerAttachedIdentity struct {
	Item    APICustomerIdentity
	Channel APIChannel
	Created bool
}

// CustomerResolvedIdentity 是渠道身份解析的结果（logic → handler）。
type CustomerResolvedIdentity struct {
	Row     CustomerCustomerIdentityResolvedRow
	Channel APIChannel
}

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
	ID                      uuid.UUID
	Email                   string
	DisplayName             string
	Avatar                  string
	Status                  string
	SupportOpsPresence      string
	MaxConcurrent           int
	ActiveConversations     int
	ResolvedToday           int
	AvgFirstResponseSeconds float64
}

// SupportOpsTeamRow 是团队列表的一行。
type SupportOpsTeamRow struct {
	ID          uuid.UUID
	Name        string
	Description *string
	IsDefault   bool
	MemberCount int
	CreatedAt   time.Time
}

// SupportOpsTeamMemberRow 是团队成员列表的一行。
type SupportOpsTeamMemberRow struct {
	UserID             uuid.UUID
	Email              string
	DisplayName        string
	Avatar             string
	SupportOpsPresence string
	CreatedAt          time.Time
}

// SupportOpsNoteRow 是内部备注列表的一行。
type SupportOpsNoteRow struct {
	ID         uuid.UUID
	Body       string
	AuthorID   uuid.UUID
	AuthorName string
	CreatedAt  time.Time
}

// SupportOpsQuickReplyRow 是快捷回复列表的一行。
type SupportOpsQuickReplyRow struct {
	ID         uuid.UUID
	Shortcut   string
	Title      string
	Content    string
	Visibility string
	CreatedBy  uuid.UUID
	CreatedAt  time.Time
}

// SupportOpsSLARow 是 SLA 策略列表的一行。
type SupportOpsSLARow struct {
	ID                   uuid.UUID
	Name                 string
	FirstResponseSeconds int
	ResolutionSeconds    int
	Enabled              bool
	IsDefault            bool
	CreatedAt            time.Time
}

// SupportOpsTeamCreated 是团队创建结果。
type SupportOpsTeamCreated struct {
	ID          uuid.UUID
	Name        string
	Description string
	IsDefault   bool
	CreatedAt   time.Time
}

// SupportOpsNoteCreated 是内部备注创建结果。
type SupportOpsNoteCreated struct {
	ID         uuid.UUID
	Body       string
	AuthorID   uuid.UUID
	AuthorName string
	CreatedAt  time.Time
}

// SupportOpsQuickReplyCreated 是快捷回复创建结果。
type SupportOpsQuickReplyCreated struct {
	ID         uuid.UUID
	Shortcut   string
	Title      string
	Content    string
	Visibility string
}

// SupportOpsSLACreated 是 SLA 策略创建结果。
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
	ID             uuid.UUID
	Status         string
	AssignedUserID *uuid.UUID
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

// SupportOpsAssignmentResult 是会话认领/自动分配结果。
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

// AIModelConfigItem 是模型配置的跨层视图（logic → handler）。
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

// AIPromptSaveResult 表示提示词保存结果，Created 为 true 时新建了版本。
type AIPromptSaveResult struct {
	Version APIPromptVersion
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
