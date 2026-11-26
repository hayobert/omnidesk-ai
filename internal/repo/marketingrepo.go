// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/marketing 定义的 MarketingRepo 接口。
package repo

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MarketingRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type MarketingRepo struct{}

// NewMarketingRepo 构造 marketing 模块的 MarketingRepo。
func NewMarketingRepo() *MarketingRepo { return &MarketingRepo{} }

func (r *MarketingRepo) ListCampaigns(ctx context.Context, tx *gorm.DB) ([]contract.MarketingCampaign, error) {
	var rows []contract.MarketingCampaign
	err := tx.WithContext(ctx).Where("deleted_at IS NULL").Order("created_at DESC").Limit(200).Find(&rows).Error
	return rows, err
}

func (r *MarketingRepo) CampaignCounts(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID) (contract.MarketingCampaignCounts, error) {
	var counts contract.MarketingCampaignCounts
	_ = tx.WithContext(ctx).Model(&contract.MarketingRecipient{}).Where("campaign_id=?", campaignID).Count(&counts.Total).Error
	_ = tx.WithContext(ctx).Model(&contract.MarketingRecipient{}).Where("campaign_id=? AND status='sent'", campaignID).Count(&counts.Sent).Error
	_ = tx.WithContext(ctx).Model(&contract.MarketingRecipient{}).Where("campaign_id=? AND status='failed'", campaignID).Count(&counts.Failed).Error
	_ = tx.WithContext(ctx).Model(&contract.MarketingRecipient{}).Where("campaign_id=? AND opened_at IS NOT NULL", campaignID).Count(&counts.Opened).Error
	_ = tx.WithContext(ctx).Model(&contract.MarketingRecipient{}).Where("campaign_id=? AND clicked_at IS NOT NULL", campaignID).Count(&counts.Clicked).Error
	return counts, nil
}

func (r *MarketingRepo) CreateCampaign(ctx context.Context, tx *gorm.DB, item contract.MarketingCampaign) error {
	return tx.WithContext(ctx).Create(&item).Error
}

func (r *MarketingRepo) SegmentExists(ctx context.Context, tx *gorm.DB, segmentID uuid.UUID) (bool, error) {
	var n int64
	err := tx.WithContext(ctx).Table("customer_segments").Where("id=? AND deleted_at IS NULL", segmentID).Count(&n).Error
	return n > 0, err
}

// FindCampaign 记录不存在时返回 (nil, nil)。
func (r *MarketingRepo) FindCampaign(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID) (*contract.MarketingCampaign, error) {
	var campaign contract.MarketingCampaign
	err := tx.WithContext(ctx).Where("id=?", campaignID).First(&campaign).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &campaign, nil
}

// FindDraftCampaign 记录不存在时返回 (nil, nil)。
func (r *MarketingRepo) FindDraftCampaign(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID) (*contract.MarketingCampaign, error) {
	var campaign contract.MarketingCampaign
	err := tx.WithContext(ctx).Where("id=? AND status='draft'", campaignID).First(&campaign).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &campaign, nil
}

// FindSendableCampaign 记录不存在时返回 (nil, nil)。
func (r *MarketingRepo) FindSendableCampaign(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID) (*contract.MarketingCampaign, error) {
	var campaign contract.MarketingCampaign
	err := tx.WithContext(ctx).Where("id=? AND status IN ('ready','paused','sending')", campaignID).First(&campaign).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &campaign, nil
}

func (r *MarketingRepo) LoadSegmentCriteria(ctx context.Context, tx *gorm.DB, segmentID uuid.UUID) ([]byte, error) {
	var raw string
	err := tx.WithContext(ctx).Table("customer_segments").Select("criteria").Where("id=?", segmentID).Scan(&raw).Error
	return []byte(raw), err
}

