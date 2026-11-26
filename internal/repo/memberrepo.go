// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/member 定义的 MemberRepo 接口。
package repo

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// MemberRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type MemberRepo struct{}

// NewMemberRepo 构造 member 模块的 MemberRepo。
func NewMemberRepo() *MemberRepo { return &MemberRepo{} }

// CountMembers 统计符合查询条件的成员数。
func (r *MemberRepo) CountMembers(ctx context.Context, tx *gorm.DB, f contract.MemberMemberFilter) (int64, error) {
	q := tx.WithContext(ctx).Model(&model.UserModel{}).Where("tenant_id = ?", f.TenantID)
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Search != "" {
		like := "%" + memberEscapeLike(f.Search) + "%"
		q = q.Where("email ILIKE ? OR display_name ILIKE ?", like, like)
	}
	var total int64
	err := q.Count(&total).Error
	return total, err
}

// ListMembers 读取成员基础信息。
func (r *MemberRepo) ListMembers(ctx context.Context, tx *gorm.DB, f contract.MemberMemberFilter) ([]model.UserModel, error) {
	q := tx.WithContext(ctx).Model(&model.UserModel{}).Where("tenant_id = ?", f.TenantID)
	if f.Status != "" {
		q = q.Where("status = ?", f.Status)
	}
	if f.Search != "" {
		like := "%" + memberEscapeLike(f.Search) + "%"
		q = q.Where("email ILIKE ? OR display_name ILIKE ?", like, like)
	}
	var users []model.UserModel
	err := q.Select("id,email,display_name,COALESCE(avatar,'') AS avatar,status,last_login_at,created_at").
		Order("created_at DESC").Offset(pagination.Offset(f.Page, f.Size)).Limit(f.Size).Find(&users).Error
	return users, err
}

// RolesForUser 读取指定成员的角色。
func (r *MemberRepo) RolesForUser(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) ([]contract.MemberRoleItem, error) {
	var roles []contract.MemberRoleItem
	err := tx.WithContext(ctx).Table("roles").Select("roles.id,roles.code,roles.name,roles.is_system").
		Joins("JOIN user_roles ur ON ur.tenant_id=roles.tenant_id AND ur.role_id=roles.id").
		Where("ur.tenant_id=? AND ur.user_id=?", tenantID, userID).Scan(&roles).Error
	return roles, err
}

// UserByID 读取成员；forUpdate 时加行锁。
func (r *MemberRepo) UserByID(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID, forUpdate bool) (*model.UserModel, error) {
	q := tx.WithContext(ctx).Where("tenant_id=? AND id=?", tenantID, id)
	if forUpdate {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var user model.UserModel
	err := q.First(&user).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// UserByEmailForUpdate 以写锁读取邮箱对应的成员。
func (r *MemberRepo) UserByEmailForUpdate(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, email string) (*model.UserModel, error) {
	var user model.UserModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id=? AND email=?", tenantID, email).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// CountAcceptedInvitations 统计已接受的邀请数。
func (r *MemberRepo) CountAcceptedInvitations(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.MemberInvitationModel{}).
		Where("tenant_id=? AND user_id=? AND accepted_at IS NOT NULL", tenantID, userID).Count(&count).Error
	return count, err
}

// CountPendingInvitations 统计仍有效的待接受邀请数。
func (r *MemberRepo) CountPendingInvitations(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.MemberInvitationModel{}).
		Where("tenant_id=? AND user_id=? AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at>now()", tenantID, userID).
		Count(&count).Error
	return count, err
}

// RefreshInvitedUser 刷新可复用邀请账号的字段。
func (r *MemberRepo) RefreshInvitedUser(ctx context.Context, tx *gorm.DB, user *model.UserModel, passwordHash, name string) error {
	return tx.WithContext(ctx).Model(user).Updates(map[string]any{
		"password_hash": passwordHash, "display_name": name, "status": "invited",
	}).Error
}

// DeleteUserRoles 删除成员已有角色。
func (r *MemberRepo) DeleteUserRoles(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) error {
	return tx.WithContext(ctx).Where("tenant_id=? AND user_id=?", tenantID, userID).Delete(&model.UserRoleModel{}).Error
}

// CreateUser 创建成员账号。
func (r *MemberRepo) CreateUser(ctx context.Context, tx *gorm.DB, user model.UserModel) error {
	return tx.WithContext(ctx).Create(&user).Error
}

// CreateUserRoles 写入成员角色。
func (r *MemberRepo) CreateUserRoles(ctx context.Context, tx *gorm.DB, assignments []model.UserRoleModel) error {
	return tx.WithContext(ctx).Create(&assignments).Error
}

// CreateInvitation 写入邀请记录。
func (r *MemberRepo) CreateInvitation(ctx context.Context, tx *gorm.DB, inv model.MemberInvitationModel) error {
	return tx.WithContext(ctx).Create(&inv).Error
}

// WriteAudit 写入用户操作审计记录。
func (r *MemberRepo) WriteAudit(ctx context.Context, tx *gorm.DB, tenantID, actorID uuid.UUID, action string, resourceID uuid.UUID, details any, req contract.MemberRequestInfo) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return tx.WithContext(ctx).Exec(`
		INSERT INTO audit_logs
		(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id,
		 ip_address, user_agent, request_id, details)
		VALUES (?, ?, 'user', ?, ?, 'user', ?, NULLIF(?, '')::inet,
		        NULLIF(?, ''), NULLIF(?, ''), ?::jsonb)
	`, uuid.New(), tenantID, actorID, action, resourceID, req.IP, req.UserAgent, req.RequestID, string(raw)).Error
}

