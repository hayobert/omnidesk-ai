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
)

// TicketLogic 实现 ticket 模块的业务逻辑。
type TicketLogic struct {
	ctx  context.Context
	repo *repo.TicketRepo
}

// NewTicketLogic 构造每请求一份的 TicketLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewTicketLogic(ctx context.Context) *TicketLogic {
	return &TicketLogic{ctx: ctx, repo: repo.NewTicketRepo()}
}

func validStatus(s string) bool {
	switch s {
	case "open", "pending", "in_progress", "resolved", "closed":
		return true
	}
	return false
}

func validPriority(s string) bool {
	switch s {
	case "low", "normal", "high", "urgent":
		return true
	}
	return false
}

func parseOptionalID(raw *string) (*uuid.UUID, error) {
	if raw == nil || strings.TrimSpace(*raw) == "" {
		return nil, nil
	}
	id, err := uuid.Parse(*raw)
	if err != nil {
		return nil, err
	}
	return &id, nil
}

func (l *TicketLogic) List(filter contract.TicketListFilter) ([]model.TicketModel, int64, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	total, err := l.repo.Count(l.ctx, tx, tenantID, filter)
	if err != nil {
		return nil, 0, apperrors.Wrap(apperrors.CodeDatabase, "could not count tickets", http.StatusInternalServerError, err)
	}
	rows, err := l.repo.List(l.ctx, tx, tenantID, filter)
	if err != nil {
		return nil, 0, apperrors.Wrap(apperrors.CodeDatabase, "could not list tickets", http.StatusInternalServerError, err)
	}
	return rows, total, nil
}

func (l *TicketLogic) Create(userID uuid.UUID, in contract.TicketCreateInput) (model.TicketModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	customerID, err := uuid.Parse(in.CustomerID)
	if err != nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeInvalidCustomerId, "customer_id must be a UUID", http.StatusBadRequest, err)
	}
	conversationID, err := parseOptionalID(in.ConversationID)
	if err != nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeInvalidConversationId, "conversation_id must be a UUID", http.StatusBadRequest, err)
	}
	assignedID, err := parseOptionalID(in.AssignedUserID)
	if err != nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeInvalidAssignee, "assigned_user_id must be a UUID", http.StatusBadRequest, err)
	}
	subject := strings.TrimSpace(in.Subject)
	if subject == "" || len(subject) > 255 {
		return model.TicketModel{}, apperrors.New(apperrors.CodeInvalidSubject, "subject must be between 1 and 255 characters", http.StatusBadRequest)
	}
	priority := in.Priority
	if priority == "" {
		priority = "normal"
	}
	if !validPriority(priority) {
		return model.TicketModel{}, apperrors.New(apperrors.CodeInvalidPriority, "priority must be low, normal, high or urgent", http.StatusBadRequest)
	}
	customerCount, err := l.repo.CustomerCount(l.ctx, tx, tenantID, customerID)
	if err != nil || customerCount == 0 {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeCustomerNotFound, "customer not found", http.StatusNotFound, err)
	}
	now := time.Now().UTC()
	item := model.TicketModel{ID: uuid.New(), TenantID: tenantID, CustomerID: customerID, ConversationID: conversationID, Subject: subject, Description: in.Description, Status: "open", Priority: priority, Source: "manual", AssignedUserID: assignedID, DueAt: in.DueAt, CreatedBy: &userID, CreatedAt: now, UpdatedAt: now}
	if err := l.repo.Create(l.ctx, tx, &item); err != nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create ticket", http.StatusInternalServerError, err)
	}
	payload, _ := json.Marshal(map[string]any{"status": "open", "priority": priority})
	if err := l.repo.RecordEvent(l.ctx, tx, &model.TicketEventModel{ID: uuid.New(), TenantID: tenantID, TicketID: item.ID, ActorID: &userID, EventType: "ticket.created", Payload: payload, CreatedAt: now}); err != nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not record ticket event", http.StatusInternalServerError, err)
	}
	if err := l.repo.RecordTimelineEvent(l.ctx, tx, &model.CustomerTimelineEventModel{ID: uuid.New(), TenantID: tenantID, CustomerID: customerID, ActorType: "agent", ActorID: &userID, EventType: "ticket.created", Title: "Ticket created: " + subject, Payload: payload, OccurredAt: now, CreatedAt: now}); err != nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update customer timeline", http.StatusInternalServerError, err)
	}
	reloaded, err := l.repo.Reload(l.ctx, tx, tenantID, item.ID)
	if err != nil || reloaded == nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not reload ticket", http.StatusInternalServerError, err)
	}
	return *reloaded, nil
}

