// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/mail"
	"net/smtp"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

// MarketingLogic 持有根库句柄，供 Click/Open/Unsubscribe 等无租户中间件的入口使用。
type MarketingLogic struct {
	ctx  context.Context
	repo *repo.MarketingRepo
	db   *gorm.DB
}

// NewMarketingLogic 构造每请求一份的 MarketingLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewMarketingLogic(ctx context.Context) *MarketingLogic {
	in := infra.From(ctx)
	return &MarketingLogic{ctx: ctx, repo: repo.NewMarketingRepo(), db: in.DB}
}

func (l *MarketingLogic) List() ([]contract.MarketingCampaignListItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ListCampaigns(l.ctx, tx)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list campaigns", 500, err)
	}
	out := make([]contract.MarketingCampaignListItem, 0, len(rows))
	for _, row := range rows {
		counts, _ := l.repo.CampaignCounts(l.ctx, tx, row.ID)
		out = append(out, contract.MarketingCampaignListItem{MarketingCampaign: row, Counts: counts})
	}
	return out, nil
}

// normalizeCampaignChannel 将活动 / 模板渠道规范化为 email 或 sms。
func normalizeCampaignChannel(raw string) string {
	if strings.EqualFold(strings.TrimSpace(raw), "sms") {
		return "sms"
	}
	return "email"
}

// normalizeProviderID 校验活动 / 模板选择的渠道；邮件允许空值（走默认配置），短信必须指定渠道。
func (l *MarketingLogic) normalizeProviderID(channel, providerID string) (*uuid.UUID, error) {
	raw := strings.TrimSpace(providerID)
	if raw == "" || raw == "default" {
		if channel == "sms" {
			return nil, apperrors.New(apperrors.CodeInvalidProvider, "sms campaigns require an sms provider", 400)
		}
		return nil, nil
	}
	id, err := uuid.Parse(raw)
	if err != nil {
		return nil, apperrors.New(apperrors.CodeInvalidProvider, "provider_id must be a UUID", 400)
	}
	scope, _ := tenant.FromContext(l.ctx)
	row, err := l.repo.FindProvider(l.ctx, scope.DB, id)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load provider", 500, err)
	}
	if row == nil || row.Channel != channel {
		return nil, apperrors.New(apperrors.CodeProviderNotFound, channel+" provider not found", 404)
	}
	return &id, nil
}

