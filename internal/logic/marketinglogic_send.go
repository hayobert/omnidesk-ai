// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"html"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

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
