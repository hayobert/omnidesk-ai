package contract

import (
	uuid "github.com/google/uuid"
	time "time"
)

// IntegrationResolvedChannel 是入站集成解析出的渠道与租户状态（repo → logic）。
type IntegrationResolvedChannel struct {
	TenantID      uuid.UUID
	ChannelID     uuid.UUID
	ChannelType   string
	ChannelStatus string
	TenantStatus  string
}

// IntegrationRetryResult 是重投请求的处理结果。
type IntegrationRetryResult struct {
	DeliveryID uuid.UUID
	Status     string
}

// IntegrationWhatsAppEntry 是 WhatsApp webhook 中的单个变更条目。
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

// IntegrationTelegramMessage 是 Telegram webhook 更新中的消息载荷。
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

// MarketingAudienceCandidate 是候选收件人的基础联系信息（repo → logic）。
type MarketingAudienceCandidate struct {
	ID    uuid.UUID
	Email string
	Phone string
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
	CustomerID   uuid.UUID
	CustomerName string
	Email        string
	Channel      string
	Status       string
	Source       string
	CapturedAt   *time.Time
	WithdrawnAt  *time.Time
	Suppressed   bool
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
	ID           uuid.UUID
	Email        string
	Phone        string
	Status       string
	AttemptCount int
	ErrorMessage *string
	QueuedAt     *time.Time
	SentAt       *time.Time
	OpenedAt     *time.Time
	ClickedAt    *time.Time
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
	ID              uuid.UUID
	DisplayName     string
	ConfigEncrypted string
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
	ID              uuid.UUID
	Channel         string
	Provider        string
	DisplayName     string
	Enabled         bool
	IsDefault       bool
	ConfigEncrypted string
	CreatedAt       time.Time
	UpdatedAt       time.Time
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
	TenantID   uuid.UUID
	CampaignID uuid.UUID
}