func (l *MarketingLogic) Create(userID *uuid.UUID, in contract.MarketingCampaignInput) (contract.MarketingCampaign, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	in.Name = strings.TrimSpace(in.Name)
	in.Subject = strings.TrimSpace(in.Subject)
	channel := normalizeCampaignChannel(in.Channel)
	if in.Name == "" || len(in.Name) > 160 || in.Subject == "" || len(in.Subject) > 240 || len(in.BodyHTML) > 500000 || len(in.BodyText) > 100000 {
		return contract.MarketingCampaign{}, apperrors.New(apperrors.CodeInvalidCampaign, "campaign content exceeds supported limits", 400)
	}
	var segmentID *uuid.UUID
	if in.SegmentID != "" {
		id, err := uuid.Parse(in.SegmentID)
		if err != nil {
			return contract.MarketingCampaign{}, apperrors.New(apperrors.CodeInvalidSegment, "segment_id must be a UUID", 400)
		}
		exists, err := l.repo.SegmentExists(l.ctx, tx, id)
		if err != nil || !exists {
			return contract.MarketingCampaign{}, apperrors.Wrap(apperrors.CodeSegmentNotFound, "customer segment not found", 404, err)
		}
		segmentID = &id
	}
	providerID, err := l.normalizeProviderID(channel, in.ProviderID)
	if err != nil {
		return contract.MarketingCampaign{}, err
	}
	if channel == "sms" {
		in.BodyHTML = ""
	}
	item := contract.MarketingCampaign{
		ID: uuid.New(), TenantID: tenantID, Channel: channel, Name: in.Name, Subject: in.Subject,
		BodyHTML: in.BodyHTML, BodyText: in.BodyText, SegmentID: segmentID, ProviderID: providerID,
		Status: "draft", CreatedAt: time.Now().UTC(), CreatedBy: userID,
	}
	if err := l.repo.CreateCampaign(l.ctx, tx, item); err != nil {
		return contract.MarketingCampaign{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create campaign", 500, err)
	}
	return item, nil
}

// segmentCriteria 解析 customer_segments.criteria JSON 列（不参与 HTTP 层）。
// 历史数据由 CRM 以 Go 字段名写入，同时兼容 snake_case 以便读取早期数据。
type segmentCriteria struct {
	LifecycleStage    string
	EmailPresent      *bool
	TagID             string
	CreatedWithinDays int
	InactiveDays      int
}

type legacySegmentCriteria struct {
	LifecycleStage    string `json:"lifecycle_stage"`
	EmailPresent      *bool  `json:"email_present"`
	TagID             string `json:"tag_id"`
	CreatedWithinDays *int   `json:"created_within_days"`
	InactiveDays      *int   `json:"inactive_days"`
}

func decodeSegmentCriteria(raw []byte) segmentCriteria {
	var current segmentCriteria
	var legacy legacySegmentCriteria
	_ = json.Unmarshal(raw, &current)
	_ = json.Unmarshal(raw, &legacy)
	if current.LifecycleStage == "" {
		current.LifecycleStage = legacy.LifecycleStage
	}
	if current.EmailPresent == nil {
		current.EmailPresent = legacy.EmailPresent
	}
	if current.TagID == "" {
		current.TagID = legacy.TagID
	}
	if current.CreatedWithinDays == 0 && legacy.CreatedWithinDays != nil {
		current.CreatedWithinDays = *legacy.CreatedWithinDays
	}
	if current.InactiveDays == 0 && legacy.InactiveDays != nil {
		current.InactiveDays = *legacy.InactiveDays
	}
	return current
}

func (l *MarketingLogic) audienceFilter(ctx context.Context, tx *gorm.DB, campaign contract.MarketingCampaign, withEmailPresent bool) contract.MarketingAudienceFilter {
	filter := contract.MarketingAudienceFilter{Channel: normalizeCampaignChannel(campaign.Channel)}
	if campaign.SegmentID == nil {
		return filter
	}
	filter.SegmentID = *campaign.SegmentID
	raw, _ := l.repo.LoadSegmentCriteria(ctx, tx, *campaign.SegmentID)
	criteria := decodeSegmentCriteria(raw)
	filter.LifecycleStage = criteria.LifecycleStage
	if withEmailPresent {
		filter.EmailPresent = criteria.EmailPresent
	}
	filter.TagID = criteria.TagID
	filter.CreatedWithinDays = criteria.CreatedWithinDays
	filter.InactiveDays = criteria.InactiveDays
	return filter
}

func (l *MarketingLogic) Audience(campaignID uuid.UUID) (contract.MarketingAudienceView, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	campaign, err := l.repo.FindCampaign(l.ctx, tx, campaignID)
	if err != nil || campaign == nil {
		return contract.MarketingAudienceView{}, apperrors.Wrap(apperrors.CodeCampaignNotFound, "campaign not found", 404, err)
	}
	channel := normalizeCampaignChannel(campaign.Channel)
	candidates, err := l.repo.AudienceCandidates(l.ctx, tx, l.audienceFilter(l.ctx, tx, *campaign, true))
	if err != nil {
		return contract.MarketingAudienceView{}, apperrors.Wrap(apperrors.CodeDatabase, "could not resolve campaign audience", 500, err)
	}
	out := make([]contract.MarketingAudienceItem, 0, len(candidates))
	for _, r := range candidates {
		if channel != "sms" {
			suppressed, _ := l.repo.IsSuppressed(l.ctx, tx, r.Email)
			if suppressed {
				continue
			}
		}
		out = append(out, contract.MarketingAudienceItem{CustomerID: r.ID, Email: r.Email, Phone: r.Phone})
	}
	return contract.MarketingAudienceView{Count: len(out), Items: out[:min(len(out), 500)]}, nil
}

func (l *MarketingLogic) Prepare(campaignID uuid.UUID) (contract.MarketingPrepareResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	campaign, err := l.repo.FindDraftCampaign(l.ctx, tx, campaignID)
	if err != nil || campaign == nil {
		return contract.MarketingPrepareResult{}, apperrors.Wrap(apperrors.CodeCampaignNotDraft, "only draft campaigns can be prepared", 409, err)
	}
	candidates, err := l.repo.RecipientCandidates(l.ctx, tx, l.audienceFilter(l.ctx, tx, *campaign, false))
	if err != nil {
		return contract.MarketingPrepareResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not resolve recipients", 500, err)
	}
	queued := 0
	channel := normalizeCampaignChannel(campaign.Channel)
	for _, r := range candidates {
		if channel != "sms" {
			suppressed, _ := l.repo.IsSuppressed(l.ctx, tx, r.Email)
			if suppressed {
				continue
			}
		}
		email, phone := r.Email, ""
		if channel == "sms" {
			email, phone = "", r.Phone
		}
		rec := contract.MarketingRecipient{
			ID: uuid.New(), TenantID: tenantID, CampaignID: campaignID, CustomerID: r.ID,
			Email: email, Phone: phone, RecipientToken: uuid.New(), Status: "queued",
		}
		if err := l.repo.CreateRecipient(l.ctx, tx, rec); err == nil {
			queued++
		}
	}
	now := time.Now().UTC()
	_, _ = l.repo.UpdateCampaign(l.ctx, tx, campaignID, map[string]any{"status": "ready", "updated_at": now})
	return contract.MarketingPrepareResult{CampaignID: campaignID, Queued: queued, Suppressed: len(candidates) - queued}, nil
}

// MarketingSMTPConfig 是营销邮件实际使用的 SMTP 参数。
type MarketingSMTPConfig struct {
	Host     string `json:"host"`
	Port     string `json:"port"`
	User     string `json:"user"`
	Password string `json:"password"`
	From     string `json:"from"`
}

func smtpConfigFromEncrypted(encrypted string) (MarketingSMTPConfig, bool) {
	plain, err := decryptProviderConfig(encrypted)
	if err != nil {
		return MarketingSMTPConfig{}, false
	}
	var cfg MarketingSMTPConfig
	if err := json.Unmarshal([]byte(plain), &cfg); err != nil {
		return MarketingSMTPConfig{}, false
	}
	cfg.Host = strings.TrimSpace(cfg.Host)
	cfg.Port = strings.TrimSpace(cfg.Port)
	cfg.From = strings.TrimSpace(cfg.From)
	if cfg.Host == "" || cfg.Port == "" || cfg.From == "" {
		return MarketingSMTPConfig{}, false
	}
	return cfg, true
}

// ResolveSMTPConfigForProvider 优先使用活动/模板指定的已启用邮件渠道；未指定或不可用时回退到租户启用的渠道，再回退到环境变量。
func ResolveSMTPConfigForProvider(ctx context.Context, db *gorm.DB, tenantID uuid.UUID, providerID *uuid.UUID) (MarketingSMTPConfig, error) {
	r := repo.NewMarketingRepo()
	if providerID != nil && *providerID != uuid.Nil {
		row, err := r.FindProvider(ctx, db, *providerID)
		if err == nil && row != nil && row.Channel == "email" {
			if cfg, ok := smtpConfigFromEncrypted(row.ConfigEncrypted); ok {
				return cfg, nil
			}
		}
	}
	row, err := r.FindDefaultEmailProvider(ctx, db, tenantID)
	if err != nil {
		return MarketingSMTPConfig{}, err
	}
	if row != nil {
		if cfg, ok := smtpConfigFromEncrypted(row.ConfigEncrypted); ok {
			return cfg, nil
		}
	}
	return MarketingSMTPConfig{
		Host:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
		Port:     strings.TrimSpace(os.Getenv("SMTP_PORT")),
		User:     os.Getenv("SMTP_USER"),
		Password: os.Getenv("SMTP_PASSWORD"),
		From:     strings.TrimSpace(os.Getenv("SMTP_FROM")),
	}, nil
}

// ResolveSMTPConfig 保留原签名，使用租户当前启用的邮件渠道或环境变量。
func ResolveSMTPConfig(ctx context.Context, db *gorm.DB, tenantID uuid.UUID) (MarketingSMTPConfig, error) {
	return ResolveSMTPConfigForProvider(ctx, db, tenantID, nil)
}

// ResolveSMSConfigForProvider 读取短信渠道配置；凭据不回显，配置无效时报错。
func ResolveSMSConfigForProvider(ctx context.Context, db *gorm.DB, providerID *uuid.UUID) (MarketingSMSConfig, string, error) {
	if providerID == nil || *providerID == uuid.Nil {
		return MarketingSMSConfig{}, "", apperrors.New(apperrors.CodeInvalidProvider, "sms campaigns require an sms provider", 503)
	}
	row, err := repo.NewMarketingRepo().FindProvider(ctx, db, *providerID)
	if err != nil {
		return MarketingSMSConfig{}, "", apperrors.Wrap(apperrors.CodeDatabase, "could not load sms provider", 500, err)
	}
	if row == nil || row.Channel != "sms" {
		return MarketingSMSConfig{}, "", apperrors.New(apperrors.CodeProviderNotFound, "sms provider not found", 404)
	}
	plain, err := decryptProviderConfig(row.ConfigEncrypted)
	if err != nil {
		return MarketingSMSConfig{}, "", apperrors.New(apperrors.CodeInvalidProviderConfig, "sms provider configuration is invalid", 503)
	}
	var cfg MarketingSMSConfig
	if err := json.Unmarshal([]byte(plain), &cfg); err != nil {
		return MarketingSMSConfig{}, "", apperrors.New(apperrors.CodeInvalidProviderConfig, "sms provider configuration is invalid", 503)
	}
	return cfg, row.Provider, nil
}

// sendSMSCampaign 按短信渠道发送，一条失败不影响其他收件人。
func (l *MarketingLogic) sendSMSCampaign(tx *gorm.DB, tenantID uuid.UUID, campaign contract.MarketingCampaign) (contract.MarketingSendResult, error) {
	cfg, provider, err := ResolveSMSConfigForProvider(l.ctx, tx, campaign.ProviderID)
	if err != nil {
		return contract.MarketingSendResult{}, err
	}
	_, _ = l.repo.UpdateCampaign(l.ctx, tx, campaign.ID, map[string]any{"status": "sending", "started_at": time.Now().UTC()})
	recipients, err := l.repo.QueuedRecipients(l.ctx, tx, campaign.ID, 50)
	if err != nil {
		return contract.MarketingSendResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load queued recipients", 500, err)
	}
	sent, failed := 0, 0
	for _, r := range recipients {
		messageID, sendErr := SendMarketingSMS(l.ctx, cfg, provider, r.Phone, campaign.BodyText)
		if sendErr != nil {
			failed++
			_ = l.repo.UpdateRecipient(l.ctx, tx, r.ID, map[string]any{"status": "failed", "error_message": truncateSMSResponse(sendErr.Error())})
			continue
		}
		sent++
		_ = l.repo.UpdateRecipient(l.ctx, tx, r.ID, map[string]any{
			"status": "sent", "sent_at": time.Now().UTC(), "provider_message_id": messageID,
		})
	}
	remain, _ := l.repo.CountQueuedRecipients(l.ctx, tx, campaign.ID)
	status := "sending"
	completedAt := any(nil)
	if remain == 0 {
		status = "completed"
		completedAt = time.Now().UTC()
	}
	_, _ = l.repo.UpdateCampaign(l.ctx, tx, campaign.ID, map[string]any{"status": status, "completed_at": completedAt})
	return contract.MarketingSendResult{Sent: sent, Failed: failed, Remaining: remain, Status: status}, nil
}

// Send 先检查默认 SMTP 配置；默认不可用时仍允许活动指定的渠道生效，保持历史错误优先级。
func (l *MarketingLogic) Send(campaignIDRaw string) (contract.MarketingSendResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	if id, parseErr := uuid.Parse(campaignIDRaw); parseErr == nil {
		if campaign, findErr := l.repo.FindSendableCampaign(l.ctx, tx, id); findErr == nil && campaign != nil && normalizeCampaignChannel(campaign.Channel) == "sms" {
			return l.sendSMSCampaign(tx, scope.TenantID, *campaign)
		}
	}
	smtpCfg, err := ResolveSMTPConfig(l.ctx, tx, scope.TenantID)
	host, port, user, pass, from := smtpCfg.Host, smtpCfg.Port, smtpCfg.User, smtpCfg.Password, smtpCfg.From
	if os.Getenv("PUBLIC_BASE_URL") != "" && (err != nil || host == "" || port == "" || from == "") {
		if id, parseErr := uuid.Parse(campaignIDRaw); parseErr == nil {
			if campaign, findErr := l.repo.FindSendableCampaign(l.ctx, tx, id); findErr == nil && campaign != nil && campaign.ProviderID != nil {
				smtpCfg, err = ResolveSMTPConfigForProvider(l.ctx, tx, scope.TenantID, campaign.ProviderID)
				host, port, user, pass, from = smtpCfg.Host, smtpCfg.Port, smtpCfg.User, smtpCfg.Password, smtpCfg.From
			}
		}
	}
	if err != nil || host == "" || port == "" || from == "" || os.Getenv("PUBLIC_BASE_URL") == "" {
		return contract.MarketingSendResult{}, apperrors.New(apperrors.CodeSmtpNotConfigured, "configure SMTP_HOST, SMTP_PORT, SMTP_FROM and PUBLIC_BASE_URL before sending", 503)
	}
	id, err := uuid.Parse(campaignIDRaw)
	if err != nil {
		return contract.MarketingSendResult{}, apperrors.New(apperrors.CodeInvalidId, "campaign id is invalid", 400)
	}
	campaign, err := l.repo.FindSendableCampaign(l.ctx, tx, id)
	if err != nil || campaign == nil {
		return contract.MarketingSendResult{}, apperrors.Wrap(apperrors.CodeCampaignNotReady, "prepare the campaign before sending", 409, err)
	}
	_, _ = l.repo.UpdateCampaign(l.ctx, tx, id, map[string]any{"status": "sending", "started_at": time.Now().UTC()})
	recipients, err := l.repo.QueuedRecipients(l.ctx, tx, id, 50)
	if err != nil {
		return contract.MarketingSendResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load queued recipients", 500, err)
	}
	sent, failed := 0, 0
	authMethod := smtp.Auth(nil)
	if user != "" {
		authMethod = smtp.PlainAuth("", user, pass, host)
	}
	fromAddress, fromErr := mail.ParseAddress(from)
	if fromErr != nil {
		return contract.MarketingSendResult{}, apperrors.Wrap(apperrors.CodeSmtpInvalidSender, "SMTP_FROM must be a valid email address", 503, fromErr)
	}
	baseURL := PublicMarketingBaseURL()
	for _, r := range recipients {
		unsubscribe := ""
		if baseURL != "" {
			unsubscribe = fmt.Sprintf("%s/api/v1/marketing/unsubscribe/%s", baseURL, r.RecipientToken.String())
		}
		body := campaign.BodyHTML
		if body == "" {
			body = "<pre>" + html.EscapeString(campaign.BodyText) + "</pre>"
		}
		if baseURL != "" {
			body, err = l.rewriteTrackedLinks(l.ctx, tx, r, body)
			if err != nil {
				failed++
				_ = l.repo.UpdateRecipient(l.ctx, tx, r.ID, map[string]any{"status": "failed", "error_message": "could not prepare click tracking"})
				continue
			}
			body += fmt.Sprintf(`<p style="font-size:12px;color:#777">如不希望继续收到邮件，可<a href="%s">取消订阅</a>。</p>`, unsubscribe)
			trackingURL := fmt.Sprintf("%s/api/v1/marketing/open/%s", baseURL, r.RecipientToken.String())
			body += fmt.Sprintf(`<img src="%s" width="1" height="1" alt="" />`, trackingURL)
		}
		toAddress, addressErr := mail.ParseAddress(r.Email)
		if addressErr != nil || toAddress.Address != r.Email {
			failed++
			_ = l.repo.UpdateRecipient(l.ctx, tx, r.ID, map[string]any{"status": "failed", "error_message": "invalid recipient email"})
			continue
		}
		textBody := campaign.BodyText
		if unsubscribe != "" {
			textBody += fmt.Sprintf("\n\n如不希望继续收到邮件，可访问：%s", unsubscribe)
		}
		message := BuildMarketingMessage(from, r.Email, campaign.Subject, textBody, body, unsubscribe)
		err = smtp.SendMail(net.JoinHostPort(host, port), authMethod, fromAddress.Address, []string{r.Email}, message)
		if err != nil {
			failed++
			_ = l.repo.UpdateRecipient(l.ctx, tx, r.ID, map[string]any{"status": "failed", "error_message": err.Error()[:min(len(err.Error()), 490)]})
		} else {
			sent++
			now := time.Now().UTC()
			_ = l.repo.UpdateRecipient(l.ctx, tx, r.ID, map[string]any{"status": "sent", "sent_at": now})
		}
	}
	remain, _ := l.repo.CountQueuedRecipients(l.ctx, tx, id)
	status := "sending"
	if remain == 0 {
		status = "completed"
	}
	completedAt := any(nil)
	if remain == 0 {
		completedAt = time.Now().UTC()
	}
	_, _ = l.repo.UpdateCampaign(l.ctx, tx, id, map[string]any{"status": status, "completed_at": completedAt})
	return contract.MarketingSendResult{Sent: sent, Failed: failed, Remaining: remain, Status: status}, nil
}

func (l *MarketingLogic) Click(token uuid.UUID) (string, error) {
	target, err := l.repo.TrackClick(l.ctx, l.db, token)
	if err != nil || target == nil || *target == "" {
		return "", apperrors.New(apperrors.CodeNotFound, "Link not found", 404)
	}
	parsed, ok := parseTrackableURL(*target)
	if !ok {
		return "", apperrors.New(apperrors.CodeNotFound, "Link not found", 404)
	}
	return parsed.String(), nil
}

func (l *MarketingLogic) Open(token uuid.UUID) {
	_ = l.repo.TrackOpen(l.ctx, l.db, token)
}

func (l *MarketingLogic) Unsubscribe(token uuid.UUID) error {
	ok, err := l.repo.Unsubscribe(l.ctx, l.db, token)
	if err != nil || !ok {
		return apperrors.New(apperrors.CodeNotFound, "Subscription not found", 404)
	}
	return nil
}

func (l *MarketingLogic) Stats(campaignID uuid.UUID) (contract.MarketingCampaignStats, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	stats, err := l.repo.CampaignStats(l.ctx, tx, campaignID)
	if err != nil {
		return contract.MarketingCampaignStats{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load campaign stats", 500, err)
	}
	if campaign, findErr := l.repo.FindCampaign(l.ctx, tx, campaignID); findErr == nil && campaign != nil && normalizeCampaignChannel(campaign.Channel) == "sms" {
		stats.Opened, stats.Clicked = 0, 0
	}
	return stats, nil
}

// Recipients 返回活动详情中的收件人记录。
func (l *MarketingLogic) Recipients(campaignID uuid.UUID) ([]contract.MarketingRecipientDetail, error) {
	scope, _ := tenant.FromContext(l.ctx)
	rows, err := l.repo.CampaignRecipients(l.ctx, scope.DB, campaignID, 200)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load campaign recipients", 500, err)
	}
	return rows, nil
}

func (l *MarketingLogic) ListTemplates() ([]map[string]any, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ListTemplates(l.ctx, tx)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list templates", 500, err)
	}
	return rows, nil
}

