// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// ---- merged from contact_service.go ----

var phoneAllowed = regexp.MustCompile(`^\+?[0-9]+$`)

func normalizeContactValue(contactType, value string) (string, string, error) {
	value = strings.TrimSpace(value)
	if value == "" || !utf8.ValidString(value) || utf8.RuneCountInString(value) > 320 {
		return "", "", fmt.Errorf("%w: value is required and must be at most 320 characters", contract.CustomerErrInvalidContact)
	}

	switch contactType {
	case "email":
		normalized, err := customerNormalizeEmail(&value)
		if err != nil || normalized == nil {
			return "", "", fmt.Errorf("%w: email is invalid", contract.CustomerErrInvalidContact)
		}
		return value, *normalized, nil
	case "phone":
		var b strings.Builder
		for _, r := range value {
			switch r {
			case ' ', '-', '(', ')', '.', '\t':
				continue
			default:
				b.WriteRune(r)
			}
		}
		normalized := b.String()
		if !phoneAllowed.MatchString(normalized) || len(strings.TrimPrefix(normalized, "+")) < 5 || len(strings.TrimPrefix(normalized, "+")) > 20 {
			return "", "", fmt.Errorf("%w: phone must contain 5 to 20 digits and an optional leading plus", contract.CustomerErrInvalidContact)
		}
		return value, normalized, nil
	case "other":
		return value, strings.ToLower(value), nil
	default:
		return "", "", fmt.Errorf("%w: contact_type must be email, phone or other", contract.CustomerErrInvalidContact)
	}
}

func normalizeContactLabel(value *string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	normalized, err := normalizeNullable(value, 64, "label")
	if err != nil {
		return nil, fmt.Errorf("%w: %v", contract.CustomerErrInvalidContact, err)
	}
	return normalized, nil
}

func normalizeContactMetadata(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 {
		return json.RawMessage(`{}`), nil
	}
	if len(raw) > 16*1024 {
		return nil, fmt.Errorf("%w: metadata exceeds 16 KB", contract.CustomerErrInvalidContact)
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil || value == nil {
		return nil, fmt.Errorf("%w: metadata must be a JSON object", contract.CustomerErrInvalidContact)
	}
	return json.Marshal(value)
}

func (l *CustomerLogic) BuildContactUpdate(contactType string, req contract.CustomerUpdateContactInput) (map[string]any, error) {
	updates := make(map[string]any)
	if req.Value != nil {
		value, normalized, err := normalizeContactValue(contactType, *req.Value)
		if err != nil {
			return nil, err
		}
		updates["value"] = value
		updates["normalized_value"] = normalized
	}
	if req.Label != nil {
		label, err := normalizeContactLabel(req.Label)
		if err != nil {
			return nil, err
		}
		updates["label"] = label
	}
	if req.Metadata != nil {
		metadata, err := normalizeContactMetadata(*req.Metadata)
		if err != nil {
			return nil, err
		}
		updates["metadata"] = metadata
	}
	if len(updates) == 0 {
		return nil, fmt.Errorf("%w: provide value, label or metadata to update", contract.CustomerErrInvalidContact)
	}
	updates["updated_at"] = gorm.Expr("now()")
	return updates, nil
}

func (l *CustomerLogic) ListContacts(customerID uuid.UUID) ([]model.CustomerContactModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.GetCustomer(l.ctx, tx, tenantID, customerID)
	if err != nil {
		return nil, customerDatabaseError("could not get customer", err)
	}
	if item == nil {
		return nil, customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
	}
	items, err := l.repo.ListContacts(l.ctx, tx, tenantID, customerID)
	if err != nil {
		return nil, customerDatabaseError("could not list customer contacts", err)
	}
	return items, nil
}

func (l *CustomerLogic) CreateContact(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID uuid.UUID, req contract.CustomerCreateContactInput) (model.CustomerContactModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := l.repo.LockCustomer(l.ctx, tx, tenantID, customerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.CustomerContactModel{}, customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
		}
		return model.CustomerContactModel{}, customerDatabaseError("could not create customer contact", err)
	}
	value, normalized, err := normalizeContactValue(req.ContactType, req.Value)
	if err != nil {
		return model.CustomerContactModel{}, validationError(err)
	}
	label, err := normalizeContactLabel(req.Label)
	if err != nil {
		return model.CustomerContactModel{}, validationError(err)
	}
	metadata, err := normalizeContactMetadata(req.Metadata)
	if err != nil {
		return model.CustomerContactModel{}, validationError(err)
	}

	count, err := l.repo.CountPrimaryContacts(l.ctx, tx, tenantID, customerID, req.ContactType)
	if err != nil {
		return model.CustomerContactModel{}, customerDatabaseError("could not create customer contact", err)
	}
	isPrimary := req.IsPrimary || count == 0
	if isPrimary {
		if err := l.repo.ClearPrimary(l.ctx, tx, tenantID, customerID, req.ContactType); err != nil {
			return model.CustomerContactModel{}, customerDatabaseError("could not create customer contact", err)
		}
	}

	item := model.CustomerContactModel{
		ID: uuid.New(), TenantID: tenantID, CustomerID: customerID,
		ContactType: req.ContactType, Value: value, NormalizedValue: normalized,
		Label: label, IsPrimary: isPrimary, IsVerified: false, Metadata: metadata,
	}
	if err := l.repo.CreateContact(l.ctx, tx, &item); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return model.CustomerContactModel{}, customerAppError(apperrors.CodeContactAlreadyExists, "this contact already exists for the customer", http.StatusConflict)
		}
		return model.CustomerContactModel{}, customerDatabaseError("could not create customer contact", err)
	}
	if item.IsPrimary && (item.ContactType == "email" || item.ContactType == "phone") {
		if err := l.repo.SyncCustomerLegacyField(l.ctx, tx, tenantID, customerID, item.ContactType, &item.Value); err != nil {
			return model.CustomerContactModel{}, syncError(apperrors.CodeCustomerSyncFailed, "could not synchronize customer primary contact", err)
		}
	}
	if err := l.repo.WriteContactAudit(l.ctx, tx, meta, tenantID, actorID, customerID, item.ID,
		"customer.contact.created", map[string]any{"contact_type": item.ContactType, "is_primary": item.IsPrimary}); err != nil {
		return model.CustomerContactModel{}, auditError("could not write contact audit record", err)
	}
	return item, nil
}

