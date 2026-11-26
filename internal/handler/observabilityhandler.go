// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"crypto/subtle"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"

	"github.com/gin-gonic/gin"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// ObservabilityHandler 提供 HTTP 指标中间件与 Prometheus 指标响应。
type ObservabilityHandler struct{}

// NewObservabilityHandler 构造 observability 模块的 ObservabilityHandler。
func NewObservabilityHandler() *ObservabilityHandler { return &ObservabilityHandler{} }

func (h *ObservabilityHandler) Middleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		l := logic.NewObservabilityLogic(c.Request.Context())

		started := time.Now()
		c.Next()
		route := c.FullPath()
		if route == "" {
			route = "unmatched"
		}
		l.Record(c.Request.Method, route, c.Writer.Status(), time.Since(started))
	}
}

// MetricsHandler 返回带 Bearer Token 校验的 Prometheus 指标端点处理器。
func (h *ObservabilityHandler) MetricsHandler(token string) gin.HandlerFunc {
	return func(c *gin.Context) {
		l := logic.NewObservabilityLogic(c.Request.Context())

		if token != "" {
			provided := strings.TrimSpace(strings.TrimPrefix(commonhttp.Header(c, tenant.ContextHeaderAuthorization), "Bearer "))
			if provided == "" || len(provided) != len(token) || subtle.ConstantTimeCompare([]byte(provided), []byte(token)) != 1 {
				c.AbortWithStatus(http.StatusUnauthorized)
				return
			}
		}
		metrics, err := l.Snapshot()
		if err != nil {
			c.AbortWithStatus(http.StatusInternalServerError)
			return
		}
		var b strings.Builder
		writePrometheusText(&b, metrics, l.SnapshotGauges())
		c.Data(http.StatusOK, metricsContentType, []byte(b.String()))
	}
}

// ---- merged from go ----

// metricsContentType 是 Prometheus 文本格式响应类型。
const metricsContentType = "text/plain; version=0.0.4; charset=utf-8"

// writePrometheusText 输出 Prometheus 文本格式指标。
func writePrometheusText(out io.Writer, metrics []contract.ObservabilityRequestMetric, gauges []contract.ObservabilityGauge) {
	rows := make([]contract.ObservabilityRequestMetric, len(metrics))
	copy(rows, metrics)
	sort.Slice(rows, func(i, j int) bool {
		if rows[i].Route != rows[j].Route {
			return rows[i].Route < rows[j].Route
		}
		if rows[i].Method != rows[j].Method {
			return rows[i].Method < rows[j].Method
		}
		return rows[i].Status < rows[j].Status
	})

	fmt.Fprintln(out, "# HELP omnidesk_http_requests_total Total HTTP requests handled by the API.")
	fmt.Fprintln(out, "# TYPE omnidesk_http_requests_total counter")
	for _, m := range rows {
		fmt.Fprintf(out, "omnidesk_http_requests_total{method=%q,route=%q,status=%q} %d\n",
			m.Method, m.Route, strconv.Itoa(m.Status), m.Count)
	}
	fmt.Fprintln(out, "# HELP omnidesk_http_request_duration_seconds_sum Total time spent handling HTTP requests.")
	fmt.Fprintln(out, "# TYPE omnidesk_http_request_duration_seconds_sum counter")
	for _, m := range rows {
		fmt.Fprintf(out, "omnidesk_http_request_duration_seconds_sum{method=%q,route=%q,status=%q} %.9f\n",
			m.Method, m.Route, strconv.Itoa(m.Status), m.Total.Seconds())
	}

	gaugeHelp := []struct {
		name string
		help string
	}{
		{"omnidesk_worker_up", "Whether an embedded worker is running (1 up, 0 down)."},
		{"omnidesk_queue_backlog", "Number of pending items waiting for a worker."},
	}
	for _, family := range gaugeHelp {
		fmt.Fprintf(out, "# HELP %s %s\n", family.name, family.help)
		fmt.Fprintf(out, "# TYPE %s gauge\n", family.name)
		for _, gauge := range gauges {
			if gauge.Name == family.name {
				fmt.Fprintf(out, "%s{%s} %g\n", family.name, gauge.Labels, gauge.Value)
			}
		}
	}
}
