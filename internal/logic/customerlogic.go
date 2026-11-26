// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"regexp"
	"sort"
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
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

// CustomerLogic 实现 customer 模块的业务逻辑。
type CustomerLogic struct {
	ctx  context.Context
	repo *repo.CustomerRepo
}

// NewCustomerLogic 构造每请求一份的 CustomerLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewCustomerLogic(ctx context.Context) *CustomerLogic {
	return &CustomerLogic{ctx: ctx, repo: repo.NewCustomerRepo()}
}

// 保持历史 API 的 code / message / status。
func validationError(err error) error {
	return apperrors.Wrap(apperrors.CodeValidation, err.Error(), http.StatusBadRequest, err)
}

func customerDatabaseError(message string, err error) error {
	return apperrors.Wrap(apperrors.CodeDatabase, message, http.StatusInternalServerError, err)
}

func auditError(message string, err error) error {
	return apperrors.Wrap(apperrors.CodeAuditWriteFailed, message, http.StatusInternalServerError, err)
}

func syncError(code, message string, err error) error {
	return apperrors.Wrap(code, message, http.StatusInternalServerError, err)
}

func customerAppError(code, message string, status int) error {
	return apperrors.New(code, message, status)
}

func normalizeNullable(value *string, max int, field string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	v := strings.TrimSpace(*value)
	if v == "" {
		return nil, nil
	}
	if !utf8.ValidString(v) || utf8.RuneCountInString(v) > max {
		return nil, fmt.Errorf("%w: %s is too long or invalid UTF-8", contract.CustomerErrInvalidInput, field)
	}
	return &v, nil
}

func customerNormalizeEmail(value *string) (*string, error) {
	v, err := normalizeNullable(value, 254, "email")
	if err != nil || v == nil {
		return v, err
	}
	parsed, err := mail.ParseAddress(*v)
	if err != nil || parsed.Address != *v {
		return nil, fmt.Errorf("%w: email is invalid", contract.CustomerErrInvalidInput)
	}
	normalized := strings.ToLower(*v)
	return &normalized, nil
}

func normalizePhone(value *string) (*string, error) {
	v, err := normalizeNullable(value, 32, "phone")
	if err != nil || v == nil {
		return v, err
	}
	display, _, err := normalizeContactValue("phone", *v)
	if err != nil {
		return nil, fmt.Errorf("%w: phone is invalid", contract.CustomerErrInvalidInput)
	}
	return &display, nil
}

func normalizeMetadata(raw json.RawMessage) (json.RawMessage, error) {
	if len(raw) == 0 {
		return json.RawMessage(`{}`), nil
	}
	if len(raw) > 16*1024 {
		return nil, fmt.Errorf("%w: metadata exceeds 16 KB", contract.CustomerErrInvalidInput)
	}
	var value map[string]any
	if err := json.Unmarshal(raw, &value); err != nil || value == nil {
		return nil, fmt.Errorf("%w: metadata must be a JSON object", contract.CustomerErrInvalidInput)
	}
	return json.Marshal(value)
}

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

func (l *CustomerLogic) BuildUpdate(req contract.CustomerUpdateCustomerInput) (map[string]any, error) {
	updates := make(map[string]any)
	if req.DisplayName != nil {
		v, err := normalizeNullable(req.DisplayName, 128, "display_name")
		if err != nil {
			return nil, err
		}
		updates["display_name"] = v
	}
	if req.Email != nil {
		v, err := customerNormalizeEmail(req.Email)
		if err != nil {
			return nil, err
		}
		updates["email"] = v
	}
	if req.Phone != nil {
		v, err := normalizePhone(req.Phone)
		if err != nil {
			return nil, err
		}
		updates["phone"] = v
	}
	if req.Metadata != nil {
		v, err := normalizeMetadata(*req.Metadata)
		if err != nil {
			return nil, err
		}
		updates["metadata"] = v
	}
	if len(updates) == 0 {
		return nil, fmt.Errorf("%w: provide at least one field to update", contract.CustomerErrInvalidInput)
	}
	updates["updated_at"] = gorm.Expr("now()")
	return updates, nil
}

