// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

// MemberLogic 实现 member 模块的业务逻辑。
type MemberLogic struct {
	ctx  context.Context
	repo *repo.MemberRepo
	auth *AuthLogic
}

// NewMemberLogic 构造每请求一份的 MemberLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewMemberLogic(ctx context.Context) *MemberLogic {
	return &MemberLogic{ctx: ctx, repo: repo.NewMemberRepo(), auth: NewAuthLogic(ctx)}
}

func memberNormalizeEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email || len(email) > 254 {
		return "", errors.New("invalid email address")
	}
	return email, nil
}

func parseRoleIDs(raw []string) ([]uuid.UUID, error) {
	if len(raw) == 0 || len(raw) > 20 {
		return nil, errors.New("select between 1 and 20 roles")
	}
	ids := make([]uuid.UUID, 0, len(raw))
	seen := map[uuid.UUID]bool{}
	for _, v := range raw {
		id, err := uuid.Parse(strings.TrimSpace(v))
		if err != nil {
			return nil, errors.New("invalid role ID")
		}
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	return ids, nil
}

func memberRandomToken() (string, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return hex.EncodeToString(buf), nil
}

func tokenHash(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func (l *MemberLogic) validateRoleGrant(ctx context.Context, tx *gorm.DB, tenantID, actorID uuid.UUID, roleIDs []uuid.UUID) error {
	count, err := l.repo.CountRoleMembers(ctx, tx, tenantID, roleIDs)
	if err != nil {
		return err
	}
	if count != int64(len(roleIDs)) {
		return errors.New("one or more roles do not belong to this tenant")
	}
	ownerCount, err := l.repo.CountOwnerRoles(ctx, tx, tenantID, roleIDs)
	if err != nil {
		return err
	}
	if ownerCount > 0 {
		return errors.New("owner role can only be granted through ownership transfer")
	}
	codes, err := l.repo.ActorPermissionCodes(ctx, tx, tenantID, actorID)
	if err != nil {
		return err
	}
	actorSet := map[string]bool{}
	for _, code := range codes {
		actorSet[code] = true
	}
	grants, err := l.repo.RolePermissionGrants(ctx, tx, tenantID, roleIDs)
	if err != nil {
		return err
	}
	for _, grant := range grants {
		if !actorSet[grant.Code] {
			return fmt.Errorf("cannot delegate permission %s", grant.Code)
		}
	}
	return nil
}

func (l *MemberLogic) List(f contract.MemberMemberFilter) ([]contract.MemberMemberItem, int64, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	total, err := l.repo.CountMembers(l.ctx, tx, f)
	if err != nil {
		return nil, 0, apperrors.Wrap(apperrors.CodeDatabase, "could not count members", http.StatusInternalServerError, err)
	}
	users, err := l.repo.ListMembers(l.ctx, tx, f)
	if err != nil {
		return nil, 0, apperrors.Wrap(apperrors.CodeDatabase, "could not list members", http.StatusInternalServerError, err)
	}
	items := make([]contract.MemberMemberItem, 0, len(users))
	for _, u := range users {
		roles, err := l.repo.RolesForUser(l.ctx, tx, f.TenantID, u.ID)
		if err != nil {
			return nil, 0, apperrors.Wrap(apperrors.CodeDatabase, "could not load member roles", http.StatusInternalServerError, err)
		}
		items = append(items, contract.MemberMemberItem{
			ID: u.ID, Email: u.Email, DisplayName: u.DisplayName, Avatar: u.Avatar,
			Status: u.Status, LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt, Roles: roles,
		})
	}
	return items, total, nil
}

func (l *MemberLogic) Get(id uuid.UUID) (contract.MemberMemberItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	user, err := l.repo.UserByID(l.ctx, tx, tenantID, id, false)
	if err != nil {
		return contract.MemberMemberItem{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load member", http.StatusInternalServerError, err)
	}
	if user == nil {
		return contract.MemberMemberItem{}, apperrors.New(apperrors.CodeMemberNotFound, "member not found", http.StatusNotFound)
	}
	roles, err := l.repo.RolesForUser(l.ctx, tx, tenantID, id)
	if err != nil {
		return contract.MemberMemberItem{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load member roles", http.StatusInternalServerError, err)
	}
	return contract.MemberMemberItem{
		ID: user.ID, Email: user.Email, DisplayName: user.DisplayName, Avatar: user.Avatar,
		Status: user.Status, LastLoginAt: user.LastLoginAt, CreatedAt: user.CreatedAt, Roles: roles,
	}, nil
}

func (l *MemberLogic) Invite(actorID uuid.UUID, in contract.MemberInviteInput, req contract.MemberRequestInfo) (contract.MemberInviteResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	email, err := memberNormalizeEmail(in.Email)
	if err != nil {
		return contract.MemberInviteResult{}, apperrors.New(apperrors.CodeInvalidEmail, err.Error(), http.StatusBadRequest)
	}
	name := strings.TrimSpace(in.DisplayName)
	if name == "" || len(name) > 128 {
		return contract.MemberInviteResult{}, apperrors.New(apperrors.CodeInvalidDisplayName, "display_name must contain 1-128 characters", http.StatusBadRequest)
	}
	roleIDs, err := parseRoleIDs(in.RoleIDs)
	if err != nil {
		return contract.MemberInviteResult{}, apperrors.New(apperrors.CodeInvalidRoleIds, err.Error(), http.StatusBadRequest)
	}
	if err := l.validateRoleGrant(l.ctx, tx, tenantID, actorID, roleIDs); err != nil {
		if strings.Contains(err.Error(), "cannot delegate") {
			return contract.MemberInviteResult{}, apperrors.New(apperrors.CodeRoleDelegationDenied, err.Error(), http.StatusForbidden)
		}
		return contract.MemberInviteResult{}, apperrors.New(apperrors.CodeInvalidRoleAssignment, err.Error(), http.StatusBadRequest)
	}

	existing, err := l.repo.UserByEmailForUpdate(l.ctx, tx, tenantID, email)
	reuseInvitedUser := false
	if err == nil && existing != nil {
		if existing.Status != "invited" && existing.Status != "disabled" {
			return contract.MemberInviteResult{}, apperrors.New(apperrors.CodeMemberAlreadyExists, "a member with this email already exists", http.StatusConflict)
		}
		acceptedCount, err := l.repo.CountAcceptedInvitations(l.ctx, tx, tenantID, existing.ID)
		if err != nil {
			return contract.MemberInviteResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not inspect previous invitations", http.StatusInternalServerError, err)
		}
		if acceptedCount > 0 {
			return contract.MemberInviteResult{}, apperrors.New(apperrors.CodeMemberAlreadyExists, "this email belongs to an existing member", http.StatusConflict)
		}
		pendingCount, err := l.repo.CountPendingInvitations(l.ctx, tx, tenantID, existing.ID)
		if err != nil {
			return contract.MemberInviteResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not inspect pending invitations", http.StatusInternalServerError, err)
		}
		if pendingCount > 0 {
			return contract.MemberInviteResult{}, apperrors.New(apperrors.CodeInvitationAlreadyPending, "a valid invitation already exists for this email", http.StatusConflict)
		}
		reuseInvitedUser = true
	} else if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return contract.MemberInviteResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not check existing member", http.StatusInternalServerError, err)
	}

	raw, err := memberRandomToken()
	if err != nil {
		return contract.MemberInviteResult{}, apperrors.New(apperrors.CodeTokenGenerationFailed, "could not generate invitation", http.StatusInternalServerError)
	}
	token := tenantID.String() + "." + raw
	placeholder, err := security.HashPassword(hex.EncodeToString(make([]byte, 32)))
	if err != nil {
		return contract.MemberInviteResult{}, apperrors.New(apperrors.CodePasswordHashFailed, "could not prepare invited account", http.StatusInternalServerError)
	}
	user := model.UserModel{ID: uuid.New(), TenantID: tenantID, Email: email, PasswordHash: placeholder, DisplayName: name, Status: "invited"}
	if reuseInvitedUser {
		user = *existing
		if err := l.repo.RefreshInvitedUser(l.ctx, tx, &user, placeholder, name); err != nil {
			return contract.MemberInviteResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not refresh invited member", http.StatusInternalServerError, err)
		}
		if err := l.repo.DeleteUserRoles(l.ctx, tx, tenantID, user.ID); err != nil {
			return contract.MemberInviteResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not replace invitation roles", http.StatusInternalServerError, err)
		}
	} else if err := l.repo.CreateUser(l.ctx, tx, user); err != nil {
		return contract.MemberInviteResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create invited member", http.StatusInternalServerError, err)
	}
	assignments := make([]model.UserRoleModel, 0, len(roleIDs))
	for _, rid := range roleIDs {
		assignments = append(assignments, model.UserRoleModel{TenantID: tenantID, UserID: user.ID, RoleID: rid})
	}
	if err := l.repo.CreateUserRoles(l.ctx, tx, assignments); err != nil {
		return contract.MemberInviteResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not assign invitation roles", http.StatusInternalServerError, err)
	}
	expires := time.Now().UTC().Add(72 * time.Hour)
	inv := model.MemberInvitationModel{ID: uuid.New(), TenantID: tenantID, UserID: user.ID, Email: email, TokenHash: tokenHash(token), InvitedBy: actorID, ExpiresAt: expires}
	if err := l.repo.CreateInvitation(l.ctx, tx, inv); err != nil {
		return contract.MemberInviteResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create invitation", http.StatusInternalServerError, err)
	}
	if err := l.repo.WriteAudit(l.ctx, tx, tenantID, actorID, "member.invited", user.ID, map[string]any{"email": email, "role_ids": roleIDs}, req); err != nil {
		return contract.MemberInviteResult{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not write audit record", http.StatusInternalServerError, err)
	}
	return contract.MemberInviteResult{Invitation: model.ToAPIMemberInvitation(inv), MemberID: user.ID, Email: email, InviteToken: token}, nil
}

// AcceptInTx 在邀请 token 指向的租户事务中执行邀请接受，
// 将 RLS 事务边界从 HTTP 层下沉到 logic 层。
func (l *MemberLogic) AcceptInTx(in contract.MemberAcceptInput) (uuid.UUID, error) {
	tenantID, _, err := tenant.ParseInviteToken(strings.TrimSpace(in.Token))
	if err != nil {
		return uuid.Nil, apperrors.NewPublic(apperrors.CodeInvalidInvitationToken, "invalid invitation token", http.StatusBadRequest)
	}
	var memberID uuid.UUID
	err = WithTenantTx(l.ctx, tenantID,
		"could not start transaction", "could not complete invitation",
		func(txCtx context.Context) error {
			id, err := NewMemberLogic(txCtx).Accept(in)
			if err == nil {
				memberID = id
			}
			return err
		})
	return memberID, err
}

func (l *MemberLogic) Accept(in contract.MemberAcceptInput) (uuid.UUID, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if len(in.Password) < 12 || len(in.Password) > 128 {
		return uuid.Nil, apperrors.New(apperrors.CodeInvalidPassword, "password must contain 12-128 bytes", http.StatusBadRequest)
	}
	name := strings.TrimSpace(in.DisplayName)
	if name == "" || len(name) > 128 {
		return uuid.Nil, apperrors.New(apperrors.CodeInvalidDisplayName, "display_name must contain 1-128 characters", http.StatusBadRequest)
	}
	parsedTenantID, token, err := tenant.ParseInviteToken(strings.TrimSpace(in.Token))
	if err != nil || parsedTenantID != tenantID {
		return uuid.Nil, apperrors.New(apperrors.CodeInvalidInvitationToken, "invalid invitation token", http.StatusBadRequest)
	}
	inv, err := l.repo.InvitationByTokenForUpdate(l.ctx, tx, tenantID, tokenHash(token))
	if err == gorm.ErrRecordNotFound || inv == nil {
		return uuid.Nil, apperrors.New(apperrors.CodeInvitationNotFound, "invitation not found", http.StatusNotFound)
	}
	if err != nil {
		return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load invitation", http.StatusInternalServerError, err)
	}
	now := time.Now().UTC()
	if inv.AcceptedAt != nil || inv.RevokedAt != nil || !inv.ExpiresAt.After(now) {
		return uuid.Nil, apperrors.New(apperrors.CodeInvitationExpired, "invitation is expired, revoked or already used", http.StatusGone)
	}
	passwordHash, err := security.HashPassword(in.Password)
	if err != nil {
		return uuid.Nil, apperrors.New(apperrors.CodePasswordHashFailed, "could not hash password", http.StatusInternalServerError)
	}
	affected, err := l.repo.ActivateUser(l.ctx, tx, tenantID, inv.UserID, passwordHash, name)
	if err != nil {
		return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not activate member", http.StatusInternalServerError, err)
	}
	if affected != 1 {
		return uuid.Nil, apperrors.New(apperrors.CodeInvitedMemberNotPending, "invited member is no longer pending", http.StatusConflict)
	}
	if err := l.repo.AcceptInvitation(l.ctx, tx, inv, now); err != nil {
		return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not accept invitation", http.StatusInternalServerError, err)
	}
	if err := l.repo.InsertAgentPresence(l.ctx, tx, tenantID, inv.UserID); err != nil {
		return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not initialize agent presence", http.StatusInternalServerError, err)
	}
	// 团队由管理员手动添加；受邀成员不自动进入客服运营团队。
	if err := l.repo.WriteSystemAudit(l.ctx, tx, tenantID, inv.UserID, "member.invitation.accepted"); err != nil {
		return uuid.Nil, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not write audit record", http.StatusInternalServerError, err)
	}
	return inv.UserID, nil
}

func (l *MemberLogic) ListInvitations() ([]contract.MemberInvitationItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.ListPendingInvitations(l.ctx, tx, tenantID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list invitations", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *MemberLogic) RevokeInvitation(actorID, id uuid.UUID, req contract.MemberRequestInfo) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	inv, err := l.repo.InvitationByIDForUpdate(l.ctx, tx, tenantID, id)
	if err == gorm.ErrRecordNotFound || inv == nil {
		return apperrors.New(apperrors.CodeInvitationNotFound, "invitation not found", http.StatusNotFound)
	}
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not load invitation", http.StatusInternalServerError, err)
	}
	if inv.AcceptedAt != nil || inv.RevokedAt != nil {
		return apperrors.New(apperrors.CodeInvitationNotPending, "invitation is not pending", http.StatusConflict)
	}
	now := time.Now().UTC()
	if err := l.repo.RevokeInvitation(l.ctx, tx, inv, now); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not revoke invitation", http.StatusInternalServerError, err)
	}
	if err := l.repo.DisableInvitedUser(l.ctx, tx, tenantID, inv.UserID); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not disable invited account", http.StatusInternalServerError, err)
	}
	if err := l.repo.WriteAudit(l.ctx, tx, tenantID, actorID, "member.invitation.revoked", inv.UserID, map[string]any{"invitation_id": id}, req); err != nil {
		return apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not write audit record", http.StatusInternalServerError, err)
	}
	return nil
}

func (l *MemberLogic) UpdateStatus(actorID, id uuid.UUID, in contract.MemberStatusInput, req contract.MemberRequestInfo) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if in.Status != "active" && in.Status != "disabled" {
		return apperrors.New(apperrors.CodeInvalidStatus, "status must be active or disabled", http.StatusBadRequest)
	}
	if id == actorID {
		return apperrors.New(apperrors.CodeSelfStatusChangeForbidden, "you cannot change your own status", http.StatusConflict)
	}
	user, err := l.repo.UserByID(l.ctx, tx, tenantID, id, true)
	if err == gorm.ErrRecordNotFound || user == nil {
		return apperrors.New(apperrors.CodeMemberNotFound, "member not found", http.StatusNotFound)
	}
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not load member", http.StatusInternalServerError, err)
	}
	if user.Status == "invited" {
		return apperrors.New(apperrors.CodeInvitedMemberPending, "revoke or resend the invitation instead", http.StatusConflict)
	}
	if in.Status == "disabled" {
		personal, err := l.repo.IsPersonalMembership(l.ctx, tx, tenantID, id)
		if err != nil {
			return apperrors.Wrap(apperrors.CodeDatabase, "could not verify personal workspace", http.StatusInternalServerError, err)
		}
		if personal {
			return apperrors.New(apperrors.CodeOwnerProtected, "cannot disable the workspace creator in their personal space", http.StatusConflict)
		}
		ownerID, err := l.repo.OwnerRoleID(l.ctx, tx, tenantID)
		if err != nil {
			return apperrors.Wrap(apperrors.CodeDatabase, "could not locate owner role", http.StatusInternalServerError, err)
		}
		hasOwner, err := l.repo.HasRole(l.ctx, tx, tenantID, id, ownerID)
		if err != nil {
			return apperrors.Wrap(apperrors.CodeDatabase, "could not locate owner role", http.StatusInternalServerError, err)
		}
		if hasOwner {
			return apperrors.New(apperrors.CodeOwnerProtected, "transfer ownership before disabling the owner", http.StatusConflict)
		}
	}
	if err := l.repo.UpdateUserStatus(l.ctx, tx, user, in.Status); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not update member status", http.StatusInternalServerError, err)
	}
	if in.Status == "disabled" {
		if err := l.repo.RevokeUserSessions(l.ctx, tx, tenantID, id, time.Now().UTC()); err != nil {
			return apperrors.Wrap(apperrors.CodeDatabase, "could not revoke member sessions", http.StatusInternalServerError, err)
		}
	} else {
		if err := l.repo.InsertAgentPresence(l.ctx, tx, tenantID, id); err != nil {
			return apperrors.Wrap(apperrors.CodeDatabase, "could not restore agent presence", http.StatusInternalServerError, err)
		}
		if err := l.repo.InsertDefaultTeamMember(l.ctx, tx, tenantID, id); err != nil {
			return apperrors.Wrap(apperrors.CodeDatabase, "could not restore default team membership", http.StatusInternalServerError, err)
		}
	}
	if err := l.repo.WriteAudit(l.ctx, tx, tenantID, actorID, "member.status.updated", id, map[string]any{"status": in.Status}, req); err != nil {
		return apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not write audit record", http.StatusInternalServerError, err)
	}
	return nil
}

