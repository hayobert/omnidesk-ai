// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/analytics 定义的 AnalyticsRepo 接口。
package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// AnalyticsRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type AnalyticsRepo struct{}

// NewAnalyticsRepo 构造 analytics 模块的 AnalyticsRepo。
func NewAnalyticsRepo() *AnalyticsRepo { return &AnalyticsRepo{} }

func (r *AnalyticsRepo) ConversationMetrics(ctx context.Context, tx *gorm.DB, from, to, end time.Time, tenantID uuid.UUID) (contract.AnalyticsConversationMetrics, error) {
	var out contract.AnalyticsConversationMetrics
	err := tx.WithContext(ctx).Raw(`SELECT
  COUNT(*) FILTER(WHERE created_at>=? AND created_at<?) AS created_conversation_count,
  COUNT(*) FILTER(WHERE status IN('resolved','closed') AND COALESCE(closed_at,updated_at)>=? AND COALESCE(closed_at,updated_at)<?) AS resolved_conversation_count,
  COUNT(*) FILTER(WHERE status IN('open','pending')) AS active_conversation_count,
  COUNT(DISTINCT customer_id) FILTER(WHERE created_at>=? AND created_at<?) AS contacted_customer_count
  FROM conversations WHERE tenant_id=?`, from, end, from, end, from, end, tenantID).Scan(&out).Error
	return out, err
}

func (r *AnalyticsRepo) MessageMetrics(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) (contract.AnalyticsMessageMetrics, error) {
	var out contract.AnalyticsMessageMetrics
	err := tx.WithContext(ctx).Raw(`SELECT
  COUNT(*) AS message_count,
  COUNT(*) FILTER(WHERE sender_type='customer') AS customer_message_count,
  COUNT(*) FILTER(WHERE sender_type='agent') AS agent_message_count,
  COUNT(*) FILTER(WHERE sender_type='ai') AS ai_message_count
  FROM messages WHERE tenant_id=? AND created_at>=? AND created_at<? AND status='sent'`, tenantID, from, end).Scan(&out).Error
	return out, err
}

func (r *AnalyticsRepo) AIMetrics(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) (contract.AnalyticsAIMetrics, error) {
	var out contract.AnalyticsAIMetrics
	err := tx.WithContext(ctx).Raw(`SELECT
  COUNT(*) AS ai_run_count,
  COUNT(*) FILTER(WHERE status='failed') AS failed_run_count,
  COALESCE(SUM(input_tokens),0) AS input_token_count,
  COALESCE(SUM(output_tokens),0) AS output_token_count,
  COALESCE(AVG(latency_ms) FILTER(WHERE latency_ms IS NOT NULL),0) AS average_latency_ms
  FROM ai_runs WHERE tenant_id=? AND created_at>=? AND created_at<?`, tenantID, from, end).Scan(&out).Error
	return out, err
}

func (r *AnalyticsRepo) AvgFirstResponse(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) (float64, error) {
	var first float64
	err := tx.WithContext(ctx).Raw(`WITH first_customer_message AS (
  SELECT conversation_id, MIN(created_at) AS first_customer_message_at
  FROM messages WHERE tenant_id=? AND sender_type='customer' GROUP BY conversation_id
  ),
  first_agent_message AS (
  SELECT conversation_id, MIN(created_at) AS first_agent_message_at
  FROM messages WHERE tenant_id=? AND sender_type='agent' GROUP BY conversation_id
  )
  SELECT COALESCE(AVG(EXTRACT(EPOCH FROM (
  first_agent_message.first_agent_message_at - first_customer_message.first_customer_message_at
  ))),0)
  FROM first_customer_message
  JOIN first_agent_message
  ON first_agent_message.conversation_id = first_customer_message.conversation_id
  JOIN conversations AS conversation_record
  ON conversation_record.tenant_id=? AND conversation_record.id=first_customer_message.conversation_id
  WHERE first_customer_message.first_customer_message_at>=?
  AND first_customer_message.first_customer_message_at<?
  AND first_agent_message.first_agent_message_at>=first_customer_message.first_customer_message_at`, tenantID, tenantID, tenantID, from, end).Row().Scan(&first)
	return first, err
}

