package handler

import (
	"net/http"

	"github.com/hayobert/omnidesk-ai/internal/logic"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func (h *CustomerHandler) ListNotes(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	page, err := commonhttp.QueryInt(c, "page", 1, 1, 100000)
	if err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidPage, err.Error()))
		return
	}
	pageSize, err := commonhttp.QueryInt(c, "page_size", 20, 1, 100)
	if err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidPageSize, err.Error()))
		return
	}
	var authorID *uuid.UUID
	if raw := c.Query("author_id"); raw != "" {
		id, parseErr := uuid.Parse(raw)
		if parseErr != nil {
			apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidAuthorId, "author_id must be a valid UUID"))
			return
		}
		authorID = &id
	}
	items, total, err := l.ListNotes(customerID, page, pageSize, authorID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.CustomerNoteResponse, 0, len(items))
	for _, item := range items {
		out = append(out, customerNoteResponse(item))
	}
	commonhttp.Page(c, out, page, pageSize, total)
}

func (h *CustomerHandler) CreateNote(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	var req contract.CreateCustomerNoteRequest
	if err := bindJSON(c, &req); err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidRequest, "request body is invalid"))
		return
	}
	item, err := l.CreateNote(actorID, customerAuditContext(c), customerID, contract.CustomerNoteInput{Content: req.Content})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, customerNoteResponse(item))
}

func (h *CustomerHandler) UpdateNote(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	noteID, ok := commonhttp.PathUUID(c, "noteID", apperrors.CodeInvalidId, "note id is invalid")
	if !ok {
		return
	}
	var req contract.UpdateCustomerNoteRequest
	if err := bindJSON(c, &req); err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidRequest, "request body is invalid"))
		return
	}
	item, err := l.UpdateNote(actorID, customerAuditContext(c), customerID, noteID, contract.CustomerNoteInput{Content: req.Content})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, customerNoteResponse(item))
}

func (h *CustomerHandler) DeleteNote(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	noteID, ok := commonhttp.PathUUID(c, "noteID", apperrors.CodeInvalidId, "note id is invalid")
	if !ok {
		return
	}
	if err := l.DeleteNote(actorID, customerAuditContext(c), customerID, noteID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"id": noteID, "deleted": true})
}
