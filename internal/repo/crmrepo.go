// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/crm 定义的 CRMRepo 接口。
package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// CRMRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type CRMRepo struct{}

// NewCRMRepo 构造 crm 模块的 CRMRepo。
func NewCRMRepo() *CRMRepo { return &CRMRepo{} }

func notFound(err error) bool { return err == gorm.ErrRecordNotFound }

func (r *CRMRepo) CustomerCountForTimeline(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.CustomerModel{}).Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID).Count(&count).Error
	return count, err
}

func (r *CRMRepo) CustomerCountForAttribute(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.CustomerModel{}).Where("tenant_id=? AND id=? AND deleted_at IS NULL", tenantID, customerID).Count(&count).Error
	return count, err
}

func (r *CRMRepo) Timeline(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) ([]model.CustomerTimelineEventModel, error) {
	var rows []model.CustomerTimelineEventModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND customer_id = ?", tenantID, customerID).Order("occurred_at DESC").Limit(200).Find(&rows).Error
	return rows, err
}

func (r *CRMRepo) ListAttributes(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) ([]model.CustomerAttributeModel, error) {
	var rows []model.CustomerAttributeModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND customer_id = ?", tenantID, customerID).Order("attribute_key").Find(&rows).Error
	return rows, err
}

func (r *CRMRepo) UpsertAttributeSQL(ctx context.Context, tx *gorm.DB, item model.CustomerAttributeModel, tenantID uuid.UUID, value []byte) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO customer_attributes(id,tenant_id,customer_id,attribute_key,value,created_by,updated_by,created_at,updated_at) VALUES(?,?,?,?,?::jsonb,?,?,?,?) ON CONFLICT(tenant_id,customer_id,attribute_key) DO UPDATE SET value=EXCLUDED.value,updated_by=EXCLUDED.updated_by,updated_at=EXCLUDED.updated_at`, item.ID, tenantID, item.CustomerID, item.AttributeKey, string(value), item.CreatedBy, item.UpdatedBy, item.CreatedAt, item.UpdatedAt).Error
}

// AttributeByKey 记录不存在时返回 (nil, nil)。
func (r *CRMRepo) AttributeByKey(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, key string) (*model.CustomerAttributeModel, error) {
	var item model.CustomerAttributeModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND customer_id = ? AND attribute_key = ?", tenantID, customerID, key).First(&item).Error
	if notFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *CRMRepo) DeleteAttribute(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID, key string) (int64, error) {
	result := tx.WithContext(ctx).Where("tenant_id=? AND customer_id=? AND attribute_key=?", tenantID, customerID, key).Delete(&model.CustomerAttributeModel{})
	return result.RowsAffected, result.Error
}

func (r *CRMRepo) ListSegments(ctx context.Context, tx *gorm.DB) ([]model.CustomerSegmentModel, error) {
	var rows []model.CustomerSegmentModel
	err := tx.WithContext(ctx).Where("deleted_at IS NULL").Order("updated_at DESC").Find(&rows).Error
	return rows, err
}

func (r *CRMRepo) CountSegmentCustomers(ctx context.Context, tx *gorm.DB, where string, args []any) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Table("customers AS cu").Where(where, args...).Count(&count).Error
	return count, err
}

func (r *CRMRepo) CreateSegment(ctx context.Context, tx *gorm.DB, item *model.CustomerSegmentModel) error {
	return tx.WithContext(ctx).Create(item).Error
}

func (r *CRMRepo) ArchiveSegment(ctx context.Context, tx *gorm.DB, id uuid.UUID, now time.Time) (int64, error) {
	res := tx.WithContext(ctx).Model(&model.CustomerSegmentModel{}).Where("id=? AND deleted_at IS NULL", id).Update("deleted_at", now)
	return res.RowsAffected, res.Error
}

// SegmentByID 记录不存在时返回 (nil, nil)。
func (r *CRMRepo) SegmentByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.CustomerSegmentModel, error) {
	var seg model.CustomerSegmentModel
	err := tx.WithContext(ctx).Where("id=? AND deleted_at IS NULL", id).First(&seg).Error
	if notFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &seg, nil
}

func (r *CRMRepo) SegmentCustomers(ctx context.Context, tx *gorm.DB, where string, args []any) ([]model.CustomerModel, error) {
	var rows []model.CustomerModel
	err := tx.WithContext(ctx).Table("customers AS cu").Select("cu.*").Where(where, args...).Order("cu.updated_at DESC").Limit(500).Scan(&rows).Error
	return rows, err
}

// CountCustomersByIDs 返回指定客户中仍存在的数量，用于校验显式成员。
func (r *CRMRepo) CountCustomersByIDs(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, ids []uuid.UUID) (int64, error) {
	if len(ids) == 0 {
		return 0, nil
	}
	var count int64
	err := tx.WithContext(ctx).Model(&model.CustomerModel{}).
		Where("tenant_id=? AND id IN ? AND deleted_at IS NULL", tenantID, ids).Count(&count).Error
	return count, err
}

// UpsertSegmentMembers 写入分群显式加入/排除关系。
func (r *CRMRepo) UpsertSegmentMembers(ctx context.Context, tx *gorm.DB, tenantID, segmentID uuid.UUID, createdBy *uuid.UUID, customerIDs []uuid.UUID, included bool) error {
	rows := make([]model.CustomerSegmentMemberModel, 0, len(customerIDs))
	now := time.Now().UTC()
	for _, customerID := range customerIDs {
		rows = append(rows, model.CustomerSegmentMemberModel{
			TenantID: tenantID, SegmentID: segmentID, CustomerID: customerID,
			Included: included, CreatedBy: createdBy, CreatedAt: now,
		})
	}
	if len(rows) == 0 {
		return nil
	}
	for _, row := range rows {
		err := tx.WithContext(ctx).Exec(`
			INSERT INTO customer_segment_members (tenant_id, segment_id, customer_id, included, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?)
			ON CONFLICT (tenant_id, segment_id, customer_id)
			DO UPDATE SET included=EXCLUDED.included, created_by=EXCLUDED.created_by`,
			row.TenantID, row.SegmentID, row.CustomerID, row.Included, row.CreatedBy, row.CreatedAt).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *CRMRepo) ListFollowups(ctx context.Context, tx *gorm.DB, status string, assignee *uuid.UUID) ([]model.CustomerFollowupModel, error) {
	q := tx.WithContext(ctx).Model(&model.CustomerFollowupModel{})
	if status != "" {
		q = q.Where("status=?", status)
	}
	if assignee != nil {
		q = q.Where("assigned_user_id=?", assignee)
	}
	var rows []model.CustomerFollowupModel
	err := q.Order("due_at ASC NULLS LAST,created_at DESC").Limit(500).Find(&rows).Error
	return rows, err
}

func (r *CRMRepo) ActiveUserCount(ctx context.Context, tx *gorm.DB, userID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Table("users").Where("id=? AND status='active'", userID).Count(&count).Error
	return count, err
}

func (r *CRMRepo) CustomerCountForFollowup(ctx context.Context, tx *gorm.DB, customerID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.CustomerModel{}).Where("id=? AND deleted_at IS NULL", customerID).Count(&count).Error
	return count, err
}

func (r *CRMRepo) CreateFollowup(ctx context.Context, tx *gorm.DB, item *model.CustomerFollowupModel) error {
	return tx.WithContext(ctx).Create(item).Error
}

func (r *CRMRepo) InsertFollowupTimeline(ctx context.Context, tx *gorm.DB, id, tenantID, customerID, actorID uuid.UUID, title string, now time.Time) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO customer_timeline_events(id,tenant_id,customer_id,actor_type,actor_id,event_type,title,payload,occurred_at,created_at) VALUES(?,?,?,'agent',?,'followup.created',?, '{}'::jsonb,?,?)`, id, tenantID, customerID, actorID, title, now, now).Error
}

