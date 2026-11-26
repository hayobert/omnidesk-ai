// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"text/template"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	commonai "github.com/hayobert/omnidesk-ai/internal/common/ai"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	dbmodel "github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gorm.io/gorm"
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

// DeleteModel disables a model configuration instead of physically deleting it,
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

func (l *AILogic) ListPrompts(name string) ([]model.PromptVersionModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	items, err := l.repo.ListPromptVersions(l.ctx, tx, tenantID, name)
	if err != nil {
		return nil, aiFail(apperrors.CodeDatabase, "could not list prompt versions", http.StatusInternalServerError, err)
	}
	if items == nil {
		items = []model.PromptVersionModel{}
	}
	return items, nil
}

func validatePromptTemplate(content string) error {
	if _, err := template.New("prompt-validation").Option("missingkey=error").Parse(content); err != nil {
		return err
	}
	if _, err := RenderPrompt(content, map[string]string{
		"TenantName": "Tenant", "CustomerName": "Customer",
		"ConversationSubject": "Support", "ChannelType": "web",
		"CurrentTime": time.Now().UTC().Format(time.RFC3339),
	}); err != nil {
		return err
	}
	return nil
}

func (l *AILogic) CreatePrompt(input contract.AIPromptInput) (model.PromptVersionModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	req := input
	req.Name = strings.TrimSpace(req.Name)
	req.Content = strings.TrimSpace(req.Content)
	if req.Name == "" || len(req.Name) > 128 || req.Content == "" || len(req.Content) > 40000 {
		return model.PromptVersionModel{}, aiFail(apperrors.CodeInvalidPrompt, "name must be 1-128 characters and content 1-40000 characters", http.StatusBadRequest, nil)
	}
	if err := validatePromptTemplate(req.Content); err != nil {
		return model.PromptVersionModel{}, aiFail(apperrors.CodeInvalidPromptTemplate, SafeError(err.Error(), 500), http.StatusBadRequest, err)
	}
	if len(req.Variables) == 0 {
		req.Variables = json.RawMessage(`[]`)
	}
	var promptVariables []string
	if err := json.Unmarshal(req.Variables, &promptVariables); err != nil {
		return model.PromptVersionModel{}, aiFail(apperrors.CodeInvalidPromptVariables, "variables must be a JSON array of strings", http.StatusBadRequest, err)
	}
	if err := l.repo.AdvisoryLock(l.ctx, tx, tenantID.String()+":prompt:"+req.Name); err != nil {
		return model.PromptVersionModel{}, aiFail(apperrors.CodeDatabase, "could not lock prompt version", http.StatusInternalServerError, err)
	}
	maxVersion, err := l.repo.MaxPromptVersion(l.ctx, tx, tenantID, req.Name)
	if err != nil {
		return model.PromptVersionModel{}, aiFail(apperrors.CodeDatabase, "could not allocate prompt version", http.StatusInternalServerError, err)
	}
	item := model.PromptVersionModel{
		ID: uuid.New(), TenantID: tenantID, Name: req.Name, Version: maxVersion + 1,
		Content: req.Content, Variables: req.Variables, Status: "draft", CreatedAt: time.Now().UTC(),
	}
	if err := l.repo.CreatePromptVersion(l.ctx, tx, &item); err != nil {
		return model.PromptVersionModel{}, aiFail(apperrors.CodeDatabase, "could not create prompt version", http.StatusInternalServerError, err)
	}
	return item, nil
}

