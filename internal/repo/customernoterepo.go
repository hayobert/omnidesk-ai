package repo

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

func (r *CustomerRepo) CreateNote(ctx context.Context, tx *gorm.DB, item *model.CustomerNoteModel) error {
	return tx.WithContext(ctx).Create(item).Error
}

func (r *CustomerRepo) ListNotes(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, page, pageSize int, authorID *uuid.UUID) ([]model.CustomerNoteModel, int64, error) {
	query := tx.WithContext(ctx).Model(&model.CustomerNoteModel{}).
		Where("tenant_id = ? AND customer_id = ? AND deleted_at IS NULL", tenantID, customerID)
	if authorID != nil {
		query = query.Where("author_id = ?", *authorID)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.CustomerNoteModel
	err := query.Order("created_at DESC").Order("id DESC").
		Offset(pagination.Offset(page, pageSize)).Limit(pageSize).Find(&items).Error
	return items, total, err
}

func (r *CustomerRepo) GetNote(ctx context.Context, tx *gorm.DB, tenantID, customerID, noteID uuid.UUID) (*model.CustomerNoteModel, error) {
	var item model.CustomerNoteModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND customer_id = ? AND id = ? AND deleted_at IS NULL",
			tenantID, customerID, noteID).
		First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CustomerRepo) UpdateNote(ctx context.Context, tx *gorm.DB, tenantID, customerID, noteID uuid.UUID, updates map[string]any) (int64, error) {
	result := tx.WithContext(ctx).Model(&model.CustomerNoteModel{}).
		Where("tenant_id = ? AND customer_id = ? AND id = ? AND deleted_at IS NULL",
			tenantID, customerID, noteID).
		Updates(updates)
	return result.RowsAffected, result.Error
}

func (r *CustomerRepo) SoftDeleteNote(ctx context.Context, tx *gorm.DB, tenantID, customerID, noteID uuid.UUID) (int64, error) {
	result := tx.WithContext(ctx).Model(&model.CustomerNoteModel{}).
		Where("tenant_id = ? AND customer_id = ? AND id = ? AND deleted_at IS NULL",
			tenantID, customerID, noteID).
		Updates(map[string]any{
			"deleted_at": gorm.Expr("now()"),
			"updated_at": gorm.Expr("now()"),
		})
	return result.RowsAffected, result.Error
}

func (r *CustomerRepo) WriteNoteAudit(ctx context.Context, tx *gorm.DB, meta contract.CustomerAuditContext, tenantID, actorID, noteID uuid.UUID, action string, details any) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return tx.Exec(`INSERT INTO audit_logs
		(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id,
		 ip_address, user_agent, request_id, details)
		VALUES (?, ?, 'user', ?, ?, 'customer_note', ?, NULLIF(?, '')::inet,
		        NULLIF(?, ''), NULLIF(?, ''), ?::jsonb)`,
		uuid.New(), tenantID, actorID, action, noteID,
		meta.ClientIP, meta.UserAgent, meta.RequestID, string(raw)).Error
}
