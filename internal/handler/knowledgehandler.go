// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// maxUploadBodyBytes 是 multipart 请求体的读取上限。
const maxUploadBodyBytes = (20 << 20) + (1 << 20)

// multipartFileHeader 是 *multipart.FileHeader 的别名，避免 handler 直接依赖 logic 的具体签名。
type multipartFileHeader = *multipart.FileHeader

// KnowledgeHandler 是 knowledge 模块的 HTTP 层，负责请求解析与响应封装。
type KnowledgeHandler struct{}

// NewKnowledgeHandler 构造 knowledge 模块的 KnowledgeHandler。
func NewKnowledgeHandler() *KnowledgeHandler { return &KnowledgeHandler{} }

func (h *KnowledgeHandler) List(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	rows, err := l.List()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

// kbPathID / docPathID / versionPathID 统一知识库路由的 UUID 解析与错误响应。
func kbPathID(c *gin.Context) (uuid.UUID, bool) {
	return commonhttp.PathUUID(c, "kbID", apperrors.CodeInvalidKnowledgeBaseId, "kbID must be a UUID")
}

func docPathID(c *gin.Context) (uuid.UUID, bool) {
	return commonhttp.PathUUID(c, "documentID", apperrors.CodeInvalidDocumentId, "documentID must be a UUID")
}

func versionPathID(c *gin.Context) (uuid.UUID, bool) {
	return commonhttp.PathUUID(c, "versionID", apperrors.CodeInvalidVersionId, "versionID must be a UUID")
}

func (h *KnowledgeHandler) Create(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	var in contract.KbRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest))
		return
	}
	item, err := l.Create(in.Name, in.Description)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, item)
}

// Update modifies a tenant-owned knowledge base without changing its embedding identity.
func (h *KnowledgeHandler) Update(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	id, ok := kbPathID(c)
	if !ok {
		return
	}
	var in contract.KbRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest))
		return
	}
	item, err := l.Update(id, in.Name, in.Description)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, item)
}

// SetStatus pauses or re-enables retrieval and indexing without deleting documents.
func (h *KnowledgeHandler) SetStatus(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	id, ok := kbPathID(c)
	if !ok {
		return
	}
	var in contract.StatusRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "status is required", http.StatusBadRequest))
		return
	}
	result, err := l.SetStatus(id, in.Status)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.KnowledgeStatusResponse{ID: result.ID, Status: result.Status})
}

// Delete disables a knowledge base and soft-deletes its documents; historical usage remains auditable.
func (h *KnowledgeHandler) Delete(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	id, ok := kbPathID(c)
	if !ok {
		return
	}
	result, err := l.Delete(id)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.KnowledgeStatusResponse{ID: result.ID, Status: result.Status})
}

func (h *KnowledgeHandler) DeleteDocument(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	docID, ok := docPathID(c)
	if !ok {
		return
	}
	result, err := l.DeleteDocument(kbID, docID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, contract.KnowledgeStatusResponse{ID: result.ID, Status: result.Status})
}

func (h *KnowledgeHandler) IngestText(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	if err := l.RequireActiveKnowledgeBase(kbID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	var in contract.TextDocumentRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest))
		return
	}
	result, err := l.IngestText(kbID, in.Filename, in.Content)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newIngestTextResponse(result))
}

// uploadHeader 设置请求体上限并解析 multipart 文件字段。
func (h *KnowledgeHandler) uploadHeader(c *gin.Context) (multipartFileHeader, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUploadBodyBytes)
	_, header, err := c.Request.FormFile("file")
	if err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeFileRequired, "multipart field 'file' is required", http.StatusBadRequest))
		return nil, false
	}
	return header, true
}

// UploadDocument stores an original knowledge-base file, extracts its text,
// and creates the durable indexing job in the same tenant transaction.
func (h *KnowledgeHandler) UploadDocument(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	if !l.StorageConfigured() {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeStorageNotConfigured, "knowledge document storage is not configured", http.StatusServiceUnavailable))
		return
	}
	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	if err := l.RequireActiveKnowledgeBase(kbID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	header, ok := h.uploadHeader(c)
	if !ok {
		return
	}
	result, err := l.UploadDocument(kbID, header)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newUploadDocumentResponse(result))
}

// UploadDocumentVersion stores a new immutable revision and queues re-indexing.
func (h *KnowledgeHandler) UploadDocumentVersion(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	if !l.StorageConfigured() {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeStorageNotConfigured, "knowledge document storage is not configured", http.StatusServiceUnavailable))
		return
	}
	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	docID, ok := docPathID(c)
	if !ok {
		return
	}
	if err := l.RequireActiveKnowledgeBase(kbID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	header, ok := h.uploadHeader(c)
	if !ok {
		return
	}
	result, err := l.UploadDocumentVersion(kbID, docID, header)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newUploadVersionResponse(result))
}

