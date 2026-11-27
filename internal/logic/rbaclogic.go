// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"slices"
	"strings"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

var roleCodePattern = regexp.MustCompile(`^[a-z][a-z0-9_]{1,63}$`)

// RBACLogic 实现 rbac 模块的业务逻辑。
type RBACLogic struct {
	ctx  context.Context
	repo *repo.RBACRepo
}

// NewRBACLogic 构造每请求一份的 RBACLogic。
func NewRBACLogic(ctx context.Context) *RBACLogic {
	return &RBACLogic{ctx: ctx, repo: repo.NewRBACRepo()}
}

// NewRBACLogicWithRepo 构造带显式 repo 的 RBACLogic，供复用已有事务/测试注入场景使用。
func NewRBACLogicWithRepo(ctx context.Context, r *repo.RBACRepo) *RBACLogic {
	return &RBACLogic{ctx: ctx, repo: r}
}

// SeedDefaultRoles 创建标准租户角色及权限目录，可重复调用。
func (l *RBACLogic) SeedDefaultRoles(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	roles := []struct {
		Code        string
		Name        string
		Description string
	}{
		{"admin", "Administrator", "Manage day-to-day tenant operations"},
		{"supervisor", "Supervisor", "Manage conversations and supervise agents"},
		{"agent", "Agent", "Handle assigned customer conversations"},
		{"viewer", "Viewer", "Read-only access to permitted workspace data"},
	}
	for _, role := range roles {
		if err := l.repo.SeedRole(ctx, tx, tenantID, role.Code, role.Name, role.Description); err != nil {
			return fmt.Errorf("seed %s role: %w", role.Code, err)
		}
	}
	if err := l.repo.SeedDefaultRolePermissions(ctx, tx, tenantID); err != nil {
		return fmt.Errorf("seed default role permissions: %w", err)
	}
	if err := l.repo.EnsureOwnerPermissions(ctx, tx, tenantID); err != nil {
		return fmt.Errorf("ensure owner permissions: %w", err)
	}
	if err := l.repo.SeedSupportTeam(ctx, tx, tenantID); err != nil {
		return fmt.Errorf("seed default support team: %w", err)
	}
	if err := l.repo.SeedSLAPolicy(ctx, tx, tenantID); err != nil {
		return fmt.Errorf("seed default SLA policy: %w", err)
	}
	if err := l.repo.SeedAgentPresence(ctx, tx, tenantID); err != nil {
		return fmt.Errorf("seed agent presence: %w", err)
	}
	if err := l.repo.SeedSupportTeamMembers(ctx, tx, tenantID); err != nil {
		return fmt.Errorf("seed default support team members: %w", err)
	}
	return nil
}

// HasPermissionInTx 在短事务中读取权限集合，供 SSE/WebSocket 长连接使用。
// 租户 RLS 上下文由 logic 层设置，调用方不接触事务。
func HasPermissionInTx(ctx context.Context, db *gorm.DB, tenantID, userID uuid.UUID, permissionCode string) (bool, error) {
	var allowed bool
	err := withTenantTxOn(ctx, db, tenantID,
		"could not verify permission", "could not verify permission",
		func(txCtx context.Context) error {
			permissions, err := NewRBACLogic(txCtx).PermissionSet(userID)
			if err != nil {
				return apperrors.WrapPublic(apperrors.CodePermissionCheckFailed, "could not verify permission", http.StatusInternalServerError, err)
			}
			_, allowed = permissions[permissionCode]
			return nil
		})
	return allowed, err
}

func (l *RBACLogic) PermissionSet(userID uuid.UUID) (map[string]struct{}, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	return l.repo.EffectivePermissionSet(l.ctx, tx, tenantID, userID)
}

func (l *RBACLogic) ListRoles() ([]model.RoleModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	roles, err := l.repo.ListRoles(l.ctx, tx)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list roles", http.StatusInternalServerError, err)
	}
	return roles, nil
}