// UpdatePrompt edits a draft in place. Editing an active/archived version creates
// a new draft version, keeping the historical prompt immutable for auditability.
func (l *AILogic) UpdatePrompt(promptID uuid.UUID, input contract.AIPromptInput) (contract.AIPromptSaveResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	req := input
	req.Name, req.Content = strings.TrimSpace(req.Name), strings.TrimSpace(req.Content)
	if req.Name == "" || len(req.Name) > 128 || req.Content == "" || len(req.Content) > 40000 {
		return contract.AIPromptSaveResult{}, aiFail(apperrors.CodeInvalidPrompt, "name must be 1-128 characters and content 1-40000 characters", http.StatusBadRequest, nil)
	}
	if _, err := template.New("prompt-validation").Option("missingkey=error").Parse(req.Content); err != nil {
		return contract.AIPromptSaveResult{}, aiFail(apperrors.CodeInvalidPromptTemplate, SafeError(err.Error(), 500), http.StatusBadRequest, err)
	}
	if len(req.Variables) == 0 {
		req.Variables = json.RawMessage(`[]`)
	}
	var vars []string
	if err := json.Unmarshal(req.Variables, &vars); err != nil {
		return contract.AIPromptSaveResult{}, aiFail(apperrors.CodeInvalidPromptVariables, "variables must be a JSON array of strings", http.StatusBadRequest, err)
	}
	item, err := l.repo.PromptVersionForUpdate(l.ctx, tx, tenantID, promptID)
	if err != nil {
		return contract.AIPromptSaveResult{}, aiFail(apperrors.CodeDatabase, "could not load prompt", http.StatusInternalServerError, err)
	}
	if item == nil {
		return contract.AIPromptSaveResult{}, aiFail(apperrors.CodePromptNotFound, "prompt version was not found", http.StatusNotFound, nil)
	}
	if item.Status == "draft" {
		if err := l.repo.UpdatePromptVersion(l.ctx, tx, item, map[string]any{
			"name": req.Name, "content": req.Content, "variables": req.Variables,
		}); err != nil {
			return contract.AIPromptSaveResult{}, aiFail(apperrors.CodeDatabase, "could not update prompt", http.StatusInternalServerError, err)
		}
		item.Name, item.Content, item.Variables = req.Name, req.Content, req.Variables
		return contract.AIPromptSaveResult{Version: *item}, nil
	}
	if err := l.repo.AdvisoryLock(l.ctx, tx, tenantID.String()+":prompt:"+req.Name); err != nil {
		return contract.AIPromptSaveResult{}, aiFail(apperrors.CodeDatabase, "could not lock prompt version", http.StatusInternalServerError, err)
	}
	maxVersion, err := l.repo.MaxPromptVersionCompact(l.ctx, tx, tenantID, req.Name)
	if err != nil {
		return contract.AIPromptSaveResult{}, aiFail(apperrors.CodeDatabase, "could not allocate prompt version", http.StatusInternalServerError, err)
	}
	next := model.PromptVersionModel{ID: uuid.New(), TenantID: tenantID, Name: req.Name, Version: maxVersion + 1, Content: req.Content, Variables: req.Variables, Status: "draft", CreatedAt: time.Now().UTC()}
	if err := l.repo.CreatePromptVersion(l.ctx, tx, &next); err != nil {
		return contract.AIPromptSaveResult{}, aiFail(apperrors.CodeDatabase, "could not create revised prompt version", http.StatusInternalServerError, err)
	}
	return contract.AIPromptSaveResult{Version: next, Created: true}, nil
}

func (l *AILogic) DeletePrompt(promptID uuid.UUID) (contract.AIDeleteResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.PromptVersion(l.ctx, tx, tenantID, promptID)
	if err != nil {
		return contract.AIDeleteResult{}, aiFail(apperrors.CodeDatabase, "could not load prompt", http.StatusInternalServerError, err)
	}
	if item == nil {
		return contract.AIDeleteResult{}, aiFail(apperrors.CodePromptNotFound, "prompt version was not found", http.StatusNotFound, nil)
	}
	if item.Status == "active" {
		return contract.AIDeleteResult{}, aiFail(apperrors.CodeActivePromptCannotDelete, "active prompt cannot be deleted; activate another version first", http.StatusConflict, nil)
	}
	used, err := l.repo.CountPromptRuns(l.ctx, tx, tenantID, promptID)
	if err != nil {
		return contract.AIDeleteResult{}, aiFail(apperrors.CodeDatabase, "could not check prompt references", http.StatusInternalServerError, err)
	}
	if used > 0 {
		return contract.AIDeleteResult{}, aiFail(apperrors.CodePromptInUse, "prompt is referenced by AI runs and cannot be deleted", http.StatusConflict, nil)
	}
	if err := l.repo.DeletePromptVersion(l.ctx, tx, item); err != nil {
		return contract.AIDeleteResult{}, aiFail(apperrors.CodeDatabase, "could not delete prompt", http.StatusInternalServerError, err)
	}
	return contract.AIDeleteResult{ID: promptID, Deleted: true}, nil
}

