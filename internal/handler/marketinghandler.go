// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// MarketingHandler 是 marketing 模块的 HTTP 层，负责请求解析与响应封装。
type MarketingHandler struct{}

// NewMarketingHandler 构造 marketing 模块的 MarketingHandler。
func NewMarketingHandler() *MarketingHandler { return &MarketingHandler{} }

// currentUserID 解析当前用户 ID，失败时直接写入统一错误响应。
func (h *MarketingHandler) currentUserID(c *gin.Context) (*uuid.UUID, bool) {
	var uid *uuid.UUID
	if parsed, ok := commonhttp.OptionalContextUUID(c, tenant.ContextUserIDKey); ok {
		uid = &parsed
	}
	return uid, true
}

func (h *MarketingHandler) List(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	rows, err := l.List()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.CampaignListItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, newCampaignListItem(row))
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *MarketingHandler) Create(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	var in contract.CampaignInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "name and subject are required", http.StatusBadRequest))
		return
	}
	item, err := l.Create(uid, contract.MarketingCampaignInput{
		Channel: in.Channel, Name: in.Name, Subject: in.Subject, BodyHTML: in.BodyHTML, BodyText: in.BodyText, SegmentID: in.SegmentID, ProviderID: in.ProviderID,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newCampaignResponse(item))
}

func (h *MarketingHandler) Audience(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "campaignID", apperrors.CodeInvalidId, "campaign id is invalid")
	if !ok {
		return
	}
	view, err := l.Audience(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"count": view.Count, "items": newAudienceItems(view)})
}

func (h *MarketingHandler) Prepare(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "campaignID", apperrors.CodeInvalidId, "campaign id is invalid")
	if !ok {
		return
	}
	result, err := l.Prepare(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"campaign_id": result.CampaignID, "queued": result.Queued, "suppressed": result.Suppressed})
}

func (h *MarketingHandler) Send(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	result, err := l.Send(c.Param("campaignID"))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"sent": result.Sent, "failed": result.Failed, "remaining": result.Remaining, "status": result.Status})
}

func (h *MarketingHandler) Click(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	token, err := uuid.Parse(c.Param("token"))
	if err != nil {
		c.String(http.StatusNotFound, "Link not found")
		return
	}
	target, err := l.Click(token)
	if err != nil {
		c.String(http.StatusNotFound, "Link not found")
		return
	}
	c.Redirect(http.StatusFound, target)
}

func (h *MarketingHandler) Open(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	token, err := uuid.Parse(c.Param("token"))
	if err == nil {
		l.Open(token)
	}
	c.Data(http.StatusOK, "image/gif", []byte{71, 73, 70, 56, 57, 97, 1, 0, 1, 0, 128, 0, 0, 0, 0, 0, 255, 255, 255, 33, 249, 4, 1, 0, 0, 0, 0, 44, 0, 0, 0, 0, 1, 0, 1, 0, 0, 2, 2, 68, 1, 0, 59})
}

func (h *MarketingHandler) Unsubscribe(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	token, err := uuid.Parse(c.Param("token"))
	if err != nil {
		c.String(http.StatusBadRequest, "Invalid unsubscribe link")
		return
	}
	if err := l.Unsubscribe(token); err != nil {
		c.String(http.StatusNotFound, "Subscription not found")
		return
	}
	c.String(http.StatusOK, "You have been unsubscribed.")
}

func (h *MarketingHandler) Stats(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "campaignID", apperrors.CodeInvalidId, "campaign id is invalid")
	if !ok {
		return
	}
	stats, err := l.Stats(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newStatsResponse(stats))
}

