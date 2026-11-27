// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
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
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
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
