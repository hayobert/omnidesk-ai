// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/tenant"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// AnalyticsHandler 是 analytics 模块的 HTTP 层，负责请求解析与响应封装。
type AnalyticsHandler struct{}

// NewAnalyticsHandler 构造 analytics 模块的 AnalyticsHandler。
func NewAnalyticsHandler() *AnalyticsHandler { return &AnalyticsHandler{} }

func (h *AnalyticsHandler) dates(c *gin.Context) (contract.AnalyticsDateRange, bool) {
	r, err := parseRange(c)
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidDateRange, err.Error(), http.StatusBadRequest))
		return contract.AnalyticsDateRange{}, false
	}
	return r, true
}

func (h *AnalyticsHandler) Overview(c *gin.Context) {
	l := logic.NewAnalyticsLogic(c.Request.Context())

	r, ok := h.dates(c)
	if !ok {
		return
	}
	out, err := l.Overview(r)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, overviewData(r, out))
}

func (h *AnalyticsHandler) ConversationTrend(c *gin.Context) {
	l := logic.NewAnalyticsLogic(c.Request.Context())

	r, ok := h.dates(c)
	if !ok {
		return
	}
	rows, err := l.ConversationTrend(r)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rangeItems(r, newTrendItems(rows)))
}

func (h *AnalyticsHandler) ListChannels(c *gin.Context) {
	l := logic.NewAnalyticsLogic(c.Request.Context())

	r, ok := h.dates(c)
	if !ok {
		return
	}
	rows, err := l.ListChannels(r)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rangeItems(r, newChannelMetrics(rows)))
}

func (h *AnalyticsHandler) ListAgents(c *gin.Context) {
	l := logic.NewAnalyticsLogic(c.Request.Context())

	r, ok := h.dates(c)
	if !ok {
		return
	}
	rows, err := l.ListAgents(r)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rangeItems(r, newAgentMetrics(rows)))
}

func (h *AnalyticsHandler) AIUsage(c *gin.Context) {
	l := logic.NewAnalyticsLogic(c.Request.Context())

	r, ok := h.dates(c)
	if !ok {
		return
	}
	rows, err := l.AIUsage(r)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rangeItems(r, newAIUsageItems(rows)))
}

func (h *AnalyticsHandler) ListCustomers(c *gin.Context) {
	l := logic.NewAnalyticsLogic(c.Request.Context())

	r, ok := h.dates(c)
	if !ok {
		return
	}
	out, err := l.ListCustomers(r)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, newCustomersData(r, out))
}

func (h *AnalyticsHandler) ListSavedReports(c *gin.Context) {
	l := logic.NewAnalyticsLogic(c.Request.Context())

	rows, err := l.ListSavedReports()
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, rows)
}

func (h *AnalyticsHandler) CreateSavedReport(c *gin.Context) {
	l := logic.NewAnalyticsLogic(c.Request.Context())

	uid, err := uuid.Parse(c.GetString(tenant.ContextUserIDKey))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidIdentity, "user identity is invalid", http.StatusUnauthorized))
		return
	}
	var req contract.SavedReportRequest
	if err = c.ShouldBindJSON(&req); err != nil {
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeInvalidRequest, "name and report_type are required", http.StatusBadRequest))
		return
	}
	item, err := l.CreateSavedReport(uid, req.Name, req.ReportType, req.Config)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.Created(c, item)
}

func (h *AnalyticsHandler) DeleteSavedReport(c *gin.Context) {
	l := logic.NewAnalyticsLogic(c.Request.Context())

	id, ok := commonhttp.PathUUID(c, "reportID", apperrors.CodeInvalidId, "report id is invalid")
	if !ok {
		return
	}
	if err := l.DeleteSavedReport(id); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	commonhttp.OK(c, http.StatusOK, gin.H{"deleted": true})
}

