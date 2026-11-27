// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// -------------------------------------------------------- refresh token ---

func (l *AuthLogic) newRefreshToken(tenantID uuid.UUID) (raw string, hash string, err error) {
	secret := make([]byte, 32)
	if _, err = rand.Read(secret); err != nil {
		return "", "", fmt.Errorf("generate refresh token: %w", err)
	}
	raw = tenantID.String() + "." + base64.RawURLEncoding.EncodeToString(secret)
	sum := sha256.Sum256([]byte(raw))
	return raw, hex.EncodeToString(sum[:]), nil
}

func parseRefreshTenant(raw string) (uuid.UUID, error) {
	tenantPart, secret, ok := strings.Cut(raw, ".")
	if !ok || secret == "" {
		return uuid.Nil, errors.New("malformed refresh token")
	}
	tenantID, err := uuid.Parse(tenantPart)
	if err != nil {
		return uuid.Nil, errors.New("malformed refresh token")
	}
	return tenantID, nil
}

func hashRefreshToken(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func (l *AuthLogic) createRefreshRecord(ctx context.Context, tx *gorm.DB, userID, tenantID, familyID uuid.UUID, inputUserAgent, inputIP string) (string, error) {
	raw, tokenHash, err := l.newRefreshToken(tenantID)
	if err != nil {
		return "", err
	}
	record := model.RefreshTokenModel{
		ID:        uuid.New(),
		TenantID:  tenantID,
		UserID:    userID,
		TokenHash: tokenHash,
		FamilyID:  familyID,
		ExpiresAt: time.Now().UTC().Add(l.refreshTTL),
		UserAgent: stringPointer(inputUserAgent),
		IPAddress: ipPointer(inputIP),
	}
	if err := l.repo.CreateRefreshToken(ctx, tx, &record); err != nil {
		return "", fmt.Errorf("store refresh token: %w", err)
	}
	return raw, nil
}

// createWorkspaceTx 在给定事务内创建带完整种子数据的工作空间及其 owner 成员。
func (l *AuthLogic) createWorkspaceTx(ctx context.Context, tx *gorm.DB, account *model.AccountModel, tenantName, tenantSlug, displayName, passwordHash string, personal bool) (model.TenantModel, model.UserModel, uuid.UUID, error) {
	now := time.Now().UTC()
	tenantRow := model.TenantModel{
		ID: uuid.New(), Name: tenantName, Slug: tenantSlug,
		Status: "active", PlanCode: "free", CreatedAt: now,
	}
	if personal {
		accountID := account.ID
		tenantRow.PersonalAccountID = &accountID
	}
	if err := l.repo.CreateTenant(ctx, tx, &tenantRow); err != nil {
		return model.TenantModel{}, model.UserModel{}, uuid.Nil, fmt.Errorf("create tenant: %w", err)
	}
	if err := tenant.SetContext(tx, tenantRow.ID); err != nil {
		return model.TenantModel{}, model.UserModel{}, uuid.Nil, err
	}
	if err := l.repo.CreateTenantSettings(ctx, tx, tenantRow.ID); err != nil {
		return model.TenantModel{}, model.UserModel{}, uuid.Nil, fmt.Errorf("create tenant settings: %w", err)
	}

	ownerRole := model.RoleModel{
		ID: uuid.New(), TenantID: tenantRow.ID, Code: "owner",
		Name: "Owner", Description: stringPointer("Full access to the tenant"), IsSystem: true,
	}
	if err := l.repo.CreateRole(ctx, tx, &ownerRole); err != nil {
		return model.TenantModel{}, model.UserModel{}, uuid.Nil, fmt.Errorf("create owner role: %w", err)
	}
	if err := l.repo.SeedDefaultRoles(ctx, tx, tenantRow.ID); err != nil {
		return model.TenantModel{}, model.UserModel{}, uuid.Nil, fmt.Errorf("create default roles: %w", err)
	}

	accountID := account.ID
	user := model.UserModel{
		ID: uuid.New(), TenantID: tenantRow.ID, AccountID: &accountID,
		Email: account.Email, PasswordHash: passwordHash, DisplayName: displayName,
		Status: "active", CreatedAt: now,
	}
	if err := l.repo.CreateUser(ctx, tx, &user); err != nil {
		return model.TenantModel{}, model.UserModel{}, uuid.Nil, fmt.Errorf("create owner user: %w", err)
	}
	if err := l.repo.AssignUserRole(ctx, tx, tenantRow.ID, user.ID, ownerRole.ID); err != nil {
		return model.TenantModel{}, model.UserModel{}, uuid.Nil, fmt.Errorf("assign owner role: %w", err)
	}
	if err := l.repo.CreateAgentPresence(ctx, tx, tenantRow.ID, user.ID); err != nil {
		return model.TenantModel{}, model.UserModel{}, uuid.Nil, fmt.Errorf("create owner presence: %w", err)
	}
	if err := l.repo.AddOwnerToDefaultTeam(ctx, tx, tenantRow.ID, user.ID); err != nil {
		return model.TenantModel{}, model.UserModel{}, uuid.Nil, fmt.Errorf("add owner to default support team: %w", err)
	}
	if err := l.repo.GrantAllPermissions(ctx, tx, tenantRow.ID, ownerRole.ID); err != nil {
		return model.TenantModel{}, model.UserModel{}, uuid.Nil, fmt.Errorf("grant owner permissions: %w", err)
	}
	return tenantRow, user, ownerRole.ID, nil
}

func (l *AuthLogic) Refresh(in contract.AuthRefreshInput) (contract.AuthAuthResult, error) {
	result, err := l.refresh(l.ctx, in)
	return result, authAppError(err)
}

func (l *AuthLogic) refresh(ctx context.Context, in contract.AuthRefreshInput) (contract.AuthAuthResult, error) {
	tenantID, err := parseRefreshTenant(in.RefreshToken)
	if err != nil {
		return contract.AuthAuthResult{}, errInvalidRefresh
	}
	tokenHash := hashRefreshToken(in.RefreshToken)

	tx := l.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return contract.AuthAuthResult{}, tx.Error
	}
	defer tx.Rollback()
	if err := tenant.SetContext(tx, tenantID); err != nil {
		return contract.AuthAuthResult{}, err
	}

	current, err := l.repo.LockRefreshToken(ctx, tx, tenantID, tokenHash)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	if current == nil {
		return contract.AuthAuthResult{}, errInvalidRefresh
	}

	// 重放检测：已吊销 token 被再次使用时吊销整个 token family。
	if current.RevokedAt != nil {
		now := time.Now().UTC()
		if err := l.repo.RevokeFamily(ctx, tx, tenantID, current.FamilyID, now); err != nil {
			return contract.AuthAuthResult{}, err
		}
		if err := tx.Commit().Error; err != nil {
			return contract.AuthAuthResult{}, err
		}
		return contract.AuthAuthResult{}, errRefreshReuse
	}

	now := time.Now().UTC()
	if !current.ExpiresAt.After(now) {
		if err := l.repo.RevokeToken(ctx, tx, current.ID, now); err != nil {
			return contract.AuthAuthResult{}, err
		}
		if err := tx.Commit().Error; err != nil {
			return contract.AuthAuthResult{}, err
		}
		return contract.AuthAuthResult{}, errInvalidRefresh
	}

	tenantRow, err := l.repo.TenantByID(ctx, tx, tenantID)
	if err != nil || tenantRow == nil || tenantRow.Status != "active" {
		return contract.AuthAuthResult{}, errInactiveAccount
	}

	user, err := l.repo.UserByID(ctx, tx, tenantID, current.UserID)
	if err != nil || user == nil {
		return contract.AuthAuthResult{}, errInvalidRefresh
	}
	if user.Status != "active" {
		_ = l.repo.RevokeFamily(ctx, tx, tenantID, current.FamilyID, now)
		if err := tx.Commit().Error; err != nil {
			return contract.AuthAuthResult{}, err
		}
		return contract.AuthAuthResult{}, errInactiveAccount
	}

	newID := uuid.New()
	refreshRaw, tokenHashNew, err := l.newRefreshToken(tenantID)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	next := model.RefreshTokenModel{
		ID: newID, TenantID: tenantID, UserID: user.ID,
		TokenHash: tokenHashNew, FamilyID: current.FamilyID,
		ExpiresAt: now.Add(l.refreshTTL), UserAgent: stringPointer(in.UserAgent),
		IPAddress: ipPointer(in.IPAddress),
	}
	if err := l.repo.CreateRefreshToken(ctx, tx, &next); err != nil {
		return contract.AuthAuthResult{}, err
	}
	if err := l.repo.ReplaceToken(ctx, tx, current.ID, newID, now); err != nil {
		return contract.AuthAuthResult{}, err
	}

	account, err := l.ensureAccountForUser(ctx, user)
	if err != nil {
		return contract.AuthAuthResult{}, err
	}
	access, err := l.createAccessToken(account.ID, user.ID, tenantID)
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

func (l *AuthLogic) Logout(raw string) error {
	return authAppError(l.logout(l.ctx, raw))
}

func (l *AuthLogic) logout(ctx context.Context, raw string) error {
	tenantID, err := parseRefreshTenant(raw)
	if err != nil {
		return nil // idempotent logout; malformed or unknown token is already unusable
	}
	tx := l.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return tx.Error
	}
	defer tx.Rollback()
	if err := tenant.SetContext(tx, tenantID); err != nil {
		return err
	}
	now := time.Now().UTC()
	if err := l.repo.RevokeActiveByHash(ctx, tx, tenantID, hashRefreshToken(raw), now); err != nil {
		return err
	}
	return tx.Commit().Error
}
