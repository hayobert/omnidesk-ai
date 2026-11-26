// Package tenant 管理租户上下文与 RLS 事务边界。
package tenant

import (
	"github.com/google/uuid"
	"gorm.io/gorm"
)

const (
	ContextDBKey        = "tenant_db"
	ContextTenantIDKey  = "auth_tenant_id"
	ContextUserIDKey    = "auth_user_id"
	ContextAccountIDKey = "auth_account_id"
	ContextRequestIDKey = "request_id"
)

// Gin 上下文中的请求头/公共参数键。由 middleware.RequestContext 写入。
const (
	ContextHeaderAuthorization         = "ctx_header_authorization"
	ContextHeaderUserAgent             = "ctx_header_user_agent"
	ContextHeaderXRequestID            = "ctx_header_x_request_id"
	ContextHeaderXRealIP               = "ctx_header_x_real_ip"
	ContextHeaderXForwardedProto       = "ctx_header_x_forwarded_proto"
	ContextHeaderOrigin                = "ctx_header_origin"
	ContextHeaderReferer               = "ctx_header_referer"
	ContextHeaderIdempotencyKey        = "ctx_header_idempotency_key"
	ContextHeaderLastEventID           = "ctx_header_last_event_id"
	ContextHeaderXPlatformAdminKey     = "ctx_header_x_platform_admin_key"
	ContextHeaderXHubSignature256      = "ctx_header_x_hub_signature_256"
	ContextHeaderXTelegramBotAPISecret = "ctx_header_x_telegram_bot_api_secret_token"
)

// Visitor context keys.
const (
	ContextVisitorTenantID       = "visitor_tenant_id"
	ContextVisitorChannelID      = "visitor_channel_id"
	ContextVisitorCustomerID     = "visitor_customer_id"
	ContextVisitorConversationID = "visitor_conversation_id"
)

// SetContext 在给定事务内设置 PostgreSQL 的 app.tenant_id，供 RLS 策略使用。
// 使用 set_config(..., true) 保证设置仅在当前事务内生效，避免跨请求泄漏。
// 调用方负责事务的开启与提交/回滚；tx 自带的 context 绑定被原样保留。
func SetContext(tx *gorm.DB, tenantID uuid.UUID) error {
	return tx.Exec("SELECT set_config('app.tenant_id', ?, true)", tenantID.String()).Error
}
