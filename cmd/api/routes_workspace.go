package main

import (
	"github.com/hayobert/omnidesk-ai/internal/common/middleware"
)

func (d routeDeps) registerWorkspace() {
	// 工作流定义与执行历史。
	workflowRoutes := d.api.Group("/workflows")
	workflowRoutes.Use(d.auth, middleware.Tenant(d.db))
	workflowRoutes.GET("", d.require("workflows.read"), d.a.workflowHandler.List)
	workflowRoutes.POST("", d.require("workflows.manage"), d.a.workflowHandler.Create)
	workflowRoutes.GET("/:workflowID", d.require("workflows.read"), d.a.workflowHandler.Get)
	workflowRoutes.PUT("/:workflowID", d.require("workflows.manage"), d.a.workflowHandler.Update)
	workflowRoutes.DELETE("/:workflowID", d.require("workflows.manage"), d.a.workflowHandler.Archive)
	workflowRoutes.POST("/:workflowID/test", d.require("workflows.manage"), d.a.workflowHandler.Test)
	workflowRoutes.GET("/:workflowID/runs", d.require("workflows.runs.read"), d.a.workflowHandler.Runs)
	workflowRunRoutes := d.api.Group("/workflow-runs")
	workflowRunRoutes.Use(d.auth, middleware.Tenant(d.db))
	workflowRunRoutes.GET("/:runID", d.require("workflows.runs.read"), d.a.workflowHandler.RunDetail)
	workflowRunRoutes.POST("/:runID/retry", d.require("workflows.manage"), d.a.workflowHandler.RetryRun)

	// 数据分析中心。
	analyticsRoutes := d.api.Group("/analytics")
	analyticsRoutes.Use(d.auth, middleware.Tenant(d.db))
	analyticsRoutes.GET("/overview", d.require("analytics.read"), d.a.analyticsHandler.Overview)
	analyticsRoutes.GET("/conversations/trend", d.require("analytics.read"), d.a.analyticsHandler.ConversationTrend)
	analyticsRoutes.GET("/channels", d.require("analytics.read"), d.a.analyticsHandler.ListChannels)
	analyticsRoutes.GET("/agents", d.require("analytics.read"), d.a.analyticsHandler.ListAgents)
	analyticsRoutes.GET("/ai-usage", d.require("analytics.read"), d.a.analyticsHandler.AIUsage)
	analyticsRoutes.GET("/customers", d.require("analytics.read"), d.a.analyticsHandler.ListCustomers)
	analyticsRoutes.GET("/export", d.require("analytics.read"), d.a.analyticsHandler.Export)
	analyticsRoutes.GET("/saved-reports", d.require("analytics.read"), d.a.analyticsHandler.ListSavedReports)
	analyticsRoutes.POST("/saved-reports", d.require("analytics.reports.manage"), d.a.analyticsHandler.CreateSavedReport)
	analyticsRoutes.DELETE("/saved-reports/:reportID", d.require("analytics.reports.manage"), d.a.analyticsHandler.DeleteSavedReport)

	ticketRoutes := d.api.Group("/tickets")
	ticketRoutes.Use(d.auth, middleware.Tenant(d.db))
	ticketRoutes.GET("", d.require("tickets.read"), d.a.ticketHandler.List)
	ticketRoutes.POST("", d.require("tickets.manage"), d.a.ticketHandler.Create)
	ticketRoutes.GET("/:ticketID", d.require("tickets.read"), d.a.ticketHandler.Get)
	ticketRoutes.PATCH("/:ticketID", d.require("tickets.manage"), d.a.ticketHandler.Update)
	ticketRoutes.GET("/:ticketID/comments", d.require("tickets.read"), d.a.ticketHandler.ListComments)
	ticketRoutes.POST("/:ticketID/comments", d.require("tickets.manage"), d.a.ticketHandler.CreateComment)

	billingRoutes := d.api.Group("/billing")
	billingRoutes.Use(d.auth, middleware.Tenant(d.db))
	billingRoutes.GET("/plans", d.require("billing.read"), d.a.billingHandler.ListPlans)
	billingRoutes.GET("/subscription", d.require("billing.read"), d.a.billingHandler.Subscription)
	billingRoutes.GET("/usage", d.require("billing.read"), d.a.billingHandler.Usage)
	billingRoutes.GET("/invoices", d.require("billing.read"), d.a.billingHandler.ListInvoices)

	memberRoutes := d.api.Group("/members")
	memberRoutes.Use(d.auth, middleware.Tenant(d.db))
	memberRoutes.GET("", d.require("users.read"), d.a.memberHandler.List)
	// Register static invitation paths before wildcard member paths.
	memberRoutes.GET("/invitations", d.require("users.manage"), d.a.memberHandler.ListInvitations)
	memberRoutes.POST("/invitations", d.require("users.manage"), d.a.memberHandler.Invite)
	memberRoutes.POST("/invite-links", d.require("users.manage"), d.a.memberHandler.CreateInviteLink)
	memberRoutes.POST("/invitations/:invitationID/revoke", d.require("users.manage"), d.a.memberHandler.RevokeInvitation)
	memberRoutes.GET("/:memberID", d.require("users.read"), d.a.memberHandler.Get)
	memberRoutes.PATCH("/:memberID/status", d.require("users.manage"), d.a.memberHandler.UpdateStatus)
	memberRoutes.DELETE("/:memberID", d.require("users.manage"), d.a.memberHandler.Remove)
	memberRoutes.POST("/:memberID/transfer-ownership", d.a.memberHandler.TransferOwnership)

	rbacRoutes := d.api.Group("/rbac")
	rbacRoutes.Use(d.auth, middleware.Tenant(d.db))
	rbacRoutes.GET("/me/permissions", d.a.rbacHandler.MyPermissions)
	rbacRoutes.GET("/permissions", d.require("roles.manage"), d.a.rbacHandler.ListPermissions)
	rbacRoutes.GET("/roles", d.require("roles.manage"), d.a.rbacHandler.ListRoles)
	rbacRoutes.POST("/roles", d.require("roles.manage"), d.a.rbacHandler.CreateRole)
	rbacRoutes.PUT("/roles/:roleID", d.require("roles.manage"), d.a.rbacHandler.UpdateRole)
	rbacRoutes.GET("/roles/:roleID/permissions", d.require("roles.manage"), d.a.rbacHandler.GetRolePermissions)
	rbacRoutes.PUT("/roles/:roleID/permissions", d.require("roles.manage"), d.a.rbacHandler.UpdateRolePermissions)
	rbacRoutes.DELETE("/roles/:roleID", d.require("roles.manage"), d.a.rbacHandler.DeleteRole)
	rbacRoutes.GET("/members/:memberID/roles", d.require("users.manage"), d.a.rbacHandler.GetMemberRoles)
	rbacRoutes.PUT("/members/:memberID/roles", d.require("users.manage"), d.a.rbacHandler.UpdateMemberRoles)
}
