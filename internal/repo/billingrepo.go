// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/billing 定义的 BillingRepo 接口。
package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// BillingRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type BillingRepo struct{}

// NewBillingRepo 构造 billing 模块的 BillingRepo。
func NewBillingRepo() *BillingRepo { return &BillingRepo{} }

func (r *BillingRepo) ListActivePlans(ctx context.Context, tx *gorm.DB) ([]model.BillingPlanModel, error) {
	var plans []model.BillingPlanModel
	err := tx.WithContext(ctx).Where("is_active = true").Order("price_minor ASC").Find(&plans).Error
	return plans, err
}

// LatestSubscription 返回租户当前有效的订阅（按创建时间倒序）。
// 记录不存在时返回 (nil, nil)。
func (r *BillingRepo) LatestSubscription(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.BillingSubscriptionModel, error) {
	var sub model.BillingSubscriptionModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND status IN ('trialing','active','past_due')", tenantID).
		Order("created_at DESC").First(&sub).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

// ActiveSubscription 返回租户当前有效的订阅（不显式排序）。
// 记录不存在时返回 (nil, nil)。
func (r *BillingRepo) ActiveSubscription(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.BillingSubscriptionModel, error) {
	var sub model.BillingSubscriptionModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND status IN ('trialing','active','past_due')", tenantID).
		First(&sub).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sub, nil
}

func (r *BillingRepo) PlanByCode(ctx context.Context, tx *gorm.DB, code string) (*model.BillingPlanModel, error) {
	var plan model.BillingPlanModel
	err := tx.WithContext(ctx).Where("code = ?", code).First(&plan).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *BillingRepo) PlanByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.BillingPlanModel, error) {
	var plan model.BillingPlanModel
	err := tx.WithContext(ctx).First(&plan, "id = ?", id).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &plan, nil
}

func (r *BillingRepo) AggregateUsage(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, start, end time.Time) ([]contract.BillingUsageItem, error) {
	var rows []contract.BillingUsageItem
	err := tx.WithContext(ctx).Model(&model.UsageRecordModel{}).
		Select("metric, SUM(quantity) AS quantity, unit").
		Where("tenant_id = ? AND recorded_at >= ? AND recorded_at < ?", tenantID, start, end).
		Group("metric, unit").Order("metric ASC").Scan(&rows).Error
	return rows, err
}

func (r *BillingRepo) ListInvoices(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, limit int) ([]model.BillingInvoiceModel, error) {
	var rows []model.BillingInvoiceModel
	err := tx.WithContext(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Limit(limit).Find(&rows).Error
	return rows, err
}
