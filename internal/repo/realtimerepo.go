// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/realtime 定义的 RealtimeRepo 接口。
//
// SSE 流不能长期占用一个租户事务，因此这里沿用历史做法：每次轮询在传入的 db 上
// 开启短事务并用 tenant.SetContext 设置 RLS 上下文，而不是使用长连接事务。
package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// RealtimeRepo 无状态；db 由 handler 传入。
type RealtimeRepo struct{}

// NewRealtimeRepo 构造 realtime 模块的 RealtimeRepo。
func NewRealtimeRepo() *RealtimeRepo { return &RealtimeRepo{} }

// EventCreatedAt 查询 Last-Event-ID 对应事件的时间；失败时由 logic 忽略。
func (r *RealtimeRepo) EventCreatedAt(ctx context.Context, db *gorm.DB, tenantID, conversationID, eventID uuid.UUID) (time.Time, error) {
	var at time.Time
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tenant.SetContext(tx, tenantID); e != nil {
			return e
		}
		var event model.ConversationEventModel
		if e := tx.Where("tenant_id=? AND conversation_id=? AND id=?", tenantID, conversationID, eventID).First(&event).Error; e != nil {
			return e
		}
		at = event.CreatedAt
		return nil
	})
	return at, err
}

func (r *RealtimeRepo) ConversationExists(ctx context.Context, db *gorm.DB, tenantID, conversationID uuid.UUID) (int64, error) {
	var count int64
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tenant.SetContext(tx, tenantID); e != nil {
			return e
		}
		return tx.Model(&model.ConversationModel{}).Where("tenant_id=? AND id=?", tenantID, conversationID).Count(&count).Error
	})
	return count, err
}

func (r *RealtimeRepo) EventsSince(ctx context.Context, db *gorm.DB, tenantID, conversationID uuid.UUID, since time.Time) ([]model.ConversationEventModel, error) {
	var rows []model.ConversationEventModel
	err := db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if e := tenant.SetContext(tx, tenantID); e != nil {
			return e
		}
		return tx.Where("tenant_id=? AND conversation_id=? AND created_at > ?", tenantID, conversationID, since).Order("created_at ASC").Limit(100).Find(&rows).Error
	})
	return rows, err
}