func applyAudienceFilter(q *gorm.DB, filter contract.MarketingAudienceFilter, audience bool) *gorm.DB {
	// 动态条件单独收集：手工加入的客户即使不满足条件也应进入受众；手工移除的客户始终排除。
	dynamic := []string{}
	dynamicArgs := []any{}
	if filter.LifecycleStage != "" {
		dynamic = append(dynamic, "customer_row.lifecycle_stage=?")
		dynamicArgs = append(dynamicArgs, filter.LifecycleStage)
	}
	if audience && filter.Channel != "sms" && filter.EmailPresent != nil && !*filter.EmailPresent {
		dynamic = append(dynamic, "(customer_row.email IS NULL OR customer_row.email='')")
	}
	if filter.TagID != "" {
		dynamic = append(dynamic, "EXISTS (SELECT 1 FROM customer_tag_relations tag_link WHERE tag_link.tenant_id=customer_row.tenant_id AND tag_link.customer_id=customer_row.id AND tag_link.tag_id=?)")
		dynamicArgs = append(dynamicArgs, filter.TagID)
	}
	if filter.CreatedWithinDays > 0 {
		dynamic = append(dynamic, "customer_row.created_at>=now()-(?::int*interval '1 day')")
		dynamicArgs = append(dynamicArgs, filter.CreatedWithinDays)
	}
	if filter.InactiveDays > 0 {
		dynamic = append(dynamic, "COALESCE(customer_row.last_contact_at,customer_row.created_at)<now()-(?::int*interval '1 day')")
		dynamicArgs = append(dynamicArgs, filter.InactiveDays)
	}

	if filter.SegmentID != uuid.Nil {
		q = q.Where("NOT EXISTS (SELECT 1 FROM customer_segment_members removed WHERE removed.tenant_id=customer_row.tenant_id AND removed.segment_id=? AND removed.customer_id=customer_row.id AND removed.included=false)", filter.SegmentID)
		added := "EXISTS (SELECT 1 FROM customer_segment_members added WHERE added.tenant_id=customer_row.tenant_id AND added.segment_id=? AND added.customer_id=customer_row.id AND added.included=true)"
		if len(dynamic) > 0 {
			args := append([]any{filter.SegmentID}, dynamicArgs...)
			q = q.Where("("+added+" OR ("+strings.Join(dynamic, " AND ")+"))", args...)
		} else {
			q = q.Where(added, filter.SegmentID)
		}
		return q
	}
	if len(dynamic) > 0 {
		q = q.Where(strings.Join(dynamic, " AND "), dynamicArgs...)
	}
	return q
}

// audienceBaseQuery 按渠道筛选有联系方式的客户；营销许可不再作为受众准入条件。
func audienceBaseQuery(ctx context.Context, tx *gorm.DB, channel string) *gorm.DB {
	q := tx.WithContext(ctx).Table("customers AS customer_row").
		Select("customer_row.id,customer_row.email,customer_row.phone").
		Where("customer_row.deleted_at IS NULL")
	if channel == "sms" {
		return q.Where("customer_row.phone IS NOT NULL AND customer_row.phone <> ''")
	}
	return q.Where("customer_row.email IS NOT NULL AND customer_row.email <> ''")
}

// AudienceCandidates 保留原 audience 查询的 Order/Limit。
func (r *MarketingRepo) AudienceCandidates(ctx context.Context, tx *gorm.DB, filter contract.MarketingAudienceFilter) ([]contract.MarketingAudienceCandidate, error) {
	q := applyAudienceFilter(audienceBaseQuery(ctx, tx, filter.Channel), filter, true)
	var rows []contract.MarketingAudienceCandidate
	err := q.Order("customer_row.created_at DESC").Limit(10000).Scan(&rows).Error
	return rows, err
}

