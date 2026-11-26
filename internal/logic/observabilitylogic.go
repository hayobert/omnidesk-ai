// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"sort"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/repo"
)

// ObservabilityLogic 实现 observability 模块的业务逻辑。
type ObservabilityLogic struct {
	ctx  context.Context
	repo *repo.ObservabilityRepo
}

// NewObservabilityLogic 构造 ObservabilityLogic；repo 在内部创建（进程共享），infra/租户上下文从请求 context 读取。
func NewObservabilityLogic(ctx context.Context) *ObservabilityLogic {
	return &ObservabilityLogic{ctx: ctx, repo: repo.NewObservabilityRepo()}
}

func (l *ObservabilityLogic) Record(method, route string, status int, elapsed time.Duration) {
	_ = l.repo.Record(l.ctx, contract.ObservabilityRequestMetric{Method: method, Route: route, Status: status, Total: elapsed})
}

func (l *ObservabilityLogic) Snapshot() ([]contract.ObservabilityRequestMetric, error) {
	metrics, err := l.repo.Snapshot(l.ctx)
	if err != nil {
		return nil, err
	}
	// Stable ordering for the text exposition format.
	sort.Slice(metrics, func(i, j int) bool {
		if metrics[i].Route != metrics[j].Route {
			return metrics[i].Route < metrics[j].Route
		}
		if metrics[i].Method != metrics[j].Method {
			return metrics[i].Method < metrics[j].Method
		}
		return metrics[i].Status < metrics[j].Status
	})
	return metrics, nil
}

// SetGauge 更新 worker 存活/队列积压指标；labels 为已格式化的标签串。
func (l *ObservabilityLogic) SetGauge(name, labels string, value float64) {
	l.repo.SetGauge(l.ctx, name, labels, value)
}

// SnapshotGauges 返回按名称、标签排序的 gauge 快照。
func (l *ObservabilityLogic) SnapshotGauges() []contract.ObservabilityGauge {
	gauges := l.repo.SnapshotGauges(l.ctx)
	sort.Slice(gauges, func(i, j int) bool {
		if gauges[i].Name != gauges[j].Name {
			return gauges[i].Name < gauges[j].Name
		}
		return gauges[i].Labels < gauges[j].Labels
	})
	return gauges
}