// CountRoleMembers 统计角色授权数量。
func (r *MemberRepo) CountRoleMembers(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, roleIDs []uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.RoleModel{}).Where("tenant_id = ? AND id IN ?", tenantID, roleIDs).Count(&count).Error
	return count, err
}

// CountOwnerRoles 统计角色列表中的 owner 角色数量。
func (r *MemberRepo) CountOwnerRoles(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, roleIDs []uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.RoleModel{}).Where("tenant_id = ? AND id IN ? AND code = 'owner'", tenantID, roleIDs).Count(&count).Error
	return count, err
}

// ActorPermissionCodes 读取操作者拥有的权限码。
func (r *MemberRepo) ActorPermissionCodes(ctx context.Context, tx *gorm.DB, tenantID, actorID uuid.UUID) ([]string, error) {
	var codes []string
	err := tx.WithContext(ctx).Raw(`
		SELECT DISTINCT p.code FROM user_roles ur
		JOIN role_permissions rp ON rp.tenant_id=ur.tenant_id AND rp.role_id=ur.role_id
		JOIN permissions p ON p.id=rp.permission_id
		WHERE ur.tenant_id=? AND ur.user_id=?
	`, tenantID, actorID).Scan(&codes).Error
	return codes, err
}

// RolePermissionGrants 读取待授予角色包含的权限码。
func (r *MemberRepo) RolePermissionGrants(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, roleIDs []uuid.UUID) ([]contract.MemberRoleGrant, error) {
	var grants []contract.MemberRoleGrant
	err := tx.WithContext(ctx).Table("role_permissions rp").Select("rp.role_id,p.code").
		Joins("JOIN permissions p ON p.id=rp.permission_id").
		Where("rp.tenant_id=? AND rp.role_id IN ?", tenantID, roleIDs).Scan(&grants).Error
	return grants, err
}

// InvitationByTokenForUpdate 按 token 哈希以写锁读取邀请。
func (r *MemberRepo) InvitationByTokenForUpdate(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, hash string) (*model.MemberInvitationModel, error) {
	var inv model.MemberInvitationModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id=? AND token_hash=?", tenantID, hash).First(&inv).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

// AcceptInvitation 标记邀请已接受。
func (r *MemberRepo) AcceptInvitation(ctx context.Context, tx *gorm.DB, inv *model.MemberInvitationModel, at time.Time) error {
	return tx.WithContext(ctx).Model(inv).Update("accepted_at", at).Error
}

// ActivateUser 激活受邀成员。
func (r *MemberRepo) ActivateUser(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID, passwordHash, name string) (int64, error) {
	res := tx.WithContext(ctx).Model(&model.UserModel{}).Where("tenant_id=? AND id=? AND status='invited'", tenantID, userID).
		Updates(map[string]any{"password_hash": passwordHash, "display_name": name, "status": "active"})
	return res.RowsAffected, res.Error
}

// InsertAgentPresence 初始化客服在线状态。
func (r *MemberRepo) InsertAgentPresence(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO agent_presence(tenant_id,user_id,status) VALUES(?,?,'away') ON CONFLICT DO NOTHING`, tenantID, userID).Error
}

// InsertDefaultTeamMember 将新成员加入默认支持组。
func (r *MemberRepo) InsertDefaultTeamMember(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO support_team_members(tenant_id,team_id,user_id)
		SELECT ?,id,? FROM support_teams WHERE tenant_id=? AND is_default ON CONFLICT DO NOTHING`, tenantID, userID, tenantID).Error
}

