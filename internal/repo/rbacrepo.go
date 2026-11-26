// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/rbac 定义的 RBACRepo 接口。
package repo

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// RBACRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type RBACRepo struct{}

// NewRBACRepo 构造 rbac 模块的 RBACRepo。
func NewRBACRepo() *RBACRepo { return &RBACRepo{} }

// ---------- 默认角色与权限目录 ----------

func (r *RBACRepo) SeedRole(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, code, name, description string) error {
	return tx.WithContext(ctx).Exec(`
            INSERT INTO roles (tenant_id, code, name, description, is_system)
            VALUES (?, ?, ?, ?, true)
            ON CONFLICT (tenant_id, code) DO NOTHING
        `, tenantID, code, name, description).Error
}

func (r *RBACRepo) SeedDefaultRolePermissions(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`
        INSERT INTO role_permissions (tenant_id, role_id, permission_id)
        SELECT r.tenant_id, r.id, p.id
        FROM roles r
        JOIN permissions p ON p.code = ANY(
            CASE r.code
                WHEN 'admin' THEN ARRAY[
                    'tenant.read','tenant.update','users.read','users.manage','roles.manage',
                     'customers.read','customers.manage','crm.segments.manage','crm.followups.manage','crm.lifecycle.manage','crm.analytics.read','marketing.read','marketing.manage','marketing.send','conversations.read','conversations.manage','conversations.assign',
                     'conversations.reply','channels.read','channels.manage','api_keys.manage',
                     'knowledge.read','knowledge.manage','knowledge.search','ai.config.manage',
                     'analytics.read','analytics.reports.manage','audit.read',
                     'support.presence.manage','support.teams.manage','support.notes.read','support.notes.write','support.quick_replies.manage','support.sla.manage','support.analytics.read',
                     'workflows.read','workflows.manage','workflows.runs.read'
                ]::text[]
                WHEN 'supervisor' THEN ARRAY[
                     'users.read','customers.read','customers.manage','crm.segments.manage','crm.followups.manage','crm.lifecycle.manage','crm.analytics.read','marketing.read','marketing.manage','marketing.send','conversations.read','conversations.manage',
                    'conversations.assign','conversations.reply','channels.read','knowledge.read','knowledge.search','analytics.read','analytics.reports.manage',
                    'support.presence.manage','support.teams.manage','support.notes.read','support.notes.write','support.quick_replies.manage','support.sla.manage','support.analytics.read',
                    'workflows.read','workflows.manage','workflows.runs.read'
                ]::text[]
                WHEN 'agent' THEN ARRAY[
                    'customers.read','crm.followups.manage','crm.analytics.read','marketing.read','marketing.manage','marketing.send','conversations.read','conversations.reply','knowledge.read','knowledge.search',
                    'support.presence.manage','support.notes.read','support.notes.write','workflows.read','workflows.runs.read'
                ]::text[]
                WHEN 'viewer' THEN ARRAY[
                    'tenant.read','users.read','customers.read','crm.analytics.read','marketing.read','marketing.manage','marketing.send','conversations.read',
                    'knowledge.read','knowledge.search','analytics.read','support.notes.read','support.analytics.read','workflows.read','workflows.runs.read'
                ]::text[]
                ELSE ARRAY[]::text[]
            END
        )
        WHERE r.tenant_id = ? AND r.code IN ('admin','supervisor','agent','viewer')
        ON CONFLICT DO NOTHING
    `, tenantID).Error
}

func (r *RBACRepo) EnsureOwnerPermissions(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`
        INSERT INTO role_permissions (tenant_id, role_id, permission_id)
        SELECT r.tenant_id, r.id, p.id
        FROM roles r CROSS JOIN permissions p
        WHERE r.tenant_id = ? AND r.code = 'owner'
        ON CONFLICT DO NOTHING
    `, tenantID).Error
}

func (r *RBACRepo) SeedSupportTeam(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO support_teams(tenant_id,name,description,is_default)
		VALUES(?, 'General Support', 'Default support team', true)
		ON CONFLICT (tenant_id,name) DO NOTHING`, tenantID).Error
}

func (r *RBACRepo) SeedSLAPolicy(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO sla_policies(tenant_id,name,first_response_seconds,resolution_seconds,enabled,is_default)
		VALUES(?, 'Standard Support', 900, 86400, true, true)
		ON CONFLICT DO NOTHING`, tenantID).Error
}

