package contract

import (
	uuid "github.com/google/uuid"
	time "time"
)

type AnalyticsDateRange struct {
	From time.Time
	To   time.Time
	End  time.Time
}

type AnalyticsConversationMetrics struct {
	Created   int64
	Resolved  int64
	Active    int64
	Customers int64
}

type AnalyticsMessageMetrics struct {
	Total    int64
	Customer int64
	Agent    int64
	AI       int64
}

type AnalyticsAIMetrics struct {
	Runs    int64
	Failed  int64
	Input   int64
	Output  int64
	Latency float64
}

type AnalyticsOverview struct {
	Conversations           AnalyticsConversationMetrics
	Messages                AnalyticsMessageMetrics
	AI                      AnalyticsAIMetrics
	AvgFirstResponseSeconds float64
}

type AnalyticsTrendItem struct {
	BucketDate    time.Time
	CreatedCount  int64
	ResolvedCount int64
	MessageCount  int64
}

type AnalyticsChannelMetric struct {
	Name          string
	Type          string
	Conversations int64
	Resolved      int64
	Messages      int64
	Customers     int64
}

type AnalyticsAgentMetric struct {
	AgentID                 uuid.UUID
	Name                    string
	Email                   string
	Assigned                int64
	Resolved                int64
	Active                  int64
	Messages                int64
	AvgFirstResponseSeconds float64
}

type AnalyticsAIUsageItem struct {
	Provider     string
	Model        string
	Runs         int64
	Succeeded    int64
	Failed       int64
	InputTokens  int64
	OutputTokens int64
	AvgLatencyMS float64
}

type AnalyticsCustomerSummary struct {
	NewCustomers    int64
	ActiveCustomers int64
	RepeatCustomers int64
}

type AnalyticsTopCustomer struct {
	CustomerID    uuid.UUID
	Name          string
	Email         string
	Conversations int64
	LastContact   time.Time
}

type AnalyticsCustomerMetrics struct {
	Summary AnalyticsCustomerSummary
	Top     []AnalyticsTopCustomer
}

type AnalyticsConversationExport struct {
	At       time.Time
	Status   string
	Priority int
	Channel  string
	Mode     string
}

type AnalyticsChannelExport struct {
	Name          string
	Type          string
	Conversations int64
	Resolved      int64
	Messages      int64
}

type AnalyticsAgentExport struct {
	Name     string
	Email    string
	Assigned int64
	Resolved int64
	Active   int64
}

type AnalyticsAIUsageExport struct {
	Provider string
	Model    string
	Status   string
	Runs     int64
	Input    int64
	Output   int64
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
