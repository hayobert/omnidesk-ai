// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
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
