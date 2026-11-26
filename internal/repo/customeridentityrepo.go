package repo

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

func (r *CustomerRepo) CustomerExists(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) error {
	var item model.CustomerModel
	return tx.WithContext(ctx).Select("id").
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID).
		First(&item).Error
}

func (r *CustomerRepo) ActiveChannel(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID) (*model.ChannelModel, error) {
	var item model.ChannelModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND status = 'active'", tenantID, channelID).
		First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CustomerRepo) ListIdentities(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) ([]contract.CustomerCustomerIdentityListRow, error) {
	var items []contract.CustomerCustomerIdentityListRow
	err := tx.WithContext(ctx).Table("customer_identities AS ci").
		Select("ci.id, ci.tenant_id, ci.customer_id, ci.channel_id, ci.external_id, ci.created_at, ch.name AS channel_name, ch.type AS channel_type").
		Joins("JOIN channels AS ch ON ch.tenant_id = ci.tenant_id AND ch.id = ci.channel_id").
		Where("ci.tenant_id = ? AND ci.customer_id = ?", tenantID, customerID).
		Order("ci.created_at ASC").Order("ci.id ASC").Scan(&items).Error
	return items, err
}

func (r *CustomerRepo) FindIdentityByExternalID(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID, externalID string) (*model.CustomerIdentityModel, error) {
	var item model.CustomerIdentityModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND channel_id = ? AND external_id = ?", tenantID, channelID, externalID).
		First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// AttachIdentity is idempotent for an identity already linked to the same customer.
// A conflicting identity owned by another customer is reported to the caller.
func (r *CustomerRepo) AttachIdentity(ctx context.Context, tx *gorm.DB, item *model.CustomerIdentityModel) (bool, error) {
	result := tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{
			{Name: "tenant_id"}, {Name: "channel_id"}, {Name: "external_id"},
		},
		DoNothing: true,
	}).Create(item)
	if result.Error != nil {
		return false, result.Error
	}
	if result.RowsAffected == 1 {
		return true, nil
	}

	existing, err := r.FindIdentityByExternalID(ctx, tx, item.TenantID, item.ChannelID, item.ExternalID)
	if err != nil {
		return false, err
	}
	if existing == nil {
		return false, gorm.ErrRecordNotFound
	}
	if existing.CustomerID != item.CustomerID {
		return false, contract.CustomerErrCustomerIdentityLinkedElsewhere
	}
	*item = *existing
	return false, nil
}

func (r *CustomerRepo) DeleteIdentity(ctx context.Context, tx *gorm.DB, tenantID, customerID, identityID uuid.UUID) (int64, error) {
	result := tx.WithContext(ctx).
		Where("tenant_id = ? AND customer_id = ? AND id = ?", tenantID, customerID, identityID).
		Delete(&model.CustomerIdentityModel{})
	return result.RowsAffected, result.Error
}

func (r *CustomerRepo) ResolveIdentity(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID, externalID string) (*contract.CustomerCustomerIdentityResolvedRow, error) {
	var row contract.CustomerCustomerIdentityResolvedRow
	err := tx.WithContext(ctx).Table("customer_identities AS ci").
		Select("ci.id, ci.tenant_id, ci.customer_id, ci.channel_id, ci.external_id, ci.created_at, ch.name AS channel_name, ch.type AS channel_type, c.display_name, c.email, c.phone").
		Joins("JOIN channels AS ch ON ch.tenant_id = ci.tenant_id AND ch.id = ci.channel_id").
		Joins("JOIN customers AS c ON c.tenant_id = ci.tenant_id AND c.id = ci.customer_id").
		Where("ci.tenant_id = ? AND ci.channel_id = ? AND ci.external_id = ? AND c.deleted_at IS NULL",
			tenantID, channelID, externalID).
		First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *CustomerRepo) WriteIdentityAudit(ctx context.Context, tx *gorm.DB, meta contract.CustomerAuditContext, tenantID, actorID, identityID uuid.UUID, action string, details any) error {
	raw, err := json.Marshal(details)
	if err != nil {
		return err
	}
	return tx.Exec(`INSERT INTO audit_logs
		(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id,
		 ip_address, user_agent, request_id, details)
		VALUES (?, ?, 'user', ?, ?, 'customer_identity', ?, NULLIF(?, '')::inet,
		        NULLIF(?, ''), NULLIF(?, ''), ?::jsonb)`,
		uuid.New(), tenantID, actorID, action, identityID,
		meta.ClientIP, meta.UserAgent, meta.RequestID, string(raw)).Error
}
