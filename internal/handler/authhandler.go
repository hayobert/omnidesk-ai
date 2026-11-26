// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// AuthHandler 是 auth 模块的 HTTP 层，负责请求解析与响应封装。
type AuthHandler struct{}

// NewAuthHandler 构造 auth 模块的 AuthHandler。
func NewAuthHandler() *AuthHandler { return &AuthHandler{} }

func (h *AuthHandler) Register(c *gin.Context) {
	l := logic.NewAuthLogic(c.Request.Context())

	limitJSONBody(c)
	var req contract.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest))
		return
	}
	ua, ip := requestMeta(c)
	result, err := l.Register(contract.AuthRegisterInput{
		TenantName:  req.TenantName,
		TenantSlug:  req.TenantSlug,
		Email:       req.Email,
		Password:    req.Password,
		DisplayName: req.DisplayName,
		UserAgent:   ua,
		IPAddress:   ip,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newAuthResponse(result))
}

func (h *AuthHandler) Login(c *gin.Context) {
	l := logic.NewAuthLogic(c.Request.Context())

	limitJSONBody(c)
	var req contract.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest))
		return
	}
	ua, ip := requestMeta(c)
	result, err := l.Login(contract.AuthLoginInput{
		TenantSlug: req.TenantSlug, Email: req.Email, Password: req.Password,
		UserAgent: ua, IPAddress: ip,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newAuthResponse(result))
}

func (h *AuthHandler) Refresh(c *gin.Context) {
	l := logic.NewAuthLogic(c.Request.Context())

	limitJSONBody(c)
	var req contract.RefreshRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "refresh_token is required", http.StatusBadRequest))
		return
	}
	ua, ip := requestMeta(c)
	result, err := l.Refresh(contract.AuthRefreshInput{
		RefreshToken: req.RefreshToken, UserAgent: ua, IPAddress: ip,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newAuthResponse(result))
}

func (h *AuthHandler) Logout(c *gin.Context) {
	l := logic.NewAuthLogic(c.Request.Context())

	limitJSONBody(c)
	var req contract.LogoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "refresh_token is required", http.StatusBadRequest))
		return
	}
	if err := l.Logout(req.RefreshToken); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, nil)
}

func (h *AuthHandler) Me(c *gin.Context) {
	l := logic.NewAuthLogic(c.Request.Context())

	userID, errUser := uuid.Parse(c.GetString(tenant.ContextUserIDKey))
	if errUser != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeUnauthorized, "invalid identity context", http.StatusUnauthorized))
		return
	}
	user, tenantView, err := l.Me(userID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.MeResponse{
		User:   newUserResponse(user),
		Tenant: newTenantResponse(tenantView),
	})
}

func (h *AuthHandler) Workspaces(c *gin.Context) {
	l := logic.NewAuthLogic(c.Request.Context())
	accountID, errAccount := requestAccountID(c)
	if errAccount != nil {
		apperrors.AbortWithError(c, errAccount)
		return
	}
	rows, err := l.Workspaces(accountID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	items := make([]contract.WorkspaceItem, 0, len(rows))
	for _, row := range rows {
		codes := row.RoleCodes
		if codes == nil {
			codes = []string{}
		}
		items = append(items, contract.WorkspaceItem{
			TenantID: row.TenantID.String(), Name: row.Name, Slug: row.Slug,
			MemberID: row.MemberID.String(), IsPersonal: row.IsPersonal, RoleCodes: codes,
		})
	}
	commonhttp.OK(c, http.StatusOK, items)
}

func (h *AuthHandler) SwitchTenant(c *gin.Context) {
	l := logic.NewAuthLogic(c.Request.Context())
	accountID, errAccount := requestAccountID(c)
	if errAccount != nil {
		apperrors.AbortWithError(c, errAccount)
		return
	}
	limitJSONBody(c)
	var req contract.SwitchTenantRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest))
		return
	}
	tenantID, err := uuid.Parse(strings.TrimSpace(req.TenantID))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidTenant, "invalid tenant ID", http.StatusBadRequest))
		return
	}
	ua, ip := requestMeta(c)
	result, err := l.SwitchTenant(contract.AuthSwitchTenantInput{
		AccountID: accountID, TenantID: tenantID, UserAgent: ua, IPAddress: ip,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newAuthResponse(result))
}

func requestAccountID(c *gin.Context) (uuid.UUID, error) {
	accountID, err := uuid.Parse(c.GetString(tenant.ContextAccountIDKey))
	if err != nil || accountID == uuid.Nil {
		return uuid.Nil, apperrors.New(apperrors.CodeUnauthorized, "invalid identity context", http.StatusUnauthorized)
	}
	return accountID, nil
}

func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	l := logic.NewAuthLogic(c.Request.Context())

	accountID, errAccount := requestAccountID(c)
	if errAccount != nil {
		apperrors.AbortWithError(c, errAccount)
		return
	}
	limitJSONBody(c)
	var req contract.ProfileUpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest))
		return
	}
	if err := l.UpdateProfile(contract.AuthProfileUpdateInput{
		AccountID: accountID, DisplayName: req.DisplayName, Avatar: req.Avatar,
	}); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"updated": true})
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	l := logic.NewAuthLogic(c.Request.Context())

	accountID, errAccount := requestAccountID(c)
	if errAccount != nil {
		apperrors.AbortWithError(c, errAccount)
		return
	}
	tenantID := tenant.IDFrom(c.Request.Context())
	userID := tenant.UserIDFrom(c.Request.Context())
	limitJSONBody(c)
	var req contract.PasswordChangeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "current_password and new_password are required", http.StatusBadRequest))
		return
	}
	if err := l.ChangePassword(contract.AuthPasswordChangeInput{
		AccountID: accountID, TenantID: tenantID, UserID: userID,
		CurrentPassword: req.CurrentPassword, NewPassword: req.NewPassword,
	}); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"changed": true})
}

func (h *AuthHandler) RenameWorkspace(c *gin.Context) {
	l := logic.NewAuthLogic(c.Request.Context())

	tenantID := tenant.IDFrom(c.Request.Context())
	limitJSONBody(c)
	var req contract.WorkspaceRenameRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "name is required", http.StatusBadRequest))
		return
	}
	tenantView, err := l.RenameWorkspace(req.Name)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.TenantResponse{ID: tenantView.ID, Name: tenantView.Name, Slug: tenantView.Slug})
	_ = tenantID
}

func limitJSONBody(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 1<<20)
}

func requestMeta(c *gin.Context) (string, string) {
	return commonhttp.Header(c, tenant.ContextHeaderUserAgent), c.ClientIP()
}

func newUserResponse(view contract.AuthUserView) contract.UserResponse {
	return contract.UserResponse{
		ID: view.ID, Email: view.Email, DisplayName: view.DisplayName, Avatar: view.Avatar, Status: view.Status,
	}
}

func newTenantResponse(view contract.AuthTenantView) contract.TenantResponse {
	return contract.TenantResponse{ID: view.ID, Name: view.Name, Slug: view.Slug}
}

func newAuthResponse(result contract.AuthAuthResult) contract.AuthResponse {
	return contract.AuthResponse{
		AccessToken:  result.AccessToken,
		RefreshToken: result.RefreshToken,
		TokenType:    result.TokenType,
		ExpiresIn:    result.ExpiresIn,
		User:         newUserResponse(result.User),
		Tenant:       newTenantResponse(result.Tenant),
	}
}