func (l *CustomerLogic) Get(customerID uuid.UUID) (contract.CustomerCustomerDetail, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.GetCustomer(l.ctx, tx, tenantID, customerID)
	if err != nil {
		return contract.CustomerCustomerDetail{}, customerDatabaseError("could not get customer", err)
	}
	if item == nil {
		return contract.CustomerCustomerDetail{}, customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
	}
	identities, err := l.repo.CustomerIdentities(l.ctx, tx, tenantID, customerID)
	if err != nil {
		return contract.CustomerCustomerDetail{}, customerDatabaseError("could not get customer identities", err)
	}
	return contract.CustomerCustomerDetail{Customer: *item, Identities: identities}, nil
}

func (l *CustomerLogic) Update(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID uuid.UUID, req contract.CustomerUpdateCustomerInput) (model.CustomerModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	updates, err := l.BuildUpdate(req)
	if err != nil {
		return model.CustomerModel{}, validationError(err)
	}
	rows, err := l.repo.UpdateCustomer(l.ctx, tx, tenantID, customerID, updates)
	if err != nil {
		return model.CustomerModel{}, customerDatabaseError("could not update customer", err)
	}
	if rows == 0 {
		return model.CustomerModel{}, customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
	}
	if value, exists := updates["email"]; exists {
		var email *string
		if value != nil {
			email, _ = value.(*string)
		}
		if err := l.SyncLegacyPrimaryContact(l.ctx, tx, tenantID, customerID, "email", email); err != nil {
			return model.CustomerModel{}, syncError(apperrors.CodeContactSyncFailed, "could not synchronize primary email contact", err)
		}
	}
	if value, exists := updates["phone"]; exists {
		var phone *string
		if value != nil {
			phone, _ = value.(*string)
		}
		if err := l.SyncLegacyPrimaryContact(l.ctx, tx, tenantID, customerID, "phone", phone); err != nil {
			return model.CustomerModel{}, syncError(apperrors.CodeContactSyncFailed, "could not synchronize primary phone contact", err)
		}
	}
	if err := l.repo.WriteCustomerAudit(l.ctx, tx, meta, tenantID, actorID, customerID, "customer.updated",
		map[string]any{"fields": updateFieldNames(updates)}); err != nil {
		return model.CustomerModel{}, auditError("could not write customer audit record", err)
	}
	item, err := l.repo.GetCustomer(l.ctx, tx, tenantID, customerID)
	if err != nil || item == nil {
		return model.CustomerModel{}, customerDatabaseError("could not reload customer", err)
	}
	return *item, nil
}

func updateFieldNames(updates map[string]any) []string {
	fields := make([]string, 0, len(updates))
	for field := range updates {
		if field != "updated_at" {
			fields = append(fields, field)
		}
	}
	sort.Strings(fields)
	return fields
}

func (l *CustomerLogic) Delete(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.SoftDeleteCustomer(l.ctx, tx, tenantID, customerID)
	if err != nil {
		return customerDatabaseError("could not delete customer", err)
	}
	if rows == 0 {
		return customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
	}
	if err := l.repo.WriteCustomerAudit(l.ctx, tx, meta, tenantID, actorID, customerID, "customer.deleted",
		map[string]any{"soft_delete": true}); err != nil {
		return auditError("could not write customer audit record", err)
	}
	return nil
}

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

// ---- merged from identity_service.go ----

const maxExternalIdentityLength = 255

// NormalizeExternalID trims surrounding whitespace but deliberately preserves
// case: external IDs are opaque identifiers and may be case-sensitive.
func NormalizeExternalID(value string) (string, error) {
	value = strings.TrimSpace(value)
	if value == "" || !utf8.ValidString(value) || utf8.RuneCountInString(value) > maxExternalIdentityLength {
		return "", contract.CustomerErrInvalidCustomerIdentity
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f {
			return "", contract.CustomerErrInvalidCustomerIdentity
		}
	}
	return value, nil
}

