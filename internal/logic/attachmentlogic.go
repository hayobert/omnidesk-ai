// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	storagesvc "github.com/hayobert/omnidesk-ai/internal/common/storage"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

const maxAttachmentSize = 20 << 20 // 20 MiB

// AttachmentLogic 实现 attachment 模块的业务逻辑。
type AttachmentLogic struct {
	ctx     context.Context
	repo    *repo.AttachmentRepo
	storage *storagesvc.Storage
}

// NewAttachmentLogic 构造每请求一份的 AttachmentLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewAttachmentLogic(ctx context.Context) *AttachmentLogic {
	in := infra.From(ctx)
	return &AttachmentLogic{ctx: ctx, repo: repo.NewAttachmentRepo(), storage: in.Storage}
}

func (l *AttachmentLogic) StorageConfigured() bool { return l.storage != nil && l.storage.Configured() }

func (l *AttachmentLogic) ListConversation(conversationID uuid.UUID) ([]contract.AttachmentAttachmentItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	items, err := l.repo.ListConversation(l.ctx, tx, tenantID, conversationID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeAttachmentListFailed, "could not list conversation attachments", http.StatusInternalServerError, err)
	}
	return items, nil
}

// VerifyMessage 校验上传目标消息存在，供 handler 在读取 multipart 前调用以保持原有错误顺序。
func (l *AttachmentLogic) VerifyMessage(conversationID, messageID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	message, err := l.repo.FindMessage(l.ctx, tx, tenantID, conversationID, messageID)
	if err != nil || message == nil {
		return apperrors.New(apperrors.CodeMessageNotFound, "message was not found", http.StatusNotFound)
	}
	return nil
}

func (l *AttachmentLogic) Upload(conversationID, messageID uuid.UUID, in contract.AttachmentUploadFile) (contract.AttachmentUploadResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if !l.StorageConfigured() {
		return contract.AttachmentUploadResult{}, apperrors.New(apperrors.CodeStorageNotConfigured, "object storage is not configured", http.StatusServiceUnavailable)
	}
	if err := l.VerifyMessage(conversationID, messageID); err != nil {
		return contract.AttachmentUploadResult{}, err
	}
	return l.store(l.ctx, tx, tenantID, conversationID, messageID, in, "only images, PDF, text, CSV and Office documents are allowed")
}

func (l *AttachmentLogic) UploadVisitor(conversationID, messageID uuid.UUID, in contract.AttachmentUploadFile) (contract.AttachmentUploadResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if !l.StorageConfigured() {
		return contract.AttachmentUploadResult{}, apperrors.New(apperrors.CodeStorageNotConfigured, "object storage is not configured", http.StatusServiceUnavailable)
	}
	return l.store(l.ctx, tx, tenantID, conversationID, messageID, in, "unsupported attachment type")
}

// UploadFileLoader 延迟读取 multipart 文件，使 logic 能在校验会话/消息之后再读文件，
// 与原有 HTTP 层的错误优先级保持一致。
type UploadFileLoader func() (contract.AttachmentUploadFile, func(), error)

// UploadVisitorTx 在带 RLS 上下文的事务中完成访客上传的校验与落库。
func (l *AttachmentLogic) UploadVisitorTx(tenantID, conversationID, channelID, customerID, messageID uuid.UUID, load UploadFileLoader) (contract.AttachmentUploadResult, error) {
	var out contract.AttachmentUploadResult
	err := WithTenantTx(l.ctx, tenantID,
		"could not start attachment transaction", "could not commit attachment metadata",
		func(txCtx context.Context) error {
			txLogic := NewAttachmentLogic(txCtx)
			if err := txLogic.VerifyVisitorConversation(conversationID, channelID, customerID); err != nil {
				return err
			}
			if err := txLogic.VerifyVisitorMessage(conversationID, messageID); err != nil {
				return err
			}
			file, closeFile, err := load()
			if err != nil {
				return err
			}
			defer closeFile()
			out, err = txLogic.UploadVisitor(conversationID, messageID, file)
			return err
		})
	return out, err
}

