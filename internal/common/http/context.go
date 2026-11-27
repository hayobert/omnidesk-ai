// Package http 集中 handler 层共用的请求上下文与参数解析逻辑。
// 各模块仍保留自己的错误码和对外文案，这里只统一解析与写响应的动作。
package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"gorm.io/gorm"
)

// TenantDB 读取租户事务；缺失时按调用方指定的错误码与文案返回 500。
func TenantDB(c *gin.Context, code, message string) (*gorm.DB, bool) {
	tx := tenant.DBFrom(c.Request.Context())
	if tx == nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(code, message, http.StatusInternalServerError))
		return nil, false
	}
	return tx, true
}

// ContextUUID 解析 gin.Context 中的 UUID；失败时返回 401。
func ContextUUID(c *gin.Context, key, code, message string) (uuid.UUID, bool) {
	value, err := uuid.Parse(c.GetString(key))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(code, message, http.StatusUnauthorized))
		return uuid.Nil, false
	}
	return value, true
}

// CurrentUserID 解析当前登录用户 ID；失败时按统一错误码写 401 响应。
// 所有 handler 共用此入口，避免各处自行解析导致错误码与文案不一致。
func CurrentUserID(c *gin.Context) (uuid.UUID, bool) {
	return ContextUUID(c, tenant.ContextUserIDKey,
		apperrors.CodeInvalidIdentity, apperrors.MessageFor(apperrors.CodeInvalidIdentity))
}

// CurrentTenantID 解析当前租户 ID；失败时返回 401。
func CurrentTenantID(c *gin.Context, code, message string) (uuid.UUID, bool) {
	return ContextUUID(c, tenant.ContextTenantIDKey, code, message)
}

// ContextString 读取 gin context 字符串值。
func ContextString(c *gin.Context, key string) string {
	return c.GetString(key)
}

// Header 从请求上下文读取由 middleware.RequestContext 写入的 header 值。
func Header(c *gin.Context, key string) string {
	return c.GetString(key)
}

// RequestHeader 从原始 HTTP 请求读取 header 值。
// 仅用于 middleware.RequestContext 入口装配；业务代码应通过 Header 读取上下文值。
func RequestHeader(c *gin.Context, key string) string {
	switch key {
	case tenant.ContextHeaderAuthorization:
		return c.GetHeader("Authorization")
	case tenant.ContextHeaderUserAgent:
		return c.GetHeader("User-Agent")
	case tenant.ContextHeaderXRequestID:
		return c.GetHeader("X-Request-ID")
	case tenant.ContextHeaderXRealIP:
		return c.GetHeader("X-Real-IP")
	case tenant.ContextHeaderXForwardedProto:
		return c.GetHeader("X-Forwarded-Proto")
	case tenant.ContextHeaderOrigin:
		return c.GetHeader("Origin")
	case tenant.ContextHeaderReferer:
		return c.GetHeader("Referer")
	case tenant.ContextHeaderIdempotencyKey:
		return c.GetHeader("Idempotency-Key")
	case tenant.ContextHeaderLastEventID:
		return c.GetHeader("Last-Event-ID")
	case tenant.ContextHeaderXPlatformAdminKey:
		return c.GetHeader("X-Platform-Admin-Key")
	case tenant.ContextHeaderXHubSignature256:
		return c.GetHeader("X-Hub-Signature-256")
	case tenant.ContextHeaderXTelegramBotAPISecret:
		return c.GetHeader("X-Telegram-Bot-Api-Secret-Token")
	default:
		return ""
	}
}

// RequestID 返回当前请求追踪 ID。
func RequestID(c *gin.Context) string {
	return c.GetString(tenant.ContextRequestIDKey)
}

// UserAgent 返回当前请求 User-Agent。
func UserAgent(c *gin.Context) string {
	return c.GetString(tenant.ContextHeaderUserAgent)
}

// AuditRequest 从请求上下文构造通用审计信息。
func AuditRequest(c *gin.Context) contract.RBACAuditRequest {
	return contract.RBACAuditRequest{ClientIP: c.ClientIP(), UserAgent: UserAgent(c), RequestID: RequestID(c)}
}

// OptionalContextUUID 解析可选 UUID，失败时不写响应，调用方自行决定语义。
func OptionalContextUUID(c *gin.Context, key string) (uuid.UUID, bool) {
	value, err := uuid.Parse(c.GetString(key))
	return value, err == nil
}

// PathUUID 解析路径参数中的 UUID；失败时返回 400。
func PathUUID(c *gin.Context, key, code, message string) (uuid.UUID, bool) {
	value, err := uuid.Parse(c.Param(key))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(code, message, http.StatusBadRequest))
		return uuid.Nil, false
	}
	return value, true
}

// MustPathUUID 解析路径参数中的 UUID；失败时按给定 code/message 写 400 并返回 false。
// 语义与 PathUUID 一致，作为“中间键/公共参数”统一入口。
func MustPathUUID(c *gin.Context, key, code, message string) (uuid.UUID, bool) {
	return PathUUID(c, key, code, message)
}

// PathUUIDErr 解析路径参数中的 UUID；失败时返回错误，不写响应。
// 调用方负责决定是否写入统一错误响应。
func PathUUIDErr(c *gin.Context, key, code, message string) (uuid.UUID, error) {
	id, err := uuid.Parse(c.Param(key))
	if err != nil {
		return uuid.Nil, apperrors.NewPublic(code, message, http.StatusBadRequest)
	}
	return id, nil
}
