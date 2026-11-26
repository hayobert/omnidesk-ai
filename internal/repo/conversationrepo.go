// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/conversation 定义的 ConversationRepo 接口。
package repo

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ConversationRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type ConversationRepo struct{}

// NewConversationRepo 构造 conversation 模块的 ConversationRepo。
func NewConversationRepo() *ConversationRepo { return &ConversationRepo{} }

func (r *ConversationRepo) CustomerExists(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) (bool, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.CustomerModel{}).
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID).Count(&count).Error
	return count > 0, err
}

func (r *ConversationRepo) ChannelExists(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID) (bool, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.ChannelModel{}).
		Where("tenant_id = ? AND id = ? AND status = 'active'", tenantID, channelID).Count(&count).Error
	return count > 0, err
}

func (r *ConversationRepo) AgentExists(ctx context.Context, tx *gorm.DB, tenantID, agentID uuid.UUID) (bool, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.UserModel{}).
		Where("tenant_id = ? AND id = ? AND status = 'active'", tenantID, agentID).Count(&count).Error
	return count > 0, err
}

func (r *ConversationRepo) CreateConversation(ctx context.Context, tx *gorm.DB, item model.ConversationModel) error {
	return tx.WithContext(ctx).Create(&item).Error
}

func (r *ConversationRepo) ConversationForUpdate(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.ConversationModel, error) {
	var conv model.ConversationModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND id = ?", tenantID, id).First(&conv).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

func (r *ConversationRepo) Conversation(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.ConversationModel, error) {
	var conv model.ConversationModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&conv).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

func (r *ConversationRepo) UpdateConversation(ctx context.Context, tx *gorm.DB, conv *model.ConversationModel, updates map[string]any) error {
	return tx.WithContext(ctx).Model(conv).Updates(updates).Error
}

func (r *ConversationRepo) WriteEvent(ctx context.Context, tx *gorm.DB, event model.ConversationEventModel) error {
	return tx.WithContext(ctx).Create(&event).Error
}

func (r *ConversationRepo) WriteOutbox(ctx context.Context, tx *gorm.DB, event model.OutboxEventModel) error {
	return tx.WithContext(ctx).Create(&event).Error
}

func (r *ConversationRepo) WriteAudit(ctx context.Context, tx *gorm.DB, audit contract.ConversationAudit) error {
	raw, err := json.Marshal(audit.Details)
	if err != nil {
		return err
	}
	return tx.WithContext(ctx).Exec(`
		INSERT INTO audit_logs
		(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id,
		 ip_address, user_agent, request_id, details)
		VALUES (?, ?, 'user', ?, ?, 'conversation', ?, NULLIF(?, '')::inet,
		        NULLIF(?, ''), NULLIF(?, ''), ?::jsonb)
	`, uuid.New(), audit.TenantID, audit.ActorID, audit.Action, audit.ResourceID,
		audit.IP, audit.UserAgent, audit.RequestID, string(raw)).Error
}

func (r *ConversationRepo) listQuery(tx *gorm.DB, f contract.ConversationConversationFilter) *gorm.DB {
	q := tx.Table("conversations c").
		Select("c.*, cu.display_name AS customer_name, ch.name AS channel_name, u.display_name AS assignee_name").
		Joins("JOIN customers cu ON cu.tenant_id=c.tenant_id AND cu.id=c.customer_id").
		Joins("JOIN channels ch ON ch.tenant_id=c.tenant_id AND ch.id=c.channel_id").
		Joins("LEFT JOIN users u ON u.tenant_id=c.tenant_id AND u.id=c.assigned_user_id").
		Where("c.tenant_id = ? AND cu.deleted_at IS NULL", f.TenantID)
	if f.Status != "" {
		q = q.Where("c.status = ?", f.Status)
	}
	switch f.Assignment {
	case "unassigned":
		q = q.Where("c.assigned_user_id IS NULL")
	case "mine":
		q = q.Where("c.assigned_user_id = ?", f.ActorID)
	}
	if f.HandlingMode != "" {
		q = q.Where("c.handling_mode = ?", f.HandlingMode)
	}
	if f.Priority != nil {
		q = q.Where("c.priority = ?", *f.Priority)
	}
	if f.CustomerID != nil {
		q = q.Where("c.customer_id = ?", *f.CustomerID)
	}
	if f.ChannelID != nil {
		q = q.Where("c.channel_id = ?", *f.ChannelID)
	}
	if f.AssignedUserID != nil {
		q = q.Where("c.assigned_user_id = ?", *f.AssignedUserID)
	}
	if f.Search != "" {
		like := "%" + conversationEscapeLike(f.Search) + "%"
		q = q.Where("(c.subject ILIKE ? OR cu.display_name ILIKE ? OR cu.email::text ILIKE ? OR cu.phone ILIKE ?)", like, like, like, like)
	}
	return q
}

func (r *ConversationRepo) CountConversations(ctx context.Context, tx *gorm.DB, f contract.ConversationConversationFilter) (int64, error) {
	q := r.listQuery(tx.WithContext(ctx), f)
	sub := q.Session(&gorm.Session{}).Select("c.id")
	var total int64
	err := tx.WithContext(ctx).Table("(?) AS matched", sub).Count(&total).Error
	return total, err
}

func (r *ConversationRepo) ListConversations(ctx context.Context, tx *gorm.DB, f contract.ConversationConversationFilter) ([]contract.ConversationConversationItem, error) {
	q := r.listQuery(tx.WithContext(ctx), f)
	var rows []contract.ConversationConversationItem
	err := q.Order(f.SortColumn + " " + f.Direction + " NULLS LAST").Order("c.id DESC").
		Offset(pagination.Offset(f.Page, f.Size)).Limit(f.Size).Scan(&rows).Error
	return rows, err
}

func (r *ConversationRepo) GetConversation(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*contract.ConversationConversationItem, error) {
	var item contract.ConversationConversationItem
	err := tx.WithContext(ctx).Table("conversations c").
		Select("c.*, cu.display_name AS customer_name, ch.name AS channel_name, u.display_name AS assignee_name").
		Joins("JOIN customers cu ON cu.tenant_id=c.tenant_id AND cu.id=c.customer_id").
		Joins("JOIN channels ch ON ch.tenant_id=c.tenant_id AND ch.id=c.channel_id").
		Joins("LEFT JOIN users u ON u.tenant_id=c.tenant_id AND u.id=c.assigned_user_id").
		Where("c.tenant_id = ? AND c.id = ? AND cu.deleted_at IS NULL", tenantID, id).Take(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ConversationRepo) CloseAssignments(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID, now time.Time) error {
	return tx.WithContext(ctx).Model(&model.ConversationAssignmentModel{}).
		Where("tenant_id = ? AND conversation_id = ? AND unassigned_at IS NULL", tenantID, conversationID).
		Update("unassigned_at", now).Error
}

func (r *ConversationRepo) CreateAssignment(ctx context.Context, tx *gorm.DB, assignment model.ConversationAssignmentModel) error {
	return tx.WithContext(ctx).Create(&assignment).Error
}

func (r *ConversationRepo) CountConversation(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.ConversationModel{}).Where("tenant_id = ? AND id = ?", tenantID, id).Count(&count).Error
	return count, err
}

func (r *ConversationRepo) ListAssignments(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) ([]model.ConversationAssignmentModel, error) {
	var items []model.ConversationAssignmentModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND conversation_id = ?", tenantID, id).
		Order("assigned_at DESC, id DESC").Limit(100).Find(&items).Error
	return items, err
}

func (r *ConversationRepo) MessageByClientID(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID, clientMessageID string) (*model.MessageModel, error) {
	var msg model.MessageModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND conversation_id = ? AND client_message_id = ?", tenantID, conversationID, clientMessageID).First(&msg).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &msg, nil
}

func (r *ConversationRepo) NextMessageSequence(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) (int64, error) {
	var next int64
	err := tx.WithContext(ctx).Model(&model.MessageModel{}).Where("tenant_id = ? AND conversation_id = ?", tenantID, conversationID).
		Select("COALESCE(MAX(sequence_no), 0) + 1").Scan(&next).Error
	return next, err
}

func (r *ConversationRepo) CreateMessage(ctx context.Context, tx *gorm.DB, msg model.MessageModel) error {
	return tx.WithContext(ctx).Create(&msg).Error
}

func (r *ConversationRepo) ListMessages(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID, after int64, limit int) ([]model.MessageModel, error) {
	var items []model.MessageModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND conversation_id=? AND sequence_no > ?", tenantID, id, after).
		Order("sequence_no ASC").Limit(limit).Find(&items).Error
	return items, err
}

func (r *ConversationRepo) ListEvents(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID, limit int) ([]model.ConversationEventModel, error) {
	var items []model.ConversationEventModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND conversation_id=?", tenantID, id).
		Order("created_at DESC, id DESC").Limit(limit).Find(&items).Error
	return items, err
}

func conversationEscapeLike(v string) string {
	v = strings.ReplaceAll(v, "\\", "\\\\")
	v = strings.ReplaceAll(v, "%", "\\%")
	return strings.ReplaceAll(v, "_", "\\_")
}