// DownloadVisitorTx 在带 RLS 上下文的短事务中读取访客附件。
func (l *AttachmentLogic) DownloadVisitorTx(tenantID, conversationID, attachmentID uuid.UUID) (contract.AttachmentDownloadResult, error) {
	var out contract.AttachmentDownloadResult
	err := WithTenantTx(l.ctx, tenantID,
		"could not start attachment query", "could not commit attachment query",
		func(txCtx context.Context) error {
			result, err := NewAttachmentLogic(txCtx).DownloadVisitor(conversationID, attachmentID)
			if err == nil {
				out = result
			}
			return err
		})
	return out, err
}

func (l *AttachmentLogic) Download(id uuid.UUID) (contract.AttachmentDownloadResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if !l.StorageConfigured() {
		return contract.AttachmentDownloadResult{}, apperrors.New(apperrors.CodeStorageNotConfigured, "object storage is not configured", http.StatusServiceUnavailable)
	}
	row, err := l.repo.FindAttachment(l.ctx, tx, tenantID, id)
	if err != nil || row == nil {
		return contract.AttachmentDownloadResult{}, apperrors.New(apperrors.CodeAttachmentNotFound, "attachment was not found", http.StatusNotFound)
	}
	return l.openObject(l.ctx, *row)
}

func (l *AttachmentLogic) DownloadVisitor(conversationID, id uuid.UUID) (contract.AttachmentDownloadResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if !l.StorageConfigured() {
		return contract.AttachmentDownloadResult{}, apperrors.New(apperrors.CodeStorageNotConfigured, "object storage is not configured", http.StatusServiceUnavailable)
	}
	row, err := l.repo.FindVisitorAttachment(l.ctx, tx, tenantID, conversationID, id)
	if err != nil || row == nil {
		return contract.AttachmentDownloadResult{}, apperrors.New(apperrors.CodeAttachmentNotFound, "attachment was not found", http.StatusNotFound)
	}
	return l.openObject(l.ctx, *row)
}

// VerifyVisitorConversation 在写对象前重新校验 visitor token 指向的会话归属。
func (l *AttachmentLogic) VerifyVisitorConversation(conversationID, channelID, customerID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	conversation, err := l.repo.FindVisitorConversation(l.ctx, tx, tenantID, conversationID, channelID, customerID)
	if err != nil || conversation == nil {
		return apperrors.New(apperrors.CodeConversationNotFound, "conversation was not found", http.StatusNotFound)
	}
	return nil
}

// VerifyVisitorMessage 校验 visitor 上传的目标消息必须是该会话中的客户消息。
func (l *AttachmentLogic) VerifyVisitorMessage(conversationID, messageID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	message, err := l.repo.FindVisitorMessage(l.ctx, tx, tenantID, conversationID, messageID)
	if err != nil || message == nil {
		return apperrors.New(apperrors.CodeMessageNotFound, "visitor message was not found", http.StatusNotFound)
	}
	return nil
}

func (l *AttachmentLogic) openObject(ctx context.Context, row model.MessageAttachmentModel) (contract.AttachmentDownloadResult, error) {
	object, err := l.storage.Get(ctx, row.StorageKey)
	if err != nil {
		return contract.AttachmentDownloadResult{}, apperrors.Wrap(apperrors.CodeObjectStorageReadFailed, "could not read attachment", http.StatusBadGateway, err)
	}
	if err := object.Stat(); err != nil {
		_ = object.Close()
		return contract.AttachmentDownloadResult{}, apperrors.Wrap(apperrors.CodeObjectNotFound, "stored attachment was not found", http.StatusNotFound, err)
	}
	return contract.AttachmentDownloadResult{Row: model.ToAPIMessageAttachment(row), Object: object}, nil
}

