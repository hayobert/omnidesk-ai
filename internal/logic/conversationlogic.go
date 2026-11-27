// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

// ConversationLogic 实现 conversation 模块的业务逻辑。
type ConversationLogic struct {
	ctx  context.Context
	repo *repo.ConversationRepo
}

// NewConversationLogic 构造每请求一份的 ConversationLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewConversationLogic(ctx context.Context) *ConversationLogic {
	return &ConversationLogic{ctx: ctx, repo: repo.NewConversationRepo()}
}

func validateStatus(v string) bool {
	switch v {
	case "open", "pending", "resolved", "closed":
		return true
	}
	return false
}

func uuidPtr(v uuid.UUID) *uuid.UUID { return &v }

func (l *ConversationLogic) audit(ctx context.Context, tx *gorm.DB, tenantID, actorID, conversationID uuid.UUID, action string, details any, req contract.ConversationRequestInfo) error {
	return l.repo.WriteAudit(ctx, tx, contract.ConversationAudit{
		TenantID: tenantID, ActorID: actorID, ResourceID: conversationID,
		Action: action, Details: details,
		IP: req.IP, UserAgent: req.UserAgent, RequestID: req.RequestID,
	})
}

func (l *ConversationLogic) writeEvent(ctx context.Context, tx *gorm.DB, tenantID, conversationID, actorID uuid.UUID, actorType, eventType string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return l.repo.WriteEvent(ctx, tx, model.ConversationEventModel{
		ID: uuid.New(), TenantID: tenantID, ConversationID: conversationID,
		ActorType: actorType, ActorID: uuidPtr(actorID), EventType: eventType, Payload: raw,
	})
}

func (l *ConversationLogic) writeWorkflowEvent(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID, eventType string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	return l.repo.WriteOutbox(ctx, tx, model.OutboxEventModel{
		ID: uuid.New(), TenantID: tenantID, AggregateType: "conversation", AggregateID: conversationID,
		EventType: eventType, Payload: raw, Status: "pending", Attempts: 0,
		AvailableAt: now, CreatedAt: now,
	})
}

func (l *ConversationLogic) Create(actorID uuid.UUID, in contract.ConversationCreateInput, req contract.ConversationRequestInfo) (model.ConversationModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if in.CustomerID == uuid.Nil || in.ChannelID == uuid.Nil {
		return model.ConversationModel{}, apperrors.New(apperrors.CodeInvalidRequest, "valid customer_id and channel_id are required", http.StatusBadRequest)
	}
	if in.Priority < 0 || in.Priority > 5 {
		return model.ConversationModel{}, apperrors.New(apperrors.CodeInvalidPriority, "priority must be between 0 and 5", http.StatusBadRequest)
	}
	mode := strings.TrimSpace(in.HandlingMode)
	if mode == "" {
		mode = "ai"
	}
	if mode != "ai" && mode != "human" {
		return model.ConversationModel{}, apperrors.New(apperrors.CodeInvalidHandlingMode, "handling_mode must be ai or human", http.StatusBadRequest)
	}
	if in.Subject != nil {
		s := strings.TrimSpace(*in.Subject)
		if len(s) > 255 {
			return model.ConversationModel{}, apperrors.New(apperrors.CodeInvalidSubject, "subject must be at most 255 characters", http.StatusBadRequest)
		}
		if s == "" {
			in.Subject = nil
		} else {
			in.Subject = &s
		}
	}
	exists, err := l.repo.CustomerExists(l.ctx, tx, tenantID, in.CustomerID)
	if err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not validate customer", http.StatusInternalServerError, err)
	}
	if !exists {
		return model.ConversationModel{}, apperrors.New(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
	}
	exists, err = l.repo.ChannelExists(l.ctx, tx, tenantID, in.ChannelID)
	if err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not validate channel", http.StatusInternalServerError, err)
	}
	if !exists {
		return model.ConversationModel{}, apperrors.New(apperrors.CodeChannelNotFound, "active channel was not found", http.StatusNotFound)
	}
	now := time.Now().UTC()
	item := model.ConversationModel{
		ID: uuid.New(), TenantID: tenantID, CustomerID: in.CustomerID, ChannelID: in.ChannelID,
		Subject: in.Subject, Status: "open", HandlingMode: mode, Priority: in.Priority,
		Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	if err := l.repo.CreateConversation(l.ctx, tx, item); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create conversation", http.StatusInternalServerError, err)
	}
	if err := l.writeEvent(l.ctx, tx, tenantID, item.ID, actorID, "agent", "conversation.created", map[string]any{
		"customer_id": item.CustomerID, "channel_id": item.ChannelID, "handling_mode": item.HandlingMode,
	}); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeEventWriteFailed, "could not record conversation event", http.StatusInternalServerError, err)
	}
	if err := l.writeWorkflowEvent(l.ctx, tx, tenantID, item.ID, "conversation.created", map[string]any{
		"conversation_id": item.ID, "customer_id": item.CustomerID, "channel_id": item.ChannelID,
	}); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeOutboxWriteFailed, "could not queue workflow trigger", http.StatusInternalServerError, err)
	}
	if err := l.audit(l.ctx, tx, tenantID, actorID, item.ID, "conversation.created", map[string]any{
		"customer_id": item.CustomerID, "channel_id": item.ChannelID, "priority": item.Priority,
	}, req); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record conversation audit", http.StatusInternalServerError, err)
	}
	return item, nil
}