func (l *AILogic) ActivatePrompt(promptID uuid.UUID) (model.PromptVersionModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.PromptVersionForUpdate(l.ctx, tx, tenantID, promptID)
	if err != nil {
		return model.PromptVersionModel{}, aiFail(apperrors.CodeDatabase, "could not load prompt version", http.StatusInternalServerError, err)
	}
	if item == nil {
		return model.PromptVersionModel{}, aiFail(apperrors.CodePromptNotFound, "prompt version was not found", http.StatusNotFound, nil)
	}
	if item.Status == "active" {
		return *item, nil
	}
	if err := l.repo.AdvisoryLock(l.ctx, tx, tenantID.String()+":prompt:"+item.Name); err != nil {
		return model.PromptVersionModel{}, aiFail(apperrors.CodeDatabase, "could not lock prompt activation", http.StatusInternalServerError, err)
	}
	if err := l.repo.ArchiveActivePromptVersions(l.ctx, tx, tenantID, item.Name); err != nil {
		return model.PromptVersionModel{}, aiFail(apperrors.CodeDatabase, "could not archive previous prompt version", http.StatusInternalServerError, err)
	}
	if err := l.repo.UpdatePromptVersion(l.ctx, tx, item, map[string]any{"status": "active"}); err != nil {
		return model.PromptVersionModel{}, aiFail(apperrors.CodeDatabase, "could not activate prompt version", http.StatusInternalServerError, err)
	}
	item.Status = "active"
	return *item, nil
}

func (l *AILogic) ListConversationRuns(conversationID uuid.UUID) ([]model.AIRunModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	exists, err := l.repo.CountConversation(l.ctx, tx, tenantID, conversationID)
	if err != nil {
		return nil, aiFail(apperrors.CodeDatabase, "could not verify conversation", http.StatusInternalServerError, err)
	}
	if exists == 0 {
		return nil, aiFail(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound, nil)
	}
	items, err := l.repo.ListConversationRuns(l.ctx, tx, tenantID, conversationID)
	if err != nil {
		return nil, aiFail(apperrors.CodeDatabase, "could not list AI runs", http.StatusInternalServerError, err)
	}
	if items == nil {
		items = []model.AIRunModel{}
	}
	return items, nil
}

func (l *AILogic) SetHandlingMode(actorID, conversationID uuid.UUID, mode string) (model.ConversationModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.ConversationForUpdate(l.ctx, tx, tenantID, conversationID)
	if err != nil {
		return model.ConversationModel{}, aiFail(apperrors.CodeDatabase, "could not load conversation", http.StatusInternalServerError, err)
	}
	if item == nil {
		return model.ConversationModel{}, aiFail(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound, nil)
	}
	if item.Status == "closed" && mode == "ai" {
		return model.ConversationModel{}, aiFail(apperrors.CodeConversationClosed, "reopen the conversation before enabling AI", http.StatusConflict, nil)
	}
	old := item.HandlingMode
	if old == mode {
		return *item, nil
	}
	now := time.Now().UTC()
	if err := l.repo.UpdateConversation(l.ctx, tx, item, map[string]any{
		"handling_mode": mode, "updated_at": now, "version": gorm.Expr("version + 1"),
	}); err != nil {
		return model.ConversationModel{}, aiFail(apperrors.CodeDatabase, "could not update handling mode", http.StatusInternalServerError, err)
	}
	payload, _ := json.Marshal(map[string]any{"from": old, "to": mode})
	if err := l.repo.CreateConversationEvent(l.ctx, tx, &model.ConversationEventModel{
		ID: uuid.New(), TenantID: tenantID, ConversationID: conversationID, ActorType: "agent",
		ActorID: &actorID, EventType: "conversation.handling_mode_changed",
		Payload: payload, CreatedAt: now,
	}); err != nil {
		return model.ConversationModel{}, aiFail(apperrors.CodeEventWriteFailed, "could not record handling mode change", http.StatusInternalServerError, err)
	}
	outboxPayload, _ := json.Marshal(map[string]any{
		"conversation_id": conversationID, "from": old, "to": mode, "actor_id": actorID,
	})
	if err := l.repo.CreateOutboxEvent(l.ctx, tx, &model.OutboxEventModel{
		ID: uuid.New(), TenantID: tenantID, AggregateType: "conversation",
		AggregateID: conversationID, EventType: "conversation.handling_mode_changed",
		Payload: outboxPayload, Status: "pending", AvailableAt: now, CreatedAt: now,
	}); err != nil {
		return model.ConversationModel{}, aiFail(apperrors.CodeOutboxWriteFailed, "could not queue handling mode event", http.StatusInternalServerError, err)
	}
	item.HandlingMode = mode
	item.UpdatedAt = now
	item.Version++
	return *item, nil
}