func (l *AttachmentLogic) store(ctx context.Context, tx *gorm.DB, tenantID, conversationID, messageID uuid.UUID, in contract.AttachmentUploadFile, unsupportedMessage string) (contract.AttachmentUploadResult, error) {
	if in.Size <= 0 || in.Size > maxAttachmentSize {
		return contract.AttachmentUploadResult{}, apperrors.New(apperrors.CodeFileTooLarge, "file size must be between 1 byte and 20 MiB", http.StatusRequestEntityTooLarge)
	}
	safeName := filepath.Base(strings.ReplaceAll(in.Filename, "\\", "/"))
	if safeName == "." || safeName == "" || len(safeName) > 255 {
		return contract.AttachmentUploadResult{}, apperrors.New(apperrors.CodeInvalidFilename, "filename is invalid", http.StatusBadRequest)
	}
	prefix := make([]byte, 512)
	n, readErr := io.ReadFull(in.File, prefix)
	if readErr != nil && !errors.Is(readErr, io.EOF) && !errors.Is(readErr, io.ErrUnexpectedEOF) {
		return contract.AttachmentUploadResult{}, apperrors.Wrap(apperrors.CodeFileReadFailed, "could not read uploaded file", http.StatusBadRequest, readErr)
	}
	mimeType := http.DetectContentType(prefix[:n])
	if !allowedMime(mimeType, safeName) {
		return contract.AttachmentUploadResult{}, apperrors.New(apperrors.CodeUnsupportedFileType, unsupportedMessage, http.StatusUnsupportedMediaType)
	}
	if _, err := in.File.Seek(0, io.SeekStart); err != nil {
		return contract.AttachmentUploadResult{}, apperrors.Wrap(apperrors.CodeFileReadFailed, "could not rewind uploaded file", http.StatusInternalServerError, err)
	}
	hash := sha256.New()
	attachmentID := uuid.New()
	key := fmt.Sprintf("tenants/%s/conversations/%s/messages/%s/%s", tenantID, conversationID, messageID, attachmentID)
	uploadCtx, cancel := context.WithTimeout(ctx, 2*time.Minute)
	defer cancel()
	size, err := l.storage.Put(uploadCtx, key, io.TeeReader(in.File, hash), in.Size, mimeType)
	if err != nil {
		return contract.AttachmentUploadResult{}, apperrors.Wrap(apperrors.CodeObjectStorageUploadFailed, "could not store attachment", http.StatusBadGateway, err)
	}
	checksum := hex.EncodeToString(hash.Sum(nil))
	row := model.MessageAttachmentModel{
		ID: attachmentID, TenantID: tenantID, MessageID: messageID, StorageKey: key,
		Filename: safeName, MimeType: mimeType, FileSize: size, ChecksumSha256: &checksum,
	}
	if err := l.repo.CreateAttachment(ctx, tx, row); err != nil {
		l.storage.Remove(context.Background(), key)
		return contract.AttachmentUploadResult{}, apperrors.Wrap(apperrors.CodeAttachmentSaveFailed, "could not save attachment metadata", http.StatusInternalServerError, err)
	}
	return contract.AttachmentUploadResult{
		ID: row.ID, MessageID: row.MessageID, Filename: row.Filename,
		MimeType: row.MimeType, FileSize: row.FileSize, ChecksumSHA256: checksum,
	}, nil
}

func allowedMime(m, filename string) bool {
	if strings.HasPrefix(m, "image/") {
		return m == "image/jpeg" || m == "image/png" || m == "image/webp" || m == "image/gif"
	}
	if strings.HasPrefix(m, "text/plain") || strings.HasPrefix(m, "text/csv") {
		return true
	}
	switch m {
	case "application/pdf", "application/vnd.openxmlformats-officedocument.wordprocessingml.document", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet":
		return true
	case "application/zip":
		ext := strings.ToLower(filepath.Ext(filename))
		return ext == ".docx" || ext == ".xlsx"
	}
	return false
}