func (l *MarketingLogic) CreateTemplate(userID *uuid.UUID, in contract.MarketingTemplateInput) (map[string]any, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 160 || len(in.Subject) > 240 || len(in.BodyHTML) > 500000 || len(in.BodyText) > 100000 {
		return nil, apperrors.New(apperrors.CodeInvalidTemplate, "template fields exceed supported limits", 400)
	}
	channel := normalizeCampaignChannel(in.Channel)
	if strings.TrimSpace(in.BodyHTML) == "" && channel == "email" {
		in.BodyHTML = "<p>" + strings.ReplaceAll(html.EscapeString(in.BodyText), "\n", "<br>") + "</p>"
	}
	if channel == "sms" {
		in.BodyHTML = ""
	}
	providerID, err := l.normalizeProviderID(channel, in.ProviderID)
	if err != nil {
		return nil, err
	}
	row := map[string]any{
		"id": uuid.New(), "tenant_id": tenantID, "name": in.Name, "category": in.Category,
		"subject": in.Subject, "body_html": in.BodyHTML, "body_text": in.BodyText, "provider_id": providerID, "channel": channel, "created_by": userID,
	}
	if err := l.repo.CreateTemplate(l.ctx, tx, row); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not create template", 500, err)
	}
	return row, nil
}

func (l *MarketingLogic) UpdateTemplate(templateID uuid.UUID, in contract.MarketingTemplateInput) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	if strings.TrimSpace(in.Name) == "" || len(in.Name) > 160 || len(in.Subject) > 240 || len(in.BodyHTML) > 500000 || len(in.BodyText) > 100000 {
		return apperrors.New(apperrors.CodeInvalidTemplate, "template fields exceed supported limits", 400)
	}
	channel := normalizeCampaignChannel(in.Channel)
	if strings.TrimSpace(in.BodyHTML) == "" && channel == "email" {
		in.BodyHTML = "<p>" + strings.ReplaceAll(html.EscapeString(in.BodyText), "\n", "<br>") + "</p>"
	}
	if channel == "sms" {
		in.BodyHTML = ""
	}
	providerID, err := l.normalizeProviderID(channel, in.ProviderID)
	if err != nil {
		return err
	}
	affected, err := l.repo.UpdateTemplate(l.ctx, tx, templateID, map[string]any{
		"name": strings.TrimSpace(in.Name), "category": in.Category, "subject": in.Subject,
		"body_html": in.BodyHTML, "body_text": in.BodyText, "provider_id": providerID, "channel": channel, "updated_at": time.Now().UTC(),
	})
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not update template", 500, err)
	}
	if affected == 0 {
		return apperrors.New(apperrors.CodeTemplateNotFound, "template not found", 404)
	}
	return nil
}