func (h *AnalyticsHandler) Export(c *gin.Context) {
	l := logic.NewAnalyticsLogic(c.Request.Context())

	r, ok := h.dates(c)
	if !ok {
		return
	}
	kind := strings.TrimSpace(c.Query("type"))
	rows, err := l.Export(r, kind)
	if err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	buf, err := writeExportCSV(kind, rows)
	if err != nil {
		message := "could not generate analytics export"
		if errors.Is(err, errFinalizeCSV) {
			message = "could not finalize analytics export"
		}
		apperrors.AbortWithError(c, apperrors.New(apperrors.CodeExportFailed, message, http.StatusInternalServerError))
		return
	}
	c.Header("Content-Type", "text/csv; charset=utf-8")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="omnidesk-%s-%s.csv"`, kind, time.Now().UTC().Format("20060102")))
	c.Header("Cache-Control", "no-store")
	c.Data(http.StatusOK, "text/csv; charset=utf-8", append([]byte{0xEF, 0xBB, 0xBF}, buf.Bytes()...))
}

var errFinalizeCSV = errors.New("finalize analytics export")

// writeExportCSV 把查询结果格式化为 CSV，保持原有列顺序与文案。
func writeExportCSV(kind string, rows contract.AnalyticsExportRows) (*bytes.Buffer, error) {
	buf := &bytes.Buffer{}
	w := csv.NewWriter(buf)
	write := func(v ...string) error { return w.Write(v) }
	var err error
	switch kind {
	case "conversations":
		err = write("created_at", "status", "priority", "channel", "handling_mode")
		for _, x := range rows.Conversations {
			if err == nil {
				err = write(x.At.UTC().Format(time.RFC3339), x.Status, strconv.Itoa(x.Priority), x.Channel, x.Mode)
			}
		}
	case "channels":
		err = write("channel", "type", "conversations", "resolved", "messages")
		for _, x := range rows.Channels {
			if err == nil {
				err = write(x.Name, x.Type, strconv.FormatInt(x.Conversations, 10), strconv.FormatInt(x.Resolved, 10), strconv.FormatInt(x.Messages, 10))
			}
		}
	case "agents":
		err = write("agent", "email", "assigned", "resolved", "active")
		for _, x := range rows.Agents {
			if err == nil {
				err = write(x.Name, x.Email, strconv.FormatInt(x.Assigned, 10), strconv.FormatInt(x.Resolved, 10), strconv.FormatInt(x.Active, 10))
			}
		}
	case "ai_usage":
		err = write("provider", "model", "status", "runs", "input_tokens", "output_tokens")
		for _, x := range rows.AIUsage {
			if err == nil {
				err = write(x.Provider, x.Model, x.Status, strconv.FormatInt(x.Runs, 10), strconv.FormatInt(x.Input, 10), strconv.FormatInt(x.Output, 10))
			}
		}
	}
	if err != nil {
		return nil, err
	}
	w.Flush()
	if err := w.Error(); err != nil {
		return nil, fmt.Errorf("%w: %v", errFinalizeCSV, err)
	}
	return buf, nil
}

// parseRange 解析报表日期范围，错误文案与历史 API 一致。
func parseRange(c *gin.Context) (contract.AnalyticsDateRange, error) {
	now := time.Now().UTC()
	fromRaw, toRaw := strings.TrimSpace(c.Query("from")), strings.TrimSpace(c.Query("to"))
	from := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).AddDate(0, 0, -29)
	to := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)
	var err error
	if fromRaw != "" {
		from, err = time.Parse("2006-01-02", fromRaw)
		if err != nil {
			return contract.AnalyticsDateRange{}, errors.New("from must use YYYY-MM-DD")
		}
	}
	if toRaw != "" {
		to, err = time.Parse("2006-01-02", toRaw)
		if err != nil {
			return contract.AnalyticsDateRange{}, errors.New("to must use YYYY-MM-DD")
		}
	}
	if from.After(to) {
		return contract.AnalyticsDateRange{}, errors.New("from must not be after to")
	}
	if to.Sub(from) > 366*24*time.Hour {
		return contract.AnalyticsDateRange{}, errors.New("date range cannot exceed 367 calendar days")
	}
	return contract.AnalyticsDateRange{From: from, To: to, End: to.AddDate(0, 0, 1)}, nil
}

func meta(r contract.AnalyticsDateRange) gin.H {
	return gin.H{"from": r.From.Format("2006-01-02"), "to": r.To.Format("2006-01-02"), "timezone": "UTC"}
}

func overviewData(r contract.AnalyticsDateRange, o contract.AnalyticsOverview) gin.H {
	return gin.H{
		"range": meta(r),
		"conversations": gin.H{
			"created":             o.Conversations.Created,
			"resolved":            o.Conversations.Resolved,
			"active_now":          o.Conversations.Active,
			"customers_contacted": o.Conversations.Customers,
		},
		"messages": gin.H{
			"total":          o.Messages.Total,
			"from_customers": o.Messages.Customer,
			"from_agents":    o.Messages.Agent,
			"from_ai":        o.Messages.AI,
		},
		"ai": gin.H{
			"runs":           o.AI.Runs,
			"failed":         o.AI.Failed,
			"input_tokens":   o.AI.Input,
			"output_tokens":  o.AI.Output,
			"total_tokens":   o.AI.Input + o.AI.Output,
			"avg_latency_ms": o.AI.Latency,
		},
		"avg_first_response_seconds": o.AvgFirstResponseSeconds,
	}
}

func rangeItems(r contract.AnalyticsDateRange, items any) gin.H {
	return gin.H{"range": meta(r), "items": items}
}

func newTrendItems(rows []contract.AnalyticsTrendItem) []contract.TrendItemResponse {
	if rows == nil {
		return nil
	}
	out := make([]contract.TrendItemResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.TrendItemResponse{Date: row.BucketDate, Created: row.CreatedCount, Resolved: row.ResolvedCount, Messages: row.MessageCount})
	}
	return out
}

func newChannelMetrics(rows []contract.AnalyticsChannelMetric) []contract.ChannelMetricResponse {
	if rows == nil {
		return nil
	}
	out := make([]contract.ChannelMetricResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.ChannelMetricResponse{Name: row.Name, Type: row.Type, Conversations: row.Conversations, Resolved: row.Resolved, Messages: row.Messages, Customers: row.Customers})
	}
	return out
}

func newAgentMetrics(rows []contract.AnalyticsAgentMetric) []contract.AgentMetricResponse {
	if rows == nil {
		return nil
	}
	out := make([]contract.AgentMetricResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.AgentMetricResponse{
			AgentID: row.AgentID, Name: row.Name, Email: row.Email,
			Assigned: row.Assigned, Resolved: row.Resolved, Active: row.Active,
			Messages: row.Messages, AvgFirstResponseSeconds: row.AvgFirstResponseSeconds,
		})
	}
	return out
}

func newAIUsageItems(rows []contract.AnalyticsAIUsageItem) []contract.AiUsageItemResponse {
	if rows == nil {
		return nil
	}
	out := make([]contract.AiUsageItemResponse, 0, len(rows))
	for _, row := range rows {
		out = append(out, contract.AiUsageItemResponse{
			Provider: row.Provider, Model: row.Model, Runs: row.Runs,
			Succeeded: row.Succeeded, Failed: row.Failed,
			InputTokens: row.InputTokens, OutputTokens: row.OutputTokens,
			AvgLatencyMS: row.AvgLatencyMS,
		})
	}
	return out
}

func newCustomersData(r contract.AnalyticsDateRange, c contract.AnalyticsCustomerMetrics) contract.CustomersDataResponse {
	var top []contract.TopCustomerResponse
	if c.Top != nil {
		top = make([]contract.TopCustomerResponse, 0, len(c.Top))
		for _, row := range c.Top {
			top = append(top, contract.TopCustomerResponse{
				CustomerID: row.CustomerID, Name: row.Name, Email: row.Email,
				Conversations: row.Conversations, LastContact: row.LastContact,
			})
		}
	}
	return contract.CustomersDataResponse{
		Range: meta(r),
		Summary: contract.CustomerSummaryResponse{
			NewCustomers: c.Summary.NewCustomers, ActiveCustomers: c.Summary.ActiveCustomers,
			RepeatCustomers: c.Summary.RepeatCustomers,
		},
		TopCustomers: top,
	}
}
