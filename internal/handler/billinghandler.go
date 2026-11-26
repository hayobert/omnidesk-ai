// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// BillingHandler 是 billing 模块的 HTTP 层，负责请求解析与响应封装。
type BillingHandler struct{}

// NewBillingHandler 构造 billing 模块的 BillingHandler。
func NewBillingHandler() *BillingHandler { return &BillingHandler{} }

func (h *BillingHandler) ListPlans(c *gin.Context) {
	l := logic.NewBillingLogic(c.Request.Context())

	plans, err := l.ListPlans()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, plans)
}

func (h *BillingHandler) Subscription(c *gin.Context) {
	l := logic.NewBillingLogic(c.Request.Context())

	view, err := l.Subscription()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.SubscriptionResponse{
		Subscription: view.BillingSubscription,
		Plan:         view.Plan,
		Status:       view.Status,
	})
}

func (h *BillingHandler) Usage(c *gin.Context) {
	l := logic.NewBillingLogic(c.Request.Context())

	usage, err := l.Usage()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newUsageResponse(usage))
}

func (h *BillingHandler) ListInvoices(c *gin.Context) {
	l := logic.NewBillingLogic(c.Request.Context())

	rows, err := l.ListInvoices()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func newUsageResponse(u contract.BillingUsage) contract.UsageResponse {
	var items []contract.UsageItemResponse
	if u.Items != nil {
		items = make([]contract.UsageItemResponse, 0, len(u.Items))
		for _, it := range u.Items {
			items = append(items, contract.UsageItemResponse{Metric: it.Metric, Quantity: it.Quantity, Unit: it.Unit})
		}
	}
	return contract.UsageResponse{
		PeriodStart: u.PeriodStart.Format("2006-01-02"),
		PeriodEnd:   u.PeriodEnd.Format("2006-01-02"),
		Items:       items,
		Limits:      u.Limits,
	}
}
