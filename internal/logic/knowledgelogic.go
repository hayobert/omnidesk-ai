// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"errors"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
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