func (r *RBACRepo) SeedAgentPresence(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO agent_presence(tenant_id,user_id,status)
		SELECT tenant_id,id,'away' FROM users WHERE tenant_id=?
		ON CONFLICT (tenant_id,user_id) DO NOTHING`, tenantID).Error
}

func (r *RBACRepo) SeedSupportTeamMembers(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO support_team_members(tenant_id,team_id,user_id)
		SELECT u.tenant_id,t.id,u.id FROM users u JOIN support_teams t ON t.tenant_id=u.tenant_id AND t.is_default
		WHERE u.tenant_id=? AND EXISTS (
			SELECT 1 FROM user_roles ur JOIN roles r ON r.tenant_id=ur.tenant_id AND r.id=ur.role_id
			WHERE ur.tenant_id=u.tenant_id AND ur.user_id=u.id AND r.code IN ('owner','admin','supervisor','agent')
		) ON CONFLICT DO NOTHING`, tenantID).Error
}

// ---------- 权限判定 ----------

func (r *RBACRepo) EffectivePermissionSet(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (map[string]struct{}, error) {
	var codes []string
	err := tx.WithContext(ctx).Raw(`
		SELECT DISTINCT p.code
		FROM user_roles ur
		JOIN role_permissions rp
		  ON rp.tenant_id = ur.tenant_id AND rp.role_id = ur.role_id
		JOIN permissions p ON p.id = rp.permission_id
		WHERE ur.tenant_id = ? AND ur.user_id = ?
		ORDER BY p.code
	`, tenantID, userID).Scan(&codes).Error
	if err != nil {
		return nil, err
	}
	set := make(map[string]struct{}, len(codes))
	for _, code := range codes {
		set[code] = struct{}{}
	}
	return set, nil
}

// FindOwnerRoleID 返回租户的 owner 角色；不存在时返回 (nil, nil)。
func (r *RBACRepo) FindOwnerRoleID(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.RoleModel, error) {
	var role model.RoleModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND code = 'owner' AND is_system = true", tenantID).First(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// ---------- 角色管理 ----------

func (r *RBACRepo) ListRoles(ctx context.Context, tx *gorm.DB) ([]model.RoleModel, error) {
	var roles []model.RoleModel
	err := tx.WithContext(ctx).Select("id, tenant_id, code, name, description, is_system, created_at").
		Order("is_system DESC, code ASC").Find(&roles).Error
	return roles, err
}

func (r *RBACRepo) ListPermissions(ctx context.Context, tx *gorm.DB) ([]model.PermissionModel, error) {
	var permissions []model.PermissionModel
	err := tx.WithContext(ctx).Select("id, code, description").Order("code ASC").Find(&permissions).Error
	return permissions, err
}

func (r *RBACRepo) CreateRole(ctx context.Context, tx *gorm.DB, role model.RoleModel) error {
	return tx.WithContext(ctx).Create(&role).Error
}

// RoleByID 返回角色；不存在时返回 (nil, nil)。
func (r *RBACRepo) RoleByID(ctx context.Context, tx *gorm.DB, roleID uuid.UUID) (*model.RoleModel, error) {
	var role model.RoleModel
	err := tx.WithContext(ctx).Where("id = ?", roleID).First(&role).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &role, nil
}

func (r *RBACRepo) UpdateRole(ctx context.Context, tx *gorm.DB, role *model.RoleModel, name, description string) error {
	return tx.WithContext(ctx).Model(role).Updates(map[string]any{
		"name": name, "description": description,
	}).Error
}

func (r *RBACRepo) RolePermissionCodes(ctx context.Context, tx *gorm.DB, tenantID, roleID uuid.UUID) ([]string, error) {
	var codes []string
	err := tx.WithContext(ctx).Raw(`
		SELECT p.code
		FROM role_permissions rp
		JOIN permissions p ON p.id = rp.permission_id
		WHERE rp.tenant_id = ? AND rp.role_id = ?
		ORDER BY p.code
	`, tenantID, roleID).Scan(&codes).Error
	return codes, err
}

func (r *RBACRepo) CountPermissionsByCodes(ctx context.Context, tx *gorm.DB, codes []string) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.PermissionModel{}).Where("code IN ?", codes).Count(&count).Error
	return count, err
}

// PermissionByCode 返回权限；不存在时返回 (nil, nil)。
func (r *RBACRepo) PermissionByCode(ctx context.Context, tx *gorm.DB, code string) (*model.PermissionModel, error) {
	var permission model.PermissionModel
	err := tx.WithContext(ctx).Where("code = ?", code).First(&permission).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &permission, nil
}

func (r *RBACRepo) DeleteRolePermissions(ctx context.Context, tx *gorm.DB, tenantID, roleID uuid.UUID) error {
	return tx.WithContext(ctx).Where("tenant_id = ? AND role_id = ?", tenantID, roleID).
		Delete(&model.RolePermissionModel{}).Error
}