func (l *RBACLogic) ListPermissions() ([]model.PermissionModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	permissions, err := l.repo.ListPermissions(l.ctx, tx)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list permissions", http.StatusInternalServerError, err)
	}
	return permissions, nil
}

func (l *RBACLogic) MyPermissions(userID uuid.UUID) ([]string, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	set, err := l.repo.EffectivePermissionSet(l.ctx, tx, tenantID, userID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodePermissionCheckFailed, "could not load effective permissions", http.StatusInternalServerError, err)
	}
	codes := make([]string, 0, len(set))
	for code := range set {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	return codes, nil
}

func (l *RBACLogic) CreateRole(actorID uuid.UUID, code, name, description string, audit contract.RBACAuditRequest) (model.RoleModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	normalized, err := normalizeRoleCode(code)
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if err != nil || name == "" || len(name) > 128 || len(description) > 2000 {
		return model.RoleModel{}, apperrors.New(apperrors.CodeInvalidInput, "invalid role code, name or description", http.StatusBadRequest)
	}
	role := model.RoleModel{
		ID: uuid.New(), TenantID: tenantID, Code: normalized,
		Name: name, Description: &description, IsSystem: false,
	}
	if err := l.repo.CreateRole(l.ctx, tx, role); err != nil {
		if isUniqueViolation(err) {
			return model.RoleModel{}, apperrors.Wrap("ROLE_CODE_EXISTS", "role code already exists", http.StatusConflict, err)
		}
		return model.RoleModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create role", http.StatusInternalServerError, err)
	}
	if err := l.writeAudit(l.ctx, tx, tenantID, actorID, audit, "rbac.role.created", "role", &role.ID, map[string]any{
		"code": role.Code, "name": role.Name,
	}); err != nil {
		return model.RoleModel{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record role creation", http.StatusInternalServerError, err)
	}
	return role, nil
}

func (l *RBACLogic) UpdateRole(actorID, roleID uuid.UUID, name, description string, audit contract.RBACAuditRequest) (model.RoleModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	name = strings.TrimSpace(name)
	description = strings.TrimSpace(description)
	if name == "" || len(name) > 128 || len(description) > 2000 {
		return model.RoleModel{}, apperrors.New(apperrors.CodeInvalidInput, "invalid role name or description", http.StatusBadRequest)
	}
	role, err := l.repo.RoleByID(l.ctx, tx, roleID)
	if err != nil {
		return model.RoleModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load role", http.StatusInternalServerError, err)
	}
	if role == nil {
		return model.RoleModel{}, apperrors.New("ROLE_NOT_FOUND", "role was not found", http.StatusNotFound)
	}
	if role.IsSystem {
		return model.RoleModel{}, apperrors.New("SYSTEM_ROLE_IMMUTABLE", "built-in system roles cannot be modified", http.StatusConflict)
	}
	oldName := role.Name
	if err := l.repo.UpdateRole(l.ctx, tx, role, name, description); err != nil {
		return model.RoleModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update role", http.StatusInternalServerError, err)
	}
	role.Name, role.Description = name, &description
	if err := l.writeAudit(l.ctx, tx, tenantID, actorID, audit, "rbac.role.updated", "role", &role.ID, map[string]any{
		"old_name": oldName, "new_name": role.Name,
	}); err != nil {
		return model.RoleModel{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record role update", http.StatusInternalServerError, err)
	}
	return *role, nil
}

func (l *RBACLogic) GetRolePermissions(roleID uuid.UUID) (model.RoleModel, []string, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	role, err := l.repo.RoleByID(l.ctx, tx, roleID)
	if err != nil {
		return model.RoleModel{}, nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load role", http.StatusInternalServerError, err)
	}
	if role == nil {
		return model.RoleModel{}, nil, apperrors.New("ROLE_NOT_FOUND", "role was not found", http.StatusNotFound)
	}
	codes, err := l.repo.RolePermissionCodes(l.ctx, tx, role.TenantID, role.ID)
	if err != nil {
		return model.RoleModel{}, nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load role permissions", http.StatusInternalServerError, err)
	}
	return *role, codes, nil
}

func (l *RBACLogic) UpdateRolePermissions(actorID, roleID uuid.UUID, permissionCodes []string, audit contract.RBACAuditRequest) ([]string, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	codes, err := normalizePermissionCodes(permissionCodes)
	if err != nil {
		return nil, apperrors.Wrap("INVALID_PERMISSION_CODES", err.Error(), http.StatusBadRequest, err)
	}
	role, err := l.repo.RoleByID(l.ctx, tx, roleID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load role", http.StatusInternalServerError, err)
	}
	if role == nil {
		return nil, apperrors.New("ROLE_NOT_FOUND", "role was not found", http.StatusNotFound)
	}
	if role.IsSystem {
		return nil, apperrors.New("SYSTEM_ROLE_IMMUTABLE", "built-in system role permissions cannot be modified", http.StatusConflict)
	}
	actorPermissions, err := l.repo.EffectivePermissionSet(l.ctx, tx, tenantID, actorID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodePermissionCheckFailed, "could not verify permission delegation", http.StatusInternalServerError, err)
	}
	for _, code := range codes {
		if _, ok := actorPermissions[code]; !ok {
			return nil, apperrors.New("PERMISSION_DELEGATION_DENIED", "you cannot grant a permission you do not possess", http.StatusForbidden)
		}
	}
	if len(codes) > 0 {
		count, err := l.repo.CountPermissionsByCodes(l.ctx, tx, codes)
		if err != nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not validate permissions", http.StatusInternalServerError, err)
		}
		if count != int64(len(codes)) {
			return nil, apperrors.New("UNKNOWN_PERMISSION", "one or more permission codes do not exist", http.StatusBadRequest)
		}
	}
	if err := l.repo.DeleteRolePermissions(l.ctx, tx, tenantID, roleID); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not replace role permissions", http.StatusInternalServerError, err)
	}
	links := make([]model.RolePermissionModel, 0, len(codes))
	for _, code := range codes {
		permission, err := l.repo.PermissionByCode(l.ctx, tx, code)
		if err != nil || permission == nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load permission", http.StatusInternalServerError, err)
		}
		links = append(links, model.RolePermissionModel{
			TenantID: tenantID, RoleID: roleID, PermissionID: permission.ID,
		})
	}
	if len(links) > 0 {
		if err := l.repo.CreateRolePermissions(l.ctx, tx, links); err != nil {
			return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not save role permissions", http.StatusInternalServerError, err)
		}
	}
	if err := l.writeAudit(l.ctx, tx, tenantID, actorID, audit, "rbac.role.permissions_updated", "role", &role.ID, map[string]any{
		"permission_codes": codes,
	}); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record permission update", http.StatusInternalServerError, err)
	}
	return codes, nil
}