func (l *CustomerLogic) BuildIdentity(tenantID, customerID uuid.UUID, req contract.CustomerAttachIdentityInput) (model.CustomerIdentityModel, error) {
	externalID, err := NormalizeExternalID(req.ExternalID)
	if err != nil || req.ChannelID == uuid.Nil {
		return model.CustomerIdentityModel{}, contract.CustomerErrInvalidCustomerIdentity
	}
	return model.CustomerIdentityModel{
		ID: uuid.New(), TenantID: tenantID, CustomerID: customerID,
		ChannelID: req.ChannelID, ExternalID: externalID,
	}, nil
}

func (l *CustomerLogic) ListIdentities(customerID uuid.UUID) ([]contract.CustomerCustomerIdentityListRow, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := l.repo.CustomerExists(l.ctx, tx, tenantID, customerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
		}
		return nil, customerDatabaseError("could not verify customer", err)
	}
	items, err := l.repo.ListIdentities(l.ctx, tx, tenantID, customerID)
	if err != nil {
		return nil, customerDatabaseError("could not list customer identities", err)
	}
	return items, nil
}

func (l *CustomerLogic) AttachIdentity(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID uuid.UUID, req contract.CustomerAttachIdentityInput) (contract.CustomerAttachedIdentity, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.BuildIdentity(tenantID, customerID, req)
	if err != nil {
		return contract.CustomerAttachedIdentity{}, validationError(err)
	}
	if err := l.repo.CustomerExists(l.ctx, tx, tenantID, customerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return contract.CustomerAttachedIdentity{}, customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
		}
		return contract.CustomerAttachedIdentity{}, customerDatabaseError("could not verify customer", err)
	}
	channel, err := l.repo.ActiveChannel(l.ctx, tx, tenantID, item.ChannelID)
	if err != nil {
		return contract.CustomerAttachedIdentity{}, customerDatabaseError("could not verify channel", err)
	}
	if channel == nil {
		return contract.CustomerAttachedIdentity{}, customerAppError(apperrors.CodeChannelNotFound, "active channel was not found", http.StatusNotFound)
	}

	created, err := l.repo.AttachIdentity(l.ctx, tx, &item)
	if err != nil {
		if errors.Is(err, contract.CustomerErrCustomerIdentityLinkedElsewhere) {
			return contract.CustomerAttachedIdentity{}, customerAppError(apperrors.CodeIdentityAlreadyLinked, "this channel identity is already linked to another customer", http.StatusConflict)
		}
		return contract.CustomerAttachedIdentity{}, customerDatabaseError("could not attach customer identity", err)
	}
	action := "customer.identity.attached"
	if !created {
		action = "customer.identity.attach_reused"
	}
	if err := l.repo.WriteIdentityAudit(l.ctx, tx, meta, tenantID, actorID, item.ID, action,
		map[string]any{"customer_id": customerID, "channel_id": item.ChannelID, "created": created}); err != nil {
		return contract.CustomerAttachedIdentity{}, auditError("could not write identity audit record", err)
	}
	return contract.CustomerAttachedIdentity{Item: item, Channel: *channel, Created: created}, nil
}

func (l *CustomerLogic) DetachIdentity(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID, identityID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.DeleteIdentity(l.ctx, tx, tenantID, customerID, identityID)
	if err != nil {
		return customerDatabaseError("could not detach customer identity", err)
	}
	if rows == 0 {
		return customerAppError(apperrors.CodeIdentityNotFound, "customer identity was not found", http.StatusNotFound)
	}
	if err := l.repo.WriteIdentityAudit(l.ctx, tx, meta, tenantID, actorID, identityID, "customer.identity.detached",
		map[string]any{"customer_id": customerID}); err != nil {
		return auditError("could not write identity audit record", err)
	}
	return nil
}