func (h *MarketingHandler) Recipients(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "campaignID", apperrors.CodeInvalidId, "campaign id is invalid")
	if !ok {
		return
	}
	rows, err := l.Recipients(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.RecipientItem, 0, len(rows))
	for _, row := range rows {
		errMsg := ""
		if row.ErrorMessage != nil {
			errMsg = *row.ErrorMessage
		}
		out = append(out, contract.RecipientItem{
			ID: row.ID, Email: row.Email, Phone: row.Phone, Status: row.Status, AttemptCount: row.AttemptCount,
			ErrorMessage: errMsg, QueuedAt: row.QueuedAt, SentAt: row.SentAt, OpenedAt: row.OpenedAt, ClickedAt: row.ClickedAt,
		})
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *MarketingHandler) ListTemplates(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	rows, err := l.ListTemplates()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *MarketingHandler) CreateTemplate(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	var in contract.TemplateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "template name is required", http.StatusBadRequest))
		return
	}
	row, err := l.CreateTemplate(uid, contract.MarketingTemplateInput{
		Channel: in.Channel, Name: in.Name, Category: in.Category, Subject: in.Subject, BodyHTML: in.BodyHTML, BodyText: in.BodyText, ProviderID: in.ProviderID,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, row)
}

func (h *MarketingHandler) UpdateTemplate(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "templateID", apperrors.CodeInvalidId, "template id is invalid")
	if !ok {
		return
	}
	var in contract.TemplateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "invalid template payload", http.StatusBadRequest))
		return
	}
	if err := l.UpdateTemplate(id, contract.MarketingTemplateInput{
		Channel: in.Channel, Name: in.Name, Category: in.Category, Subject: in.Subject, BodyHTML: in.BodyHTML, BodyText: in.BodyText, ProviderID: in.ProviderID,
	}); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"updated": true})
}

func (h *MarketingHandler) DeleteTemplate(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "templateID", apperrors.CodeInvalidId, "template id is invalid")
	if !ok {
		return
	}
	if err := l.DeleteTemplate(id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"deleted": true})
}

func (h *MarketingHandler) ListConsents(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	rows, err := l.ListConsents()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.ConsentItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, newConsentItem(row))
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *MarketingHandler) SetConsent(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	var in contract.ConsentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "customer, channel and status are required", http.StatusBadRequest))
		return
	}
	if err := l.SetConsent(contract.MarketingConsentInput{
		CustomerID: in.CustomerID, Channel: in.Channel, Status: in.Status, Source: in.Source,
	}); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"saved": true})
}

func (h *MarketingHandler) Schedule(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "campaignID", apperrors.CodeInvalidId, "campaign id is invalid")
	if !ok {
		return
	}
	var in contract.ScheduleInput
	if err := c.ShouldBindJSON(&in); err != nil || !in.ScheduledAt.After(time.Now()) {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidSchedule, "scheduled_at must be a future timestamp", http.StatusBadRequest))
		return
	}
	result, err := l.Schedule(id, in.ScheduledAt)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"scheduled": result.Scheduled, "scheduled_at": result.ScheduledAt})
}

func (h *MarketingHandler) Pause(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "campaignID", apperrors.CodeInvalidId, "campaign id is invalid")
	if !ok {
		return
	}
	if err := l.Pause(id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"paused": true})
}

func (h *MarketingHandler) Resume(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "campaignID", apperrors.CodeInvalidId, "campaign id is invalid")
	if !ok {
		return
	}
	if err := l.Resume(id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"resumed": true})
}

func (h *MarketingHandler) ListProviders(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	rows, err := l.ListProviders()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *MarketingHandler) SaveProvider(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	var in contract.ProviderInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "provider fields are required", http.StatusBadRequest))
		return
	}
	result, err := l.SaveProvider(contract.MarketingProviderInput{
		Channel: in.Channel, Provider: in.Provider, DisplayName: in.DisplayName, Config: in.Config, Enabled: in.Enabled,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, gin.H{
		"id": result.ID, "channel": result.Channel, "provider": result.Provider,
		"display_name": result.DisplayName, "enabled": result.Enabled, "is_default": result.IsDefault, "credentials_saved": true,
	})
}

