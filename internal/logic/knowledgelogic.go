// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/google/uuid"
	commonai "github.com/hayobert/omnidesk-ai/internal/common/ai"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gorm.io/gorm"
)

const maxKnowledgeDocumentBytes = 20 << 20 // 20 MiB
const maxExtractedDocumentBytes = 2 << 20  // 2 MiB

// MaxUploadBodyBytes 是 multipart 请求体的读取上限。
const MaxUploadBodyBytes = maxKnowledgeDocumentBytes + (1 << 20)

// KnowledgeLogic 实现 knowledge 模块的业务逻辑。
type KnowledgeLogic struct {
	ctx           context.Context
	repo          *repo.KnowledgeRepo
	encryptionKey string
	storage       *minio.Client
	bucket        string
}

// NewKnowledgeLogic 构造每请求一份的 KnowledgeLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewKnowledgeLogic(ctx context.Context) *KnowledgeLogic {
	in := infra.From(ctx)
	l := &KnowledgeLogic{ctx: ctx, repo: repo.NewKnowledgeRepo(), encryptionKey: in.Config.AIEncryptionKey}
	endpoint := strings.TrimSpace(os.Getenv("S3_ENDPOINT"))
	access, secret := strings.TrimSpace(os.Getenv("S3_ACCESS_KEY")), os.Getenv("S3_SECRET_KEY")
	l.bucket = strings.TrimSpace(os.Getenv("S3_BUCKET"))
	if endpoint == "" || access == "" || secret == "" || l.bucket == "" {
		return l
	}
	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(access, secret, ""),
		Secure: strings.EqualFold(os.Getenv("S3_USE_SSL"), "true"),
		Region: knowledgeEnvOr("S3_REGION", "us-east-1"),
	})
	if err == nil {
		l.storage = client
	}
	return l
}

func knowledgeEnvOr(key, fallback string) string {
	if value := strings.TrimSpace(os.Getenv(key)); value != "" {
		return value
	}
	return fallback
}

func (l *KnowledgeLogic) StorageConfigured() bool { return l.storage != nil }

// RequireActiveKnowledgeBase 供 handler 在解析请求体前校验知识库状态。
func (l *KnowledgeLogic) RequireActiveKnowledgeBase(kbID uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	return l.requireActiveKnowledgeBase(l.ctx, tx, tenantID, kbID)
}

func (l *KnowledgeLogic) requireActiveKnowledgeBase(ctx context.Context, tx *gorm.DB, tenantID, kbID uuid.UUID) error {
	kb, err := l.repo.ActiveKnowledgeBase(ctx, tx, tenantID, kbID)
	if err != nil || kb == nil {
		return knowledgeFail(apperrors.CodeKnowledgeNotFound, "knowledge base not found or disabled", http.StatusNotFound, err)
	}
	return nil
}

func knowledgeFail(code, message string, status int, err error) error {
	if err != nil {
		return apperrors.Wrap(code, message, status, err)
	}
	return apperrors.New(code, message, status)
}

// ---------------------------------------------------------------- knowledge bases