// ResolveCustomerIdentity is an authenticated tenant-scoped lookup intended for
// internal channel adapters. It does not expose an unauthenticated public API.
func (l *CustomerLogic) ResolveCustomerIdentity(channelID uuid.UUID, externalID string) (contract.CustomerResolvedIdentity, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	externalID, err := NormalizeExternalID(externalID)
	if err != nil {
		return contract.CustomerResolvedIdentity{}, validationError(err)
	}
	channel, err := l.repo.ActiveChannel(l.ctx, tx, tenantID, channelID)
	if err != nil {
		return contract.CustomerResolvedIdentity{}, customerDatabaseError("could not verify channel", err)
	}
	if channel == nil {
		return contract.CustomerResolvedIdentity{}, customerAppError(apperrors.CodeChannelNotFound, "active channel was not found", http.StatusNotFound)
	}
	row, err := l.repo.ResolveIdentity(l.ctx, tx, tenantID, channelID, externalID)
	if err != nil {
		return contract.CustomerResolvedIdentity{}, customerDatabaseError("could not resolve customer identity", err)
	}
	if row == nil {
		return contract.CustomerResolvedIdentity{}, customerAppError(apperrors.CodeIdentityNotFound, "no customer is linked to this channel identity", http.StatusNotFound)
	}
	return contract.CustomerResolvedIdentity{Row: *row, Channel: *channel}, nil
}

// ---- merged from note_service.go ----

const maxCustomerNoteLength = 20000

func normalizeCustomerNote(content string) (string, error) {
	content = strings.TrimSpace(content)
	if content == "" {
		return "", contract.CustomerErrInvalidCustomerNote
	}
	if !utf8.ValidString(content) || utf8.RuneCountInString(content) > maxCustomerNoteLength {
		return "", contract.CustomerErrInvalidCustomerNote
	}
	return content, nil
}

func (l *CustomerLogic) BuildNoteCreate(tenantID, customerID, authorID uuid.UUID, req contract.CustomerNoteInput) (model.CustomerNoteModel, error) {
	content, err := normalizeCustomerNote(req.Content)
	if err != nil {
		return model.CustomerNoteModel{}, err
	}
	return model.CustomerNoteModel{
		ID: uuid.New(), TenantID: tenantID, CustomerID: customerID,
		AuthorID: authorID, Content: content,
	}, nil
}

func (l *CustomerLogic) BuildNoteUpdate(req contract.CustomerNoteInput) (map[string]any, error) {
	content, err := normalizeCustomerNote(req.Content)
	if err != nil {
		return nil, err
	}
	return map[string]any{
		"content":    content,
		"updated_at": gorm.Expr("now()"),
	}, nil
}

func (l *CustomerLogic) ListNotes(customerID uuid.UUID, page, pageSize int, authorID *uuid.UUID) ([]model.CustomerNoteModel, int64, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := l.repo.CustomerExists(l.ctx, tx, tenantID, customerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, 0, customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
		}
		return nil, 0, customerDatabaseError("could not verify customer", err)
	}
	items, total, err := l.repo.ListNotes(l.ctx, tx, tenantID, customerID, page, pageSize, authorID)
	if err != nil {
		return nil, 0, customerDatabaseError("could not list customer notes", err)
	}
	return items, total, nil
}

func (l *CustomerLogic) CreateNote(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID uuid.UUID, req contract.CustomerNoteInput) (model.CustomerNoteModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.BuildNoteCreate(tenantID, customerID, actorID, req)
	if err != nil {
		return model.CustomerNoteModel{}, validationError(err)
	}
	if err := l.repo.CreateNote(l.ctx, tx, &item); err != nil {
		return model.CustomerNoteModel{}, customerDatabaseError("could not create customer note", err)
	}
	if err := l.repo.WriteNoteAudit(l.ctx, tx, meta, tenantID, actorID, item.ID, "customer.note.created",
		map[string]any{"customer_id": customerID, "content_length": len(item.Content)}); err != nil {
		return model.CustomerNoteModel{}, auditError("could not write note audit record", err)
	}
	return item, nil
}