func contactUpdateFieldNames(updates map[string]any) []string {
	fields := make([]string, 0, len(updates))
	for field := range updates {
		if field != "updated_at" {
			fields = append(fields, field)
		}
	}
	return fields
}

func (l *CustomerLogic) UpdateContact(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID, contactID uuid.UUID, req contract.CustomerUpdateContactInput) (model.CustomerContactModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := l.repo.LockCustomer(l.ctx, tx, tenantID, customerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.CustomerContactModel{}, customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
		}
		return model.CustomerContactModel{}, customerDatabaseError("could not lock customer", err)
	}
	current, err := l.repo.GetContact(l.ctx, tx, tenantID, customerID, contactID)
	if err != nil {
		return model.CustomerContactModel{}, customerDatabaseError("could not get customer contact", err)
	}
	if current == nil {
		return model.CustomerContactModel{}, customerAppError(apperrors.CodeContactNotFound, "customer contact was not found", http.StatusNotFound)
	}
	updates, err := l.BuildContactUpdate(current.ContactType, req)
	if err != nil {
		return model.CustomerContactModel{}, validationError(err)
	}
	rows, err := l.repo.UpdateContact(l.ctx, tx, tenantID, customerID, contactID, updates)
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return model.CustomerContactModel{}, customerAppError(apperrors.CodeContactAlreadyExists, "this contact already exists for the customer", http.StatusConflict)
		}
		return model.CustomerContactModel{}, customerDatabaseError("could not update customer contact", err)
	}
	if rows == 0 {
		return model.CustomerContactModel{}, customerAppError(apperrors.CodeContactNotFound, "customer contact was not found", http.StatusNotFound)
	}
	item, err := l.repo.GetContact(l.ctx, tx, tenantID, customerID, contactID)
	if err != nil || item == nil {
		return model.CustomerContactModel{}, customerDatabaseError("could not reload customer contact", err)
	}
	if current.IsPrimary && (item.ContactType == "email" || item.ContactType == "phone") {
		if err := l.repo.SyncCustomerLegacyField(l.ctx, tx, tenantID, customerID, item.ContactType, &item.Value); err != nil {
			return model.CustomerContactModel{}, syncError(apperrors.CodeCustomerSyncFailed, "could not synchronize customer primary contact", err)
		}
	}
	if err := l.repo.WriteContactAudit(l.ctx, tx, meta, tenantID, actorID, customerID, item.ID,
		"customer.contact.updated", map[string]any{"fields": contactUpdateFieldNames(updates)}); err != nil {
		return model.CustomerContactModel{}, auditError("could not write contact audit record", err)
	}
	return *item, nil
}

