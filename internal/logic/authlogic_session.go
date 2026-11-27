// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func (l *AuthLogic) Me(userID uuid.UUID) (contract.AuthUserView, contract.AuthTenantView, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tenantID := scope.TenantID
	user, tenantView, err := l.me(l.ctx, userID, tenantID)
	return user, tenantView, authAppError(err)
}

func (l *AuthLogic) me(ctx context.Context, userID, tenantID uuid.UUID) (contract.AuthUserView, contract.AuthTenantView, error) {
	tx := l.db.WithContext(ctx).Begin()

	if tx.Error != nil {
		return contract.AuthUserView{}, contract.AuthTenantView{}, tx.Error
	}
	defer tx.Rollback()
	if err := tenant.SetContext(tx, tenantID); err != nil {
		return contract.AuthUserView{}, contract.AuthTenantView{}, err
	}

	user, err := l.repo.UserByID(ctx, tx, tenantID, userID)
	if err != nil || user == nil {
		return contract.AuthUserView{}, contract.AuthTenantView{}, errInvalidCredentials
	}
	if user.Status != "active" {
		return contract.AuthUserView{}, contract.AuthTenantView{}, errInactiveAccount
	}
	tenantRow, err := l.repo.TenantByID(ctx, tx, tenantID)
	if err != nil || tenantRow == nil || tenantRow.Status != "active" {
		return contract.AuthUserView{}, contract.AuthTenantView{}, errInactiveAccount
	}
	if err := tx.Commit().Error; err != nil {
		return contract.AuthUserView{}, contract.AuthTenantView{}, err
	}

	return contract.AuthUserView{ID: user.ID.String(), Email: user.Email, DisplayName: user.DisplayName, Avatar: authAvatarValue(user.Avatar), Status: user.Status},
		contract.AuthTenantView{ID: tenantRow.ID.String(), Name: tenantRow.Name, Slug: tenantRow.Slug}, nil
}

// Workspaces 返回账号加入的所有可用工作空间。
func (l *AuthLogic) Workspaces(accountID uuid.UUID) ([]contract.AuthWorkspaceView, error) {
	if accountID == uuid.Nil {
		return nil, authAppError(errInvalidCredentials)
	}
	rows, err := l.repo.WorkspacesByAccount(l.ctx, l.db, accountID)
	if err != nil {
		return nil, authAppError(err)
	}
	return rows, nil
}

// SwitchTenant 为账号在目标工作空间内签发新的会话。
func (l *AuthLogic) SwitchTenant(in contract.AuthSwitchTenantInput) (contract.AuthAuthResult, error) {
	result, err := l.switchTenant(l.ctx, in)
	return result, authAppError(err)
}

// UpdateProfile 更新当前成员的资料；display_name / avatar 会同步到全局账号，跨空间生效。
func (l *AuthLogic) UpdateProfile(in contract.AuthProfileUpdateInput) error {
	return authAppError(l.updateProfile(l.ctx, in))
}

func (l *AuthLogic) updateProfile(ctx context.Context, in contract.AuthProfileUpdateInput) error {
	scope, _ := tenant.FromContext(ctx)
	tenantID := scope.TenantID
	user, err := l.repo.UserByID(ctx, scope.DB, tenantID, tenant.UserIDFrom(ctx))
	if err != nil || user == nil {
		return errInvalidCredentials
	}
	// 复用中间件的租户事务；重复 Begin 会产生 invalid transaction。
	tx := scope.DB.WithContext(ctx)
	if in.DisplayName != nil && *in.DisplayName != "" {
		name := strings.TrimSpace(*in.DisplayName)
		if len(name) > 128 {
			return apperrors.New(apperrors.CodeInvalidInput, "display_name must be 1-128 characters", http.StatusBadRequest)
		}
		if err := l.repo.UpdateUserDisplayName(ctx, tx, tenantID, user.ID, name); err != nil {
			return err
		}
		if in.AccountID != uuid.Nil {
			if err := l.repo.UpdateAccountDisplayName(ctx, tx, in.AccountID, name); err != nil {
				return err
			}
		}
	}
	if in.Avatar != nil {
		if err := l.repo.UpdateUserAvatar(ctx, tx, tenantID, user.ID, *in.Avatar); err != nil {
			return err
		}
		if in.AccountID != uuid.Nil {
			if err := l.repo.UpdateAccountAvatar(ctx, tx, in.AccountID, *in.Avatar); err != nil {
				return err
			}
		}
	}
	return nil
}

// ChangePassword 修改当前成员密码；成功后撤销该账号的所有会话。
func (l *AuthLogic) ChangePassword(in contract.AuthPasswordChangeInput) error {
	return authAppError(l.changePassword(l.ctx, in))
}

