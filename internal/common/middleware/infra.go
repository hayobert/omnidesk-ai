package middleware

import (
	"github.com/gin-gonic/gin"
	"github.com/hayobert/omnidesk-ai/internal/common/infra"
)

// Infra injects process-level dependencies into request context.
func Infra(in infra.Infra) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Request = c.Request.WithContext(infra.With(c.Request.Context(), in))
		c.Next()
	}
}