func (l *CustomerLogic) SetPrimaryContact(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID, contactID uuid.UUID) (model.CustomerContactModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.SetPrimaryContact(l.ctx, tx, tenantID, customerID, contactID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return model.CustomerContactModel{}, customerAppError(apperrors.CodeContactNotFound, "customer contact was not found", http.StatusNotFound)
		}
		return model.CustomerContactModel{}, customerDatabaseError("could not set primary customer contact", err)
	}
	if item == nil {
		return model.CustomerContactModel{}, customerAppError(apperrors.CodeContactNotFound, "customer contact was not found", http.StatusNotFound)
	}
	if item.ContactType == "email" || item.ContactType == "phone" {
		if err := l.repo.SyncCustomerLegacyField(l.ctx, tx, tenantID, customerID, item.ContactType, &item.Value); err != nil {
			return model.CustomerContactModel{}, syncError(apperrors.CodeCustomerSyncFailed, "could not synchronize customer primary contact", err)
		}
	}
	if err := l.repo.WriteContactAudit(l.ctx, tx, meta, tenantID, actorID, customerID, item.ID,
		"customer.contact.primary_set", map[string]any{"contact_type": item.ContactType}); err != nil {
		return model.CustomerContactModel{}, auditError("could not write contact audit record", err)
	}
	return *item, nil
}

func (l *CustomerLogic) DeleteContact(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID, contactID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := l.repo.LockCustomer(l.ctx, tx, tenantID, customerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
		}
		return customerDatabaseError("could not lock customer", err)
	}
	current, err := l.repo.GetContact(l.ctx, tx, tenantID, customerID, contactID)
	if err != nil {
		return customerDatabaseError("could not get customer contact", err)
	}
	if current == nil {
		return customerAppError(apperrors.CodeContactNotFound, "customer contact was not found", http.StatusNotFound)
	}
	rows, err := l.repo.SoftDeleteContact(l.ctx, tx, tenantID, customerID, contactID)
	if err != nil {
		return customerDatabaseError("could not delete customer contact", err)
	}
	if rows == 0 {
		return customerAppError(apperrors.CodeContactNotFound, "customer contact was not found", http.StatusNotFound)
	}
	if current.IsPrimary && (current.ContactType == "email" || current.ContactType == "phone") {
		if err := l.repo.SyncCustomerLegacyField(l.ctx, tx, tenantID, customerID, current.ContactType, nil); err != nil {
			return syncError(apperrors.CodeCustomerSyncFailed, "could not synchronize customer primary contact", err)
		}
	}
	if err := l.repo.WriteContactAudit(l.ctx, tx, meta, tenantID, actorID, customerID, contactID,
		"customer.contact.deleted", map[string]any{"soft_delete": true}); err != nil {
		return auditError("could not write contact audit record", err)
	}
	return nil
}

func (l *CustomerLogic) LookupContacts(contactType, value string) ([]contract.CustomerCustomerContactLookupRow, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if contactType != "email" && contactType != "phone" {
		return nil, customerAppError(apperrors.CodeInvalidContactType, "type must be email or phone", http.StatusBadRequest)
	}
	_, normalized, err := normalizeContactValue(contactType, value)
	if err != nil {
		return nil, validationError(err)
	}
	rows, err := l.repo.LookupContacts(l.ctx, tx, tenantID, contactType, normalized, 20)
	if err != nil {
		return nil, customerDatabaseError("could not lookup customer contact", err)
	}
	return rows, nil
}

// SyncLegacyPrimaryContact keeps the legacy customers.email / phone columns
// synchronized with the primary contact during customer CRUD operations.
func (l *CustomerLogic) SyncLegacyPrimaryContact(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, contactType string, raw *string) error {
	if err := l.repo.LockCustomer(ctx, tx, tenantID, customerID); err != nil {
		return err
	}

	if raw == nil || strings.TrimSpace(*raw) == "" {
		return l.repo.SoftDeletePrimaryContact(ctx, tx, tenantID, customerID, contactType)
	}

	displayValue, normalizedValue, err := normalizeContactValue(contactType, *raw)
	if err != nil {
		return err
	}

	matching, err := l.repo.FindContactByNormalized(ctx, tx, tenantID, customerID, contactType, normalizedValue)
	if err != nil {
		return err
	}
	if matching != nil {
		if err := l.repo.ClearPrimary(ctx, tx, tenantID, customerID, contactType); err != nil {
			return err
		}
		return l.repo.MarkContactPrimary(ctx, tx, tenantID, customerID, matching.ID)
	}

	current, err := l.repo.CurrentPrimaryContact(ctx, tx, tenantID, customerID, contactType)
	if err != nil {
		return err
	}
	if current != nil {
		return l.repo.UpdatePrimaryContactValue(ctx, tx, tenantID, customerID, current.ID, displayValue, normalizedValue)
	}

	primaryLabel := "primary"
	item := model.CustomerContactModel{
		ID: uuid.New(), TenantID: tenantID, CustomerID: customerID,
		ContactType: contactType, Value: displayValue, NormalizedValue: normalizedValue,
		Label: &primaryLabel, IsPrimary: true, IsVerified: false,
		Metadata: json.RawMessage(`{"source":"legacy_customer_field"}`),
	}
	return l.repo.CreateContact(ctx, tx, &item)
}
