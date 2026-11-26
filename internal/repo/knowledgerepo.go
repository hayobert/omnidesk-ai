// Package repo contains the repo layer for OmniDesk AI.
// 租户事务由调用方通过 tx 传入；search/worker 使用 root db 时在事务内显式设置 tenant context。
package repo

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// KnowledgeRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type KnowledgeRepo struct{}

// NewKnowledgeRepo 构造 knowledge 模块的 KnowledgeRepo。
func NewKnowledgeRepo() *KnowledgeRepo { return &KnowledgeRepo{} }

// ---------------------------------------------------------------- knowledge bases

func (r *KnowledgeRepo) ListKnowledgeBases(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) ([]model.KnowledgeBaseModel, error) {
	var rows []model.KnowledgeBaseModel
	err := tx.WithContext(ctx).Where("tenant_id=?", tenantID).Order("created_at DESC").Find(&rows).Error
	return rows, err
}

func (r *KnowledgeRepo) CreateKnowledgeBase(ctx context.Context, tx *gorm.DB, item *model.KnowledgeBaseModel) error {
	return tx.WithContext(ctx).Create(item).Error
}

// UpdateKnowledgeBase 返回 RowsAffected，由 logic 决定 404 语义。
func (r *KnowledgeRepo) UpdateKnowledgeBase(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID, updates map[string]any) (int64, error) {
	result := tx.WithContext(ctx).Model(&model.KnowledgeBaseModel{}).Where("tenant_id = ? AND id = ?", tenantID, id).Updates(updates)
	return result.RowsAffected, result.Error
}

// KnowledgeBase 返回租户下指定知识库，不存在时返回 (nil, nil)。
func (r *KnowledgeRepo) KnowledgeBase(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.KnowledgeBaseModel, error) {
	var row model.KnowledgeBaseModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// ActiveKnowledgeBase 返回 active 状态的知识库，不存在时返回 nil（不视为错误）。
func (r *KnowledgeRepo) ActiveKnowledgeBase(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.KnowledgeBaseModel, error) {
	var kb model.KnowledgeBaseModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND id=? AND status='active'", tenantID, id).First(&kb).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &kb, nil
}

// SetKnowledgeBaseStatus 保留原有的嵌套事务、任务重置与待索引文档补队行为。
func (r *KnowledgeRepo) SetKnowledgeBaseStatus(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID, status string) error {
	return tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		result := t.Model(&model.KnowledgeBaseModel{}).Where("tenant_id=? AND id=?", tenantID, id).Updates(map[string]any{"status": status, "updated_at": time.Now().UTC()})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if status == "disabled" {
			if err := t.Model(&model.KnowledgeIndexJobModel{}).Where("tenant_id=? AND knowledge_base_id=? AND status IN ?", tenantID, id, []string{"queued", "processing"}).Updates(map[string]any{"status": "failed", "last_error": "Indexing paused because the knowledge base was disabled", "locked_at": nil, "completed_at": time.Now().UTC()}).Error; err != nil {
				return err
			}
			return t.Model(&model.DocumentModel{}).Where("tenant_id=? AND knowledge_base_id=? AND status='processing' AND deleted_at IS NULL", tenantID, id).Updates(map[string]any{"status": "uploaded", "updated_at": time.Now().UTC()}).Error
		}
		var docs []model.DocumentModel
		if err := t.Where("tenant_id=? AND knowledge_base_id=? AND status IN ? AND deleted_at IS NULL AND extracted_text IS NOT NULL", tenantID, id, []string{"uploaded", "failed"}).Find(&docs).Error; err != nil {
			return err
		}
		for _, doc := range docs {
			now := time.Now().UTC()
			job := model.KnowledgeIndexJobModel{ID: uuid.New(), TenantID: tenantID, KnowledgeBaseID: id, DocumentID: doc.ID, Status: "queued", AvailableAt: now, CreatedAt: now}
			if err := t.Clauses(clause.OnConflict{DoNothing: true}).Create(&job).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

// DeleteKnowledgeBase 保留原有的软删除文档、取消任务与删除分块逻辑。
func (r *KnowledgeRepo) DeleteKnowledgeBase(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) error {
	now := time.Now().UTC()
	return tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		res := t.Model(&model.KnowledgeBaseModel{}).Where("tenant_id = ? AND id = ?", tenantID, id).Updates(map[string]any{"status": "disabled", "updated_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := t.Model(&model.DocumentModel{}).Where("tenant_id = ? AND knowledge_base_id = ? AND deleted_at IS NULL", tenantID, id).Updates(map[string]any{"status": "deleted", "deleted_at": now, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := t.Model(&model.KnowledgeIndexJobModel{}).Where("tenant_id = ? AND knowledge_base_id = ? AND status IN ?", tenantID, id, []string{"queued", "processing"}).Updates(map[string]any{"status": "failed", "last_error": "Indexing cancelled because the knowledge base was deleted", "locked_at": nil, "completed_at": now}).Error; err != nil {
			return err
		}
		return t.Where("tenant_id = ? AND knowledge_base_id = ?", tenantID, id).Delete(&model.DocumentChunkModel{}).Error
	})
}

// ---------------------------------------------------------------- documents

func (r *KnowledgeRepo) DeleteDocument(ctx context.Context, tx *gorm.DB, tenantID, kbID, docID uuid.UUID) error {
	now := time.Now().UTC()
	return tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		res := t.Model(&model.DocumentModel{}).Where("tenant_id = ? AND knowledge_base_id = ? AND id = ? AND deleted_at IS NULL", tenantID, kbID, docID).Updates(map[string]any{"status": "deleted", "deleted_at": now, "updated_at": now})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return gorm.ErrRecordNotFound
		}
		if err := t.Where("tenant_id = ? AND knowledge_base_id = ? AND document_id = ?", tenantID, kbID, docID).Delete(&model.DocumentChunkModel{}).Error; err != nil {
			return err
		}
		return t.Model(&model.KnowledgeIndexJobModel{}).Where("tenant_id = ? AND document_id = ? AND status IN ?", tenantID, docID, []string{"queued", "processing"}).Updates(map[string]any{"status": "failed", "last_error": "Indexing cancelled because the document was deleted", "locked_at": nil, "completed_at": now}).Error
	})
}

