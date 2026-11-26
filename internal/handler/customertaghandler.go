package handler

import (
	"net/http"
	"strings"

	"github.com/hayobert/omnidesk-ai/internal/logic"

	"github.com/gin-gonic/gin"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func (h *CustomerHandler) ListTags(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	page, err := commonhttp.QueryInt(c, "page", 1, 1, 100_000)
	if err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidPage, err.Error()))
		return
	}
	pageSize, err := commonhttp.QueryInt(c, "page_size", 20, 1, 100)
	if err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidPageSize, err.Error()))
		return
	}
	keyword := strings.TrimSpace(c.Query("keyword"))
	items, total, err := l.ListTags(keyword, page, pageSize)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.CustomerTagResponse, 0, len(items))
	for _, item := range items {
		out = append(out, customerTagResponse(item))
	}
	commonhttp.Page(c, out, page, pageSize, total)
}

func (h *CustomerHandler) CreateTag(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	var req contract.CreateCustomerTagRequest
	if err := bindJSON(c, &req); err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidRequest, "request body is invalid"))
		return
	}
	item, err := l.CreateTag(actorID, customerAuditContext(c), contract.CustomerTagInput{
		Name: req.Name, Color: req.Color, Description: req.Description,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, customerTagResponse(item))
}

func (h *CustomerHandler) GetTag(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	tagID, ok := commonhttp.PathUUID(c, "tagID", apperrors.CodeInvalidId, "tag id is invalid")
	if !ok {
		return
	}
	item, err := l.GetTag(tagID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, customerTagResponse(item))
}

func (h *CustomerHandler) UpdateTag(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	tagID, ok := commonhttp.PathUUID(c, "tagID", apperrors.CodeInvalidId, "tag id is invalid")
	if !ok {
		return
	}
	var req contract.CreateCustomerTagRequest
	if err := bindJSON(c, &req); err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidRequest, "request body is invalid"))
		return
	}
	item, err := l.UpdateTag(actorID, customerAuditContext(c), tagID, contract.CustomerTagInput{
		Name: req.Name, Color: req.Color, Description: req.Description,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, customerTagResponse(item))
}

func (h *CustomerHandler) DeleteTag(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	tagID, ok := commonhttp.PathUUID(c, "tagID", apperrors.CodeInvalidId, "tag id is invalid")
	if !ok {
		return
	}
	if err := l.DeleteTag(actorID, customerAuditContext(c), tagID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"id": tagID, "deleted": true})
}

func (h *CustomerHandler) ListCustomerTags(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	items, err := l.ListCustomerTags(customerID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.CustomerTagResponse, 0, len(items))
	for _, item := range items {
		out = append(out, customerTagResponse(item))
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *CustomerHandler) AttachCustomerTags(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	var req contract.AttachCustomerTagsRequest
	if err := bindJSON(c, &req); err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidRequest, "request body is invalid"))
		return
	}
	items, err := l.AttachCustomerTags(actorID, customerAuditContext(c), customerID, contract.CustomerAttachTagsInput{TagIDs: req.TagIDs})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.CustomerTagResponse, 0, len(items))
	for _, item := range items {
		out = append(out, customerTagResponse(item))
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *CustomerHandler) DetachCustomerTag(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	tagID, ok := commonhttp.PathUUID(c, "tagID", apperrors.CodeInvalidId, "tag id is invalid")
	if !ok {
		return
	}
	if err := l.DetachCustomerTag(actorID, customerAuditContext(c), customerID, tagID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"customer_id": customerID, "tag_id": tagID, "detached": true})
}
