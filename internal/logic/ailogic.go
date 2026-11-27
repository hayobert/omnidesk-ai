// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
)

// AILogic 实现 ai 模块的业务逻辑。
type AILogic struct {
	ctx             context.Context
	repo            *repo.AIRepo
	encryptionKey   []byte
	encryptionError error
}

// NewAILogic 构造每请求一份的 AILogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewAILogic(ctx context.Context) *AILogic {
	in := infra.From(ctx)
	key, err := ParseEncryptionKey(in.Config.AIEncryptionKey)
	return &AILogic{ctx: ctx, repo: repo.NewAIRepo(), encryptionKey: key, encryptionError: err}
}

func aiFail(code, message string, status int, err error) error {
	if err != nil {
		return apperrors.Wrap(code, message, status, err)
	}
	return apperrors.New(code, message, status)
}

func toModelConfigItem(item model.AIModelConfigModel) contract.AIModelConfigItem {
	config := item.Config
	if len(config) == 0 {
		config = json.RawMessage(`{}`)
	}
	return contract.AIModelConfigItem{
		ID: item.ID, Provider: item.Provider, ModelName: item.ModelName,
		Purpose: item.Purpose, BaseURL: item.BaseURL, Config: config,
		IsDefault: item.IsDefault, Status: item.Status,
		APIKeyConfigured: len(item.EncryptedCredentials) > 0,
		CreatedAt:        item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

func (l *AILogic) List() ([]contract.AIModelConfigItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	items, err := l.repo.ListModelConfigs(l.ctx, tx, tenantID)
	if err != nil {
		return nil, aiFail(apperrors.CodeDatabase, "could not list AI model configurations", http.StatusInternalServerError, err)
	}
	out := make([]contract.AIModelConfigItem, 0, len(items))
	for _, item := range items {
		out = append(out, toModelConfigItem(item))
	}
	return out, nil
}

func (l *AILogic) Create(input contract.AIModelConfig) (contract.AIModelConfigItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	req := input
	req.ModelName = strings.TrimSpace(req.ModelName)
	if len(req.APIKey) > 4096 || len(req.BaseURL) > 2048 {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidProviderConfig, "api_key or base_url exceeds the supported length", http.StatusBadRequest, nil)
	}
	if req.ModelName == "" || len(req.ModelName) > 128 {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidModelName, "model_name must be between 1 and 128 characters", http.StatusBadRequest, nil)
	}
	if req.Purpose == "" {
		req.Purpose = "chat"
	}
	if req.Purpose != "chat" && req.Purpose != "embedding" && req.Purpose != "rerank" {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeUnsupportedModelPurpose, "purpose must be chat, embedding or rerank", http.StatusBadRequest, nil)
	}
	provider, baseURL, err := NormalizeProvider(req.Provider, req.BaseURL)
	if err != nil {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidProviderConfig, err.Error(), http.StatusBadRequest, err)
	}
	if provider == "cohere" && req.Purpose != "rerank" {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeProviderPurposeMismatch, "Cohere is currently supported for rerank models only", http.StatusBadRequest, nil)
	}
	if len(req.Config) == 0 {
		req.Config = json.RawMessage(`{}`)
	}
	configJSON := req.Config
	if req.Purpose == "chat" {
		options, err := ParseModelOptions(req.Config)
		if err != nil {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidModelOptions, err.Error(), http.StatusBadRequest, err)
		}
		configJSON, _ = MarshalModelOptions(options)
	} else {
		if len(configJSON) == 0 {
			configJSON = json.RawMessage(`{}`)
		}
		if !json.Valid(configJSON) || !strings.HasPrefix(strings.TrimSpace(string(configJSON)), "{") {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidModelOptions, "model config must be a JSON object", http.StatusBadRequest, nil)
		}
	}
	var encrypted []byte
	if strings.TrimSpace(req.APIKey) != "" {
		if l.encryptionError != nil {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeAiEncryptionNotConfigured, "configure AI_CREDENTIALS_ENCRYPTION_KEY before storing provider credentials", http.StatusServiceUnavailable, l.encryptionError)
		}
		encrypted, err = EncryptSecret(l.encryptionKey, strings.TrimSpace(req.APIKey))
		if err != nil {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeCredentialEncryptionFailed, "could not encrypt provider credentials", http.StatusInternalServerError, err)
		}
	}
	if provider != "ollama" && provider != "openai-compatible" && len(encrypted) == 0 {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeApiKeyRequired, "api_key is required for this provider", http.StatusBadRequest, nil)
	}
	if err := l.repo.AdvisoryLock(l.ctx, tx, tenantID.String()+":ai-model:"+req.Purpose); err != nil {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeDatabase, "could not lock AI model configuration", http.StatusInternalServerError, err)
	}
	defaults, err := l.repo.CountDefaultModels(l.ctx, tx, tenantID, req.Purpose)
	if err != nil {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeDatabase, "could not check default model", http.StatusInternalServerError, err)
	}
	makeDefault := req.IsDefault || defaults == 0
	if makeDefault {
		if err := l.repo.ClearDefaultModels(l.ctx, tx, tenantID, req.Purpose); err != nil {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeDatabase, "could not update default model", http.StatusInternalServerError, err)
		}
	}
	now := time.Now().UTC()
	item := model.AIModelConfigModel{
		ID: uuid.New(), TenantID: tenantID, Provider: provider,
		ModelName: req.ModelName, Purpose: req.Purpose, EncryptedCredentials: encrypted,
		BaseURL: &baseURL, Config: configJSON, IsDefault: makeDefault,
		Status: "active", CreatedAt: now, UpdatedAt: now,
	}
	if err := l.repo.CreateModelConfig(l.ctx, tx, &item); err != nil {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeDatabase, "could not create AI model configuration", http.StatusInternalServerError, err)
	}
	return toModelConfigItem(item), nil
}

