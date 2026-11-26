// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/auth 定义的 AuthRepo 接口。
package repo

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AuthRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type AuthRepo struct{}

// NewAuthRepo 构造 auth 模块的 AuthRepo。
func NewAuthRepo() *AuthRepo { return &AuthRepo{} }

// ---------------------------------------------------------------- tenant ---

func (r *AuthRepo) CreateTenant(ctx context.Context, tx *gorm.DB, tenant *model.TenantModel) error {
	return tx.WithContext(ctx).Create(tenant).Error
}

// TenantBySlug 记录不存在时返回 (nil, nil)。
func (r *AuthRepo) TenantBySlug(ctx context.Context, tx *gorm.DB, slug string) (*model.TenantModel, error) {
	var row model.TenantModel
	err := tx.WithContext(ctx).Where("slug = ?", slug).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// TenantByID 记录不存在时返回 (nil, nil)。
func (r *AuthRepo) TenantByID(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.TenantModel, error) {
	var row model.TenantModel
	err := tx.WithContext(ctx).Where("id = ?", tenantID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateTenantName 更名工作空间；记录不存在时返回错误。
func (r *AuthRepo) UpdateTenantName(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, name string) error {
	return tx.WithContext(ctx).Model(&model.TenantModel{}).Where("id = ?", tenantID).
		Updates(map[string]any{"name": name, "updated_at": time.Now().UTC()}).Error
}

func (r *AuthRepo) CreateTenantSettings(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	return tx.WithContext(ctx).
		Exec("INSERT INTO tenant_settings (tenant_id, settings) VALUES (?, '{}'::jsonb)", tenantID).Error
}

// ------------------------------------------------------------------ role ---

func (r *AuthRepo) CreateRole(ctx context.Context, tx *gorm.DB, role *model.RoleModel) error {
	return tx.WithContext(ctx).Create(role).Error
}

// SeedDefaultRoles 创建标准租户角色与权限，SQL 与历史实现逐字一致。
func (r *AuthRepo) SeedDefaultRoles(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) error {
	return seedDefaultRoles(tx.WithContext(ctx), tenantID)
}

func (r *AuthRepo) AssignUserRole(ctx context.Context, tx *gorm.DB, tenantID, userID, roleID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`
        INSERT INTO user_roles (tenant_id, user_id, role_id)
        VALUES (?, ?, ?)
    `, tenantID, userID, roleID).Error
}

func (r *AuthRepo) GrantAllPermissions(ctx context.Context, tx *gorm.DB, tenantID, roleID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`
        INSERT INTO role_permissions (tenant_id, role_id, permission_id)
        SELECT ?, ?, id FROM permissions
        ON CONFLICT DO NOTHING
    `, tenantID, roleID).Error
}

// ------------------------------------------------------------------ user ---

func (r *AuthRepo) CreateUser(ctx context.Context, tx *gorm.DB, user *model.UserModel) error {
	return tx.WithContext(ctx).Create(user).Error
}

// UserByEmail 记录不存在时返回 (nil, nil)。
func (r *AuthRepo) UserByEmail(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, email string) (*model.UserModel, error) {
	var row model.UserModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND email = ?", tenantID, email).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UserByID 记录不存在时返回 (nil, nil)。
func (r *AuthRepo) UserByID(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (*model.UserModel, error) {
	var row model.UserModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, userID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *AuthRepo) UpdateLastLogin(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID, at time.Time) error {
	return tx.WithContext(ctx).Model(&model.UserModel{}).
		Where("tenant_id = ? AND id = ?", tenantID, userID).
		Update("last_login_at", at).Error
}

func (r *AuthRepo) CreateAgentPresence(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(
		"INSERT INTO agent_presence(tenant_id,user_id,status) VALUES(?,?,'away') ON CONFLICT DO NOTHING",
		tenantID, userID).Error
}

// SetAgentPresenceAvailable 登录成功后把当前空间坐席标记为在线；保留已有并发上限。
func (r *AuthRepo) SetAgentPresenceAvailable(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID, at time.Time) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO agent_presence(tenant_id,user_id,status,max_concurrent,last_seen_at,updated_at)
		VALUES(?,?,'available',5,?,?) ON CONFLICT(tenant_id,user_id) DO UPDATE
		SET status='available',last_seen_at=EXCLUDED.last_seen_at,updated_at=EXCLUDED.updated_at`,
		tenantID, userID, at, at).Error
}

func (r *AuthRepo) AddOwnerToDefaultTeam(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO support_team_members(tenant_id,team_id,user_id)
		SELECT ?,id,? FROM support_teams WHERE tenant_id=? AND is_default ON CONFLICT DO NOTHING`,
		tenantID, userID, tenantID).Error
}

func (r *AuthRepo) UserStatus(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (string, error) {
	var status string
	err := tx.WithContext(ctx).Model(&model.UserModel{}).Select("status").
		Where("tenant_id = ? AND id = ?", tenantID, userID).Scan(&status).Error
	return status, err
}

func (r *AuthRepo) TenantStatus(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (string, error) {
	var status string
	err := tx.WithContext(ctx).Raw("SELECT status FROM tenants WHERE id = ?", tenantID).Scan(&status).Error
	return status, err
}

// ---------------------------------------------------------------- account ---

// CreateAccount 写入全局账号；tx 必须是不带租户 RLS 的根 DB。
func (r *AuthRepo) CreateAccount(ctx context.Context, tx *gorm.DB, account *model.AccountModel) error {
	return tx.WithContext(ctx).Create(account).Error
}

// AccountByEmail 记录不存在时返回 (nil, nil)。
func (r *AuthRepo) AccountByEmail(ctx context.Context, tx *gorm.DB, email string) (*model.AccountModel, error) {
	var row model.AccountModel
	err := tx.WithContext(ctx).Where("email = ?", email).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// AccountByID 记录不存在时返回 (nil, nil)。
func (r *AuthRepo) AccountByID(ctx context.Context, tx *gorm.DB, accountID uuid.UUID) (*model.AccountModel, error) {
	var row model.AccountModel
	err := tx.WithContext(ctx).Where("id = ?", accountID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// UpdateAccountPassword 更新全局账号密码。
func (r *AuthRepo) UpdateAccountPassword(ctx context.Context, tx *gorm.DB, accountID uuid.UUID, passwordHash string) error {
	return tx.WithContext(ctx).Model(&model.AccountModel{}).
		Where("id=?", accountID).
		Updates(map[string]any{"password_hash": passwordHash, "updated_at": time.Now().UTC()}).Error
}

// RevokeAccountSessions 撤销账号所有未过期的刷新令牌。
func (r *AuthRepo) RevokeAccountSessions(ctx context.Context, tx *gorm.DB, accountID uuid.UUID, at time.Time) error {
	return tx.WithContext(ctx).Exec(`
		UPDATE refresh_tokens rt SET revoked_at=?
		FROM users u
		WHERE u.account_id=? AND u.tenant_id=rt.tenant_id AND u.id=rt.user_id AND rt.revoked_at IS NULL`, at, accountID).Error
}

// LinkUserAccount 为历史空间内用户补齐全局账号关联。
func (r *AuthRepo) LinkUserAccount(ctx context.Context, tx *gorm.DB, tenantID, userID, accountID uuid.UUID) error {
	return tx.WithContext(ctx).Model(&model.UserModel{}).
		Where("tenant_id=? AND id=? AND account_id IS NULL", tenantID, userID).
		Update("account_id", accountID).Error
}

// UpdateUserPassword 更新空间成员密码。
func (r *AuthRepo) UpdateUserPassword(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID, passwordHash string) error {
	return tx.WithContext(ctx).Model(&model.UserModel{}).
		Where("tenant_id=? AND id=?", tenantID, userID).
		Updates(map[string]any{"password_hash": passwordHash, "updated_at": time.Now().UTC()}).Error
}

// UpdateUserDisplayName 更新空间成员显示名。
func (r *AuthRepo) UpdateUserDisplayName(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID, displayName string) error {
	return tx.WithContext(ctx).Model(&model.UserModel{}).
		Where("tenant_id=? AND id=?", tenantID, userID).
		Updates(map[string]any{"display_name": displayName, "updated_at": time.Now().UTC()}).Error
}

// UpdateUserAvatar 更新空间成员头像。
func (r *AuthRepo) UpdateUserAvatar(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID, avatar string) error {
	return tx.WithContext(ctx).Model(&model.UserModel{}).
		Where("tenant_id=? AND id=?", tenantID, userID).
		Updates(map[string]any{"avatar": avatar, "updated_at": time.Now().UTC()}).Error
}

// UpdateAccountDisplayName 更新全局账号显示名（跨空间同步）。
func (r *AuthRepo) UpdateAccountDisplayName(ctx context.Context, tx *gorm.DB, accountID uuid.UUID, displayName string) error {
	return tx.WithContext(ctx).Model(&model.AccountModel{}).
		Where("id=?", accountID).
		Updates(map[string]any{"display_name": displayName, "updated_at": time.Now().UTC()}).Error
}

// UpdateAccountAvatar 更新全局账号头像（跨空间同步）。
func (r *AuthRepo) UpdateAccountAvatar(ctx context.Context, tx *gorm.DB, accountID uuid.UUID, avatar string) error {
	return tx.WithContext(ctx).Model(&model.AccountModel{}).
		Where("id=?", accountID).
		Updates(map[string]any{"avatar": avatar, "updated_at": time.Now().UTC()}).Error
}

// AccountIDByMembership 为旧 token 解析账号 ID；记录不存在时返回 uuid.Nil。
func (r *AuthRepo) AccountIDByMembership(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (uuid.UUID, error) {
	var accountID uuid.UUID
	err := tx.WithContext(ctx).Model(&model.UserModel{}).Select("account_id").
		Where("tenant_id=? AND id=?", tenantID, userID).Scan(&accountID).Error
	return accountID, err
}

// PersonalTenantByAccount 读取账号的个人空间；不存在时返回 (nil, nil)。
func (r *AuthRepo) PersonalTenantByAccount(ctx context.Context, tx *gorm.DB, accountID uuid.UUID) (*model.TenantModel, error) {
	var row model.TenantModel
	err := tx.WithContext(ctx).Where("personal_account_id = ?", accountID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// ClaimPersonalTenant 将现有工作空间标记为账号的个人空间。
func (r *AuthRepo) ClaimPersonalTenant(ctx context.Context, tx *gorm.DB, tenantID, accountID uuid.UUID) error {
	return tx.WithContext(ctx).Model(&model.TenantModel{}).
		Where("id=? AND (personal_account_id IS NULL OR personal_account_id=?)", tenantID, accountID).
		Update("personal_account_id", accountID).Error
}

// WorkspacesByAccount 通过安全定义函数跨租户读取账号加入的工作空间。
func (r *AuthRepo) WorkspacesByAccount(ctx context.Context, tx *gorm.DB, accountID uuid.UUID) ([]contract.AuthWorkspaceView, error) {
	var scanned []struct {
		TenantID   uuid.UUID
		Name       string
		Slug       string
		MemberID   uuid.UUID
		IsPersonal bool
		RoleCodes  model.StringArray
	}
	err := tx.WithContext(ctx).Raw(`
		SELECT tenant_id, name, slug, member_id, is_personal, role_codes
		FROM account_workspaces(?)`, accountID).Scan(&scanned).Error
	if err != nil {
		return nil, err
	}
	rows := make([]contract.AuthWorkspaceView, 0, len(scanned))
	for _, row := range scanned {
		codes := []string(row.RoleCodes)
		if codes == nil {
			codes = []string{}
		}
		rows = append(rows, contract.AuthWorkspaceView{
			TenantID: row.TenantID, Name: row.Name, Slug: row.Slug,
			MemberID: row.MemberID, IsPersonal: row.IsPersonal, RoleCodes: codes,
		})
	}
	return rows, nil
}

// MembershipByAccount 读取账号在某工作空间内的成员关系；不存在时返回 (nil, nil)。
func (r *AuthRepo) MembershipByAccount(ctx context.Context, tx *gorm.DB, accountID, tenantID uuid.UUID) (*model.UserModel, error) {
	var row model.UserModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND account_id=?", tenantID, accountID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// --------------------------------------------------------- refresh token ---

func (r *AuthRepo) CreateRefreshToken(ctx context.Context, tx *gorm.DB, record *model.RefreshTokenModel) error {
	return tx.WithContext(ctx).Create(record).Error
}

// LockRefreshToken 以 SELECT ... FOR UPDATE 锁定当前 token；记录不存在时返回 (nil, nil)。
func (r *AuthRepo) LockRefreshToken(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, tokenHash string) (*model.RefreshTokenModel, error) {
	var row model.RefreshTokenModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND token_hash = ?", tenantID, tokenHash).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *AuthRepo) RevokeFamily(ctx context.Context, tx *gorm.DB, tenantID, familyID uuid.UUID, at time.Time) error {
	return tx.WithContext(ctx).Model(&model.RefreshTokenModel{}).
		Where("tenant_id = ? AND family_id = ? AND revoked_at IS NULL", tenantID, familyID).
		Update("revoked_at", at).Error
}

func (r *AuthRepo) RevokeToken(ctx context.Context, tx *gorm.DB, id uuid.UUID, at time.Time) error {
	return tx.WithContext(ctx).Model(&model.RefreshTokenModel{}).
		Where("id = ?", id).Update("revoked_at", at).Error
}

func (r *AuthRepo) ReplaceToken(ctx context.Context, tx *gorm.DB, currentID, newID uuid.UUID, at time.Time) error {
	return tx.WithContext(ctx).Model(&model.RefreshTokenModel{}).Where("id = ?", currentID).Updates(map[string]any{
		"revoked_at": at, "replaced_by": newID,
	}).Error
}

func (r *AuthRepo) RevokeActiveByHash(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, tokenHash string, at time.Time) error {
	return tx.WithContext(ctx).Model(&model.RefreshTokenModel{}).
		Where("tenant_id = ? AND token_hash = ? AND revoked_at IS NULL", tenantID, tokenHash).
		Update("revoked_at", at).Error
}

// ---- merged from seed.go ----

// SeedDefaultRoles creates the standard tenant roles. The owner role is created
// by registration; this function creates the other immutable system roles and
// their permission grants. It is safe to call more than once.
func seedDefaultRoles(tx *gorm.DB, tenantID uuid.UUID) error {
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
		if err := tx.Exec(`
            INSERT INTO roles (tenant_id, code, name, description, is_system)
            VALUES (?, ?, ?, ?, true)
            ON CONFLICT (tenant_id, code) DO NOTHING
        `, tenantID, role.Code, role.Name, role.Description).Error; err != nil {
			return fmt.Errorf("seed %s role: %w", role.Code, err)
		}
	}

	if err := tx.Exec(`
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
    `, tenantID).Error; err != nil {
		return fmt.Errorf("seed default role permissions: %w", err)
	}

	// Ensure an existing Owner always has the complete current permission catalog.
	if err := tx.Exec(`
        INSERT INTO role_permissions (tenant_id, role_id, permission_id)
        SELECT r.tenant_id, r.id, p.id
        FROM roles r CROSS JOIN permissions p
        WHERE r.tenant_id = ? AND r.code = 'owner'
        ON CONFLICT DO NOTHING
    `, tenantID).Error; err != nil {
		return fmt.Errorf("ensure owner permissions: %w", err)
	}
	// 默认客服团队按租户初始化，可在注册事务中安全写入。
	if err := tx.Exec(`INSERT INTO support_teams(tenant_id,name,description,is_default)
		VALUES(?, 'General Support', 'Default support team', true)
		ON CONFLICT (tenant_id,name) DO NOTHING`, tenantID).Error; err != nil {
		return fmt.Errorf("seed default support team: %w", err)
	}
	if err := tx.Exec(`INSERT INTO sla_policies(tenant_id,name,first_response_seconds,resolution_seconds,enabled,is_default)
		VALUES(?, 'Standard Support', 900, 86400, true, true)
		ON CONFLICT DO NOTHING`, tenantID).Error; err != nil {
		return fmt.Errorf("seed default SLA policy: %w", err)
	}
	if err := tx.Exec(`INSERT INTO agent_presence(tenant_id,user_id,status)
		SELECT tenant_id,id,'away' FROM users WHERE tenant_id=?
		ON CONFLICT (tenant_id,user_id) DO NOTHING`, tenantID).Error; err != nil {
		return fmt.Errorf("seed agent presence: %w", err)
	}
	if err := tx.Exec(`INSERT INTO support_team_members(tenant_id,team_id,user_id)
		SELECT u.tenant_id,t.id,u.id FROM users u JOIN support_teams t ON t.tenant_id=u.tenant_id AND t.is_default
		WHERE u.tenant_id=? AND EXISTS (
			SELECT 1 FROM user_roles ur JOIN roles r ON r.tenant_id=ur.tenant_id AND r.id=ur.role_id
			WHERE ur.tenant_id=u.tenant_id AND ur.user_id=u.id AND r.code IN ('owner','admin','supervisor','agent')
		) ON CONFLICT DO NOTHING`, tenantID).Error; err != nil {
		return fmt.Errorf("seed default support team members: %w", err)
	}
	return nil
}
