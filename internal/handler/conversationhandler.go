// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// ConversationHandler 是 conversation 模块的 HTTP 层，负责请求解析与响应封装。
type ConversationHandler struct{}

// NewConversationHandler 构造 conversation 模块的 ConversationHandler。
func NewConversationHandler() *ConversationHandler { return &ConversationHandler{} }

func abortInvalidIdentity(c *gin.Context) {
	apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidIdentity, "user identity is invalid", http.StatusUnauthorized))
}

func abortInvalidTenant(c *gin.Context) {
	apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidTenant, "tenant identity is invalid", http.StatusUnauthorized))
}

func abortInvalidID(c *gin.Context, message string) {
	apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidId, message, http.StatusBadRequest))
}

func conversationRequestInfo(c *gin.Context) contract.ConversationRequestInfo {
	return contract.ConversationRequestInfo{IP: c.ClientIP(), UserAgent: commonhttp.Header(c, tenant.ContextHeaderUserAgent), RequestID: c.GetString(tenant.ContextRequestIDKey)}
}

func (h *ConversationHandler) Create(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	actorID, ok := conversationCurrentUserID(c)
	if !ok {
		return
	}
	var req contract.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "valid customer_id and channel_id are required", http.StatusBadRequest))
		return
	}
	item, err := l.Create(actorID, contract.ConversationCreateInput{
		CustomerID: req.CustomerID, ChannelID: req.ChannelID, Subject: req.Subject,
		Priority: req.Priority, HandlingMode: req.HandlingMode,
	}, conversationRequestInfo(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, item)
}

func (h *ConversationHandler) List(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	tenantID := tenant.IDFrom(c.Request.Context())
	actorID, ok := conversationCurrentUserID(c)
	if !ok {
		return
	}
	page, err := commonhttp.QueryInt(c, "page", 1, 1, 1000000)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidPage, err.Error(), http.StatusBadRequest))
		return
	}
	size, err := commonhttp.QueryIntAliases(c, []string{"page_size", "pageSize"}, 20, 1, 100)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidPageSize, err.Error(), http.StatusBadRequest))
		return
	}
	f := contract.ConversationConversationFilter{TenantID: tenantID, ActorID: actorID, Page: page, Size: size}

	if v := strings.TrimSpace(c.Query("status")); v != "" {
		if !validateStatus(v) {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidStatus, "status is invalid", http.StatusBadRequest))
			return
		}
		f.Status = v
	}
	if assignment := strings.TrimSpace(c.Query("assignment")); assignment != "" {
		switch assignment {
		case "unassigned", "mine":
			f.Assignment = assignment
		default:
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidAssignmentFilter, "assignment must be mine or unassigned", http.StatusBadRequest))
			return
		}
	}
	if v := strings.TrimSpace(c.Query("handling_mode")); v != "" {
		if v != "ai" && v != "human" {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidHandlingMode, "handling_mode must be ai or human", http.StatusBadRequest))
			return
		}
		f.HandlingMode = v
	}
	if v := strings.TrimSpace(c.Query("priority")); v != "" {
		n, e := strconv.Atoi(v)
		if e != nil || n < 0 || n > 5 {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidPriority, "priority must be between 0 and 5", http.StatusBadRequest))
			return
		}
		f.Priority = &n
	}
	uuidFilters := []struct {
		key    string
		target **uuid.UUID
	}{
		{"customer_id", &f.CustomerID},
		{"channel_id", &f.ChannelID},
		{"assigned_user_id", &f.AssignedUserID},
	}
	for _, item := range uuidFilters {
		if v := strings.TrimSpace(c.Query(item.key)); v != "" {
			id, e := uuid.Parse(v)
			if e != nil {
				apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidFilter, item.key+" must be a UUID", http.StatusBadRequest))
				return
			}
			*item.target = &id
		}
	}
	f.Search = strings.TrimSpace(c.Query("q"))

	sortBy := commonhttp.QueryAlias(c, "sort_by", "sortBy")
	if sortBy == "" {
		sortBy = "last_message_at"
	}
	sortExpr := map[string]string{"created_at": "c.created_at", "updated_at": "c.updated_at", "last_message_at": "c.last_message_at", "priority": "c.priority"}
	order, exists := sortExpr[sortBy]
	if !exists {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidSort, "sortBy must be created_at, updated_at, last_message_at or priority", http.StatusBadRequest))
		return
	}
	direction := strings.ToLower(c.DefaultQuery("order", "desc"))
	if direction != "asc" && direction != "desc" {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidOrder, "order must be asc or desc", http.StatusBadRequest))
		return
	}
	f.SortColumn, f.Direction = order, direction

	rows, total, err := l.List(f)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Page(c, newConversationItems(rows), page, size, total)
}

func (h *ConversationHandler) Get(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidId, "invalid conversationID")
	if !ok {
		return
	}
	item, err := l.Get(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newConversationItem(item))
}

