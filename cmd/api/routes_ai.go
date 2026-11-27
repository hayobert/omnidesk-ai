package main

import (
	"github.com/hayobert/omnidesk-ai/internal/common/middleware"
)

func (d routeDeps) registerAI() {
	aiModelRoutes := d.api.Group("/ai/models")
	aiModelRoutes.Use(d.auth, middleware.Tenant(d.db))
	aiModelRoutes.GET("", d.require("ai.config.manage"), d.a.aiHandler.List)
	aiModelRoutes.POST("", d.require("ai.config.manage"), d.a.aiHandler.Create)
	aiModelRoutes.PATCH("/:modelID", d.require("ai.config.manage"), d.a.aiHandler.Update)
	aiModelRoutes.DELETE("/:modelID", d.require("ai.config.manage"), d.a.aiHandler.Delete)
	aiModelRoutes.POST("/:modelID/test", d.require("ai.config.manage"), d.a.aiHandler.Test)

	knowledgeRoutes := d.api.Group("/knowledge-bases")
	knowledgeRoutes.Use(d.auth, middleware.Tenant(d.db))
	knowledgeRoutes.GET("", d.require("knowledge.read"), d.a.knowledgeHandler.List)
	knowledgeRoutes.POST("", d.require("knowledge.manage"), d.a.knowledgeHandler.Create)
	knowledgeRoutes.PATCH("/:kbID", d.require("knowledge.manage"), d.a.knowledgeHandler.Update)
	knowledgeRoutes.PATCH("/:kbID/status", d.require("knowledge.manage"), d.a.knowledgeHandler.SetStatus)
	knowledgeRoutes.DELETE("/:kbID", d.require("knowledge.manage"), d.a.knowledgeHandler.Delete)
	knowledgeRoutes.GET("/:kbID/index-stats", d.require("knowledge.read"), d.a.knowledgeHandler.IndexStats)
	knowledgeRoutes.GET("/:kbID/index-jobs", d.require("knowledge.read"), d.a.knowledgeHandler.IndexJobs)
	knowledgeRoutes.POST("/:kbID/retry-failed", d.require("knowledge.manage"), d.a.knowledgeHandler.RetryFailed)
	knowledgeRoutes.POST("/:kbID/documents/text", d.require("knowledge.manage"), d.a.knowledgeHandler.IngestText)
	knowledgeRoutes.POST("/:kbID/documents", d.require("knowledge.manage"), d.a.knowledgeHandler.UploadDocument)
	knowledgeRoutes.GET("/:kbID/documents", d.require("knowledge.read"), d.a.knowledgeHandler.ListDocuments)
	knowledgeRoutes.GET("/:kbID/documents/:documentID/download", d.require("knowledge.read"), d.a.knowledgeHandler.DownloadDocument)
	knowledgeRoutes.POST("/:kbID/documents/:documentID/versions", d.require("knowledge.manage"), d.a.knowledgeHandler.UploadDocumentVersion)
	knowledgeRoutes.GET("/:kbID/documents/:documentID/versions", d.require("knowledge.read"), d.a.knowledgeHandler.ListDocumentVersions)
	knowledgeRoutes.GET("/:kbID/documents/:documentID/versions/:versionID/download", d.require("knowledge.read"), d.a.knowledgeHandler.DownloadDocumentVersion)
	knowledgeRoutes.POST("/:kbID/documents/:documentID/versions/:versionID/restore", d.require("knowledge.manage"), d.a.knowledgeHandler.RestoreDocumentVersion)
	knowledgeRoutes.POST("/:kbID/documents/:documentID/reindex", d.require("knowledge.manage"), d.a.knowledgeHandler.ReindexDocument)
	knowledgeRoutes.DELETE("/:kbID/documents/:documentID", d.require("knowledge.manage"), d.a.knowledgeHandler.DeleteDocument)
	knowledgeRoutes.POST("/:kbID/search", d.require("knowledge.search"), d.a.knowledgeHandler.Search)

	aiPromptRoutes := d.api.Group("/ai/prompts")
	aiPromptRoutes.Use(d.auth, middleware.Tenant(d.db))
	aiPromptRoutes.GET("", d.require("ai.config.manage"), d.a.aiHandler.ListPrompts)
	aiPromptRoutes.POST("", d.require("ai.config.manage"), d.a.aiHandler.CreatePrompt)
	aiPromptRoutes.PATCH("/:promptID", d.require("ai.config.manage"), d.a.aiHandler.UpdatePrompt)
	aiPromptRoutes.DELETE("/:promptID", d.require("ai.config.manage"), d.a.aiHandler.DeletePrompt)
	aiPromptRoutes.POST("/:promptID/activate", d.require("ai.config.manage"), d.a.aiHandler.ActivatePrompt)

	qualityRoutes := d.api.Group("/quality")
	qualityRoutes.Use(d.auth, middleware.Tenant(d.db))
	qualityRoutes.GET("/dashboard", d.require("quality.read"), d.a.qualityHandler.Dashboard)
	qualityRoutes.GET("/reviews", d.require("quality.read"), d.a.qualityHandler.ListReviews)
	qualityRoutes.GET("/reviews/:reviewID", d.require("quality.read"), d.a.qualityHandler.ReviewDetail)
	qualityRoutes.PATCH("/flags/:flagID", d.require("quality.manage"), d.a.qualityHandler.UpdateFlag)
	qualityRoutes.GET("/scorecards", d.require("quality.read"), d.a.qualityHandler.ListScorecards)
	qualityRoutes.POST("/scorecards", d.require("quality.manage"), d.a.qualityHandler.CreateScorecard)
}
