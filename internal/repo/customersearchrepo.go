package repo

import (
	"context"
	"fmt"
	"strings"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

func (r *CustomerRepo) SearchCustomers(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, filters contract.CustomerCustomerSearchFilters) ([]model.CustomerModel, int64, error) {
	query := tx.WithContext(ctx).Model(&model.CustomerModel{}).
		Where("customers.tenant_id = ? AND customers.deleted_at IS NULL", tenantID)

	if filters.Keyword != "" {
		pattern := "%" + filters.Keyword + "%"
		query = query.Where(`(
			customers.display_name ILIKE ? OR
			customers.email::text ILIKE ? OR
			customers.phone ILIKE ? OR
			EXISTS (
				SELECT 1 FROM customer_contacts cc
				WHERE cc.tenant_id = customers.tenant_id
				  AND cc.customer_id = customers.id
				  AND cc.deleted_at IS NULL
				  AND (cc.value ILIKE ? OR cc.normalized_value ILIKE ?)
			) OR
			EXISTS (
				SELECT 1 FROM customer_identities ci
				WHERE ci.tenant_id = customers.tenant_id
				  AND ci.customer_id = customers.id
				  AND ci.external_id ILIKE ?
			)
		)`, pattern, pattern, pattern, pattern, pattern, pattern)
	}

	if filters.Email != "" {
		pattern := "%" + filters.Email + "%"
		query = query.Where(`(
			COALESCE(customers.email::text, '') ILIKE ? OR
			EXISTS (
				SELECT 1 FROM customer_contacts cc
				WHERE cc.tenant_id = customers.tenant_id
				  AND cc.customer_id = customers.id
				  AND cc.contact_type = 'email'
				  AND cc.deleted_at IS NULL
				  AND (cc.value ILIKE ? OR cc.normalized_value ILIKE ?)
			)
		)`, pattern, pattern, pattern)
	}

	if filters.Phone != "" {
		normalized := normalizePhoneSearch(filters.Phone)
		if normalized == "" {
			return nil, 0, fmt.Errorf("%w: phone must contain digits", contract.CustomerErrInvalidCustomerSearch)
		}
		pattern := "%" + normalized + "%"
		query = query.Where(`(
			regexp_replace(COALESCE(customers.phone, ''), '[^0-9]', '', 'g') LIKE ? OR
			EXISTS (
				SELECT 1 FROM customer_contacts cc
				WHERE cc.tenant_id = customers.tenant_id
				  AND cc.customer_id = customers.id
				  AND cc.contact_type = 'phone'
				  AND cc.deleted_at IS NULL
				  AND regexp_replace(cc.normalized_value, '[^0-9]', '', 'g') LIKE ?
			)
		)`, pattern, pattern)
	}

	if filters.ExternalID != "" {
		pattern := "%" + filters.ExternalID + "%"
		query = query.Where(`EXISTS (
			SELECT 1 FROM customer_identities ci
			WHERE ci.tenant_id = customers.tenant_id
			  AND ci.customer_id = customers.id
			  AND ci.external_id ILIKE ?
		)`, pattern)
	}

	if filters.ChannelID != nil {
		query = query.Where(`EXISTS (
			SELECT 1 FROM customer_identities ci
			WHERE ci.tenant_id = customers.tenant_id
			  AND ci.customer_id = customers.id
			  AND ci.channel_id = ?
		)`, *filters.ChannelID)
	}

	if len(filters.TagIDs) > 0 {
		if filters.TagMatch == "all" {
			query = query.Where(`(
				SELECT COUNT(DISTINCT ctr.tag_id)
				FROM customer_tag_relations ctr
				JOIN customer_tags ct
				  ON ct.tenant_id = ctr.tenant_id AND ct.id = ctr.tag_id
				WHERE ctr.tenant_id = customers.tenant_id
				  AND ctr.customer_id = customers.id
				  AND ct.deleted_at IS NULL
				  AND ctr.tag_id IN ?
			) = ?`, filters.TagIDs, len(filters.TagIDs))
		} else {
			query = query.Where(`EXISTS (
				SELECT 1 FROM customer_tag_relations ctr
				JOIN customer_tags ct
				  ON ct.tenant_id = ctr.tenant_id AND ct.id = ctr.tag_id
				WHERE ctr.tenant_id = customers.tenant_id
				  AND ctr.customer_id = customers.id
				  AND ct.deleted_at IS NULL
				  AND ctr.tag_id IN ?
			)`, filters.TagIDs)
		}
	}

	if filters.HasEmail != nil {
		exists := `(
			customers.email IS NOT NULL AND length(trim(customers.email::text)) > 0
			OR EXISTS (
				SELECT 1 FROM customer_contacts cc
				WHERE cc.tenant_id = customers.tenant_id AND cc.customer_id = customers.id
				  AND cc.contact_type = 'email' AND cc.deleted_at IS NULL
			)
		)`
		if !*filters.HasEmail {
			exists = "NOT " + exists
		}
		query = query.Where(exists)
	}
	if filters.HasPhone != nil {
		exists := `(
			customers.phone IS NOT NULL AND length(trim(customers.phone)) > 0
			OR EXISTS (
				SELECT 1 FROM customer_contacts cc
				WHERE cc.tenant_id = customers.tenant_id AND cc.customer_id = customers.id
				  AND cc.contact_type = 'phone' AND cc.deleted_at IS NULL
			)
		)`
		if !*filters.HasPhone {
			exists = "NOT " + exists
		}
		query = query.Where(exists)
	}
	if filters.CreatedFrom != nil {
		query = query.Where("customers.created_at >= ?", *filters.CreatedFrom)
	}
	if filters.CreatedTo != nil {
		query = query.Where("customers.created_at <= ?", *filters.CreatedTo)
	}
	if filters.UpdatedFrom != nil {
		query = query.Where("customers.updated_at >= ?", *filters.UpdatedFrom)
	}
	if filters.UpdatedTo != nil {
		query = query.Where("customers.updated_at <= ?", *filters.UpdatedTo)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	columns := map[string]string{
		"created_at":   "customers.created_at",
		"updated_at":   "customers.updated_at",
		"display_name": "customers.display_name",
		"email":        "customers.email",
	}
	column := columns[filters.SortBy]
	if column == "" {
		column = "customers.created_at"
	}
	order := strings.ToUpper(filters.Order)
	if order != "ASC" {
		order = "DESC"
	}

	var items []model.CustomerModel
	err := query.Order(column + " " + order + " NULLS LAST").
		Order("customers.id ASC").
		Limit(filters.PageSize).
		Offset(pagination.Offset(filters.Page, filters.PageSize)).
		Find(&items).Error
	return items, total, err
}

func normalizePhoneSearch(value string) string {
	var b strings.Builder
	for _, r := range value {
		if r >= '0' && r <= '9' {
			b.WriteRune(r)
		}
	}
	return b.String()
}
