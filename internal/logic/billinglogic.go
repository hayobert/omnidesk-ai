// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"net/http"
	"time"

	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
)

const defaultPlanCode = "free"

// BillingLogic 实现 billing 模块的业务逻辑。
type BillingLogic struct {
	ctx  context.Context
	repo *repo.BillingRepo
}

// NewBillingLogic 构造每请求一份的 BillingLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewBillingLogic(ctx context.Context) *BillingLogic {
	return &BillingLogic{ctx: ctx, repo: repo.NewBillingRepo()}
}

func (l *BillingLogic) ListPlans() ([]model.BillingPlanModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	plans, err := l.repo.ListActivePlans(l.ctx, tx)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list billing plans", http.StatusInternalServerError, err)
	}
	return plans, nil
}

func (l *BillingLogic) Subscription() (contract.BillingSubscription, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	sub, err := l.repo.LatestSubscription(l.ctx, tx, tenantID)
	if err != nil {
		return contract.BillingSubscription{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load subscription", http.StatusInternalServerError, err)
	}
	if sub == nil {
		plan, planErr := l.repo.PlanByCode(l.ctx, tx, defaultPlanCode)
		if planErr != nil || plan == nil {
			return contract.BillingSubscription{}, apperrors.Wrap(apperrors.CodeBillingPlanMissing, "", http.StatusInternalServerError, planErr)
		}
		return contract.BillingSubscription{Plan: model.ToAPIBillingPlan(*plan), Status: "free"}, nil
	}
	plan, err := l.repo.PlanByID(l.ctx, tx, sub.PlanID)
	if err != nil || plan == nil {
		return contract.BillingSubscription{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load subscription plan", http.StatusInternalServerError, err)
	}
	apiSub := model.ToAPIBillingSubscription(*sub)
	return contract.BillingSubscription{BillingSubscription: &apiSub, Plan: model.ToAPIBillingPlan(*plan), Status: sub.Status}, nil
}

func (l *BillingLogic) Usage() (contract.BillingUsage, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	now := time.Now().UTC()
	start := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC)
	end := start.AddDate(0, 1, 0)

	items, err := l.repo.AggregateUsage(l.ctx, tx, tenantID, start, end)
	if err != nil {
		return contract.BillingUsage{}, apperrors.Wrap(apperrors.CodeDatabase, "could not aggregate usage", http.StatusInternalServerError, err)
	}

	// 额度取自当前订阅绑定的套餐；无有效订阅时回退到免费套餐。
	// 与历史行为一致：查询失败时忽略错误，limits 保持空值。
	var limits []byte
	sub, _ := l.repo.ActiveSubscription(l.ctx, tx, tenantID)
	if sub != nil {
		if plan, planErr := l.repo.PlanByID(l.ctx, tx, sub.PlanID); planErr == nil && plan != nil {
			limits = plan.Limits
		}
	} else {
		if plan, planErr := l.repo.PlanByCode(l.ctx, tx, defaultPlanCode); planErr == nil && plan != nil {
			limits = plan.Limits
		}
	}

	return contract.BillingUsage{PeriodStart: start, PeriodEnd: end, Items: items, Limits: limits}, nil
}

func (l *BillingLogic) ListInvoices() ([]model.BillingInvoiceModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.ListInvoices(l.ctx, tx, tenantID, 100)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list invoices", http.StatusInternalServerError, err)
	}
	return rows, nil
}
