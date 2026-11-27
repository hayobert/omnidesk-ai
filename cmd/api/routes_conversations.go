package main

import (
	"github.com/gin-gonic/gin"
	"github.com/hayobert/omnidesk-ai/internal/common/middleware"
)

func (d routeDeps) registerConversations() {
	conversationRoutes := d.api.Group("/conversations")
	conversationRoutes.Use(d.auth, middleware.Tenant(d.db))
	// SSE opens short tenant transactions per poll; do not wrap the long-lived stream in tenant middleware.
	d.api.GET("/conversations/:conversationID/events/stream", d.auth, d.requireWithDB(d.db, "conversations.read"), d.a.realtimeHandler.ConversationEvents)
	conversationRoutes.GET("", d.require("conversations.read"), d.a.conversationHandler.List)
	conversationRoutes.POST("", d.require("conversations.manage"), d.a.conversationHandler.Create)
	conversationRoutes.GET("/:conversationID", d.require("conversations.read"), d.a.conversationHandler.Get)
	conversationRoutes.PATCH("/:conversationID/status", d.require("conversations.manage"), d.a.conversationHandler.UpdateStatus)
	conversationRoutes.PATCH("/:conversationID/priority", d.require("conversations.manage"), d.a.conversationHandler.UpdatePriority)
	conversationRoutes.GET("/:conversationID/assignments", d.require("conversations.read"), d.a.conversationHandler.ListAssignments)
	conversationRoutes.POST("/:conversationID/assignments/auto", d.require("conversations.assign"), d.a.supportopsHandler.AutoAssign)
	conversationRoutes.POST("/:conversationID/assignments/claim", d.require("conversations.reply"), d.a.supportopsHandler.ClaimConversation)
	conversationRoutes.POST("/:conversationID/internal-notes", d.require("support.notes.write"), d.a.supportopsHandler.CreateNote)
	conversationRoutes.GET("/:conversationID/internal-notes", d.require("support.notes.read"), d.a.supportopsHandler.ListNotes)
	conversationRoutes.POST("/:conversationID/assignments", d.require("conversations.assign"), d.a.conversationHandler.Assign)
	conversationRoutes.POST("/:conversationID/unassign", d.require("conversations.assign"), d.a.conversationHandler.Unassign)
	conversationRoutes.GET("/:conversationID/messages", d.require("conversations.read"), d.a.conversationHandler.ListMessages)
	conversationRoutes.POST("/:conversationID/messages", d.require("conversations.reply"), d.a.conversationHandler.SendMessage)
	conversationRoutes.GET("/:conversationID/attachments", d.require("conversations.read"), d.a.attachmentHandler.ListConversation)
	conversationRoutes.POST("/:conversationID/messages/:messageID/attachments", d.require("conversations.reply"), d.a.attachmentHandler.Upload)
	d.api.GET("/attachments/:attachmentID/download", d.auth, middleware.Tenant(d.db), d.require("conversations.read"), d.a.attachmentHandler.Download)
	conversationRoutes.GET("/:conversationID/events", d.require("conversations.read"), d.a.conversationHandler.ListEvents)
	conversationRoutes.GET("/:conversationID/ai-runs", d.require("conversations.read"), d.a.aiHandler.ListConversationRuns)
	conversationRoutes.POST("/:conversationID/quality-evaluations", d.require("quality.manage"), d.a.qualityHandler.EvaluateConversation)
	conversationRoutes.PATCH("/:conversationID/handling-mode", d.require("conversations.manage"), d.a.aiHandler.SetHandlingMode)
	conversationRoutes.POST("/:conversationID/close", d.require("conversations.manage"), func(c *gin.Context) {
		c.Set("conversation_close_shortcut", true)
		d.a.conversationHandler.UpdateStatus(c)
	})

	// 客服运营工作台。
	supportRoutes := d.api.Group("/support")
	supportRoutes.Use(d.auth, middleware.Tenant(d.db))
	supportRoutes.GET("/overview", d.require("support.analytics.read"), d.a.supportopsHandler.Overview)
	supportRoutes.GET("/presence", d.require("support.presence.manage"), d.a.supportopsHandler.GetPresence)
	supportRoutes.PUT("/presence", d.require("support.presence.manage"), d.a.supportopsHandler.UpdatePresence)
	supportRoutes.GET("/agents", d.require("users.read"), d.a.supportopsHandler.ListAgents)
	supportRoutes.GET("/teams", d.require("users.read"), d.a.supportopsHandler.ListTeams)
	supportRoutes.POST("/teams", d.require("support.teams.manage"), d.a.supportopsHandler.CreateTeam)
	supportRoutes.PATCH("/teams/:teamID", d.require("support.teams.manage"), d.a.supportopsHandler.UpdateTeam)
	supportRoutes.DELETE("/teams/:teamID", d.require("support.teams.manage"), d.a.supportopsHandler.DeleteTeam)
	supportRoutes.GET("/teams/:teamID/members", d.require("users.read"), d.a.supportopsHandler.ListTeamMembers)
	supportRoutes.POST("/teams/:teamID/members", d.require("support.teams.manage"), d.a.supportopsHandler.AddTeamMember)
	supportRoutes.DELETE("/teams/:teamID/members/:userID", d.require("support.teams.manage"), d.a.supportopsHandler.RemoveTeamMember)
	supportRoutes.GET("/quick-replies", d.require("conversations.read"), d.a.supportopsHandler.ListQuickReplies)
	supportRoutes.POST("/quick-replies", d.require("support.quick_replies.manage"), d.a.supportopsHandler.CreateQuickReply)
	supportRoutes.PATCH("/quick-replies/:replyID", d.require("support.quick_replies.manage"), d.a.supportopsHandler.UpdateQuickReply)
	supportRoutes.DELETE("/quick-replies/:replyID", d.require("support.quick_replies.manage"), d.a.supportopsHandler.DeleteQuickReply)
	supportRoutes.GET("/sla-policies", d.require("support.analytics.read"), d.a.supportopsHandler.ListSLAPolicies)
	supportRoutes.POST("/sla-policies", d.require("support.sla.manage"), d.a.supportopsHandler.CreateSLAPolicy)
	supportRoutes.PATCH("/sla-policies/:policyID", d.require("support.sla.manage"), d.a.supportopsHandler.UpdateSLAPolicy)
	supportRoutes.DELETE("/sla-policies/:policyID", d.require("support.sla.manage"), d.a.supportopsHandler.DeleteSLAPolicy)
}
