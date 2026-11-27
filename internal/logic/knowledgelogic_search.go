// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"slices"
	"strconv"
	"strings"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/pagination"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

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
	return contract.KnowledgeDocumentPage{Items: model.ToAPIDocuments(rows), Page: page, PageSize: pageSize, Total: total, TotalPages: pagination.TotalPages(total, pageSize)}, nil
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
	return contract.KnowledgeDocumentVersionsResult{CurrentVersion: doc.Version, Items: model.ToAPIDocumentVersions(rows)}, nil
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