func (l *MarketingLogic) DeleteTemplate(templateID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	affected, err := l.repo.DeleteTemplate(l.ctx, tx, templateID, time.Now().UTC())
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not delete template", 500, err)
	}
	if affected == 0 {
		return apperrors.New(apperrors.CodeTemplateNotFound, "template not found", 404)
	}
	return nil
}

// ListConsents 列出客户营销许可状态，供管理页面回显。
func (l *MarketingLogic) ListConsents() ([]contract.MarketingConsentRecord, error) {
	scope, _ := tenant.FromContext(l.ctx)
	rows, err := l.repo.ListConsents(l.ctx, scope.DB)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list marketing consents", 500, err)
	}
	return rows, nil
}

func (l *MarketingLogic) SetConsent(in contract.MarketingConsentInput) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	customerID, err := uuid.Parse(in.CustomerID)
	if err != nil {
		return apperrors.New(apperrors.CodeInvalidCustomerId, "customer_id must be a UUID", 400)
	}
	if !slices.Contains([]string{"email", "sms", "whatsapp", "web_push"}, in.Channel) || !slices.Contains([]string{"granted", "withdrawn", "unknown"}, in.Status) {
		return apperrors.New(apperrors.CodeInvalidConsent, "unsupported channel or consent status", 400)
	}
	if in.Source == "" {
		in.Source = "manual"
	}
	now := time.Now().UTC()
	values := map[string]any{
		"id": uuid.New(), "tenant_id": tenantID, "customer_id": customerID,
		"channel": in.Channel, "status": in.Status, "source": in.Source, "captured_at": now,
		"withdrawn_at": nil,
	}
	if in.Status == "withdrawn" {
		values["withdrawn_at"] = now
	}
	if err := l.repo.SaveConsent(l.ctx, tx, values); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not save consent", 500, err)
	}
	if in.Channel == "email" && in.Status == "withdrawn" {
		email, err := l.repo.CustomerEmail(l.ctx, tx, customerID)
		if err == nil && strings.TrimSpace(email) != "" {
			if err := l.repo.InsertSuppression(l.ctx, tx, tenantID, email); err != nil {
				return apperrors.Wrap(apperrors.CodeDatabase, "consent saved but suppression update failed", 500, err)
			}
		}
	}
	return nil
}

