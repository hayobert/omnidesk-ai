// Package knowledge 是 knowledge 模块的后台 worker，负责消费文档索引任务。
package knowledge

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// IndexWorker 消费索引任务并更新知识库索引。
type IndexWorker struct {
	repo          *repo.KnowledgeRepo
	db            *gorm.DB
	encryptionKey string
	log           *zap.Logger
	poll          time.Duration
	maxAttempts   int
}

var errIndexJobCancelled = contract.KnowledgeErrIndexJobCancelled

// NewIndexWorker 构造索引 worker。
func NewIndexWorker(repo *repo.KnowledgeRepo, db *gorm.DB, key string, log *zap.Logger) *IndexWorker {
	return &IndexWorker{repo: repo, db: db, encryptionKey: key, log: log, poll: 2 * time.Second, maxAttempts: 5}
}

func (w *IndexWorker) Run(ctx context.Context) {
	ticker := time.NewTicker(w.poll)
	defer ticker.Stop()
	for {
		if ctx.Err() != nil {
			return
		}
		worked, err := w.runOne(ctx)
		if err != nil {
			w.log.Error("knowledge index job failed", zap.Error(err))
		}
		if worked {
			continue
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (w *IndexWorker) runOne(ctx context.Context) (bool, error) {
	// The SECURITY DEFINER function only claims a queue row; all data reads/writes
	// below explicitly establish tenant context and remain subject to RLS.
	job, err := w.repo.ClaimIndexJob(ctx, w.db)
	if err != nil {
		return false, err
	}
	if job == nil {
		return false, nil
	}
	err = w.process(ctx, *job)
	if err == nil || errors.Is(err, errIndexJobCancelled) {
		return true, nil
	}
	w.log.Error("knowledge document indexing failed",
		zap.String("tenant_id", job.TenantID.String()),
		zap.String("knowledge_base_id", job.KnowledgeBaseID.String()),
		zap.String("document_id", job.DocumentID.String()),
		zap.Error(err))
	message := safeIndexError(err.Error())
	cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cleanupCancel()
	retryErr := w.repo.ResetFailedJob(cleanupCtx, w.db, *job, message, w.maxAttempts)
	return true, errors.Join(err, retryErr)
}

func (w *IndexWorker) process(ctx context.Context, job contract.KnowledgeClaimedIndexJob) error {
	indexCtx, err := w.repo.LoadIndexContext(ctx, w.db, job)
	if err != nil {
		return err
	}
	chunks := logic.SplitText(indexCtx.Content, 1200, 150)
	if len(chunks) == 0 || len(chunks) > 300 {
		return errors.New("document chunk count is outside supported range")
	}
	embeddingConfig, err := w.repo.ActiveEmbeddingConfig(ctx, w.db, job.TenantID)
	if err != nil {
		return err
	}

	var vectors [][]float32
	var provider, modelName string
	const embeddingBatchSize = 32
	for start := 0; start < len(chunks); start += embeddingBatchSize {
		if e := w.repo.RefreshJobLease(ctx, w.db, job); e != nil {
			return e
		}
		end := start + embeddingBatchSize
		if end > len(chunks) {
			end = len(chunks)
		}
		batchVectors, batchProvider, batchModel, e := logic.EmbedTextsWithConfig(ctx, *embeddingConfig, w.encryptionKey, chunks[start:end])
		if e != nil {
			return e
		}
		if provider == "" {
			provider, modelName = batchProvider, batchModel
		} else if provider != batchProvider || modelName != batchModel {
			return errors.New("embedding configuration changed during indexing")
		}
		vectors = append(vectors, batchVectors...)
	}
	if len(vectors) != len(chunks) || len(vectors) == 0 {
		return errors.New("embedding provider returned an unexpected vector count")
	}
	dimension := len(vectors[0])
	for _, v := range vectors {
		if len(v) != dimension {
			return errors.New("embedding dimensions are inconsistent")
		}
	}
	if indexCtx.Base.EmbeddingDimension != nil && int(*indexCtx.Base.EmbeddingDimension) != dimension {
		return errors.New("embedding dimension mismatch for knowledge base")
	}
	if indexCtx.Base.EmbeddingModel != nil && (*indexCtx.Base.EmbeddingModel != modelName || indexCtx.Base.EmbeddingProvider == nil || *indexCtx.Base.EmbeddingProvider != provider) {
		return errors.New("embedding model mismatch for knowledge base")
	}
	return w.repo.SwapDocumentChunks(ctx, w.db, job, model.FromAPIDocument(indexCtx.Document), chunks, vectors, provider, modelName, dimension)
}

func safeIndexError(s string) string {
	if len(s) > 1000 {
		s = s[:1000]
	}
	return fmt.Sprintf("%s", strings.TrimSpace(s))
}