// ErrRecordNotFound 供调用方在无记录时使用；仓库层已将 not found 统一转成 (nil, nil)。
var ErrRecordNotFound = errors.New("record not found")

// ---- merged from attachment.go ----

const (
	maxAIFileBytes  = 20 << 20
	maxAITextRunes  = 24000
	maxAIImageBytes = 6 << 20
)

// AddMessageAttachments enriches customer messages with private attachments.
// It only reads rows belonging to the current tenant and message IDs already
// selected from the current conversation history.
func AddMessageAttachments(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, messages []*schema.Message, messageIDs []uuid.UUID, repo *repo.AIRepo) error {
	if len(messageIDs) == 0 {
		return nil
	}
	rows, err := repo.MessageAttachments(ctx, tx, tenantID, messageIDs)
	if err != nil {
		return fmt.Errorf("load message attachments: %w", err)
	}
	if len(rows) == 0 {
		return nil
	}
	endpoint := strings.TrimSpace(os.Getenv("S3_ENDPOINT"))
	access, secret, bucket := strings.TrimSpace(os.Getenv("S3_ACCESS_KEY")), os.Getenv("S3_SECRET_KEY"), strings.TrimSpace(os.Getenv("S3_BUCKET"))
	if endpoint == "" || access == "" || secret == "" || bucket == "" {
		return errors.New("attachments exist but S3 storage is not configured")
	}
	client, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(access, secret, ""), Secure: strings.EqualFold(os.Getenv("S3_USE_SSL"), "true"), Region: aiEnvOr("S3_REGION", "us-east-1")})
	if err != nil {
		return fmt.Errorf("initialize attachment reader: %w", err)
	}
	byID := make(map[uuid.UUID]*schema.Message, len(messages))
	for i, id := range messageIDs {
		if i < len(messages) && messages[i] != nil {
			byID[id] = messages[i]
		}
	}
	for _, row := range rows {
		msg := byID[row.MessageID]
		if msg == nil || msg.Role != schema.User {
			continue
		}
		if row.FileSize <= 0 || row.FileSize > maxAIFileBytes {
			msg.Content += fmt.Sprintf("\n[附件 %s 超出 AI 读取大小限制，未读取]", row.Filename)
			continue
		}
		obj, err := client.GetObject(ctx, bucket, row.StorageKey, minio.GetObjectOptions{})
		if err != nil {
			return fmt.Errorf("open attachment %s: %w", row.ID, err)
		}
		data, readErr := io.ReadAll(io.LimitReader(obj, maxAIFileBytes+1))
		closeErr := obj.Close()
		if readErr != nil {
			return fmt.Errorf("read attachment %s: %w", row.ID, readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close attachment %s: %w", row.ID, closeErr)
		}
		if int64(len(data)) > maxAIFileBytes {
			return fmt.Errorf("attachment %s exceeds size limit", row.ID)
		}
		ext := strings.ToLower(filepath.Ext(row.Filename))
		switch {
		case strings.HasPrefix(strings.ToLower(row.MimeType), "image/"):
			if len(data) > maxAIImageBytes {
				msg.Content += fmt.Sprintf("\n[图片 %s 超过视觉输入限制，未发送给模型]", row.Filename)
				continue
			}
			mime := safeImageMIME(row.MimeType)
			if mime == "" {
				msg.Content += fmt.Sprintf("\n[图片 %s 格式暂不支持 AI 识别]", row.Filename)
				continue
			}
			dataURI := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
			if len(msg.MultiContent) == 0 && strings.TrimSpace(msg.Content) == "" {
				msg.Content = "请理解客户附带的图片，并结合上下文回答。"
			}
			msg.MultiContent = append(msg.MultiContent, schema.ChatMessagePart{Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: dataURI, MIMEType: mime, Detail: schema.ImageURLDetailHigh}})
		case ext == ".pdf" || ext == ".docx" || ext == ".xlsx" || ext == ".txt" || ext == ".md" || ext == ".csv":
			text, err := extractAttachmentText(ctx, row.Filename, data)
			if err != nil {
				msg.Content += fmt.Sprintf("\n[附件 %s 暂时无法提取文本：%s]", row.Filename, SafeError(err.Error(), 180))
				continue
			}
			text = truncateRunes(strings.TrimSpace(text), maxAITextRunes)
			if text != "" {
				msg.Content += fmt.Sprintf("\n\n[客户附件：%s]\n%s\n[附件内容结束]", row.Filename, text)
			} else {
				msg.Content += fmt.Sprintf("\n[附件 %s 没有可提取的文本层；扫描件需要 OCR]", row.Filename)
			}
		default:
			msg.Content += fmt.Sprintf("\n[客户发送了附件 %s（%s），当前不支持内容解析]", row.Filename, row.MimeType)
		}
	}
	for _, msg := range messages {
		if msg == nil || len(msg.MultiContent) == 0 {
			continue
		}
		updated := false
		for i := range msg.MultiContent {
			if msg.MultiContent[i].Type == schema.ChatMessagePartTypeText {
				msg.MultiContent[i].Text = msg.Content
				updated = true
				break
			}
		}
		if !updated {
			msg.MultiContent = append([]schema.ChatMessagePart{{Type: schema.ChatMessagePartTypeText, Text: msg.Content}}, msg.MultiContent...)
		}
	}
	return nil
}