func (l *MemberLogic) Remove(actorID, id uuid.UUID, req contract.MemberRequestInfo) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if actorID == id {
		return apperrors.New(apperrors.CodeSelfRemovalForbidden, "you cannot remove yourself", http.StatusConflict)
	}
	user, err := l.repo.UserByID(l.ctx, tx, tenantID, id, true)
	if err == gorm.ErrRecordNotFound || user == nil {
		return apperrors.New(apperrors.CodeMemberNotFound, "member not found", http.StatusNotFound)
	}
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not load member", http.StatusInternalServerError, err)
	}
	personal, err := l.repo.IsPersonalMembership(l.ctx, tx, tenantID, id)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not verify personal workspace", http.StatusInternalServerError, err)
	}
	if personal {
		return apperrors.New(apperrors.CodeOwnerProtected, "cannot remove the workspace creator from their personal space", http.StatusConflict)
	}
	ownerRole, err := l.repo.OwnerRole(l.ctx, tx, tenantID)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not verify owner", http.StatusInternalServerError, err)
	}
	if ownerRole != nil {
		count, err := l.repo.HasRole(l.ctx, tx, tenantID, id, ownerRole.ID)
		if err != nil || count {
			if err != nil {
				return apperrors.Wrap(apperrors.CodeDatabase, "could not verify owner", http.StatusInternalServerError, err)
			}
			return apperrors.New(apperrors.CodeOwnerProtected, "transfer ownership before removing the owner", http.StatusConflict)
		}
	}
	// 撤销会话与清理角色/在线状态/团队关系（CASCADE 外键）。
	if err := l.repo.RevokeUserSessions(l.ctx, tx, tenantID, id, time.Now().UTC()); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not revoke member sessions", http.StatusInternalServerError, err)
	}
	if err := l.repo.CleanupMembership(l.ctx, tx, tenantID, id); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not clean up workspace membership", http.StatusInternalServerError, err)
	}
	// 清理带 RESTRICT/NO ACTION 外键的引用数据，使成员行可以被删除。
	if err := l.repo.NeutralizeMemberReferences(l.ctx, tx, tenantID, id); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not neutralize member references", http.StatusInternalServerError, err)
	}
	if _, err := l.repo.DeleteMember(l.ctx, tx, tenantID, id); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not remove member", http.StatusInternalServerError, err)
	}
	if err := l.repo.WriteAudit(l.ctx, tx, tenantID, actorID, "member.removed", id, map[string]any{"email": user.Email}, req); err != nil {
		return apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not write audit record", http.StatusInternalServerError, err)
	}
	return nil
}

