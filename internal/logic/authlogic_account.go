// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

func personalWorkspaceSlug(accountID uuid.UUID) string {
	return "personal-" + strings.ReplaceAll(accountID.String(), "-", "")[:12]
}

func personalWorkspaceName(displayName string) string {
	name := strings.TrimSpace(displayName) + "的个人空间"
	if len(name) > 128 {
		name = name[:128]
	}
	return name
}

// ensureAccountByCredentials 为公开注册场景查找或创建全局账号。
func (l *AuthLogic) ensureAccountByCredentials(ctx context.Context, email, password, displayName string) (*model.AccountModel, error) {
	account, err := l.repo.AccountByEmail(ctx, l.db, email)
	if err != nil {
		return nil, err
	}
	if account != nil {
		if account.Status != "active" {
			return nil, errInactiveAccount
		}
		if !security.VerifyPassword(account.PasswordHash, password) {
			return nil, errInvalidCredentials
		}
		return account, nil
	}
	passwordHash, err := security.HashPassword(password)
	if err != nil {
		return nil, err
	}
	account = &model.AccountModel{
		ID: uuid.New(), Email: email, PasswordHash: passwordHash,
		DisplayName: displayName, Status: "active", CreatedAt: time.Now().UTC(),
	}
	if err := l.repo.CreateAccount(ctx, l.db, account); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			account, err = l.repo.AccountByEmail(ctx, l.db, email)
			if err != nil || account == nil {
				return nil, errInvalidCredentials
			}
			if !security.VerifyPassword(account.PasswordHash, password) {
				return nil, errInvalidCredentials
			}
			return account, nil
		}
		return nil, err
	}
	return account, nil
}

// ensureAccountForUser 为历史空间内用户补齐全局账号；user.AccountID 会被同步更新。
func (l *AuthLogic) ensureAccountForUser(ctx context.Context, user *model.UserModel) (*model.AccountModel, error) {
	if user.AccountID != nil && *user.AccountID != uuid.Nil {
		account, err := l.repo.AccountByID(ctx, l.db, *user.AccountID)
		if err != nil {
			return nil, err
		}
		if account != nil {
			if account.Status != "active" {
				return nil, errInactiveAccount
			}
			return account, nil
		}
	}
	account, err := l.repo.AccountByEmail(ctx, l.db, user.Email)
	if err != nil {
		return nil, err
	}
	if account == nil {
		account = &model.AccountModel{
			ID: uuid.New(), Email: user.Email, PasswordHash: user.PasswordHash,
			DisplayName: user.DisplayName, Status: "active", CreatedAt: time.Now().UTC(),
		}
		if err := l.repo.CreateAccount(ctx, l.db, account); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
				account, err = l.repo.AccountByEmail(ctx, l.db, user.Email)
				if err != nil || account == nil {
					return nil, errInvalidCredentials
				}
			} else {
				return nil, err
			}
		}
	}
	if account.Status != "active" {
		return nil, errInactiveAccount
	}
	if user.AccountID == nil || *user.AccountID != account.ID {
		if err := l.repo.LinkUserAccount(ctx, l.db, user.TenantID, user.ID, account.ID); err != nil {
			return nil, err
		}
		user.AccountID = &account.ID
	}
	return account, nil
}

// ensurePersonalWorkspace 保证每个账号都有自己的工作空间。
func (l *AuthLogic) ensurePersonalWorkspace(ctx context.Context, account *model.AccountModel, displayName, passwordHash string) error {
	existing, err := l.repo.PersonalTenantByAccount(ctx, l.db, account.ID)
	if err != nil {
		return err
	}
	if existing != nil {
		return nil
	}
	tx := l.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer tx.Rollback()
	_, _, _, err = l.createWorkspaceTx(ctx, tx, account, personalWorkspaceName(displayName), personalWorkspaceSlug(account.ID), displayName, passwordHash, true)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return nil
		}
		return err
	}
	return tx.Commit().Error
}

// defaultWorkspaceForLogin 未指定空间时按邮箱定位账号默认工作空间：
// 优先个人空间，其次最早加入的空间；无可用空间返回 (nil, nil)。
// 无可用默认空间对外按 invalid credentials 处理，不暴露空间是否存在。
func (l *AuthLogic) defaultWorkspaceForLogin(ctx context.Context, email string) (*model.TenantModel, error) {
	account, err := l.repo.AccountByEmail(ctx, l.db, email)
	if err != nil {
		return nil, err
	}
	if account == nil || account.Status != "active" {
		return nil, nil
	}
	// users 表受租户 RLS 保护；account_workspaces 是 SECURITY DEFINER，
	// 可在未设置 app.tenant_id 的登录阶段跨空间解析账号默认空间。
	var row struct {
		TenantID uuid.UUID
	}
	err = l.db.WithContext(ctx).Raw(`
		SELECT tenant_id
		FROM public.account_workspaces(?)
		ORDER BY is_personal DESC, joined_at ASC, slug ASC
		LIMIT 1`, account.ID).Scan(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var tenant model.TenantModel
	if err := l.db.WithContext(ctx).Where("id = ?", row.TenantID).First(&tenant).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, err
	}
	return &tenant, nil
}