func (r *CRMRepo) UpdateFollowupStatus(ctx context.Context, tx *gorm.DB, id uuid.UUID, updates map[string]any) (int64, error) {
	res := tx.WithContext(ctx).Model(&model.CustomerFollowupModel{}).Where("id=?", id).Updates(updates)
	return res.RowsAffected, res.Error
}

// CustomerByID 记录不存在时返回 (nil, nil)。
func (r *CRMRepo) CustomerByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (*model.CustomerModel, error) {
	var current model.CustomerModel
	err := tx.WithContext(ctx).Where("id=? AND deleted_at IS NULL", id).First(&current).Error
	if notFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &current, nil
}

func (r *CRMRepo) UpdateLifecycle(ctx context.Context, tx *gorm.DB, id uuid.UUID, stage string, now time.Time) error {
	return tx.WithContext(ctx).Model(&model.CustomerModel{}).Where("id=?", id).Updates(map[string]any{"lifecycle_stage": stage, "lifecycle_updated_at": now, "updated_at": now}).Error
}

func (r *CRMRepo) CreateLifecycleEvent(ctx context.Context, tx *gorm.DB, event *model.CustomerLifecycleEventModel) error {
	return tx.WithContext(ctx).Create(event).Error
}

func (r *CRMRepo) InsertLifecycleTimeline(ctx context.Context, tx *gorm.DB, id, tenantID, customerID uuid.UUID, actorID *uuid.UUID, from, to string, now time.Time) error {
	return tx.WithContext(ctx).Exec(`INSERT INTO customer_timeline_events(id,tenant_id,customer_id,actor_type,actor_id,event_type,title,payload,occurred_at,created_at) VALUES(?,?,?,'system',?,'lifecycle.changed',?,jsonb_build_object('from',?,'to',?),?,?)`, id, tenantID, customerID, actorID, "客户阶段："+from+" → "+to, from, to, now, now).Error
}

