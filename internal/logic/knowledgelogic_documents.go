// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	commonai "github.com/hayobert/omnidesk-ai/internal/common/ai"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/minio/minio-go/v7"
	"gorm.io/gorm"
)

// ---------------------------------------------------------------- ingest & upload

func (l *KnowledgeLogic) IngestText(kbID uuid.UUID, filename, content string) (contract.KnowledgeIngestTextResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if err := l.requireActiveKnowledgeBase(l.ctx, tx, tenantID, kbID); err != nil {
		return contract.KnowledgeIngestTextResult{}, err
	}
	content = strings.TrimSpace(content)
	filename = strings.TrimSpace(filename)
	if filename == "" || len(filename) > 255 || content == "" || !utf8.ValidString(content) || len(content) > 512*1024 {
		return contract.KnowledgeIngestTextResult{}, knowledgeFail(apperrors.CodeInvalidDocument, "filename and UTF-8 content are required; content limit is 512 KiB", http.StatusBadRequest, nil)
	}
	now := time.Now().UTC()
	docID := uuid.New()
	doc := model.DocumentModel{ID: docID, TenantID: tenantID, KnowledgeBaseID: kbID, Filename: filename, StorageKey: "inline:" + docID.String(), MimeType: "text/plain; charset=utf-8", FileSize: int64(len(content)), Status: "uploaded", Version: 1, CreatedAt: now, UpdatedAt: now, ExtractedText: &content}
	job := model.KnowledgeIndexJobModel{ID: uuid.New(), TenantID: tenantID, KnowledgeBaseID: kbID, DocumentID: docID, Status: "queued", Attempts: 0, AvailableAt: now, CreatedAt: now}
	version := model.DocumentVersionModel{ID: uuid.New(), TenantID: tenantID, DocumentID: docID, Version: 1, Filename: doc.Filename, StorageKey: doc.StorageKey, MimeType: doc.MimeType, FileSize: doc.FileSize, ExtractedText: doc.ExtractedText, CreatedAt: now}
	storageMeta, _ := json.Marshal(map[string]any{"document_id": docID})
	storageSource := "document"
	usage := model.UsageRecordModel{ID: uuid.New(), TenantID: tenantID, Metric: "storage.bytes", Quantity: int64(len(content)), Unit: "bytes", SourceType: &storageSource, SourceID: &docID, RecordedAt: now, Metadata: storageMeta}
	if err := l.repo.CreateIngestedDocument(l.ctx, tx, &doc, &job, &version, &usage); err != nil {
		return contract.KnowledgeIngestTextResult{}, knowledgeFail(apperrors.CodeDatabase, "could not queue document for indexing", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeIngestTextResult{DocumentID: docID, Filename: filename, Status: "queued", IndexJobID: job.ID}, nil
}

// readUpload 保持历史文件读取顺序与校验错误码。
func (l *KnowledgeLogic) readUpload(header *multipart.FileHeader, ctx context.Context) (filename, ext, content string, data []byte, checksum, mimeType string, err error) {
	if header.Size <= 0 || header.Size > maxKnowledgeDocumentBytes {
		return "", "", "", nil, "", "", knowledgeFail(apperrors.CodeFileTooLarge, "file size must be between 1 byte and 20 MiB", http.StatusRequestEntityTooLarge, nil)
	}
	filename = filepath.Base(strings.ReplaceAll(header.Filename, "\\", "/"))
	ext = strings.ToLower(filepath.Ext(filename))
	if filename == "" || filename == "." || len(filename) > 255 || !SupportedExtension(ext) {
		return "", "", "", nil, "", "", knowledgeFail(apperrors.CodeUnsupportedFileType, "supported formats: PDF, DOCX, XLSX, TXT, MD and CSV", http.StatusUnsupportedMediaType, nil)
	}
	file, openErr := header.Open()
	if openErr != nil {
		return "", "", "", nil, "", "", knowledgeFail(apperrors.CodeFileReadFailed, "could not read uploaded file", http.StatusBadRequest, openErr)
	}
	defer file.Close()
	data, err = io.ReadAll(io.LimitReader(file, maxKnowledgeDocumentBytes+1))
	if err != nil {
		return "", "", "", nil, "", "", knowledgeFail(apperrors.CodeFileReadFailed, "could not read uploaded file", http.StatusBadRequest, err)
	}
	if len(data) == 0 || int64(len(data)) > maxKnowledgeDocumentBytes || int64(len(data)) != header.Size {
		return "", "", "", nil, "", "", knowledgeFail(apperrors.CodeFileSizeInvalid, "uploaded file size is invalid or exceeds 20 MiB", http.StatusRequestEntityTooLarge, nil)
	}
	if !ValidFileSignature(ext, data) {
		return "", "", "", nil, "", "", knowledgeFail(apperrors.CodeFileContentMismatch, "file content does not match its extension", http.StatusUnsupportedMediaType, nil)
	}
	extractCtx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	content, err = commonai.Extract(extractCtx, filename, data)
	if err != nil {
		return "", "", "", nil, "", "", knowledgeFail(apperrors.CodeDocumentExtractionFailed, "could not extract text from uploaded document", http.StatusUnprocessableEntity, err)
	}
	content = strings.TrimSpace(content)
	if content == "" || !utf8.ValidString(content) {
		return "", "", "", nil, "", "", knowledgeFail(apperrors.CodeDocumentTextEmpty, "document contains no extractable UTF-8 text; scanned PDFs require OCR", http.StatusUnprocessableEntity, nil)
	}
	if len(content) > maxExtractedDocumentBytes {
		return "", "", "", nil, "", "", knowledgeFail(apperrors.CodeExtractedTextTooLarge, "extracted document text exceeds 2 MiB", http.StatusRequestEntityTooLarge, nil)
	}
	sum := sha256.Sum256(data)
	return filename, ext, content, data, hex.EncodeToString(sum[:]), MimeType(ext), nil
}

func (l *KnowledgeLogic) UploadDocument(kbID uuid.UUID, fileHeader *multipart.FileHeader) (contract.KnowledgeUploadDocumentResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if l.storage == nil {
		return contract.KnowledgeUploadDocumentResult{}, knowledgeFail(apperrors.CodeStorageNotConfigured, "knowledge document storage is not configured", http.StatusServiceUnavailable, nil)
	}
	if err := l.requireActiveKnowledgeBase(l.ctx, tx, tenantID, kbID); err != nil {
		return contract.KnowledgeUploadDocumentResult{}, err
	}
	filename, _, content, data, checksum, mimeType, err := l.readUpload(fileHeader, l.ctx)
	if err != nil {
		return contract.KnowledgeUploadDocumentResult{}, err
	}
	docID := uuid.New()
	storageKey := fmt.Sprintf("tenants/%s/knowledge-bases/%s/documents/%s/%s", tenantID, kbID, docID, filename)
	if _, err := l.storage.PutObject(l.ctx, l.bucket, storageKey, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{ContentType: mimeType}); err != nil {
		return contract.KnowledgeUploadDocumentResult{}, knowledgeFail(apperrors.CodeObjectStorageUploadFailed, "could not store knowledge document", http.StatusBadGateway, err)
	}
	now := time.Now().UTC()
	doc := model.DocumentModel{ID: docID, TenantID: tenantID, KnowledgeBaseID: kbID, Filename: filename, StorageKey: storageKey, ExtractedText: &content, MimeType: mimeType, FileSize: int64(len(data)), ChecksumSha256: &checksum, Status: "uploaded", Version: 1, CreatedAt: now, UpdatedAt: now}
	job := model.KnowledgeIndexJobModel{ID: uuid.New(), TenantID: tenantID, KnowledgeBaseID: kbID, DocumentID: docID, Status: "queued", Attempts: 0, AvailableAt: now, CreatedAt: now}
	version := model.DocumentVersionModel{ID: uuid.New(), TenantID: tenantID, DocumentID: docID, Version: 1, Filename: filename, StorageKey: storageKey, MimeType: mimeType, FileSize: int64(len(data)), ChecksumSha256: &checksum, ExtractedText: &content, CreatedAt: now}
	meta, _ := json.Marshal(map[string]any{"document_id": docID, "filename": filename})
	source := "document"
	usage := model.UsageRecordModel{ID: uuid.New(), TenantID: tenantID, Metric: "storage.bytes", Quantity: int64(len(data)), Unit: "bytes", SourceType: &source, SourceID: &docID, RecordedAt: now, Metadata: meta}
	if err := l.repo.CreateUploadedDocument(l.ctx, tx, &doc, &job, &version, &usage); err != nil {
		_ = l.storage.RemoveObject(context.Background(), l.bucket, storageKey, minio.RemoveObjectOptions{})
		return contract.KnowledgeUploadDocumentResult{}, knowledgeFail(apperrors.CodeDatabase, "could not queue document for indexing", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeUploadDocumentResult{DocumentID: docID, KnowledgeBaseID: kbID, Filename: filename, MimeType: mimeType, FileSize: len(data), ChecksumSHA256: checksum, Status: "queued", IndexJobID: job.ID}, nil
}

func (l *KnowledgeLogic) UploadDocumentVersion(kbID, docID uuid.UUID, fileHeader *multipart.FileHeader) (contract.KnowledgeUploadVersionResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if l.storage == nil {
		return contract.KnowledgeUploadVersionResult{}, knowledgeFail(apperrors.CodeStorageNotConfigured, "knowledge document storage is not configured", http.StatusServiceUnavailable, nil)
	}
	if err := l.requireActiveKnowledgeBase(l.ctx, tx, tenantID, kbID); err != nil {
		return contract.KnowledgeUploadVersionResult{}, err
	}
	filename, _, content, data, checksum, mimeType, err := l.readUpload(fileHeader, l.ctx)
	if err != nil {
		return contract.KnowledgeUploadVersionResult{}, err
	}
	now := time.Now().UTC()
	current, err := l.repo.Document(l.ctx, tx, tenantID, kbID, docID)
	if err != nil || current == nil {
		return contract.KnowledgeUploadVersionResult{}, knowledgeFail(apperrors.CodeDocumentNotFound, "document not found", http.StatusNotFound, err)
	}
	nextVersion := current.Version + 1
	storageKey := fmt.Sprintf("tenants/%s/knowledge-bases/%s/documents/%s/v%d/%s/%s", tenantID, kbID, docID, nextVersion, uuid.NewString(), filename)
	if _, err := l.storage.PutObject(l.ctx, l.bucket, storageKey, bytes.NewReader(data), int64(len(data)), minio.PutObjectOptions{ContentType: mimeType}); err != nil {
		return contract.KnowledgeUploadVersionResult{}, knowledgeFail(apperrors.CodeObjectStorageUploadFailed, "could not store knowledge document", http.StatusBadGateway, err)
	}
	input := contract.KnowledgeVersionUploadInput{TenantID: tenantID, KnowledgeBaseID: kbID, DocumentID: docID, Filename: filename, StorageKey: storageKey, MimeType: mimeType, FileSize: len(data), Checksum: checksum, Content: content, Now: now}
	job, savedVersion, err := l.repo.SaveUploadedVersion(l.ctx, tx, current, input)
	if err != nil {
		_ = l.storage.RemoveObject(context.Background(), l.bucket, storageKey, minio.RemoveObjectOptions{})
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return contract.KnowledgeUploadVersionResult{}, knowledgeFail(apperrors.CodeDocumentNotFound, "document not found", http.StatusNotFound, nil)
		}
		return contract.KnowledgeUploadVersionResult{}, knowledgeFail(apperrors.CodeDocumentVersionConflict, "document changed; retry the upload", http.StatusConflict, err)
	}
	return contract.KnowledgeUploadVersionResult{DocumentID: docID, Version: savedVersion, Filename: filename, Status: "queued", IndexJobID: job.ID}, nil
}

// ---------------------------------------------------------------- download

func (l *KnowledgeLogic) DownloadDocument(kbID, docID uuid.UUID) (contract.KnowledgeStoredObject, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if l.storage == nil {
		return contract.KnowledgeStoredObject{}, knowledgeFail(apperrors.CodeStorageNotConfigured, "knowledge document storage is not configured", http.StatusServiceUnavailable, nil)
	}
	doc, err := l.repo.Document(l.ctx, tx, tenantID, kbID, docID)
	if err != nil || doc == nil {
		return contract.KnowledgeStoredObject{}, knowledgeFail(apperrors.CodeDocumentNotFound, "document not found", http.StatusNotFound, err)
	}
	obj, err := l.storage.GetObject(l.ctx, l.bucket, doc.StorageKey, minio.GetObjectOptions{})
	if err != nil {
		return contract.KnowledgeStoredObject{}, knowledgeFail(apperrors.CodeObjectStorageReadFailed, "could not read stored document", http.StatusBadGateway, err)
	}
	if _, err := obj.Stat(); err != nil {
		_ = obj.Close()
		return contract.KnowledgeStoredObject{}, knowledgeFail(apperrors.CodeObjectNotFound, "stored document was not found", http.StatusNotFound, err)
	}
	return contract.KnowledgeStoredObject{Body: obj, MimeType: doc.MimeType, Filename: doc.Filename, FileSize: doc.FileSize}, nil
}

func (l *KnowledgeLogic) DownloadDocumentVersion(kbID, docID, versionID uuid.UUID) (contract.KnowledgeStoredObject, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if l.storage == nil {
		return contract.KnowledgeStoredObject{}, knowledgeFail(apperrors.CodeStorageNotConfigured, "knowledge document storage is not configured", http.StatusServiceUnavailable, nil)
	}
	version, err := l.repo.DocumentVersionForDownload(l.ctx, tx, tenantID, kbID, docID, versionID)
	if err != nil || version == nil {
		return contract.KnowledgeStoredObject{}, knowledgeFail(apperrors.CodeDocumentVersionNotFound, "document version not found", http.StatusNotFound, err)
	}
	obj, err := l.storage.GetObject(l.ctx, l.bucket, version.StorageKey, minio.GetObjectOptions{})
	if err != nil {
		return contract.KnowledgeStoredObject{}, knowledgeFail(apperrors.CodeObjectStorageReadFailed, "could not read stored document version", http.StatusBadGateway, err)
	}
	if _, err := obj.Stat(); err != nil {
		_ = obj.Close()
		return contract.KnowledgeStoredObject{}, knowledgeFail(apperrors.CodeObjectNotFound, "stored document version was not found", http.StatusNotFound, err)
	}
	return contract.KnowledgeStoredObject{Body: obj, MimeType: version.MimeType, Filename: version.Filename, FileSize: version.FileSize}, nil
}
