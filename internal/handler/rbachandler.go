// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"gorm.io/gorm"
)

// RBACHandler 是 rbac 模块的 HTTP 层，负责请求解析与响应封装。
type RBACHandler struct{}

// NewRBACHandler 构造 rbac 模块的 RBACHandler。
func NewRBACHandler() *RBACHandler {
	return &RBACHandler{}
}

func (h *RBACHandler) ListRoles(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	roles, err := l.ListRoles()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, roles)
}

func (h *RBACHandler) ListPermissions(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	permissions, err := l.ListPermissions()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, permissions)
}

func (h *RBACHandler) MyPermissions(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	userID, ok := commonhttp.CurrentUserID(c, apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	codes, err := l.MyPermissions(userID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.PermissionsResponse{PermissionCodes: codes})
}

func (h *RBACHandler) CreateRole(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c, apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	var req contract.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "code and name are required", http.StatusBadRequest))
		return
	}
	role, err := l.CreateRole(actorID, req.Code, req.Name, req.Description, commonhttp.AuditRequest(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, role)
}

func (h *RBACHandler) UpdateRole(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c, apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	roleID, ok := commonhttp.PathUUID(c, "roleID", "INVALID_ROLE_ID", "role ID is invalid")
	if !ok {
		return
	}
	var req contract.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "name is required", http.StatusBadRequest))
		return
	}
	role, err := l.UpdateRole(actorID, roleID, req.Name, req.Description, commonhttp.AuditRequest(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, role)
}

func (h *RBACHandler) GetRolePermissions(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	roleID, ok := commonhttp.PathUUID(c, "roleID", "INVALID_ROLE_ID", "role ID is invalid")
	if !ok {
		return
	}
	role, codes, err := l.GetRolePermissions(roleID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.RolePermissionsResponse{Role: role, PermissionCodes: codes})
}

func (h *RBACHandler) UpdateRolePermissions(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c, apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	roleID, ok := commonhttp.PathUUID(c, "roleID", "INVALID_ROLE_ID", "role ID is invalid")
	if !ok {
		return
	}
	var req contract.UpdateRolePermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "permission_codes must be an array", http.StatusBadRequest))
		return
	}
	codes, err := l.UpdateRolePermissions(actorID, roleID, req.PermissionCodes, commonhttp.AuditRequest(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.UpdatedRolePermissionsResponse{RoleID: roleID, PermissionCodes: codes})
}

func (h *RBACHandler) DeleteRole(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c, apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	roleID, ok := commonhttp.PathUUID(c, "roleID", "INVALID_ROLE_ID", "role ID is invalid")
	if !ok {
		return
	}
	if err := l.DeleteRole(actorID, roleID, commonhttp.AuditRequest(c)); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, nil)
}

func (h *RBACHandler) GetMemberRoles(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	memberID, ok := commonhttp.PathUUID(c, "memberID", apperrors.CodeInvalidMemberId, "member ID is invalid")
	if !ok {
		return
	}
	roles, err := l.GetMemberRoles(memberID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.MemberRolesResponse{MemberID: memberID, Roles: roles})
}

func (h *RBACHandler) UpdateMemberRoles(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c, apperrors.CodeUnauthorized, "invalid user context")
	if !ok {
		return
	}
	memberID, ok := commonhttp.PathUUID(c, "memberID", apperrors.CodeInvalidMemberId, "member ID is invalid")
	if !ok {
		return
	}
	var req contract.UpdateMemberRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "role_ids must be an array", http.StatusBadRequest))
		return
	}
	roleIDs, err := l.UpdateMemberRoles(actorID, memberID, req.RoleIDs, commonhttp.AuditRequest(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.UpdatedMemberRolesResponse{MemberID: memberID, RoleIDs: roleIDs})
}

// RequirePermission 校验当前请求是否拥有指定权限（使用请求级租户事务）。
func RequirePermission(permissionCode string) gin.HandlerFunc {
	return NewRBACHandler().RequirePermission(permissionCode)
}

// RequirePermission 校验当前请求是否拥有指定权限（使用请求级租户事务）。
func (h *RBACHandler) RequirePermission(permissionCode string) gin.HandlerFunc {
	return func(c *gin.Context) {
		l := logic.NewRBACLogic(c.Request.Context())

		userID, err := uuid.Parse(c.GetString(tenant.ContextUserIDKey))
		if err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidIdentity, "user identity is invalid", http.StatusUnauthorized))
			return
		}
		permissions, err := l.PermissionSet(userID)
		if err != nil {
			apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodePermissionCheckFailed, "could not verify permission", http.StatusInternalServerError, err))
			return
		}
		if _, allowed := permissions[permissionCode]; !allowed {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeForbidden, "insufficient permission", http.StatusForbidden))
			return
		}
		c.Next()
	}
}

// RequirePermissionWithDB 在短事务中校验权限，适用于 SSE/WebSocket 长连接。
func RequirePermissionWithDB(db *gorm.DB, permissionCode string) gin.HandlerFunc {
	return NewRBACHandler().RequirePermissionWithDB(db, permissionCode)
}

// RequirePermissionWithDB 在短事务中校验权限，适用于 SSE/WebSocket 长连接。
func (h *RBACHandler) RequirePermissionWithDB(db *gorm.DB, permissionCode string) gin.HandlerFunc {
	return func(c *gin.Context) {
		userID, err := uuid.Parse(c.GetString(tenant.ContextUserIDKey))
		if err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidIdentity, "user identity is invalid", http.StatusUnauthorized))
			return
		}
		tenantID, err := uuid.Parse(c.GetString(tenant.ContextTenantIDKey))
		if err != nil {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidTenant, "tenant identity is invalid", http.StatusUnauthorized))
			return
		}
		tx := db.WithContext(c.Request.Context()).Begin()
		if tx.Error != nil {
			apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeDatabase, "could not verify permission", http.StatusInternalServerError, tx.Error))
			return
		}
		if err := tenant.SetContext(tx, tenantID); err != nil {
			_ = tx.Rollback().Error
			apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeTenantContextError, "could not establish tenant context", http.StatusInternalServerError, err))
			return
		}
		tenantCtx := tenant.WithScope(c.Request.Context(), tenant.Scope{DB: tx, TenantID: tenantID})
		l := logic.NewRBACLogic(tenantCtx)
		permissions, err := l.PermissionSet(userID)
		_ = tx.Rollback().Error
		if err != nil {
			apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodePermissionCheckFailed, "could not verify permission", http.StatusInternalServerError, err))
			return
		}
		if _, allowed := permissions[permissionCode]; !allowed {
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeForbidden, "insufficient permission", http.StatusForbidden))
			return
		}
		c.Next()
	}
}