func (l *CustomerLogic) UpdateNote(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID, noteID uuid.UUID, req contract.CustomerNoteInput) (model.CustomerNoteModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	updates, err := l.BuildNoteUpdate(req)
	if err != nil {
		return model.CustomerNoteModel{}, validationError(err)
	}
	rows, err := l.repo.UpdateNote(l.ctx, tx, tenantID, customerID, noteID, updates)
	if err != nil {
		return model.CustomerNoteModel{}, customerDatabaseError("could not update customer note", err)
	}
	if rows == 0 {
		return model.CustomerNoteModel{}, customerAppError(apperrors.CodeNoteNotFound, "customer note was not found", http.StatusNotFound)
	}
	item, err := l.repo.GetNote(l.ctx, tx, tenantID, customerID, noteID)
	if err != nil || item == nil {
		return model.CustomerNoteModel{}, customerDatabaseError("could not reload customer note", err)
	}
	if err := l.repo.WriteNoteAudit(l.ctx, tx, meta, tenantID, actorID, noteID, "customer.note.updated",
		map[string]any{"customer_id": customerID, "content_length": len(item.Content)}); err != nil {
		return model.CustomerNoteModel{}, auditError("could not write note audit record", err)
	}
	return *item, nil
}

func (l *CustomerLogic) DeleteNote(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID, noteID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.SoftDeleteNote(l.ctx, tx, tenantID, customerID, noteID)
	if err != nil {
		return customerDatabaseError("could not delete customer note", err)
	}
	if rows == 0 {
		return customerAppError(apperrors.CodeNoteNotFound, "customer note was not found", http.StatusNotFound)
	}
	if err := l.repo.WriteNoteAudit(l.ctx, tx, meta, tenantID, actorID, noteID, "customer.note.deleted",
		map[string]any{"customer_id": customerID, "soft_delete": true}); err != nil {
		return auditError("could not write note audit record", err)
	}
	return nil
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

// ---- merged from tag_service.go ----

func normalizeTagName(value string) (string, error) {
	name := strings.TrimSpace(value)
	if name == "" || !utf8.ValidString(name) || utf8.RuneCountInString(name) > 64 {
		return "", fmt.Errorf("%w: name must contain 1 to 64 characters", contract.CustomerErrInvalidTag)
	}
	return name, nil
}

func normalizeTagColor(value *string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	color := strings.TrimSpace(*value)
	if color == "" {
		return nil, nil
	}
	if len(color) != 4 && len(color) != 7 {
		return nil, fmt.Errorf("%w: color must be #RGB or #RRGGBB", contract.CustomerErrInvalidTag)
	}
	if color[0] != '#' {
		return nil, fmt.Errorf("%w: color must be #RGB or #RRGGBB", contract.CustomerErrInvalidTag)
	}
	for _, ch := range color[1:] {
		if !((ch >= '0' && ch <= '9') || (ch >= 'a' && ch <= 'f') || (ch >= 'A' && ch <= 'F')) {
			return nil, fmt.Errorf("%w: color must be a hexadecimal value", contract.CustomerErrInvalidTag)
		}
	}
	return &color, nil
}

func normalizeTagDescription(value *string) (*string, error) {
	if value == nil {
		return nil, nil
	}
	description := strings.TrimSpace(*value)
	if description == "" {
		return nil, nil
	}
	if !utf8.ValidString(description) || utf8.RuneCountInString(description) > 255 {
		return nil, fmt.Errorf("%w: description must be at most 255 characters", contract.CustomerErrInvalidTag)
	}
	return &description, nil
}

func (l *CustomerLogic) BuildTag(req contract.CustomerTagInput) (model.CustomerTagModel, error) {
	name, err := normalizeTagName(req.Name)
	if err != nil {
		return model.CustomerTagModel{}, err
	}
	color, err := normalizeTagColor(req.Color)
	if err != nil {
		return model.CustomerTagModel{}, err
	}
	description, err := normalizeTagDescription(req.Description)
	if err != nil {
		return model.CustomerTagModel{}, err
	}
	return model.CustomerTagModel{Name: name, Color: color, Description: description}, nil
}

func uniqueTagIDs(ids []uuid.UUID) ([]uuid.UUID, error) {
	if len(ids) == 0 || len(ids) > 100 {
		return nil, fmt.Errorf("%w: tag_ids must contain between 1 and 100 ids", contract.CustomerErrInvalidTag)
	}
	seen := make(map[uuid.UUID]struct{}, len(ids))
	unique := make([]uuid.UUID, 0, len(ids))
	for _, id := range ids {
		if id == uuid.Nil {
			return nil, fmt.Errorf("%w: tag id cannot be empty", contract.CustomerErrInvalidTag)
		}
		if _, exists := seen[id]; exists {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	return unique, nil
}

func (l *CustomerLogic) ListTags(keyword string, page, pageSize int) ([]model.CustomerTagModel, int64, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if len(keyword) > 128 {
		return nil, 0, customerAppError(apperrors.CodeInvalidKeyword, "keyword must be at most 128 bytes", http.StatusBadRequest)
	}
	items, total, err := l.repo.ListTags(l.ctx, tx, tenantID, keyword, page, pageSize)
	if err != nil {
		return nil, 0, customerDatabaseError("could not list customer tags", err)
	}
	return items, total, nil
}

func (l *CustomerLogic) CreateTag(actorID uuid.UUID, meta contract.CustomerAuditContext, req contract.CustomerTagInput) (model.CustomerTagModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.BuildTag(req)
	if err != nil {
		return model.CustomerTagModel{}, validationError(err)
	}
	item.ID = uuid.New()
	item.TenantID = tenantID
	item.CreatedBy = &actorID
	if err := l.repo.CreateTag(l.ctx, tx, &item); err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return model.CustomerTagModel{}, customerAppError(apperrors.CodeTagNameAlreadyExists, "a tag with this name already exists", http.StatusConflict)
		}
		return model.CustomerTagModel{}, customerDatabaseError("could not create customer tag", err)
	}
	if err := l.repo.WriteTagAudit(l.ctx, tx, meta, tenantID, actorID, item.ID, "customer.tag.created",
		map[string]any{"name": item.Name}); err != nil {
		return model.CustomerTagModel{}, auditError("could not write tag audit record", err)
	}
	return item, nil
}

func (l *CustomerLogic) GetTag(tagID uuid.UUID) (model.CustomerTagModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.repo.GetTag(l.ctx, tx, tenantID, tagID)
	if err != nil {
		return model.CustomerTagModel{}, customerDatabaseError("could not get customer tag", err)
	}
	if item == nil {
		return model.CustomerTagModel{}, customerAppError(apperrors.CodeTagNotFound, "customer tag was not found", http.StatusNotFound)
	}
	return *item, nil
}

func (l *CustomerLogic) UpdateTag(actorID uuid.UUID, meta contract.CustomerAuditContext, tagID uuid.UUID, req contract.CustomerTagInput) (model.CustomerTagModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	item, err := l.BuildTag(req)
	if err != nil {
		return model.CustomerTagModel{}, validationError(err)
	}
	rows, err := l.repo.UpdateTag(l.ctx, tx, tenantID, tagID, map[string]any{
		"name": item.Name, "color": item.Color, "description": item.Description, "updated_at": gorm.Expr("now()"),
	})
	if err != nil {
		if strings.Contains(strings.ToLower(err.Error()), "duplicate key") {
			return model.CustomerTagModel{}, customerAppError(apperrors.CodeTagNameAlreadyExists, "a tag with this name already exists", http.StatusConflict)
		}
		return model.CustomerTagModel{}, customerDatabaseError("could not update customer tag", err)
	}
	if rows == 0 {
		return model.CustomerTagModel{}, customerAppError(apperrors.CodeTagNotFound, "customer tag was not found", http.StatusNotFound)
	}
	updated, err := l.repo.GetTag(l.ctx, tx, tenantID, tagID)
	if err != nil || updated == nil {
		return model.CustomerTagModel{}, customerDatabaseError("could not reload customer tag", err)
	}
	if err := l.repo.WriteTagAudit(l.ctx, tx, meta, tenantID, actorID, tagID, "customer.tag.updated",
		map[string]any{"name": updated.Name}); err != nil {
		return model.CustomerTagModel{}, auditError("could not write tag audit record", err)
	}
	return *updated, nil
}

func (l *CustomerLogic) DeleteTag(actorID uuid.UUID, meta contract.CustomerAuditContext, tagID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.SoftDeleteTag(l.ctx, tx, tenantID, tagID)
	if err != nil {
		return customerDatabaseError("could not delete customer tag", err)
	}
	if rows == 0 {
		return customerAppError(apperrors.CodeTagNotFound, "customer tag was not found", http.StatusNotFound)
	}
	if err := l.repo.WriteTagAudit(l.ctx, tx, meta, tenantID, actorID, tagID, "customer.tag.deleted", map[string]any{}); err != nil {
		return auditError("could not write tag audit record", err)
	}
	return nil
}

func (l *CustomerLogic) ListCustomerTags(customerID uuid.UUID) ([]model.CustomerTagModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := l.repo.CustomerExists(l.ctx, tx, tenantID, customerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
		}
		return nil, customerDatabaseError("could not get customer", err)
	}
	items, err := l.repo.ListCustomerTags(l.ctx, tx, tenantID, customerID)
	if err != nil {
		return nil, customerDatabaseError("could not list customer tags", err)
	}
	return items, nil
}