func (l *MarketingLogic) Schedule(campaignID uuid.UUID, scheduledAt time.Time) (contract.MarketingScheduleResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	affected, err := l.repo.ScheduleCampaign(l.ctx, tx, campaignID, map[string]any{
		"status": "scheduled", "scheduled_at": scheduledAt.UTC(), "updated_at": time.Now().UTC(),
	})
	if err != nil {
		return contract.MarketingScheduleResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not schedule campaign", 500, err)
	}
	if affected == 0 {
		return contract.MarketingScheduleResult{}, apperrors.New(apperrors.CodeCampaignNotSchedulable, "campaign cannot be scheduled in its current state", 409)
	}
	return contract.MarketingScheduleResult{Scheduled: true, ScheduledAt: scheduledAt.UTC()}, nil
}

func (l *MarketingLogic) Pause(campaignID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	affected, err := l.repo.PauseCampaign(l.ctx, tx, campaignID, map[string]any{"status": "paused", "updated_at": time.Now().UTC()})
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not pause campaign", 500, err)
	}
	if affected == 0 {
		return apperrors.New(apperrors.CodeCampaignNotPausable, "campaign cannot be paused", 409)
	}
	return nil
}

func (l *MarketingLogic) Resume(campaignID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	affected, err := l.repo.ResumeCampaign(l.ctx, tx, campaignID, map[string]any{"status": "ready", "updated_at": time.Now().UTC()})
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not resume campaign", 500, err)
	}
	if affected == 0 {
		return apperrors.New(apperrors.CodeCampaignNotResumable, "campaign is not paused", 409)
	}
	return nil
}