func (l *AuthLogic) changePassword(ctx context.Context, in contract.AuthPasswordChangeInput) error {
	if err := validatePassword(in.NewPassword); err != nil {
		return err
	}
	scope, _ := tenant.FromContext(ctx)
	tx := scope.DB.WithContext(ctx)
	user, err := l.repo.UserByID(ctx, tx, in.TenantID, in.UserID)
	if err != nil || user == nil {
		return errInvalidCredentials
	}
	if !security.VerifyPassword(user.PasswordHash, in.CurrentPassword) {
		return errInvalidCredentials
	}
	newHash, err := security.HashPassword(in.NewPassword)
	if err != nil {
		return err
	}
	account, err := l.repo.AccountByID(ctx, tx, in.AccountID)
	if err != nil {
		return err
	}
	if account == nil {
		return errInactiveAccount
	}
	if err := l.repo.UpdateUserPassword(ctx, tx, in.TenantID, in.UserID, newHash); err != nil {
		return err
	}
	if err := l.repo.UpdateAccountPassword(ctx, tx, in.AccountID, newHash); err != nil {
		return err
	}
	// 撤销账号所有空间的会话，强制重新登录。
	if err := l.repo.RevokeAccountSessions(ctx, tx, in.AccountID, time.Now().UTC()); err != nil {
		return err
	}
	return nil
}

// RenameWorkspace 更名当前工作空间。
func (l *AuthLogic) RenameWorkspace(name string) (contract.AuthTenantView, error) {
	trimmed := strings.TrimSpace(name)
	if len(trimmed) == 0 || len(trimmed) > 128 {
		return contract.AuthTenantView{}, apperrors.New(apperrors.CodeInvalidInput, "name must be 1-128 characters", http.StatusBadRequest)
	}
	scope, _ := tenant.FromContext(l.ctx)
	tenantID := scope.TenantID
	tenantRow, err := l.repo.TenantByID(l.ctx, l.db, tenantID)
	if err != nil || tenantRow == nil {
		return contract.AuthTenantView{}, errInactiveAccount
	}
	if err := l.repo.UpdateTenantName(l.ctx, l.db, tenantID, trimmed); err != nil {
		return contract.AuthTenantView{}, err
	}
	return contract.AuthTenantView{ID: tenantRow.ID.String(), Name: trimmed, Slug: tenantRow.Slug}, nil
}

func (l *AuthLogic) switchTenant(ctx context.Context, in contract.AuthSwitchTenantInput) (contract.AuthAuthResult, error) {
	if in.AccountID == uuid.Nil || in.TenantID == uuid.Nil {
		return contract.AuthAuthResult{}, errInvalidCredentials
	}
	account, err := l.repo.AccountByID(ctx, l.db, in.AccountID)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	if account == nil || account.Status != "active" {
		return contract.AuthAuthResult{}, errInactiveAccount
	}

	tx := l.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return contract.AuthAuthResult{}, tx.Error
	}
	defer tx.Rollback()
	if err := tenant.SetContext(tx, in.TenantID); err != nil {
		return contract.AuthAuthResult{}, err
	}
	tenantRow, err := l.repo.TenantByID(ctx, tx, in.TenantID)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	if tenantRow == nil || tenantRow.Status != "active" {
		return contract.AuthAuthResult{}, errInactiveAccount
	}
	user, err := l.repo.MembershipByAccount(ctx, tx, in.AccountID, in.TenantID)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	if user == nil {
		return contract.AuthAuthResult{}, errInvalidCredentials
	}
	if user.Status != "active" {
		return contract.AuthAuthResult{}, errInactiveAccount
	}
	if err := l.repo.UpdateLastLogin(ctx, tx, in.TenantID, user.ID, time.Now().UTC()); err != nil {
		return contract.AuthAuthResult{}, err
	}

	familyID := uuid.New()
	refreshRaw, err := l.createRefreshRecord(ctx, tx, user.ID, in.TenantID, familyID, in.UserAgent, in.IPAddress)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	access, err := l.createAccessToken(in.AccountID, user.ID, in.TenantID)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	if err := tx.Commit().Error; err != nil {
		return contract.AuthAuthResult{}, err
	}
	return contract.AuthAuthResult{
		AccessToken: access, RefreshToken: refreshRaw, TokenType: "Bearer",
		ExpiresIn: int64(l.accessTTL.Seconds()),
		User:      contract.AuthUserView{ID: user.ID.String(), Email: user.Email, DisplayName: user.DisplayName, Avatar: authAvatarValue(user.Avatar), Status: user.Status},
		Tenant:    contract.AuthTenantView{ID: tenantRow.ID.String(), Name: tenantRow.Name, Slug: tenantRow.Slug},
	}, nil
}