func (h *ConversationHandler) UpdateStatus(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	actorID, ok := conversationCurrentUserID(c)
	if !ok {
		return
	}
	id, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidId, "invalid conversationID")
	if !ok {
		return
	}
	var req contract.StatusRequest
	if c.GetBool("conversation_close_shortcut") {
		req.Status = "closed"
	} else if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidStatus, "status must be open, pending, resolved or closed", http.StatusBadRequest))
		return
	}
	conv, err := l.UpdateStatus(actorID, id, contract.ConversationStatusInput{Status: req.Status, CloseShortcut: c.GetBool("conversation_close_shortcut")}, conversationRequestInfo(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, conv)
}

func (h *ConversationHandler) UpdatePriority(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	actorID, ok := conversationCurrentUserID(c)
	if !ok {
		return
	}
	id, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidId, "invalid conversationID")
	if !ok {
		return
	}
	var req contract.PriorityRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidPriority, "priority must be between 0 and 5", http.StatusBadRequest))
		return
	}
	conv, err := l.UpdatePriority(actorID, id, contract.ConversationPriorityInput{Priority: req.Priority}, conversationRequestInfo(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, conv)
}

func (h *ConversationHandler) Assign(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	actorID, ok := conversationCurrentUserID(c)
	if !ok {
		return
	}
	id, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidId, "invalid conversationID")
	if !ok {
		return
	}
	var req contract.AssignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidAgent, "agent_id is required", http.StatusBadRequest))
		return
	}
	result, err := l.Assign(actorID, id, contract.ConversationAssignInput{AgentID: req.AgentID}, conversationRequestInfo(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	if result.Unchanged {
		commonhttp.OK(c, http.StatusOK, unchangedAssignmentData(id, result.AgentID))
		return
	}
	commonhttp.OK(c, http.StatusOK, assignedData(result))
}

func (h *ConversationHandler) Unassign(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	actorID, ok := conversationCurrentUserID(c)
	if !ok {
		return
	}
	id, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidId, "invalid conversationID")
	if !ok {
		return
	}
	if err := l.Unassign(actorID, id, conversationRequestInfo(c)); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, unassignedData(id))
}

func (h *ConversationHandler) ListAssignments(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidId, "invalid conversationID")
	if !ok {
		return
	}
	items, err := l.ListAssignments(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, items)
}

func (h *ConversationHandler) SendMessage(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	actorID, ok := conversationCurrentUserID(c)
	if !ok {
		return
	}
	id, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidId, "invalid conversationID")
	if !ok {
		return
	}
	var req contract.SendMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "content is required", http.StatusBadRequest))
		return
	}
	result, err := l.SendMessage(actorID, id, contract.ConversationSendMessageInput{
		Content: req.Content, ClientMessageID: req.ClientMessageID, Metadata: req.Metadata,
	}, conversationRequestInfo(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	if result.Idempotent {
		commonhttp.OK(c, http.StatusOK, result.Message)
		return
	}
	commonhttp.Created(c, result.Message)
}

func (h *ConversationHandler) ListMessages(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidId, "invalid conversationID")
	if !ok {
		return
	}
	limit, err := commonhttp.QueryInt(c, "limit", 50, 1, 100)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidLimit, err.Error(), http.StatusBadRequest))
		return
	}
	after, err := commonhttp.QueryInt64(c, "afterSequence", 0, 0, 1<<62)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidCursor, err.Error(), http.StatusBadRequest))
		return
	}
	page, err := l.ListMessages(id, after, limit)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, messagePageData(page))
}

func (h *ConversationHandler) ListEvents(c *gin.Context) {
	l := logic.NewConversationLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidId, "invalid conversationID")
	if !ok {
		return
	}
	limit, err := commonhttp.QueryInt(c, "limit", 50, 1, 100)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidLimit, err.Error(), http.StatusBadRequest))
		return
	}
	items, err := l.ListEvents(id, limit)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, items)
}

func validateStatus(v string) bool {
	switch v {
	case "open", "pending", "resolved", "closed":
		return true
	}
	return false
}

func conversationCurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	uid, err := uuid.Parse(c.GetString(tenant.ContextUserIDKey))
	if err != nil {
		abortInvalidIdentity(c)
		return uuid.Nil, false
	}
	return uid, true
}

func newConversationItem(in contract.ConversationConversationItem) contract.ConversationItem {
	return contract.ConversationItem{
		ConversationModel: in.ConversationModel,
		CustomerName:      in.CustomerName, ChannelName: in.ChannelName, AssigneeName: in.AssigneeName,
	}
}

func newConversationItems(rows []contract.ConversationConversationItem) []contract.ConversationItem {
	if rows == nil {
		return nil
	}
	out := make([]contract.ConversationItem, 0, len(rows))
	for _, row := range rows {
		out = append(out, newConversationItem(row))
	}
	return out
}

func unchangedAssignmentData(id, agentID uuid.UUID) gin.H {
	return gin.H{"conversation_id": id, "agent_id": agentID, "unchanged": true}
}

func assignedData(result contract.ConversationAssignResult) gin.H {
	return gin.H{"conversation_id": result.ConversationID, "assignment": result.Assignment}
}

func unassignedData(id uuid.UUID) gin.H {
	return gin.H{"conversation_id": id, "unassigned": true}
}

func messagePageData(page contract.ConversationMessagePage) gin.H {
	return gin.H{
		"items":               page.Items,
		"next_after_sequence": page.NextAfterSequence,
		"has_more":            page.HasMore,
	}
}