func (l *RBACLogic) DeleteRole(actorID, roleID uuid.UUID, audit contract.RBACAuditRequest) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	role, err := l.repo.RoleByID(l.ctx, tx, roleID)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not load role", http.StatusInternalServerError, err)
	}
	if role == nil {
		return apperrors.New("ROLE_NOT_FOUND", "role was not found", http.StatusNotFound)
	}
	if role.IsSystem {
		return apperrors.New("SYSTEM_ROLE_IMMUTABLE", "built-in system roles cannot be deleted", http.StatusConflict)
	}
	assigned, err := l.repo.CountRoleAssignments(l.ctx, tx, role.TenantID, role.ID)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not check role assignments", http.StatusInternalServerError, err)
	}
	if assigned > 0 {
		return apperrors.New("ROLE_IN_USE", "role is assigned to one or more members", http.StatusConflict)
	}
	if err := l.repo.DeleteRole(l.ctx, tx, role); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not delete role", http.StatusInternalServerError, err)
	}
	if err := l.writeAudit(l.ctx, tx, tenantID, actorID, audit, "rbac.role.deleted", "role", &role.ID, map[string]any{
		"code": role.Code, "name": role.Name,
	}); err != nil {
		return apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record role deletion", http.StatusInternalServerError, err)
	}
	return nil
}