// RecipientCandidates 保留原 prepare 查询（无排序、无 email_present 条件）。
func (r *MarketingRepo) RecipientCandidates(ctx context.Context, tx *gorm.DB, filter contract.MarketingAudienceFilter) ([]contract.MarketingAudienceCandidate, error) {
	q := applyAudienceFilter(audienceBaseQuery(ctx, tx, filter.Channel), filter, false)
	var rows []contract.MarketingAudienceCandidate
	err := q.Limit(10000).Scan(&rows).Error
	return rows, err
}

func (r *MarketingRepo) IsSuppressed(ctx context.Context, tx *gorm.DB, email string) (bool, error) {
	var n int64
	err := tx.WithContext(ctx).Table("marketing_suppressions").Where("lower(email)=lower(?)", email).Count(&n).Error
	return n > 0, err
}

// ListConsents 返回所有有邮箱的客户及其邮件营销许可；未授权客户也会返回，status=none。
func (r *MarketingRepo) ListConsents(ctx context.Context, tx *gorm.DB) ([]contract.MarketingConsentRecord, error) {
	var rows []contract.MarketingConsentRecord
	err := tx.WithContext(ctx).Raw(`
SELECT customer_row.id AS customer_id,
       customer_row.display_name AS customer_name,
       customer_row.email,
       COALESCE(consent_row.channel, 'email') AS channel,
       COALESCE(consent_row.status, 'none') AS status,
       COALESCE(consent_row.source, '') AS source,
       consent_row.captured_at,
       consent_row.withdrawn_at,
       EXISTS (SELECT 1 FROM marketing_suppressions sup
               WHERE sup.tenant_id=customer_row.tenant_id AND lower(sup.email)=lower(customer_row.email)) AS suppressed
FROM customers AS customer_row
LEFT JOIN marketing_consents AS consent_row
       ON consent_row.tenant_id=customer_row.tenant_id
      AND consent_row.customer_id=customer_row.id
      AND consent_row.channel='email'
WHERE customer_row.deleted_at IS NULL AND customer_row.email IS NOT NULL AND customer_row.email <> ''
ORDER BY customer_row.created_at DESC
LIMIT 1000`).Scan(&rows).Error
	return rows, err
}

func (r *MarketingRepo) CreateRecipient(ctx context.Context, tx *gorm.DB, rec contract.MarketingRecipient) error {
	return tx.WithContext(ctx).Create(&rec).Error
}

func (r *MarketingRepo) UpdateCampaign(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID, updates map[string]any) (int64, error) {
	res := tx.WithContext(ctx).Model(&contract.MarketingCampaign{}).Where("id=?", campaignID).Updates(updates)
	return res.RowsAffected, res.Error
}

func (r *MarketingRepo) ScheduleCampaign(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID, updates map[string]any) (int64, error) {
	res := tx.WithContext(ctx).Model(&contract.MarketingCampaign{}).Where("id=? AND status IN ('draft','ready','scheduled')", campaignID).Updates(updates)
	return res.RowsAffected, res.Error
}

func (r *MarketingRepo) PauseCampaign(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID, updates map[string]any) (int64, error) {
	res := tx.WithContext(ctx).Model(&contract.MarketingCampaign{}).Where("id=? AND status IN ('ready','scheduled','sending')", campaignID).Updates(updates)
	return res.RowsAffected, res.Error
}

func (r *MarketingRepo) ResumeCampaign(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID, updates map[string]any) (int64, error) {
	res := tx.WithContext(ctx).Model(&contract.MarketingCampaign{}).Where("id=? AND status='paused'", campaignID).Updates(updates)
	return res.RowsAffected, res.Error
}

func (r *MarketingRepo) QueuedRecipients(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID, limit int) ([]contract.MarketingRecipient, error) {
	var rows []contract.MarketingRecipient
	err := tx.WithContext(ctx).Where("campaign_id=? AND status='queued'", campaignID).Order("queued_at").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *MarketingRepo) UpdateRecipient(ctx context.Context, tx *gorm.DB, recipientID uuid.UUID, updates map[string]any) error {
	return tx.WithContext(ctx).Model(&contract.MarketingRecipient{}).Where("id=?", recipientID).Updates(updates).Error
}

