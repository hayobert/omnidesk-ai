// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/customer 定义的 CustomerRepo 接口。
package repo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// CustomerRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type CustomerRepo struct{}

// NewCustomerRepo 构造 customer 模块的 CustomerRepo。
func NewCustomerRepo() *CustomerRepo { return &CustomerRepo{} }

func (r *CustomerRepo) CreateCustomer(ctx context.Context, tx *gorm.DB, item *model.CustomerModel) error {
	return tx.WithContext(ctx).Create(item).Error
}

func (r *CustomerRepo) GetCustomer(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) (*model.CustomerModel, error) {
	var item model.CustomerModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CustomerRepo) ListCustomers(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, keyword string, page, pageSize int, sortBy, order string) ([]model.CustomerModel, int64, error) {
	query := tx.WithContext(ctx).Model(&model.CustomerModel{}).Where("tenant_id = ? AND deleted_at IS NULL", tenantID)
	if keyword != "" {
		pattern := "%" + keyword + "%"
		query = query.Where("(display_name ILIKE ? OR email::text ILIKE ? OR phone ILIKE ?)", pattern, pattern, pattern)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.CustomerModel
	err := query.Order(sortBy + " " + order).Order("id ASC").Limit(pageSize).Offset(pagination.Offset(page, pageSize)).Find(&items).Error
	return items, total, err
}

func (r *CustomerRepo) UpdateCustomer(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, updates map[string]any) (int64, error) {
	result := tx.WithContext(ctx).Model(&model.CustomerModel{}).Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID).Updates(updates)
	return result.RowsAffected, result.Error
}

func (r *CustomerRepo) SoftDeleteCustomer(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) (int64, error) {
	now := time.Now().UTC()
	result := tx.WithContext(ctx).Model(&model.CustomerModel{}).Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID).Updates(map[string]any{"deleted_at": now, "updated_at": now})
	return result.RowsAffected, result.Error
}

func (r *CustomerRepo) CustomerIdentities(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) ([]model.CustomerIdentityModel, error) {
	var items []model.CustomerIdentityModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND customer_id = ?", tenantID, customerID).Order("created_at ASC").Find(&items).Error
	return items, err
}

func (r *CustomerRepo) ListContacts(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) ([]model.CustomerContactModel, error) {
	var items []model.CustomerContactModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND customer_id = ? AND deleted_at IS NULL", tenantID, customerID).
		Order("is_primary DESC").Order("contact_type ASC").Order("created_at ASC").
		Find(&items).Error
	return items, err
}

func (r *CustomerRepo) CreateContact(ctx context.Context, tx *gorm.DB, item *model.CustomerContactModel) error {
	return tx.WithContext(ctx).Create(item).Error
}

func (r *CustomerRepo) GetContact(ctx context.Context, tx *gorm.DB, tenantID, customerID, contactID uuid.UUID) (*model.CustomerContactModel, error) {
	var item model.CustomerContactModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND customer_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID, contactID).
		First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CustomerRepo) CountPrimaryContacts(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, contactType string) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.CustomerContactModel{}).
		Where("tenant_id = ? AND customer_id = ? AND contact_type = ? AND is_primary = true AND deleted_at IS NULL",
			tenantID, customerID, contactType).Count(&count).Error
	return count, err
}

func (r *CustomerRepo) ClearPrimary(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, contactType string) error {
	return tx.WithContext(ctx).Model(&model.CustomerContactModel{}).
		Where("tenant_id = ? AND customer_id = ? AND contact_type = ? AND is_primary = true AND deleted_at IS NULL",
			tenantID, customerID, contactType).
		Updates(map[string]any{"is_primary": false, "updated_at": gorm.Expr("now()")}).Error
}

func (r *CustomerRepo) UpdateContact(ctx context.Context, tx *gorm.DB, tenantID, customerID, contactID uuid.UUID, updates map[string]any) (int64, error) {
	result := tx.WithContext(ctx).Model(&model.CustomerContactModel{}).
		Where("tenant_id = ? AND customer_id = ? AND id = ? AND deleted_at IS NULL",
			tenantID, customerID, contactID).
		Updates(updates)
	return result.RowsAffected, result.Error
}

func (r *CustomerRepo) SetPrimaryContact(ctx context.Context, tx *gorm.DB, tenantID, customerID, contactID uuid.UUID) (*model.CustomerContactModel, error) {
	if err := r.LockCustomer(ctx, tx, tenantID, customerID); err != nil {
		return nil, err
	}
	item, err := r.GetContact(ctx, tx, tenantID, customerID, contactID)
	if err != nil {
		return nil, err
	}
	if item == nil {
		return nil, gorm.ErrRecordNotFound
	}
	if err := r.ClearPrimary(ctx, tx, tenantID, customerID, item.ContactType); err != nil {
		return nil, err
	}
	if err := tx.WithContext(ctx).Model(&model.CustomerContactModel{}).
		Where("tenant_id = ? AND customer_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID, contactID).
		Updates(map[string]any{"is_primary": true, "updated_at": gorm.Expr("now()")}).Error; err != nil {
		return nil, err
	}
	return r.GetContact(ctx, tx, tenantID, customerID, contactID)
}

func (r *CustomerRepo) SoftDeleteContact(ctx context.Context, tx *gorm.DB, tenantID, customerID, contactID uuid.UUID) (int64, error) {
	result := tx.WithContext(ctx).Model(&model.CustomerContactModel{}).
		Where("tenant_id = ? AND customer_id = ? AND id = ? AND deleted_at IS NULL",
			tenantID, customerID, contactID).
		Updates(map[string]any{
			"is_primary": false, "deleted_at": gorm.Expr("now()"), "updated_at": gorm.Expr("now()"),
		})
	return result.RowsAffected, result.Error
}

func (r *CustomerRepo) LookupContacts(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, contactType, normalized string, limit int) ([]contract.CustomerCustomerContactLookupRow, error) {
	var rows []contract.CustomerCustomerContactLookupRow
	err := tx.WithContext(ctx).Table("customer_contacts AS cc").
		Select("cc.id AS contact_id, cc.customer_id, c.display_name, c.email, c.phone, cc.contact_type, cc.value, cc.is_primary, cc.is_verified").
		Joins("JOIN customers AS c ON c.tenant_id = cc.tenant_id AND c.id = cc.customer_id").
		Where("cc.tenant_id = ? AND cc.contact_type = ? AND cc.normalized_value = ? AND cc.deleted_at IS NULL AND c.deleted_at IS NULL",
			tenantID, contactType, normalized).
		Order("cc.is_primary DESC").Order("cc.created_at DESC").
		Limit(limit).Scan(&rows).Error
	return rows, err
}

func (r *CustomerRepo) LockCustomer(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) error {
	var item model.CustomerModel
	return tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID).
		First(&item).Error
}