func (l *AILogic) Update(modelID uuid.UUID, input contract.AIModelConfigUpdate) (contract.AIModelConfigItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	req := input
	item, err := l.repo.ModelConfig(l.ctx, tx, tenantID, modelID)
	if err != nil {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeDatabase, "could not load model configuration", http.StatusInternalServerError, err)
	}
	if item == nil {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeModelConfigNotFound, "AI model configuration was not found", http.StatusNotFound, nil)
	}
	updates := map[string]any{"updated_at": time.Now().UTC()}
	if req.APIKey != nil && len(*req.APIKey) > 4096 {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidApiKey, "api_key exceeds the supported length", http.StatusBadRequest, nil)
	}
	if req.BaseURL != nil && len(*req.BaseURL) > 2048 {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidBaseUrl, "base_url exceeds the supported length", http.StatusBadRequest, nil)
	}
	if req.ModelName != nil {
		value := strings.TrimSpace(*req.ModelName)
		if value == "" || len(value) > 128 {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidModelName, "model_name must be between 1 and 128 characters", http.StatusBadRequest, nil)
		}
		updates["model_name"] = value
	}
	if req.BaseURL != nil {
		_, normalized, err := NormalizeProvider(item.Provider, *req.BaseURL)
		if err != nil {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidProviderConfig, err.Error(), http.StatusBadRequest, err)
		}
		updates["base_url"] = normalized
	}
	if len(req.Config) > 0 {
		options, err := ParseModelOptions(req.Config)
		if err != nil {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidModelOptions, err.Error(), http.StatusBadRequest, err)
		}
		configJSON, _ := MarshalModelOptions(options)
		updates["config"] = configJSON
	}
	if req.APIKey != nil {
		if strings.TrimSpace(*req.APIKey) == "" {
			if item.Provider != "ollama" && item.Provider != "openai-compatible" {
				return contract.AIModelConfigItem{}, aiFail(apperrors.CodeApiKeyRequired, "this provider requires an API key", http.StatusBadRequest, nil)
			}
			updates["encrypted_credentials"] = nil
		} else {
			if l.encryptionError != nil {
				return contract.AIModelConfigItem{}, aiFail(apperrors.CodeAiEncryptionNotConfigured, "configure AI_CREDENTIALS_ENCRYPTION_KEY before storing provider credentials", http.StatusServiceUnavailable, l.encryptionError)
			}
			encrypted, err := EncryptSecret(l.encryptionKey, strings.TrimSpace(*req.APIKey))
			if err != nil {
				return contract.AIModelConfigItem{}, aiFail(apperrors.CodeCredentialEncryptionFailed, "could not encrypt provider credentials", http.StatusInternalServerError, err)
			}
			updates["encrypted_credentials"] = encrypted
		}
	}
	if req.Status != nil {
		if *req.Status != "active" && *req.Status != "disabled" {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeInvalidModelStatus, "status must be active or disabled", http.StatusBadRequest, nil)
		}
		updates["status"] = *req.Status
		if *req.Status == "disabled" {
			updates["is_default"] = false
		}
	}
	if req.IsDefault != nil && *req.IsDefault {
		if req.Status != nil && *req.Status != "active" {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeModelDisabled, "a disabled model cannot be the default", http.StatusBadRequest, nil)
		}
		if err := l.repo.AdvisoryLock(l.ctx, tx, tenantID.String()+":ai-model:"+item.Purpose); err != nil {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeDatabase, "could not lock AI model configuration", http.StatusInternalServerError, err)
		}
		if item.Status != "active" && (req.Status == nil || *req.Status != "active") {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeModelDisabled, "enable the model before making it default", http.StatusBadRequest, nil)
		}
		if err := l.repo.ClearDefaultModels(l.ctx, tx, tenantID, item.Purpose); err != nil {
			return contract.AIModelConfigItem{}, aiFail(apperrors.CodeDatabase, "could not clear previous default model", http.StatusInternalServerError, err)
		}
		updates["is_default"] = true
	} else if req.IsDefault != nil && !*req.IsDefault {
		updates["is_default"] = false
	}
	if err := l.repo.UpdateModelConfig(l.ctx, tx, item, updates); err != nil {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeDatabase, "could not update model configuration", http.StatusInternalServerError, err)
	}
	reloaded, err := l.repo.ModelConfig(l.ctx, tx, tenantID, modelID)
	if err != nil || reloaded == nil {
		return contract.AIModelConfigItem{}, aiFail(apperrors.CodeDatabase, "could not reload model configuration", http.StatusInternalServerError, err)
	}
	return toModelConfigItem(*reloaded), nil
}