// Document 返回未删除的文档，不存在时返回 (nil, nil)。
func (r *KnowledgeRepo) Document(ctx context.Context, tx *gorm.DB, tenantID, kbID, docID uuid.UUID) (*model.DocumentModel, error) {
	var doc model.DocumentModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND knowledge_base_id=? AND id=? AND deleted_at IS NULL", tenantID, kbID, docID).First(&doc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

// DocumentForUpdate 在租户事务内加行锁，不存在时返回 (nil, nil)。
func (r *KnowledgeRepo) DocumentForUpdate(ctx context.Context, tx *gorm.DB, tenantID, kbID, docID uuid.UUID) (*model.DocumentModel, error) {
	var doc model.DocumentModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).Where("tenant_id=? AND knowledge_base_id=? AND id=? AND deleted_at IS NULL", tenantID, kbID, docID).First(&doc).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &doc, nil
}

// CreateIngestedDocument 在同一个租户事务内写入文档、索引任务、初始版本与用量记录。
func (r *KnowledgeRepo) CreateIngestedDocument(ctx context.Context, tx *gorm.DB, doc *model.DocumentModel, job *model.KnowledgeIndexJobModel, version *model.DocumentVersionModel, usage *model.UsageRecordModel) error {
	return tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		if err := t.Create(doc).Error; err != nil {
			return err
		}
		if err := t.Create(job).Error; err != nil {
			return err
		}
		if err := t.Create(version).Error; err != nil {
			return err
		}
		return t.Create(usage).Error
	})
}

// CreateUploadedDocument 与 CreateIngestedDocument SQL 相同，保留独立方法名便于调用方表达语义。
func (r *KnowledgeRepo) CreateUploadedDocument(ctx context.Context, tx *gorm.DB, doc *model.DocumentModel, job *model.KnowledgeIndexJobModel, version *model.DocumentVersionModel, usage *model.UsageRecordModel) error {
	return r.CreateIngestedDocument(ctx, tx, doc, job, version, usage)
}