func (l *MemberLogic) TransferOwnership(actorID, target uuid.UUID, req contract.MemberRequestInfo) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if actorID == target {
		return apperrors.New(apperrors.CodeInvalidTransfer, "cannot transfer ownership to yourself", http.StatusBadRequest)
	}
	ownerRole, err := l.repo.OwnerRole(l.ctx, tx, tenantID)
	if err != nil || ownerRole == nil {
		return apperrors.New(apperrors.CodeOwnerRoleMissing, "owner role is not configured", http.StatusInternalServerError)
	}
	actorOwner, err := l.repo.UserRoleForUpdate(l.ctx, tx, tenantID, actorID, ownerRole.ID)
	if err != nil || actorOwner == nil {
		return apperrors.New(apperrors.CodeOwnerRequired, "only the current owner can transfer ownership", http.StatusForbidden)
	}
	targetUser, err := l.repo.ActiveUserForUpdate(l.ctx, tx, tenantID, target)
	if err == gorm.ErrRecordNotFound || targetUser == nil {
		return apperrors.New(apperrors.CodeActiveMemberNotFound, "target must be an active member", http.StatusNotFound)
	}
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not load target member", http.StatusInternalServerError, err)
	}
	if err := l.repo.GrantOwnerRole(l.ctx, tx, tenantID, target, ownerRole.ID); err != nil && !strings.Contains(strings.ToLower(err.Error()), "duplicate") {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not grant owner role", http.StatusInternalServerError, err)
	}
	adminRole, err := l.repo.AdminRole(l.ctx, tx, tenantID)
	if err != nil || adminRole == nil {
		return apperrors.New(apperrors.CodeAdminRoleMissing, "admin role is not configured", http.StatusInternalServerError)
	}
	if err := l.repo.GrantAdminRole(l.ctx, tx, tenantID, actorID, adminRole.ID); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not assign admin role to previous owner", http.StatusInternalServerError, err)
	}
	if err := l.repo.DeleteUserRole(l.ctx, tx, tenantID, actorID, ownerRole.ID); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not transfer owner role", http.StatusInternalServerError, err)
	}
	if err := l.repo.WriteAudit(l.ctx, tx, tenantID, actorID, "tenant.ownership.transferred", target, map[string]any{
		"previous_owner_id": actorID, "new_owner_id": target,
	}, req); err != nil {
		return apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not write audit record", http.StatusInternalServerError, err)
	}
	return nil
}

