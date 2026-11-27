package main

import (
	"context"
	"fmt"
	"time"

	commonconfig "github.com/hayobert/omnidesk-ai/internal/common/config"
	"github.com/hayobert/omnidesk-ai/internal/common/infra"
	"github.com/hayobert/omnidesk-ai/internal/repo"

	"github.com/hayobert/omnidesk-ai/internal/common/eventbus"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	aiworker "github.com/hayobert/omnidesk-ai/internal/worker/ai"
	integrationworker "github.com/hayobert/omnidesk-ai/internal/worker/integration"
	knowledgeworker "github.com/hayobert/omnidesk-ai/internal/worker/knowledge"
	marketingworker "github.com/hayobert/omnidesk-ai/internal/worker/marketing"
	workflowworker "github.com/hayobert/omnidesk-ai/internal/worker/workflow"
	"go.uber.org/zap"
)

// startWorkers 启动所有后台 worker，生命周期由传入的 ctx 控制。
// 每个 worker 都能通过开关独立关闭，便于本地开发只跑 API。
func startWorkers(ctx context.Context, a *App) {
	publisher := eventbus.NewPublisher(a.DB, a.Redis, a.Log, a.Config.RedisStream)
	go publisher.Run(ctx, a.Config.OutboxPollInterval)

	if a.Config.AIWorkerEnabled {
		workerCtx := infra.With(ctx, infra.Infra{DB: a.DB, Redis: a.Redis, Storage: a.Storage, Config: commonconfig.Config(a.Config)})
		searcher := logic.NewKnowledgeLogic(workerCtx)
		worker := aiworker.NewWorker(repo.NewAIRepo(), a.DB, a.Redis, a.Log, a.Config, searcher)
		go worker.Run(ctx)
	} else {
		a.Log.Info("AI worker is disabled by configuration")
	}
	go knowledgeworker.NewIndexWorker(repo.NewKnowledgeRepo(), a.DB, a.Config.AIEncryptionKey, a.Log).Run(ctx)
	go integrationworker.NewDeliveryWorker(repo.NewIntegrationRepo(), a.DB, a.Redis, a.Log, a.Config.RedisStream, a.Config.AIEncryptionKey).Run(ctx)

	if a.Config.WorkflowWorkerEnabled {
		worker := workflowworker.NewWorker(repo.NewWorkflowRepo(), a.DB, a.Redis, a.Log, a.Config.RedisStream)
		go worker.Run(ctx)
	} else {
		a.Log.Info("workflow worker is disabled by configuration")
	}
	go marketingworker.NewWorker(repo.NewMarketingRepo(), a.DB, a.Log).Run(ctx)
	go startWorkerMetrics(ctx, a)
}

// startWorkerMetrics 发布 worker 存活状态与队列积压 gauge，供 /metrics 读取。
func startWorkerMetrics(ctx context.Context, a *App) {
	l := logic.NewObservabilityLogic(context.Background())
	states := map[string]float64{
		"publisher": 1, "knowledge": 1, "delivery": 1, "marketing": 1,
		"ai": 0, "workflow": 0,
	}
	if a.Config.AIWorkerEnabled {
		states["ai"] = 1
	}
	if a.Config.WorkflowWorkerEnabled {
		states["workflow"] = 1
	}
	publishWorkerUp := func(value float64) {
		for name, configured := range states {
			// A worker disabled by configuration must never report as up.
			state := value
			if value == 1 {
				state = configured
			}
			l.SetGauge("omnidesk_worker_up", fmt.Sprintf("worker=%q", name), state)
		}
	}
	publishWorkerUp(1)

	count := func(table, where string, args ...any) float64 {
		var n int64
		if err := a.DB.WithContext(ctx).Table(table).Where(where, args...).Count(&n).Error; err != nil {
			a.Log.Warn("worker metrics count failed", zap.String("table", table), zap.Error(err))
			return 0
		}
		return float64(n)
	}
	streamLen := func(stream string) float64 {
		n, err := a.Redis.XLen(ctx, stream).Result()
		if err != nil {
			a.Log.Warn("worker metrics stream length failed", zap.String("stream", stream), zap.Error(err))
			return 0
		}
		return float64(n)
	}
	updateBacklog := func() {
		l.SetGauge("omnidesk_queue_backlog", `queue="outbox"`, count("outbox_events", "status IN ?", []string{"pending", "processing"}))
		l.SetGauge("omnidesk_queue_backlog", `queue="outbox_dead"`, count("outbox_events", "status = ?", "dead"))
		l.SetGauge("omnidesk_queue_backlog", `queue="knowledge_index"`, count("knowledge_index_jobs", "status IN ?", []string{"queued", "processing"}))
		l.SetGauge("omnidesk_queue_backlog", `queue="workflow_runs"`, count("workflow_runs", "status IN ?", []string{"queued", "running"}))
		l.SetGauge("omnidesk_queue_backlog", `queue="redis_stream"`, streamLen(a.Config.RedisStream))
		l.SetGauge("omnidesk_queue_backlog", `queue="redis_dead"`, streamLen(a.Config.RedisStream+":dead"))
	}
	updateBacklog()

	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			publishWorkerUp(0)
			return
		case <-ticker.C:
			updateBacklog()
		}
	}
}
