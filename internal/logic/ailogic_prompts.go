// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"text/template"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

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
		return contract.AIPromptSaveResult{Version: model.ToAPIPromptVersion(*item)}, nil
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
	return contract.AIPromptSaveResult{Version: model.ToAPIPromptVersion(next), Created: true}, nil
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