// ------------------------------------------------- workspace invite links ---

func parseWorkspaceRoleIDs(roleIDs model.StringArray) ([]uuid.UUID, error) {
	if len(roleIDs) == 0 || len(roleIDs) > 20 {
		return nil, errors.New("select between 1 and 20 roles")
	}
	ids := make([]uuid.UUID, 0, len(roleIDs))
	seen := map[uuid.UUID]bool{}
	for _, raw := range roleIDs {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			return nil, errors.New("invalid role ID")
		}
		if !seen[id] {
			ids = append(ids, id)
			seen[id] = true
		}
	}
	return ids, nil
}

func linkRoleStrings(ids []uuid.UUID) []string {
	out := make([]string, 0, len(ids))
	for _, id := range ids {
		out = append(out, id.String())
	}
	return out
}

func workspaceInviteUsable(link *model.WorkspaceInviteLinkModel) bool {
	if link == nil || link.RevokedAt != nil || !link.ExpiresAt.After(time.Now().UTC()) {
		return false
	}
	return link.MaxUses <= 0 || link.UsedCount < link.MaxUses
}

func (l *MemberLogic) workspaceInviteForToken(ctx context.Context, tx *gorm.DB, rawToken string) (uuid.UUID, *model.WorkspaceInviteLinkModel, string, error) {
	tenantID, token, err := tenant.ParseInviteToken(strings.TrimSpace(rawToken))
	if err != nil || tenantID == uuid.Nil {
		return uuid.Nil, nil, "", apperrors.New(apperrors.CodeInvalidInvitationToken, "invalid invitation token", http.StatusBadRequest)
	}
	link, err := l.repo.WorkspaceInviteLinkByTokenForUpdate(ctx, tx, tenantID, tokenHash(token))
	if err != nil {
		return uuid.Nil, nil, "", apperrors.Wrap(apperrors.CodeDatabase, "could not load invitation", http.StatusInternalServerError, err)
	}
	if link == nil {
		return uuid.Nil, nil, "", apperrors.New(apperrors.CodeInvitationNotFound, "invitation not found", http.StatusNotFound)
	}
	if !workspaceInviteUsable(link) {
		return uuid.Nil, nil, "", apperrors.New(apperrors.CodeInvitationExpired, "invitation is expired, revoked or already used", http.StatusGone)
	}
	return tenantID, link, token, nil
}