func (r *CRMRepo) LifecycleStages(ctx context.Context, tx *gorm.DB) ([]contract.CRMStageCount, error) {
	var rows []contract.CRMStageCount
	err := tx.WithContext(ctx).Raw(`SELECT lifecycle_stage AS stage,COUNT(*)::bigint AS count FROM customers WHERE deleted_at IS NULL GROUP BY lifecycle_stage ORDER BY lifecycle_stage`).Scan(&rows).Error
	return rows, err
}

func (r *CRMRepo) FollowupStats(ctx context.Context, tx *gorm.DB) (contract.CRMFollowupStats, error) {
	var out contract.CRMFollowupStats
	err := tx.WithContext(ctx).Raw(`SELECT COUNT(*) FILTER(WHERE status IN ('open','in_progress')) AS open,COUNT(*) FILTER(WHERE status IN ('open','in_progress') AND due_at<now()) AS overdue,COUNT(*) FILTER(WHERE status='completed' AND completed_at>=date_trunc('month',now())) AS completed FROM customer_followups`).Scan(&out).Error
	return out, err
}

func (r *CRMRepo) EngagementStats(ctx context.Context, tx *gorm.DB) (contract.CRMEngagementStats, error) {
	var out contract.CRMEngagementStats
	err := tx.WithContext(ctx).Raw(`SELECT
		(SELECT COUNT(*) FROM customers WHERE deleted_at IS NULL) AS total_customers,
		(SELECT COUNT(*) FROM customers WHERE deleted_at IS NULL AND last_contact_at >= now() - interval '30 days') AS recently_contacted_30d,
		(SELECT COUNT(*) FROM (SELECT customer_id FROM conversations WHERE customer_id IS NOT NULL GROUP BY customer_id HAVING COUNT(*) > 1) AS repeat_customer_rows) AS repeat_customers,
		(SELECT COUNT(*) FROM conversations) AS total_conversations`).Scan(&out).Error
	return out, err
}

func (r *CRMRepo) ListCustomerFollowups(ctx context.Context, tx *gorm.DB, customerID uuid.UUID) ([]model.CustomerFollowupModel, error) {
	var rows []model.CustomerFollowupModel
	err := tx.WithContext(ctx).Where("customer_id=?", customerID).Order("due_at ASC NULLS LAST,created_at DESC").Limit(200).Find(&rows).Error
	return rows, err
}

func (r *CRMRepo) AssignOwner(ctx context.Context, tx *gorm.DB, customerID uuid.UUID, owner any, now time.Time) (int64, error) {
	res := tx.WithContext(ctx).Model(&model.CustomerModel{}).Where("id=? AND deleted_at IS NULL", customerID).Updates(map[string]any{"owner_user_id": owner, "updated_at": now})
	return res.RowsAffected, res.Error
}
