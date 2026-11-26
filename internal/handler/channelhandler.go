// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/redis/go-redis/v9"
	"gorm.io/gorm"
)

const defaultVisitorTTL = 30 * 24 * time.Hour

// ChannelHandler 是 channel 模块的 HTTP 层，负责请求解析与响应封装。
type ChannelHandler struct{}

// NewChannelHandler 构造无依赖的 ChannelHandler；每个请求直接由 context 创建业务 Logic。
func NewChannelHandler() *ChannelHandler { return &ChannelHandler{} }

func (h *ChannelHandler) RedisReady(ctx context.Context) error {
	rdb := infra.From(ctx).Redis
	if rdb == nil {
		return apperrors.New(apperrors.CodeInternal, "redis client is not configured", http.StatusInternalServerError)
	}
	return rdb.Ping(ctx).Err()
}

func channelCurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	userID, err := uuid.Parse(c.GetString(tenant.ContextUserIDKey))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidIdentity, "user identity is invalid", http.StatusUnauthorized))
		return uuid.Nil, false
	}
	return userID, true
}

func channelAuditContext(c *gin.Context) contract.ChannelAuditContext {
	return contract.ChannelAuditContext{ClientIP: c.ClientIP(), UserAgent: commonhttp.Header(c, tenant.ContextHeaderUserAgent), RequestID: c.GetString(tenant.ContextRequestIDKey)}
}

func beginTenantTx(ctx context.Context, db *gorm.DB, tenantID uuid.UUID) (*gorm.DB, error) {
	tx := db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	if err := tenant.SetContext(tx, tenantID); err != nil {
		_ = tx.Rollback().Error
		return nil, err
	}
	return tx, nil
}

func (h *ChannelHandler) List(c *gin.Context) {
	l := logic.NewChannelLogic(c.Request.Context())

	items, err := l.List()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, items)
}

func (h *ChannelHandler) Create(c *gin.Context) {
	l := logic.NewChannelLogic(c.Request.Context())

	actorID, ok := channelCurrentUserID(c)
	if !ok {
		return
	}
	limitRequestBody(c, 32*1024)
	var req contract.CreateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "name and type are required", http.StatusBadRequest))
		return
	}
	item, err := l.Create(actorID, contract.ChannelCreateChannelInput{
		Name: req.Name, Type: req.Type, AllowedOrigins: req.AllowedOrigins, Config: req.Config,
	}, channelAuditContext(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, item)
}

func (h *ChannelHandler) Update(c *gin.Context) {
	l := logic.NewChannelLogic(c.Request.Context())

	actorID, ok := channelCurrentUserID(c)
	if !ok {
		return
	}
	id, ok := commonhttp.PathUUID(c, "channelID", apperrors.CodeInvalidChannelId, "channelID must be a valid UUID")
	if !ok {
		return
	}
	limitRequestBody(c, 32*1024)
	var req contract.UpdateChannelRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "invalid channel update", http.StatusBadRequest))
		return
	}
	item, err := l.Update(actorID, id, contract.ChannelUpdateChannelInput{
		Name: req.Name, AllowedOrigins: req.AllowedOrigins, Config: req.Config, Status: req.Status,
	}, channelAuditContext(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, item)
}

func (h *ChannelHandler) ListAPIKeys(c *gin.Context) {
	l := logic.NewChannelLogic(c.Request.Context())

	items, err := l.ListAPIKeys()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newAPIKeyListItemResponses(items))
}

func (h *ChannelHandler) CreateAPIKey(c *gin.Context) {
	l := logic.NewChannelLogic(c.Request.Context())

	actorID, ok := channelCurrentUserID(c)
	if !ok {
		return
	}
	limitRequestBody(c, 8*1024)
	var req contract.CreateAPIKeyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "name and scopes are required", http.StatusBadRequest))
		return
	}
	key, err := l.CreateAPIKey(actorID, contract.ChannelCreateAPIKeyInput{
		Name: req.Name, Scopes: req.Scopes, ExpiresAt: req.ExpiresAt,
	}, channelAuditContext(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newAPIKeyCreatedResponse(key))
}

