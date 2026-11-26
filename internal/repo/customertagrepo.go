package repo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *CustomerRepo) CreateTag(ctx context.Context, tx *gorm.DB, item *model.CustomerTagModel) error {
	return tx.WithContext(ctx).Create(item).Error
}

func (r *CustomerRepo) GetTag(ctx context.Context, tx *gorm.DB, tenantID, tagID uuid.UUID) (*model.CustomerTagModel, error) {
	var item model.CustomerTagModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, tagID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CustomerRepo) ListTags(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, keyword string, page, pageSize int) ([]model.CustomerTagModel, int64, error) {
	query := tx.WithContext(ctx).Model(&model.CustomerTagModel{}).Where("tenant_id = ? AND deleted_at IS NULL", tenantID)
	if keyword != "" {
		query = query.Where("name ILIKE ? OR description ILIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.CustomerTagModel
	err := query.Order("created_at DESC").Order("id ASC").Limit(pageSize).Offset(pagination.Offset(page, pageSize)).Find(&items).Error
	return items, total, err
}

func (r *CustomerRepo) UpdateTag(ctx context.Context, tx *gorm.DB, tenantID, tagID uuid.UUID, updates map[string]any) (int64, error) {
	result := tx.WithContext(ctx).Model(&model.CustomerTagModel{}).
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, tagID).Updates(updates)
	return result.RowsAffected, result.Error
}

func (r *CustomerRepo) SoftDeleteTag(ctx context.Context, tx *gorm.DB, tenantID, tagID uuid.UUID) (int64, error) {
	// Relations are removed explicitly because a soft-deleted tag does not fire FK cascades.
	if err := tx.WithContext(ctx).Where("tenant_id = ? AND tag_id = ?", tenantID, tagID).
		Delete(&model.CustomerTagRelationModel{}).Error; err != nil {
		return 0, err
	}
	result := tx.WithContext(ctx).Model(&model.CustomerTagModel{}).
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, tagID).
		Updates(map[string]any{"deleted_at": time.Now().UTC(), "updated_at": gorm.Expr("now()")})
	return result.RowsAffected, result.Error
}

func (r *CustomerRepo) ListCustomerTags(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) ([]model.CustomerTagModel, error) {
	var items []model.CustomerTagModel
	err := tx.WithContext(ctx).Table("customer_tags AS ct").
		Select("ct.*").
		Joins("JOIN customer_tag_relations AS ctr ON ctr.tenant_id = ct.tenant_id AND ctr.tag_id = ct.id").
		Joins("JOIN customers AS c ON c.tenant_id = ctr.tenant_id AND c.id = ctr.customer_id").
		Where("ct.tenant_id = ? AND ctr.customer_id = ? AND ct.deleted_at IS NULL AND c.deleted_at IS NULL", tenantID, customerID).
		Order("ct.name ASC").Order("ct.id ASC").Scan(&items).Error
	return items, err
}

func (r *CustomerRepo) AttachCustomerTags(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, tagIDs []uuid.UUID, actorID uuid.UUID) error {
	var count int64
	if err := tx.WithContext(ctx).Model(&model.CustomerTagModel{}).
		Where("tenant_id = ? AND deleted_at IS NULL AND id IN ?", tenantID, tagIDs).Count(&count).Error; err != nil {
		return err
	}
	if count != int64(len(tagIDs)) {
		return contract.CustomerErrTagNotFound
	}
	relations := make([]model.CustomerTagRelationModel, 0, len(tagIDs))
	for _, tagID := range tagIDs {
		relations = append(relations, model.CustomerTagRelationModel{
			ID: uuid.New(), TenantID: tenantID, CustomerID: customerID, TagID: tagID, CreatedBy: &actorID,
		})
	}
	return tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "customer_id"}, {Name: "tag_id"}},
		DoNothing: true,
	}).Create(&relations).Error
}

func (r *CustomerRepo) DetachCustomerTag(ctx context.Context, tx *gorm.DB, tenantID, customerID, tagID uuid.UUID) (int64, error) {
	result := tx.WithContext(ctx).Where("tenant_id = ? AND customer_id = ? AND tag_id = ?", tenantID, customerID, tagID).
		Delete(&model.CustomerTagRelationModel{})
	return result.RowsAffected, result.Error
}

func (r *CustomerRepo) WriteTagAudit(ctx context.Context, tx *gorm.DB, meta contract.CustomerAuditContext, tenantID, actorID, tagID uuid.UUID, action string, details any) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return tx.Exec(`INSERT INTO audit_logs
		(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id,
		 ip_address, user_agent, request_id, details)
		VALUES (?, ?, 'user', ?, ?, 'customer_tag', ?, NULLIF(?, '')::inet,
		        NULLIF(?, ''), NULLIF(?, ''), ?::jsonb)`,
		uuid.New(), tenantID, actorID, action, tagID,
		meta.ClientIP, meta.UserAgent, meta.RequestID, string(raw)).Error
}
