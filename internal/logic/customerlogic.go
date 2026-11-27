// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/mail"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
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
	return contract.CustomerCustomerDetail{Customer: model.ToAPICustomer(*item), Identities: model.ToAPICustomerIdentities(identities)}, nil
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
