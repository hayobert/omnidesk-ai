// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"net/http"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

// RealtimeLogic 实现 realtime 模块的业务逻辑。
type RealtimeLogic struct {
	ctx  context.Context
	repo *repo.RealtimeRepo
}

// NewRealtimeLogic 构造每请求一份的 RealtimeLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewRealtimeLogic(ctx context.Context) *RealtimeLogic {
	return &RealtimeLogic{ctx: ctx, repo: repo.NewRealtimeRepo()}
}

// Since 根据 Last-Event-ID 修正游标；查询失败时保持原游标（与历史行为一致）。
func (l *RealtimeLogic) Since(db *gorm.DB, tenantID, conversationID uuid.UUID, since time.Time, lastEventID *uuid.UUID) time.Time {
	if lastEventID == nil {
		return since
	}
	if at, err := l.repo.EventCreatedAt(l.ctx, db, tenantID, conversationID, *lastEventID); err == nil {
		since = at
	}
	return since
}

// EnsureConversation 在建立长连接前校验会话可访问。
func (l *RealtimeLogic) EnsureConversation(db *gorm.DB, tenantID, conversationID uuid.UUID) error {
	count, err := l.repo.ConversationExists(l.ctx, db, tenantID, conversationID)
	if err != nil || count == 0 {
		return apperrors.New(apperrors.CodeConversationNotFound, "conversation not found", http.StatusNotFound)
	}
	return nil
}

func (l *RealtimeLogic) Events(db *gorm.DB, tenantID, conversationID uuid.UUID, since time.Time) ([]model.ConversationEventModel, error) {
	return l.repo.EventsSince(l.ctx, db, tenantID, conversationID, since)
}
