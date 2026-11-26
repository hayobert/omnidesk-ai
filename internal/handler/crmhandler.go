// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// CRMHandler 是 crm 模块的 HTTP 层，负责请求解析与响应封装。
type CRMHandler struct{}

// NewCRMHandler 构造 crm 模块的 CRMHandler。
func NewCRMHandler() *CRMHandler { return &CRMHandler{} }

func (h *CRMHandler) customerIDParam(c *gin.Context, message string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidCustomerId, message, http.StatusBadRequest, err))
		return uuid.Nil, false
	}
	return id, true
}

func (h *CRMHandler) Timeline(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	id, ok := h.customerIDParam(c, "customer id must be a UUID")
	if !ok {
		return
	}
	rows, err := l.Timeline(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *CRMHandler) ListAttributes(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	id, ok := h.customerIDParam(c, "customer id must be a UUID")
	if !ok {
		return
	}
	rows, err := l.ListAttributes(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *CRMHandler) UpsertAttribute(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	uid, ok := commonhttp.ContextUUID(c, "auth_user_id", apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	id, ok := h.customerIDParam(c, "customer id must be a UUID")
	if !ok {
		return
	}
	var in contract.AttributeRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "value must be valid JSON", http.StatusBadRequest, err))
		return
	}
	item, err := l.UpsertAttribute(&uid, id, c.Param("key"), contract.CRMAttributeInput{Value: in.Value})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, item)
}

func (h *CRMHandler) DeleteAttribute(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	id, ok := h.customerIDParam(c, "customer id must be a UUID")
	if !ok {
		return
	}
	if err := l.DeleteAttribute(id, c.Param("key")); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.CrmDeletedResponse{Deleted: true})
}

func (h *CRMHandler) ListSegments(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	rows, err := l.ListSegments()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newSegmentResponses(rows))
}

func (h *CRMHandler) CreateSegment(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	uid, ok := commonhttp.ContextUUID(c, "auth_user_id", apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	var in contract.SegmentInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "invalid segment configuration", http.StatusBadRequest, err))
		return
	}
	item, err := l.CreateSegment(&uid, contract.CRMSegmentInput{
		Name:        in.Name,
		Description: in.Description,
		Criteria: contract.CRMSegmentCriteria{
			LifecycleStage:    in.Criteria.LifecycleStage,
			EmailPresent:      in.Criteria.EmailPresent,
			TagID:             in.Criteria.TagID,
			CreatedWithinDays: in.Criteria.CreatedWithinDays,
			InactiveDays:      in.Criteria.InactiveDays,
		},
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, item)
}

func (h *CRMHandler) segmentIDParam(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("segmentID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidId, "segment id is invalid", http.StatusBadRequest, err))
		return uuid.Nil, false
	}
	return id, true
}

func (h *CRMHandler) DeleteSegment(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	id, ok := h.segmentIDParam(c)
	if !ok {
		return
	}
	if err := l.DeleteSegment(id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.CrmArchivedResponse{Archived: true})
}

func (h *CRMHandler) SegmentCustomers(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	id, ok := h.segmentIDParam(c)
	if !ok {
		return
	}
	view, err := l.SegmentCustomers(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newSegmentCustomersResponse(view))
}

func (h *CRMHandler) setSegmentMembers(c *gin.Context, included bool) {
	l := logic.NewCRMLogic(c.Request.Context())
	segmentID, ok := h.segmentIDParam(c)
	if !ok {
		return
	}
	uid, ok := commonhttp.ContextUUID(c, "auth_user_id", apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	var in contract.SegmentMembersRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "invalid segment members", http.StatusBadRequest, err))
		return
	}
	customerIDs := make([]uuid.UUID, 0, len(in.CustomerIDs))
	for _, raw := range in.CustomerIDs {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "customer_ids must contain UUIDs", http.StatusBadRequest, err))
			return
		}
		customerIDs = append(customerIDs, id)
	}
	updated, err := l.SetSegmentMembers(&uid, segmentID, customerIDs, included)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.SegmentMembersResponse{Updated: updated})
}

// AddSegmentMembers 手工把客户加入分群。
func (h *CRMHandler) AddSegmentMembers(c *gin.Context) { h.setSegmentMembers(c, true) }

// RemoveSegmentMembers 从分群结果中排除客户。
func (h *CRMHandler) RemoveSegmentMembers(c *gin.Context) { h.setSegmentMembers(c, false) }

func (h *CRMHandler) ListFollowups(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	if status := c.Query("status"); status != "" && status != "open" && status != "in_progress" && status != "completed" && status != "cancelled" {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidStatus, "invalid follow-up status", http.StatusBadRequest))
		return
	}
	var assignee *uuid.UUID
	if raw := c.Query("assigned_user_id"); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidAssignee, "assigned_user_id must be a UUID", http.StatusBadRequest, err))
			return
		}
		assignee = &id
	}
	rows, err := l.ListFollowups(c.Query("status"), assignee)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *CRMHandler) CreateFollowup(c *gin.Context) {
	h.createFollowup(c, nil)
}