func (h *ChannelHandler) RevokeAPIKey(c *gin.Context) {
	l := logic.NewChannelLogic(c.Request.Context())

	actorID, ok := channelCurrentUserID(c)
	if !ok {
		return
	}
	id, ok := commonhttp.PathUUID(c, "keyID", apperrors.CodeInvalidApiKeyId, "keyID must be a valid UUID")
	if !ok {
		return
	}
	if err := l.RevokeAPIKey(actorID, id, channelAuditContext(c)); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.RevokeAPIKeyResponse{ID: id, Revoked: true})
}

func apiTenantID(c *gin.Context) (uuid.UUID, bool) {
	raw, ok := c.Get(tenant.ContextTenantIDKey)
	if !ok {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidApiKey, "API key tenant context is missing", http.StatusUnauthorized))
		return uuid.Nil, false
	}
	value, ok := raw.(string)
	if !ok {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidApiKey, "API key tenant context is invalid", http.StatusUnauthorized))
		return uuid.Nil, false
	}
	id, err := uuid.Parse(value)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidApiKey, "API key tenant context is invalid", http.StatusUnauthorized))
		return uuid.Nil, false
	}
	return id, true
}

func (h *ChannelHandler) IngestAPIMessage(c *gin.Context) {
	l := logic.NewChannelLogic(c.Request.Context())

	_, ok := apiTenantID(c)
	if !ok {
		return
	}
	channel, err := l.LoadAPIChannel(c.Param("publicKey"))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}

	limitRequestBody(c, 64*1024)
	var req contract.ApiInboundMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "external_customer_id and content are required", http.StatusBadRequest))
		return
	}
	clientMessageID := req.ClientMessageID
	if clientMessageID == nil {
		if value := strings.TrimSpace(commonhttp.Header(c, tenant.ContextHeaderIdempotencyKey)); value != "" {
			clientMessageID = &value
		}
	}
	result, err := l.IngestAPIMessage(channel, contract.ChannelInboundMessageInput{
		ExternalCustomerID: req.ExternalCustomerID, DisplayName: req.DisplayName,
		Email: req.Email, Subject: req.Subject, Content: req.Content,
		ClientMessageID: clientMessageID,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	if result.Duplicate {
		commonhttp.OK(c, http.StatusOK, newAPIIngestDuplicateResponse(result))
		return
	}
	commonhttp.Created(c, newAPIIngestResponse(result))
}

func (h *ChannelHandler) ListAPIConversationMessages(c *gin.Context) {
	l := logic.NewChannelLogic(c.Request.Context())

	_, ok := apiTenantID(c)
	if !ok {
		return
	}
	channel, err := l.LoadAPIChannel(c.Param("publicKey"))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	conversationID, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidConversationId, "conversationID must be a valid UUID")
	if !ok {
		return
	}
	after, err := strconv.ParseInt(c.DefaultQuery("afterSequence", "0"), 10, 64)
	if err != nil || after < 0 {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidCursor, "afterSequence must be a non-negative integer", http.StatusBadRequest))
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidLimit, "limit must be between 1 and 100", http.StatusBadRequest))
		return
	}
	list, err := l.ListAPIConversationMessages(channel.ID, conversationID, after, limit)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newMessageListResponse(list))
}

func (h *ChannelHandler) WebOriginGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		l := logic.NewChannelLogic(c.Request.Context())

		channel, err := l.ResolvePublicChannel(infra.From(c.Request.Context()).DB, c.Param("publicKey"))
		if err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeChannelUnavailable, "web channel is unavailable", http.StatusForbidden))
			c.Abort()
			return
		}
		if !checkOrigin(c, []string(channel.AllowedOrigins)) {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeOriginNotAllowed, "request origin is not allowed for this channel", http.StatusForbidden))
			c.Abort()
			return
		}
		c.Next()
	}
}

func (h *ChannelHandler) Bootstrap(c *gin.Context) {
	l := logic.NewChannelLogic(c.Request.Context())

	channel, err := l.ResolvePublicChannel(infra.From(c.Request.Context()).DB, c.Param("publicKey"))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	if !checkOrigin(c, []string(channel.AllowedOrigins)) {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeOriginNotAllowed, "request origin is not allowed for this channel", http.StatusForbidden))
		return
	}
	c.Header("Cache-Control", "no-store")
	config := channel.PublicConfig
	if len(config) == 0 {
		config = json.RawMessage(`{}`)
	}
	commonhttp.OK(c, http.StatusOK, contract.BootstrapResponse{ChannelID: channel.ChannelID, Type: channel.ChannelType, Config: config})
}