func (l *MarketingLogic) ListProviders() ([]map[string]any, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ListProviders(l.ctx, tx)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list providers", 500, err)
	}
	return rows, nil
}

// MarketingSMSConfig 是短信渠道配置；不同服务商字段含义相近，统一存为加密 JSON。
type MarketingSMSConfig struct {
	AccessKeyID     string `json:"access_key_id"`
	AccessKeySecret string `json:"access_key_secret"`
	SignName        string `json:"sign_name"`
	TemplateCode    string `json:"template_code"`
	Region          string `json:"region"`
	Endpoint        string `json:"endpoint"`
	Sender          string `json:"sender"`
	AppID           string `json:"app_id"`
}

func mergeSMSCredentials(in *contract.MarketingProviderInput, row *contract.MarketingProviderRecord) error {
	var cfg MarketingSMSConfig
	if json.Unmarshal(in.Config, &cfg) != nil {
		return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
	}
	if row == nil {
		return nil
	}
	var old MarketingSMSConfig
	if plain, err := decryptProviderConfig(row.ConfigEncrypted); err == nil {
		_ = json.Unmarshal([]byte(plain), &old)
	}
	if strings.TrimSpace(cfg.AccessKeyID) == "" {
		cfg.AccessKeyID = old.AccessKeyID
	}
	if strings.TrimSpace(cfg.AccessKeySecret) == "" {
		cfg.AccessKeySecret = old.AccessKeySecret
	}
	if strings.TrimSpace(cfg.AppID) == "" {
		cfg.AppID = old.AppID
	}
	if strings.TrimSpace(cfg.SignName) == "" {
		cfg.SignName = old.SignName
	}
	if strings.TrimSpace(cfg.TemplateCode) == "" {
		cfg.TemplateCode = old.TemplateCode
	}
	if strings.TrimSpace(cfg.Region) == "" {
		cfg.Region = old.Region
	}
	if strings.TrimSpace(cfg.Endpoint) == "" {
		cfg.Endpoint = old.Endpoint
	}
	if strings.TrimSpace(cfg.Sender) == "" {
		cfg.Sender = old.Sender
	}
	merged, err := json.Marshal(cfg)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400, err)
	}
	in.Config = merged
	return nil
}

func normalizeProviderInput(in *contract.MarketingProviderInput) error {
	in.Channel = strings.ToLower(strings.TrimSpace(in.Channel))
	in.Provider = strings.ToLower(strings.TrimSpace(in.Provider))
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if !slices.Contains([]string{"email", "sms"}, in.Channel) || in.Provider == "" || len(in.Provider) > 40 || in.DisplayName == "" || len(in.DisplayName) > 120 || len(in.Config) == 0 || !json.Valid(in.Config) {
		return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
	}
	if in.Channel == "email" {
		if in.Provider != "smtp" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		var cfg MarketingSMTPConfig
		if json.Unmarshal(in.Config, &cfg) != nil || strings.TrimSpace(cfg.Host) == "" || strings.TrimSpace(cfg.Port) == "" || strings.TrimSpace(cfg.From) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
	}
	if in.Channel == "sms" {
		if !slices.Contains([]string{"aliyun", "tencent", "twilio", "custom"}, in.Provider) {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		var cfg MarketingSMSConfig
		if json.Unmarshal(in.Config, &cfg) != nil || strings.TrimSpace(cfg.AccessKeyID) == "" || strings.TrimSpace(cfg.AccessKeySecret) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		if in.Provider != "twilio" && strings.TrimSpace(cfg.SignName) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		if in.Provider == "twilio" && strings.TrimSpace(cfg.Sender) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		if in.Provider == "tencent" && strings.TrimSpace(cfg.AppID) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		if in.Provider == "custom" && strings.TrimSpace(cfg.Endpoint) == "" {
			return apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
	}
	return nil
}

func (l *MarketingLogic) SaveProvider(in contract.MarketingProviderInput) (contract.MarketingProviderCreated, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := normalizeProviderInput(&in); err != nil {
		return contract.MarketingProviderCreated{}, err
	}
	encrypted, err := encryptProviderConfig(string(in.Config))
	if err != nil {
		return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeEncryptionNotConfigured, "configure AI_CREDENTIALS_ENCRYPTION_KEY before storing provider credentials", 503, err)
	}
	now := time.Now().UTC()
	providerID := uuid.New()
	row := map[string]any{
		"id": providerID, "tenant_id": tenantID, "channel": in.Channel, "provider": in.Provider,
		"display_name": in.DisplayName, "config_encrypted": encrypted, "enabled": true, "is_default": false,
		"created_at": now, "updated_at": now,
	}
	if err := l.repo.CreateProvider(l.ctx, tx, row); err != nil {
		return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeDatabase, "could not save provider", 500, err)
	}
	return contract.MarketingProviderCreated{ID: providerID, Channel: in.Channel, Provider: in.Provider, DisplayName: in.DisplayName, Enabled: true}, nil
}

