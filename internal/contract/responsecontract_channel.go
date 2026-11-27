package contract

import (
	json "encoding/json"
	errors "errors"
	uuid "github.com/google/uuid"
	time "time"
)

var ChannelErrConversationClosed = errors.New("conversation is closed")

// ChannelResolvedChannel 对应 resolve_public_channel(?) 的查询结果。
type ChannelResolvedChannel struct {
	TenantID       uuid.UUID
	ChannelID      uuid.UUID
	ChannelType    string
	AllowedOrigins APIStringArray
	PublicConfig   json.RawMessage
	ChannelStatus  string
	TenantStatus   string
}

// ChannelResolvedAPIKey 对应 resolve_api_key(?) 的查询结果。
type ChannelResolvedAPIKey struct {
	TenantID  uuid.UUID
	APIKeyID  uuid.UUID
	Scopes    APIStringArray
	ExpiresAt *time.Time
	RevokedAt *time.Time
}

// ChannelIngestResult 是 API 入站消息处理结果。
type ChannelIngestResult struct {
	CustomerID     uuid.UUID
	ConversationID uuid.UUID
	Message        APIMessage
	Duplicate      bool
}

// ChannelMessageResult 是入站消息写入结果。
type ChannelMessageResult struct {
	Message   APIMessage
	Duplicate bool
}

// ChannelMessageList 是分页消息查询结果。
type ChannelMessageList struct {
	Items             []APIMessage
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
	ID         uuid.UUID
	Name       string
	KeyPrefix  string
	Scopes     []string
	LastUsedAt *time.Time
	ExpiresAt  *time.Time
	RevokedAt  *time.Time
	CreatedAt  time.Time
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

// CRMSegmentView 是分群列表项（含命中的客户数）。
type CRMSegmentView struct {
	Segment       APICustomerSegment
	CustomerCount int64
}

// CRMSegmentCustomersView 是分群客户查询结果。
type CRMSegmentCustomersView struct {
	Items []APICustomer
	Count int
	Limit int
}

// CRMStageCount 是生命周期阶段汇总。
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

// WorkflowTestResult 是工作流条件测试的结果。
type WorkflowTestResult struct {
	Matched      bool
	Reason       string
	WouldExecute []string
}

// WorkflowClaimedRun 对应 claim_workflow_run(?) 的查询结果。
type WorkflowClaimedRun struct {
	ID       uuid.UUID
	TenantID uuid.UUID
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
	ID uuid.UUID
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

// MemberInviteResult 是邀请成功后返回给 HTTP 层的数据。
type MemberInviteResult struct {
	Invitation  APIMemberInvitation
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
	BillingSubscription *APIBillingSubscription
	Plan                APIBillingPlan
	Status              string
}
