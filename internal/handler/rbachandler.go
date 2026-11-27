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
	"github.com/hayobert/omnidesk-ai/internal/model"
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

	userID, ok := commonhttp.CurrentUserID(c)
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

	actorID, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	var req contract.CreateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "code and name are required", http.StatusBadRequest))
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

	actorID, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	roleID, ok := commonhttp.PathUUID(c, "roleID", "INVALID_ROLE_ID", "role ID is invalid")
	if !ok {
		return
	}
	var req contract.UpdateRoleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "name is required", http.StatusBadRequest))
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
	commonhttp.OK(c, http.StatusOK, contract.RolePermissionsResponse{Role: model.ToAPIRole(role), PermissionCodes: codes})
}

func (h *RBACHandler) UpdateRolePermissions(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	roleID, ok := commonhttp.PathUUID(c, "roleID", "INVALID_ROLE_ID", "role ID is invalid")
	if !ok {
		return
	}
	var req contract.UpdateRolePermissionsRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "permission_codes must be an array", http.StatusBadRequest))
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

	actorID, ok := commonhttp.CurrentUserID(c)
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
	commonhttp.OK(c, http.StatusOK, contract.MemberRolesResponse{MemberID: memberID, Roles: model.ToAPIRoles(roles)})
}

func (h *RBACHandler) UpdateMemberRoles(c *gin.Context) {
	l := logic.NewRBACLogic(c.Request.Context())

	actorID, ok := commonhttp.CurrentUserID(c)
	if !ok {
		return
	}
	memberID, ok := commonhttp.PathUUID(c, "memberID", apperrors.CodeInvalidMemberId, "member ID is invalid")
	if !ok {
		return
	}
	var req contract.UpdateMemberRolesRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "role_ids must be an array", http.StatusBadRequest))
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

		userID, ok := commonhttp.CurrentUserID(c)
		if !ok {
			return
		}
		permissions, err := l.PermissionSet(userID)
		if err != nil {
			apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodePermissionCheckFailed, "could not verify permission", http.StatusInternalServerError, err))
			return
		}
		if _, allowed := permissions[permissionCode]; !allowed {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeForbidden, "insufficient permission", http.StatusForbidden))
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
		userID, ok := commonhttp.CurrentUserID(c)
		if !ok {
			return
		}
		tenantID, err := uuid.Parse(c.GetString(tenant.ContextTenantIDKey))
		if err != nil {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidTenant, "tenant identity is invalid", http.StatusUnauthorized))
			return
		}
		allowed, err := logic.HasPermissionInTx(c.Request.Context(), db, tenantID, userID, permissionCode)
		if err != nil {
			apperrors.AbortWithError(c, err)
			return
		}
		if !allowed {
			apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeForbidden, "insufficient permission", http.StatusForbidden))
			return
		}
		c.Next()
	}
}
