// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"errors"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// MemberHandler 是 member 模块的 HTTP 层，负责请求解析与响应封装。
type MemberHandler struct{}

// New 由主会话装配时调用；Accept 在 HTTP 层开启带 RLS 上下文的事务。
func NewMemberHandler() *MemberHandler { return &MemberHandler{} }

func memberCurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	uid, err := uuid.Parse(c.GetString(tenant.ContextUserIDKey))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidIdentity, "invalid identity", http.StatusUnauthorized))
		return uuid.Nil, false
	}
	return uid, true
}

func memberRequestInfo(c *gin.Context) contract.MemberRequestInfo {
	return contract.MemberRequestInfo{IP: c.ClientIP(), UserAgent: commonhttp.Header(c, tenant.ContextHeaderUserAgent), RequestID: c.GetString(tenant.ContextRequestIDKey)}
}

func abortInvalidMemberID(c *gin.Context) {
	apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidMemberId, "invalid member ID", http.StatusBadRequest))
}

func (h *MemberHandler) List(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())

	tenantID := tenant.IDFrom(c.Request.Context())
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	size, _ := commonhttp.QueryIntAliases(c, []string{"page_size", "pageSize"}, 20, 1, 100)
	if page < 1 {
		page = 1
	}
	if size < 1 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	f := contract.MemberMemberFilter{TenantID: tenantID, Page: page, Size: size}
	if status := strings.TrimSpace(c.Query("status")); status != "" {
		switch status {
		case "active", "invited", "disabled", "locked":
			f.Status = status
		default:
			apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidStatusFilter, "status must be active, invited, disabled or locked", http.StatusBadRequest))
			return
		}
	}
	f.Search = strings.TrimSpace(c.Query("q"))
	items, total, err := l.List(f)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Page(c, newMemberItems(items), page, size, total)
}

func (h *MemberHandler) Get(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "memberID", apperrors.CodeInvalidMemberId, "invalid member ID")
	if !ok {
		return
	}
	item, err := l.Get(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newMemberItem(item))
}

func (h *MemberHandler) Invite(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())

	actorID, ok := memberCurrentUserID(c)
	if !ok {
		return
	}
	var req contract.InviteRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "email, display_name and role_ids are required", http.StatusBadRequest))
		return
	}
	result, err := l.Invite(actorID, contract.MemberInviteInput{
		Email: req.Email, DisplayName: req.DisplayName, RoleIDs: req.RoleIDs,
	}, memberRequestInfo(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	base := strings.TrimRight(os.Getenv("APP_WEB_URL"), "/")
	inviteURL := ""
	if base != "" {
		inviteURL = base + "/accept-invitation?token=" + url.QueryEscape(result.InviteToken)
	}
	commonhttp.Created(c, gin.H{
		"invitation_id": result.Invitation.ID,
		"member_id":     result.MemberID,
		"email":         result.Email,
		"expires_at":    result.Invitation.ExpiresAt,
		"invite_token":  result.InviteToken,
		"invite_url":    inviteURL,
	})
}

func (h *MemberHandler) CreateInviteLink(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())
	actorID, ok := memberCurrentUserID(c)
	if !ok {
		return
	}
	var req contract.InviteLinkRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "role_ids are required", http.StatusBadRequest))
		return
	}
	result, err := l.CreateInviteLink(actorID, contract.MemberInviteLinkInput{RoleIDs: req.RoleIDs}, memberRequestInfo(c))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	base := strings.TrimRight(os.Getenv("APP_WEB_URL"), "/")
	inviteURL := ""
	if base != "" {
		inviteURL = base + "/accept-invitation?token=" + url.QueryEscape(result.InviteToken)
	}
	roleIDs := make([]string, 0, len(result.RoleIDs))
	for _, id := range result.RoleIDs {
		roleIDs = append(roleIDs, id.String())
	}
	commonhttp.Created(c, contract.InviteLinkResponse{
		InvitationID: result.InvitationID.String(),
		InviteToken:  result.InviteToken,
		InviteURL:    inviteURL,
		ExpiresAt:    result.ExpiresAt,
		RoleIDs:      roleIDs,
	})
}

func (h *MemberHandler) PreviewInvitation(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())
	token := strings.TrimSpace(c.Query("token"))
	if token == "" {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "token is required", http.StatusBadRequest))
		return
	}
	view, err := l.PreviewInvitation(contract.MemberInvitationPreviewInput{Token: token})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	roleNames := view.RoleNames
	if roleNames == nil {
		roleNames = []string{}
	}
	commonhttp.OK(c, http.StatusOK, contract.InvitationPreviewResponse{
		TenantName: view.TenantName, TenantSlug: view.TenantSlug, RoleNames: roleNames,
	})
}

func (h *MemberHandler) RedeemInvitation(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())
	var req contract.RedeemInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "token, email, display_name and password are required", http.StatusBadRequest))
		return
	}
	ua, ip := requestMeta(c)
	result, err := l.Redeem(contract.MemberRedeemInput{
		Token: req.Token, Email: req.Email, DisplayName: req.DisplayName,
		Password: req.Password, UserAgent: ua, IPAddress: ip,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newAuthResponse(result))
}

func (h *MemberHandler) BindInvitation(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())
	accountID, errAccount := requestAccountID(c)
	if errAccount != nil {
		apperrors.AbortWithError(c, errAccount)
		return
	}
	var req contract.BindInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "token is required", http.StatusBadRequest))
		return
	}
	ua, ip := requestMeta(c)
	result, err := l.Bind(contract.MemberBindInput{Token: req.Token, AccountID: accountID, UserAgent: ua, IPAddress: ip})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newAuthResponse(result))
}