// SaveUploadedVersion 保存新版本替换流程：锁定当前文档、归档旧版本、取消旧任务、更新文档并创建新版本与任务。
func (r *KnowledgeRepo) SaveUploadedVersion(ctx context.Context, tx *gorm.DB, current *model.DocumentModel, input contract.KnowledgeVersionUploadInput) (model.KnowledgeIndexJobModel, int32, error) {
	var job model.KnowledgeIndexJobModel
	var nextVersion int32
	err := tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var locked model.DocumentModel
		if err := t.Clauses(clause.Locking{Strength: "UPDATE"}).Where("tenant_id=? AND knowledge_base_id=? AND id=? AND deleted_at IS NULL", input.TenantID, input.KnowledgeBaseID, input.DocumentID).First(&locked).Error; err != nil {
			return err
		}
		if locked.Version != current.Version {
			return errors.New("document changed while a new version was being uploaded")
		}
		if err := t.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "tenant_id"}, {Name: "document_id"}, {Name: "version"}}, DoNothing: true}).Create(&model.DocumentVersionModel{ID: uuid.New(), TenantID: input.TenantID, DocumentID: input.DocumentID, Version: locked.Version, Filename: locked.Filename, StorageKey: locked.StorageKey, MimeType: locked.MimeType, FileSize: locked.FileSize, ChecksumSha256: locked.ChecksumSha256, ExtractedText: locked.ExtractedText, CreatedAt: locked.UpdatedAt}).Error; err != nil {
			return err
		}
		if err := t.Model(&model.KnowledgeIndexJobModel{}).Where("tenant_id=? AND document_id=? AND status IN ?", input.TenantID, input.DocumentID, []string{"queued", "processing"}).Updates(map[string]any{"status": "failed", "last_error": "Superseded by a newer document version", "locked_at": nil, "completed_at": input.Now}).Error; err != nil {
			return err
		}
		if err := t.Model(&locked).Updates(map[string]any{"filename": input.Filename, "storage_key": input.StorageKey, "mime_type": input.MimeType, "file_size": input.FileSize, "checksum_sha256": input.Checksum, "extracted_text": input.Content, "version": locked.Version + 1, "status": "uploaded", "error_message": nil, "updated_at": input.Now}).Error; err != nil {
			return err
		}
		if err := t.Create(&model.DocumentVersionModel{ID: uuid.New(), TenantID: input.TenantID, DocumentID: input.DocumentID, Version: locked.Version + 1, Filename: input.Filename, StorageKey: input.StorageKey, MimeType: input.MimeType, FileSize: int64(input.FileSize), ChecksumSha256: &input.Checksum, ExtractedText: &input.Content, CreatedAt: input.Now}).Error; err != nil {
			return err
		}
		nextVersion = locked.Version + 1
		job = model.KnowledgeIndexJobModel{ID: uuid.New(), TenantID: input.TenantID, KnowledgeBaseID: input.KnowledgeBaseID, DocumentID: input.DocumentID, Status: "queued", AvailableAt: input.Now, CreatedAt: input.Now}
		return t.Create(&job).Error
	})
	return job, nextVersion, err
}

// DocumentVersionForDownload 保留原有的 join 查询，不存在时返回 (nil, nil)。
func (r *KnowledgeRepo) DocumentVersionForDownload(ctx context.Context, tx *gorm.DB, tenantID, kbID, docID, versionID uuid.UUID) (*model.DocumentVersionModel, error) {
	var version model.DocumentVersionModel
	err := tx.WithContext(ctx).Table("document_versions").Joins("JOIN documents d ON d.tenant_id=document_versions.tenant_id AND d.id=document_versions.document_id").Where("document_versions.tenant_id=? AND d.knowledge_base_id=? AND document_versions.document_id=? AND document_versions.id=? AND d.deleted_at IS NULL", tenantID, kbID, docID, versionID).Select("document_versions.*").First(&version).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &version, nil
}

func (r *KnowledgeRepo) ListDocumentVersionsMeta(ctx context.Context, tx *gorm.DB, tenantID, docID uuid.UUID) ([]model.DocumentVersionModel, error) {
	var rows []model.DocumentVersionModel
	err := tx.WithContext(ctx).Select("id,tenant_id,document_id,version,filename,mime_type,file_size,checksum_sha256,created_at").Where("tenant_id=? AND document_id=?", tenantID, docID).Order("version DESC").Find(&rows).Error
	return rows, err
}