func (l *TicketLogic) Get(id uuid.UUID) (model.TicketModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.Get(l.ctx, tx, tenantID, id)
	if err != nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load ticket", http.StatusInternalServerError, err)
	}
	if item == nil {
		return model.TicketModel{}, apperrors.New(apperrors.CodeTicketNotFound, "ticket not found", http.StatusNotFound)
	}
	return *item, nil
}

func (l *TicketLogic) Update(userID, id uuid.UUID, in contract.TicketUpdateInput) (model.TicketModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	current, err := l.repo.Get(l.ctx, tx, tenantID, id)
	if err != nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load ticket", http.StatusInternalServerError, err)
	}
	if current == nil {
		return model.TicketModel{}, apperrors.New(apperrors.CodeTicketNotFound, "ticket not found", http.StatusNotFound)
	}
	if current.Status == "closed" {
		return model.TicketModel{}, apperrors.New("TICKET_CLOSED", "closed ticket cannot be modified", http.StatusConflict)
	}
	updates := map[string]any{"updated_at": time.Now().UTC()}
	if in.Subject != nil {
		v := strings.TrimSpace(*in.Subject)
		if v == "" || len(v) > 255 {
			return model.TicketModel{}, apperrors.New(apperrors.CodeInvalidSubject, "subject must be between 1 and 255 characters", http.StatusBadRequest)
		}
		updates["subject"] = v
	}
	if in.Description != nil {
		updates["description"] = *in.Description
	}
	if in.Priority != nil {
		if !validPriority(*in.Priority) {
			return model.TicketModel{}, apperrors.New(apperrors.CodeInvalidPriority, "invalid priority", http.StatusBadRequest)
		}
		updates["priority"] = *in.Priority
	}
	if in.Status != nil {
		if !validStatus(*in.Status) {
			return model.TicketModel{}, apperrors.New(apperrors.CodeInvalidStatus, "invalid ticket status", http.StatusBadRequest)
		}
		updates["status"] = *in.Status
		if *in.Status == "resolved" {
			updates["resolved_at"] = time.Now().UTC()
		}
		if *in.Status == "closed" {
			updates["closed_at"] = time.Now().UTC()
		}
	}
	if in.AssignedUserID != nil {
		v, err := parseOptionalID(in.AssignedUserID)
		if err != nil {
			return model.TicketModel{}, apperrors.Wrap(apperrors.CodeInvalidAssignee, "assigned_user_id must be a UUID", http.StatusBadRequest, err)
		}
		updates["assigned_user_id"] = v
	}
	if in.DueAt != nil {
		updates["due_at"] = *in.DueAt
	}
	rows, err := l.repo.Update(l.ctx, tx, tenantID, id, updates)
	if err != nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not update ticket", http.StatusInternalServerError, err)
	}
	if rows == 0 {
		return model.TicketModel{}, apperrors.New(apperrors.CodeTicketNotFound, "ticket not found", http.StatusNotFound)
	}
	payload, _ := json.Marshal(updates)
	// 与历史行为一致：事件写入失败不影响更新结果。
	_ = l.repo.RecordEvent(l.ctx, tx, &model.TicketEventModel{ID: uuid.New(), TenantID: tenantID, TicketID: id, ActorID: &userID, EventType: "ticket.updated", Payload: payload, CreatedAt: time.Now().UTC()})
	reloaded, err := l.repo.Reload(l.ctx, tx, tenantID, id)
	if err != nil || reloaded == nil {
		return model.TicketModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not reload ticket", http.StatusInternalServerError, err)
	}
	return *reloaded, nil
}

func (l *TicketLogic) ListComments(ticketID uuid.UUID) ([]model.TicketCommentModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.ListComments(l.ctx, tx, tenantID, ticketID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list ticket comments", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *TicketLogic) CreateComment(userID, ticketID uuid.UUID, in contract.TicketCommentInput) (model.TicketCommentModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	body := strings.TrimSpace(in.Body)
	if body == "" || len(body) > 20000 {
		return model.TicketCommentModel{}, apperrors.New(apperrors.CodeInvalidComment, "comment must be between 1 and 20000 characters", http.StatusBadRequest)
	}
	count, err := l.repo.TicketCount(l.ctx, tx, tenantID, ticketID)
	if err != nil || count == 0 {
		return model.TicketCommentModel{}, apperrors.Wrap(apperrors.CodeTicketNotFound, "ticket not found", http.StatusNotFound, err)
	}
	item := model.TicketCommentModel{ID: uuid.New(), TenantID: tenantID, TicketID: ticketID, AuthorType: "agent", AuthorID: &userID, Body: body, IsInternal: in.IsInternal, CreatedAt: time.Now().UTC()}
	if err := l.repo.CreateComment(l.ctx, tx, &item); err != nil {
		return model.TicketCommentModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not create ticket comment", http.StatusInternalServerError, err)
	}
	return item, nil
}
