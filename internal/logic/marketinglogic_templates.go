// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"html"
	"slices"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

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
