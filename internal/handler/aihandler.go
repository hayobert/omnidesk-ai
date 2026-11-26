// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// AIHandler 是 ai 模块的 HTTP 层，负责请求解析与响应封装。
type AIHandler struct{}

// NewAIHandler 构造 ai 模块的 AIHandler。
func NewAIHandler() *AIHandler { return &AIHandler{} }

func (h *AIHandler) List(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	items, err := l.List()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newModelConfigItemResponses(items))
}

func (h *AIHandler) Create(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	limitAIRequest(c)
	var req contract.ModelConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "provider and model_name are required", http.StatusBadRequest))
		return
	}
	item, err := l.Create(contract.AIModelConfig{
		Provider: req.Provider, ModelName: req.ModelName, Purpose: req.Purpose,
		APIKey: req.APIKey, BaseURL: req.BaseURL, Config: req.Config, IsDefault: req.IsDefault,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newModelConfigItemResponse(item))
}

func (h *AIHandler) Update(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "modelID", apperrors.CodeInvalidModelId, "modelID must be a valid UUID")
	if !ok {
		return
	}
	limitAIRequest(c)
	var req contract.UpdateModelConfigRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "invalid model configuration update", http.StatusBadRequest))
		return
	}
	item, err := l.Update(id, contract.AIModelConfigUpdate{
		ModelName: req.ModelName, APIKey: req.APIKey, BaseURL: req.BaseURL,
		Config: req.Config, Status: req.Status, IsDefault: req.IsDefault,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newModelConfigItemResponse(item))
}

// Delete 停用模型配置而不是物理删除，
// preserving AI run audit references and preventing accidental data loss.
func (h *AIHandler) Delete(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "modelID", apperrors.CodeInvalidModelId, "modelID must be a valid UUID")
	if !ok {
		return
	}
	result, err := l.Delete(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.AiStatusResponse{ID: result.ID, Status: result.Status})
}

func (h *AIHandler) Test(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "modelID", apperrors.CodeInvalidModelId, "modelID must be a valid UUID")
	if !ok {
		return
	}
	result, err := l.Test(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newTestModelResponse(result))
}

func (h *AIHandler) ListPrompts(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	items, err := l.ListPrompts(strings.TrimSpace(c.Query("name")))
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, items)
}

func (h *AIHandler) CreatePrompt(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	limitAIRequest(c)
	var req contract.PromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "name and content are required", http.StatusBadRequest))
		return
	}
	item, err := l.CreatePrompt(contract.AIPromptInput{
		Name: req.Name, Content: req.Content, Variables: req.Variables,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, item)
}

// UpdatePrompt edits a draft in place. Editing an active/archived version creates
// a new draft version, keeping the historical prompt immutable for auditability.
func (h *AIHandler) UpdatePrompt(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "promptID", apperrors.CodeInvalidPromptId, "promptID must be a valid UUID")
	if !ok {
		return
	}
	var req contract.PromptRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "name and content are required", http.StatusBadRequest))
		return
	}
	result, err := l.UpdatePrompt(id, contract.AIPromptInput{
		Name: req.Name, Content: req.Content, Variables: req.Variables,
	})
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	if result.Created {
		commonhttp.Created(c, result.Version)
		return
	}
	commonhttp.OK(c, http.StatusOK, result.Version)
}

func (h *AIHandler) DeletePrompt(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "promptID", apperrors.CodeInvalidPromptId, "promptID must be a valid UUID")
	if !ok {
		return
	}
	result, err := l.DeletePrompt(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.AiDeletedResponse{ID: result.ID, Deleted: result.Deleted})
}

func (h *AIHandler) ActivatePrompt(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "promptID", apperrors.CodeInvalidPromptId, "promptID must be a valid UUID")
	if !ok {
		return
	}
	item, err := l.ActivatePrompt(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, item)
}

func (h *AIHandler) ListConversationRuns(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	conversationID, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidConversationId, "conversationID must be a valid UUID")
	if !ok {
		return
	}
	items, err := l.ListConversationRuns(conversationID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, items)
}

func (h *AIHandler) SetHandlingMode(c *gin.Context) {
	l := logic.NewAILogic(c.Request.Context())

	actorID, err := uuid.Parse(c.GetString(tenant.ContextUserIDKey))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidIdentity, "user identity is invalid", http.StatusUnauthorized))
		return
	}
	id, ok := commonhttp.PathUUID(c, "conversationID", apperrors.CodeInvalidConversationId, "conversationID must be a valid UUID")
	if !ok {
		return
	}
	var req contract.HandlingModeRequest
	if err := c.ShouldBindJSON(&req); err != nil || (req.Mode != "ai" && req.Mode != "human") {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidHandlingMode, "mode must be ai or human", http.StatusBadRequest))
		return
	}
	item, err := l.SetHandlingMode(actorID, id, req.Mode)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, item)
}

func limitAIRequest(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 64*1024)
}

func newModelConfigItemResponse(item contract.AIModelConfigItem) contract.ModelConfigItemResponse {
	return contract.ModelConfigItemResponse{
		ID: item.ID, Provider: item.Provider, ModelName: item.ModelName,
		Purpose: item.Purpose, BaseURL: item.BaseURL, Config: item.Config,
		IsDefault: item.IsDefault, Status: item.Status,
		APIKeyConfigured: item.APIKeyConfigured,
		CreatedAt:        item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

func newModelConfigItemResponses(items []contract.AIModelConfigItem) []contract.ModelConfigItemResponse {
	out := make([]contract.ModelConfigItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, newModelConfigItemResponse(item))
	}
	return out
}

func newTestModelResponse(result contract.AITestModelResult) contract.TestModelResponse {
	var usage *any
	if result.Usage != nil {
		u := any(result.Usage)
		usage = &u
	}
	return contract.TestModelResponse{
		Success: result.Success, Provider: result.Provider, ModelName: result.ModelName,
		Response: result.Response, LatencyMS: result.LatencyMS, Usage: usage,
	}
}
