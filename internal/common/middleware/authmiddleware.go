package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// AuthMiddleware 是 JWT 鉴权中间件，本身不持有任何依赖。
type AuthMiddleware struct{}

// NewAuthMiddleware 构造无依赖的认证中间件；Logic 按请求从 context 创建。
func NewAuthMiddleware() *AuthMiddleware {
	return &AuthMiddleware{}
}

// Handle 返回 gin 中间件；验签成功后把用户与租户 ID 写入请求上下文。
func (m *AuthMiddleware) Handle() gin.HandlerFunc {
	return func(c *gin.Context) {
		l := logic.NewAuthLogic(c.Request.Context())
		header := strings.TrimSpace(commonhttp.Header(c, tenant.ContextHeaderAuthorization))
		scheme, raw, ok := strings.Cut(header, " ")
		if !ok || !strings.EqualFold(scheme, "Bearer") || strings.TrimSpace(raw) == "" {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeUnauthorized, "missing bearer token", http.StatusUnauthorized))
			return
		}

		identity, err := l.VerifyAccessToken(strings.TrimSpace(raw))
		if err != nil {
			apperrors.AbortWithError(c, err)
			return
		}

		if err := l.CheckAccount(identity); err != nil {
			apperrors.AbortWithError(c, err)
			return
		}

		c.Set(tenant.ContextUserIDKey, identity.UserID.String())
		c.Set(tenant.ContextTenantIDKey, identity.TenantID.String())
		if identity.AccountID != uuid.Nil {
			c.Set(tenant.ContextAccountIDKey, identity.AccountID.String())
		}
		c.Next()
	}
}