// streamStoredObject 负责设置响应头并流式输出对象内容。
func streamStoredObject(c *gin.Context, obj contract.KnowledgeStoredObject) {
	defer obj.Body.Close()
	c.Header("Content-Type", obj.MimeType)
	c.Header("Content-Length", fmt.Sprintf("%d", obj.FileSize))
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename*=UTF-8''%s", url.PathEscape(obj.Filename)))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Status(http.StatusOK)
	_, _ = io.Copy(c.Writer, obj.Body)
}

func (h *KnowledgeHandler) DownloadDocument(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	if !l.StorageConfigured() {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeStorageNotConfigured, "knowledge document storage is not configured", http.StatusServiceUnavailable))
		return
	}
	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	docID, ok := docPathID(c)
	if !ok {
		return
	}
	obj, err := l.DownloadDocument(kbID, docID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	streamStoredObject(c, obj)
}

// DownloadDocumentVersion streams an immutable historical revision from object storage.
func (h *KnowledgeHandler) DownloadDocumentVersion(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	if !l.StorageConfigured() {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeStorageNotConfigured, "knowledge document storage is not configured", http.StatusServiceUnavailable))
		return
	}
	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	docID, ok := docPathID(c)
	if !ok {
		return
	}
	versionID, ok := versionPathID(c)
	if !ok {
		return
	}
	obj, err := l.DownloadDocumentVersion(kbID, docID, versionID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	streamStoredObject(c, obj)
}

func (h *KnowledgeHandler) Search(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	tid := tenant.IDFrom(c.Request.Context())
	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	var in contract.SearchRequest
	if err := c.ShouldBindJSON(&in); err != nil {
		apperrors.AbortWithError(c, apperrors.NewPublic(apperrors.CodeInvalidRequest, "invalid request body", http.StatusBadRequest))
		return
	}
	page, err := l.Search(infra.From(c.Request.Context()).DB, tid, kbID, in.Query, in.TopK)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newSearchPageResponse(page))
}

func (h *KnowledgeHandler) ListDocuments(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	page := commonhttp.QueryIntOrFallback(c, "page", 1, 1, 100000)
	pageSize := commonhttp.QueryIntOrFallback(c, "page_size", 20, 1, 100)
	result, err := l.ListDocuments(kbID, c.Query("status"), c.Query("q"), page, pageSize)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newDocumentPageResponse(result))
}

// IndexStats returns tenant-scoped document and indexing job counters.
func (h *KnowledgeHandler) IndexStats(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	stats, err := l.IndexStats(kbID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newIndexStatsResponse(stats))
}

// IndexJobs returns the most recent indexing jobs for a knowledge base.
func (h *KnowledgeHandler) IndexJobs(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	page := commonhttp.QueryIntOrFallback(c, "page", 1, 1, 100000)
	pageSize := commonhttp.QueryIntOrFallback(c, "page_size", 20, 1, 100)
	result, err := l.IndexJobs(kbID, page, pageSize)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newIndexJobsPageResponse(result))
}

// ReindexDocument queues a new indexing attempt without deleting the currently
// searchable chunks. The worker swaps chunks only after a successful embedding run.
func (h *KnowledgeHandler) ReindexDocument(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	docID, ok := docPathID(c)
	if !ok {
		return
	}
	result, err := l.ReindexDocument(kbID, docID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newQueuedResponse(result))
}

// RetryFailed queues a new attempt for each failed document in the knowledge base.
func (h *KnowledgeHandler) RetryFailed(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	result, err := l.RetryFailed(kbID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, knowledgeNewRetryResponse(result))
}

// ListDocumentVersions returns immutable revision metadata, never storage keys or extracted text.
func (h *KnowledgeHandler) ListDocumentVersions(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	docID, ok := docPathID(c)
	if !ok {
		return
	}
	result, err := l.ListDocumentVersions(kbID, docID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newDocumentVersionsResponse(result))
}

// RestoreDocumentVersion creates a new current revision from an older immutable snapshot.
func (h *KnowledgeHandler) RestoreDocumentVersion(c *gin.Context) {
	l := logic.NewKnowledgeLogic(c.Request.Context())

	kbID, ok := kbPathID(c)
	if !ok {
		return
	}
	docID, ok := docPathID(c)
	if !ok {
		return
	}
	versionID, ok := versionPathID(c)
	if !ok {
		return
	}
	result, err := l.RestoreDocumentVersion(kbID, docID, versionID)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, newRestoreResponse(result))
}