func (l *RBACLogic) GetMemberRoles(memberID uuid.UUID) ([]model.RoleModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	member, err := l.repo.MemberByID(l.ctx, tx, tenantID, memberID, false)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load member", http.StatusInternalServerError, err)
	}
	if member == nil {
		return nil, apperrors.New(apperrors.CodeMemberNotFound, "member was not found", http.StatusNotFound)
	}
	roles, err := l.repo.ListMemberRoles(l.ctx, tx, tenantID, memberID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list member roles", http.StatusInternalServerError, err)
	}
	return roles, nil
}

func (l *RBACLogic) UpdateMemberRoles(actorID, memberID uuid.UUID, rawRoleIDs []string, audit contract.RBACAuditRequest) ([]uuid.UUID, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	roleIDs, err := normalizeRoleIDs(rawRoleIDs)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeInvalidRoleIds, err.Error(), http.StatusBadRequest, err)
	}
	member, err := l.repo.MemberByID(l.ctx, tx, tenantID, memberID, true)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load member", http.StatusInternalServerError, err)
	}
	if member == nil {
		return nil, apperrors.New(apperrors.CodeMemberNotFound, "member was not found", http.StatusNotFound)
	}
	currentRoleIDs, err := l.repo.MemberRoleIDs(l.ctx, tx, tenantID, memberID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not load current member roles", http.StatusInternalServerError, err)
	}
	ownerRole, err := l.repo.FindOwnerRoleID(l.ctx, tx, tenantID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not verify owner role", http.StatusInternalServerError, err)
	}
	ownerRoleID, hasOwnerRole := uuid.Nil, false
	if ownerRole != nil {
		ownerRoleID, hasOwnerRole = ownerRole.ID, true
	}
	currentHasOwner := slices.Contains(currentRoleIDs, ownerRoleID) && hasOwnerRole
	requestedHasOwner := slices.Contains(roleIDs, ownerRoleID) && hasOwnerRole
	if currentHasOwner && !requestedHasOwner {
		return nil, apperrors.New("OWNER_ROLE_PROTECTED", "owner role cannot be removed; use a dedicated ownership transfer workflow", http.StatusConflict)
	}
	if requestedHasOwner && !currentHasOwner {
		return nil, apperrors.New("OWNER_ROLE_PROTECTED", "owner role cannot be assigned through member role management", http.StatusConflict)
	}
	if len(roleIDs) == 0 {
		return nil, apperrors.New("ROLE_REQUIRED", "a member must have at least one role", http.StatusBadRequest)
	}
	if len(roleIDs) > 20 {
		return nil, apperrors.New("TOO_MANY_ROLES", "a member can have at most 20 roles", http.StatusBadRequest)
	}
	found, err := l.repo.CountRolesInTenant(l.ctx, tx, tenantID, roleIDs)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not validate roles", http.StatusInternalServerError, err)
	}
	if found != int64(len(roleIDs)) {
		return nil, apperrors.New("ROLE_NOT_IN_TENANT", "one or more roles do not exist in this tenant", http.StatusBadRequest)
	}

	// A manager may only assign roles whose complete permission set is within
	// the manager's own authority. This prevents privilege escalation by
	// assigning a built-in or custom role that grants stronger permissions.
	actorPermissions, err := l.repo.EffectivePermissionSet(l.ctx, tx, tenantID, actorID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodePermissionCheckFailed, "could not verify role delegation", http.StatusInternalServerError, err)
	}
	grants, err := l.repo.RolePermissionGrants(l.ctx, tx, tenantID, roleIDs)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not validate role permissions", http.StatusInternalServerError, err)
	}
	roleGrants := make(map[uuid.UUID]map[string]struct{}, len(roleIDs))
	for _, grant := range grants {
		if roleGrants[grant.RoleID] == nil {
			roleGrants[grant.RoleID] = make(map[string]struct{})
		}
		roleGrants[grant.RoleID][grant.Code] = struct{}{}
	}
	for _, roleID := range roleIDs {
		if !canDelegatePermissions(actorPermissions, roleGrants[roleID]) {
			return nil, apperrors.New(apperrors.CodeRoleDelegationDenied, "you cannot assign a role with permissions you do not possess", http.StatusForbidden)
		}
	}

	if err := l.repo.DeleteMemberRoles(l.ctx, tx, tenantID, memberID); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not replace member roles", http.StatusInternalServerError, err)
	}
	assignments := make([]model.UserRoleModel, 0, len(roleIDs))
	for _, roleID := range roleIDs {
		assignments = append(assignments, model.UserRoleModel{
			TenantID: tenantID, UserID: memberID, RoleID: roleID,
		})
	}
	if err := l.repo.CreateMemberRoles(l.ctx, tx, assignments); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not save member roles", http.StatusInternalServerError, err)
	}
	if err := l.writeAudit(l.ctx, tx, tenantID, actorID, audit, "rbac.member.roles_updated", "user", &memberID, map[string]any{
		"role_ids": roleIDs,
	}); err != nil {
		return nil, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record member role update", http.StatusInternalServerError, err)
	}
	return roleIDs, nil
}