func (r *AnalyticsRepo) ConversationTrend(ctx context.Context, tx *gorm.DB, from, to, end time.Time, tenantID uuid.UUID) ([]contract.AnalyticsTrendItem, error) {
	var rows []contract.AnalyticsTrendItem
	err := tx.WithContext(ctx).Raw(`
		WITH date_series AS (
			SELECT generate_series(
				?::date,
				?::date,
				INTERVAL '1 day'
			)::date AS bucket_date
		),
		conversation_created_metrics AS (
			SELECT
				(created_at AT TIME ZONE 'UTC')::date AS bucket_date,
				COUNT(*)::bigint AS created_count
			FROM conversations
			WHERE tenant_id = ?
			  AND created_at >= ?
			  AND created_at < ?
			GROUP BY (created_at AT TIME ZONE 'UTC')::date
		),
		conversation_resolved_metrics AS (
			SELECT
				(COALESCE(closed_at, updated_at) AT TIME ZONE 'UTC')::date AS bucket_date,
				COUNT(*)::bigint AS resolved_count
			FROM conversations
			WHERE tenant_id = ?
			  AND status IN ('resolved', 'closed')
			  AND COALESCE(closed_at, updated_at) >= ?
			  AND COALESCE(closed_at, updated_at) < ?
			GROUP BY (COALESCE(closed_at, updated_at) AT TIME ZONE 'UTC')::date
		),
		message_metrics AS (
			SELECT
				(created_at AT TIME ZONE 'UTC')::date AS bucket_date,
				COUNT(*)::bigint AS message_count
			FROM messages
			WHERE tenant_id = ?
			  AND created_at >= ?
			  AND created_at < ?
			  AND status = 'sent'
			GROUP BY (created_at AT TIME ZONE 'UTC')::date
		)
		SELECT
			date_series.bucket_date AS bucket_date,
			COALESCE(conversation_created_metrics.created_count, 0)::bigint AS created_count,
			COALESCE(conversation_resolved_metrics.resolved_count, 0)::bigint AS resolved_count,
			COALESCE(message_metrics.message_count, 0)::bigint AS message_count
		FROM date_series
		LEFT JOIN conversation_created_metrics
			ON conversation_created_metrics.bucket_date = date_series.bucket_date
		LEFT JOIN conversation_resolved_metrics
			ON conversation_resolved_metrics.bucket_date = date_series.bucket_date
		LEFT JOIN message_metrics
			ON message_metrics.bucket_date = date_series.bucket_date
		ORDER BY date_series.bucket_date
	`, from, to,
		tenantID, from, end,
		tenantID, from, end,
		tenantID, from, end,
	).Scan(&rows).Error
	return rows, err
}

func (r *AnalyticsRepo) ChannelMetrics(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) ([]contract.AnalyticsChannelMetric, error) {
	var rows []contract.AnalyticsChannelMetric
	err := tx.WithContext(ctx).Raw(`SELECT
  channel_record.name AS channel_name,
  channel_record.type AS channel_type,
  COUNT(DISTINCT conversation_record.id)::bigint AS conversation_count,
  COUNT(DISTINCT conversation_record.id) FILTER (
    WHERE conversation_record.status IN ('resolved','closed')
  )::bigint AS resolved_count,
  COUNT(DISTINCT message_record.id)::bigint AS message_count,
  COUNT(DISTINCT conversation_record.customer_id)::bigint AS customer_count
  FROM channels AS channel_record
  LEFT JOIN conversations AS conversation_record
  ON conversation_record.tenant_id=channel_record.tenant_id
  AND conversation_record.channel_id=channel_record.id
  AND conversation_record.created_at>=? AND conversation_record.created_at<?
  LEFT JOIN messages AS message_record
  ON message_record.tenant_id=conversation_record.tenant_id
  AND message_record.conversation_id=conversation_record.id
  AND message_record.created_at>=? AND message_record.created_at<?
  AND message_record.status='sent'
  WHERE channel_record.tenant_id=?
  GROUP BY channel_record.id,channel_record.name,channel_record.type
  ORDER BY conversation_count DESC,channel_record.name`, from, end, from, end, tenantID).Scan(&rows).Error
	return rows, err
}