// RestoreDocumentVersion 保留原有事务内的版本快照、任务取消与文档恢复 SQL。
func (r *KnowledgeRepo) RestoreDocumentVersion(ctx context.Context, tx *gorm.DB, tenantID, kbID, docID, versionID uuid.UUID) (model.KnowledgeIndexJobModel, int32, error) {
	var job model.KnowledgeIndexJobModel
	var nextVersion int32
	err := tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var doc model.DocumentModel
		if err := t.Clauses(clause.Locking{Strength: "UPDATE"}).Where("tenant_id=? AND knowledge_base_id=? AND id=? AND deleted_at IS NULL", tenantID, kbID, docID).First(&doc).Error; err != nil {
			return err
		}
		var version model.DocumentVersionModel
		if err := t.Where("tenant_id=? AND document_id=? AND id=?", tenantID, docID, versionID).First(&version).Error; err != nil {
			return err
		}
		if err := t.Clauses(clause.OnConflict{Columns: []clause.Column{{Name: "tenant_id"}, {Name: "document_id"}, {Name: "version"}}, DoNothing: true}).Create(&model.DocumentVersionModel{ID: uuid.New(), TenantID: tenantID, DocumentID: docID, Version: doc.Version, Filename: doc.Filename, StorageKey: doc.StorageKey, MimeType: doc.MimeType, FileSize: doc.FileSize, ChecksumSha256: doc.ChecksumSha256, ExtractedText: doc.ExtractedText, CreatedAt: doc.UpdatedAt}).Error; err != nil {
			return err
		}
		now := time.Now().UTC()
		if err := t.Model(&model.KnowledgeIndexJobModel{}).Where("tenant_id=? AND document_id=? AND status IN ?", tenantID, docID, []string{"queued", "processing"}).Updates(map[string]any{"status": "failed", "last_error": "Superseded by a restored document version", "locked_at": nil, "completed_at": now}).Error; err != nil {
			return err
		}
		nextVersion = doc.Version + 1
		if err := t.Model(&doc).Updates(map[string]any{"filename": version.Filename, "storage_key": version.StorageKey, "mime_type": version.MimeType, "file_size": version.FileSize, "checksum_sha256": version.ChecksumSha256, "extracted_text": version.ExtractedText, "version": nextVersion, "status": "uploaded", "error_message": nil, "updated_at": now}).Error; err != nil {
			return err
		}
		job = model.KnowledgeIndexJobModel{ID: uuid.New(), TenantID: tenantID, KnowledgeBaseID: kbID, DocumentID: docID, Status: "queued", AvailableAt: now, CreatedAt: now}
		if err := t.Create(&job).Error; err != nil {
			return err
		}
		return t.Create(&model.DocumentVersionModel{ID: uuid.New(), TenantID: tenantID, DocumentID: docID, Version: nextVersion, Filename: version.Filename, StorageKey: version.StorageKey, MimeType: version.MimeType, FileSize: version.FileSize, ChecksumSha256: version.ChecksumSha256, ExtractedText: version.ExtractedText, CreatedAt: now}).Error
	})
	return job, nextVersion, err
}

// ---------------------------------------------------------------- listings & stats

func (r *KnowledgeRepo) CountDocuments(ctx context.Context, tx *gorm.DB, tenantID, kbID uuid.UUID, status, keyword string) (int64, error) {
	query := tx.WithContext(ctx).Model(&model.DocumentModel{}).Where("tenant_id=? AND knowledge_base_id=? AND deleted_at IS NULL", tenantID, kbID)
	if status != "" {
		query = query.Where("status=?", status)
	}
	if keyword != "" {
		query = query.Where("filename ILIKE ?", "%"+keyword+"%")
	}
	var total int64
	err := query.Count(&total).Error
	return total, err
}

// ListDocuments 保留原有 Select、Order、Offset 与 Limit。
func (r *KnowledgeRepo) ListDocuments(ctx context.Context, tx *gorm.DB, tenantID, kbID uuid.UUID, status, keyword string, page, pageSize int) ([]model.DocumentModel, error) {
	query := tx.WithContext(ctx).Model(&model.DocumentModel{}).Where("tenant_id=? AND knowledge_base_id=? AND deleted_at IS NULL", tenantID, kbID)
	if status != "" {
		query = query.Where("status=?", status)
	}
	if keyword != "" {
		query = query.Where("filename ILIKE ?", "%"+keyword+"%")
	}
	var rows []model.DocumentModel
	err := query.Select("id,tenant_id,knowledge_base_id,filename,mime_type,file_size,checksum_sha256,status,error_message,version,created_at,updated_at,deleted_at").Order("created_at DESC").Offset(pagination.Offset(page, pageSize)).Limit(pageSize).Find(&rows).Error
	return rows, err
}

func (r *KnowledgeRepo) DocumentStatusCounts(ctx context.Context, tx *gorm.DB, tenantID, kbID uuid.UUID) ([]contract.KnowledgeStatusCount, error) {
	var rows []contract.KnowledgeStatusCount
	err := tx.WithContext(ctx).Model(&model.DocumentModel{}).Select("status, count(*) AS count").Where("tenant_id=? AND knowledge_base_id=? AND deleted_at IS NULL", tenantID, kbID).Group("status").Scan(&rows).Error
	return rows, err
}

func (r *KnowledgeRepo) JobStatusCounts(ctx context.Context, tx *gorm.DB, tenantID, kbID uuid.UUID) ([]contract.KnowledgeStatusCount, error) {
	var rows []contract.KnowledgeStatusCount
	err := tx.WithContext(ctx).Model(&model.KnowledgeIndexJobModel{}).Select("status, count(*) AS count").Where("tenant_id=? AND knowledge_base_id=?", tenantID, kbID).Group("status").Scan(&rows).Error
	return rows, err
}

