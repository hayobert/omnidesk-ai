// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
)

func (l *CustomerLogic) ParseSearchFilters(values url.Values) (contract.CustomerCustomerSearchFilters, error) {
	filters, err := parseCustomerSearchFilters(values)
	if err != nil {
		return filters, apperrors.Wrap(apperrors.CodeInvalidSearchFilters, err.Error(), http.StatusBadRequest, err)
	}
	return filters, nil
}

func (l *CustomerLogic) Search(filters contract.CustomerCustomerSearchFilters) ([]model.CustomerModel, int64, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	items, total, err := l.repo.SearchCustomers(l.ctx, tx, tenantID, filters)
	if err != nil {
		if errors.Is(err, contract.CustomerErrInvalidCustomerSearch) {
			return nil, 0, apperrors.Wrap(apperrors.CodeInvalidSearchFilters, err.Error(), http.StatusBadRequest, err)
		}
		return nil, 0, customerDatabaseError("could not search customers", err)
	}
	return items, total, nil
}

func (l *CustomerLogic) Create(actorID uuid.UUID, meta contract.CustomerAuditContext, req contract.CustomerCreateCustomerInput) (model.CustomerModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	name, err := normalizeNullable(req.DisplayName, 128, "display_name")
	if err != nil {
		return model.CustomerModel{}, validationError(err)
	}
	email, err := customerNormalizeEmail(req.Email)
	if err != nil {
		return model.CustomerModel{}, validationError(err)
	}
	phone, err := normalizePhone(req.Phone)
	if err != nil {
		return model.CustomerModel{}, validationError(err)
	}
	metadata, err := normalizeMetadata(req.Metadata)
	if err != nil {
		return model.CustomerModel{}, validationError(err)
	}
	if name == nil && email == nil && phone == nil {
		return model.CustomerModel{}, validationError(fmt.Errorf("%w: at least one of display_name, email or phone is required", contract.CustomerErrInvalidInput))
	}
	item := model.CustomerModel{ID: uuid.New(), TenantID: tenantID, DisplayName: name, Email: email, Phone: phone, Metadata: metadata}
	if err := l.repo.CreateCustomer(l.ctx, tx, &item); err != nil {
		return model.CustomerModel{}, customerDatabaseError("could not create customer", err)
	}
	if email != nil {
		if err := l.SyncLegacyPrimaryContact(l.ctx, tx, tenantID, item.ID, "email", email); err != nil {
			return model.CustomerModel{}, customerDatabaseError("could not create customer", err)
		}
	}
	if phone != nil {
		if err := l.SyncLegacyPrimaryContact(l.ctx, tx, tenantID, item.ID, "phone", phone); err != nil {
			return model.CustomerModel{}, customerDatabaseError("could not create customer", err)
		}
	}
	if err := l.repo.WriteCustomerAudit(l.ctx, tx, meta, tenantID, actorID, item.ID, "customer.created",
		map[string]any{"fields": []string{"display_name", "email", "phone", "metadata"}}); err != nil {
		return model.CustomerModel{}, auditError("could not write customer audit record", err)
	}
	return item, nil
}

// ---- merged from search_filter.go ----