func (h *ChannelHandler) WebOptions(c *gin.Context) {
	l := logic.NewChannelLogic(c.Request.Context())

	channel, err := l.ResolvePublicChannel(infra.From(c.Request.Context()).DB, c.Param("publicKey"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeChannelUnavailable, "web channel is unavailable", http.StatusForbidden))
		c.Abort()
		return
	}
	if !checkOrigin(c, []string(channel.AllowedOrigins)) {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeOriginNotAllowed, "request origin is not allowed for this channel", http.StatusForbidden))
		c.Abort()
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *ChannelHandler) CreateWebSession(c *gin.Context) {
	in := infra.From(c.Request.Context())
	l := logic.NewChannelLogic(c.Request.Context())
	channel, err := l.ResolvePublicChannel(in.DB, c.Param("publicKey"))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	if !checkOrigin(c, []string(channel.AllowedOrigins)) {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeOriginNotAllowed, "request origin is not allowed for this channel", http.StatusForbidden))
		return
	}
	limitRequestBody(c, 8*1024)
	var req contract.WebSessionRequest
	if c.Request.ContentLength != 0 {
		if err := c.ShouldBindJSON(&req); err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "invalid visitor profile", http.StatusBadRequest))
			return
		}
	}
	tx, err := beginTenantTx(c.Request.Context(), in.DB, channel.TenantID)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeDatabase, "could not start visitor session", http.StatusInternalServerError, err))
		return
	}
	tenantCtx := tenant.WithScope(c.Request.Context(), tenant.Scope{DB: tx, TenantID: channel.TenantID})
	txLogic := logic.NewChannelLogic(tenantCtx)
	session, err := txLogic.CreateWebSession(channel, req.DisplayName, req.Email)
	if err != nil {
		_ = tx.Rollback().Error
		apperrors.AbortWithError(c, err)
		return
	}
	if err := tx.Commit().Error; err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeDatabase, "could not commit visitor session", http.StatusInternalServerError, err))
		return
	}
	c.Header("Cache-Control", "no-store")
	commonhttp.Created(c, newVisitorSessionResponse(session))
}

func (h *ChannelHandler) SendWebMessage(c *gin.Context) {
	claims, ok := getVisitorClaims(c)
	if !ok {
		return
	}
	conversationID, ok := validateVisitorConversation(c, claims)
	if !ok {
		return
	}
	tenantID, _ := uuid.Parse(claims.TenantID)
	channelID, _ := uuid.Parse(claims.ChannelID)
	customerID, _ := uuid.Parse(claims.CustomerID)

	limitRequestBody(c, 64*1024)
	var req contract.VisitorMessageRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "content is required", http.StatusBadRequest))
		return
	}
	clientMessageID := req.ClientMessageID
	if clientMessageID == nil {
		if value := strings.TrimSpace(commonhttp.Header(c, tenant.ContextHeaderIdempotencyKey)); value != "" {
			clientMessageID = &value
		}
	}

	tx, err := beginTenantTx(c.Request.Context(), infra.From(c.Request.Context()).DB, tenantID)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeDatabase, "could not start message transaction", http.StatusInternalServerError, err))
		return
	}
	tenantCtx := tenant.WithScope(c.Request.Context(), tenant.Scope{DB: tx, TenantID: tenantID})
	if !h.verifyVisitorChannel(c, tenantCtx, channelID) {
		_ = tx.Rollback().Error
		return
	}
	l := logic.NewChannelLogic(tenantCtx)
	result, err := l.SendWebMessage(channelID, conversationID, customerID, req.Content, clientMessageID)
	if err != nil {
		_ = tx.Rollback().Error
		apperrors.AbortWithError(c, err)
		return
	}
	if err := tx.Commit().Error; err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeDatabase, "could not commit visitor message", http.StatusInternalServerError, err))
		return
	}
	if result.Duplicate {
		commonhttp.OK(c, http.StatusOK, newChannelMessageItem(result.Message))
		return
	}
	commonhttp.Created(c, newChannelMessageItem(result.Message))
}