// SetProviderDefault 把指定邮件渠道设为默认；传入 false 时清除该租户的默认渠道，回到环境变量兜底。
func (l *MarketingLogic) SetProviderDefault(providerID uuid.UUID, isDefault bool) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	row, err := l.repo.FindProvider(l.ctx, tx, providerID)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not load provider", 500, err)
	}
	if row == nil {
		return apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	if row.Channel != "email" {
		return apperrors.New(apperrors.CodeInvalidProvider, "only email providers can be default", 400)
	}
	err = scope.DB.Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, scope.TenantID); err != nil {
			return err
		}
		if err := l.repo.ClearDefaultEmailProviders(l.ctx, tx, scope.TenantID); err != nil {
			return err
		}
		if !isDefault {
			return nil
		}
		affected, err := l.repo.MarkProviderDefault(l.ctx, tx, providerID)
		if err != nil {
			return err
		}
		if affected == 0 {
			return apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
		}
		return nil
	})
	if err != nil {
		if _, ok := err.(*apperrors.AppError); ok {
			return err
		}
		return apperrors.Wrap(apperrors.CodeDatabase, "could not update provider", 500, err)
	}
	return nil
}

// ClearProviderDefault 清除当前租户的默认邮件渠道，恢复使用部署环境变量。
func (l *MarketingLogic) ClearProviderDefault() error {
	scope, _ := tenant.FromContext(l.ctx)
	err := scope.DB.Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, scope.TenantID); err != nil {
			return err
		}
		return l.repo.ClearDefaultEmailProviders(l.ctx, tx, scope.TenantID)
	})
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not clear default provider", 500, err)
	}
	return nil
}

// DefaultProvider 返回默认发送配置；未设置默认邮件渠道时由部署环境变量兜底。
func (l *MarketingLogic) DefaultProvider() (contract.MarketingDefaultProvider, error) {
	scope, _ := tenant.FromContext(l.ctx)
	row, err := l.repo.FindDefaultEmailProvider(l.ctx, scope.DB, scope.TenantID)
	if err != nil {
		return contract.MarketingDefaultProvider{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load default provider", 500, err)
	}
	out := contract.MarketingDefaultProvider{
		Host:        strings.TrimSpace(os.Getenv("SMTP_HOST")),
		Port:        strings.TrimSpace(os.Getenv("SMTP_PORT")),
		User:        os.Getenv("SMTP_USER"),
		PasswordSet: os.Getenv("SMTP_PASSWORD") != "",
		From:        strings.TrimSpace(os.Getenv("SMTP_FROM")),
		Active:      row == nil,
	}
	if row != nil {
		out.ProviderID = &row.ID
		out.ProviderName = row.DisplayName
	}
	return out, nil
}

// DeleteProvider 删除一条渠道配置，删除后自动回退到默认渠道或环境变量配置。
func (l *MarketingLogic) DeleteProvider(providerID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	row, err := l.repo.FindProvider(l.ctx, tx, providerID)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not load provider", 500, err)
	}
	if row == nil {
		return apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	affected, err := l.repo.DeleteProvider(l.ctx, tx, providerID)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not delete provider", 500, err)
	}
	if affected == 0 {
		return apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	return nil
}

// ProviderDetail 返回服务商详情，密码等凭据不会回显。
func (l *MarketingLogic) ProviderDetail(providerID uuid.UUID) (contract.MarketingProviderDetail, error) {
	scope, _ := tenant.FromContext(l.ctx)
	row, err := l.repo.FindProvider(l.ctx, scope.DB, providerID)
	if err != nil {
		return contract.MarketingProviderDetail{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load provider", 500, err)
	}
	if row == nil {
		return contract.MarketingProviderDetail{}, apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	out := contract.MarketingProviderDetail{
		ID: row.ID, Channel: row.Channel, Provider: row.Provider, DisplayName: row.DisplayName,
		Enabled: row.Enabled, IsDefault: row.IsDefault, CreatedAt: row.CreatedAt, UpdatedAt: row.UpdatedAt,
	}
	if plain, err := decryptProviderConfig(row.ConfigEncrypted); err == nil {
		if row.Channel == "sms" {
			var cfg MarketingSMSConfig
			if json.Unmarshal([]byte(plain), &cfg) == nil {
				out.AccessKey = cfg.AccessKeyID
				out.SecretSet = strings.TrimSpace(cfg.AccessKeySecret) != ""
				out.SMSFrom = cfg.Sender
				if out.SMSFrom == "" {
					out.SMSFrom = cfg.SignName
				}
				out.TemplateCode = cfg.TemplateCode
				out.Region = cfg.Region
				out.Endpoint = cfg.Endpoint
				out.AppID = cfg.AppID
			}
		} else {
			var cfg MarketingSMTPConfig
			if json.Unmarshal([]byte(plain), &cfg) == nil {
				out.Host, out.Port, out.User, out.From = cfg.Host, cfg.Port, cfg.User, cfg.From
				out.PasswordSet = strings.TrimSpace(cfg.Password) != ""
			}
		}
	}
	return out, nil
}

// UpdateProvider 编辑已有服务商配置；密码留空时沿用已保存的凭据。
func (l *MarketingLogic) UpdateProvider(providerID uuid.UUID, in contract.MarketingProviderInput) (contract.MarketingProviderCreated, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	row, err := l.repo.FindProvider(l.ctx, tx, providerID)
	if err != nil {
		return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load provider", 500, err)
	}
	if row == nil {
		return contract.MarketingProviderCreated{}, apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	in.Channel, in.Provider = row.Channel, row.Provider
	if row.Channel == "sms" {
		if err := mergeSMSCredentials(&in, row); err != nil {
			return contract.MarketingProviderCreated{}, err
		}
	}
	if err := normalizeProviderInput(&in); err != nil {
		return contract.MarketingProviderCreated{}, err
	}
	config := in.Config
	if row.Channel == "email" {
		var cfg MarketingSMTPConfig
		if json.Unmarshal(in.Config, &cfg) != nil {
			return contract.MarketingProviderCreated{}, apperrors.New(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400)
		}
		if strings.TrimSpace(cfg.Password) == "" {
			if plain, err := decryptProviderConfig(row.ConfigEncrypted); err == nil {
				var old MarketingSMTPConfig
				if json.Unmarshal([]byte(plain), &old) == nil {
					cfg.Password = old.Password
				}
			}
		}
		merged, err := json.Marshal(cfg)
		if err != nil {
			return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeInvalidProvider, "provider configuration is invalid", 400, err)
		}
		config = merged
	}
	encrypted, err := encryptProviderConfig(string(config))
	if err != nil {
		return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeEncryptionNotConfigured, "configure AI_CREDENTIALS_ENCRYPTION_KEY before storing provider credentials", 503, err)
	}
	// 编辑只改配置内容，默认标记统一由列表操作完成。
	affected, err := l.repo.UpdateProvider(l.ctx, tx, providerID, map[string]any{
		"display_name": in.DisplayName, "config_encrypted": encrypted, "enabled": true, "is_default": row.IsDefault, "updated_at": time.Now().UTC(),
	})
	if err != nil {
		return contract.MarketingProviderCreated{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update provider", 500, err)
	}
	if affected == 0 {
		return contract.MarketingProviderCreated{}, apperrors.New(apperrors.CodeProviderNotFound, "provider not found", 404)
	}
	return contract.MarketingProviderCreated{ID: providerID, Channel: row.Channel, Provider: row.Provider, DisplayName: in.DisplayName, Enabled: true, IsDefault: row.IsDefault}, nil
}

// ---- merged from crypto.go ----

// 与历史实现相同的 AAD 与 base64 编码，保证已有 provider 配置密文格式不变。
var marketingProviderAAD = []byte(security.AADMarketingProvider)

func marketingEncryptionKey() ([]byte, error) {
	return security.ParseAES256Key(os.Getenv("AI_CREDENTIALS_ENCRYPTION_KEY"))
}

func encryptProviderConfig(plain string) (string, error) {
	key, err := marketingEncryptionKey()
	if err != nil {
		return "", err
	}
	out, err := security.EncryptGCM(key, plain, marketingProviderAAD)
	if err != nil {
		return "", err
	}
	return base64.StdEncoding.EncodeToString(out), nil
}

func decryptProviderConfig(encoded string) (string, error) {
	key, err := marketingEncryptionKey()
	if err != nil {
		return "", err
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return "", err
	}
	return security.DecryptGCM(key, raw, marketingProviderAAD)
}

// ---- merged from util.go ----

var trackedHrefPattern = regexp.MustCompile(`(?i)href\s*=\s*"([^"]+)"`)

func parseTrackableURL(raw string) (*url.URL, bool) {
	target, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
		return nil, false
	}
	return target, true
}

func encodeSubject(s string) string {
	return "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(s)) + "?="
}

// PublicMarketingBaseURL 返回可在邮件中安全出现的公开地址；本地地址不写入邮件，避免被判为垃圾邮件。
func PublicMarketingBaseURL() string {
	raw := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/")
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || host == "localhost" || host == "127.0.0.1" || host == "::1" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return ""
	}
	return raw
}

var htmlTagPattern = regexp.MustCompile(`<[^>]*>`)

func htmlToPlainText(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(htmlTagPattern.ReplaceAllString(s, " "))), " ")
}

