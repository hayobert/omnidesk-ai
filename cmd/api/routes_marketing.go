package main

import (
	"github.com/hayobert/omnidesk-ai/internal/common/middleware"
)

func (d routeDeps) registerMarketing() {
	// 营销活动与客户触达。
	marketingRoutes := d.api.Group("/marketing")
	marketingRoutes.Use(d.auth, middleware.Tenant(d.db))
	marketingRoutes.GET("/campaigns", d.require("marketing.read"), d.a.marketingHandler.List)
	marketingRoutes.POST("/campaigns", d.require("marketing.manage"), d.a.marketingHandler.Create)
	marketingRoutes.GET("/campaigns/:campaignID/audience", d.require("marketing.read"), d.a.marketingHandler.Audience)
	marketingRoutes.POST("/campaigns/:campaignID/prepare", d.require("marketing.manage"), d.a.marketingHandler.Prepare)
	marketingRoutes.POST("/campaigns/:campaignID/send", d.require("marketing.send"), d.a.marketingHandler.Send)
	marketingRoutes.POST("/campaigns/:campaignID/schedule", d.require("marketing.send"), d.a.marketingHandler.Schedule)
	marketingRoutes.POST("/campaigns/:campaignID/pause", d.require("marketing.manage"), d.a.marketingHandler.Pause)
	marketingRoutes.POST("/campaigns/:campaignID/resume", d.require("marketing.manage"), d.a.marketingHandler.Resume)
	marketingRoutes.GET("/campaigns/:campaignID/stats", d.require("marketing.read"), d.a.marketingHandler.Stats)
	marketingRoutes.GET("/campaigns/:campaignID/recipients", d.require("marketing.read"), d.a.marketingHandler.Recipients)

	marketingRoutes.GET("/templates", d.require("marketing.read"), d.a.marketingHandler.ListTemplates)
	marketingRoutes.POST("/templates", d.require("marketing.templates.manage"), d.a.marketingHandler.CreateTemplate)
	marketingRoutes.PUT("/templates/:templateID", d.require("marketing.templates.manage"), d.a.marketingHandler.UpdateTemplate)
	marketingRoutes.DELETE("/templates/:templateID", d.require("marketing.templates.manage"), d.a.marketingHandler.DeleteTemplate)
	marketingRoutes.GET("/consents", d.require("marketing.read"), d.a.marketingHandler.ListConsents)
	marketingRoutes.POST("/consent", d.require("marketing.consent.manage"), d.a.marketingHandler.SetConsent)
	marketingRoutes.GET("/providers", d.require("marketing.read"), d.a.marketingHandler.ListProviders)
	marketingRoutes.POST("/providers", d.require("marketing.providers.manage"), d.a.marketingHandler.SaveProvider)
	marketingRoutes.GET("/providers/default", d.require("marketing.read"), d.a.marketingHandler.DefaultProvider)
	marketingRoutes.DELETE("/providers/default", d.require("marketing.providers.manage"), d.a.marketingHandler.ClearProviderDefault)
	marketingRoutes.GET("/providers/:providerID", d.require("marketing.read"), d.a.marketingHandler.ProviderDetail)
	marketingRoutes.DELETE("/providers/:providerID", d.require("marketing.providers.manage"), d.a.marketingHandler.DeleteProvider)
	marketingRoutes.PATCH("/providers/:providerID", d.require("marketing.providers.manage"), d.a.marketingHandler.UpdateProvider)
	marketingRoutes.PATCH("/providers/:providerID/default", d.require("marketing.providers.manage"), d.a.marketingHandler.SetProviderDefault)
	d.api.GET("/marketing/open/:token", d.a.marketingHandler.Open)
	d.api.GET("/marketing/click/:token", d.a.marketingHandler.Click)
	d.api.GET("/marketing/unsubscribe/:token", d.a.marketingHandler.Unsubscribe)
}