func (h *ChannelHandler) ListWebMessages(c *gin.Context) {
	claims, ok := getVisitorClaims(c)
	if !ok {
		return
	}
	conversationID, ok := validateVisitorConversation(c, claims)
	if !ok {
		return
	}
	tenantID, _ := uuid.Parse(claims.TenantID)
	channelID, _ := uuid.Parse(claims.ChannelID)
	customerID, _ := uuid.Parse(claims.CustomerID)

	after, err := strconv.ParseInt(c.DefaultQuery("afterSequence", "0"), 10, 64)
	if err != nil || after < 0 {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidCursor, "afterSequence must be a non-negative integer", http.StatusBadRequest))
		return
	}
	limit, err := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if err != nil || limit < 1 || limit > 100 {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidLimit, "limit must be between 1 and 100", http.StatusBadRequest))
		return
	}
	tx, err := beginTenantTx(c.Request.Context(), infra.From(c.Request.Context()).DB, tenantID)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeDatabase, "could not start message query", http.StatusInternalServerError, err))
		return
	}
	defer func() { _ = tx.Rollback().Error }()
	tenantCtx := tenant.WithScope(c.Request.Context(), tenant.Scope{DB: tx, TenantID: tenantID})
	if !h.verifyVisitorChannel(c, tenantCtx, channelID) {
		return
	}
	l := logic.NewChannelLogic(tenantCtx)
	list, err := l.ListWebMessages(channelID, conversationID, customerID, after, limit)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newMessageListResponse(list))
}

func (h *ChannelHandler) verifyVisitorChannel(c *gin.Context, ctx context.Context, channelID uuid.UUID) bool {
	l := logic.NewChannelLogic(ctx)

	channel, err := l.VerifyVisitorChannel(channelID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return false
	}
	if pathKey := strings.TrimSpace(c.Param("publicKey")); pathKey != "" && pathKey != channel.PublicKey {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeVisitorChannelMismatch, "visitor token does not grant access to this channel", http.StatusForbidden))
		return false
	}
	if !checkOrigin(c, []string(channel.AllowedOrigins)) {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeOriginNotAllowed, "request origin is not allowed for this channel", http.StatusForbidden))
		return false
	}
	return true
}

func getVisitorClaims(c *gin.Context) (*visitorClaims, bool) {
	value, ok := c.Get(contextVisitorClaims)
	if !ok {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidVisitorToken, "visitor identity is unavailable", http.StatusUnauthorized))
		return nil, false
	}
	claims, ok := value.(*visitorClaims)
	if !ok || claims == nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidVisitorToken, "visitor identity is invalid", http.StatusUnauthorized))
		return nil, false
	}
	return claims, true
}

func validateVisitorConversation(c *gin.Context, claims *visitorClaims) (uuid.UUID, bool) {
	pathID, err := uuid.Parse(c.Param("conversationID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidConversationId, "conversationID must be a valid UUID", http.StatusBadRequest))
		return uuid.Nil, false
	}
	claimID, err := uuid.Parse(claims.ConversationID)
	if err != nil || pathID != claimID {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeVisitorConversationMismatch, "visitor token does not grant access to this conversation", http.StatusForbidden))
		return uuid.Nil, false
	}
	return pathID, true
}

func (h *ChannelHandler) VisitorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		cfg := infra.From(c.Request.Context()).Config
		VisitorMiddleware([]byte(cfg.JWTSecret), cfg.JWTIssuer)(c)
	}
}

