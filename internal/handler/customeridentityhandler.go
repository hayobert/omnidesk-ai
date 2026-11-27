package handler

import (
	"net/http"
	"strings"

	"github.com/hayobert/omnidesk-ai/internal/logic"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func (h *CustomerHandler) ListIdentities(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	items, err := l.ListIdentities(customerID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := make([]contract.CustomerChannelIdentityResponse, 0, len(items))
	for _, item := range items {
		out = append(out, customerIdentityResponse(item))
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *CustomerHandler) AttachIdentity(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	var req contract.AttachCustomerIdentityRequest
	if err := bindJSON(c, &req); err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidRequest, "request body is invalid"))
		return
	}
	result, err := l.AttachIdentity(actorID, customerAuditContext(c), customerID, contract.CustomerAttachIdentityInput{
		ChannelID: req.ChannelID, ExternalID: req.ExternalID,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	out := customerIdentityModelResponse(result.Item, result.Channel)
	if result.Created {
		commonhttp.Created(c, out)
		return
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *CustomerHandler) DetachIdentity(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	customerID, ok := commonhttp.PathUUID(c, "id", apperrors.CodeInvalidId, "customer id is invalid")
	if !ok {
		return
	}
	identityID, ok := commonhttp.PathUUID(c, "identityID", apperrors.CodeInvalidId, "identity id is invalid")
	if !ok {
		return
	}
	if err := l.DetachIdentity(actorID, customerAuditContext(c), customerID, identityID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"id": identityID, "detached": true})
}

// ResolveCustomerIdentity is an authenticated tenant-scoped lookup intended for
// internal channel adapters. It does not expose an unauthenticated public API.
func (h *CustomerHandler) ResolveCustomerIdentity(c *gin.Context) {
	l := logic.NewCustomerLogic(c.Request.Context())

	channelRaw := strings.TrimSpace(c.Query("channel_id"))
	channelID, err := uuid.Parse(channelRaw)
	if err != nil {
		apperrors.AbortWithError(c, badRequest(apperrors.CodeInvalidChannelId, "channel_id must be a valid UUID"))
		return
	}
	result, err := l.ResolveCustomerIdentity(channelID, c.Query("external_id"))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	identity := contract.CustomerChannelIdentityResponse{
		ID: result.Row.ID, CustomerID: result.Row.CustomerID, ChannelID: result.Row.ChannelID,
		ChannelName: result.Channel.Name, ChannelType: result.Channel.Type,
		ExternalID: result.Row.ExternalID, CreatedAt: result.Row.CreatedAt,
	}
	customer := contract.IdentityCustomerSummary{
		ID: result.Row.CustomerID, DisplayName: result.Row.DisplayName,
		Email: result.Row.Email, Phone: result.Row.Phone,
	}
	commonhttp.OK(c, http.StatusOK, contract.ResolvedCustomerChannelIdentityResponse{Identity: identity, Customer: customer})
}