func (r *KnowledgeRepo) CountChunks(ctx context.Context, tx *gorm.DB, tenantID, kbID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.DocumentChunkModel{}).Where("tenant_id=? AND knowledge_base_id=?", tenantID, kbID).Count(&count).Error
	return count, err
}

func (r *KnowledgeRepo) CountIndexJobs(ctx context.Context, tx *gorm.DB, tenantID, kbID uuid.UUID) (int64, error) {
	var total int64
	base := tx.WithContext(ctx).Table("knowledge_index_jobs j").Joins("JOIN documents d ON d.tenant_id=j.tenant_id AND d.id=j.document_id").Where("j.tenant_id=? AND j.knowledge_base_id=?", tenantID, kbID)
	err := base.Count(&total).Error
	return total, err
}

func (r *KnowledgeRepo) ListIndexJobs(ctx context.Context, tx *gorm.DB, tenantID, kbID uuid.UUID, page, pageSize int) ([]contract.KnowledgeIndexJobRow, error) {
	var rows []contract.KnowledgeIndexJobRow
	base := tx.WithContext(ctx).Table("knowledge_index_jobs j").Joins("JOIN documents d ON d.tenant_id=j.tenant_id AND d.id=j.document_id").Where("j.tenant_id=? AND j.knowledge_base_id=?", tenantID, kbID)
	err := base.Select("j.id,j.document_id,d.filename,j.status,j.attempts,j.last_error,j.available_at,j.started_at,j.completed_at,j.created_at").Order("j.created_at DESC").Offset(pagination.Offset(page, pageSize)).Limit(pageSize).Scan(&rows).Error
	return rows, err
}

// ReindexDocument 复用已有 queued/processing 任务，否则创建新任务。
func (r *KnowledgeRepo) ReindexDocument(ctx context.Context, tx *gorm.DB, tenantID, kbID, docID uuid.UUID) (model.KnowledgeIndexJobModel, error) {
	var created model.KnowledgeIndexJobModel
	err := tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var doc model.DocumentModel
		if err := t.Clauses(clause.Locking{Strength: "UPDATE"}).Where("tenant_id=? AND knowledge_base_id=? AND id=? AND deleted_at IS NULL", tenantID, kbID, docID).First(&doc).Error; err != nil {
			return err
		}
		if doc.ExtractedText == nil || strings.TrimSpace(*doc.ExtractedText) == "" {
			return errors.New("document has no extracted text")
		}
		var active model.KnowledgeIndexJobModel
		err := t.Where("tenant_id=? AND document_id=? AND status IN ?", tenantID, docID, []string{"queued", "processing"}).First(&active).Error
		if err == nil {
			created = active
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		now := time.Now().UTC()
		created = model.KnowledgeIndexJobModel{ID: uuid.New(), TenantID: tenantID, KnowledgeBaseID: kbID, DocumentID: docID, Status: "queued", AvailableAt: now, CreatedAt: now}
		return t.Create(&created).Error
	})
	return created, err
}

func (r *KnowledgeRepo) RetryFailed(ctx context.Context, tx *gorm.DB, tenantID, kbID uuid.UUID) (int64, error) {
	var created int64
	err := tx.WithContext(ctx).Transaction(func(t *gorm.DB) error {
		var docs []model.DocumentModel
		if err := t.Where("tenant_id=? AND knowledge_base_id=? AND status='failed' AND deleted_at IS NULL", tenantID, kbID).Find(&docs).Error; err != nil {
			return err
		}
		for _, doc := range docs {
			var pending int64
			if err := t.Model(&model.KnowledgeIndexJobModel{}).Where("tenant_id=? AND document_id=? AND status IN ?", tenantID, doc.ID, []string{"queued", "processing"}).Count(&pending).Error; err != nil {
				return err
			}
			if pending > 0 {
				continue
			}
			now := time.Now().UTC()
			job := model.KnowledgeIndexJobModel{ID: uuid.New(), TenantID: tenantID, KnowledgeBaseID: kbID, DocumentID: doc.ID, Status: "queued", AvailableAt: now, CreatedAt: now}
			result := t.Clauses(clause.OnConflict{DoNothing: true}).Create(&job)
			if result.Error != nil {
				return result.Error
			}
			created += result.RowsAffected
		}
		return nil
	})
	return created, err
}

// ---------------------------------------------------------------- search (root db, explicit tenant context)

