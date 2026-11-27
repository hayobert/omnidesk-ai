// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/infra"
	"github.com/hayobert/omnidesk-ai/internal/common/ratelimit"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
)

func (h *ChannelHandler) WebOriginGuard() gin.HandlerFunc {
	return func(c *gin.Context) {
		l := logic.NewChannelLogic(c.Request.Context())

		channel, err := l.ResolvePublicChannel(infra.From(c.Request.Context()).DB, c.Param("publicKey"))
		if err != nil {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeChannelUnavailable, "web channel is unavailable", http.StatusForbidden))
			c.Abort()
			return
		}
		if !checkOrigin(c, []string(channel.AllowedOrigins)) {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeOriginNotAllowed, "request origin is not allowed for this channel", http.StatusForbidden))
			c.Abort()
			return
		}
		c.Next()
	}
}

// verifyVisitorChannelRequest 只校验请求级约束；渠道与本租户归属由 logic 在 RLS 事务内解析。
func verifyVisitorChannelRequest(c *gin.Context, channel model.ChannelModel) error {
	if pathKey := strings.TrimSpace(c.Param("publicKey")); pathKey != "" && pathKey != channel.PublicKey {
		return apperrors.NewPublic(apperrors.CodeVisitorChannelMismatch, "visitor token does not grant access to this channel", http.StatusForbidden)
	}
	if !checkOrigin(c, []string(channel.AllowedOrigins)) {
		return apperrors.NewPublic(apperrors.CodeOriginNotAllowed, "request origin is not allowed for this channel", http.StatusForbidden)
	}
	return nil
}

func getVisitorClaims(c *gin.Context) (*visitorClaims, bool) {
	value, ok := c.Get(contextVisitorClaims)
	if !ok {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor identity is unavailable", http.StatusUnauthorized))
		return nil, false
	}
	claims, ok := value.(*visitorClaims)
	if !ok || claims == nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor identity is invalid", http.StatusUnauthorized))
		return nil, false
	}
	return claims, true
}

func validateVisitorConversation(c *gin.Context, claims *visitorClaims) (uuid.UUID, bool) {
	pathID, err := uuid.Parse(c.Param("conversationID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidConversationId, "conversationID must be a valid UUID", http.StatusBadRequest))
		return uuid.Nil, false
	}
	claimID, err := uuid.Parse(claims.ConversationID)
	if err != nil || pathID != claimID {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeVisitorConversationMismatch, "visitor token does not grant access to this conversation", http.StatusForbidden))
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
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeVisitorTokenRequired, "visitor bearer token is required", http.StatusUnauthorized))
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
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor token is invalid or expired", http.StatusUnauthorized))
			c.Abort()
			return
		}
		if _, err := uuid.Parse(claims.TenantID); err != nil {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor tenant claim is invalid", http.StatusUnauthorized))
			c.Abort()
			return
		}
		if _, err := uuid.Parse(claims.ChannelID); err != nil {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor channel claim is invalid", http.StatusUnauthorized))
			c.Abort()
			return
		}
		if _, err := uuid.Parse(claims.CustomerID); err != nil {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor customer claim is invalid", http.StatusUnauthorized))
			c.Abort()
			return
		}
		if _, err := uuid.Parse(claims.ConversationID); err != nil {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidVisitorToken, "visitor conversation claim is invalid", http.StatusUnauthorized))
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
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeApiKeyRequired, "valid API key bearer token is required", http.StatusUnauthorized))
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
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeRateLimitUnavailable, "API channel protection is temporarily unavailable", http.StatusServiceUnavailable))
			c.Abort()
			return
		}
		keyID := c.GetString(contextAPIKeyID)
		if keyID == "" {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidApiKey, "API key context is missing", http.StatusUnauthorized))
			c.Abort()
			return
		}
		key := "rate:channel:api-key:" + keyID
		allowed, remaining, resetSeconds, err := ratelimit.RedisFixedWindowAllow(c.Request.Context(), in.Redis, key, limit, window)
		if err != nil {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeRateLimitUnavailable, "API channel protection is temporarily unavailable", http.StatusServiceUnavailable))
			c.Abort()
			return
		}
		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		if !allowed {
			c.Header("Retry-After", strconv.Itoa(resetSeconds))
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeRateLimited, "API key request limit exceeded", http.StatusTooManyRequests))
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
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeRateLimitUnavailable, "public channel protection is temporarily unavailable", http.StatusServiceUnavailable))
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
		allowed, remaining, resetSeconds, err := ratelimit.RedisFixedWindowAllow(c.Request.Context(), in.Redis, key, limit, window)
		if err != nil {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeRateLimitUnavailable, "public channel protection is temporarily unavailable", http.StatusServiceUnavailable))
			c.Abort()
			return
		}
		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		if !allowed {
			c.Header("Retry-After", strconv.Itoa(resetSeconds))
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeRateLimited, "too many requests; retry later", http.StatusTooManyRequests))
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
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeApiKeyScopeDenied, "API key does not have the required scope", http.StatusForbidden))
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

const defaultVisitorTTL = 30 * 24 * time.Hour

type visitorClaims struct {
	Type           string `json:"typ"`
	TenantID       string `json:"tid"`
	ChannelID      string `json:"cid"`
	CustomerID     string `json:"customer_id"`
	ConversationID string `json:"conversation_id"`
	jwt.RegisteredClaims
}
