// Package marketing 实现营销活动调度 worker。
package marketing

import (
	"context"
	"fmt"
	"html"
	"net"
	"net/mail"
	"net/smtp"
	"os"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// 下面三个类型别名让 worker 可以直接复用 dto 层的结构，同时保留接口在调用方定义。
type (
	dueCampaign = contract.MarketingDueCampaign
	campaign    = contract.MarketingCampaign
	recipient   = contract.MarketingRecipient
)

// Worker 调度并执行营销活动。
type Worker struct {
	db       *gorm.DB
	repo     *repo.MarketingRepo
	log      *zap.Logger
	interval time.Duration
}

// NewWorker 构造营销 worker。
func NewWorker(repo *repo.MarketingRepo, db *gorm.DB, log *zap.Logger) *Worker {
	return &Worker{db: db, repo: repo, log: log, interval: 5 * time.Second}
}

func (w *Worker) Run(ctx context.Context) {
	w.log.Info("marketing scheduler worker started")
	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()
	for {
		if err := w.process(ctx); err != nil && ctx.Err() == nil {
			w.log.Error("marketing worker cycle failed", zap.Error(err))
		}
		select {
		case <-ctx.Done():
			w.log.Info("marketing worker stopped")
			return
		case <-ticker.C:
		}
	}
}

func (w *Worker) process(ctx context.Context) error {
	due, err := w.repo.ClaimDueCampaigns(ctx, w.db)
	if err != nil {
		return err
	}
	for _, item := range due {
		if err := w.sendCampaign(ctx, item); err != nil {
			w.log.Error("scheduled campaign delivery failed", zap.String("campaign_id", item.CampaignID.String()), zap.Error(err))
		}
	}
	return nil
}

func (w *Worker) sendCampaign(ctx context.Context, item dueCampaign) error {
	return w.repo.WithTenant(ctx, w.db, item.TenantID, func(tx *gorm.DB) error {
		campaign, err := w.repo.FindSendingCampaignLocked(ctx, tx, item.CampaignID)
		if err != nil {
			return err
		}
		if campaign == nil {
			return gorm.ErrRecordNotFound
		}
		if strings.EqualFold(strings.TrimSpace(campaign.Channel), "sms") {
			return w.sendSMSCampaign(ctx, tx, *campaign)
		}
		if strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")) == "" {
			return fmt.Errorf("PUBLIC_BASE_URL is required")
		}
		baseURL := logic.PublicMarketingBaseURL()
		cfg, err := logic.ResolveSMTPConfigForProvider(ctx, tx, item.TenantID, campaign.ProviderID)
		if err != nil {
			return err
		}
		host, port, from := cfg.Host, cfg.Port, cfg.From
		if host == "" || port == "" || from == "" {
			return fmt.Errorf("SMTP_HOST, SMTP_PORT, SMTP_FROM and PUBLIC_BASE_URL are required")
		}
		fromAddress, err := mail.ParseAddress(from)
		if err != nil {
			return fmt.Errorf("invalid SMTP_FROM")
		}
		authMethod := smtp.Auth(nil)
		if cfg.User != "" {
			authMethod = smtp.PlainAuth("", cfg.User, cfg.Password, host)
		}
		recipients, err := w.repo.QueuedRecipientsLocked(ctx, tx, campaign.ID, 50)
		if err != nil {
			return err
		}
		for _, r := range recipients {
			now := time.Now().UTC()
			if err := w.repo.LockRecipient(ctx, tx, r.ID, now); err != nil {
				return err
			}
			body := campaign.BodyHTML
			if body == "" {
				body = "<pre>" + html.EscapeString(campaign.BodyText) + "</pre>"
			}
			unsubscribe := ""
			if baseURL != "" {
				unsubscribe = fmt.Sprintf("%s/api/v1/marketing/unsubscribe/%s", baseURL, r.RecipientToken)
				openURL := fmt.Sprintf("%s/api/v1/marketing/open/%s", baseURL, r.RecipientToken)
				body += fmt.Sprintf(`<p>不再接收邮件？<a href="%s">取消订阅</a></p><img src="%s" width="1" height="1" alt="" />`, unsubscribe, openURL)
			}
			to, parseErr := mail.ParseAddress(r.Email)
			if parseErr != nil || to.Address != r.Email {
				_ = w.repo.UpdateRecipient(ctx, tx, r.ID, map[string]any{"status": "failed", "error_message": "invalid recipient email", "locked_at": nil})
				continue
			}
			textBody := campaign.BodyText
			if unsubscribe != "" {
				textBody += fmt.Sprintf("\n\n如不希望继续收到邮件，请访问：%s", unsubscribe)
			}
			msg := logic.BuildMarketingMessage(from, r.Email, campaign.Subject, textBody, body, unsubscribe)
			sendErr := smtp.SendMail(net.JoinHostPort(host, port), authMethod, fromAddress.Address, []string{r.Email}, msg)
			if sendErr != nil {
				attempts := r.AttemptCount + 1
				if attempts >= 5 {
					_ = w.repo.UpdateRecipient(ctx, tx, r.ID, map[string]any{"status": "failed", "attempt_count": attempts, "error_message": sendErr.Error(), "locked_at": nil})
				} else {
					delay := time.Duration(1<<attempts) * time.Minute
					_ = w.repo.UpdateRecipient(ctx, tx, r.ID, map[string]any{"attempt_count": attempts, "next_attempt_at": now.Add(delay), "error_message": sendErr.Error(), "locked_at": nil})
				}
			} else {
				_ = w.repo.UpdateRecipient(ctx, tx, r.ID, map[string]any{"status": "sent", "sent_at": now, "locked_at": nil, "error_message": nil})
			}
		}
		var remain int64
		if remain, err = w.repo.CountQueuedRecipients(ctx, tx, campaign.ID); err != nil {
			return err
		}
		updates := map[string]any{"worker_locked_at": nil}
		if remain == 0 {
			updates["status"] = "completed"
			updates["completed_at"] = time.Now().UTC()
		}
		_, err = w.repo.UpdateCampaign(ctx, tx, campaign.ID, updates)
		return err
	})
}

