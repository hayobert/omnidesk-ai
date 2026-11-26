// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/hayobert/omnidesk-ai/internal/model"
)

// CustomerHandler 是 customer 模块的 HTTP 层，负责请求解析与响应封装。
type CustomerHandler struct{}

// NewCustomerHandler 构造 customer 模块的 CustomerHandler。
func NewCustomerHandler() *CustomerHandler { return &CustomerHandler{} }

func customerCurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	userID, err := uuid.Parse(c.GetString(tenant.ContextUserIDKey))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidIdentity, "user identity is invalid", http.StatusUnauthorized))
		return uuid.Nil, false
	}
	return userID, true
}

func customerAuditContext(c *gin.Context) contract.CustomerAuditContext {
	return contract.CustomerAuditContext{
		ClientIP:  c.ClientIP(),
		UserAgent: commonhttp.Header(c, tenant.ContextHeaderUserAgent),
		RequestID: c.GetString(tenant.ContextRequestIDKey),
	}
}

func bindJSON(c *gin.Context, dst any) error {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 32*1024)
	decoder := json.NewDecoder(c.Request.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dst); err != nil {
		return err
	}
	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		return errors.New("request body must contain one JSON value")
	}
	return nil
}

func badRequest(code, message string) error {
	return apperrors.New(code, message, http.StatusBadRequest)
}

func (h *CustomerHandler) List(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	filters, err := l.ParseSearchFilters(c.Request.URL.Query())
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	items, total, err := l.Search(filters)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.CustomerResponse, 0, len(items))
	for _, item := range items {
		out = append(out, customerResponse(item))
	}
	commonhttp.Page(c, out, filters.Page, filters.PageSize, total)
}

func (h *CustomerHandler) Create(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	var req contract.CreateCustomerRequest
	if err := bindJSON(c, &req); err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidRequest, "request body is invalid"))
		return
	}
	item, err := l.Create(actorID, customerAuditContext(c), contract.CustomerCreateCustomerInput{
		DisplayName: req.DisplayName, Email: req.Email, Phone: req.Phone, Metadata: req.Metadata,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, customerResponse(item))
}

func (h *CustomerHandler) Get(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	detail, err := l.Get(customerID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.CustomerIdentityResponse, 0, len(detail.Identities))
	for _, v := range detail.Identities {
		out = append(out, contract.CustomerIdentityResponse{ID: v.ID, ChannelID: v.ChannelID, ExternalID: v.ExternalID, CreatedAt: v.CreatedAt})
	}
	commonhttp.OK(c, http.StatusOK, contract.CustomerDetailResponse{
		CustomerResponse: customerResponse(detail.Customer),
		Identities:       out,
	})
}

func (h *CustomerHandler) Update(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	var req contract.UpdateCustomerRequest
	if err := bindJSON(c, &req); err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidRequest, "request body is invalid"))
		return
	}
	item, err := l.Update(actorID, customerAuditContext(c), customerID, contract.CustomerUpdateCustomerInput{
		DisplayName: req.DisplayName, Email: req.Email, Phone: req.Phone, Metadata: req.Metadata,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, customerResponse(item))
}

func (h *CustomerHandler) Delete(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := customerCurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	if err := l.Delete(actorID, customerAuditContext(c), customerID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"id": customerID, "deleted": true})
}

func customerResponse(c model.CustomerModel) contract.CustomerResponse {
	metadata := c.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage(`{}`)
	}
	return contract.CustomerResponse{ID: c.ID, DisplayName: c.DisplayName, Email: c.Email, Phone: c.Phone, Metadata: metadata, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt}
}

func contactResponse(item model.CustomerContactModel) contract.CustomerContactResponse {
	metadata := item.Metadata
	if len(metadata) == 0 {
		metadata = json.RawMessage(`{}`)
	}
	return contract.CustomerContactResponse{
		ID: item.ID, CustomerID: item.CustomerID, ContactType: item.ContactType,
		Value: item.Value, Label: item.Label, IsPrimary: item.IsPrimary,
		IsVerified: item.IsVerified, VerifiedAt: item.VerifiedAt,
		Metadata: metadata, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

func contactLookupItem(item contract.CustomerCustomerContactLookupRow) contract.CustomerContactLookupItem {
	return contract.CustomerContactLookupItem{
		ContactID: item.ContactID, CustomerID: item.CustomerID,
		DisplayName: item.DisplayName, Email: item.Email, Phone: item.Phone,
		ContactType: item.ContactType, Value: item.Value,
		IsPrimary: item.IsPrimary, IsVerified: item.IsVerified,
	}
}

func customerIdentityResponse(row contract.CustomerCustomerIdentityListRow) contract.CustomerChannelIdentityResponse {
	return contract.CustomerChannelIdentityResponse{
		ID: row.ID, CustomerID: row.CustomerID, ChannelID: row.ChannelID,
		ChannelName: row.ChannelName, ChannelType: row.ChannelType,
		ExternalID: row.ExternalID, CreatedAt: row.CreatedAt,
	}
}

func customerIdentityModelResponse(item model.CustomerIdentityModel, channel model.ChannelModel) contract.CustomerChannelIdentityResponse {
	return contract.CustomerChannelIdentityResponse{
		ID: item.ID, CustomerID: item.CustomerID, ChannelID: item.ChannelID,
		ChannelName: channel.Name, ChannelType: channel.Type,
		ExternalID: item.ExternalID, CreatedAt: item.CreatedAt,
	}
}

func customerNoteResponse(item model.CustomerNoteModel) contract.CustomerNoteResponse {
	return contract.CustomerNoteResponse{
		ID: item.ID, CustomerID: item.CustomerID, AuthorID: item.AuthorID,
		Content: item.Content, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

func customerTagResponse(tag model.CustomerTagModel) contract.CustomerTagResponse {
	return contract.CustomerTagResponse{
		ID: tag.ID, Name: tag.Name, Color: tag.Color, Description: tag.Description,
		CreatedBy: tag.CreatedBy, CreatedAt: tag.CreatedAt, UpdatedAt: tag.UpdatedAt,
	}
}