func newIngestTextResponse(item contract.KnowledgeIngestTextResult) contract.IngestTextResponse {
	return contract.IngestTextResponse{DocumentID: item.DocumentID, Filename: item.Filename, Status: item.Status, IndexJobID: item.IndexJobID}
}

func newUploadDocumentResponse(item contract.KnowledgeUploadDocumentResult) contract.UploadDocumentResponse {
	return contract.UploadDocumentResponse{
		DocumentID: item.DocumentID, KnowledgeBaseID: item.KnowledgeBaseID,
		Filename: item.Filename, MimeType: item.MimeType, FileSize: item.FileSize,
		ChecksumSHA256: item.ChecksumSHA256, Status: item.Status, IndexJobID: item.IndexJobID,
	}
}

func newUploadVersionResponse(item contract.KnowledgeUploadVersionResult) contract.UploadVersionResponse {
	return contract.UploadVersionResponse{DocumentID: item.DocumentID, Version: item.Version, Filename: item.Filename, Status: item.Status, IndexJobID: item.IndexJobID}
}

func newSearchItemResponses(items []contract.KnowledgeSearchResult) []contract.SearchItemResponse {
	out := make([]contract.SearchItemResponse, 0, len(items))
	for _, item := range items {
		out = append(out, contract.SearchItemResponse{
			KnowledgeBaseID: item.KnowledgeBaseID, KnowledgeBaseName: item.KnowledgeBaseName,
			ChunkID: item.ChunkID, DocumentID: item.DocumentID, Filename: item.Filename,
			Content: item.Content, Score: item.Score, SemanticScore: item.SemanticScore,
			LexicalScore: item.LexicalScore, ChunkIndex: item.ChunkIndex, Source: item.Source,
		})
	}
	return out
}

func newSearchPageResponse(page contract.KnowledgeSearchPage) contract.SearchPageResponse {
	return contract.SearchPageResponse{Items: newSearchItemResponses(page.Items), Query: page.Query, TopK: page.TopK, Mode: page.Mode}
}

func newDocumentPageResponse(page contract.KnowledgeDocumentPage) contract.DocumentPageResponse {
	return contract.DocumentPageResponse{
		Items:      page.Items,
		Pagination: contract.PaginationResponse{Page: page.Page, PageSize: page.PageSize, Total: page.Total, TotalPages: page.TotalPages},
	}
}

func newIndexJobResponses(items []contract.KnowledgeIndexJobRow) []contract.IndexJobResponse {
	out := make([]contract.IndexJobResponse, 0, len(items))
	for _, item := range items {
		out = append(out, contract.IndexJobResponse{
			ID: item.ID, DocumentID: item.DocumentID, Filename: item.Filename,
			Status: item.Status, Attempts: item.Attempts, LastError: item.LastError,
			AvailableAt: item.AvailableAt, StartedAt: item.StartedAt,
			CompletedAt: item.CompletedAt, CreatedAt: item.CreatedAt,
		})
	}
	return out
}

func newIndexJobsPageResponse(page contract.KnowledgeIndexJobsPage) contract.IndexJobsPageResponse {
	return contract.IndexJobsPageResponse{
		Items:      newIndexJobResponses(page.Items),
		Pagination: contract.PaginationResponse{Page: page.Page, PageSize: page.PageSize, Total: page.Total, TotalPages: page.TotalPages},
	}
}

func newIndexStatsResponse(stats contract.KnowledgeIndexStats) contract.IndexStatsResponse {
	return contract.IndexStatsResponse{KnowledgeBaseID: stats.KnowledgeBaseID, Documents: stats.Documents, Jobs: stats.Jobs, Chunks: stats.Chunks}
}

func newQueuedResponse(item contract.KnowledgeQueuedResult) contract.QueuedResponse {
	return contract.QueuedResponse{JobID: item.JobID, DocumentID: item.DocumentID, Status: item.Status}
}

func knowledgeNewRetryResponse(item contract.KnowledgeRetryResult) contract.RetryResponse {
	return contract.RetryResponse{Queued: item.Queued}
}

func newDocumentVersionsResponse(item contract.KnowledgeDocumentVersionsResult) contract.DocumentVersionsResponse {
	return contract.DocumentVersionsResponse{CurrentVersion: item.CurrentVersion, Items: item.Items}
}

func newRestoreResponse(item contract.KnowledgeRestoreResult) contract.RestoreResponse {
	return contract.RestoreResponse{DocumentID: item.DocumentID, Version: item.Version, IndexJobID: item.IndexJobID, Status: item.Status}
}