func extractAttachmentText(ctx context.Context, filename string, data []byte) (string, error) {
	return commonai.Extract(ctx, filename, data)
}

func safeImageMIME(raw string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(raw, ";")[0])) {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return strings.ToLower(strings.TrimSpace(strings.Split(raw, ";")[0]))
	}
	return ""
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "\n[内容已截断]"
}

func aiEnvOr(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}

// ---- merged from crypto.go ----

// modelCredentialAAD 保持历史值，确保已加密的模型凭据仍可解密。
var modelCredentialAAD = []byte(security.AADModelCredential)

// ParseEncryptionKey 解析并校验 AES-256 密钥字符串。
func ParseEncryptionKey(raw string) ([]byte, error) {
	return security.ParseAES256Key(raw)
}

// EncryptSecret 使用模型凭据 AAD 加密敏感配置。
func EncryptSecret(key []byte, plaintext string) ([]byte, error) {
	return security.EncryptGCM(key, plaintext, modelCredentialAAD)
}

// DecryptSecret 使用模型凭据 AAD 解密敏感配置。
func DecryptSecret(key, ciphertext []byte) (string, error) {
	return security.DecryptGCM(key, ciphertext, modelCredentialAAD)
}

// DecryptCredential 负责凭据解密，供 provider 适配器使用。
func DecryptCredential(rawKey string, ciphertext []byte) (string, error) {
	key, err := ParseEncryptionKey(rawKey)
	if err != nil {
		return "", err
	}
	return DecryptSecret(key, ciphertext)
}

// ---- merged from commonai.go ----

// Package ai 的 provider 辅助函数集中委托给 internal/common/ai 下的公共实现，
// 保留本包入口是为了兼容已有调用方（worker 等）。

// ParseModelOptions 解析模型配置 JSON，委托给 common/ai。
func ParseModelOptions(raw json.RawMessage) (commonai.ModelOptions, error) {
	return commonai.ParseModelOptions(raw)
}

