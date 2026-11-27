package contract

import (
	uuid "github.com/google/uuid"
	time "time"
)

// MemberMemberFilter 是成员列表查询条件。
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

// MemberAcceptInput 是受邀用户接受成员邀请的输入。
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

// KnowledgeVersionUploadInput 是版本替换写入所需的全部字段。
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

// ObservabilityRequestMetric 是按方法/路由/状态码聚合的请求指标。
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

// ConversationRequestInfo 携带审计记录需要的 HTTP 请求元信息。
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

// AuthLoginInput 是登录业务输入；TenantSlug 可选，省略时按“个人空间优先、最早加入”的规则选择默认工作空间。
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