func (w *Worker) sendSMSCampaign(ctx context.Context, tx *gorm.DB, campaign campaign) error {
	cfg, provider, err := logic.ResolveSMSConfigForProvider(ctx, tx, campaign.ProviderID)
	if err != nil {
		return err
	}
	recipients, err := w.repo.QueuedRecipientsLocked(ctx, tx, campaign.ID, 50)
	if err != nil {
		return err
	}
	for _, r := range recipients {
		now := time.Now().UTC()
		if err := w.repo.LockRecipient(ctx, tx, r.ID, now); err != nil {
			return err
		}
		messageID, sendErr := logic.SendMarketingSMS(ctx, cfg, provider, r.Phone, campaign.BodyText)
		if sendErr != nil {
			attempts := r.AttemptCount + 1
			if attempts >= 5 {
				_ = w.repo.UpdateRecipient(ctx, tx, r.ID, map[string]any{"status": "failed", "attempt_count": attempts, "error_message": sendErr.Error(), "locked_at": nil})
			} else {
				delay := time.Duration(1<<attempts) * time.Minute
				_ = w.repo.UpdateRecipient(ctx, tx, r.ID, map[string]any{"attempt_count": attempts, "next_attempt_at": now.Add(delay), "error_message": sendErr.Error(), "locked_at": nil})
			}
			continue
		}
		_ = w.repo.UpdateRecipient(ctx, tx, r.ID, map[string]any{
			"status": "sent", "sent_at": now, "provider_message_id": messageID, "locked_at": nil, "error_message": nil,
		})
	}
	var remain int64
	if remain, err = w.repo.CountQueuedRecipients(ctx, tx, campaign.ID); err != nil {
		return err
	}
	updates := map[string]any{"worker_locked_at": nil}
	if remain == 0 {
		updates["status"] = "completed"
		updates["completed_at"] = time.Now().UTC()
	}
	_, err = w.repo.UpdateCampaign(ctx, tx, campaign.ID, updates)
	return err
}