// WriteSystemAudit 写入系统操作审计记录。
func (r *MemberRepo) WriteSystemAudit(ctx context.Context, tx *gorm.DB, tenantID, resourceID uuid.UUID, action string) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO audit_logs(id,tenant_id,actor_type,actor_id,action,resource_type,resource_id,details)
		VALUES(?,?,'system',NULL,?,'user',?, '{}'::jsonb)`, uuid.New(), tenantID, action, resourceID).Error
}

// ListPendingInvitations 读取仍有效的邀请列表。
func (r *MemberRepo) ListPendingInvitations(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) ([]contract.MemberInvitationItem, error) {
	var rows []contract.MemberInvitationItem
	err := tx.WithContext(ctx).Model(&model.MemberInvitationModel{}).Select("id,email,user_id,expires_at,created_at").
		Where("tenant_id=? AND accepted_at IS NULL AND revoked_at IS NULL AND expires_at>now()", tenantID).
		Order("created_at DESC").Find(&rows).Error
	return rows, err
}

// InvitationByIDForUpdate 按 ID 以写锁读取邀请。
func (r *MemberRepo) InvitationByIDForUpdate(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.MemberInvitationModel, error) {
	var inv model.MemberInvitationModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id=? AND id=?", tenantID, id).First(&inv).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &inv, nil
}

// RevokeInvitation 标记邀请已撤销。
func (r *MemberRepo) RevokeInvitation(ctx context.Context, tx *gorm.DB, inv *model.MemberInvitationModel, at time.Time) error {
	return tx.WithContext(ctx).Model(inv).Update("revoked_at", at).Error
}

// DisableInvitedUser 将被邀请账号置为 disabled。
func (r *MemberRepo) DisableInvitedUser(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) error {
	return tx.WithContext(ctx).Model(&model.UserModel{}).Where("tenant_id=? AND id=? AND status='invited'", tenantID, userID).Update("status", "disabled").Error
}

// UpdateUserStatus 更新成员状态。
func (r *MemberRepo) UpdateUserStatus(ctx context.Context, tx *gorm.DB, user *model.UserModel, status string) error {
	return tx.WithContext(ctx).Model(user).Update("status", status).Error
}

// RevokeUserSessions 撤销成员未过期的刷新令牌。
func (r *MemberRepo) RevokeUserSessions(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID, at time.Time) error {
	return tx.WithContext(ctx).Model(&model.RefreshTokenModel{}).
		Where("tenant_id=? AND user_id=? AND revoked_at IS NULL", tenantID, userID).
		Update("revoked_at", at).Error
}

// OwnerRole 读取系统 owner 角色。
func (r *MemberRepo) OwnerRole(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.RoleModel, error) {
	var role model.RoleModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND code='owner' AND is_system=true", tenantID).First(&role).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// AdminRole 读取系统 admin 角色。
func (r *MemberRepo) AdminRole(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.RoleModel, error) {
	var role model.RoleModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND code='admin' AND is_system=true", tenantID).First(&role).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &role, nil
}

// OwnerRoleID 以 Select 形式读取 owner 角色 ID，保持原有查询语义。
func (r *MemberRepo) OwnerRoleID(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (uuid.UUID, error) {
	var ownerID uuid.UUID
	err := tx.WithContext(ctx).Model(&model.RoleModel{}).Select("id").Where("tenant_id=? AND code='owner' AND is_system=true", tenantID).Scan(&ownerID).Error
	return ownerID, err
}

// HasRole 判断成员是否拥有指定角色。
func (r *MemberRepo) HasRole(ctx context.Context, tx *gorm.DB, tenantID, userID, roleID uuid.UUID) (bool, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.UserRoleModel{}).Where("tenant_id=? AND user_id=? AND role_id=?", tenantID, userID, roleID).Count(&count).Error
	return count > 0, err
}

// UserRoleForUpdate 以写锁读取成员的指定角色授权。
func (r *MemberRepo) UserRoleForUpdate(ctx context.Context, tx *gorm.DB, tenantID, userID, roleID uuid.UUID) (*model.UserRoleModel, error) {
	var ur model.UserRoleModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id=? AND user_id=? AND role_id=?", tenantID, userID, roleID).First(&ur).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &ur, nil
}

// ActiveUserForUpdate 以写锁读取 active 状态的成员。
func (r *MemberRepo) ActiveUserForUpdate(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.UserModel, error) {
	var user model.UserModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id=? AND id=? AND status='active'", tenantID, id).First(&user).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &user, nil
}

// GrantOwnerRole 为新 owner 写入角色；重复键错误交由调用方按原逻辑忽略。
func (r *MemberRepo) GrantOwnerRole(ctx context.Context, tx *gorm.DB, tenantID, userID, roleID uuid.UUID) error {
	return tx.WithContext(ctx).Create(&model.UserRoleModel{TenantID: tenantID, UserID: userID, RoleID: roleID}).Error
}

// GrantAdminRole 为原 owner 补 admin 角色（冲突忽略）。
func (r *MemberRepo) GrantAdminRole(ctx context.Context, tx *gorm.DB, tenantID, userID, roleID uuid.UUID) error {
	return tx.WithContext(ctx).Clauses(clause.OnConflict{DoNothing: true}).
		Create(&model.UserRoleModel{TenantID: tenantID, UserID: userID, RoleID: roleID}).Error
}

// DeleteUserRole 删除成员角色授权。
func (r *MemberRepo) DeleteUserRole(ctx context.Context, tx *gorm.DB, tenantID, userID, roleID uuid.UUID) error {
	return tx.WithContext(ctx).Where("tenant_id=? AND user_id=? AND role_id=?", tenantID, userID, roleID).Delete(&model.UserRoleModel{}).Error
}

// ------------------------------------------------------- workspace links ---

// CreateWorkspaceInviteLink 写入角色绑定的可分享邀请链接。
func (r *MemberRepo) CreateWorkspaceInviteLink(ctx context.Context, tx *gorm.DB, link model.WorkspaceInviteLinkModel) error {
	return tx.WithContext(ctx).Create(&link).Error
}

// WorkspaceInviteLinkByTokenForUpdate 按 token 哈希以写锁读取邀请链接。
func (r *MemberRepo) WorkspaceInviteLinkByTokenForUpdate(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, hash string) (*model.WorkspaceInviteLinkModel, error) {
	var link model.WorkspaceInviteLinkModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id=? AND token_hash=?", tenantID, hash).First(&link).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &link, nil
}

// TenantByID 读取当前租户信息；不存在时返回 (nil, nil)。
func (r *MemberRepo) TenantByID(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.TenantModel, error) {
	var row model.TenantModel
	err := tx.WithContext(ctx).Where("id=?", tenantID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// RoleNamesByIDs 读取角色名称；顺序按名称稳定输出。
func (r *MemberRepo) RoleNamesByIDs(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, roleIDs []uuid.UUID) ([]string, error) {
	if len(roleIDs) == 0 {
		return []string{}, nil
	}
	var names []string
	err := tx.WithContext(ctx).Model(&model.RoleModel{}).Select("name").
		Where("tenant_id=? AND id IN ?", tenantID, roleIDs).Order("name").Scan(&names).Error
	return names, err
}

// MarkWorkspaceInviteUsed 递增邀请链接使用次数。
func (r *MemberRepo) MarkWorkspaceInviteUsed(ctx context.Context, tx *gorm.DB, id uuid.UUID) error {
	return tx.WithContext(ctx).Model(&model.WorkspaceInviteLinkModel{}).
		Where("id=?", id).UpdateColumn("used_count", gorm.Expr("used_count + 1")).Error
}

// UserByAccountForUpdate 按全局账号读取空间内成员；不存在时返回 (nil, nil)。
func (r *MemberRepo) UserByAccountForUpdate(ctx context.Context, tx *gorm.DB, tenantID, accountID uuid.UUID) (*model.UserModel, error) {
	var row model.UserModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id=? AND account_id=?", tenantID, accountID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// ActivateMembership 激活或复用空间成员关系，并绑定全局账号。
func (r *MemberRepo) ActivateMembership(ctx context.Context, tx *gorm.DB, tenantID, userID, accountID uuid.UUID, passwordHash, name string) (int64, error) {
	res := tx.WithContext(ctx).Model(&model.UserModel{}).
		Where("tenant_id=? AND id=?", tenantID, userID).
		Updates(map[string]any{
			"account_id": accountID, "password_hash": passwordHash,
			"display_name": name, "status": "active",
		})
	return res.RowsAffected, res.Error
}

// CleanupMembership 清除成员在工作空间内的权限、在线状态与客服组关系。
func (r *MemberRepo) CleanupMembership(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) error {
	if err := tx.WithContext(ctx).Exec("DELETE FROM user_roles WHERE tenant_id=? AND user_id=?", tenantID, userID).Error; err != nil {
		return err
	}
	if err := tx.WithContext(ctx).Exec("DELETE FROM agent_presence WHERE tenant_id=? AND user_id=?", tenantID, userID).Error; err != nil {
		return err
	}
	return tx.WithContext(ctx).Exec("DELETE FROM support_team_members WHERE tenant_id=? AND user_id=?", tenantID, userID).Error
}

// IsPersonalMembership 判断成员是否处在自己创建/拥有的个人空间。
func (r *MemberRepo) IsPersonalMembership(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (bool, error) {
	var exists bool
	err := tx.WithContext(ctx).Raw(`
		SELECT EXISTS (
			SELECT 1 FROM tenants t
			JOIN users u ON u.tenant_id = t.id
			WHERE t.id=? AND u.id=? AND u.account_id IS NOT NULL AND t.personal_account_id=u.account_id
		)`, tenantID, userID).Scan(&exists).Error
	return exists, err
}

// NeutralizeMemberReferences 清理未级联的引用数据（analytics_saved_reports、api_keys、tickets）。
// 历史数据可能仍为旧 FK 行为，应用层统一 SET NULL 保证成员行可删除；新库外键已级联时这些语句无副作用。
func (r *MemberRepo) NeutralizeMemberReferences(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) error {
	queries := []string{
		"UPDATE analytics_saved_reports SET created_by=NULL WHERE tenant_id=? AND created_by=?",
		"UPDATE api_keys SET created_by=NULL WHERE tenant_id=? AND created_by=?",
		"UPDATE tickets SET assigned_user_id=NULL, created_by=NULL WHERE tenant_id=? AND (assigned_user_id=? OR created_by=?)",
	}
	for _, q := range queries {
		args := []any{tenantID, userID}
		if strings.Contains(q, "OR") {
			args = []any{tenantID, userID, userID}
		}
		if err := tx.WithContext(ctx).Exec(q, args...).Error; err != nil {
			return err
		}
	}
	return nil
}

// DeleteMember 删除成员行。调用方必须先清理带 RESTRICT/NO ACTION 外键的引用数据，
// CASCADE 约束（user_roles、agent_presence、support_team_members、refresh_tokens、member_invitations）自动级联。
func (r *MemberRepo) DeleteMember(ctx context.Context, tx *gorm.DB, tenantID, userID uuid.UUID) (int64, error) {
	res := tx.WithContext(ctx).Where("tenant_id=? AND id=?", tenantID, userID).Delete(&model.UserModel{})
	return res.RowsAffected, res.Error
}

func memberEscapeLike(v string) string {
	v = strings.ReplaceAll(v, "%", "\\%")
	return strings.ReplaceAll(v, "_", "\\_")
}