// SearchLexical 保留原有的全文/ILIKE 检索 SQL（candidateLimit 由 logic 计算）。
func (r *KnowledgeRepo) SearchLexical(ctx context.Context, db *gorm.DB, tenantID uuid.UUID, knowledgeBaseID *uuid.UUID, query string, candidateLimit int) ([]contract.KnowledgeSearchCandidate, error) {
	var lexical []contract.KnowledgeSearchCandidate
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, tenantID); err != nil {
			return err
		}
		lexicalSQL := `SELECT kb.id AS knowledge_base_id, kb.name AS knowledge_base_name,
  dc.id AS chunk_id, dc.document_id, d.filename, dc.content, dc.chunk_index,
  ts_rank_cd(to_tsvector('simple', dc.content), websearch_to_tsquery('simple', ?))::float8 AS lexical_score,
  row_number() OVER (ORDER BY
    CASE WHEN dc.content ILIKE ? THEN 1 ELSE 0 END DESC,
    ts_rank_cd(to_tsvector('simple', dc.content), websearch_to_tsquery('simple', ?)) DESC,
    dc.created_at DESC) AS rank
  FROM document_chunks dc
  JOIN documents d ON d.tenant_id=dc.tenant_id AND d.id=dc.document_id
  JOIN knowledge_bases kb ON kb.tenant_id=dc.tenant_id AND kb.id=dc.knowledge_base_id
  WHERE dc.tenant_id=? AND kb.status='active' AND d.status='indexed'
    AND (dc.content ILIKE ? OR to_tsvector('simple', dc.content) @@ websearch_to_tsquery('simple', ?))`
		args := []any{query, "%" + query + "%", query, tenantID, "%" + query + "%", query}
		if knowledgeBaseID != nil {
			lexicalSQL += ` AND kb.id=?`
			args = append(args, *knowledgeBaseID)
		}
		lexicalSQL += ` ORDER BY CASE WHEN dc.content ILIKE ? THEN 1 ELSE 0 END DESC,
  ts_rank_cd(to_tsvector('simple', dc.content), websearch_to_tsquery('simple', ?)) DESC,
  dc.created_at DESC LIMIT ?`
		args = append(args, "%"+query+"%", query, candidateLimit)
		return tx.Raw(lexicalSQL, args...).Scan(&lexical).Error
	})
	return lexical, err
}

// SearchConfigs 在一次租户事务内读取 embedding/rerank 模型配置，保持连接及时释放。
func (r *KnowledgeRepo) SearchConfigs(ctx context.Context, db *gorm.DB, tenantID uuid.UUID) (*model.AIModelConfigModel, *model.AIModelConfigModel, error) {
	var embeddingConfig, rerankConfig model.AIModelConfigModel
	var hasEmbedding, hasRerank bool
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, tenantID); err != nil {
			return err
		}
		if err := tx.Where("tenant_id = ? AND purpose = 'embedding' AND status = 'active'", tenantID).
			Order("is_default DESC, created_at DESC").First(&embeddingConfig).Error; err == nil {
			hasEmbedding = true
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Where("tenant_id = ? AND purpose = 'rerank' AND status = 'active'", tenantID).
			Order("is_default DESC, created_at DESC").First(&rerankConfig).Error; err == nil {
			hasRerank = true
		} else if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if !hasEmbedding && !hasRerank {
		return nil, nil, nil
	}
	if !hasEmbedding {
		return nil, &rerankConfig, nil
	}
	if !hasRerank {
		return &embeddingConfig, nil, nil
	}
	return &embeddingConfig, &rerankConfig, nil
}

// SearchSemantic 保留原有的向量检索 SQL。
func (r *KnowledgeRepo) SearchSemantic(ctx context.Context, db *gorm.DB, tenantID uuid.UUID, knowledgeBaseID *uuid.UUID, vector []float32, provider, modelName string, candidateLimit int) ([]contract.KnowledgeSearchCandidate, error) {
	semantic := make([]contract.KnowledgeSearchCandidate, 0, candidateLimit)
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, tenantID); err != nil {
			return err
		}
		semanticSQL := `SELECT kb.id AS knowledge_base_id, kb.name AS knowledge_base_name,
  dc.id AS chunk_id, dc.document_id, d.filename, dc.content, dc.chunk_index,
  (1 - (dc.embedding <=> ?::vector))::float8 AS semantic_score,
  row_number() OVER (ORDER BY dc.embedding <=> ?::vector) AS rank
  FROM document_chunks dc
  JOIN documents d ON d.tenant_id=dc.tenant_id AND d.id=dc.document_id
  JOIN knowledge_bases kb ON kb.tenant_id=dc.tenant_id AND kb.id=dc.knowledge_base_id
  WHERE dc.tenant_id=? AND kb.status='active' AND d.status='indexed'
    AND kb.embedding_dimension=? AND kb.embedding_provider=? AND kb.embedding_model=?
    AND dc.embedding IS NOT NULL`
		semArgs := []any{model.Vector(vector), model.Vector(vector), tenantID, len(vector), provider, modelName}
		if knowledgeBaseID != nil {
			semanticSQL += ` AND kb.id=?`
			semArgs = append(semArgs, *knowledgeBaseID)
		}
		semanticSQL += ` ORDER BY dc.embedding <=> ?::vector LIMIT ?`
		semArgs = append(semArgs, model.Vector(vector), candidateLimit)
		return tx.Raw(semanticSQL, semArgs...).Scan(&semantic).Error
	})
	return semantic, err
}