func (h *MarketingHandler) DefaultProvider(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	detail, err := l.DefaultProvider()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, detail)
}

func (h *MarketingHandler) DeleteProvider(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "providerID", apperrors.CodeInvalidId, "provider id is invalid")
	if !ok {
		return
	}
	if err := l.DeleteProvider(id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"deleted": true})
}

func (h *MarketingHandler) ProviderDetail(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "providerID", apperrors.CodeInvalidId, "provider id is invalid")
	if !ok {
		return
	}
	detail, err := l.ProviderDetail(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, detail)
}

func (h *MarketingHandler) UpdateProvider(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "providerID", apperrors.CodeInvalidId, "provider id is invalid")
	if !ok {
		return
	}
	var in contract.ProviderUpdateInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "provider fields are required", http.StatusBadRequest))
		return
	}
	result, err := l.UpdateProvider(id, contract.MarketingProviderInput{
		DisplayName: in.DisplayName, Config: in.Config, Enabled: in.Enabled,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{
		"id": result.ID, "channel": result.Channel, "provider": result.Provider,
		"display_name": result.DisplayName, "enabled": result.Enabled, "updated": true,
	})
}

func (h *MarketingHandler) SetProviderDefault(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "providerID", apperrors.CodeInvalidId, "provider id is invalid")
	if !ok {
		return
	}
	var in struct {
		Default bool `json:"default"`
	}
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "default is required", http.StatusBadRequest))
		return
	}
	if err := l.SetProviderDefault(id, in.Default); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"updated": true})
}

func (h *MarketingHandler) ClearProviderDefault(c *gin.Context) {
	l := logic.NewMarketingLogic(c.Request.Context())

	if err := l.ClearProviderDefault(); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"updated": true})
}

func newCampaignResponse(c contract.MarketingCampaign) contract.CampaignResponse {
	return contract.CampaignResponse{
		ID: c.ID, TenantID: c.TenantID, Channel: c.Channel, Name: c.Name, Subject: c.Subject,
		BodyHTML: c.BodyHTML, BodyText: c.BodyText, SegmentID: c.SegmentID, ProviderID: c.ProviderID, Status: c.Status,
		ScheduledAt: c.ScheduledAt, StartedAt: c.StartedAt, CompletedAt: c.CompletedAt,
		CreatedAt: c.CreatedAt, CreatedBy: c.CreatedBy,
	}
}

func newCampaignListItem(item contract.MarketingCampaignListItem) contract.CampaignListItem {
	cr := newCampaignResponse(item.MarketingCampaign)
	return contract.CampaignListItem{
		CampaignResponse: cr,
		Total:            item.Counts.Total, Sent: item.Counts.Sent, Failed: item.Counts.Failed,
		Opened: item.Counts.Opened, Clicked: item.Counts.Clicked,
	}
}

func newConsentItem(row contract.MarketingConsentRecord) contract.ConsentItem {
	return contract.ConsentItem{
		CustomerID: row.CustomerID, CustomerName: row.CustomerName, Email: row.Email,
		Channel: row.Channel, Status: row.Status, Source: row.Source,
		CapturedAt: row.CapturedAt, WithdrawnAt: row.WithdrawnAt, Suppressed: row.Suppressed,
	}
}

func newAudienceItems(view contract.MarketingAudienceView) []contract.AudienceItem {
	out := make([]contract.AudienceItem, 0, len(view.Items))
	for _, item := range view.Items {
		out = append(out, contract.AudienceItem{CustomerID: item.CustomerID, Email: item.Email, Phone: item.Phone})
	}
	return out
}

func newStatsResponse(s contract.MarketingCampaignStats) contract.StatsResponse {
	return contract.StatsResponse{
		Queued: s.Queued, Sent: s.Sent, Failed: s.Failed,
		Opened: s.Opened, Clicked: s.Clicked, Suppressed: s.Suppressed,
	}
}
