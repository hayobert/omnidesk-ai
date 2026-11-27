package contract

import (
	json "encoding/json"
	uuid "github.com/google/uuid"
	time "time"
)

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

// MarketingAudienceFilter 是受众/收件人查询的分群条件。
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

// ChannelCreateChannelInput 是创建频道的业务输入。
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

// ChannelAuditContext 是写审计日志所需的 HTTP 请求上下文。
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

// CRMFollowupInput 是创建跟进的输入。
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

// WorkflowCondition 是工作流触发条件的字段、操作符与取值。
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