// CreateInviteLink 创建可重复使用的角色绑定工作空间邀请链接（不限使用次数，72 小时内有效）。
func (l *MemberLogic) CreateInviteLink(actorID uuid.UUID, in contract.MemberInviteLinkInput, req contract.MemberRequestInfo) (contract.MemberInviteLinkResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx, tenantID := scope.DB, scope.TenantID
	roleIDs, err := parseRoleIDs(in.RoleIDs)
	if err != nil {
		return contract.MemberInviteLinkResult{}, apperrors.New(apperrors.CodeInvalidRoleIds, err.Error(), http.StatusBadRequest)
	}
	if err := l.validateRoleGrant(l.ctx, tx, tenantID, actorID, roleIDs); err != nil {
		if strings.Contains(err.Error(), "cannot delegate") {
			return contract.MemberInviteLinkResult{}, apperrors.New(apperrors.CodeRoleDelegationDenied, err.Error(), http.StatusForbidden)
		}
		return contract.MemberInviteLinkResult{}, apperrors.New(apperrors.CodeInvalidRoleAssignment, err.Error(), http.StatusBadRequest)
	}
	raw, err := memberRandomToken()
	if err != nil {
		return contract.MemberInviteLinkResult{}, apperrors.New(apperrors.CodeTokenGenerationFailed, "could not generate invitation", http.StatusInternalServerError)
	}
	token := tenantID.String() + "." + raw
	expires := time.Now().UTC().Add(72 * time.Hour)
	link := model.WorkspaceInviteLinkModel{
		ID: uuid.New(), TenantID: tenantID, TokenHash: tokenHash(token),
		RoleIDs: model.StringArray(linkRoleStrings(roleIDs)), InvitedBy: actorID,
		ExpiresAt: expires, MaxUses: 0, CreatedAt: time.Now().UTC(),
	}
	if err := l.repo.CreateWorkspaceInviteLink(l.ctx, tx, link); err != nil {
		return contract.MemberInviteLinkResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create invitation", http.StatusInternalServerError, err)
	}
	if err := l.repo.WriteAudit(l.ctx, tx, tenantID, actorID, "member.invite_link.created", link.ID, map[string]any{"role_ids": roleIDs}, req); err != nil {
		return contract.MemberInviteLinkResult{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not write audit record", http.StatusInternalServerError, err)
	}
	return contract.MemberInviteLinkResult{
		InvitationID: link.ID, InviteToken: token, ExpiresAt: expires, RoleIDs: roleIDs,
	}, nil
}

// beginInviteTx 开启事务并依据邀请 token 设置租户上下文，使 RLS 可见目标空间数据。
func (l *MemberLogic) beginInviteTx(ctx context.Context, rawToken string) (*gorm.DB, error) {
	tenantID, _, err := tenant.ParseInviteToken(strings.TrimSpace(rawToken))
	if err != nil || tenantID == uuid.Nil {
		return nil, apperrors.New(apperrors.CodeInvalidInvitationToken, "invalid invitation token", http.StatusBadRequest)
	}
	tx := l.auth.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not open invitation", http.StatusInternalServerError, tx.Error)
	}
	if err := tenant.SetContext(tx, tenantID); err != nil {
		_ = tx.Rollback().Error
		return nil, apperrors.Wrap(apperrors.CodeTenantContextError, "could not establish tenant context", http.StatusInternalServerError, err)
	}
	return tx, nil
}