// MarshalModelOptions 序列化模型配置，委托给 common/ai。
func MarshalModelOptions(options commonai.ModelOptions) ([]byte, error) {
	return commonai.MarshalModelOptions(options)
}

// NormalizeProvider 归一化 provider 名称与 BaseURL，委托给 common/ai。
func NormalizeProvider(provider, baseURL string) (string, string, error) {
	return commonai.NormalizeProvider(provider, baseURL)
}

// NewAIChatModel 根据租户模型配置构建可调用工具的聊天模型。
func NewAIChatModel(ctx context.Context, cfg dbmodel.AIModelConfigModel, apiKey string) (einomodel.ToolCallingChatModel, commonai.ModelOptions, error) {
	return commonai.NewChatModel(ctx, commonai.ModelConfig{Provider: cfg.Provider, ModelName: cfg.ModelName, BaseURL: cfg.BaseURL, Options: cfg.Config}, apiKey)
}

// RenderPrompt 用变量表渲染提示词模板。
func RenderPrompt(content string, values map[string]string) (string, error) {
	return commonai.Render(content, values)
}

// SafeError 截断错误文案，避免把内部细节回显给调用方。
func SafeError(value string, max int) string {
	return commonai.ClipError(value, max)
}

// ---- merged from quality.go ----

// EvaluateQualityTranscript asks the tenant's active default chat model to assess
// a support transcript. The caller is responsible for tenant-scoped DB context.
func EvaluateQualityTranscript(ctx context.Context, tx *gorm.DB, repo *repo.AIRepo, tenantID uuid.UUID, transcript string) (string, error) {
	if strings.TrimSpace(transcript) == "" {
		return "", errors.New("conversation transcript is empty")
	}
	cfg, err := repo.DefaultChatModelConfig(ctx, tx, tenantID)
	if err != nil {
		return "", errors.New("tenant has no active default chat model configured")
	}
	if cfg == nil {
		return "", errors.New("tenant has no active default chat model configured")
	}
	rawKey := os.Getenv("AI_CREDENTIALS_ENCRYPTION_KEY")
	key, err := ParseEncryptionKey(rawKey)
	if err != nil {
		return "", errors.New("AI credential encryption key is unavailable")
	}
	apiKey := ""
	if len(cfg.EncryptedCredentials) > 0 {
		apiKey, err = DecryptSecret(key, cfg.EncryptedCredentials)
		if err != nil {
			return "", err
		}
	}
	chatModel, opts, err := NewAIChatModel(ctx, *cfg, apiKey)
	if err != nil {
		return "", err
	}
	prompt := `你是客服质量评估员。只根据对话证据评估客服人员，不评价客户。输出严格 JSON，不要 Markdown，结构为：
{"overall_score":0到100整数,"summary":"简短总结","strengths":["..."],"improvements":["..."],"flags":[{"category":"礼貌|准确性|响应效率|流程合规|问题解决|隐私安全|沟通表达","severity":"low|medium|high|critical","evidence":"对话中的简短证据","recommendation":"改进建议"}],"criteria":[{"name":"需求理解","score":0到100,"feedback":"..."}]}
没有证据的事项不要臆测；客户情绪不能直接归责客服；若对话不足以判断，应降低置信度并在总结中说明。`
	msgs := []*schema.Message{
		{Role: schema.System, Content: prompt},
		{Role: schema.User, Content: "请评估以下客服对话：\n\n" + transcript},
	}
	callCtx, cancel := context.WithTimeout(ctx, time.Duration(opts.TimeoutSeconds)*time.Second)
	defer cancel()
	out, err := chatModel.Generate(callCtx, msgs)
	if err != nil {
		return "", err
	}
	if out == nil || strings.TrimSpace(out.Content) == "" {
		return "", errors.New("quality model returned empty response")
	}
	return strings.TrimSpace(out.Content), nil
}

// EvaluateQualityTranscript 是 AILogic 上的业务方法，供其它模块直接调用。
func (l *AILogic) EvaluateQualityTranscript(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, transcript string) (string, error) {
	return EvaluateQualityTranscript(ctx, tx, l.repo, tenantID, transcript)
}
