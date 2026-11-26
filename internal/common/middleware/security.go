package middleware

import (
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/tenant"

	"github.com/gin-gonic/gin"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/ratelimit"
)

// SecurityHeaders 写入通用安全响应头。
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")
		c.Header("X-Frame-Options", "DENY")
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin")
		c.Header("Permissions-Policy", "camera=(), microphone=(), geolocation=()")
		c.Header("Cross-Origin-Opener-Policy", "same-origin")
		c.Header("X-Permitted-Cross-Domain-Policies", "none")
		if c.Request.TLS != nil || commonhttp.Header(c, tenant.ContextHeaderXForwardedProto) == "https" {
			c.Header("Strict-Transport-Security", "max-age=31536000; includeSubDomains")
		}
		c.Next()
	}
}

// RateLimit 按客户端 IP 施加固定窗口限流。
func RateLimit(limit int, window time.Duration) gin.HandlerFunc {
	limiter := ratelimit.NewFixedWindow(limit, window, 0)
	return func(c *gin.Context) {
		key := c.ClientIP()
		// The Compose web gateway overwrites X-Real-IP with the TCP peer address.
		// The API port is loopback-bound by default; do not expose it directly when
		// relying on this proxy-provided value.
		if forwarded := net.ParseIP(strings.TrimSpace(commonhttp.Header(c, tenant.ContextHeaderXRealIP))); forwarded != nil {
			key = forwarded.String()
		}
		allowed, remaining, reset := limiter.Allow(key, time.Now())

		c.Header("X-RateLimit-Limit", strconv.Itoa(limit))
		c.Header("X-RateLimit-Remaining", strconv.Itoa(remaining))
		if !allowed {
			if reset < 1 {
				reset = 1
			}
			c.Header("Retry-After", strconv.Itoa(reset))
			commonhttp.Error(c, http.StatusTooManyRequests, "RATE_LIMITED", "too many requests; please try again later")
			c.Abort()
			return
		}
		c.Next()
	}
}