// RecordRagQuery 保留原有的 rag.queries 用量写入（独立租户事务）。
func (r *KnowledgeRepo) RecordRagQuery(ctx context.Context, db *gorm.DB, tenantID uuid.UUID, metadata json.RawMessage) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, tenantID); err != nil {
			return err
		}
		source := "rag_query"
		return tx.Create(&model.UsageRecordModel{ID: uuid.New(), TenantID: tenantID, Metric: "rag.queries", Quantity: 1, Unit: "queries", SourceType: &source, RecordedAt: time.Now().UTC(), Metadata: metadata}).Error
	})
}

// ---------------------------------------------------------------- worker

// ClaimIndexJob 使用 SECURITY DEFINER 函数认领队列行。
func (r *KnowledgeRepo) ClaimIndexJob(ctx context.Context, db *gorm.DB) (*contract.KnowledgeClaimedIndexJob, error) {
	var job contract.KnowledgeClaimedIndexJob
	result := db.WithContext(ctx).Raw("SELECT * FROM claim_knowledge_index_job(?)", 300).Scan(&job)
	if result.Error != nil {
		return nil, result.Error
	}
	if job.ID == uuid.Nil {
		return nil, nil
	}
	return &job, nil
}

// LoadIndexContext 在租户事务内读取文档、提取文本并标记 processing。
func (r *KnowledgeRepo) LoadIndexContext(ctx context.Context, db *gorm.DB, job contract.KnowledgeClaimedIndexJob) (contract.KnowledgeIndexContext, error) {
	var result contract.KnowledgeIndexContext
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tenant.SetContext(tx, job.TenantID); e != nil {
			return e
		}
		if e := tx.Where("tenant_id=? AND id=? AND knowledge_base_id=? AND deleted_at IS NULL", job.TenantID, job.DocumentID, job.KnowledgeBaseID).First(&result.Document).Error; e != nil {
			return e
		}
		if result.Document.ExtractedText == nil || strings.TrimSpace(*result.Document.ExtractedText) == "" {
			return errors.New("document has no extracted text")
		}
		result.Content = *result.Document.ExtractedText
		if e := tx.Where("tenant_id=? AND id=? AND status='active'", job.TenantID, job.KnowledgeBaseID).First(&result.Base).Error; e != nil {
			return e
		}
		updated := tx.Model(&model.DocumentModel{}).
			Where("tenant_id=? AND id=? AND deleted_at IS NULL", job.TenantID, job.DocumentID).
			Updates(map[string]any{"status": "processing", "error_message": nil, "updated_at": time.Now().UTC()})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return contract.KnowledgeErrIndexJobCancelled
		}
		return nil
	})
	return result, err
}

// ActiveEmbeddingConfig 在租户事务内读取 active embedding 模型配置。
func (r *KnowledgeRepo) ActiveEmbeddingConfig(ctx context.Context, db *gorm.DB, tenantID uuid.UUID) (*model.AIModelConfigModel, error) {
	var cfg model.AIModelConfigModel
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tenant.SetContext(tx, tenantID); e != nil {
			return e
		}
		return tx.Where("tenant_id = ? AND purpose = 'embedding' AND status = 'active'", tenantID).
			Order("is_default DESC, created_at DESC").First(&cfg).Error
	})
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, errors.New("no active embedding model is configured")
	}
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