func (r *MarketingRepo) CountQueuedRecipients(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID) (int64, error) {
	var remain int64
	err := tx.WithContext(ctx).Model(&contract.MarketingRecipient{}).Where("campaign_id=? AND status='queued'", campaignID).Count(&remain).Error
	return remain, err
}

func (r *MarketingRepo) CreateClick(ctx context.Context, tx *gorm.DB, row map[string]any) error {
	return tx.WithContext(ctx).Table("marketing_clicks").Create(row).Error
}

func (r *MarketingRepo) TrackClick(ctx context.Context, db *gorm.DB, token uuid.UUID) (*string, error) {
	var target *string
	err := db.WithContext(ctx).Raw("SELECT marketing_track_click(?)", token).Scan(&target).Error
	return target, err
}

func (r *MarketingRepo) TrackOpen(ctx context.Context, db *gorm.DB, token uuid.UUID) error {
	return db.WithContext(ctx).Exec("SELECT marketing_track_open(?)", token).Error
}

func (r *MarketingRepo) Unsubscribe(ctx context.Context, db *gorm.DB, token uuid.UUID) (bool, error) {
	var unsubscribed bool
	err := db.WithContext(ctx).Raw("SELECT marketing_unsubscribe(?)", token).Scan(&unsubscribed).Error
	return unsubscribed, err
}

func (r *MarketingRepo) CampaignStats(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID) (contract.MarketingCampaignStats, error) {
	var stats contract.MarketingCampaignStats
	err := tx.WithContext(ctx).Model(&contract.MarketingRecipient{}).
		Select("COUNT(*) FILTER(WHERE status='queued') AS queued,COUNT(*) FILTER(WHERE status='sent') AS sent,COUNT(*) FILTER(WHERE status='failed') AS failed,COUNT(*) FILTER(WHERE opened_at IS NOT NULL) AS opened,COUNT(*) FILTER(WHERE clicked_at IS NOT NULL) AS clicked,COUNT(*) FILTER(WHERE status='suppressed') AS suppressed").
		Where("campaign_id=?", campaignID).Scan(&stats).Error
	return stats, err
}

// CampaignRecipients 返回活动详情中的收件人发送记录，最多 limit 条。
func (r *MarketingRepo) CampaignRecipients(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID, limit int) ([]contract.MarketingRecipientDetail, error) {
	var rows []contract.MarketingRecipientDetail
	err := tx.WithContext(ctx).Table("marketing_recipients").
		Select("id,email,phone,status,attempt_count,error_message,queued_at,sent_at,opened_at,clicked_at").
		Where("campaign_id=?", campaignID).
		Order("queued_at DESC NULLS LAST").Limit(limit).Scan(&rows).Error
	return rows, err
}

func (r *MarketingRepo) ListTemplates(ctx context.Context, tx *gorm.DB) ([]map[string]any, error) {
	var rows []map[string]any
	err := tx.WithContext(ctx).Table("marketing_templates").Where("deleted_at IS NULL").Order("updated_at DESC").Limit(200).Find(&rows).Error
	return rows, err
}

func (r *MarketingRepo) CreateTemplate(ctx context.Context, tx *gorm.DB, row map[string]any) error {
	return tx.WithContext(ctx).Table("marketing_templates").Create(row).Error
}

func (r *MarketingRepo) UpdateTemplate(ctx context.Context, tx *gorm.DB, templateID uuid.UUID, updates map[string]any) (int64, error) {
	res := tx.WithContext(ctx).Table("marketing_templates").Where("id=? AND deleted_at IS NULL", templateID).Updates(updates)
	return res.RowsAffected, res.Error
}

func (r *MarketingRepo) DeleteTemplate(ctx context.Context, tx *gorm.DB, templateID uuid.UUID, deletedAt time.Time) (int64, error) {
	res := tx.WithContext(ctx).Table("marketing_templates").Where("id=? AND deleted_at IS NULL", templateID).Update("deleted_at", deletedAt)
	return res.RowsAffected, res.Error
}

