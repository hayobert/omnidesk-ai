// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/quality 定义的 QualityRepo 接口。
package repo

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// QualityRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type QualityRepo struct{}

// NewQualityRepo 构造 quality 模块的 QualityRepo。
func NewQualityRepo() *QualityRepo { return &QualityRepo{} }

func (r *QualityRepo) ListScorecards(ctx context.Context, tx *gorm.DB) ([]map[string]any, error) {
	var rows []map[string]any
	err := tx.WithContext(ctx).Table("quality_scorecards").Where("deleted_at IS NULL").Order("created_at DESC").Find(&rows).Error
	return rows, err
}

func (r *QualityRepo) ScorecardCriteria(ctx context.Context, tx *gorm.DB, scorecardID any) ([]map[string]any, error) {
	var criteria []map[string]any
	err := tx.WithContext(ctx).Table("quality_criteria").Where("scorecard_id=?", scorecardID).Order("sort_order").Find(&criteria).Error
	return criteria, err
}

// CreateScorecard 在传入的事务上开启嵌套事务，保持历史原子性语义。
func (r *QualityRepo) CreateScorecard(ctx context.Context, tx *gorm.DB, id, tenantID, userID uuid.UUID, name, description string, criteria []contract.QualityCriterionInput) error {
	return tx.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		if err := db.Table("quality_scorecards").Create(map[string]any{"id": id, "tenant_id": tenantID, "name": name, "description": description, "created_by": userID}).Error; err != nil {
			return err
		}
		for i, v := range criteria {
			if err := db.Table("quality_criteria").Create(map[string]any{"id": uuid.New(), "tenant_id": tenantID, "scorecard_id": id, "name": v.Name, "description": v.Description, "weight": v.Weight, "sort_order": i}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *QualityRepo) DashboardTotal(ctx context.Context, tx *gorm.DB) (int64, error) {
	var total int64
	err := tx.WithContext(ctx).Table("quality_reviews").Count(&total).Error
	return total, err
}

func (r *QualityRepo) DashboardAverage(ctx context.Context, tx *gorm.DB) float64 {
	var average float64
	_ = tx.WithContext(ctx).Table("quality_reviews").Select("COALESCE(AVG(overall_score),0)").Where("status='completed'").Scan(&average).Error
	return average
}

func (r *QualityRepo) DashboardLow(ctx context.Context, tx *gorm.DB) int64 {
	var low int64
	_ = tx.WithContext(ctx).Table("quality_reviews").Where("status='completed' AND overall_score<70").Count(&low).Error
	return low
}

func (r *QualityRepo) DashboardOpenFlags(ctx context.Context, tx *gorm.DB) int64 {
	var open int64
	_ = tx.WithContext(ctx).Table("quality_flags").Where("status='open'").Count(&open).Error
	return open
}

func (r *QualityRepo) DashboardRecent(ctx context.Context, tx *gorm.DB) []map[string]any {
	var recent []map[string]any
	_ = tx.WithContext(ctx).Table("quality_reviews AS qr").Select("qr.id,qr.conversation_id,qr.review_type,qr.status,qr.overall_score,qr.summary,qr.created_at,c.subject").Joins("JOIN conversations c ON c.id=qr.conversation_id AND c.tenant_id=qr.tenant_id").Order("qr.created_at DESC").Limit(10).Scan(&recent).Error
	return recent
}

func (r *QualityRepo) ListReviews(ctx context.Context, tx *gorm.DB, status, agent string) ([]map[string]any, error) {
	q := tx.WithContext(ctx).Table("quality_reviews AS qr").Select("qr.*,c.subject").Joins("JOIN conversations c ON c.id=qr.conversation_id AND c.tenant_id=qr.tenant_id").Order("qr.created_at DESC")
	if status != "" {
		q = q.Where("qr.status=?", status)
	}
	if agent != "" {
		q = q.Where("qr.agent_id=?", agent)
	}
	var rows []map[string]any
	err := q.Limit(200).Scan(&rows).Error
	return rows, err
}

// ConversationByID 记录不存在时返回 (nil, nil)。
func (r *QualityRepo) ConversationByID(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) (*model.ConversationModel, error) {
	var conv model.ConversationModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND id=?", tenantID, conversationID).First(&conv).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

func (r *QualityRepo) Transcript(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) ([]model.MessageModel, error) {
	var messages []model.MessageModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND conversation_id=? AND message_type='text'", tenantID, conversationID).Order("sequence_no ASC").Limit(500).Find(&messages).Error
	return messages, err
}

// SaveReview 在传入的事务上开启嵌套事务，保持历史原子性语义。
func (r *QualityRepo) SaveReview(ctx context.Context, tx *gorm.DB, reviewID, tenantID, conversationID uuid.UUID, agentID, reviewerID *uuid.UUID, assessment contract.QualityAssessment, createdAt time.Time) error {
	return tx.WithContext(ctx).Transaction(func(db *gorm.DB) error {
		if err := db.Table("quality_reviews").Create(map[string]any{
			"id": reviewID, "tenant_id": tenantID, "conversation_id": conversationID,
			"agent_id": agentID, "reviewer_id": reviewerID, "review_type": "ai",
			"status": "completed", "overall_score": assessment.OverallScore,
			"summary": assessment.Summary, "strengths": jsonStringArray(assessment.Strengths),
			"improvements": jsonStringArray(assessment.Improvements), "created_at": createdAt, "completed_at": createdAt,
		}).Error; err != nil {
			return err
		}
		for _, f := range assessment.Flags {
			if f.Category == "" {
				continue
			}
			if !validValue(f.Severity, "low", "medium", "high", "critical") {
				f.Severity = "medium"
			}
			if err := db.Table("quality_flags").Create(map[string]any{
				"id": uuid.New(), "tenant_id": tenantID, "review_id": reviewID,
				"category": f.Category, "severity": f.Severity, "evidence": f.Evidence,
				"recommendation": f.Recommendation, "status": "open",
			}).Error; err != nil {
				return err
			}
		}
		for _, v := range assessment.Criteria {
			if v.Name == "" {
				continue
			}
			score := v.Score
			if score < 0 {
				score = 0
			}
			if score > 100 {
				score = 100
			}
			if err := db.Table("quality_review_criteria").Create(map[string]any{
				"id": uuid.New(), "tenant_id": tenantID, "review_id": reviewID,
				"criterion_name": v.Name, "score": score, "feedback": v.Feedback,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func validValue(value string, allowed ...string) bool {
	for _, item := range allowed {
		if value == item {
			return true
		}
	}
	return false
}

// jsonStringArray 把 []string 序列化为 JSON 文本，避免 GORM 把切片展开成
// 多个 VALUES 参数而让 PostgreSQL 把 jsonb 列误判为 record。
func jsonStringArray(values []string) string {
	if len(values) == 0 {
		return "[]"
	}
	raw, _ := json.Marshal(values)
	return string(raw)
}

func (r *QualityRepo) UpdateFlag(ctx context.Context, tx *gorm.DB, id uuid.UUID, status, note string, now time.Time) (int64, error) {
	res := tx.WithContext(ctx).Table("quality_flags").Where("id=?", id).Updates(map[string]any{"status": status, "resolution_note": note, "updated_at": now})
	return res.RowsAffected, res.Error
}

// ReviewByID 记录不存在时返回 (nil, nil)。
func (r *QualityRepo) ReviewByID(ctx context.Context, tx *gorm.DB, id uuid.UUID) (map[string]any, error) {
	var review map[string]any
	err := tx.WithContext(ctx).Table("quality_reviews").Where("id=?", id).Take(&review).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return review, nil
}

func (r *QualityRepo) ReviewFlags(ctx context.Context, tx *gorm.DB, id uuid.UUID) []map[string]any {
	var flags []map[string]any
	_ = tx.WithContext(ctx).Table("quality_flags").Where("review_id=?", id).Order("created_at").Find(&flags).Error
	return flags
}

func (r *QualityRepo) ReviewCriteria(ctx context.Context, tx *gorm.DB, id uuid.UUID) []map[string]any {
	var criteria []map[string]any
	_ = tx.WithContext(ctx).Table("quality_review_criteria").Where("review_id=?", id).Order("created_at").Find(&criteria).Error
	return criteria
}
