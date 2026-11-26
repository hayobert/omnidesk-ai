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
	"github.com/hayobert/omnidesk-ai/internal/model"
)

// TicketHandler 是 ticket 模块的 HTTP 层，负责请求解析与响应封装。
type TicketHandler struct{}

// NewTicketHandler 构造 ticket 模块的 TicketHandler。
func NewTicketHandler() *TicketHandler { return &TicketHandler{} }

// currentUserID 解析当前用户 ID，失败时直接写入统一错误响应。
func (h *TicketHandler) currentUserID(c *gin.Context) (uuid.UUID, bool) {
	uid, ok := commonhttp.ContextUUID(c, tenant.ContextUserIDKey, apperrors.CodeInvalidUserContext, "user identity is invalid")
	if !ok {
		return uuid.Nil, false
	}
	return uid, true
}

func (h *TicketHandler) ticketIDParam(c *gin.Context) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param("ticketID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidTicketId, "ticketID must be a UUID", http.StatusBadRequest, err))
		return uuid.Nil, false
	}
	return id, true
}

func (h *TicketHandler) List(c *gin.Context) {
	l := logic.NewTicketLogic(c.Request.Context())

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	filter := contract.TicketListFilter{
		Status:         strings.TrimSpace(c.Query("status")),
		Priority:       strings.TrimSpace(c.Query("priority")),
		CustomerID:     strings.TrimSpace(c.Query("customer_id")),
		AssignedUserID: strings.TrimSpace(c.Query("assigned_user_id")),
		Page:           page,
		Size:           size,
	}
	rows, total, err := l.List(filter)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	items := make([]contract.TicketItem, 0, len(rows))
	for _, row := range rows {
		items = append(items, newTicketItem(row))
	}
	commonhttp.Page(c, items, page, size, total)
}

func (h *TicketHandler) Create(c *gin.Context) {
	l := logic.NewTicketLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	var in contract.TicketCreateRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest, err))
		return
	}
	item, err := l.Create(uid, contract.TicketCreateInput{
		CustomerID:     in.CustomerID,
		ConversationID: in.ConversationID,
		Subject:        in.Subject,
		Description:    in.Description,
		Priority:       in.Priority,
		AssignedUserID: in.AssignedUserID,
		DueAt:          in.DueAt,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newTicketItem(item))
}

func (h *TicketHandler) Get(c *gin.Context) {
	l := logic.NewTicketLogic(c.Request.Context())

	id, ok := h.ticketIDParam(c)
	if !ok {
		return
	}
	item, err := l.Get(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newTicketItem(item))
}

func (h *TicketHandler) Update(c *gin.Context) {
	l := logic.NewTicketLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	id, ok := h.ticketIDParam(c)
	if !ok {
		return
	}
	var in contract.UpdateRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest, err))
		return
	}
	item, err := l.Update(uid, id, contract.TicketUpdateInput{
		Subject:        in.Subject,
		Description:    in.Description,
		Status:         in.Status,
		Priority:       in.Priority,
		AssignedUserID: in.AssignedUserID,
		DueAt:          in.DueAt,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newTicketItem(item))
}

func (h *TicketHandler) ListComments(c *gin.Context) {
	l := logic.NewTicketLogic(c.Request.Context())

	id, ok := h.ticketIDParam(c)
	if !ok {
		return
	}
	rows, err := l.ListComments(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *TicketHandler) CreateComment(c *gin.Context) {
	l := logic.NewTicketLogic(c.Request.Context())

	uid, ok := h.currentUserID(c)
	if !ok {
		return
	}
	id, ok := h.ticketIDParam(c)
	if !ok {
		return
	}
	var in contract.CommentRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest, err))
		return
	}
	item, err := l.CreateComment(uid, id, contract.TicketCommentInput{Body: in.Body, IsInternal: in.IsInternal})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, item)
}

// ticketUserIDKey 与 auth.ContextUserID 的取值保持一致，避免 handler 层引入旧业务包。
const ticketUserIDKey = "auth_user_id"

func newTicketItem(t model.TicketModel) contract.TicketItem {
	return contract.TicketItem{
		ID:             t.ID,
		TicketNo:       t.TicketNo,
		CustomerID:     t.CustomerID,
		ConversationID: t.ConversationID,
		Subject:        t.Subject,
		Description:    t.Description,
		Status:         t.Status,
		Priority:       t.Priority,
		Source:         t.Source,
		AssignedUserID: t.AssignedUserID,
		DueAt:          t.DueAt,
		ResolvedAt:     t.ResolvedAt,
		ClosedAt:       t.ClosedAt,
		CreatedAt:      t.CreatedAt,
		UpdatedAt:      t.UpdatedAt,
	}
}