func (r *RBACRepo) CreateRolePermissions(ctx context.Context, tx *gorm.DB, links []model.RolePermissionModel) error {
	return tx.WithContext(ctx).Create(&links).Error
}

func (r *RBACRepo) CountRoleAssignments(ctx context.Context, tx *gorm.DB, tenantID, roleID uuid.UUID) (int64, error) {
	var assigned int64
	err := tx.WithContext(ctx).Model(&model.UserRoleModel{}).Where("tenant_id = ? AND role_id = ?", tenantID, roleID).Count(&assigned).Error
	return assigned, err
}

func (r *RBACRepo) DeleteRole(ctx context.Context, tx *gorm.DB, role *model.RoleModel) error {
	return tx.WithContext(ctx).Delete(role).Error
}

// ---------- 成员角色管理 ----------

// MemberByID 返回成员；不存在时返回 (nil, nil)。
func (r *RBACRepo) MemberByID(ctx context.Context, tx *gorm.DB, tenantID, memberID uuid.UUID, lock bool) (*model.UserModel, error) {
	var member model.UserModel
	q := tx.WithContext(ctx)
	if lock {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := q.Where("tenant_id = ? AND id = ?", tenantID, memberID).First(&member).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &member, nil
}

func (r *RBACRepo) MemberRoleIDs(ctx context.Context, tx *gorm.DB, tenantID, memberID uuid.UUID) ([]uuid.UUID, error) {
	var currentRoleIDs []uuid.UUID
	err := tx.WithContext(ctx).Model(&model.UserRoleModel{}).Where("tenant_id = ? AND user_id = ?", tenantID, memberID).
		Pluck("role_id", &currentRoleIDs).Error
	return currentRoleIDs, err
}

func (r *RBACRepo) ListMemberRoles(ctx context.Context, tx *gorm.DB, tenantID, memberID uuid.UUID) ([]model.RoleModel, error) {
	var roles []model.RoleModel
	err := tx.WithContext(ctx).Table("roles").
		Select("roles.id, roles.tenant_id, roles.code, roles.name, roles.description, roles.is_system, roles.created_at").
		Joins("JOIN user_roles ur ON ur.tenant_id = roles.tenant_id AND ur.role_id = roles.id").
		Where("ur.tenant_id = ? AND ur.user_id = ?", tenantID, memberID).
		Order("roles.is_system DESC, roles.code ASC").Scan(&roles).Error
	return roles, err
}

func (r *RBACRepo) CountRolesInTenant(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, roleIDs []uuid.UUID) (int64, error) {
	var found int64
	err := tx.WithContext(ctx).Model(&model.RoleModel{}).Where("tenant_id = ? AND id IN ?", tenantID, roleIDs).Count(&found).Error
	return found, err
}

func (r *RBACRepo) RolePermissionGrants(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, roleIDs []uuid.UUID) ([]contract.RBACRoleGrant, error) {
	var grants []contract.RBACRoleGrant
	err := tx.WithContext(ctx).Table("role_permissions rp").
		Select("rp.role_id, p.code").
		Joins("JOIN permissions p ON p.id = rp.permission_id").
		Where("rp.tenant_id = ? AND rp.role_id IN ?", tenantID, roleIDs).
		Scan(&grants).Error
	return grants, err
}

func (r *RBACRepo) DeleteMemberRoles(ctx context.Context, tx *gorm.DB, tenantID, memberID uuid.UUID) error {
	return tx.WithContext(ctx).Where("tenant_id = ? AND user_id = ?", tenantID, memberID).
		Delete(&model.UserRoleModel{}).Error
}

func (r *RBACRepo) CreateMemberRoles(ctx context.Context, tx *gorm.DB, assignments []model.UserRoleModel) error {
	return tx.WithContext(ctx).Create(&assignments).Error
}

// ---------- 审计日志 ----------

func (r *RBACRepo) WriteAudit(ctx context.Context, tx *gorm.DB, entry contract.RBACAuditLog) error {
	ip, userAgent, requestID := entry.ClientIP, entry.UserAgent, entry.RequestID
	var resourceIDValue any
	if entry.ResourceID != nil {
		resourceIDValue = *entry.ResourceID
	}
	return tx.WithContext(ctx).Exec(`
		INSERT INTO audit_logs
			(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id,
			 ip_address, user_agent, request_id, details)
		VALUES
			(?, ?, 'user', ?, ?, ?, ?, NULLIF(?, '')::inet,
			 NULLIF(?, ''), NULLIF(?, ''), ?::jsonb)
	`, uuid.New(), entry.TenantID, entry.ActorID, entry.Action, entry.ResourceType, resourceIDValue,
		ip, userAgent, requestID, string(entry.Details)).Error
}
