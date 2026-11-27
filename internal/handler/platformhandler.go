// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"crypto/subtle"
	"net"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/hayobert/omnidesk-ai/internal/common/tenant"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// ContextActor 保存平台管理员身份，供 UpdateTenant 记录审计信息。
const ContextActor = "platform_actor"

// PlatformHandler 是 platform 模块的 HTTP 层，负责请求解析与响应封装。
type PlatformHandler struct{}

// NewPlatformHandler 构造 platform 模块的 PlatformHandler。
func NewPlatformHandler() *PlatformHandler { return &PlatformHandler{} }

// AdminMiddleware protects global cross-tenant operations with a dedicated
// platform key. It is deliberately separate from tenant JWT/RBAC permissions.
func AdminMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		expected := strings.TrimSpace(os.Getenv("PLATFORM_ADMIN_API_KEY"))
		provided := strings.TrimSpace(commonhttp.Header(c, tenant.ContextHeaderXPlatformAdminKey))
		if len(expected) < 32 || len(provided) != len(expected) ||
			subtle.ConstantTimeCompare([]byte(provided), []byte(expected)) != 1 {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodePlatformAdminUnauthorized, "valid platform administrator key is required", http.StatusUnauthorized))
			c.Abort()
			return
		}
		c.Set(ContextActor, "platform-admin")
		c.Next()
	}
}

func (h *PlatformHandler) Overview(c *gin.Context) {
	l := logic.NewPlatformLogic(c.Request.Context())

	out, err := l.Overview(infra.From(c.Request.Context()).DB)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *PlatformHandler) ListTenants(c *gin.Context) {
	l := logic.NewPlatformLogic(c.Request.Context())

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := strconv.Atoi(c.DefaultQuery("page_size", "25"))
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 25
	}
	if size > 100 {
		size = 100
	}
	rows, total, err := l.ListTenants(infra.From(c.Request.Context()).DB, strings.TrimSpace(c.Query("q")), strings.TrimSpace(c.Query("status")), page, size)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Page(c, newTenantRowResponses(rows), page, size, total)
}

func (h *PlatformHandler) UpdateTenant(c *gin.Context) {
	l := logic.NewPlatformLogic(c.Request.Context())

	id, err := uuid.Parse(c.Param("tenantID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodeInvalidTenantId, "tenant id is invalid", http.StatusBadRequest, err))
		return
	}
	var in contract.UpdateTenantRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodeInvalidRequest, "status and plan_code are required", http.StatusBadRequest, err))
		return
	}
	ip := net.ParseIP(c.ClientIP())
	ipText := ""
	if ip != nil {
		ipText = ip.String()
	}
	out, err := l.UpdateTenant(infra.From(c.Request.Context()).DB, id, strings.TrimSpace(in.Status), strings.TrimSpace(in.PlanCode), c.GetString(ContextActor), ipText, c.Request.UserAgent())
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *PlatformHandler) ListPlans(c *gin.Context) {
	l := logic.NewPlatformLogic(c.Request.Context())

	out, err := l.ListPlans(infra.From(c.Request.Context()).DB)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *PlatformHandler) TenantUsage(c *gin.Context) {
	l := logic.NewPlatformLogic(c.Request.Context())

	id, err := uuid.Parse(c.Param("tenantID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodeInvalidTenantId, "tenant id is invalid", http.StatusBadRequest, err))
		return
	}
	out, err := l.TenantUsage(infra.From(c.Request.Context()).DB, id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func (h *PlatformHandler) Audit(c *gin.Context) {
	l := logic.NewPlatformLogic(c.Request.Context())

	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))
	if limit < 1 {
		limit = 50
	}
	if limit > 200 {
		limit = 200
	}
	out, err := l.Audit(infra.From(c.Request.Context()).DB, limit)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, out)
}

func newTenantRowResponses(rows []contract.PlatformTenantRow) []contract.TenantRowResponse {
	out := make([]contract.TenantRowResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.TenantRowResponse{
			ID:                 row.ID,
			Name:               row.Name,
			Slug:               row.Slug,
			Status:             row.Status,
			PlanCode:           row.PlanCode,
			CreatedAt:          row.CreatedAt,
			UsersCount:         row.UsersCount,
			CustomersCount:     row.CustomersCount,
			ConversationsCount: row.ConversationsCount,
		})
	}
	return out
}