// VisitorMiddleware 校验访客 JWT 并把访客标识写入请求上下文。
func VisitorMiddleware(secret []byte, issuer string) gin.HandlerFunc {
	return func(c *gin.Context) {
		raw := bearerToken(commonhttp.Header(c, tenant.ContextHeaderAuthorization))
		if raw == "" {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeVisitorTokenRequired, "visitor bearer token is required", http.StatusUnauthorized))
			c.Abort()
			return
		}
		claims := &visitorClaims{}
		token, err := jwt.ParseWithClaims(raw, claims, func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, jwt.ErrSignatureInvalid
			}
			return secret, nil
		},
			jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
			jwt.WithIssuer(issuer),
			jwt.WithAudience("omnidesk-web-visitor"),
			jwt.WithExpirationRequired(),
			jwt.WithIssuedAt(),
			jwt.WithLeeway(30*time.Second),
		)
		if err != nil || token == nil || !token.Valid || claims.Type != "visitor" ||
			claims.TenantID == "" || claims.ChannelID == "" || claims.CustomerID == "" || claims.ConversationID == "" ||
			claims.ExpiresAt == nil || claims.IssuedAt == nil || claims.Subject != claims.CustomerID {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidVisitorToken, "visitor token is invalid or expired", http.StatusUnauthorized))
			c.Abort()
			return
		}
		if _, err := uuid.Parse(claims.TenantID); err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidVisitorToken, "visitor tenant claim is invalid", http.StatusUnauthorized))
			c.Abort()
			return
		}
		if _, err := uuid.Parse(claims.ChannelID); err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidVisitorToken, "visitor channel claim is invalid", http.StatusUnauthorized))
			c.Abort()
			return
		}
		if _, err := uuid.Parse(claims.CustomerID); err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidVisitorToken, "visitor customer claim is invalid", http.StatusUnauthorized))
			c.Abort()
			return
		}
		if _, err := uuid.Parse(claims.ConversationID); err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidVisitorToken, "visitor conversation claim is invalid", http.StatusUnauthorized))
			c.Abort()
			return
		}
		c.Set(contextVisitorClaims, claims)
		// Expose validated visitor identity to adjacent modules (for example,
		// attachment storage) without exporting the JWT claims implementation.
		c.Set(tenant.ContextVisitorTenantID, claims.TenantID)
		c.Set(tenant.ContextVisitorChannelID, claims.ChannelID)
		c.Set(tenant.ContextVisitorCustomerID, claims.CustomerID)
		c.Set(tenant.ContextVisitorConversationID, claims.ConversationID)
		c.Next()
	}
}

func (h *ChannelHandler) APIKeyMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		in := infra.From(c.Request.Context())
		l := logic.NewChannelLogic(c.Request.Context())

		raw := bearerToken(commonhttp.Header(c, tenant.ContextHeaderAuthorization))
		if !strings.HasPrefix(raw, "odk_") || len(raw) < 40 {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeApiKeyRequired, "valid API key bearer token is required", http.StatusUnauthorized))
			c.Abort()
			return
		}
		key, err := l.ResolveAPIKeyForMiddleware(in.DB, raw)
		if err != nil {
			apperrors.AbortWithError(c, err)
			c.Abort()
			return
		}
		c.Set(tenant.ContextTenantIDKey, key.TenantID.String())
		c.Set(contextAPIKeyID, key.APIKeyID.String())
		c.Set(contextAPIKeyScopes, []string(key.Scopes))
		l.TouchAPIKey(in.DB, key.APIKeyID)
		c.Next()
	}
}

func (h *ChannelHandler) APIKeyRateLimit(limit int, window time.Duration) gin.HandlerFunc {
	return func(c *gin.Context) {
		in := infra.From(c.Request.Context())
		if in.Redis == nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeRateLimitUnavailable, "API channel protection is temporarily unavailable", http.StatusServiceUnavailable))
			c.Abort()
			return
		}
		keyID := c.GetString(contextAPIKeyID)
		if keyID == "" {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidApiKey, "API key context is missing", http.StatusUnauthorized))
			c.Abort()
			return
		}
		key := "rate:channel:api-key:" + keyID
		script := redis.NewScript(`
			local n = redis.call("INCR", KEYS[1])
			if n == 1 then redis.call("EXPIRE", KEYS[1], ARGV[1]) end
			return n
		`)
		count, err := script.Run(c.Request.Context(), in.Redis, []string{key}, int(window.Seconds())).Int()
		if err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeRateLimitUnavailable, "API channel protection is temporarily unavailable", http.StatusServiceUnavailable))
			c.Abort()
			return
		}
		if count > limit {
			c.Header("Retry-After", strconv.Itoa(int(window.Seconds())))
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeRateLimited, "API key request limit exceeded", http.StatusTooManyRequests))
			c.Abort()
			return
		}
		c.Next()
	}
}

