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
	"net/http"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/config"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

// 业务错误哨兵。对外统一转换为 AppError，错误码/文案保持历史行为。
var (
	errInvalidCredentials = errors.New("invalid credentials")
	errInvalidRefresh     = errors.New("invalid refresh token")
	errRefreshReuse       = errors.New("refresh token reuse detected")
	errConflict           = errors.New("resource conflict")
	errInactiveAccount    = errors.New("account is inactive")
	errInvalidInput       = errors.New("invalid input")
)

// authAppError 把业务错误映射为统一的 AppError；已是 AppError 的错误原样返回。
func authAppError(err error) error {
	if err == nil {
		return nil
	}
	var already *apperrors.AppError
	if errors.As(err, &already) {
		return err
	}
	switch {
	case errors.Is(err, errInvalidCredentials), errors.Is(err, errInvalidRefresh):
		return apperrors.Wrap(apperrors.CodeUnauthorized, "invalid credentials or token", http.StatusUnauthorized, err)
	case errors.Is(err, errRefreshReuse):
		return apperrors.Wrap(apperrors.CodeRefreshTokenReuse, "refresh token reuse detected; token family revoked", http.StatusUnauthorized, err)
	case errors.Is(err, errInactiveAccount):
		return apperrors.Wrap(apperrors.CodeAccountInactive, "account or tenant is inactive", http.StatusForbidden, err)
	case errors.Is(err, errConflict):
		return apperrors.Wrap(apperrors.CodeConflict, "tenant slug is already in use", http.StatusConflict, err)
	case errors.Is(err, errInvalidInput):
		return apperrors.Wrap(apperrors.CodeInvalidInput, err.Error(), http.StatusBadRequest, err)
	default:
		return apperrors.Wrap(apperrors.CodeInternal, "an internal error occurred", http.StatusInternalServerError, err)
	}
}

// Claims 是 access token 的 JWT 载荷（JWT 线格式，故需 json tag）。
type Claims struct {
	TenantID  string `json:"tid"`
	AccountID string `json:"aid,omitempty"`
	jwt.RegisteredClaims
}

// AuthLogic 实现 auth 模块的业务逻辑。
type AuthLogic struct {
	ctx        context.Context
	repo       *repo.AuthRepo
	db         *gorm.DB
	jwtSecret  []byte
	issuer     string
	audience   string
	accessTTL  time.Duration
	refreshTTL time.Duration
}

// NewAuthLogic 构造每请求一份的 AuthLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewAuthLogic(ctx context.Context) *AuthLogic {
	in := infra.From(ctx)
	return &AuthLogic{
		ctx: ctx, repo: repo.NewAuthRepo(), db: in.DB, jwtSecret: []byte(in.Config.JWTSecret), issuer: in.Config.JWTIssuer,
		audience: in.Config.JWTAudience, accessTTL: in.Config.JWTAccessTTL, refreshTTL: in.Config.JWTRefreshTTL,
	}
}

// ValidateConfig 在进程启动时校验 JWT 配置；错误文案与原 New 保持一致。
func ValidateConfig(cfg config.Config) error {
	if len(cfg.JWTSecret) < 32 || strings.Contains(strings.ToLower(cfg.JWTSecret), "replace-with") || strings.Contains(strings.ToLower(cfg.JWTSecret), "change-me") {
		return errors.New("JWT_SECRET must contain at least 32 characters of random secret material")
	}
	if cfg.JWTAccessTTL < time.Minute || cfg.JWTAccessTTL > time.Hour {
		return errors.New("JWT_ACCESS_TTL must be between 1m and 1h")
	}
	if cfg.JWTRefreshTTL < time.Hour || cfg.JWTRefreshTTL > 90*24*time.Hour {
		return errors.New("JWT_REFRESH_TTL must be between 1h and 90d")
	}
	return nil
}

// ------------------------------------------------------------ validation ---