func (r *AnalyticsRepo) AgentMetrics(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) ([]contract.AnalyticsAgentMetric, error) {
	var rows []contract.AnalyticsAgentMetric
	err := tx.WithContext(ctx).Raw(`SELECT
  user_record.id AS agent_id,
  user_record.display_name AS agent_name,
  user_record.email::text AS agent_email,
  COUNT(DISTINCT conversation_record.id) FILTER (
    WHERE conversation_record.created_at>=? AND conversation_record.created_at<?
  )::bigint AS assigned_count,
  COUNT(DISTINCT conversation_record.id) FILTER (
    WHERE conversation_record.status IN ('resolved','closed')
    AND COALESCE(conversation_record.closed_at,conversation_record.updated_at)>=?
    AND COALESCE(conversation_record.closed_at,conversation_record.updated_at)<?
  )::bigint AS resolved_count,
  COUNT(DISTINCT conversation_record.id) FILTER (
    WHERE conversation_record.status IN ('open','pending')
  )::bigint AS active_count,
  COALESCE(MAX(agent_message_metrics.agent_message_count),0)::bigint AS agent_message_count,
  COALESCE(AVG(EXTRACT(EPOCH FROM (
    first_agent_message.first_agent_message_at - first_customer_message.first_customer_message_at
  ))) FILTER (
    WHERE first_agent_message.first_agent_message_at>=first_customer_message.first_customer_message_at
  ),0) AS avg_first_response_seconds
  FROM users AS user_record
  LEFT JOIN conversations AS conversation_record
  ON conversation_record.tenant_id=user_record.tenant_id
  AND conversation_record.assigned_user_id=user_record.id
  LEFT JOIN LATERAL (
    SELECT COUNT(*)::bigint AS agent_message_count
    FROM messages AS agent_message
    WHERE agent_message.tenant_id=user_record.tenant_id
    AND agent_message.sender_id=user_record.id
    AND agent_message.sender_type='agent'
    AND agent_message.created_at>=? AND agent_message.created_at<?
  ) AS agent_message_metrics ON TRUE
  LEFT JOIN LATERAL (
    SELECT MIN(customer_message.created_at) AS first_customer_message_at
    FROM messages AS customer_message
    WHERE customer_message.tenant_id=conversation_record.tenant_id
    AND customer_message.conversation_id=conversation_record.id
    AND customer_message.sender_type='customer'
  ) AS first_customer_message ON TRUE
  LEFT JOIN LATERAL (
    SELECT MIN(agent_message.created_at) AS first_agent_message_at
    FROM messages AS agent_message
    WHERE agent_message.tenant_id=conversation_record.tenant_id
    AND agent_message.conversation_id=conversation_record.id
    AND agent_message.sender_type='agent'
    AND agent_message.sender_id=user_record.id
  ) AS first_agent_message ON TRUE
  WHERE user_record.tenant_id=? AND user_record.status='active'
  GROUP BY user_record.id,user_record.display_name,user_record.email
  ORDER BY resolved_count DESC,assigned_count DESC`,
		from, end, from, end, from, end, tenantID).Scan(&rows).Error
	return rows, err
}

func (r *AnalyticsRepo) AIUsage(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) ([]contract.AnalyticsAIUsageItem, error) {
	var rows []contract.AnalyticsAIUsageItem
	err := tx.WithContext(ctx).Raw(`SELECT
  COALESCE(provider,'unknown') AS provider_name,
  COALESCE(model_name,'unknown') AS model_name,
  COUNT(*)::bigint AS run_count,
  COUNT(*) FILTER(WHERE status='success')::bigint AS succeeded_count,
  COUNT(*) FILTER(WHERE status='failed')::bigint AS failed_count,
  COALESCE(SUM(input_tokens),0)::bigint AS input_token_count,
  COALESCE(SUM(output_tokens),0)::bigint AS output_token_count,
  COALESCE(AVG(latency_ms) FILTER(WHERE latency_ms IS NOT NULL),0) AS average_latency_ms
  FROM ai_runs
  WHERE tenant_id=? AND created_at>=? AND created_at<?
  GROUP BY provider,model_name ORDER BY run_count DESC`, tenantID, from, end).Scan(&rows).Error
	return rows, err
}