// SoftDeletePrimaryContact 只软删除指定类型的主联系方式。
func (r *CustomerRepo) SoftDeletePrimaryContact(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, contactType string) error {
	return tx.WithContext(ctx).Model(&model.CustomerContactModel{}).
		Where("tenant_id = ? AND customer_id = ? AND contact_type = ? AND is_primary = true AND deleted_at IS NULL",
			tenantID, customerID, contactType).
		Updates(map[string]any{
			"is_primary": false,
			"deleted_at": gorm.Expr("now()"),
			"updated_at": gorm.Expr("now()"),
		}).Error
}

func (r *CustomerRepo) FindContactByNormalized(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, contactType, normalized string) (*model.CustomerContactModel, error) {
	var item model.CustomerContactModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND customer_id = ? AND contact_type = ? AND normalized_value = ? AND deleted_at IS NULL",
			tenantID, customerID, contactType, normalized).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CustomerRepo) CurrentPrimaryContact(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, contactType string) (*model.CustomerContactModel, error) {
	var item model.CustomerContactModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND customer_id = ? AND contact_type = ? AND is_primary = true AND deleted_at IS NULL",
			tenantID, customerID, contactType).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CustomerRepo) MarkContactPrimary(ctx context.Context, tx *gorm.DB, tenantID, customerID, contactID uuid.UUID) error {
	return tx.WithContext(ctx).Model(&model.CustomerContactModel{}).
		Where("tenant_id = ? AND customer_id = ? AND id = ?", tenantID, customerID, contactID).
		Updates(map[string]any{"is_primary": true, "updated_at": gorm.Expr("now()")}).Error
}

func (r *CustomerRepo) UpdatePrimaryContactValue(ctx context.Context, tx *gorm.DB, tenantID, customerID, contactID uuid.UUID, display, normalized string) error {
	return tx.WithContext(ctx).Model(&model.CustomerContactModel{}).
		Where("tenant_id = ? AND customer_id = ? AND id = ?", tenantID, customerID, contactID).
		Updates(map[string]any{
			"value": display, "normalized_value": normalized,
			"is_verified": false, "verified_at": nil,
			"updated_at": gorm.Expr("now()"),
		}).Error
}

// SyncCustomerLegacyField mirrors the selected primary contact back to the
// legacy customers.email / phone columns retained for backward compatibility.
func (r *CustomerRepo) SyncCustomerLegacyField(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, contactType string, value *string) error {
	column := ""
	switch contactType {
	case "email":
		column = "email"
	case "phone":
		column = "phone"
	default:
		return fmt.Errorf("%w: only email and phone can be mirrored", contract.CustomerErrInvalidContact)
	}
	return tx.WithContext(ctx).Model(&model.CustomerModel{}).
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID).
		Updates(map[string]any{column: value, "updated_at": gorm.Expr("now()")}).Error
}

func (r *CustomerRepo) WriteCustomerAudit(ctx context.Context, tx *gorm.DB, meta contract.CustomerAuditContext, tenantID, actorID, customerID uuid.UUID, action string, details any) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return tx.Exec(`INSERT INTO audit_logs
		(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id, ip_address, user_agent, request_id, details)
		VALUES (?, ?, 'user', ?, ?, 'customer', ?, NULLIF(?, '')::inet, NULLIF(?, ''), NULLIF(?, ''), ?::jsonb)`,
		uuid.New(), tenantID, actorID, action, customerID, meta.ClientIP, meta.UserAgent, meta.RequestID, string(raw)).Error
}

func (r *CustomerRepo) WriteContactAudit(ctx context.Context, tx *gorm.DB, meta contract.CustomerAuditContext, tenantID, actorID, customerID, contactID uuid.UUID, action string, details any) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return tx.Exec(`INSERT INTO audit_logs
		(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id,
		 ip_address, user_agent, request_id, details)
		VALUES (?, ?, 'user', ?, ?, 'customer_contact', ?, NULLIF(?, '')::inet,
		        NULLIF(?, ''), NULLIF(?, ''), ?::jsonb)`,
		uuid.New(), tenantID, actorID, action, contactID,
		meta.ClientIP, meta.UserAgent, meta.RequestID, string(raw)).Error
}