// Accept 在 HTTP 层按 invite token 中的租户开启带 RLS 上下文的事务，
// 事务本身不进入 repo/logic，避免绕过租户隔离。
func (h *MemberHandler) Accept(c *gin.Context) {
	var req contract.AcceptInvitationRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "token, display_name and password are required", http.StatusBadRequest))
		return
	}
	tenantID, _, err := parseInviteToken(strings.TrimSpace(req.Token))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidInvitationToken, "invalid invitation token", http.StatusBadRequest))
		return
	}
	tx := infra.From(c.Request.Context()).DB.WithContext(c.Request.Context()).Begin()
	if tx.Error != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeDatabase, "could not start transaction", http.StatusInternalServerError, tx.Error))
		return
	}
	defer func() { _ = tx.Rollback().Error }()
	if err := tenant.SetContext(tx, tenantID); err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeTenantContextError, "could not establish tenant context", http.StatusInternalServerError, err))
		return
	}
	tenantCtx := tenant.WithScope(c.Request.Context(), tenant.Scope{DB: tx, TenantID: tenantID})
	l := logic.NewMemberLogic(tenantCtx)
	memberID, err := l.Accept(contract.MemberAcceptInput{
		Token: req.Token, DisplayName: req.DisplayName, Password: req.Password,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	if err := tx.Commit().Error; err != nil {
		apperrors.AbortWithError(c, apperrors.Wrap(apperrors.CodeDatabase, "could not complete invitation", http.StatusInternalServerError, err))
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"member_id": memberID, "status": "active"})
}

func (h *MemberHandler) ListInvitations(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())

	rows, err := l.ListInvitations()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newInvitationItems(rows))
}

func (h *MemberHandler) RevokeInvitation(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())

	actorID, ok := memberCurrentUserID(c)
	if !ok {
		return
	}
	id, ok := commonhttp.PathUUID(c, "invitationID", apperrors.CodeInvalidInvitationId, "invalid invitation ID")
	if !ok {
		return
	}
	if err := l.RevokeInvitation(actorID, id, memberRequestInfo(c)); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"invitation_id": id, "status": "revoked"})
}

func (h *MemberHandler) UpdateStatus(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())

	actorID, ok := memberCurrentUserID(c)
	if !ok {
		return
	}
	id, ok := commonhttp.PathUUID(c, "memberID", apperrors.CodeInvalidMemberId, "invalid member ID")
	if !ok {
		return
	}
	var req contract.UpdateStatusRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "status is required", http.StatusBadRequest))
		return
	}
	if err := l.UpdateStatus(actorID, id, contract.MemberStatusInput{Status: req.Status}, memberRequestInfo(c)); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"member_id": id, "status": req.Status})
}

func (h *MemberHandler) Remove(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())

	actorID, ok := memberCurrentUserID(c)
	if !ok {
		return
	}
	id, ok := commonhttp.PathUUID(c, "memberID", apperrors.CodeInvalidMemberId, "invalid member ID")
	if !ok {
		return
	}
	if err := l.Remove(actorID, id, memberRequestInfo(c)); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"member_id": id, "removed": true})
}

func (h *MemberHandler) TransferOwnership(c *gin.Context) {
	l := logic.NewMemberLogic(c.Request.Context())

	actorID, ok := memberCurrentUserID(c)
	if !ok {
		return
	}
	target, ok := commonhttp.PathUUID(c, "memberID", apperrors.CodeInvalidMemberId, "invalid member ID")
	if !ok {
		return
	}
	if err := l.TransferOwnership(actorID, target, memberRequestInfo(c)); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"previous_owner_id": actorID, "new_owner_id": target})
}

// parseInviteToken 只用于 handler 在开启 RLS 事务前解析 token 中的租户。
func parseInviteToken(token string) (uuid.UUID, string, error) {
	parts := strings.SplitN(token, ".", 2)
	if len(parts) != 2 || len(parts[1]) < 40 {
		return uuid.Nil, "", errors.New("invalid invitation token")
	}
	tid, err := uuid.Parse(parts[0])
	return tid, token, err
}

func newRoleItems(in []contract.MemberRoleItem) []contract.RoleItem {
	out := make([]contract.RoleItem, 0, len(in))
	for _, r := range in {
		out = append(out, contract.RoleItem{ID: r.ID, Code: r.Code, Name: r.Name, IsSystem: r.IsSystem})
	}
	return out
}

func newMemberItem(in contract.MemberMemberItem) contract.MemberItem {
	return contract.MemberItem{
		ID: in.ID, Email: in.Email, DisplayName: in.DisplayName, Avatar: in.Avatar,
		Status: in.Status, LastLoginAt: in.LastLoginAt, CreatedAt: in.CreatedAt,
		Roles: newRoleItems(in.Roles),
	}
}

func newMemberItems(in []contract.MemberMemberItem) []contract.MemberItem {
	out := make([]contract.MemberItem, 0, len(in))
	for _, item := range in {
		out = append(out, newMemberItem(item))
	}
	return out
}

func newInvitationItems(in []contract.MemberInvitationItem) []contract.InvitationItem {
	out := make([]contract.InvitationItem, 0, len(in))
	for _, r := range in {
		out = append(out, contract.InvitationItem{ID: r.ID, Email: r.Email, UserID: r.UserID, ExpiresAt: r.ExpiresAt, CreatedAt: r.CreatedAt})
	}
	return out
}