func (h *ChannelHandler) PublicRateLimit(limit int, window time.Duration, keyKind string) gin.HandlerFunc {
	return func(c *gin.Context) {
		in := infra.From(c.Request.Context())
		if in.Redis == nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeRateLimitUnavailable, "public channel protection is temporarily unavailable", http.StatusServiceUnavailable))
			c.Abort()
			return
		}
		identity := remoteIP(c)
		if strings.HasPrefix(keyKind, "visitor") {
			claims, ok := getVisitorClaims(c)
			if !ok {
				c.Abort()
				return
			}
			identity = claims.CustomerID
		}
		key := "rate:channel:" + keyKind + ":" + c.Param("publicKey") + ":" + identity
		script := redis.NewScript(`
			local n = redis.call("INCR", KEYS[1])
			if n == 1 then redis.call("EXPIRE", KEYS[1], ARGV[1]) end
			return n
		`)
		count, err := script.Run(c.Request.Context(), in.Redis, []string{key}, int(window.Seconds())).Int()
		if err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeRateLimitUnavailable, "public channel protection is temporarily unavailable", http.StatusServiceUnavailable))
			c.Abort()
			return
		}
		if count > limit {
			c.Header("Retry-After", strconv.Itoa(int(window.Seconds())))
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeRateLimited, "too many requests; retry later", http.StatusTooManyRequests))
			c.Abort()
			return
		}
		c.Next()
	}
}

// RequireAPIKeyScope 要求 API Key 具备指定 scope，否则返回 403。
func RequireAPIKeyScope(scope string) gin.HandlerFunc {
	return func(c *gin.Context) {
		scopes, _ := c.Get(contextAPIKeyScopes)
		values, _ := scopes.([]string)
		for _, value := range values {
			if value == scope {
				c.Next()
				return
			}
		}
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeApiKeyScopeDenied, "API key does not have the required scope", http.StatusForbidden))
		c.Abort()
	}
}

func bearerToken(header string) string {
	scheme, token, ok := strings.Cut(strings.TrimSpace(header), " ")
	if !ok || !strings.EqualFold(scheme, "Bearer") {
		return ""
	}
	return strings.TrimSpace(token)
}

func checkOrigin(c *gin.Context, origins []string) bool {
	// Browsers commonly omit the Origin header on same-origin GET requests.
	// In that case, use the Referer URL's origin as a fallback. Never use this
	// fallback for writes or preflight requests, and never trust an arbitrary
	// Host header supplied by the client.
	originHeader := strings.TrimSpace(commonhttp.Header(c, tenant.ContextHeaderOrigin))
	origin := originHeader
	if origin == "" {
		if c.Request.Method != http.MethodGet && c.Request.Method != http.MethodHead {
			return false
		}
		referer, err := url.Parse(strings.TrimSpace(commonhttp.Header(c, tenant.ContextHeaderReferer)))
		if err != nil || referer == nil || referer.Host == "" || referer.User != nil ||
			(referer.Scheme != "http" && referer.Scheme != "https") {
			return false
		}
		origin = referer.Scheme + "://" + referer.Host
	}

	parsedOrigin, err := url.Parse(origin)
	if err != nil || parsedOrigin == nil || parsedOrigin.Host == "" || parsedOrigin.User != nil ||
		(parsedOrigin.Scheme != "http" && parsedOrigin.Scheme != "https") ||
		(parsedOrigin.Path != "" && parsedOrigin.Path != "/") || parsedOrigin.RawQuery != "" || parsedOrigin.Fragment != "" {
		return false
	}
	normalizedOrigin := strings.ToLower(parsedOrigin.Scheme + "://" + parsedOrigin.Host)

	for _, allowed := range origins {
		if allowed == "*" {
			if originHeader != "" {
				c.Header("Access-Control-Allow-Origin", "*")
				c.Header("Vary", "Origin")
			}
			return true
		}
		if strings.EqualFold(strings.TrimRight(strings.TrimSpace(allowed), "/"), normalizedOrigin) {
			// Same-origin requests do not need CORS response headers. Emit them
			// only when the browser actually supplied an Origin header.
			if originHeader != "" {
				c.Header("Access-Control-Allow-Origin", normalizedOrigin)
				c.Header("Vary", "Origin")
				c.Header("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
				c.Header("Access-Control-Allow-Headers", "Authorization, Content-Type, Idempotency-Key")
				c.Header("Access-Control-Max-Age", "600")
			}
			return true
		}
	}
	return false
}

func remoteIP(c *gin.Context) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(c.Request.RemoteAddr))
	if err == nil && host != "" {
		return host
	}
	return strings.TrimSpace(c.Request.RemoteAddr)
}