func (r *AnalyticsRepo) CustomerSummary(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) (contract.AnalyticsCustomerSummary, error) {
	var out contract.AnalyticsCustomerSummary
	err := tx.WithContext(ctx).Raw(`SELECT
  (SELECT COUNT(*) FROM customers WHERE tenant_id=? AND deleted_at IS NULL AND created_at>=? AND created_at<?) AS new_customer_count,
  (SELECT COUNT(DISTINCT customer_id) FROM conversations WHERE tenant_id=? AND created_at>=? AND created_at<?) AS active_customer_count,
  (SELECT COUNT(*) FROM (
    SELECT customer_id FROM conversations
    WHERE tenant_id=? AND created_at>=? AND created_at<?
    GROUP BY customer_id HAVING COUNT(*)>1
  ) AS repeat_customer_groups) AS repeat_customer_count`,
		tenantID, from, end, tenantID, from, end, tenantID, from, end).Scan(&out).Error
	return out, err
}

func (r *AnalyticsRepo) TopCustomers(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) ([]contract.AnalyticsTopCustomer, error) {
	var rows []contract.AnalyticsTopCustomer
	err := tx.WithContext(ctx).Raw(`SELECT
  customer_record.id AS customer_id,
  COALESCE(customer_record.display_name,'Unknown') AS customer_name,
  COALESCE(customer_record.email::text,'') AS customer_email,
  COUNT(conversation_record.id)::bigint AS conversation_count,
  MAX(conversation_record.created_at) AS last_contact_at
  FROM customers AS customer_record
  JOIN conversations AS conversation_record
  ON conversation_record.tenant_id=customer_record.tenant_id
  AND conversation_record.customer_id=customer_record.id
  WHERE customer_record.tenant_id=? AND conversation_record.created_at>=? AND conversation_record.created_at<?
  GROUP BY customer_record.id,customer_record.display_name,customer_record.email
  ORDER BY conversation_count DESC,last_contact_at DESC LIMIT 10`, tenantID, from, end).Scan(&rows).Error
	return rows, err
}

func (r *AnalyticsRepo) ListSavedReports(ctx context.Context, tx *gorm.DB) ([]model.AnalyticsSavedReportModel, error) {
	var rows []model.AnalyticsSavedReportModel
	err := tx.WithContext(ctx).Order("updated_at DESC").Find(&rows).Error
	return rows, err
}

func (r *AnalyticsRepo) CreateSavedReport(ctx context.Context, tx *gorm.DB, item model.AnalyticsSavedReportModel) error {
	return tx.WithContext(ctx).Create(&item).Error
}

func (r *AnalyticsRepo) DeleteSavedReport(ctx context.Context, tx *gorm.DB, id uuid.UUID) (int64, error) {
	res := tx.WithContext(ctx).Where("id=?", id).Delete(&model.AnalyticsSavedReportModel{})
	return res.RowsAffected, res.Error
}

func (r *AnalyticsRepo) ExportConversations(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) ([]contract.AnalyticsConversationExport, error) {
	var rows []contract.AnalyticsConversationExport
	err := tx.WithContext(ctx).Raw(`SELECT
  conversation_record.created_at AS created_at,
  conversation_record.status AS conversation_status,
  conversation_record.priority AS priority_level,
  channel_record.name AS channel_name,
  conversation_record.handling_mode AS handling_mode
  FROM conversations AS conversation_record
  JOIN channels AS channel_record
  ON channel_record.tenant_id=conversation_record.tenant_id
  AND channel_record.id=conversation_record.channel_id
  WHERE conversation_record.tenant_id=?
  AND conversation_record.created_at>=?
  AND conversation_record.created_at<?
  ORDER BY conversation_record.created_at DESC LIMIT 20000`, tenantID, from, end).Scan(&rows).Error
	return rows, err
}

