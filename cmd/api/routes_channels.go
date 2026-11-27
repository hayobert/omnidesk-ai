package main

import (
	"github.com/hayobert/omnidesk-ai/internal/common/middleware"
	"github.com/hayobert/omnidesk-ai/internal/handler"
	"time"
)

func (d routeDeps) registerChannels() {
	channelRoutes := d.api.Group("/channels")
	channelRoutes.Use(d.auth, middleware.Tenant(d.db))
	channelRoutes.GET("", d.require("channels.read"), d.a.channelHandler.List)
	channelRoutes.POST("", d.require("channels.manage"), d.a.channelHandler.Create)
	channelRoutes.PATCH("/:channelID", d.require("channels.manage"), d.a.channelHandler.Update)
	channelRoutes.GET("/:channelID/integrations", d.require("channels.read"), d.a.integrationHandler.List)
	channelRoutes.POST("/:channelID/integrations", d.require("integrations.manage"), d.a.integrationHandler.Create)
	channelRoutes.POST("/:channelID/deliveries/:deliveryID/retry", d.require("integrations.manage"), d.a.integrationHandler.RetryDelivery)

	// Provider callbacks are authenticated by provider signatures/secrets in the handler.
	d.api.GET("/webhooks/whatsapp/:publicKey", d.a.integrationHandler.VerifyWhatsApp)
	d.api.POST("/webhooks/whatsapp/:publicKey", d.a.integrationHandler.WhatsAppWebhook)
	d.api.POST("/webhooks/telegram/:publicKey", d.a.integrationHandler.TelegramWebhook)

	apiKeyRoutes := d.api.Group("/api-keys")
	apiKeyRoutes.Use(d.auth, middleware.Tenant(d.db))
	apiKeyRoutes.GET("", d.require("api_keys.manage"), d.a.channelHandler.ListAPIKeys)
	apiKeyRoutes.POST("", d.require("api_keys.manage"), d.a.channelHandler.CreateAPIKey)
	apiKeyRoutes.POST("/:keyID/revoke", d.require("api_keys.manage"), d.a.channelHandler.RevokeAPIKey)

	// Public web widget routes. Origin allowlisting is enforced per channel.
	publicWeb := d.api.Group("/public/web")
	publicWeb.Use(d.a.channelHandler.WebOriginGuard())
	publicWeb.OPTIONS("/:publicKey/bootstrap", d.a.channelHandler.WebOptions)
	publicWeb.GET("/:publicKey/bootstrap", d.a.channelHandler.PublicRateLimit(120, time.Minute, "ip"), d.a.channelHandler.Bootstrap)
	publicWeb.OPTIONS("/:publicKey/sessions", d.a.channelHandler.WebOptions)
	publicWeb.POST("/:publicKey/sessions", d.a.channelHandler.PublicRateLimit(5, time.Minute, "ip"), d.a.channelHandler.CreateWebSession)
	publicWeb.OPTIONS("/:publicKey/conversations/:conversationID/messages", d.a.channelHandler.WebOptions)
	visitorRoutes := publicWeb.Group("/:publicKey/conversations")
	visitorRoutes.Use(d.a.channelHandler.VisitorMiddleware())
	visitorRoutes.GET("/:conversationID/messages",
		d.a.channelHandler.PublicRateLimit(120, time.Minute, "visitor-read"), d.a.channelHandler.ListWebMessages)
	visitorRoutes.POST("/:conversationID/messages",
		d.a.channelHandler.PublicRateLimit(30, time.Minute, "visitor-send"), d.a.channelHandler.SendWebMessage)
	visitorRoutes.OPTIONS("/:conversationID/messages/:messageID/attachments", d.a.channelHandler.WebOptions)
	visitorRoutes.POST("/:conversationID/messages/:messageID/attachments",
		d.a.channelHandler.PublicRateLimit(10, time.Minute, "visitor-attachment"), d.a.attachmentHandler.UploadVisitor)
	visitorRoutes.GET("/:conversationID/attachments/:attachmentID",
		d.a.channelHandler.PublicRateLimit(60, time.Minute, "visitor-attachment-read"), d.a.attachmentHandler.DownloadVisitor)

	// Server-to-server API channel routes use tenant API keys, not visitor tokens.
	channelAPIRoutes := d.api.Group("/channel-api")
	channelAPIRoutes.Use(d.a.channelHandler.APIKeyMiddleware(), d.a.channelHandler.APIKeyRateLimit(600, time.Minute), middleware.Tenant(d.db))
	channelAPIRoutes.POST("/:publicKey/messages", handler.RequireAPIKeyScope("channels:write"), d.a.channelHandler.IngestAPIMessage)
	channelAPIRoutes.GET("/:publicKey/conversations/:conversationID/messages", handler.RequireAPIKeyScope("channels:read"), d.a.channelHandler.ListAPIConversationMessages)

	// 平台级操作独立于租户 JWT/RLS 路由，使用平台管理员密钥鉴权。
	platformRoutes := d.api.Group("/platform")
	platformRoutes.Use(handler.AdminMiddleware())
	platformRoutes.GET("/overview", d.a.platformHandler.Overview)
	platformRoutes.GET("/tenants", d.a.platformHandler.ListTenants)
	platformRoutes.PATCH("/tenants/:tenantID", d.a.platformHandler.UpdateTenant)
	platformRoutes.GET("/tenants/:tenantID/usage", d.a.platformHandler.TenantUsage)
	platformRoutes.GET("/plans", d.a.platformHandler.ListPlans)
	platformRoutes.GET("/audit", d.a.platformHandler.Audit)
}