func (l *KnowledgeLogic) List() ([]model.KnowledgeBaseModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.ListKnowledgeBases(l.ctx, tx, tenantID)
	if err != nil {
		return nil, knowledgeFail(apperrors.CodeDatabase, "could not list knowledge bases", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *KnowledgeLogic) Create(name string, description *string) (model.KnowledgeBaseModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return model.KnowledgeBaseModel{}, knowledgeFail(apperrors.CodeInvalidName, "name must be 1 to 128 characters", http.StatusBadRequest, nil)
	}
	now := time.Now().UTC()
	item := model.KnowledgeBaseModel{ID: uuid.New(), TenantID: tenantID, Name: name, Description: description, Status: "active", CreatedAt: now, UpdatedAt: now}
	if err := l.repo.CreateKnowledgeBase(l.ctx, tx, &item); err != nil {
		return model.KnowledgeBaseModel{}, knowledgeFail(apperrors.CodeDatabase, "could not create knowledge base", http.StatusInternalServerError, err)
	}
	return item, nil
}

// Update 保留原有的名称校验、RowsAffected 判断和回读行为。
func (l *KnowledgeLogic) Update(id uuid.UUID, name string, description *string) (model.KnowledgeBaseModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 128 {
		return model.KnowledgeBaseModel{}, knowledgeFail(apperrors.CodeInvalidName, "name must be 1 to 128 characters", http.StatusBadRequest, nil)
	}
	affected, err := l.repo.UpdateKnowledgeBase(l.ctx, tx, tenantID, id, map[string]any{"name": name, "description": description, "updated_at": time.Now().UTC()})
	if err != nil {
		return model.KnowledgeBaseModel{}, knowledgeFail(apperrors.CodeDatabase, "could not update knowledge base", http.StatusInternalServerError, err)
	}
	if affected == 0 {
		return model.KnowledgeBaseModel{}, knowledgeFail(apperrors.CodeKnowledgeNotFound, "knowledge base not found", http.StatusNotFound, nil)
	}
	row, err := l.repo.KnowledgeBase(l.ctx, tx, tenantID, id)
	if err != nil || row == nil {
		return model.KnowledgeBaseModel{}, knowledgeFail(apperrors.CodeDatabase, "could not load knowledge base", http.StatusInternalServerError, err)
	}
	return *row, nil
}

func (l *KnowledgeLogic) SetStatus(id uuid.UUID, rawStatus string) (contract.KnowledgeStatusResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	status := strings.ToLower(strings.TrimSpace(rawStatus))
	if status != "active" && status != "disabled" {
		return contract.KnowledgeStatusResult{}, knowledgeFail(apperrors.CodeInvalidStatus, "status must be active or disabled", http.StatusBadRequest, nil)
	}
	err := l.repo.SetKnowledgeBaseStatus(l.ctx, tx, tenantID, id, status)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return contract.KnowledgeStatusResult{}, knowledgeFail(apperrors.CodeKnowledgeNotFound, "knowledge base not found", http.StatusNotFound, nil)
	}
	if err != nil {
		return contract.KnowledgeStatusResult{}, knowledgeFail(apperrors.CodeDatabase, "could not update knowledge base status", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeStatusResult{ID: id, Status: status}, nil
}

func (l *KnowledgeLogic) Delete(id uuid.UUID) (contract.KnowledgeStatusResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	err := l.repo.DeleteKnowledgeBase(l.ctx, tx, tenantID, id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return contract.KnowledgeStatusResult{}, knowledgeFail(apperrors.CodeKnowledgeNotFound, "knowledge base not found", http.StatusNotFound, nil)
	}
	if err != nil {
		return contract.KnowledgeStatusResult{}, knowledgeFail(apperrors.CodeDatabase, "could not disable knowledge base", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeStatusResult{ID: id, Status: "disabled"}, nil
}

func (l *KnowledgeLogic) DeleteDocument(kbID, docID uuid.UUID) (contract.KnowledgeStatusResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	err := l.repo.DeleteDocument(l.ctx, tx, tenantID, kbID, docID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return contract.KnowledgeStatusResult{}, knowledgeFail(apperrors.CodeDocumentNotFound, "document not found", http.StatusNotFound, nil)
	}
	if err != nil {
		return contract.KnowledgeStatusResult{}, knowledgeFail(apperrors.CodeDatabase, "could not delete document", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeStatusResult{ID: docID, Status: "deleted"}, nil
}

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

// ---------------------------------------------------------------- search & listings

func (l *KnowledgeLogic) Search(db *gorm.DB, tenantID, kbID uuid.UUID, query string, topK int) (contract.KnowledgeSearchPage, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 4000 {
		return contract.KnowledgeSearchPage{}, knowledgeFail(apperrors.CodeInvalidQuery, "query must be 1 to 4000 characters", http.StatusBadRequest, nil)
	}
	if topK == 0 {
		topK = 5
	}
	if topK < 1 || topK > 20 {
		return contract.KnowledgeSearchPage{}, knowledgeFail(apperrors.CodeInvalidTopK, "top_k must be between 1 and 20", http.StatusBadRequest, nil)
	}
	results, mode, err := l.SearchTenantDetailed(l.ctx, db, tenantID, &kbID, l.encryptionKey, query, topK)
	if err != nil {
		return contract.KnowledgeSearchPage{}, knowledgeFail(apperrors.CodeKnowledgeSearchFailed, "could not execute knowledge search", http.StatusServiceUnavailable, err)
	}
	return contract.KnowledgeSearchPage{Items: results, Query: query, TopK: topK, Mode: mode}, nil
}

func (l *KnowledgeLogic) ListDocuments(kbID uuid.UUID, rawStatus, keyword string, page, pageSize int) (contract.KnowledgeDocumentPage, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	status := strings.TrimSpace(rawStatus)
	if status != "" {
		switch status {
		case "uploaded", "processing", "indexed", "failed":
		default:
			return contract.KnowledgeDocumentPage{}, knowledgeFail(apperrors.CodeInvalidStatus, "unsupported document status", http.StatusBadRequest, nil)
		}
	}
	keyword = strings.TrimSpace(keyword)
	total, err := l.repo.CountDocuments(l.ctx, tx, tenantID, kbID, status, keyword)
	if err != nil {
		return contract.KnowledgeDocumentPage{}, knowledgeFail(apperrors.CodeDatabase, "could not count documents", http.StatusInternalServerError, err)
	}
	rows, err := l.repo.ListDocuments(l.ctx, tx, tenantID, kbID, status, keyword, page, pageSize)
	if err != nil {
		return contract.KnowledgeDocumentPage{}, knowledgeFail(apperrors.CodeDatabase, "could not list documents", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeDocumentPage{Items: rows, Page: page, PageSize: pageSize, Total: total, TotalPages: pagination.TotalPages(total, pageSize)}, nil
}

func statusCounts(rows []contract.KnowledgeStatusCount) map[string]int64 {
	out := map[string]int64{"uploaded": 0, "processing": 0, "indexed": 0, "failed": 0, "queued": 0, "completed": 0}
	for _, row := range rows {
		out[row.Status] = row.Count
	}
	return out
}

func (l *KnowledgeLogic) IndexStats(kbID uuid.UUID) (contract.KnowledgeIndexStats, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	kb, err := l.repo.KnowledgeBase(l.ctx, tx, tenantID, kbID)
	if err != nil || kb == nil {
		return contract.KnowledgeIndexStats{}, knowledgeFail(apperrors.CodeKnowledgeNotFound, "knowledge base not found", http.StatusNotFound, err)
	}
	docs, err := l.repo.DocumentStatusCounts(l.ctx, tx, tenantID, kbID)
	if err != nil {
		return contract.KnowledgeIndexStats{}, knowledgeFail(apperrors.CodeDatabase, "could not load document statistics", http.StatusInternalServerError, err)
	}
	jobs, err := l.repo.JobStatusCounts(l.ctx, tx, tenantID, kbID)
	if err != nil {
		return contract.KnowledgeIndexStats{}, knowledgeFail(apperrors.CodeDatabase, "could not load indexing statistics", http.StatusInternalServerError, err)
	}
	chunks, err := l.repo.CountChunks(l.ctx, tx, tenantID, kbID)
	if err != nil {
		return contract.KnowledgeIndexStats{}, knowledgeFail(apperrors.CodeDatabase, "could not count indexed chunks", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeIndexStats{KnowledgeBaseID: kbID, Documents: statusCounts(docs), Jobs: statusCounts(jobs), Chunks: chunks}, nil
}

func (l *KnowledgeLogic) IndexJobs(kbID uuid.UUID, page, pageSize int) (contract.KnowledgeIndexJobsPage, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	total, err := l.repo.CountIndexJobs(l.ctx, tx, tenantID, kbID)
	if err != nil {
		return contract.KnowledgeIndexJobsPage{}, knowledgeFail(apperrors.CodeDatabase, "could not count indexing jobs", http.StatusInternalServerError, err)
	}
	rows, err := l.repo.ListIndexJobs(l.ctx, tx, tenantID, kbID, page, pageSize)
	if err != nil {
		return contract.KnowledgeIndexJobsPage{}, knowledgeFail(apperrors.CodeDatabase, "could not list indexing jobs", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeIndexJobsPage{Items: rows, Page: page, PageSize: pageSize, Total: total, TotalPages: pagination.TotalPages(total, pageSize)}, nil
}

// ReindexDocument 复用已有任务，不删除当前可检索分块。
func (l *KnowledgeLogic) ReindexDocument(kbID, docID uuid.UUID) (contract.KnowledgeQueuedResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	job, err := l.repo.ReindexDocument(l.ctx, tx, tenantID, kbID, docID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return contract.KnowledgeQueuedResult{}, knowledgeFail(apperrors.CodeDocumentNotFound, "document not found", http.StatusNotFound, nil)
	}
	if err != nil {
		return contract.KnowledgeQueuedResult{}, knowledgeFail(apperrors.CodeReindexNotAvailable, err.Error(), http.StatusBadRequest, err)
	}
	return contract.KnowledgeQueuedResult{JobID: job.ID, DocumentID: docID, Status: job.Status}, nil
}

func (l *KnowledgeLogic) RetryFailed(kbID uuid.UUID) (contract.KnowledgeRetryResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	created, err := l.repo.RetryFailed(l.ctx, tx, tenantID, kbID)
	if err != nil {
		return contract.KnowledgeRetryResult{}, knowledgeFail(apperrors.CodeDatabase, "could not retry failed indexing jobs", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeRetryResult{Queued: created}, nil
}

func (l *KnowledgeLogic) ListDocumentVersions(kbID, docID uuid.UUID) (contract.KnowledgeDocumentVersionsResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	doc, err := l.repo.Document(l.ctx, tx, tenantID, kbID, docID)
	if err != nil || doc == nil {
		return contract.KnowledgeDocumentVersionsResult{}, knowledgeFail(apperrors.CodeDocumentNotFound, "document not found", http.StatusNotFound, err)
	}
	rows, err := l.repo.ListDocumentVersionsMeta(l.ctx, tx, tenantID, docID)
	if err != nil {
		return contract.KnowledgeDocumentVersionsResult{}, knowledgeFail(apperrors.CodeDatabase, "could not list document versions", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeDocumentVersionsResult{CurrentVersion: doc.Version, Items: rows}, nil
}

func (l *KnowledgeLogic) RestoreDocumentVersion(kbID, docID, versionID uuid.UUID) (contract.KnowledgeRestoreResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	job, nextVersion, err := l.repo.RestoreDocumentVersion(l.ctx, tx, tenantID, kbID, docID, versionID)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return contract.KnowledgeRestoreResult{}, knowledgeFail(apperrors.CodeDocumentVersionNotFound, "document or version not found", http.StatusNotFound, nil)
	}
	if err != nil {
		return contract.KnowledgeRestoreResult{}, knowledgeFail(apperrors.CodeVersionRestoreFailed, "could not restore document version", http.StatusInternalServerError, err)
	}
	return contract.KnowledgeRestoreResult{DocumentID: docID, Version: nextVersion, IndexJobID: job.ID, Status: job.Status}, nil
}

// ---- merged from crypto.go ----

// decryptCredential 保持历史凭据解密格式与 AAD；加解密核心复用 security 包。
func decryptCredential(rawKey string, ciphertext []byte) (string, error) {
	key, err := security.ParseAES256Key(rawKey)
	if err != nil {
		return "", errors.New("AI credential encryption key is invalid")
	}
	gcm, err := security.NewGCM(key)
	if err != nil {
		return "", errors.New("AI credential encryption key is invalid")
	}
	if len(ciphertext) < gcm.NonceSize()+gcm.Overhead() {
		return "", errors.New("encrypted AI credential is malformed")
	}
	nonce, body := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, body, []byte(security.AADModelCredential))
	if err != nil {
		return "", errors.New("could not decrypt AI credential")
	}
	return string(plain), nil
}

// ---- merged from embedding.go ----

// EmbedTexts 保留按 tenant 查询 embedding 配置的能力。
func EmbedTexts(ctx context.Context, db *gorm.DB, tenantIDString, encryptionKey string, texts []string) ([][]float32, string, string, error) {
	var cfg model.AIModelConfigModel
	if err := db.Where("tenant_id = ? AND purpose = 'embedding' AND status = 'active'", tenantIDString).Order("is_default DESC, created_at DESC").First(&cfg).Error; err != nil {
		return nil, "", "", errors.New("no active embedding model is configured")
	}
	return EmbedTextsWithConfig(ctx, cfg, encryptionKey, texts)
}

// EmbedTextsWithConfig 解密凭据后调用公共 embedding provider 客户端。
func EmbedTextsWithConfig(ctx context.Context, cfg model.AIModelConfigModel, encryptionKey string, texts []string) ([][]float32, string, string, error) {
	apiKey := ""
	if len(cfg.EncryptedCredentials) > 0 {
		var err error
		apiKey, err = decryptCredential(encryptionKey, cfg.EncryptedCredentials)
		if err != nil {
			return nil, "", "", err
		}
	}
	return commonai.Embed(ctx, commonai.ModelConfig{Provider: cfg.Provider, ModelName: cfg.ModelName, BaseURL: cfg.BaseURL}, apiKey, texts)
}

// ---- merged from rerank.go ----

type rerankRequest struct {
	Model     string   `json:"model"`
	Query     string   `json:"query"`
	Documents []string `json:"documents"`
	TopN      int      `json:"top_n"`
}

type rerankResponse struct {
	Results []struct {
		Index          int     `json:"index"`
		RelevanceScore float64 `json:"relevance_score"`
	} `json:"results"`
}

// rerankSearchResults 调用 Cohere 兼容的 /rerank 端点；配置存在但调用失败时返回显式错误。
func rerankSearchResults(ctx context.Context, cfg model.AIModelConfigModel, encryptionKey, query string, candidates []contract.KnowledgeSearchResult, topK int) ([]contract.KnowledgeSearchResult, error) {
	if len(candidates) == 0 {
		return candidates, nil
	}
	baseURL := ""
	if cfg.BaseURL != nil {
		baseURL = strings.TrimRight(strings.TrimSpace(*cfg.BaseURL), "/")
	}
	if baseURL == "" {
		return nil, errors.New("rerank model base_url is not configured")
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return nil, errors.New("rerank model base_url is invalid")
	}
	if parsed.Scheme == "http" && !strings.EqualFold(parsed.Hostname(), "localhost") && !strings.EqualFold(parsed.Hostname(), "127.0.0.1") && !strings.EqualFold(cfg.Provider, "ollama") && !strings.EqualFold(cfg.Provider, "openai-compatible") {
		return nil, errors.New("non-local rerank provider must use HTTPS")
	}
	apiKey := ""
	if len(cfg.EncryptedCredentials) > 0 {
		apiKey, err = decryptCredential(encryptionKey, cfg.EncryptedCredentials)
		if err != nil {
			return nil, err
		}
	}
	documents := make([]string, len(candidates))
	for i := range candidates {
		documents[i] = candidates[i].Content
	}
	if topK < 1 {
		topK = 5
	}
	if topK > len(documents) {
		topK = len(documents)
	}
	body, err := json.Marshal(rerankRequest{Model: cfg.ModelName, Query: query, Documents: documents, TopN: topK})
	if err != nil {
		return nil, err
	}
	endpoint := baseURL + "/rerank"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	client := &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("rerank provider request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("rerank provider returned HTTP %d", resp.StatusCode)
	}
	var decoded rerankResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("decode rerank response: %w", err)
	}
	if len(decoded.Results) == 0 {
		return []contract.KnowledgeSearchResult{}, nil
	}
	seen := make(map[int]struct{}, len(decoded.Results))
	out := make([]contract.KnowledgeSearchResult, 0, len(decoded.Results))
	for _, result := range decoded.Results {
		if result.Index < 0 || result.Index >= len(candidates) || result.RelevanceScore < 0 || result.RelevanceScore > 1 {
			return nil, errors.New("rerank provider returned an invalid result")
		}
		if _, exists := seen[result.Index]; exists {
			return nil, errors.New("rerank provider returned duplicate result indices")
		}
		seen[result.Index] = struct{}{}
		item := candidates[result.Index]
		item.Score = result.RelevanceScore
		item.Source += "+rerank"
		out = append(out, item)
	}
	return out, nil
}

// ---- merged from search.go ----

// SearchTenant keeps the shared RAG entry point used by AI tools.
func (l *KnowledgeLogic) SearchTenant(ctx context.Context, db *gorm.DB, tenantID uuid.UUID, knowledgeBaseID *uuid.UUID, encryptionKey, query string, topK int) ([]contract.KnowledgeSearchResult, error) {
	items, _, err := l.SearchTenantDetailed(ctx, db, tenantID, knowledgeBaseID, encryptionKey, query, topK)
	return items, err
}

// SearchTenantDetailed fuses vector and PostgreSQL lexical retrieval with
// reciprocal-rank fusion. It falls back to lexical retrieval when no embedding
// model is configured, so a tenant can still find exact policy/product terms.
// db 是 root 连接；repo 在每个短事务内显式设置 tenant context，保持原有的连接释放行为。
func (l *KnowledgeLogic) SearchTenantDetailed(ctx context.Context, db *gorm.DB, tenantID uuid.UUID, knowledgeBaseID *uuid.UUID, encryptionKey, query string, topK int) ([]contract.KnowledgeSearchResult, string, error) {
	query = strings.TrimSpace(query)
	if query == "" || len(query) > 4000 {
		return nil, "", errors.New("query must be between 1 and 4000 characters")
	}
	if topK < 1 || topK > 20 {
		return nil, "", errors.New("top_k must be between 1 and 20")
	}
	candidateLimit := topK * 4
	if candidateLimit < 20 {
		candidateLimit = 20
	}

	lexical, err := l.repo.SearchLexical(ctx, db, tenantID, knowledgeBaseID, query, candidateLimit)
	if err != nil {
		return nil, "", err
	}
	embeddingConfig, rerankConfig, err := l.repo.SearchConfigs(ctx, db, tenantID)
	if err != nil {
		return nil, "", err
	}

	semantic := make([]contract.KnowledgeSearchCandidate, 0, candidateLimit)
	mode := "lexical"
	if embeddingConfig != nil {
		vectors, provider, modelName, embedErr := EmbedTextsWithConfig(ctx, *embeddingConfig, encryptionKey, []string{query})
		if embedErr != nil {
			return nil, "", embedErr
		}
		if len(vectors) != 1 || len(vectors[0]) == 0 {
			return nil, "", errors.New("embedding provider returned an invalid query vector")
		}
		mode = "hybrid"
		semantic, err = l.repo.SearchSemantic(ctx, db, tenantID, knowledgeBaseID, vectors[0], provider, modelName, candidateLimit)
		if err != nil {
			return nil, "", err
		}
	}

	type fused struct {
		item  contract.KnowledgeSearchResult
		vRank int
		lRank int
	}
	byID := make(map[uuid.UUID]*fused, len(semantic)+len(lexical))
	for _, item := range semantic {
		entry := &fused{item: item.KnowledgeSearchResult, vRank: item.Rank}
		entry.item.SemanticScore = item.SemanticScore
		entry.item.Source = "vector"
		byID[item.ChunkID] = entry
	}
	for _, item := range lexical {
		entry := byID[item.ChunkID]
		if entry == nil {
			entry = &fused{item: item.KnowledgeSearchResult}
			byID[item.ChunkID] = entry
		}
		entry.lRank = item.Rank
		entry.item.LexicalScore = item.LexicalScore
		if entry.vRank > 0 {
			entry.item.Source = "hybrid"
		} else {
			entry.item.Source = "lexical"
		}
	}
	fusedItems := make([]contract.KnowledgeSearchResult, 0, len(byID))
	for _, entry := range byID {
		entry.item.Score = reciprocalRankScore(entry.vRank, entry.lRank)
		fusedItems = append(fusedItems, entry.item)
	}
	slices.SortStableFunc(fusedItems, func(a, b contract.KnowledgeSearchResult) int { return cmp.Compare(b.Score, a.Score) })
	// 阈值只用于 RRF 融合分数（0~1，命中任一路通常 >=0.5）。
	// Rerank 返回的 relevance_score 是另一套尺度，不能再套同一阈值，
	// 否则中文长问题会被全部过滤掉，表现为“检索没反应”。
	minScore := 0.25
	if raw := strings.TrimSpace(os.Getenv("KNOWLEDGE_MIN_SCORE")); raw != "" {
		if parsed, parseErr := strconv.ParseFloat(raw, 64); parseErr == nil && parsed >= 0 && parsed <= 1 {
			minScore = parsed
		}
	}
	filtered := make([]contract.KnowledgeSearchResult, 0, len(fusedItems))
	for _, item := range fusedItems {
		if item.Score >= minScore {
			filtered = append(filtered, item)
		}
	}
	if rerankConfig != nil && len(filtered) > 1 {
		filtered, err = rerankSearchResults(ctx, *rerankConfig, encryptionKey, query, filtered, topK)
		if err != nil {
			return nil, "", err
		}
		mode += "+rerank"
	}
	if len(filtered) > topK {
		filtered = filtered[:topK]
	}
	if filtered == nil {
		filtered = []contract.KnowledgeSearchResult{}
	}

	metadata, _ := json.Marshal(map[string]any{"top_k": topK, "mode": mode, "candidate_limit": candidateLimit})
	_ = l.repo.RecordRagQuery(ctx, db, tenantID, metadata)
	return filtered, mode, nil
}

func reciprocalRankScore(vectorRank, lexicalRank int) float64 {
	score := 0.0
	if vectorRank > 0 {
		score += 0.5 * (61.0 / (60.0 + float64(vectorRank)))
	}
	if lexicalRank > 0 {
		score += 0.5 * (61.0 / (60.0 + float64(lexicalRank)))
	}
	return score
}

// ---- merged from text.go ----

// SplitText 按 rune 切分文本，优先在句子边界结束，保留重叠窗口。
func SplitText(s string, maxRunes, overlap int) []string {
	r := []rune(strings.TrimSpace(s))
	if len(r) == 0 {
		return nil
	}
	if maxRunes < 1 {
		maxRunes = 1200
	}
	if overlap < 0 {
		overlap = 0
	}
	if overlap >= maxRunes {
		overlap = maxRunes / 8
	}
	var out []string
	for start := 0; start < len(r); {
		end := start + maxRunes
		if end > len(r) {
			end = len(r)
		}
		if end < len(r) {
			minBoundary := start + maxRunes*3/4
			for i := end - 1; i >= minBoundary; i-- {
				if r[i] == '\n' || r[i] == '。' || r[i] == '！' || r[i] == '？' || r[i] == '.' || r[i] == '!' || r[i] == '?' || r[i] == '；' || r[i] == ';' {
					end = i + 1
					break
				}
			}
		}
		part := strings.TrimSpace(string(r[start:end]))
		if part != "" {
			out = append(out, part)
		}
		if end == len(r) {
			break
		}
		next := end - overlap
		if next <= start {
			next = end
		}
		start = next
	}
	return out
}

// SupportedExtension 判断文件扩展名是否允许上传。
func SupportedExtension(ext string) bool {
	switch ext {
	case ".pdf", ".docx", ".xlsx", ".txt", ".md", ".csv":
		return true
	}
	return false
}

// ValidFileSignature 校验文件内容签名与扩展名是否匹配。
func ValidFileSignature(ext string, data []byte) bool {
	switch ext {
	case ".pdf":
		return len(data) >= 5 && string(data[:5]) == "%PDF-"
	case ".docx", ".xlsx":
		return len(data) >= 4 && bytes.Equal(data[:4], []byte{'P', 'K', 3, 4})
	case ".txt", ".md", ".csv":
		return utf8.Valid(data)
	}
	return false
}

// MimeType 返回扩展名对应的 MIME 类型。
func MimeType(ext string) string {
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".csv":
		return "text/csv; charset=utf-8"
	case ".md":
		return "text/markdown; charset=utf-8"
	default:
		return "text/plain; charset=utf-8"
	}
}
