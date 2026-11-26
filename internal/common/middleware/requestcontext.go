package middleware

import (
	"strings"

	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"

	"github.com/gin-gonic/gin"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
)

// RequestContext 将常用请求头/公共参数写入 gin context，业务层通过 tenant.Context* 常量读取。
func RequestContext() gin.HandlerFunc {
	return func(c *gin.Context) {
		set := func(key, value string) {
			c.Set(key, strings.TrimSpace(value))
		}
		set(tenant.ContextHeaderAuthorization, commonhttp.RequestHeader(c, tenant.ContextHeaderAuthorization))
		set(tenant.ContextHeaderUserAgent, commonhttp.RequestHeader(c, tenant.ContextHeaderUserAgent))
		set(tenant.ContextHeaderXRequestID, commonhttp.RequestHeader(c, tenant.ContextHeaderXRequestID))
		set(tenant.ContextHeaderXRealIP, commonhttp.RequestHeader(c, tenant.ContextHeaderXRealIP))
		set(tenant.ContextHeaderXForwardedProto, commonhttp.RequestHeader(c, tenant.ContextHeaderXForwardedProto))
		set(tenant.ContextHeaderOrigin, commonhttp.RequestHeader(c, tenant.ContextHeaderOrigin))
		set(tenant.ContextHeaderReferer, commonhttp.RequestHeader(c, tenant.ContextHeaderReferer))
		set(tenant.ContextHeaderIdempotencyKey, commonhttp.RequestHeader(c, tenant.ContextHeaderIdempotencyKey))
		set(tenant.ContextHeaderLastEventID, commonhttp.RequestHeader(c, tenant.ContextHeaderLastEventID))
		set(tenant.ContextHeaderXPlatformAdminKey, commonhttp.RequestHeader(c, tenant.ContextHeaderXPlatformAdminKey))
		set(tenant.ContextHeaderXHubSignature256, commonhttp.RequestHeader(c, tenant.ContextHeaderXHubSignature256))
		set(tenant.ContextHeaderXTelegramBotAPISecret, commonhttp.RequestHeader(c, tenant.ContextHeaderXTelegramBotAPISecret))
		c.Next()
	}
}