func (l *ConversationLogic) List(f contract.ConversationConversationFilter) ([]contract.ConversationConversationItem, int64, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	total, err := l.repo.CountConversations(l.ctx, tx, f)
	if err != nil {
		return nil, 0, apperrors.Wrap(apperrors.CodeDatabase, "could not count conversations", http.StatusInternalServerError, err)
	}
	rows, err := l.repo.ListConversations(l.ctx, tx, f)
	if err != nil {
		return nil, 0, apperrors.Wrap(apperrors.CodeDatabase, "could not list conversations", http.StatusInternalServerError, err)
	}
	return rows, total, nil
}

func (l *ConversationLogic) Get(id uuid.UUID) (contract.ConversationConversationItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.GetConversation(l.ctx, tx, tenantID, id)
	if err != nil {
		return contract.ConversationConversationItem{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load conversation", http.StatusInternalServerError, err)
	}
	if item == nil {
		return contract.ConversationConversationItem{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	return *item, nil
}

func (l *ConversationLogic) UpdateStatus(actorID, id uuid.UUID, in contract.ConversationStatusInput, req contract.ConversationRequestInfo) (model.ConversationModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if !validateStatus(in.Status) {
		return model.ConversationModel{}, apperrors.New(apperrors.CodeInvalidStatus, "status must be open, pending, resolved or closed", http.StatusBadRequest)
	}
	conv, err := l.repo.ConversationForUpdate(l.ctx, tx, tenantID, id)
	if err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load conversation", http.StatusInternalServerError, err)
	}
	if conv == nil {
		return model.ConversationModel{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	old := conv.Status
	if old == in.Status {
		return *conv, nil
	}
	now := time.Now().UTC()
	updates := map[string]any{"status": in.Status, "updated_at": now, "version": gorm.Expr("version + 1")}
	if in.Status == "closed" {
		updates["closed_at"] = now
	} else if old == "closed" {
		updates["closed_at"] = nil
	}
	if err := l.repo.UpdateConversation(l.ctx, tx, conv, updates); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update conversation status", http.StatusInternalServerError, err)
	}
	payload := map[string]any{"from": old, "to": in.Status}
	if err := l.writeEvent(l.ctx, tx, tenantID, id, actorID, "agent", "conversation.status_changed", payload); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeEventWriteFailed, "could not record status change", http.StatusInternalServerError, err)
	}
	if err := l.writeWorkflowEvent(l.ctx, tx, tenantID, id, "conversation.status_changed", map[string]any{"conversation_id": id, "from": old, "to": in.Status}); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeOutboxWriteFailed, "could not queue workflow trigger", http.StatusInternalServerError, err)
	}
	if err := l.audit(l.ctx, tx, tenantID, actorID, id, "conversation.status_changed", payload, req); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record status change", http.StatusInternalServerError, err)
	}
	conv.Status, conv.UpdatedAt = in.Status, now
	conv.Version++
	if in.Status == "closed" {
		conv.ClosedAt = &now
	} else if old == "closed" {
		conv.ClosedAt = nil
	}
	return *conv, nil
}