func (l *RBACLogic) writeAudit(ctx context.Context, tx *gorm.DB, tenantID, actorID uuid.UUID, req contract.RBACAuditRequest, action, resourceType string, resourceID *uuid.UUID, details any) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return l.repo.WriteAudit(ctx, tx, contract.RBACAuditLog{
		TenantID: tenantID, ActorID: actorID, Action: action, ResourceType: resourceType,
		ResourceID: resourceID, Details: raw,
		ClientIP: req.ClientIP, UserAgent: req.UserAgent, RequestID: req.RequestID,
	})
}

func normalizeRoleCode(code string) (string, error) {
	code = strings.ToLower(strings.TrimSpace(code))
	if !roleCodePattern.MatchString(code) {
		return "", errors.New("role code must start with a lowercase letter and contain 2-64 lowercase letters, digits or underscores")
	}
	return code, nil
}

func normalizePermissionCodes(input []string) ([]string, error) {
	if len(input) > 200 {
		return nil, errors.New("at most 200 permission codes may be assigned")
	}
	result := make([]string, 0, len(input))
	seen := make(map[string]struct{}, len(input))
	for _, code := range input {
		code = strings.TrimSpace(code)
		if code == "" {
			return nil, errors.New("permission codes cannot be empty")
		}
		if len(code) > 128 {
			return nil, errors.New("permission code is too long")
		}
		if _, exists := seen[code]; exists {
			continue
		}
		seen[code] = struct{}{}
		result = append(result, code)
	}
	return result, nil
}

func normalizeRoleIDs(input []string) ([]uuid.UUID, error) {
	if len(input) > 20 {
		return nil, errors.New("a member can have at most 20 roles")
	}
	result := make([]uuid.UUID, 0, len(input))
	seen := make(map[uuid.UUID]struct{}, len(input))
	for _, raw := range input {
		id, err := uuid.Parse(strings.TrimSpace(raw))
		if err != nil {
			return nil, errors.New("role_ids contains an invalid UUID")
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result, nil
}

func canDelegatePermissions(actorPermissions, targetPermissions map[string]struct{}) bool {
	for code := range targetPermissions {
		if _, ok := actorPermissions[code]; !ok {
			return false
		}
	}
	return true
}

func isUniqueViolation(err error) bool {
	if err == nil {
		return false
	}
	// PostgreSQL duplicate-key errors are wrapped by pgx with SQLSTATE 23505.
	type sqlStater interface{ SQLState() string }
	var stateErr sqlStater
	if errors.As(err, &stateErr) && stateErr.SQLState() == "23505" {
		return true
	}
	return strings.Contains(strings.ToLower(err.Error()), "duplicate key")
}