// CreateCustomerFollowup creates a follow-up for the customer identified by the route.
// The customer ID in the URL is authoritative; the request body does not need customer_id.
func (h *CRMHandler) CreateCustomerFollowup(c *gin.Context) {
	customerID, err := uuid.Parse(c.Param("id"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidCustomerId, "customer id is invalid", http.StatusBadRequest, err))
		return
	}
	h.createFollowup(c, &customerID)
}

func (h *CRMHandler) createFollowup(c *gin.Context, customerIDFromPath *uuid.UUID) {
	l := logic.NewCRMLogic(c.Request.Context())

	uid, ok := commonhttp.ContextUUID(c, "auth_user_id", apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	var in contract.FollowupInput
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "invalid follow-up", http.StatusBadRequest, err))
		return
	}
	item, err := l.CreateFollowup(&uid, customerIDFromPath, contract.CRMFollowupInput{
		CustomerID:     in.CustomerID,
		AssignedUserID: in.AssignedUserID,
		Title:          in.Title,
		Description:    in.Description,
		Priority:       in.Priority,
		DueAt:          in.DueAt,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, item)
}

func (h *CRMHandler) UpdateFollowupStatus(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	id, err := uuid.Parse(c.Param("followupID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidId, "follow-up id is invalid", http.StatusBadRequest, err))
		return
	}
	var in contract.FollowupStatusRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "status is required", http.StatusBadRequest, err))
		return
	}
	if err := l.UpdateFollowupStatus(id, contract.CRMFollowupStatusInput{Status: in.Status}); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.CrmUpdatedResponse{Updated: true})
}

func (h *CRMHandler) UpdateLifecycle(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	uid, ok := commonhttp.ContextUUID(c, "auth_user_id", apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	id, ok := h.customerIDParam(c, "customer id is invalid")
	if !ok {
		return
	}
	var in contract.LifecycleRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "stage is required", http.StatusBadRequest, err))
		return
	}
	current, result, err := l.UpdateLifecycle(&uid, id, contract.CRMLifecycleInput{Stage: in.Stage, Reason: in.Reason})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	if current != nil {
		commonhttp.OK(c, http.StatusOK, current)
		return
	}
	commonhttp.OK(c, http.StatusOK, newLifecycleResultResponse(*result))
}

func (h *CRMHandler) OperationsOverview(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	view, err := l.OperationsOverview()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, crmNewOverviewResponse(view))
}

func (h *CRMHandler) ListCustomerFollowups(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	id, ok := h.customerIDParam(c, "customer id is invalid")
	if !ok {
		return
	}
	rows, err := l.ListCustomerFollowups(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *CRMHandler) AssignCustomerOwner(c *gin.Context) {
	l := logic.NewCRMLogic(c.Request.Context())

	id, ok := h.customerIDParam(c, "customer id is invalid")
	if !ok {
		return
	}
	var in contract.OwnerRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "invalid owner assignment", http.StatusBadRequest, err))
		return
	}
	owner, err := l.AssignCustomerOwner(id, contract.CRMOwnerInput{OwnerUserID: in.OwnerUserID})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.OwnerResultResponse{CustomerID: id, OwnerUserID: owner})
}

// crmUserIDKey 与 auth.ContextUserID / tenant.ContextTenantIDKey 的取值保持一致，
// 避免在 handler 层引入旧业务包。
const crmUserIDKey = "auth_user_id"

func newSegmentResponses(rows []contract.CRMSegmentView) []contract.SegmentResponse {
	out := make([]contract.SegmentResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.SegmentResponse{CustomerSegmentModel: row.Segment, CustomerCount: row.CustomerCount})
	}
	return out
}

func newSegmentCustomersResponse(view contract.CRMSegmentCustomersView) contract.SegmentCustomersResponse {
	return contract.SegmentCustomersResponse{Items: view.Items, Count: view.Count, Limit: view.Limit}
}

func newLifecycleResultResponse(view contract.CRMLifecycleResult) contract.LifecycleResultResponse {
	return contract.LifecycleResultResponse{CustomerID: view.CustomerID, LifecycleStage: view.LifecycleStage, UpdatedAt: view.UpdatedAt}
}

func crmNewOverviewResponse(view contract.CRMOperationsOverview) contract.CrmOverviewResponse {
	stages := make([]contract.StageCountResponse, 0, len(view.Lifecycle))
	for _, s := range view.Lifecycle {
		stages = append(stages, contract.StageCountResponse{Stage: s.Stage, Count: s.Count})
	}
	return contract.CrmOverviewResponse{
		Lifecycle: stages,
		Followups: contract.FollowupsResponse{Open: view.Followups.Open, Overdue: view.Followups.Overdue, Completed: view.Followups.Completed},
		Engagement: contract.EngagementResponse{
			TotalCustomers:     view.Engagement.TotalCustomers,
			RecentlyContacted:  view.Engagement.RecentlyContacted,
			RepeatCustomers:    view.Engagement.RepeatCustomers,
			TotalConversations: view.Engagement.TotalConversations,
		},
	}
}