func limitRequestBody(c *gin.Context, maxBytes int64) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
}

const (
	contextVisitorClaims = "channel_visitor_claims"
	contextAPIKeyID      = "channel_api_key_id"
	contextAPIKeyScopes  = "channel_api_key_scopes"
)

type visitorClaims struct {
	Type           string `json:"typ"`
	TenantID       string `json:"tid"`
	ChannelID      string `json:"cid"`
	CustomerID     string `json:"customer_id"`
	ConversationID string `json:"conversation_id"`
	jwt.RegisteredClaims
}

func newChannelMessageItem(message model.MessageModel) contract.ChannelMessageItem {
	return contract.ChannelMessageItem{
		ID: message.ID, ConversationID: message.ConversationID,
		SenderType: message.SenderType, MessageType: message.MessageType,
		Content: message.Content, SequenceNo: message.SequenceNo,
		Status: message.Status, ClientMessageID: message.ClientMessageID,
		CreatedAt: message.CreatedAt,
	}
}

func newChannelMessageItems(messages []model.MessageModel) []contract.ChannelMessageItem {
	items := make([]contract.ChannelMessageItem, 0, len(messages))
	for _, message := range messages {
		items = append(items, newChannelMessageItem(message))
	}
	return items
}

func newVisitorSessionResponse(session contract.ChannelVisitorSession) contract.VisitorSessionResponse {
	return contract.VisitorSessionResponse{
		VisitorID: session.VisitorID, CustomerID: session.CustomerID,
		ConversationID: session.ConversationID, AccessToken: session.AccessToken,
		TokenType: session.TokenType, ExpiresAt: session.ExpiresAt,
	}
}

func newAPIKeyCreatedResponse(key contract.ChannelAPIKeyCreated) contract.ApiKeyCreatedResponse {
	return contract.ApiKeyCreatedResponse{
		ID: key.ID, Name: key.Name, KeyPrefix: key.KeyPrefix, Scopes: key.Scopes,
		ExpiresAt: key.ExpiresAt, CreatedAt: key.CreatedAt, APIKey: key.APIKey,
	}
}

func newAPIKeyListItemResponses(items []contract.ChannelAPIKeyListItem) []contract.ApiKeyListItemResponse {
	out := make([]contract.ApiKeyListItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, contract.ApiKeyListItemResponse{
			ID: item.ID, Name: item.Name, KeyPrefix: item.KeyPrefix, Scopes: item.Scopes,
			LastUsedAt: item.LastUsedAt, ExpiresAt: item.ExpiresAt,
			RevokedAt: item.RevokedAt, CreatedAt: item.CreatedAt,
		})
	}
	return out
}

func newMessageListResponse(list contract.ChannelMessageList) contract.MessageListResponse {
	return contract.MessageListResponse{
		Items:             newChannelMessageItems(list.Items),
		NextAfterSequence: list.NextAfterSequence,
		HasMore:           list.HasMore,
	}
}

func newAPIIngestResponse(result contract.ChannelIngestResult) contract.ApiIngestResponse {
	return contract.ApiIngestResponse{
		CustomerID: result.CustomerID, ConversationID: result.ConversationID,
		Message: newChannelMessageItem(result.Message),
	}
}

func newAPIIngestDuplicateResponse(result contract.ChannelIngestResult) contract.ApiIngestDuplicateResponse {
	return contract.ApiIngestDuplicateResponse{
		CustomerID: result.CustomerID, ConversationID: result.ConversationID,
		Message: newChannelMessageItem(result.Message), Duplicate: true,
	}
}