func (l *CustomerLogic) AttachCustomerTags(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID uuid.UUID, req contract.CustomerAttachTagsInput) ([]model.CustomerTagModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	tagIDs, err := uniqueTagIDs(req.TagIDs)
	if err != nil {
		return nil, validationError(err)
	}
	if err := l.repo.CustomerExists(l.ctx, tx, tenantID, customerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
		}
		return nil, customerDatabaseError("could not get customer", err)
	}
	if err := l.repo.AttachCustomerTags(l.ctx, tx, tenantID, customerID, tagIDs, actorID); err != nil {
		if errors.Is(err, contract.CustomerErrTagNotFound) {
			return nil, customerAppError(apperrors.CodeTagNotFound, "one or more customer tags were not found", http.StatusNotFound)
		}
		return nil, customerDatabaseError("could not attach customer tags", err)
	}
	if err := l.repo.WriteCustomerAudit(l.ctx, tx, meta, tenantID, actorID, customerID, "customer.tags.attached",
		map[string]any{"tag_ids": tagIDs}); err != nil {
		return nil, auditError("could not write customer audit record", err)
	}
	items, err := l.repo.ListCustomerTags(l.ctx, tx, tenantID, customerID)
	if err != nil {
		return nil, customerDatabaseError("could not reload customer tags", err)
	}
	return items, nil
}

func (l *CustomerLogic) DetachCustomerTag(actorID uuid.UUID, meta contract.CustomerAuditContext, customerID, tagID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := l.repo.CustomerExists(l.ctx, tx, tenantID, customerID); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return customerAppError(apperrors.CodeCustomerNotFound, "customer was not found", http.StatusNotFound)
		}
		return customerDatabaseError("could not get customer", err)
	}
	rows, err := l.repo.DetachCustomerTag(l.ctx, tx, tenantID, customerID, tagID)
	if err != nil {
		return customerDatabaseError("could not detach customer tag", err)
	}
	if rows == 0 {
		return customerAppError(apperrors.CodeCustomerTagRelationNotFound, "customer tag relation was not found", http.StatusNotFound)
	}
	if err := l.repo.WriteCustomerAudit(l.ctx, tx, meta, tenantID, actorID, customerID, "customer.tag.detached",
		map[string]any{"tag_id": tagID}); err != nil {
		return auditError("could not write customer audit record", err)
	}
	return nil
}