func (r *MarketingRepo) SaveConsent(ctx context.Context, tx *gorm.DB, values map[string]any) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO marketing_consents(id,tenant_id,customer_id,channel,status,source,captured_at,withdrawn_at)
VALUES(@id,@tenant_id,@customer_id,@channel,@status,@source,@captured_at,@withdrawn_at)
ON CONFLICT(tenant_id,customer_id,channel) DO UPDATE SET status=EXCLUDED.status,source=EXCLUDED.source,captured_at=EXCLUDED.captured_at,withdrawn_at=EXCLUDED.withdrawn_at`, values).Error
}

func (r *MarketingRepo) CustomerEmail(ctx context.Context, tx *gorm.DB, customerID uuid.UUID) (string, error) {
	var email string
	err := tx.WithContext(ctx).Table("customers").Select("COALESCE(email, '')").Where("id=?", customerID).Scan(&email).Error
	return email, err
}

func (r *MarketingRepo) InsertSuppression(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, email string) error {
	return tx.WithContext(ctx).Exec("INSERT INTO marketing_suppressions(tenant_id,email,reason) VALUES(?,lower(?),'consent_withdrawn') ON CONFLICT(tenant_id,email) DO NOTHING", tenantID, email).Error
}

func (r *MarketingRepo) ListProviders(ctx context.Context, tx *gorm.DB) ([]map[string]any, error) {
	var rows []map[string]any
	err := tx.WithContext(ctx).Table("marketing_providers").Select("id,channel,provider,display_name,enabled,is_default,created_at,updated_at").Order("updated_at DESC").Find(&rows).Error
	return rows, err
}

// FindDefaultEmailProvider 返回租户默认邮件服务商；未设置默认时返回 (nil, nil)，由环境变量兜底。
func (r *MarketingRepo) FindDefaultEmailProvider(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*contract.MarketingProviderConfigRecord, error) {
	var row contract.MarketingProviderConfigRecord
	err := tx.WithContext(ctx).Table("marketing_providers").
		Select("id,display_name,config_encrypted").
		Where("tenant_id=? AND channel='email' AND is_default=true", tenantID).
		First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// FindEnabledEmailProvider 保留旧查询名，语义等价为默认邮件服务商。
func (r *MarketingRepo) FindEnabledEmailProvider(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*contract.MarketingProviderConfigRecord, error) {
	return r.FindDefaultEmailProvider(ctx, tx, tenantID)
}

func (r *MarketingRepo) CreateProvider(ctx context.Context, tx *gorm.DB, row map[string]any) error {
	return tx.WithContext(ctx).Table("marketing_providers").Create(row).Error
}

func (r *MarketingRepo) SetProviderEnabled(ctx context.Context, tx *gorm.DB, providerID uuid.UUID, updates map[string]any) (int64, error) {
	res := tx.WithContext(ctx).Table("marketing_providers").Where("id=?", providerID).Updates(updates)
	return res.RowsAffected, res.Error
}

// ClearDefaultEmailProviders 清除当前租户所有邮件渠道的默认标记。
func (r *MarketingRepo) ClearDefaultEmailProviders(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	return tx.WithContext(ctx).Table("marketing_providers").
		Where("tenant_id=? AND channel='email' AND is_default=true", tenantID).
		Update("is_default", false).Error
}

// MarkProviderDefault 将指定渠道标记为默认；配合 ClearDefaultEmailProviders 在同一事务内调用。
func (r *MarketingRepo) MarkProviderDefault(ctx context.Context, tx *gorm.DB, providerID uuid.UUID) (int64, error) {
	res := tx.WithContext(ctx).Table("marketing_providers").Where("id=?", providerID).Update("is_default", true)
	return res.RowsAffected, res.Error
}

// FindProvider 返回单条服务商配置；租户由 tx 的 RLS 作用域保证，未找到返回 (nil, nil)。
func (r *MarketingRepo) FindProvider(ctx context.Context, tx *gorm.DB, providerID uuid.UUID) (*contract.MarketingProviderRecord, error) {
	var row contract.MarketingProviderRecord
	err := tx.WithContext(ctx).Table("marketing_providers").
		Select("id,channel,provider,display_name,enabled,is_default,config_encrypted,created_at,updated_at").
		Where("id=?", providerID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateProvider 更新服务商的名称、加密配置与启用状态。
func (r *MarketingRepo) UpdateProvider(ctx context.Context, tx *gorm.DB, providerID uuid.UUID, updates map[string]any) (int64, error) {
	res := tx.WithContext(ctx).Table("marketing_providers").Where("id=?", providerID).Updates(updates)
	return res.RowsAffected, res.Error
}

// DeleteProvider 删除当前租户下的一条服务商配置。
func (r *MarketingRepo) DeleteProvider(ctx context.Context, tx *gorm.DB, providerID uuid.UUID) (int64, error) {
	res := tx.WithContext(ctx).Exec("DELETE FROM marketing_providers WHERE id=?", providerID)
	return res.RowsAffected, res.Error
}

// DisableOtherProviders 保证同一租户只有一个邮件渠道处于启用状态。
func (r *MarketingRepo) DisableOtherProviders(ctx context.Context, tx *gorm.DB, tenantID, providerID uuid.UUID) error {
	return tx.WithContext(ctx).Table("marketing_providers").
		Where("tenant_id=? AND id<>? AND channel='email' AND enabled=true", tenantID, providerID).
		Update("enabled", false).Error
}

// ---- worker 所需的查询；worker 使用根库并自行开启事务设置租户上下文 ----

func (r *MarketingRepo) WithTenant(ctx context.Context, db *gorm.DB, tenantID uuid.UUID, fn func(tx *gorm.DB) error) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, tenantID); err != nil {
			return err
		}
		return fn(tx)
	})
}

func (r *MarketingRepo) ClaimDueCampaigns(ctx context.Context, db *gorm.DB) ([]contract.MarketingDueCampaign, error) {
	var due []contract.MarketingDueCampaign
	err := db.WithContext(ctx).Raw("SELECT * FROM marketing_claim_due_campaigns(?)", 10).Scan(&due).Error
	return due, err
}

func (r *MarketingRepo) FindSendingCampaignLocked(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID) (*contract.MarketingCampaign, error) {
	var campaign contract.MarketingCampaign
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("id=? AND status='sending'", campaignID).First(&campaign).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &campaign, nil
}

func (r *MarketingRepo) QueuedRecipientsLocked(ctx context.Context, tx *gorm.DB, campaignID uuid.UUID, limit int) ([]contract.MarketingRecipient, error) {
	var rows []contract.MarketingRecipient
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE", Options: "SKIP LOCKED"}).
		Where("campaign_id=? AND status='queued' AND (next_attempt_at IS NULL OR next_attempt_at<=now()) AND (locked_at IS NULL OR locked_at<now()-interval '10 minutes')", campaignID).
		Order("queued_at").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *MarketingRepo) LockRecipient(ctx context.Context, tx *gorm.DB, recipientID uuid.UUID, now time.Time) error {
	return tx.WithContext(ctx).Model(&contract.MarketingRecipient{}).Where("id=?", recipientID).Update("locked_at", now).Error
}

func (r *MarketingRepo) ReleaseCampaign(ctx context.Context, db *gorm.DB, tenantID, campaignID uuid.UUID) {
	_ = r.WithTenant(ctx, db, tenantID, func(tx *gorm.DB) error {
		_, err := r.UpdateCampaign(ctx, tx, campaignID, map[string]any{"worker_locked_at": nil})
		return err
	})
}
