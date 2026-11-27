// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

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
