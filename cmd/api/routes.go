package main

import (
	"net/http"
	"os"
	"time"

	"github.com/gin-gonic/gin"
	commonconfig "github.com/hayobert/omnidesk-ai/internal/common/config"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/infra"
	"github.com/hayobert/omnidesk-ai/internal/common/middleware"
	"github.com/hayobert/omnidesk-ai/internal/handler"
	"gorm.io/gorm"
)

type healthResponse struct {
	Status    string `json:"status"`
	Service   string `json:"service"`
	Timestamp string `json:"timestamp"`
}

func newRouter(a *App) *gin.Engine {
	if os.Getenv("APP_ENV") == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else if gin.Mode() == "" {
		gin.SetMode(gin.ReleaseMode)
	}

	db := a.DB
	log := a.Log
	appName := a.Config.AppName
	authMiddleware := middleware.NewAuthMiddleware().Handle()
	// RBAC 权限中间件为无依赖函数，按请求从 context 创建业务 Logic。
	require := func(permission string) gin.HandlerFunc {
		return handler.RequirePermission(permission)
	}
	requireWithDB := func(db *gorm.DB, permission string) gin.HandlerFunc {
		return handler.RequirePermissionWithDB(db, permission)
	}

	r := gin.New()
	r.HandleMethodNotAllowed = true
	// Do not trust arbitrary X-Forwarded-For headers. Configure a trusted proxy
	// CIDR explicitly at the edge if deployment topology requires it.
	_ = r.SetTrustedProxies(nil)
	r.Use(middleware.RequestContext())
	r.Use(middleware.Infra(infra.Infra{DB: a.DB, Redis: a.Redis, Storage: a.Storage, Config: commonconfig.Config(a.Config)}))
	r.Use(middleware.SecurityHeaders())
	r.Use(middleware.Recovery())
	r.Use(middleware.RequestID())
	r.Use(a.metricsHandler.Middleware())
	r.Use(middleware.AccessLog(log))
	r.GET("/metrics", a.metricsHandler.MetricsHandler(os.Getenv("METRICS_TOKEN")))

	r.GET("/healthz", func(c *gin.Context) {
		commonhttp.OK(c, http.StatusOK, healthResponse{
			Status: "ok", Service: appName, Timestamp: time.Now().UTC().Format(time.RFC3339Nano),
		})
	})

	r.GET("/readyz", func(c *gin.Context) {
		sqlDB, err := db.DB()
		if err != nil {
			commonhttp.Error(c, http.StatusServiceUnavailable, "NOT_READY", "database connection is unavailable")
			return
		}
		if err := sqlDB.PingContext(c.Request.Context()); err != nil {
			commonhttp.Error(c, http.StatusServiceUnavailable, "NOT_READY", "postgres is unavailable")
			return
		}
		if err := a.channelHandler.RedisReady(c.Request.Context()); err != nil {
			commonhttp.Error(c, http.StatusServiceUnavailable, "NOT_READY", "redis is unavailable")
			return
		}
		commonhttp.OK(c, http.StatusOK, gin.H{"status": "ready"})
	})

	api := r.Group("/api/v1")
	authRoutes := api.Group("/auth")
	authRoutes.POST("/register", middleware.RateLimit(5, time.Minute), a.authHandler.Register)
	authRoutes.POST("/login", middleware.RateLimit(10, time.Minute), a.authHandler.Login)
	authRoutes.POST("/refresh", middleware.RateLimit(30, time.Minute), a.authHandler.Refresh)
	authRoutes.POST("/logout", middleware.RateLimit(30, time.Minute), a.authHandler.Logout)
	protected := api.Group("")
	protected.Use(authMiddleware, middleware.Tenant(db))
	protected.GET("/auth/me", a.authHandler.Me)
	protected.GET("/auth/workspaces", a.authHandler.Workspaces)
	protected.POST("/auth/switch-tenant", a.authHandler.SwitchTenant)
	protected.PATCH("/auth/profile", a.authHandler.UpdateProfile)
	protected.POST("/auth/password", a.authHandler.ChangePassword)
	protected.PATCH("/settings/workspace", a.authHandler.RenameWorkspace)
	settingsRoutes := api.Group("/settings")
	settingsRoutes.Use(authMiddleware, middleware.Tenant(db))
	settingsRoutes.GET("", require("tenant.read"), a.settingsHandler.Get)
	settingsRoutes.PUT("", require("tenant.update"), a.settingsHandler.Put)
	// Public invitation acceptance uses a one-time tenant-bound token.
	api.POST("/invitations/accept", a.memberHandler.Accept)
	// Reusable workspace invitation links: public preview/registration, authenticated binding.
	api.GET("/invitations/preview", a.memberHandler.PreviewInvitation)
	api.POST("/invitations/redeem", a.memberHandler.RedeemInvitation)
	api.POST("/invitations/bind", authMiddleware, a.memberHandler.BindInvitation)

	customerRoutes := api.Group("/customers")
	customerRoutes.Use(authMiddleware, middleware.Tenant(db))
	customerRoutes.GET("", require("customers.read"), a.customerHandler.List)
	customerRoutes.POST("", require("customers.manage"), a.customerHandler.Create)
	customerRoutes.GET("/:id", require("customers.read"), a.customerHandler.Get)
	customerRoutes.PUT("/:id", require("customers.manage"), a.customerHandler.Update)
	customerRoutes.DELETE("/:id", require("customers.manage"), a.customerHandler.Delete)
	customerRoutes.GET("/:id/contacts", require("customers.read"), a.customerHandler.ListContacts)
	customerRoutes.POST("/:id/contacts", require("customers.manage"), a.customerHandler.CreateContact)
	customerRoutes.PUT("/:id/contacts/:contactID", require("customers.manage"), a.customerHandler.UpdateContact)
	customerRoutes.PUT("/:id/contacts/:contactID/primary", require("customers.manage"), a.customerHandler.SetPrimaryContact)
	customerRoutes.DELETE("/:id/contacts/:contactID", require("customers.manage"), a.customerHandler.DeleteContact)
	customerRoutes.GET("/:id/identities", require("customers.read"), a.customerHandler.ListIdentities)
	customerRoutes.POST("/:id/identities", require("customers.manage"), a.customerHandler.AttachIdentity)
	customerRoutes.DELETE("/:id/identities/:identityID", require("customers.manage"), a.customerHandler.DetachIdentity)
	customerRoutes.GET("/:id/tags", require("customers.read"), a.customerHandler.ListCustomerTags)
	customerRoutes.POST("/:id/tags", require("customers.manage"), a.customerHandler.AttachCustomerTags)
	customerRoutes.DELETE("/:id/tags/:tagID", require("customers.manage"), a.customerHandler.DetachCustomerTag)
	customerRoutes.GET("/:id/notes", require("customers.read"), a.customerHandler.ListNotes)
	customerRoutes.POST("/:id/notes", require("customers.manage"), a.customerHandler.CreateNote)
	customerRoutes.PUT("/:id/notes/:noteID", require("customers.manage"), a.customerHandler.UpdateNote)
	customerRoutes.DELETE("/:id/notes/:noteID", require("customers.manage"), a.customerHandler.DeleteNote)
	customerRoutes.GET("/:id/timeline", require("customers.read"), a.crmHandler.Timeline)
	customerRoutes.GET("/:id/attributes", require("customers.read"), a.crmHandler.ListAttributes)
	customerRoutes.PUT("/:id/attributes/:key", require("customers.manage"), a.crmHandler.UpsertAttribute)
	customerRoutes.DELETE("/:id/attributes/:key", require("customers.manage"), a.crmHandler.DeleteAttribute)
	customerRoutes.PUT("/:id/lifecycle", require("crm.lifecycle.manage"), a.crmHandler.UpdateLifecycle)
	customerRoutes.PUT("/:id/owner", require("customers.manage"), a.crmHandler.AssignCustomerOwner)
	customerRoutes.GET("/:id/followups", require("customers.read"), a.crmHandler.ListCustomerFollowups)
	customerRoutes.POST("/:id/followups", require("crm.followups.manage"), a.crmHandler.CreateCustomerFollowup)

	// 客户运营与高级 CRM：按租户上下文 + RBAC 隔离。
	crmRoutes := api.Group("/crm")
	crmRoutes.Use(authMiddleware, middleware.Tenant(db))
	crmRoutes.GET("/overview", require("crm.analytics.read"), a.crmHandler.OperationsOverview)
	crmRoutes.GET("/segments", require("customers.read"), a.crmHandler.ListSegments)
	crmRoutes.POST("/segments", require("crm.segments.manage"), a.crmHandler.CreateSegment)
	crmRoutes.GET("/segments/:segmentID/customers", require("customers.read"), a.crmHandler.SegmentCustomers)
	crmRoutes.POST("/segments/:segmentID/members", require("crm.segments.manage"), a.crmHandler.AddSegmentMembers)
	crmRoutes.POST("/segments/:segmentID/members/remove", require("crm.segments.manage"), a.crmHandler.RemoveSegmentMembers)
	crmRoutes.DELETE("/segments/:segmentID", require("crm.segments.manage"), a.crmHandler.DeleteSegment)
	crmRoutes.GET("/followups", require("customers.read"), a.crmHandler.ListFollowups)
	crmRoutes.POST("/followups", require("crm.followups.manage"), a.crmHandler.CreateFollowup)
	crmRoutes.PUT("/followups/:followupID/status", require("crm.followups.manage"), a.crmHandler.UpdateFollowupStatus)

	// 营销活动与客户触达。
	marketingRoutes := api.Group("/marketing")
	marketingRoutes.Use(authMiddleware, middleware.Tenant(db))
	marketingRoutes.GET("/campaigns", require("marketing.read"), a.marketingHandler.List)
	marketingRoutes.POST("/campaigns", require("marketing.manage"), a.marketingHandler.Create)
	marketingRoutes.GET("/campaigns/:campaignID/audience", require("marketing.read"), a.marketingHandler.Audience)
	marketingRoutes.POST("/campaigns/:campaignID/prepare", require("marketing.manage"), a.marketingHandler.Prepare)
	marketingRoutes.POST("/campaigns/:campaignID/send", require("marketing.send"), a.marketingHandler.Send)
	marketingRoutes.POST("/campaigns/:campaignID/schedule", require("marketing.send"), a.marketingHandler.Schedule)
	marketingRoutes.POST("/campaigns/:campaignID/pause", require("marketing.manage"), a.marketingHandler.Pause)
	marketingRoutes.POST("/campaigns/:campaignID/resume", require("marketing.manage"), a.marketingHandler.Resume)
	marketingRoutes.GET("/campaigns/:campaignID/stats", require("marketing.read"), a.marketingHandler.Stats)
	marketingRoutes.GET("/campaigns/:campaignID/recipients", require("marketing.read"), a.marketingHandler.Recipients)

	marketingRoutes.GET("/templates", require("marketing.read"), a.marketingHandler.ListTemplates)
	marketingRoutes.POST("/templates", require("marketing.templates.manage"), a.marketingHandler.CreateTemplate)
	marketingRoutes.PUT("/templates/:templateID", require("marketing.templates.manage"), a.marketingHandler.UpdateTemplate)
	marketingRoutes.DELETE("/templates/:templateID", require("marketing.templates.manage"), a.marketingHandler.DeleteTemplate)
	marketingRoutes.GET("/consents", require("marketing.read"), a.marketingHandler.ListConsents)
	marketingRoutes.POST("/consent", require("marketing.consent.manage"), a.marketingHandler.SetConsent)
	marketingRoutes.GET("/providers", require("marketing.read"), a.marketingHandler.ListProviders)
	marketingRoutes.POST("/providers", require("marketing.providers.manage"), a.marketingHandler.SaveProvider)
	marketingRoutes.GET("/providers/default", require("marketing.read"), a.marketingHandler.DefaultProvider)
	marketingRoutes.DELETE("/providers/default", require("marketing.providers.manage"), a.marketingHandler.ClearProviderDefault)
	marketingRoutes.GET("/providers/:providerID", require("marketing.read"), a.marketingHandler.ProviderDetail)
	marketingRoutes.DELETE("/providers/:providerID", require("marketing.providers.manage"), a.marketingHandler.DeleteProvider)
	marketingRoutes.PATCH("/providers/:providerID", require("marketing.providers.manage"), a.marketingHandler.UpdateProvider)
	marketingRoutes.PATCH("/providers/:providerID/default", require("marketing.providers.manage"), a.marketingHandler.SetProviderDefault)
	api.GET("/marketing/open/:token", a.marketingHandler.Open)
	api.GET("/marketing/click/:token", a.marketingHandler.Click)
	api.GET("/marketing/unsubscribe/:token", a.marketingHandler.Unsubscribe)

	tagRoutes := api.Group("/customer-tags")
	tagRoutes.Use(authMiddleware, middleware.Tenant(db))
	tagRoutes.GET("", require("customers.read"), a.customerHandler.ListTags)
	tagRoutes.POST("", require("customers.manage"), a.customerHandler.CreateTag)
	tagRoutes.GET("/:tagID", require("customers.read"), a.customerHandler.GetTag)
	tagRoutes.PUT("/:tagID", require("customers.manage"), a.customerHandler.UpdateTag)
	tagRoutes.DELETE("/:tagID", require("customers.manage"), a.customerHandler.DeleteTag)

	contactLookupRoutes := api.Group("/customer-contacts")
	contactLookupRoutes.Use(authMiddleware, middleware.Tenant(db))
	contactLookupRoutes.GET("/lookup", require("customers.read"), a.customerHandler.LookupContacts)

	identityLookupRoutes := api.Group("/customer-identities")
	identityLookupRoutes.Use(authMiddleware, middleware.Tenant(db))
	identityLookupRoutes.GET("/resolve", require("customers.read"), a.customerHandler.ResolveCustomerIdentity)

	channelRoutes := api.Group("/channels")
	channelRoutes.Use(authMiddleware, middleware.Tenant(db))
	channelRoutes.GET("", require("channels.read"), a.channelHandler.List)
	channelRoutes.POST("", require("channels.manage"), a.channelHandler.Create)
	channelRoutes.PATCH("/:channelID", require("channels.manage"), a.channelHandler.Update)
	channelRoutes.GET("/:channelID/integrations", require("channels.read"), a.integrationHandler.List)
	channelRoutes.POST("/:channelID/integrations", require("integrations.manage"), a.integrationHandler.Create)
	channelRoutes.POST("/:channelID/deliveries/:deliveryID/retry", require("integrations.manage"), a.integrationHandler.RetryDelivery)

	// Provider callbacks are authenticated by provider signatures/secrets in the handler.
	api.GET("/webhooks/whatsapp/:publicKey", a.integrationHandler.VerifyWhatsApp)
	api.POST("/webhooks/whatsapp/:publicKey", a.integrationHandler.WhatsAppWebhook)
	api.POST("/webhooks/telegram/:publicKey", a.integrationHandler.TelegramWebhook)

	apiKeyRoutes := api.Group("/api-keys")
	apiKeyRoutes.Use(authMiddleware, middleware.Tenant(db))
	apiKeyRoutes.GET("", require("api_keys.manage"), a.channelHandler.ListAPIKeys)
	apiKeyRoutes.POST("", require("api_keys.manage"), a.channelHandler.CreateAPIKey)
	apiKeyRoutes.POST("/:keyID/revoke", require("api_keys.manage"), a.channelHandler.RevokeAPIKey)

	// Public web widget routes. Origin allowlisting is enforced per channel.
	publicWeb := api.Group("/public/web")
	publicWeb.Use(a.channelHandler.WebOriginGuard())
	publicWeb.OPTIONS("/:publicKey/bootstrap", a.channelHandler.WebOptions)
	publicWeb.GET("/:publicKey/bootstrap", a.channelHandler.PublicRateLimit(120, time.Minute, "ip"), a.channelHandler.Bootstrap)
	publicWeb.OPTIONS("/:publicKey/sessions", a.channelHandler.WebOptions)
	publicWeb.POST("/:publicKey/sessions", a.channelHandler.PublicRateLimit(5, time.Minute, "ip"), a.channelHandler.CreateWebSession)
	publicWeb.OPTIONS("/:publicKey/conversations/:conversationID/messages", a.channelHandler.WebOptions)
	visitorRoutes := publicWeb.Group("/:publicKey/conversations")
	visitorRoutes.Use(a.channelHandler.VisitorMiddleware())
	visitorRoutes.GET("/:conversationID/messages",
		a.channelHandler.PublicRateLimit(120, time.Minute, "visitor-read"), a.channelHandler.ListWebMessages)
	visitorRoutes.POST("/:conversationID/messages",
		a.channelHandler.PublicRateLimit(30, time.Minute, "visitor-send"), a.channelHandler.SendWebMessage)
	visitorRoutes.OPTIONS("/:conversationID/messages/:messageID/attachments", a.channelHandler.WebOptions)
	visitorRoutes.POST("/:conversationID/messages/:messageID/attachments",
		a.channelHandler.PublicRateLimit(10, time.Minute, "visitor-attachment"), a.attachmentHandler.UploadVisitor)
	visitorRoutes.GET("/:conversationID/attachments/:attachmentID",
		a.channelHandler.PublicRateLimit(60, time.Minute, "visitor-attachment-read"), a.attachmentHandler.DownloadVisitor)

	// Server-to-server API channel routes use tenant API keys, not visitor tokens.
	channelAPIRoutes := api.Group("/channel-api")
	channelAPIRoutes.Use(a.channelHandler.APIKeyMiddleware(), a.channelHandler.APIKeyRateLimit(600, time.Minute), middleware.Tenant(db))
	channelAPIRoutes.POST("/:publicKey/messages", handler.RequireAPIKeyScope("channels:write"), a.channelHandler.IngestAPIMessage)
	channelAPIRoutes.GET("/:publicKey/conversations/:conversationID/messages", handler.RequireAPIKeyScope("channels:read"), a.channelHandler.ListAPIConversationMessages)

	aiModelRoutes := api.Group("/ai/models")
	aiModelRoutes.Use(authMiddleware, middleware.Tenant(db))
	aiModelRoutes.GET("", require("ai.config.manage"), a.aiHandler.List)
	aiModelRoutes.POST("", require("ai.config.manage"), a.aiHandler.Create)
	aiModelRoutes.PATCH("/:modelID", require("ai.config.manage"), a.aiHandler.Update)
	aiModelRoutes.DELETE("/:modelID", require("ai.config.manage"), a.aiHandler.Delete)
	aiModelRoutes.POST("/:modelID/test", require("ai.config.manage"), a.aiHandler.Test)

	knowledgeRoutes := api.Group("/knowledge-bases")
	knowledgeRoutes.Use(authMiddleware, middleware.Tenant(db))
	knowledgeRoutes.GET("", require("knowledge.read"), a.knowledgeHandler.List)
	knowledgeRoutes.POST("", require("knowledge.manage"), a.knowledgeHandler.Create)
	knowledgeRoutes.PATCH("/:kbID", require("knowledge.manage"), a.knowledgeHandler.Update)
	knowledgeRoutes.PATCH("/:kbID/status", require("knowledge.manage"), a.knowledgeHandler.SetStatus)
	knowledgeRoutes.DELETE("/:kbID", require("knowledge.manage"), a.knowledgeHandler.Delete)
	knowledgeRoutes.GET("/:kbID/index-stats", require("knowledge.read"), a.knowledgeHandler.IndexStats)
	knowledgeRoutes.GET("/:kbID/index-jobs", require("knowledge.read"), a.knowledgeHandler.IndexJobs)
	knowledgeRoutes.POST("/:kbID/retry-failed", require("knowledge.manage"), a.knowledgeHandler.RetryFailed)
	knowledgeRoutes.POST("/:kbID/documents/text", require("knowledge.manage"), a.knowledgeHandler.IngestText)
	knowledgeRoutes.POST("/:kbID/documents", require("knowledge.manage"), a.knowledgeHandler.UploadDocument)
	knowledgeRoutes.GET("/:kbID/documents", require("knowledge.read"), a.knowledgeHandler.ListDocuments)
	knowledgeRoutes.GET("/:kbID/documents/:documentID/download", require("knowledge.read"), a.knowledgeHandler.DownloadDocument)
	knowledgeRoutes.POST("/:kbID/documents/:documentID/versions", require("knowledge.manage"), a.knowledgeHandler.UploadDocumentVersion)
	knowledgeRoutes.GET("/:kbID/documents/:documentID/versions", require("knowledge.read"), a.knowledgeHandler.ListDocumentVersions)
	knowledgeRoutes.GET("/:kbID/documents/:documentID/versions/:versionID/download", require("knowledge.read"), a.knowledgeHandler.DownloadDocumentVersion)
	knowledgeRoutes.POST("/:kbID/documents/:documentID/versions/:versionID/restore", require("knowledge.manage"), a.knowledgeHandler.RestoreDocumentVersion)
	knowledgeRoutes.POST("/:kbID/documents/:documentID/reindex", require("knowledge.manage"), a.knowledgeHandler.ReindexDocument)
	knowledgeRoutes.DELETE("/:kbID/documents/:documentID", require("knowledge.manage"), a.knowledgeHandler.DeleteDocument)
	knowledgeRoutes.POST("/:kbID/search", require("knowledge.search"), a.knowledgeHandler.Search)

	aiPromptRoutes := api.Group("/ai/prompts")
	aiPromptRoutes.Use(authMiddleware, middleware.Tenant(db))
	aiPromptRoutes.GET("", require("ai.config.manage"), a.aiHandler.ListPrompts)
	aiPromptRoutes.POST("", require("ai.config.manage"), a.aiHandler.CreatePrompt)
	aiPromptRoutes.PATCH("/:promptID", require("ai.config.manage"), a.aiHandler.UpdatePrompt)
	aiPromptRoutes.DELETE("/:promptID", require("ai.config.manage"), a.aiHandler.DeletePrompt)
	aiPromptRoutes.POST("/:promptID/activate", require("ai.config.manage"), a.aiHandler.ActivatePrompt)

	qualityRoutes := api.Group("/quality")
	qualityRoutes.Use(authMiddleware, middleware.Tenant(db))
	qualityRoutes.GET("/dashboard", require("quality.read"), a.qualityHandler.Dashboard)
	qualityRoutes.GET("/reviews", require("quality.read"), a.qualityHandler.ListReviews)
	qualityRoutes.GET("/reviews/:reviewID", require("quality.read"), a.qualityHandler.ReviewDetail)
	qualityRoutes.PATCH("/flags/:flagID", require("quality.manage"), a.qualityHandler.UpdateFlag)
	qualityRoutes.GET("/scorecards", require("quality.read"), a.qualityHandler.ListScorecards)
	qualityRoutes.POST("/scorecards", require("quality.manage"), a.qualityHandler.CreateScorecard)

	conversationRoutes := api.Group("/conversations")
	conversationRoutes.Use(authMiddleware, middleware.Tenant(db))
	// SSE opens short tenant transactions per poll; do not wrap the long-lived stream in tenant middleware.
	api.GET("/conversations/:conversationID/events/stream", authMiddleware, requireWithDB(db, "conversations.read"), a.realtimeHandler.ConversationEvents)
	conversationRoutes.GET("", require("conversations.read"), a.conversationHandler.List)
	conversationRoutes.POST("", require("conversations.manage"), a.conversationHandler.Create)
	conversationRoutes.GET("/:conversationID", require("conversations.read"), a.conversationHandler.Get)
	conversationRoutes.PATCH("/:conversationID/status", require("conversations.manage"), a.conversationHandler.UpdateStatus)
	conversationRoutes.PATCH("/:conversationID/priority", require("conversations.manage"), a.conversationHandler.UpdatePriority)
	conversationRoutes.GET("/:conversationID/assignments", require("conversations.read"), a.conversationHandler.ListAssignments)
	conversationRoutes.POST("/:conversationID/assignments/auto", require("conversations.assign"), a.supportopsHandler.AutoAssign)
	conversationRoutes.POST("/:conversationID/assignments/claim", require("conversations.reply"), a.supportopsHandler.ClaimConversation)
	conversationRoutes.POST("/:conversationID/internal-notes", require("support.notes.write"), a.supportopsHandler.CreateNote)
	conversationRoutes.GET("/:conversationID/internal-notes", require("support.notes.read"), a.supportopsHandler.ListNotes)
	conversationRoutes.POST("/:conversationID/assignments", require("conversations.assign"), a.conversationHandler.Assign)
	conversationRoutes.POST("/:conversationID/unassign", require("conversations.assign"), a.conversationHandler.Unassign)
	conversationRoutes.GET("/:conversationID/messages", require("conversations.read"), a.conversationHandler.ListMessages)
	conversationRoutes.POST("/:conversationID/messages", require("conversations.reply"), a.conversationHandler.SendMessage)
	conversationRoutes.GET("/:conversationID/attachments", require("conversations.read"), a.attachmentHandler.ListConversation)
	conversationRoutes.POST("/:conversationID/messages/:messageID/attachments", require("conversations.reply"), a.attachmentHandler.Upload)
	api.GET("/attachments/:attachmentID/download", authMiddleware, middleware.Tenant(db), require("conversations.read"), a.attachmentHandler.Download)
	conversationRoutes.GET("/:conversationID/events", require("conversations.read"), a.conversationHandler.ListEvents)
	conversationRoutes.GET("/:conversationID/ai-runs", require("conversations.read"), a.aiHandler.ListConversationRuns)
	conversationRoutes.POST("/:conversationID/quality-evaluations", require("quality.manage"), a.qualityHandler.EvaluateConversation)
	conversationRoutes.PATCH("/:conversationID/handling-mode", require("conversations.manage"), a.aiHandler.SetHandlingMode)
	conversationRoutes.POST("/:conversationID/close", require("conversations.manage"), func(c *gin.Context) {
		c.Set("conversation_close_shortcut", true)
		a.conversationHandler.UpdateStatus(c)
	})

	// 客服运营工作台。
	supportRoutes := api.Group("/support")
	supportRoutes.Use(authMiddleware, middleware.Tenant(db))
	supportRoutes.GET("/overview", require("support.analytics.read"), a.supportopsHandler.Overview)
	supportRoutes.GET("/presence", require("support.presence.manage"), a.supportopsHandler.GetPresence)
	supportRoutes.PUT("/presence", require("support.presence.manage"), a.supportopsHandler.UpdatePresence)
	supportRoutes.GET("/agents", require("users.read"), a.supportopsHandler.ListAgents)
	supportRoutes.GET("/teams", require("users.read"), a.supportopsHandler.ListTeams)
	supportRoutes.POST("/teams", require("support.teams.manage"), a.supportopsHandler.CreateTeam)
	supportRoutes.PATCH("/teams/:teamID", require("support.teams.manage"), a.supportopsHandler.UpdateTeam)
	supportRoutes.DELETE("/teams/:teamID", require("support.teams.manage"), a.supportopsHandler.DeleteTeam)
	supportRoutes.GET("/teams/:teamID/members", require("users.read"), a.supportopsHandler.ListTeamMembers)
	supportRoutes.POST("/teams/:teamID/members", require("support.teams.manage"), a.supportopsHandler.AddTeamMember)
	supportRoutes.DELETE("/teams/:teamID/members/:userID", require("support.teams.manage"), a.supportopsHandler.RemoveTeamMember)
	supportRoutes.GET("/quick-replies", require("conversations.read"), a.supportopsHandler.ListQuickReplies)
	supportRoutes.POST("/quick-replies", require("support.quick_replies.manage"), a.supportopsHandler.CreateQuickReply)
	supportRoutes.PATCH("/quick-replies/:replyID", require("support.quick_replies.manage"), a.supportopsHandler.UpdateQuickReply)
	supportRoutes.DELETE("/quick-replies/:replyID", require("support.quick_replies.manage"), a.supportopsHandler.DeleteQuickReply)
	supportRoutes.GET("/sla-policies", require("support.analytics.read"), a.supportopsHandler.ListSLAPolicies)
	supportRoutes.POST("/sla-policies", require("support.sla.manage"), a.supportopsHandler.CreateSLAPolicy)
	supportRoutes.PATCH("/sla-policies/:policyID", require("support.sla.manage"), a.supportopsHandler.UpdateSLAPolicy)
	supportRoutes.DELETE("/sla-policies/:policyID", require("support.sla.manage"), a.supportopsHandler.DeleteSLAPolicy)

	// 工作流定义与执行历史。
	workflowRoutes := api.Group("/workflows")
	workflowRoutes.Use(authMiddleware, middleware.Tenant(db))
	workflowRoutes.GET("", require("workflows.read"), a.workflowHandler.List)
	workflowRoutes.POST("", require("workflows.manage"), a.workflowHandler.Create)
	workflowRoutes.GET("/:workflowID", require("workflows.read"), a.workflowHandler.Get)
	workflowRoutes.PUT("/:workflowID", require("workflows.manage"), a.workflowHandler.Update)
	workflowRoutes.DELETE("/:workflowID", require("workflows.manage"), a.workflowHandler.Archive)
	workflowRoutes.POST("/:workflowID/test", require("workflows.manage"), a.workflowHandler.Test)
	workflowRoutes.GET("/:workflowID/runs", require("workflows.runs.read"), a.workflowHandler.Runs)
	workflowRunRoutes := api.Group("/workflow-runs")
	workflowRunRoutes.Use(authMiddleware, middleware.Tenant(db))
	workflowRunRoutes.GET("/:runID", require("workflows.runs.read"), a.workflowHandler.RunDetail)
	workflowRunRoutes.POST("/:runID/retry", require("workflows.manage"), a.workflowHandler.RetryRun)

	// 数据分析中心。
	analyticsRoutes := api.Group("/analytics")
	analyticsRoutes.Use(authMiddleware, middleware.Tenant(db))
	analyticsRoutes.GET("/overview", require("analytics.read"), a.analyticsHandler.Overview)
	analyticsRoutes.GET("/conversations/trend", require("analytics.read"), a.analyticsHandler.ConversationTrend)
	analyticsRoutes.GET("/channels", require("analytics.read"), a.analyticsHandler.ListChannels)
	analyticsRoutes.GET("/agents", require("analytics.read"), a.analyticsHandler.ListAgents)
	analyticsRoutes.GET("/ai-usage", require("analytics.read"), a.analyticsHandler.AIUsage)
	analyticsRoutes.GET("/customers", require("analytics.read"), a.analyticsHandler.ListCustomers)
	analyticsRoutes.GET("/export", require("analytics.read"), a.analyticsHandler.Export)
	analyticsRoutes.GET("/saved-reports", require("analytics.read"), a.analyticsHandler.ListSavedReports)
	analyticsRoutes.POST("/saved-reports", require("analytics.reports.manage"), a.analyticsHandler.CreateSavedReport)
	analyticsRoutes.DELETE("/saved-reports/:reportID", require("analytics.reports.manage"), a.analyticsHandler.DeleteSavedReport)

	ticketRoutes := api.Group("/tickets")
	ticketRoutes.Use(authMiddleware, middleware.Tenant(db))
	ticketRoutes.GET("", require("tickets.read"), a.ticketHandler.List)
	ticketRoutes.POST("", require("tickets.manage"), a.ticketHandler.Create)
	ticketRoutes.GET("/:ticketID", require("tickets.read"), a.ticketHandler.Get)
	ticketRoutes.PATCH("/:ticketID", require("tickets.manage"), a.ticketHandler.Update)
	ticketRoutes.GET("/:ticketID/comments", require("tickets.read"), a.ticketHandler.ListComments)
	ticketRoutes.POST("/:ticketID/comments", require("tickets.manage"), a.ticketHandler.CreateComment)

	billingRoutes := api.Group("/billing")
	billingRoutes.Use(authMiddleware, middleware.Tenant(db))
	billingRoutes.GET("/plans", require("billing.read"), a.billingHandler.ListPlans)
	billingRoutes.GET("/subscription", require("billing.read"), a.billingHandler.Subscription)
	billingRoutes.GET("/usage", require("billing.read"), a.billingHandler.Usage)
	billingRoutes.GET("/invoices", require("billing.read"), a.billingHandler.ListInvoices)

	// 平台级操作独立于租户 JWT/RLS 路由，使用平台管理员密钥鉴权。
	platformRoutes := api.Group("/platform")
	platformRoutes.Use(handler.AdminMiddleware())
	platformRoutes.GET("/overview", a.platformHandler.Overview)
	platformRoutes.GET("/tenants", a.platformHandler.ListTenants)
	platformRoutes.PATCH("/tenants/:tenantID", a.platformHandler.UpdateTenant)
	platformRoutes.GET("/tenants/:tenantID/usage", a.platformHandler.TenantUsage)
	platformRoutes.GET("/plans", a.platformHandler.ListPlans)
	platformRoutes.GET("/audit", a.platformHandler.Audit)

	memberRoutes := api.Group("/members")
	memberRoutes.Use(authMiddleware, middleware.Tenant(db))
	memberRoutes.GET("", require("users.read"), a.memberHandler.List)
	// Register static invitation paths before wildcard member paths.
	memberRoutes.GET("/invitations", require("users.manage"), a.memberHandler.ListInvitations)
	memberRoutes.POST("/invitations", require("users.manage"), a.memberHandler.Invite)
	memberRoutes.POST("/invite-links", require("users.manage"), a.memberHandler.CreateInviteLink)
	memberRoutes.POST("/invitations/:invitationID/revoke", require("users.manage"), a.memberHandler.RevokeInvitation)
	memberRoutes.GET("/:memberID", require("users.read"), a.memberHandler.Get)
	memberRoutes.PATCH("/:memberID/status", require("users.manage"), a.memberHandler.UpdateStatus)
	memberRoutes.DELETE("/:memberID", require("users.manage"), a.memberHandler.Remove)
	memberRoutes.POST("/:memberID/transfer-ownership", a.memberHandler.TransferOwnership)

	rbacRoutes := api.Group("/rbac")
	rbacRoutes.Use(authMiddleware, middleware.Tenant(db))
	rbacRoutes.GET("/me/permissions", a.rbacHandler.MyPermissions)
	rbacRoutes.GET("/permissions", require("roles.manage"), a.rbacHandler.ListPermissions)
	rbacRoutes.GET("/roles", require("roles.manage"), a.rbacHandler.ListRoles)
	rbacRoutes.POST("/roles", require("roles.manage"), a.rbacHandler.CreateRole)
	rbacRoutes.PUT("/roles/:roleID", require("roles.manage"), a.rbacHandler.UpdateRole)
	rbacRoutes.GET("/roles/:roleID/permissions", require("roles.manage"), a.rbacHandler.GetRolePermissions)
	rbacRoutes.PUT("/roles/:roleID/permissions", require("roles.manage"), a.rbacHandler.UpdateRolePermissions)
	rbacRoutes.DELETE("/roles/:roleID", require("roles.manage"), a.rbacHandler.DeleteRole)
	rbacRoutes.GET("/members/:memberID/roles", require("users.manage"), a.rbacHandler.GetMemberRoles)
	rbacRoutes.PUT("/members/:memberID/roles", require("users.manage"), a.rbacHandler.UpdateMemberRoles)
	api.GET("/system/info", func(c *gin.Context) {
		commonhttp.OK(c, http.StatusOK, gin.H{"service": appName, "version": "0.1.0"})
	})

	r.NoRoute(func(c *gin.Context) {
		commonhttp.Error(c, http.StatusNotFound, "NOT_FOUND", "resource not found")
	})
	r.NoMethod(func(c *gin.Context) {
		commonhttp.Error(c, http.StatusMethodNotAllowed, "METHOD_NOT_ALLOWED", "method not allowed")
	})
	return r
}