func parseCustomerSearchFilters(values url.Values) (contract.CustomerCustomerSearchFilters, error) {
	f := contract.CustomerCustomerSearchFilters{
		Keyword:    strings.TrimSpace(values.Get("keyword")),
		Email:      strings.TrimSpace(values.Get("email")),
		Phone:      strings.TrimSpace(values.Get("phone")),
		ExternalID: strings.TrimSpace(values.Get("external_id")),
		TagMatch:   strings.ToLower(strings.TrimSpace(values.Get("tag_match"))),
		SortBy:     strings.ToLower(strings.TrimSpace(values.Get("sort_by"))),
		Order:      strings.ToLower(strings.TrimSpace(values.Get("order"))),
		Page:       1,
		PageSize:   pagination.DefaultPageSize,
	}
	if f.SortBy == "" {
		f.SortBy = "created_at"
	}
	if f.Order == "" {
		f.Order = "desc"
	}
	if raw := strings.TrimSpace(values.Get("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > 100000 {
			return f, fmt.Errorf("%w: page must be between 1 and 100000", contract.CustomerErrInvalidCustomerSearch)
		}
		f.Page = v
	}
	if raw := strings.TrimSpace(values.Get("page_size")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > pagination.MaxPageSize {
			return f, fmt.Errorf("%w: page_size must be between 1 and 100", contract.CustomerErrInvalidCustomerSearch)
		}
		f.PageSize = v
	}
	for name, value := range map[string]string{
		"keyword": f.Keyword, "email": f.Email, "phone": f.Phone, "external_id": f.ExternalID,
	} {
		max := 255
		if name == "keyword" {
			max = 128
		}
		if name == "email" {
			max = 320
		}
		if name == "phone" {
			max = 64
		}
		if !utf8.ValidString(value) || utf8.RuneCountInString(value) > max {
			return f, fmt.Errorf("%w: %s is too long or invalid UTF-8", contract.CustomerErrInvalidCustomerSearch, name)
		}
	}
	if strings.ContainsAny(f.Keyword+f.Email+f.Phone+f.ExternalID, "\x00") {
		return f, fmt.Errorf("%w: search values contain invalid characters", contract.CustomerErrInvalidCustomerSearch)
	}
	if raw := strings.TrimSpace(values.Get("channel_id")); raw != "" {
		id, err := uuid.Parse(raw)
		if err != nil {
			return f, fmt.Errorf("%w: channel_id must be a UUID", contract.CustomerErrInvalidCustomerSearch)
		}
		f.ChannelID = &id
	}
	if raw := strings.TrimSpace(values.Get("tag_ids")); raw != "" {
		parts := strings.Split(raw, ",")
		if len(parts) > 20 {
			return f, fmt.Errorf("%w: at most 20 tag_ids are allowed", contract.CustomerErrInvalidCustomerSearch)
		}
		seen := make(map[uuid.UUID]struct{}, len(parts))
		for _, part := range parts {
			id, err := uuid.Parse(strings.TrimSpace(part))
			if err != nil || id == uuid.Nil {
				return f, fmt.Errorf("%w: tag_ids must be comma-separated UUIDs", contract.CustomerErrInvalidCustomerSearch)
			}
			if _, ok := seen[id]; !ok {
				seen[id] = struct{}{}
				f.TagIDs = append(f.TagIDs, id)
			}
		}
	}
	if f.TagMatch == "" {
		f.TagMatch = "any"
	}
	if f.TagMatch != "any" && f.TagMatch != "all" {
		return f, fmt.Errorf("%w: tag_match must be any or all", contract.CustomerErrInvalidCustomerSearch)
	}
	if len(f.TagIDs) == 0 && values.Get("tag_match") != "" {
		return f, fmt.Errorf("%w: tag_match requires tag_ids", contract.CustomerErrInvalidCustomerSearch)
	}
	if raw := strings.TrimSpace(values.Get("has_email")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return f, fmt.Errorf("%w: has_email must be true or false", contract.CustomerErrInvalidCustomerSearch)
		}
		f.HasEmail = &v
	}
	if raw := strings.TrimSpace(values.Get("has_phone")); raw != "" {
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return f, fmt.Errorf("%w: has_phone must be true or false", contract.CustomerErrInvalidCustomerSearch)
		}
		f.HasPhone = &v
	}
	var err error
	if f.CreatedFrom, err = parseOptionalTime(values.Get("created_from")); err != nil {
		return f, fmt.Errorf("%w: created_from must be RFC3339", contract.CustomerErrInvalidCustomerSearch)
	}
	if f.CreatedTo, err = parseOptionalTime(values.Get("created_to")); err != nil {
		return f, fmt.Errorf("%w: created_to must be RFC3339", contract.CustomerErrInvalidCustomerSearch)
	}
	if f.UpdatedFrom, err = parseOptionalTime(values.Get("updated_from")); err != nil {
		return f, fmt.Errorf("%w: updated_from must be RFC3339", contract.CustomerErrInvalidCustomerSearch)
	}
	if f.UpdatedTo, err = parseOptionalTime(values.Get("updated_to")); err != nil {
		return f, fmt.Errorf("%w: updated_to must be RFC3339", contract.CustomerErrInvalidCustomerSearch)
	}
	if f.CreatedFrom != nil && f.CreatedTo != nil && f.CreatedFrom.After(*f.CreatedTo) {
		return f, fmt.Errorf("%w: created_from must not be after created_to", contract.CustomerErrInvalidCustomerSearch)
	}
	if f.UpdatedFrom != nil && f.UpdatedTo != nil && f.UpdatedFrom.After(*f.UpdatedTo) {
		return f, fmt.Errorf("%w: updated_from must not be after updated_to", contract.CustomerErrInvalidCustomerSearch)
	}
	if f.SortBy != "created_at" && f.SortBy != "updated_at" && f.SortBy != "display_name" && f.SortBy != "email" {
		return f, fmt.Errorf("%w: sort_by must be created_at, updated_at, display_name or email", contract.CustomerErrInvalidCustomerSearch)
	}
	if f.Order != "asc" && f.Order != "desc" {
		return f, fmt.Errorf("%w: order must be asc or desc", contract.CustomerErrInvalidCustomerSearch)
	}
	return f, nil
}

func parseOptionalTime(raw string) (*time.Time, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return nil, nil
	}
	value, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, err
	}
	value = value.UTC()
	return &value, nil
}