func (l *ConversationLogic) UpdatePriority(actorID, id uuid.UUID, in contract.ConversationPriorityInput, req contract.ConversationRequestInfo) (model.ConversationModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if in.Priority < 0 || in.Priority > 5 {
		return model.ConversationModel{}, apperrors.New(apperrors.CodeInvalidPriority, "priority must be between 0 and 5", http.StatusBadRequest)
	}
	conv, err := l.repo.Conversation(l.ctx, tx, tenantID, id)
	if err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load conversation", http.StatusInternalServerError, err)
	}
	if conv == nil {
		return model.ConversationModel{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	old := conv.Priority
	if err := l.repo.UpdateConversation(l.ctx, tx, conv, map[string]any{
		"priority": in.Priority, "updated_at": time.Now().UTC(), "version": gorm.Expr("version + 1"),
	}); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update priority", http.StatusInternalServerError, err)
	}
	payload := map[string]any{"from": old, "to": in.Priority}
	if err := l.writeEvent(l.ctx, tx, tenantID, id, actorID, "agent", "conversation.priority_changed", payload); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeEventWriteFailed, "could not record priority change", http.StatusInternalServerError, err)
	}
	if err := l.writeWorkflowEvent(l.ctx, tx, tenantID, id, "conversation.priority_changed", map[string]any{"conversation_id": id, "from": old, "to": in.Priority}); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeOutboxWriteFailed, "could not queue workflow trigger", http.StatusInternalServerError, err)
	}
	if err := l.audit(l.ctx, tx, tenantID, actorID, id, "conversation.priority_changed", payload, req); err != nil {
		return model.ConversationModel{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record priority change", http.StatusInternalServerError, err)
	}
	conv.Priority = in.Priority
	conv.Version++
	return *conv, nil
}

func (l *ConversationLogic) Assign(actorID, id uuid.UUID, in contract.ConversationAssignInput, req contract.ConversationRequestInfo) (contract.ConversationAssignResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if in.AgentID == uuid.Nil {
		return contract.ConversationAssignResult{}, apperrors.New(apperrors.CodeInvalidAgent, "agent_id is required", http.StatusBadRequest)
	}
	exists, err := l.repo.AgentExists(l.ctx, tx, tenantID, in.AgentID)
	if err != nil {
		return contract.ConversationAssignResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not validate agent", http.StatusInternalServerError, err)
	}
	if !exists {
		return contract.ConversationAssignResult{}, apperrors.New(apperrors.CodeAgentNotFound, "active agent was not found", http.StatusNotFound)
	}
	conv, err := l.repo.ConversationForUpdate(l.ctx, tx, tenantID, id)
	if err != nil {
		return contract.ConversationAssignResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load conversation", http.StatusInternalServerError, err)
	}
	if conv == nil {
		return contract.ConversationAssignResult{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	if conv.Status == "closed" {
		return contract.ConversationAssignResult{}, apperrors.New(apperrors.CodeConversationClosed, "closed conversation cannot be assigned", http.StatusConflict)
	}
	if conv.AssignedUserID != nil && *conv.AssignedUserID == in.AgentID {
		return contract.ConversationAssignResult{ConversationID: id, AgentID: in.AgentID, Unchanged: true}, nil
	}
	old := conv.AssignedUserID
	now := time.Now().UTC()
	if err := l.repo.CloseAssignments(l.ctx, tx, tenantID, id, now); err != nil {
		return contract.ConversationAssignResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not close previous assignment", http.StatusInternalServerError, err)
	}
	assignment := model.ConversationAssignmentModel{
		ID: uuid.New(), TenantID: tenantID, ConversationID: id, AgentID: in.AgentID,
		AssignedBy: uuidPtr(actorID), AssignedAt: now,
	}
	if err := l.repo.CreateAssignment(l.ctx, tx, assignment); err != nil {
		return contract.ConversationAssignResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create assignment", http.StatusInternalServerError, err)
	}
	if err := l.repo.UpdateConversation(l.ctx, tx, conv, map[string]any{
		"assigned_user_id": in.AgentID, "handling_mode": "human", "updated_at": now, "version": gorm.Expr("version + 1"),
	}); err != nil {
		return contract.ConversationAssignResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update conversation assignment", http.StatusInternalServerError, err)
	}
	eventType := "conversation.assigned"
	if old != nil {
		eventType = "conversation.transferred"
	}
	payload := map[string]any{"from_agent_id": old, "to_agent_id": in.AgentID}
	if err := l.writeEvent(l.ctx, tx, tenantID, id, actorID, "agent", eventType, payload); err != nil {
		return contract.ConversationAssignResult{}, apperrors.Wrap(apperrors.CodeEventWriteFailed, "could not record assignment event", http.StatusInternalServerError, err)
	}
	if err := l.writeWorkflowEvent(l.ctx, tx, tenantID, id, eventType, map[string]any{"conversation_id": id, "from_agent_id": old, "to_agent_id": in.AgentID}); err != nil {
		return contract.ConversationAssignResult{}, apperrors.Wrap(apperrors.CodeOutboxWriteFailed, "could not queue workflow trigger", http.StatusInternalServerError, err)
	}
	if err := l.audit(l.ctx, tx, tenantID, actorID, id, eventType, payload, req); err != nil {
		return contract.ConversationAssignResult{}, apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record assignment audit", http.StatusInternalServerError, err)
	}
	return contract.ConversationAssignResult{ConversationID: id, AgentID: in.AgentID, Assignment: model.ToAPIConversationAssignment(assignment)}, nil
}

func (l *ConversationLogic) Unassign(actorID, id uuid.UUID, req contract.ConversationRequestInfo) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	conv, err := l.repo.ConversationForUpdate(l.ctx, tx, tenantID, id)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not load conversation", http.StatusInternalServerError, err)
	}
	if conv == nil {
		return apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	if conv.AssignedUserID == nil {
		return nil
	}
	old := conv.AssignedUserID
	now := time.Now().UTC()
	if err := l.repo.CloseAssignments(l.ctx, tx, tenantID, id, now); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not close assignment", http.StatusInternalServerError, err)
	}
	if err := l.repo.UpdateConversation(l.ctx, tx, conv, map[string]any{
		"assigned_user_id": nil, "updated_at": now, "version": gorm.Expr("version + 1"),
	}); err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not unassign conversation", http.StatusInternalServerError, err)
	}
	payload := map[string]any{"from_agent_id": old}
	if err := l.writeEvent(l.ctx, tx, tenantID, id, actorID, "agent", "conversation.unassigned", payload); err != nil {
		return apperrors.Wrap(apperrors.CodeEventWriteFailed, "could not record unassignment", http.StatusInternalServerError, err)
	}
	if err := l.writeWorkflowEvent(l.ctx, tx, tenantID, id, "conversation.unassigned", map[string]any{"conversation_id": id, "from_agent_id": old}); err != nil {
		return apperrors.Wrap(apperrors.CodeOutboxWriteFailed, "could not queue workflow trigger", http.StatusInternalServerError, err)
	}
	if err := l.audit(l.ctx, tx, tenantID, actorID, id, "conversation.unassigned", payload, req); err != nil {
		return apperrors.Wrap(apperrors.CodeAuditWriteFailed, "could not record unassignment", http.StatusInternalServerError, err)
	}
	return nil
}

