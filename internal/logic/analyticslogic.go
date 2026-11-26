// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
)

// AnalyticsLogic 实现 analytics 模块的业务逻辑。
type AnalyticsLogic struct {
	ctx  context.Context
	repo *repo.AnalyticsRepo
}

// NewAnalyticsLogic 构造每请求一份的 AnalyticsLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewAnalyticsLogic(ctx context.Context) *AnalyticsLogic {
	return &AnalyticsLogic{ctx: ctx, repo: repo.NewAnalyticsRepo()}
}

var reportTypes = map[string]bool{"conversations": true, "channels": true, "agents": true, "ai_usage": true}

func (l *AnalyticsLogic) Overview(r contract.AnalyticsDateRange) (contract.AnalyticsOverview, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	var out contract.AnalyticsOverview
	conversations, err := l.repo.ConversationMetrics(l.ctx, tx, r.From, r.To, r.End, tenantID)
	if err != nil {
		return out, apperrors.Wrap(apperrors.CodeAnalyticsQueryFailed, "could not calculate conversation metrics", http.StatusInternalServerError, err)
	}
	messages, err := l.repo.MessageMetrics(l.ctx, tx, r.From, r.End, tenantID)
	if err != nil {
		return out, apperrors.Wrap(apperrors.CodeAnalyticsQueryFailed, "could not calculate message metrics", http.StatusInternalServerError, err)
	}
	ai, err := l.repo.AIMetrics(l.ctx, tx, r.From, r.End, tenantID)
	if err != nil {
		return out, apperrors.Wrap(apperrors.CodeAnalyticsQueryFailed, "could not calculate AI metrics", http.StatusInternalServerError, err)
	}
	first, err := l.repo.AvgFirstResponse(l.ctx, tx, r.From, r.End, tenantID)
	if err != nil {
		return out, apperrors.Wrap(apperrors.CodeAnalyticsQueryFailed, "could not calculate response time", http.StatusInternalServerError, err)
	}
	return contract.AnalyticsOverview{Conversations: conversations, Messages: messages, AI: ai, AvgFirstResponseSeconds: first}, nil
}

func (l *AnalyticsLogic) ConversationTrend(r contract.AnalyticsDateRange) ([]contract.AnalyticsTrendItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.ConversationTrend(l.ctx, tx, r.From, r.To, r.End, tenantID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeAnalyticsQueryFailed, "could not load trend", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *AnalyticsLogic) ListChannels(r contract.AnalyticsDateRange) ([]contract.AnalyticsChannelMetric, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.ChannelMetrics(l.ctx, tx, r.From, r.End, tenantID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeAnalyticsQueryFailed, "could not load channel metrics", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *AnalyticsLogic) ListAgents(r contract.AnalyticsDateRange) ([]contract.AnalyticsAgentMetric, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.AgentMetrics(l.ctx, tx, r.From, r.End, tenantID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeAnalyticsQueryFailed, "could not load agent metrics", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *AnalyticsLogic) AIUsage(r contract.AnalyticsDateRange) ([]contract.AnalyticsAIUsageItem, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.AIUsage(l.ctx, tx, r.From, r.End, tenantID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeAnalyticsQueryFailed, "could not load AI usage", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *AnalyticsLogic) ListCustomers(r contract.AnalyticsDateRange) (contract.AnalyticsCustomerMetrics, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	summary, err := l.repo.CustomerSummary(l.ctx, tx, r.From, r.End, tenantID)
	if err != nil {
		return contract.AnalyticsCustomerMetrics{}, apperrors.Wrap(apperrors.CodeAnalyticsQueryFailed, "could not load customer metrics", http.StatusInternalServerError, err)
	}
	top, err := l.repo.TopCustomers(l.ctx, tx, r.From, r.End, tenantID)
	if err != nil {
		return contract.AnalyticsCustomerMetrics{}, apperrors.Wrap(apperrors.CodeAnalyticsQueryFailed, "could not load top customers", http.StatusInternalServerError, err)
	}
	return contract.AnalyticsCustomerMetrics{Summary: summary, Top: top}, nil
}

func (l *AnalyticsLogic) ListSavedReports() ([]model.AnalyticsSavedReportModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	rows, err := l.repo.ListSavedReports(l.ctx, tx)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list saved reports", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *AnalyticsLogic) CreateSavedReport(actorID uuid.UUID, name, reportType string, config json.RawMessage) (model.AnalyticsSavedReportModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	name = strings.TrimSpace(name)
	if name == "" || len(name) > 120 || !reportTypes[reportType] {
		return model.AnalyticsSavedReportModel{}, apperrors.New(apperrors.CodeInvalidReport, "name or report_type is invalid", http.StatusBadRequest)
	}
	if len(config) == 0 {
		config = json.RawMessage(`{}`)
	}
	var cfg map[string]any
	if !json.Valid(config) || json.Unmarshal(config, &cfg) != nil || cfg == nil {
		return model.AnalyticsSavedReportModel{}, apperrors.New(apperrors.CodeInvalidConfig, "config must be a JSON object", http.StatusBadRequest)
	}
	now := time.Now().UTC()
	item := model.AnalyticsSavedReportModel{
		ID: uuid.New(), TenantID: tenantID, Name: name, ReportType: reportType,
		Config: config, CreatedBy: actorID, CreatedAt: now, UpdatedAt: now,
	}
	if err := l.repo.CreateSavedReport(l.ctx, tx, item); err != nil {
		return model.AnalyticsSavedReportModel{}, apperrors.Wrap(apperrors.CodeReportCreateFailed, "could not create saved report", http.StatusConflict, err)
	}
	return item, nil
}

func (l *AnalyticsLogic) DeleteSavedReport(id uuid.UUID) error {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	affected, err := l.repo.DeleteSavedReport(l.ctx, tx, id)
	if err != nil {
		return apperrors.Wrap(apperrors.CodeDatabase, "could not delete saved report", http.StatusInternalServerError, err)
	}
	if affected == 0 {
		return apperrors.New(apperrors.CodeReportNotFound, "saved report not found", http.StatusNotFound)
	}
	return nil
}

// Export 校验导出类型并读取对应的原始数据，CSV 格式化由 HTTP 层完成。
func (l *AnalyticsLogic) Export(r contract.AnalyticsDateRange, kind string) (contract.AnalyticsExportRows, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	if !reportTypes[kind] {
		return contract.AnalyticsExportRows{}, apperrors.New(apperrors.CodeInvalidExportType, "type must be conversations, channels, agents or ai_usage", http.StatusBadRequest)
	}
	var out contract.AnalyticsExportRows
	var err error
	switch kind {
	case "conversations":
		out.Conversations, err = l.repo.ExportConversations(l.ctx, tx, r.From, r.End, tenantID)
	case "channels":
		out.Channels, err = l.repo.ExportChannels(l.ctx, tx, r.From, r.End, tenantID)
	case "agents":
		out.Agents, err = l.repo.ExportAgents(l.ctx, tx, r.From, r.End, tenantID)
	case "ai_usage":
		out.AIUsage, err = l.repo.ExportAIUsage(l.ctx, tx, r.From, r.End, tenantID)
	}
	if err != nil {
		return contract.AnalyticsExportRows{}, apperrors.Wrap(apperrors.CodeExportFailed, "could not generate analytics export", http.StatusInternalServerError, err)
	}
	return out, nil
}
