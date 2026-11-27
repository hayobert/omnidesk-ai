package middleware

import (
	nethttp "net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"gorm.io/gorm"
)

// Middleware starts a transaction and sets app.tenant_id with SET LOCAL semantics.
// The setting is transaction-scoped, so it cannot leak through the connection pool.
func Tenant(db *gorm.DB) gin.HandlerFunc {
	return func(c *gin.Context) {
		rawTenantID := c.GetString(tenant.ContextTenantIDKey)
		tenantID, err := uuid.Parse(rawTenantID)
		if err != nil {
			commonhttp.Error(c, nethttp.StatusUnauthorized, "INVALID_TENANT_CONTEXT", "tenant context is missing or invalid")
			c.Abort()
			return
		}

		tx := db.WithContext(c.Request.Context()).Begin()
		if tx.Error != nil {
			commonhttp.Error(c, nethttp.StatusInternalServerError, "DATABASE_ERROR", "could not start tenant transaction")
			c.Abort()
			return
		}

		if err := tx.Exec("SELECT set_config('app.tenant_id', ?, true)", tenantID.String()).Error; err != nil {
			_ = tx.Rollback().Error
			commonhttp.Error(c, nethttp.StatusInternalServerError, "TENANT_CONTEXT_ERROR", "could not establish tenant context")
			c.Abort()
			return
		}

		// go-zero 风格：每请求作用域放进 context，handler / logic 只依赖 ctx。
		userID, _ := uuid.Parse(c.GetString(tenant.ContextUserIDKey))
		ctx := tenant.WithScope(c.Request.Context(), tenant.Scope{
			DB: tx, TenantID: tenantID, UserID: userID, HasUser: userID != uuid.Nil,
		})
		c.Request = c.Request.WithContext(ctx)

		// 保留 gin context 中的 tx，供仍直接读取的中间件/入口使用。
		c.Set(tenant.ContextDBKey, tx)

		// Hold the response until the transaction resolves, so a commit failure
		// can be reported to the client instead of being silently logged.
		buffered := newBufferedResponseWriter(c.Writer)
		c.Writer = buffered
		c.Next()

		// Do not commit writes when the handler returned an HTTP error.
		if buffered.Status() >= nethttp.StatusBadRequest || c.IsAborted() {
			buffered.release()
			_ = tx.Rollback().Error
			return
		}
		if err := tx.Commit().Error; err != nil {
			_ = c.Error(err)
			// A streamed response is already on the wire and cannot be replaced.
			if buffered.stream {
				return
			}
			buffered.reset()
			commonhttp.Error(c, nethttp.StatusInternalServerError, "DATABASE_ERROR", "could not commit transaction")
			buffered.release()
			return
		}
		buffered.release()
	}
}

// DB returns the tenant-scoped transaction installed by Middleware.
// Business handlers must use this handle instead of the root database handle.
func DB(c *gin.Context) (*gorm.DB, bool) {
	value, ok := c.Get(tenant.ContextDBKey)
	if !ok {
		return nil, false
	}
	tx, ok := value.(*gorm.DB)
	return tx, ok && tx != nil
}
