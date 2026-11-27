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

func (h *CustomerHandler) ListContacts(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	items, err := l.ListContacts(customerID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.CustomerContactResponse, 0, len(items))
	for _, item := range items {
		out = append(out, contactResponse(item))
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *CustomerHandler) CreateContact(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	var req contract.CreateCustomerContactRequest
	if err := bindJSON(c, &req); err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidRequest, "request body is invalid"))
		return
	}
	item, err := l.CreateContact(actorID, customerAuditContext(c), customerID, contract.CustomerCreateContactInput{
		ContactType: req.ContactType, Value: req.Value, Label: req.Label, IsPrimary: req.IsPrimary, Metadata: req.Metadata,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, contactResponse(item))
}

func (h *CustomerHandler) UpdateContact(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	contactID, ok := commonhttp.PathUUID(c, "contactID", apperrors.CodeInvalidId, "contact id is invalid")
	if !ok {
		return
	}
	var req contract.UpdateCustomerContactRequest
	if err := bindJSON(c, &req); err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidRequest, "request body is invalid"))
		return
	}
	item, err := l.UpdateContact(actorID, customerAuditContext(c), customerID, contactID, contract.CustomerUpdateContactInput{
		Value: req.Value, Label: req.Label, Metadata: req.Metadata,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contactResponse(item))
}

func (h *CustomerHandler) SetPrimaryContact(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	contactID, ok := commonhttp.PathUUID(c, "contactID", apperrors.CodeInvalidId, "contact id is invalid")
	if !ok {
		return
	}
	item, err := l.SetPrimaryContact(actorID, customerAuditContext(c), customerID, contactID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contactResponse(item))
}

func (h *CustomerHandler) DeleteContact(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	contactID, ok := commonhttp.PathUUID(c, "contactID", apperrors.CodeInvalidId, "contact id is invalid")
	if !ok {
		return
	}
	if err := l.DeleteContact(actorID, customerAuditContext(c), customerID, contactID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"id": contactID, "deleted": true})
}

func (h *CustomerHandler) LookupContacts(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	contactType := strings.TrimSpace(strings.ToLower(c.Query("type")))
	value := strings.TrimSpace(c.Query("value"))
	rows, err := l.LookupContacts(contactType, value)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.CustomerContactLookupItem, 0, len(rows))
	for _, item := range rows {
		out = append(out, contactLookupItem(item))
	}
	commonhttp.OK(c, http.StatusOK, out)
}