// BuildMarketingMessage 构造纯文本 + HTML 双部分邮件，兼容纯文本客户端并降低被判垃圾邮件的概率。
func BuildMarketingMessage(from, to, subject, textBody, htmlBody, unsubscribeURL string) []byte {
	boundary := "omnidesk_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@omnidesk>\r\nMIME-Version: 1.0\r\n",
		from, to, encodeSubject(subject), time.Now().UTC().Format(time.RFC1123Z), strings.ReplaceAll(uuid.NewString(), "-", ""))
	if unsubscribeURL != "" {
		fmt.Fprintf(&b, "List-Unsubscribe: <%s>\r\nList-Unsubscribe-Post: List-Unsubscribe=One-Click\r\n", unsubscribeURL)
	}
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", boundary)
	writePart := func(contentType, body string) {
		fmt.Fprintf(&b, "--%s\r\nContent-Type: %s; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n", boundary, contentType)
		encoded := base64.StdEncoding.EncodeToString([]byte(body))
		for len(encoded) > 76 {
			b.WriteString(encoded[:76])
			b.WriteString("\r\n")
			encoded = encoded[76:]
		}
		b.WriteString(encoded)
		b.WriteString("\r\n")
	}
	text := textBody
	if strings.TrimSpace(text) == "" {
		text = htmlToPlainText(htmlBody)
	}
	writePart("text/plain", text)
	writePart("text/html", htmlBody)
	fmt.Fprintf(&b, "--%s--\r\n", boundary)
	return []byte(b.String())
}

// rewriteTrackedLinks 保留历史链接替换与点击记录写入顺序。
func (l *MarketingLogic) rewriteTrackedLinks(ctx context.Context, tx *gorm.DB, recipient contract.MarketingRecipient, body string) (string, error) {
	baseURL := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
	var rewriteErr error
	rewritten := trackedHrefPattern.ReplaceAllStringFunc(body, func(match string) string {
		if rewriteErr != nil {
			return match
		}
		parts := trackedHrefPattern.FindStringSubmatch(match)
		if len(parts) != 2 {
			return match
		}
		target, ok := parseTrackableURL(parts[1])
		if !ok {
			return match
		}
		token := uuid.New()
		row := map[string]any{
			"id": uuid.New(), "tenant_id": recipient.TenantID,
			"recipient_id": recipient.ID, "click_token": token,
			"target_url": target.String(), "created_at": time.Now().UTC(),
		}
		if err := l.repo.CreateClick(ctx, tx, row); err != nil {
			rewriteErr = err
			return match
		}
		tracked := baseURL + "/api/v1/marketing/click/" + token.String()
		return strings.Replace(match, parts[1], html.EscapeString(tracked), 1)
	})
	return rewritten, rewriteErr
}