func (r *AnalyticsRepo) ExportChannels(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) ([]contract.AnalyticsChannelExport, error) {
	var rows []contract.AnalyticsChannelExport
	err := tx.WithContext(ctx).Raw(`SELECT
  channel_record.name AS channel_name,
  channel_record.type AS channel_type,
  COUNT(DISTINCT conversation_record.id)::bigint AS conversation_count,
  COUNT(DISTINCT conversation_record.id) FILTER(WHERE conversation_record.status IN('resolved','closed'))::bigint AS resolved_count,
  COUNT(DISTINCT message_record.id)::bigint AS message_count
  FROM channels AS channel_record
  LEFT JOIN conversations AS conversation_record
  ON conversation_record.tenant_id=channel_record.tenant_id
  AND conversation_record.channel_id=channel_record.id
  AND conversation_record.created_at>=? AND conversation_record.created_at<?
  LEFT JOIN messages AS message_record
  ON message_record.tenant_id=conversation_record.tenant_id
  AND message_record.conversation_id=conversation_record.id
  AND message_record.created_at>=? AND message_record.created_at<?
  AND message_record.status='sent'
  WHERE channel_record.tenant_id=?
  GROUP BY channel_record.id,channel_record.name,channel_record.type
  ORDER BY conversation_count DESC`, from, end, from, end, tenantID).Scan(&rows).Error
	return rows, err
}

func (r *AnalyticsRepo) ExportAgents(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) ([]contract.AnalyticsAgentExport, error) {
	var rows []contract.AnalyticsAgentExport
	err := tx.WithContext(ctx).Raw(`SELECT
  user_record.display_name AS agent_name,
  user_record.email::text AS agent_email,
  COUNT(DISTINCT conversation_record.id) FILTER(WHERE conversation_record.created_at>=? AND conversation_record.created_at<?)::bigint AS assigned_count,
  COUNT(DISTINCT conversation_record.id) FILTER(WHERE conversation_record.status IN('resolved','closed') AND COALESCE(conversation_record.closed_at,conversation_record.updated_at)>=? AND COALESCE(conversation_record.closed_at,conversation_record.updated_at)<?)::bigint AS resolved_count,
  COUNT(DISTINCT conversation_record.id) FILTER(WHERE conversation_record.status IN('open','pending'))::bigint AS active_count
  FROM users AS user_record
  LEFT JOIN conversations AS conversation_record
  ON conversation_record.tenant_id=user_record.tenant_id AND conversation_record.assigned_user_id=user_record.id
  WHERE user_record.tenant_id=? AND user_record.status='active'
  GROUP BY user_record.id,user_record.display_name,user_record.email
  ORDER BY assigned_count DESC`, from, end, from, end, tenantID).Scan(&rows).Error
	return rows, err
}

func (r *AnalyticsRepo) ExportAIUsage(ctx context.Context, tx *gorm.DB, from, end time.Time, tenantID uuid.UUID) ([]contract.AnalyticsAIUsageExport, error) {
	var rows []contract.AnalyticsAIUsageExport
	err := tx.WithContext(ctx).Raw(`SELECT
  COALESCE(provider,'unknown') AS provider_name,
  COALESCE(model_name,'unknown') AS model_name,
  status AS run_status,
  COUNT(*)::bigint AS run_count,
  COALESCE(SUM(input_tokens),0)::bigint AS input_token_count,
  COALESCE(SUM(output_tokens),0)::bigint AS output_token_count
  FROM ai_runs
  WHERE tenant_id=? AND created_at>=? AND created_at<?
  GROUP BY provider,model_name,status ORDER BY run_count DESC`, tenantID, from, end).Scan(&rows).Error
	return rows, err
}
