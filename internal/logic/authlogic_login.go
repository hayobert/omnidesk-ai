// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
)

// ------------------------------------------------------------ operations ---

func (l *AuthLogic) Register(in contract.AuthRegisterInput) (contract.AuthAuthResult, error) {
	result, err := l.register(l.ctx, in)
	return result, authAppError(err)
}

func (l *AuthLogic) register(ctx context.Context, in contract.AuthRegisterInput) (contract.AuthAuthResult, error) {
	in.TenantName = strings.TrimSpace(in.TenantName)
	in.TenantSlug = strings.ToLower(strings.TrimSpace(in.TenantSlug))
	in.DisplayName = strings.TrimSpace(in.DisplayName)
	if in.TenantName == "" || len(in.TenantName) > 128 || !slugPattern.MatchString(in.TenantSlug) {
		return contract.AuthAuthResult{}, fmt.Errorf("%w: invalid tenant name or slug", errInvalidInput)
	}
	if in.DisplayName == "" || len(in.DisplayName) > 128 {
		return contract.AuthAuthResult{}, fmt.Errorf("%w: invalid display name", errInvalidInput)
	}
	email, err := authNormalizeEmail(in.Email)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	if err := validatePassword(in.Password); err != nil {
		return contract.AuthAuthResult{}, err
	}
	passwordHash, err := security.HashPassword(in.Password)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}

	account, err := l.repo.AccountByEmail(ctx, l.db, email)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	if account != nil && account.Status != "active" {
		return contract.AuthAuthResult{}, errInactiveAccount
	}
	if account != nil && !security.VerifyPassword(account.PasswordHash, in.Password) {
		return contract.AuthAuthResult{}, errInvalidCredentials
	}
	makePersonal := account == nil
	if account != nil {
		personal, errPersonal := l.repo.PersonalTenantByAccount(ctx, l.db, account.ID)
		if errPersonal != nil {
			return contract.AuthAuthResult{}, errPersonal
		}
		makePersonal = personal == nil
		passwordHash = account.PasswordHash
	}

	tx := l.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return contract.AuthAuthResult{}, tx.Error
	}
	defer tx.Rollback()

	if account == nil {
		account = &model.AccountModel{
			ID: uuid.New(), Email: email, PasswordHash: passwordHash,
			DisplayName: in.DisplayName, Status: "active", CreatedAt: time.Now().UTC(),
		}
		if err := l.repo.CreateAccount(ctx, tx, account); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
				return contract.AuthAuthResult{}, errInvalidCredentials
			}
			return contract.AuthAuthResult{}, fmt.Errorf("create account: %w", err)
		}
	}

	tenantRow, user, _, err := l.createWorkspaceTx(ctx, tx, account, in.TenantName, in.TenantSlug, in.DisplayName, passwordHash, makePersonal)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return contract.AuthAuthResult{}, errConflict
		}
		return contract.AuthAuthResult{}, err
	}

	familyID := uuid.New()
	refreshRaw, err := l.createRefreshRecord(ctx, tx, user.ID, tenantRow.ID, familyID, in.UserAgent, in.IPAddress)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	access, err := l.createAccessToken(account.ID, user.ID, tenantRow.ID)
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

// Login 校验账号密码并返回认证结果；无可用默认空间对外按 invalid credentials 处理。
func (l *AuthLogic) Login(in contract.AuthLoginInput) (contract.AuthAuthResult, error) {
	result, err := l.login(l.ctx, in)
	return result, authAppError(err)
}

// login 指定 tenant_slug 时按空间登录，省略时按“个人空间优先、最早加入”选择默认工作空间；
// 无可用默认空间对外按 invalid credentials 处理。
func (l *AuthLogic) login(ctx context.Context, in contract.AuthLoginInput) (contract.AuthAuthResult, error) {
	slug := strings.ToLower(strings.TrimSpace(in.TenantSlug))
	email, err := authNormalizeEmail(in.Email)
	if err != nil {
		return contract.AuthAuthResult{}, errInvalidCredentials
	}
	var tenantRow *model.TenantModel
	if slug != "" {
		tenantRow, err = l.repo.TenantBySlug(ctx, l.db, slug)
		if err != nil || tenantRow == nil {
			return contract.AuthAuthResult{}, errInvalidCredentials
		}
	} else {
		tenantRow, err = l.defaultWorkspaceForLogin(ctx, email)
		if err != nil || tenantRow == nil {
			return contract.AuthAuthResult{}, errInvalidCredentials
		}
	}
	if tenantRow.Status != "active" {
		return contract.AuthAuthResult{}, errInactiveAccount
	}

	tx := l.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return contract.AuthAuthResult{}, tx.Error
	}
	defer tx.Rollback()
	if err := tenant.SetContext(tx, tenantRow.ID); err != nil {
		return contract.AuthAuthResult{}, err
	}

	user, err := l.repo.UserByEmail(ctx, tx, tenantRow.ID, email)
	if err != nil || user == nil {
		return contract.AuthAuthResult{}, errInvalidCredentials
	}
	if user.Status != "active" || !security.VerifyPassword(user.PasswordHash, in.Password) {
		return contract.AuthAuthResult{}, errInvalidCredentials
	}
	account, err := l.ensureAccountForUser(ctx, user)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	if err := l.ensurePersonalWorkspace(ctx, account, user.DisplayName, account.PasswordHash); err != nil {
		return contract.AuthAuthResult{}, err
	}

	now := time.Now().UTC()
	if err := l.repo.UpdateLastLogin(ctx, tx, tenantRow.ID, user.ID, now); err != nil {
		return contract.AuthAuthResult{}, err
	}
	// 登录即视为在线，避免实际已登录但坐席状态仍显示离开。
	if err := l.repo.SetAgentPresenceAvailable(ctx, tx, tenantRow.ID, user.ID, now); err != nil {
		return contract.AuthAuthResult{}, err
	}

	familyID := uuid.New()
	refreshRaw, err := l.createRefreshRecord(ctx, tx, user.ID, tenantRow.ID, familyID, in.UserAgent, in.IPAddress)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	access, err := l.createAccessToken(account.ID, user.ID, tenantRow.ID)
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
