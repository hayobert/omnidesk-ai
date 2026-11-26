// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/integration 定义的 IntegrationRepo 接口。
package repo

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// IntegrationRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type IntegrationRepo struct{}

// NewIntegrationRepo 构造 integration 模块的 IntegrationRepo。
func NewIntegrationRepo() *IntegrationRepo { return &IntegrationRepo{} }

// WithTenant 仅供没有租户中间件的入口（webhook / worker）使用：在根库上开启事务并设置租户上下文。
// 与历史行为一致：调用方传入根 db，由事务内的 set_config 保证 RLS。
func (r *IntegrationRepo) WithTenant(ctx context.Context, db *gorm.DB, tenantID uuid.UUID, fn func(tx *gorm.DB) error) error {
	return db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tenant.SetContext(tx, tenantID); err != nil {
			return err
		}
		return fn(tx)
	})
}

func (r *IntegrationRepo) ResolvePublicChannel(ctx context.Context, db *gorm.DB, publicKey string) (contract.IntegrationResolvedChannel, error) {
	var out contract.IntegrationResolvedChannel
	err := db.WithContext(ctx).Raw("SELECT tenant_id, channel_id, channel_type, channel_status, tenant_status FROM resolve_public_channel(?)", publicKey).Scan(&out).Error
	return out, err
}

func (r *IntegrationRepo) ListIntegrations(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID) ([]model.ChannelIntegrationModel, error) {
	var rows []model.ChannelIntegrationModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND channel_id=?", tenantID, channelID).Find(&rows).Error
	return rows, err
}

// FindChannel 记录不存在时返回 (nil, nil)。
func (r *IntegrationRepo) FindChannel(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID) (*model.ChannelModel, error) {
	var channel model.ChannelModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND id=?", tenantID, channelID).First(&channel).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &channel, nil
}

func (r *IntegrationRepo) UpsertIntegration(ctx context.Context, tx *gorm.DB, item model.ChannelIntegrationModel) error {
	return tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns: []clause.Column{{Name: "tenant_id"}, {Name: "channel_id"}},
		DoUpdates: clause.AssignmentColumns([]string{
			"provider", "external_account_id", "encrypted_credentials", "webhook_secret_hash", "status", "updated_at",
		}),
	}).Create(&item).Error
}

// ReloadIntegration 记录不存在时返回 (nil, nil)。
func (r *IntegrationRepo) ReloadIntegration(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID) (*model.ChannelIntegrationModel, error) {
	var item model.ChannelIntegrationModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND channel_id=?", tenantID, channelID).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *IntegrationRepo) LoadActiveIntegration(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID) (model.ChannelIntegrationModel, error) {
	var item model.ChannelIntegrationModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND channel_id=? AND status='active'", tenantID, channelID).First(&item).Error
	return item, err
}

// FindDeliveryByProviderMessageID 记录不存在时返回 (nil, nil)。
func (r *IntegrationRepo) FindDeliveryByProviderMessageID(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, providerMessageID string) (*model.ChannelDeliveryModel, error) {
	var delivery model.ChannelDeliveryModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND provider = 'whatsapp' AND provider_message_id = ?", tenantID, providerMessageID).First(&delivery).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &delivery, nil
}

func (r *IntegrationRepo) UpdateDelivery(ctx context.Context, tx *gorm.DB, tenantID, deliveryID uuid.UUID, updates map[string]any) error {
	return tx.WithContext(ctx).Model(&model.ChannelDeliveryModel{}).Where("tenant_id = ? AND id = ?", tenantID, deliveryID).Updates(updates).Error
}

// FindMessage 记录不存在时返回 (nil, nil)。
func (r *IntegrationRepo) FindMessage(ctx context.Context, tx *gorm.DB, tenantID, messageID uuid.UUID) (*model.MessageModel, error) {
	var message model.MessageModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, messageID).First(&message).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &message, nil
}

// FindConversation 记录不存在时返回 (nil, nil)。
func (r *IntegrationRepo) FindConversation(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) (*model.ConversationModel, error) {
	var conv model.ConversationModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, conversationID).First(&conv).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

func (r *IntegrationRepo) CreateConversationEvent(ctx context.Context, tx *gorm.DB, event model.ConversationEventModel) error {
	return tx.WithContext(ctx).Create(&event).Error
}

// CreateWebhookEvent 返回 RowsAffected，0 表示重复事件。
func (r *IntegrationRepo) CreateWebhookEvent(ctx context.Context, tx *gorm.DB, hook model.ChannelWebhookEventModel) (int64, error) {
	res := tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "channel_id"}, {Name: "provider"}, {Name: "provider_event_id"}},
		DoNothing: true,
	}).Create(&hook)
	return res.RowsAffected, res.Error
}

// FindCustomerIdentity 记录不存在时返回 (nil, nil)。
func (r *IntegrationRepo) FindCustomerIdentity(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID, externalID string) (*model.CustomerIdentityModel, error) {
	var identity model.CustomerIdentityModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND channel_id=? AND external_id=?", tenantID, channelID, externalID).First(&identity).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &identity, nil
}

func (r *IntegrationRepo) CreateCustomer(ctx context.Context, tx *gorm.DB, customer model.CustomerModel) error {
	return tx.WithContext(ctx).Create(&customer).Error
}

func (r *IntegrationRepo) CreateCustomerIdentity(ctx context.Context, tx *gorm.DB, identity model.CustomerIdentityModel) error {
	return tx.WithContext(ctx).Create(&identity).Error
}

func (r *IntegrationRepo) AdvisoryLock(ctx context.Context, tx *gorm.DB, lockKey string) error {
	return tx.WithContext(ctx).Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", lockKey).Error
}

