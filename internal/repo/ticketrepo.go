// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/ticket 定义的 TicketRepo 接口。
package repo

import (
	"context"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// TicketRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type TicketRepo struct{}

// NewTicketRepo 构造 ticket 模块的 TicketRepo。
func NewTicketRepo() *TicketRepo { return &TicketRepo{} }

func (r *TicketRepo) listQuery(tx *gorm.DB, tenantID uuid.UUID, filter contract.TicketListFilter) *gorm.DB {
	q := tx.Model(&model.TicketModel{}).Where("tenant_id = ?", tenantID)
	for key, value := range map[string]string{
		"status":           filter.Status,
		"priority":         filter.Priority,
		"customer_id":      filter.CustomerID,
		"assigned_user_id": filter.AssignedUserID,
	} {
		if value != "" {
			q = q.Where(key+" = ?", value)
		}
	}
	return q
}

func (r *TicketRepo) Count(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, filter contract.TicketListFilter) (int64, error) {
	var total int64
	err := r.listQuery(tx.WithContext(ctx), tenantID, filter).Count(&total).Error
	return total, err
}

func (r *TicketRepo) List(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, filter contract.TicketListFilter) ([]model.TicketModel, error) {
	var rows []model.TicketModel
	err := r.listQuery(tx.WithContext(ctx), tenantID, filter).Order("updated_at DESC").Offset(pagination.Offset(filter.Page, filter.Size)).Limit(filter.Size).Find(&rows).Error
	return rows, err
}

func (r *TicketRepo) CustomerCount(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.CustomerModel{}).Where("tenant_id=? AND id=? AND deleted_at IS NULL", tenantID, customerID).Count(&count).Error
	return count, err
}

func (r *TicketRepo) Create(ctx context.Context, tx *gorm.DB, item *model.TicketModel) error {
	return tx.WithContext(ctx).Create(item).Error
}

func (r *TicketRepo) RecordEvent(ctx context.Context, tx *gorm.DB, event *model.TicketEventModel) error {
	return tx.WithContext(ctx).Create(event).Error
}

func (r *TicketRepo) RecordTimelineEvent(ctx context.Context, tx *gorm.DB, event *model.CustomerTimelineEventModel) error {
	return tx.WithContext(ctx).Create(event).Error
}

// Reload 记录不存在时返回 (nil, nil)。
func (r *TicketRepo) Reload(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.TicketModel, error) {
	var item model.TicketModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// Get 记录不存在时返回 (nil, nil)。
func (r *TicketRepo) Get(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.TicketModel, error) {
	var item model.TicketModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND id=?", tenantID, id).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *TicketRepo) Update(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID, updates map[string]any) (int64, error) {
	res := tx.WithContext(ctx).Model(&model.TicketModel{}).Where("tenant_id=? AND id=?", tenantID, id).Updates(updates)
	return res.RowsAffected, res.Error
}

func (r *TicketRepo) ListComments(ctx context.Context, tx *gorm.DB, tenantID, ticketID uuid.UUID) ([]model.TicketCommentModel, error) {
	var rows []model.TicketCommentModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND ticket_id=?", tenantID, ticketID).Order("created_at ASC").Limit(500).Find(&rows).Error
	return rows, err
}

func (r *TicketRepo) TicketCount(ctx context.Context, tx *gorm.DB, tenantID, ticketID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.TicketModel{}).Where("tenant_id=? AND id=?", tenantID, ticketID).Count(&count).Error
	return count, err
}

func (r *TicketRepo) CreateComment(ctx context.Context, tx *gorm.DB, item *model.TicketCommentModel) error {
	return tx.WithContext(ctx).Create(item).Error
}
