// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/observability 定义的 ObservabilityRepo 接口。
package repo

import (
	"context"
	"sync"

	"github.com/hayobert/omnidesk-ai/internal/contract"
)

type metricKey struct {
	method string
	route  string
	status int
}

type gaugeKey struct {
	name   string
	labels string
}

var (
	observabilityOnce sync.Once
	observabilityRepo *ObservabilityRepo
)

// ObservabilityRepo 保存进程内的指标聚合结果；无数据库访问。
// 它是进程级共享实例，保证 HTTP 中间件与 /metrics 读取同一份数据。
type ObservabilityRepo struct {
	mu     sync.RWMutex
	values map[metricKey]contract.ObservabilityRequestMetric
	gauges map[gaugeKey]float64
}

// NewObservabilityRepo 返回进程唯一的 ObservabilityRepo。
func NewObservabilityRepo() *ObservabilityRepo {
	observabilityOnce.Do(func() {
		observabilityRepo = &ObservabilityRepo{
			values: make(map[metricKey]contract.ObservabilityRequestMetric),
			gauges: make(map[gaugeKey]float64),
		}
	})
	return observabilityRepo
}

func (r *ObservabilityRepo) Record(ctx context.Context, metric contract.ObservabilityRequestMetric) error {
	key := metricKey{method: metric.Method, route: metric.Route, status: metric.Status}
	r.mu.Lock()
	value := r.values[key]
	value.Method = metric.Method
	value.Route = metric.Route
	value.Status = metric.Status
	value.Count++
	value.Total += metric.Total
	r.values[key] = value
	r.mu.Unlock()
	return nil
}

func (r *ObservabilityRepo) Snapshot(ctx context.Context) ([]contract.ObservabilityRequestMetric, error) {
	r.mu.RLock()
	values := make([]contract.ObservabilityRequestMetric, 0, len(r.values))
	for _, value := range r.values {
		values = append(values, value)
	}
	r.mu.RUnlock()
	return values, nil
}

// SetGauge 记录一个 Prometheus gauge；labels 为已格式化的标签串（不含大括号）。
func (r *ObservabilityRepo) SetGauge(ctx context.Context, name, labels string, value float64) {
	key := gaugeKey{name: name, labels: labels}
	r.mu.Lock()
	r.gauges[key] = value
	r.mu.Unlock()
}

// SnapshotGauges 返回当前所有 gauge 的快照。
func (r *ObservabilityRepo) SnapshotGauges(ctx context.Context) []contract.ObservabilityGauge {
	r.mu.RLock()
	values := make([]contract.ObservabilityGauge, 0, len(r.gauges))
	for key, value := range r.gauges {
		values = append(values, contract.ObservabilityGauge{Name: key.name, Labels: key.labels, Value: value})
	}
	r.mu.RUnlock()
	return values
}