// LockOpenConversation 记录不存在时返回 (nil, nil)。
func (r *IntegrationRepo) LockOpenConversation(ctx context.Context, tx *gorm.DB, tenantID, customerID, channelID uuid.UUID) (*model.ConversationModel, error) {
	var conv model.ConversationModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id=? AND customer_id=? AND channel_id=? AND status IN ('open','pending')", tenantID, customerID, channelID).
		Order("created_at DESC").First(&conv).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

func (r *IntegrationRepo) CreateConversation(ctx context.Context, tx *gorm.DB, conv model.ConversationModel) error {
	return tx.WithContext(ctx).Create(&conv).Error
}

func (r *IntegrationRepo) NextMessageSequence(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) (int64, error) {
	var next int64
	err := tx.WithContext(ctx).Model(&model.MessageModel{}).Where("tenant_id=? AND conversation_id=?", tenantID, conversationID).
		Select("COALESCE(MAX(sequence_no),0)+1").Scan(&next).Error
	return next, err
}

func (r *IntegrationRepo) CreateMessage(ctx context.Context, tx *gorm.DB, msg model.MessageModel) error {
	return tx.WithContext(ctx).Create(&msg).Error
}

func (r *IntegrationRepo) TouchConversation(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID, updates map[string]any) error {
	// 与历史行为一致：直接用带主键的会话模型更新，避免额外拼 tenant_id 条件改变 SQL。
	conv := model.ConversationModel{ID: conversationID}
	return tx.WithContext(ctx).Model(&conv).Updates(updates).Error
}

func (r *IntegrationRepo) CreateTimelineEvent(ctx context.Context, tx *gorm.DB, event model.CustomerTimelineEventModel) error {
	return tx.WithContext(ctx).Create(&event).Error
}

func (r *IntegrationRepo) CreateUsageRecord(ctx context.Context, tx *gorm.DB, record model.UsageRecordModel) error {
	return tx.WithContext(ctx).Create(&record).Error
}

func (r *IntegrationRepo) TouchIntegration(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID, now time.Time) error {
	return tx.WithContext(ctx).Model(&model.ChannelIntegrationModel{}).Where("tenant_id=? AND channel_id=?", tenantID, channelID).Update("last_webhook_at", now).Error
}

func (r *IntegrationRepo) CreateOutboxEvent(ctx context.Context, tx *gorm.DB, event model.OutboxEventModel) error {
	return tx.WithContext(ctx).Create(&event).Error
}

// FindDeliveryForRetry 记录不存在时返回 (nil, nil)。
func (r *IntegrationRepo) FindDeliveryForRetry(ctx context.Context, tx *gorm.DB, tenantID, channelID, deliveryID uuid.UUID) (*model.ChannelDeliveryModel, error) {
	var delivery model.ChannelDeliveryModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND channel_id = ? AND id = ?", tenantID, channelID, deliveryID).First(&delivery).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &delivery, nil
}

func (r *IntegrationRepo) ResetDelivery(ctx context.Context, tx *gorm.DB, tenantID, deliveryID uuid.UUID, now time.Time) error {
	updates := map[string]any{"status": "queued", "last_error": nil, "next_attempt_at": now, "updated_at": now}
	return r.UpdateDelivery(ctx, tx, tenantID, deliveryID, updates)
}

func (r *IntegrationRepo) SetMessageStatus(ctx context.Context, tx *gorm.DB, tenantID, messageID uuid.UUID, status string) error {
	return tx.WithContext(ctx).Model(&model.MessageModel{}).Where("tenant_id=? AND id=?", tenantID, messageID).Update("status", status).Error
}

// ---- delivery worker 所需的查询 ----

func (r *IntegrationRepo) FindActiveChannel(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID) (model.ChannelModel, error) {
	var channel model.ChannelModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND id=? AND status='active'", tenantID, channelID).First(&channel).Error
	return channel, err
}

// FindIdentityByCustomer 记录不存在时返回 (nil, nil)。
func (r *IntegrationRepo) FindIdentityByCustomer(ctx context.Context, tx *gorm.DB, tenantID, channelID, customerID uuid.UUID) (*model.CustomerIdentityModel, error) {
	var identity model.CustomerIdentityModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND channel_id=? AND customer_id=?", tenantID, channelID, customerID).First(&identity).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &identity, nil
}

func (r *IntegrationRepo) CreateDelivery(ctx context.Context, tx *gorm.DB, delivery model.ChannelDeliveryModel) error {
	return tx.WithContext(ctx).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "tenant_id"}, {Name: "idempotency_key"}},
		DoNothing: true,
	}).Create(&delivery).Error
}

func (r *IntegrationRepo) LoadDeliveryByKey(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, key string) (model.ChannelDeliveryModel, error) {
	var delivery model.ChannelDeliveryModel
	err := tx.WithContext(ctx).Where("tenant_id=? AND idempotency_key=?", tenantID, key).First(&delivery).Error
	return delivery, err
}

func (r *IntegrationRepo) MarkDeliverySending(ctx context.Context, tx *gorm.DB, tenantID, deliveryID uuid.UUID, now time.Time) error {
	updates := map[string]any{"status": "sending", "attempt_count": gorm.Expr("attempt_count + 1"), "updated_at": now}
	return r.UpdateDelivery(ctx, tx, tenantID, deliveryID, updates)
}

func (r *IntegrationRepo) UpdateDeliveryResult(ctx context.Context, tx *gorm.DB, tenantID, deliveryID uuid.UUID, updates map[string]any) error {
	return r.UpdateDelivery(ctx, tx, tenantID, deliveryID, updates)
}