// SwapDocumentChunks 在成功生成向量后，校验生命周期并原子替换分块。
func (r *KnowledgeRepo) SwapDocumentChunks(ctx context.Context, db *gorm.DB, job contract.KnowledgeClaimedIndexJob, doc model.DocumentModel, chunks []string, vectors [][]float32, provider, modelName string, dimension int) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tenant.SetContext(tx, job.TenantID); e != nil {
			return e
		}
		var currentJob model.KnowledgeIndexJobModel
		if e := tx.Where("tenant_id=? AND id=? AND status='processing'", job.TenantID, job.ID).First(&currentJob).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return contract.KnowledgeErrIndexJobCancelled
			}
			return e
		}
		var currentDoc model.DocumentModel
		if e := tx.Where("tenant_id=? AND id=? AND knowledge_base_id=? AND deleted_at IS NULL", job.TenantID, job.DocumentID, job.KnowledgeBaseID).First(&currentDoc).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return contract.KnowledgeErrIndexJobCancelled
			}
			return e
		}
		if e := tx.Where("tenant_id=? AND id=? AND status='active'", job.TenantID, job.KnowledgeBaseID).First(&model.KnowledgeBaseModel{}).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return contract.KnowledgeErrIndexJobCancelled
			}
			return e
		}
		if e := tx.Where("tenant_id=? AND document_id=?", job.TenantID, job.DocumentID).Delete(&model.DocumentChunkModel{}).Error; e != nil {
			return e
		}
		now := time.Now().UTC()
		dim := int32(dimension)
		for i, chunk := range chunks {
			meta, _ := json.Marshal(map[string]any{"filename": doc.Filename, "version": doc.Version})
			row := model.DocumentChunkModel{ID: uuid.New(), TenantID: job.TenantID, KnowledgeBaseID: job.KnowledgeBaseID, DocumentID: job.DocumentID, ChunkIndex: int32(i), Content: chunk, Embedding: model.Vector(vectors[i]), EmbeddingModel: &modelName, EmbeddingDimension: &dim, Metadata: meta, CreatedAt: now}
			if e := tx.Create(&row).Error; e != nil {
				return e
			}
		}
		if e := tx.Model(&model.KnowledgeBaseModel{}).Where("tenant_id=? AND id=?", job.TenantID, job.KnowledgeBaseID).Updates(map[string]any{"embedding_provider": provider, "embedding_model": modelName, "embedding_dimension": dimension, "updated_at": now}).Error; e != nil {
			return e
		}
		if e := tx.Model(&model.DocumentModel{}).Where("tenant_id=? AND id=?", job.TenantID, job.DocumentID).Updates(map[string]any{"status": "indexed", "error_message": nil, "updated_at": now}).Error; e != nil {
			return e
		}
		result := tx.Model(&model.KnowledgeIndexJobModel{}).Where("tenant_id=? AND id=? AND status='processing'", job.TenantID, job.ID).Updates(map[string]any{"status": "completed", "completed_at": now, "locked_at": nil, "last_error": nil})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return contract.KnowledgeErrIndexJobCancelled
		}
		return nil
	})
}

// RefreshJobLease 更新 locked_at 防止长任务被其它副本认领。
func (r *KnowledgeRepo) RefreshJobLease(ctx context.Context, db *gorm.DB, job contract.KnowledgeClaimedIndexJob) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, job.TenantID); err != nil {
			return err
		}
		result := tx.Model(&model.KnowledgeIndexJobModel{}).
			Where("tenant_id=? AND id=? AND status='processing'", job.TenantID, job.ID).
			Update("locked_at", time.Now().UTC())
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return contract.KnowledgeErrIndexJobCancelled
		}
		return nil
	})
}

// ResetFailedJob 在 embedding/索引失败后回退任务与文档状态。
func (r *KnowledgeRepo) ResetFailedJob(ctx context.Context, db *gorm.DB, job contract.KnowledgeClaimedIndexJob, message string, maxAttempts int) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tenant.SetContext(tx, job.TenantID); e != nil {
			return e
		}
		var current model.KnowledgeIndexJobModel
		if e := tx.Where("tenant_id=? AND id=? AND status='processing'", job.TenantID, job.ID).First(&current).Error; e != nil {
			if errors.Is(e, gorm.ErrRecordNotFound) {
				return nil
			}
			return e
		}
		status := "queued"
		documentStatus := "uploaded"
		available := time.Now().UTC().Add(time.Duration(current.Attempts*current.Attempts) * time.Second)
		if int(current.Attempts) >= maxAttempts {
			status = "failed"
			documentStatus = "failed"
		}
		if e := tx.Model(&model.DocumentModel{}).Where("tenant_id=? AND id=? AND deleted_at IS NULL", job.TenantID, job.DocumentID).Updates(map[string]any{"status": documentStatus, "error_message": message, "updated_at": time.Now().UTC()}).Error; e != nil {
			return e
		}
		result := tx.Model(&model.KnowledgeIndexJobModel{}).Where("tenant_id=? AND id=? AND status='processing'", job.TenantID, job.ID).Updates(map[string]any{"status": status, "available_at": available, "locked_at": nil, "last_error": message})
		return result.Error
	})
}