func (l *ConversationLogic) ListAssignments(id uuid.UUID) ([]model.ConversationAssignmentModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	exists, err := l.repo.CountConversation(l.ctx, tx, tenantID, id)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not verify conversation", http.StatusInternalServerError, err)
	}
	if exists == 0 {
		return nil, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	items, err := l.repo.ListAssignments(l.ctx, tx, tenantID, id)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list assignment history", http.StatusInternalServerError, err)
	}
	if items == nil {
		items = []model.ConversationAssignmentModel{}
	}
	return items, nil
}

func (l *ConversationLogic) SendMessage(actorID, id uuid.UUID, in contract.ConversationSendMessageInput, req contract.ConversationRequestInfo) (contract.ConversationSendMessageResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	content := strings.TrimSpace(in.Content)
	if content == "" || len(content) > 20000 {
		return contract.ConversationSendMessageResult{}, apperrors.New(apperrors.CodeInvalidContent, "content must be between 1 and 20000 bytes", http.StatusBadRequest)
	}
	if in.ClientMessageID != nil {
		v := strings.TrimSpace(*in.ClientMessageID)
		if v == "" || len(v) > 128 {
			return contract.ConversationSendMessageResult{}, apperrors.New(apperrors.CodeInvalidClientMessageId, "client_message_id must be 1 to 128 characters", http.StatusBadRequest)
		}
		in.ClientMessageID = &v
	}
	metadata, err := json.Marshal(in.Metadata)
	if err != nil {
		return contract.ConversationSendMessageResult{}, apperrors.New(apperrors.CodeInvalidMetadata, "metadata is invalid", http.StatusBadRequest)
	}
	if in.Metadata == nil {
		metadata = []byte("{}")
	}
	conv, err := l.repo.ConversationForUpdate(l.ctx, tx, tenantID, id)
	if err != nil {
		return contract.ConversationSendMessageResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load conversation", http.StatusInternalServerError, err)
	}
	if conv == nil {
		return contract.ConversationSendMessageResult{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	if conv.Status == "closed" {
		return contract.ConversationSendMessageResult{}, apperrors.New(apperrors.CodeConversationClosed, "cannot reply to a closed conversation", http.StatusConflict)
	}
	if in.ClientMessageID != nil {
		existing, err := l.repo.MessageByClientID(l.ctx, tx, tenantID, id, *in.ClientMessageID)
		if err != nil {
			return contract.ConversationSendMessageResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not check message idempotency", http.StatusInternalServerError, err)
		}
		if existing != nil {
			return contract.ConversationSendMessageResult{Message: model.ToAPIMessage(*existing), Idempotent: true}, nil
		}
	}
	next, err := l.repo.NextMessageSequence(l.ctx, tx, tenantID, id)
	if err != nil {
		return contract.ConversationSendMessageResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not allocate message sequence", http.StatusInternalServerError, err)
	}
	msg := model.MessageModel{
		ID: uuid.New(), TenantID: tenantID, ConversationID: id, SenderType: "agent", SenderID: uuidPtr(actorID),
		MessageType: "text", Content: &content, Metadata: metadata, ClientMessageID: in.ClientMessageID,
		SequenceNo: next, Status: "queued", CreatedAt: time.Now().UTC(),
	}
	if err := l.repo.CreateMessage(l.ctx, tx, msg); err != nil {
		return contract.ConversationSendMessageResult{}, apperrors.Wrap(apperrors.CodeMessageCreateFailed, "could not create message", http.StatusInternalServerError, err)
	}
	now := msg.CreatedAt
	if err := l.repo.UpdateConversation(l.ctx, tx, conv, map[string]any{
		"last_message_at": now, "updated_at": now, "handling_mode": "human", "version": gorm.Expr("version + 1"),
	}); err != nil {
		return contract.ConversationSendMessageResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update conversation activity", http.StatusInternalServerError, err)
	}
	if err := l.writeEvent(l.ctx, tx, tenantID, id, actorID, "agent", "message.queued", map[string]any{
		"message_id": msg.ID, "sequence_no": msg.SequenceNo,
	}); err != nil {
		return contract.ConversationSendMessageResult{}, apperrors.Wrap(apperrors.CodeEventWriteFailed, "could not record message event", http.StatusInternalServerError, err)
	}
	outboxPayload, err := json.Marshal(map[string]any{
		"message_id": msg.ID, "conversation_id": id, "sequence_no": msg.SequenceNo,
		"sender_type": "agent", "channel_id": conv.ChannelID,
	})
	if err != nil {
		return contract.ConversationSendMessageResult{}, apperrors.Wrap(apperrors.CodeEventSerializationFailed, "could not serialize message event", http.StatusInternalServerError, err)
	}
	if err := l.repo.WriteOutbox(l.ctx, tx, model.OutboxEventModel{
		ID: uuid.New(), TenantID: tenantID, AggregateType: "message", AggregateID: msg.ID,
		EventType: "message.queued", Payload: outboxPayload, Status: "pending",
		AvailableAt: now, CreatedAt: now,
	}); err != nil {
		return contract.ConversationSendMessageResult{}, apperrors.Wrap(apperrors.CodeOutboxWriteFailed, "could not queue message event", http.StatusInternalServerError, err)
	}
	return contract.ConversationSendMessageResult{Message: model.ToAPIMessage(msg)}, nil
}

func (l *ConversationLogic) ListMessages(id uuid.UUID, after int64, limit int) (contract.ConversationMessagePage, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	exists, err := l.repo.CountConversation(l.ctx, tx, tenantID, id)
	if err != nil {
		return contract.ConversationMessagePage{}, apperrors.Wrap(apperrors.CodeDatabase, "could not verify conversation", http.StatusInternalServerError, err)
	}
	if exists == 0 {
		return contract.ConversationMessagePage{}, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	items, err := l.repo.ListMessages(l.ctx, tx, tenantID, id, after, limit)
	if err != nil {
		return contract.ConversationMessagePage{}, apperrors.Wrap(apperrors.CodeDatabase, "could not list messages", http.StatusInternalServerError, err)
	}
	if items == nil {
		items = []model.MessageModel{}
	}
	next := after
	if len(items) > 0 {
		next = items[len(items)-1].SequenceNo
	}
	return contract.ConversationMessagePage{Items: model.ToAPIMessages(items), NextAfterSequence: next, HasMore: len(items) == limit}, nil
}

func (l *ConversationLogic) ListEvents(id uuid.UUID, limit int) ([]model.ConversationEventModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	exists, err := l.repo.CountConversation(l.ctx, tx, tenantID, id)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not verify conversation", http.StatusInternalServerError, err)
	}
	if exists == 0 {
		return nil, apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	items, err := l.repo.ListEvents(l.ctx, tx, tenantID, id, limit)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list conversation events", http.StatusInternalServerError, err)
	}
	if items == nil {
		items = []model.ConversationEventModel{}
	}
	return items, nil
}
