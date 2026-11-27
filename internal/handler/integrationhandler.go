// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"errors"
	"io"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/hayobert/omnidesk-ai/internal/model"
)

// IntegrationHandler 是 integration 模块的 HTTP 层，负责请求解析与响应封装。
type IntegrationHandler struct{}

// NewIntegrationHandler 构造 integration 模块的 IntegrationHandler。
func NewIntegrationHandler() *IntegrationHandler { return &IntegrationHandler{} }

func (h *IntegrationHandler) List(c *gin.Context) {
	l := logic.NewIntegrationLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "channelID", apperrors.CodeInvalidChannelId, "channelID must be a UUID")
	if !ok {
		return
	}
	rows, err := l.List(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	items := make([]contract.IntegrationResponse, 0, len(rows))
	for _, row := range rows {
		items = append(items, newIntegrationResponse(row))
	}
	commonhttp.OK(c, http.StatusOK, items)
}

func (h *IntegrationHandler) Create(c *gin.Context) {
	l := logic.NewIntegrationLogic(c.Request.Context())

	tid := tenant.IDFrom(c.Request.Context())
	if !l.Configured() {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeCredentialEncryptionNotConfigured, "configure AI_CREDENTIALS_ENCRYPTION_KEY before adding channel integrations", http.StatusServiceUnavailable))
		return
	}
	channelID, ok := commonhttp.PathUUID(c, "channelID", apperrors.CodeInvalidChannelId, "channelID must be a UUID")
	if !ok {
		return
	}
	var in contract.CreateIntegrationRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest))
		return
	}
	item, err := l.Create(contract.IntegrationCreateInput{
		ChannelID: channelID, TenantID: tid, Provider: in.Provider,
		ExternalAccountID: in.ExternalAccountID, Credentials: in.Credentials, WebhookSecret: in.WebhookSecret,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newIntegrationResponse(item))
}

// VerifyWhatsApp 保持原行为：校验失败只返回裸状态码，不写 JSON 信封。
func (h *IntegrationHandler) VerifyWhatsApp(c *gin.Context) {
	l := logic.NewIntegrationLogic(c.Request.Context())

	challenge, err := l.VerifyWhatsApp(c.Param("publicKey"), c.Query("hub.mode"), c.Query("hub.verify_token"), c.Query("hub.challenge"))
	if err != nil {
		var appErr *apperrors.AppError
		if errors.As(err, &appErr) && (appErr.Status == http.StatusNotFound || appErr.Status == http.StatusForbidden) {
			c.Status(appErr.Status)
			return
		}
		apperrors.AbortWithError(c, err)
		return
	}
	c.String(http.StatusOK, challenge)
}

func (h *IntegrationHandler) WhatsAppWebhook(c *gin.Context) {
	l := logic.NewIntegrationLogic(c.Request.Context())

	resolved, creds, err := l.PrepareWhatsAppWebhook(c.Param("publicKey"))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	body, err := io.ReadAll(io.LimitReader(c.Request.Body, 2<<20))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidWebhook, "could not read webhook", http.StatusBadRequest))
		return
	}
	signature := strings.TrimPrefix(commonhttp.Header(c, tenant.ContextHeaderXHubSignature256), "sha256=")
	processed, err := l.ProcessWhatsAppWebhook(resolved, creds, signature, body)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"accepted": true, "processed": processed})
}

func (h *IntegrationHandler) TelegramWebhook(c *gin.Context) {
	l := logic.NewIntegrationLogic(c.Request.Context())

	resolved, err := l.PrepareTelegramWebhook(c.Param("publicKey"), commonhttp.Header(c, tenant.ContextHeaderXTelegramBotAPISecret))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	var in contract.TelegramUpdate
	if err := c.ShouldBindJSON(&in); err != nil || in.UpdateID == 0 {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidWebhook, "invalid Telegram update", http.StatusBadRequest))
		return
	}
	if err := l.ProcessTelegramWebhook(resolved, toTelegramUpdate(in)); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"accepted": true})
}

func (h *IntegrationHandler) RetryDelivery(c *gin.Context) {
	l := logic.NewIntegrationLogic(c.Request.Context())

	channelID, ok := commonhttp.PathUUID(c, "channelID", apperrors.CodeInvalidChannelId, "channelID must be a UUID")
	if !ok {
		return
	}
	deliveryID, ok := commonhttp.PathUUID(c, "deliveryID", apperrors.CodeInvalidDeliveryId, "deliveryID must be a UUID")
	if !ok {
		return
	}
	result, err := l.RetryDelivery(channelID, deliveryID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"delivery_id": result.DeliveryID, "status": result.Status})
}

func toTelegramUpdate(in contract.TelegramUpdate) contract.IntegrationTelegramUpdate {
	out := contract.IntegrationTelegramUpdate{UpdateID: in.UpdateID}
	out.Message.MessageID = in.Message.MessageID
	out.Message.Text = in.Message.Text
	out.Message.From.ID = in.Message.From.ID
	out.Message.From.FirstName = in.Message.From.FirstName
	out.Message.Chat.ID = in.Message.Chat.ID
	return out
}

func newIntegrationResponse(i model.ChannelIntegrationModel) contract.IntegrationResponse {
	return contract.IntegrationResponse{
		ID: i.ID, ChannelID: i.ChannelID, Provider: i.Provider, ExternalAccountID: i.ExternalAccountID,
		Status: i.Status, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt,
	}
}
