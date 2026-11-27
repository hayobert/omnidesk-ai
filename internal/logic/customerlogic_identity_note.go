// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"errors"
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
	return contract.CustomerAttachedIdentity{Item: model.ToAPICustomerIdentity(item), Channel: model.ToAPIChannel(*channel), Created: created}, nil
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
	return contract.CustomerResolvedIdentity{Row: *row, Channel: model.ToAPIChannel(*channel)}, nil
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
