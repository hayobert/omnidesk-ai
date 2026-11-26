// Package middleware 提供 HTTP 公共中间件。
package middleware

import (
	"log"
	"runtime/debug"
	"time"

	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"

	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

// RequestID 从请求头读取或生成 request_id，并写入上下文与响应头。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := commonhttp.Header(c, tenant.ContextHeaderXRequestID)
		if id == "" || len(id) > 128 {
			id = uuid.NewString()
		}
		c.Set(tenant.ContextRequestIDKey, id)
		c.Header("X-Request-ID", id)
		c.Next()
	}
}

// AccessLog 记录每个 HTTP 请求的方法、路径、状态与耗时。
func AccessLog(log *zap.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		log.Info("http_request",
			zap.String("request_id", c.GetString(tenant.ContextRequestIDKey)),
			zap.String("method", c.Request.Method),
			zap.String("path", c.Request.URL.Path),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", time.Since(start)),
			zap.String("client_ip", c.ClientIP()),
		)
	}
}

// recoveryEnvelope converts panics into the same API response envelope.
func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if recovered := recover(); recovered != nil {
				log.Printf("http panic trace_id=%s panic=%v\n%s", c.GetString(tenant.ContextRequestIDKey), recovered, debug.Stack())
				if !c.Writer.Written() {
					apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInternal, apperrors.MessageFor(apperrors.CodeInternal), 500))
				}
				c.Abort()
			}
		}()
		c.Next()
	}
}