// Delete disables a model configuration instead of physically deleting it,
// preserving AI run audit references and preventing accidental data loss.
func (l *AILogic) Delete(modelID uuid.UUID) (contract.AIStatusResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.ModelConfig(l.ctx, tx, tenantID, modelID)
	if err != nil {
		return contract.AIStatusResult{}, aiFail(apperrors.CodeDatabase, "could not load model configuration", http.StatusInternalServerError, err)
	}
	if item == nil {
		return contract.AIStatusResult{}, aiFail(apperrors.CodeModelConfigNotFound, "AI model configuration was not found", http.StatusNotFound, nil)
	}
	if err := l.repo.UpdateModelConfig(l.ctx, tx, item, map[string]any{
		"status": "disabled", "is_default": false, "updated_at": time.Now().UTC(),
	}); err != nil {
		return contract.AIStatusResult{}, aiFail(apperrors.CodeDatabase, "could not disable model configuration", http.StatusInternalServerError, err)
	}
	return contract.AIStatusResult{ID: modelID, Status: "disabled"}, nil
}

func (l *AILogic) Test(modelID uuid.UUID) (contract.AITestModelResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.ActiveModelConfig(l.ctx, tx, tenantID, modelID)
	if err != nil || item == nil {
		return contract.AITestModelResult{}, aiFail(apperrors.CodeModelConfigNotFound, "active AI model configuration was not found", http.StatusNotFound, err)
	}
	if item.Purpose != "chat" {
		return contract.AITestModelResult{}, aiFail(apperrors.CodeModelTestUnsupported, "the test endpoint currently supports chat models only", http.StatusBadRequest, nil)
	}
	apiKey := ""
	if len(item.EncryptedCredentials) > 0 {
		if l.encryptionError != nil {
			return contract.AITestModelResult{}, aiFail(apperrors.CodeAiEncryptionNotConfigured, "AI credential encryption key is unavailable", http.StatusServiceUnavailable, l.encryptionError)
		}
		apiKey, err = DecryptSecret(l.encryptionKey, item.EncryptedCredentials)
		if err != nil {
			return contract.AITestModelResult{}, aiFail(apperrors.CodeCredentialDecryptionFailed, "could not decrypt provider credentials", http.StatusInternalServerError, err)
		}
	}
	callCtx, cancel := context.WithTimeout(l.ctx, 30*time.Second)
	defer cancel()
	chatModel, _, err := NewAIChatModel(callCtx, *item, apiKey)
	if err != nil {
		return contract.AITestModelResult{}, aiFail(apperrors.CodeModelInitializationFailed, "could not initialize the model; check provider settings", http.StatusBadGateway, err)
	}
	started := time.Now()
	answer, err := chatModel.Generate(callCtx, []*schema.Message{schema.UserMessage("Reply with the single word OK.")})
	if err != nil {
		return contract.AITestModelResult{}, aiFail(apperrors.CodeModelTestFailed, "model request failed; check the provider endpoint and credentials", http.StatusBadGateway, err)
	}
	var usage *schema.TokenUsage
	if answer.ResponseMeta != nil {
		usage = answer.ResponseMeta.Usage
	}
	return contract.AITestModelResult{
		Success: true, Provider: item.Provider, ModelName: item.ModelName,
		Response: answer.Content, LatencyMS: time.Since(started).Milliseconds(), Usage: usage,
	}, nil
}