var slugPattern = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{1,46}[a-z0-9])$`)

func authNormalizeEmail(email string) (string, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	if len(email) > 254 {
		return "", fmt.Errorf("%w: email is too long", errInvalidInput)
	}
	parsed, err := mail.ParseAddress(email)
	if err != nil || parsed.Address != email {
		return "", fmt.Errorf("%w: invalid email", errInvalidInput)
	}
	return email, nil
}

func validatePassword(password string) error {
	if len(password) < 12 {
		return fmt.Errorf("%w: password must be at least 12 characters", errInvalidInput)
	}
	if len(password) > 128 {
		return fmt.Errorf("%w: password must not exceed 128 bytes", errInvalidInput)
	}
	return nil
}

func stringPointer(value string) *string {
	if strings.TrimSpace(value) == "" {
		return nil
	}
	return &value
}

func authAvatarValue(avatar string) string {
	return avatar
}

func ipPointer(ip string) *string {
	ip = strings.TrimSpace(ip)
	if ip == "" {
		return nil
	}
	return &ip
}

// ------------------------------------------------------------------ JWT ---

func (l *AuthLogic) createAccessToken(accountID, userID, tenantID uuid.UUID) (string, error) {
	now := time.Now().UTC()
	claims := Claims{
		TenantID:  tenantID.String(),
		AccountID: accountID.String(),
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    l.issuer,
			Subject:   userID.String(),
			Audience:  jwt.ClaimStrings{l.audience},
			IssuedAt:  jwt.NewNumericDate(now),
			NotBefore: jwt.NewNumericDate(now.Add(-5 * time.Second)),
			ExpiresAt: jwt.NewNumericDate(now.Add(l.accessTTL)),
			ID:        uuid.NewString(),
		},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	return token.SignedString(l.jwtSecret)
}

// VerifyAccessToken 解析并校验 access token，返回 token 中携带的身份。
func (l *AuthLogic) VerifyAccessToken(raw string) (contract.AuthIdentity, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(strings.TrimSpace(raw), claims,
		func(token *jwt.Token) (any, error) {
			if token.Method.Alg() != jwt.SigningMethodHS256.Alg() {
				return nil, jwt.ErrSignatureInvalid
			}
			return l.jwtSecret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(l.issuer),
		jwt.WithAudience(l.audience),
		jwt.WithLeeway(30*time.Second),
	)
	if err != nil || token == nil || !token.Valid || claims.ExpiresAt == nil || claims.IssuedAt == nil || claims.Subject == "" || claims.TenantID == "" {
		return contract.AuthIdentity{}, apperrors.New(apperrors.CodeInvalidToken, "access token is invalid or expired", http.StatusUnauthorized)
	}
	userID, errUser := uuid.Parse(claims.Subject)
	tenantID, errTenant := uuid.Parse(claims.TenantID)
	if errUser != nil || errTenant != nil {
		return contract.AuthIdentity{}, apperrors.New(apperrors.CodeInvalidToken, "access token claims are invalid", http.StatusUnauthorized)
	}
	accountID := uuid.Nil
	if claims.AccountID != "" {
		accountID, err = uuid.Parse(claims.AccountID)
		if err != nil || accountID == uuid.Nil {
			return contract.AuthIdentity{}, apperrors.New(apperrors.CodeInvalidToken, "access token claims are invalid", http.StatusUnauthorized)
		}
	} else {
		// 兼容迁移前签发的 token：从成员关系补齐全局账号 ID。
		accountID, err = l.repo.AccountIDByMembership(l.ctx, l.db, tenantID, userID)
		if err != nil || accountID == uuid.Nil {
			return contract.AuthIdentity{}, apperrors.New(apperrors.CodeInvalidToken, "access token claims are invalid", http.StatusUnauthorized)
		}
	}
	return contract.AuthIdentity{UserID: userID, AccountID: accountID, TenantID: tenantID}, nil
}

// CheckAccount 在每个已认证请求上重新检查账号与租户状态。
// 查询在独立事务内完成（带 RLS 租户上下文），结束时回滚：该事务只读。
func (l *AuthLogic) CheckAccount(identity contract.AuthIdentity) error {
	tx := l.db.WithContext(l.ctx).Begin()
	if tx.Error != nil {
		return apperrors.New(apperrors.CodeDatabase, "could not validate account status", http.StatusInternalServerError)
	}
	if err := tenant.SetContext(tx, identity.TenantID); err != nil {
		_ = tx.Rollback().Error
		return apperrors.New(apperrors.CodeTenantContextError, "could not establish tenant context", http.StatusInternalServerError)
	}
	status, err := l.repo.UserStatus(l.ctx, tx, identity.TenantID, identity.UserID)
	if err != nil {
		_ = tx.Rollback().Error
		return apperrors.New(apperrors.CodeDatabase, "could not validate account status", http.StatusInternalServerError)
	}
	tenantStatus, err := l.repo.TenantStatus(l.ctx, tx, identity.TenantID)
	if err != nil {
		_ = tx.Rollback().Error
		return apperrors.New(apperrors.CodeDatabase, "could not validate workspace status", http.StatusInternalServerError)
	}
	accountStatus := "active"
	if identity.AccountID != uuid.Nil {
		account, errAccount := l.repo.AccountByID(l.ctx, l.db, identity.AccountID)
		if errAccount != nil {
			_ = tx.Rollback().Error
			return apperrors.New(apperrors.CodeDatabase, "could not validate account status", http.StatusInternalServerError)
		}
		if account != nil {
			accountStatus = account.Status
		}
	}
	_ = tx.Rollback().Error
	if accountStatus != "active" || status != "active" {
		return apperrors.New(apperrors.CodeAccountInactive, "account is inactive", http.StatusForbidden)
	}
	if tenantStatus != "active" {
		return apperrors.New(apperrors.CodeTenantInactive, "workspace is not active", http.StatusForbidden)
	}
	return nil
}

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

// defaultWorkspaceForLogin 未指定空间时按邮箱定位账号默认工作空间：
// 优先个人空间，其次最早加入的空间；无可用空间返回 (nil, nil)。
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

func (l *AuthLogic) Login(in contract.AuthLoginInput) (contract.AuthAuthResult, error) {
	result, err := l.login(l.ctx, in)
	return result, authAppError(err)
}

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