// PreviewInvitation 公开读取邀请链接对应的工作空间与角色信息。
func (l *MemberLogic) PreviewInvitation(in contract.MemberInvitationPreviewInput) (contract.MemberInvitationPreviewView, error) {
	tx, err := l.beginInviteTx(l.ctx, in.Token)
	if err != nil {
		return contract.MemberInvitationPreviewView{}, err
	}
	defer tx.Rollback()
	tenantID, link, _, err := l.workspaceInviteForToken(l.ctx, tx, in.Token)
	if err != nil {
		return contract.MemberInvitationPreviewView{}, err
	}
	roleIDs, err := parseWorkspaceRoleIDs(link.RoleIDs)
	if err != nil {
		return contract.MemberInvitationPreviewView{}, apperrors.New(apperrors.CodeInvalidRoleIds, err.Error(), http.StatusBadRequest)
	}
	roleNames, err := l.repo.RoleNamesByIDs(l.ctx, tx, tenantID, roleIDs)
	if err != nil {
		return contract.MemberInvitationPreviewView{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load invitation roles", http.StatusInternalServerError, err)
	}
	tenantRow, err := l.repo.TenantByID(l.ctx, tx, tenantID)
	if err != nil || tenantRow == nil {
		return contract.MemberInvitationPreviewView{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load invitation workspace", http.StatusInternalServerError, err)
	}
	_ = tx.Rollback().Error
	return contract.MemberInvitationPreviewView{
		TenantName: tenantRow.Name, TenantSlug: tenantRow.Slug, RoleNames: roleNames,
	}, nil
}

// joinByInvite 在目标租户创建或复用成员关系，并写入邀请角色。
func (l *MemberLogic) joinByInvite(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, link *model.WorkspaceInviteLinkModel, account *model.AccountModel, displayName string, passwordHash string) (uuid.UUID, error) {
	roleIDs, err := parseWorkspaceRoleIDs(link.RoleIDs)
	if err != nil {
		return uuid.Nil, apperrors.New(apperrors.CodeInvalidRoleIds, err.Error(), http.StatusBadRequest)
	}
	count, err := l.repo.CountRoleMembers(ctx, tx, tenantID, roleIDs)
	if err != nil {
		return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not validate invitation roles", http.StatusInternalServerError, err)
	}
	if count != int64(len(roleIDs)) {
		return uuid.Nil, apperrors.New(apperrors.CodeInvalidRoleAssignment, "one or more invitation roles are unavailable", http.StatusBadRequest)
	}

	existingByAccount, err := l.repo.UserByAccountForUpdate(ctx, tx, tenantID, account.ID)
	if err != nil {
		return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not check workspace membership", http.StatusInternalServerError, err)
	}
	memberID := uuid.Nil
	if existingByAccount != nil {
		if existingByAccount.Status == "active" {
			return uuid.Nil, apperrors.New(apperrors.CodeMemberAlreadyExists, "account is already a member of this workspace", http.StatusConflict)
		}
		if _, err := l.repo.ActivateMembership(ctx, tx, tenantID, existingByAccount.ID, account.ID, passwordHash, displayName); err != nil {
			return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not restore workspace membership", http.StatusInternalServerError, err)
		}
		memberID = existingByAccount.ID
	} else {
		userByEmail, err := l.repo.UserByEmailForUpdate(ctx, tx, tenantID, account.Email)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not check invited email", http.StatusInternalServerError, err)
		}
		if userByEmail != nil && userByEmail.Status == "active" {
			return uuid.Nil, apperrors.New(apperrors.CodeMemberAlreadyExists, "a member with this email already exists", http.StatusConflict)
		}
		if userByEmail == nil {
			memberID = uuid.New()
			user := model.UserModel{
				ID: memberID, TenantID: tenantID, AccountID: &account.ID,
				Email: account.Email, PasswordHash: passwordHash, DisplayName: displayName,
				Status: "active", CreatedAt: time.Now().UTC(),
			}
			if err := l.repo.CreateUser(ctx, tx, user); err != nil {
				return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not create workspace member", http.StatusInternalServerError, err)
			}
		} else {
			memberID = userByEmail.ID
			if _, err := l.repo.ActivateMembership(ctx, tx, tenantID, memberID, account.ID, passwordHash, displayName); err != nil {
				return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not activate invited member", http.StatusInternalServerError, err)
			}
		}
	}
	if err := l.repo.DeleteUserRoles(ctx, tx, tenantID, memberID); err != nil {
		return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not replace invitation roles", http.StatusInternalServerError, err)
	}
	assignments := make([]model.UserRoleModel, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		assignments = append(assignments, model.UserRoleModel{TenantID: tenantID, UserID: memberID, RoleID: roleID})
	}
	if err := l.repo.CreateUserRoles(ctx, tx, assignments); err != nil {
		return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not assign invitation roles", http.StatusInternalServerError, err)
	}
	if err := l.repo.InsertAgentPresence(ctx, tx, tenantID, memberID); err != nil {
		return uuid.Nil, apperrors.Wrap(apperrors.CodeDatabase, "could not initialize agent presence", http.StatusInternalServerError, err)
	}
	// 团队由管理员手动添加；邀请成员不自动进入客服运营团队。
	return memberID, nil
}

// finishJoin 完成邀请计数、审计并签发目标空间会话。
func (l *MemberLogic) finishJoin(ctx context.Context, tx *gorm.DB, tenantID, memberID, linkID uuid.UUID, action string, req contract.MemberRequestInfo, accountID uuid.UUID, userAgent, ip string) (contract.AuthAuthResult, error) {
	if err := l.repo.MarkWorkspaceInviteUsed(ctx, tx, linkID); err != nil {
		return contract.AuthAuthResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not record invitation use", http.StatusInternalServerError, err)
	}
	if err := l.repo.WriteAudit(ctx, tx, tenantID, memberID, action, linkID, map[string]any{"invitation_id": linkID}, req); err != nil {
		return contract.AuthAuthResult{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not write audit record", http.StatusInternalServerError, err)
	}
	if err := tx.Commit().Error; err != nil {
		return contract.AuthAuthResult{}, err
	}
	result, err := l.auth.switchTenant(ctx, contract.AuthSwitchTenantInput{
		AccountID: accountID, TenantID: tenantID, UserAgent: userAgent, IPAddress: ip,
	})
	return result, authAppError(err)
}

// Redeem 未登录用户填写邮箱密码，自助注册并加入邀请工作空间。
func (l *MemberLogic) Redeem(in contract.MemberRedeemInput) (contract.AuthAuthResult, error) {
	email, err := memberNormalizeEmail(in.Email)
	if err != nil {
		return contract.AuthAuthResult{}, apperrors.New(apperrors.CodeInvalidEmail, err.Error(), http.StatusBadRequest)
	}
	name := strings.TrimSpace(in.DisplayName)
	if name == "" || len(name) > 128 {
		return contract.AuthAuthResult{}, apperrors.New(apperrors.CodeInvalidDisplayName, "display_name must contain 1-128 characters", http.StatusBadRequest)
	}
	if len(in.Password) < 12 || len(in.Password) > 128 {
		return contract.AuthAuthResult{}, apperrors.New(apperrors.CodeInvalidPassword, "password must contain 12-128 bytes", http.StatusBadRequest)
	}

	ctx := l.ctx
	tx, err := l.beginInviteTx(ctx, in.Token)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	defer tx.Rollback()
	tenantID, link, _, err := l.workspaceInviteForToken(ctx, tx, in.Token)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	account, err := l.auth.ensureAccountByCredentials(ctx, email, in.Password, name)
	if err != nil {
		return contract.AuthAuthResult{}, authAppError(err)
	}
	if err := l.auth.ensurePersonalWorkspace(ctx, account, name, account.PasswordHash); err != nil {
		return contract.AuthAuthResult{}, authAppError(err)
	}
	memberID, err := l.joinByInvite(ctx, tx, tenantID, link, account, name, account.PasswordHash)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	req := contract.MemberRequestInfo{IP: in.IPAddress, UserAgent: in.UserAgent}
	return l.finishJoin(ctx, tx, tenantID, memberID, link.ID, "member.invitation.redeemed", req, account.ID, in.UserAgent, in.IPAddress)
}

// Bind 已登录用户通过邀请链接加入目标工作空间。
func (l *MemberLogic) Bind(in contract.MemberBindInput) (contract.AuthAuthResult, error) {
	if in.AccountID == uuid.Nil {
		return contract.AuthAuthResult{}, apperrors.New(apperrors.CodeUnauthorized, "invalid identity context", http.StatusUnauthorized)
	}
	ctx := l.ctx
	account, err := l.auth.repo.AccountByID(ctx, l.auth.db, in.AccountID)
	if err != nil {
		return contract.AuthAuthResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load account", http.StatusInternalServerError, err)
	}
	if account == nil || account.Status != "active" {
		return contract.AuthAuthResult{}, apperrors.Wrap(apperrors.CodeAccountInactive, "account is inactive", http.StatusForbidden, errors.New("inactive account"))
	}
	if err := l.auth.ensurePersonalWorkspace(ctx, account, account.DisplayName, account.PasswordHash); err != nil {
		return contract.AuthAuthResult{}, authAppError(err)
	}

	tx, err := l.beginInviteTx(ctx, in.Token)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	defer tx.Rollback()
	tenantID, link, _, err := l.workspaceInviteForToken(ctx, tx, in.Token)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	memberID, err := l.joinByInvite(ctx, tx, tenantID, link, account, account.DisplayName, account.PasswordHash)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	req := contract.MemberRequestInfo{IP: "", UserAgent: in.UserAgent}
	return l.finishJoin(ctx, tx, tenantID, memberID, link.ID, "member.invitation.bound", req, account.ID, in.UserAgent, "")
}
