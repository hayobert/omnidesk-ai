// Package repo contains the repo layer for OmniDesk AI.
package repo

import (
	"context"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// AIRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type AIRepo struct{}

// NewAIRepo 构造 ai 模块的 AIRepo。
func NewAIRepo() *AIRepo { return &AIRepo{} }

func (r *AIRepo) AdvisoryLock(ctx context.Context, tx *gorm.DB, key string) error {
	return tx.WithContext(ctx).Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", key).Error
}

func (r *AIRepo) ListModelConfigs(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) ([]model.AIModelConfigModel, error) {
	var items []model.AIModelConfigModel
	err := tx.WithContext(ctx).Where("tenant_id = ?", tenantID).
		Order("purpose ASC, is_default DESC, created_at DESC").Find(&items).Error
	return items, err
}

func (r *AIRepo) CountDefaultModels(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, purpose string) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.AIModelConfigModel{}).
		Where("tenant_id = ? AND purpose = ? AND status = 'active' AND is_default = true", tenantID, purpose).
		Count(&count).Error
	return count, err
}

func (r *AIRepo) ClearDefaultModels(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, purpose string) error {
	return tx.WithContext(ctx).Model(&model.AIModelConfigModel{}).
		Where("tenant_id = ? AND purpose = ?", tenantID, purpose).
		Update("is_default", false).Error
}

func (r *AIRepo) CreateModelConfig(ctx context.Context, tx *gorm.DB, item *model.AIModelConfigModel) error {
	return tx.WithContext(ctx).Create(item).Error
}

// ModelConfig 返回租户下指定配置（不限制状态），不存在时返回 (nil, nil)。
func (r *AIRepo) ModelConfig(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.AIModelConfigModel, error) {
	var item model.AIModelConfigModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// ActiveModelConfig 返回租户下处于 active 状态的配置，不存在时返回 (nil, nil)。
func (r *AIRepo) ActiveModelConfig(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.AIModelConfigModel, error) {
	var item model.AIModelConfigModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ? AND status = 'active'", tenantID, id).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

// DefaultChatModelConfig 返回租户默认 chat 模型，不存在时返回 (nil, nil)。
func (r *AIRepo) DefaultChatModelConfig(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.AIModelConfigModel, error) {
	var item model.AIModelConfigModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND purpose = 'chat' AND status = 'active' AND is_default = true", tenantID).
		First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *AIRepo) UpdateModelConfig(ctx context.Context, tx *gorm.DB, item *model.AIModelConfigModel, updates map[string]any) error {
	return tx.WithContext(ctx).Model(item).Updates(updates).Error
}

func (r *AIRepo) ListPromptVersions(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, name string) ([]model.PromptVersionModel, error) {
	var items []model.PromptVersionModel
	query := tx.WithContext(ctx).Where("tenant_id = ?", tenantID)
	if name != "" {
		query = query.Where("name = ?", name)
	}
	err := query.Order("name ASC, version DESC").Limit(200).Find(&items).Error
	return items, err
}

// MaxPromptVersion 使用带空格的原始 select 表达式。
func (r *AIRepo) MaxPromptVersion(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, name string) (int32, error) {
	var version int32
	err := tx.WithContext(ctx).Model(&model.PromptVersionModel{}).Where("tenant_id = ? AND name = ?", tenantID, name).
		Select("COALESCE(MAX(version), 0)").Scan(&version).Error
	return version, err
}

// MaxPromptVersionCompact 使用无空格的原始 select 表达式。
func (r *AIRepo) MaxPromptVersionCompact(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, name string) (int32, error) {
	var version int32
	err := tx.WithContext(ctx).Model(&model.PromptVersionModel{}).Where("tenant_id = ? AND name = ?", tenantID, name).
		Select("COALESCE(MAX(version),0)").Scan(&version).Error
	return version, err
}

func (r *AIRepo) CreatePromptVersion(ctx context.Context, tx *gorm.DB, item *model.PromptVersionModel) error {
	return tx.WithContext(ctx).Create(item).Error
}

// PromptVersionForUpdate 在租户事务内对提示词版本加行锁，不存在时返回 (nil, nil)。
func (r *AIRepo) PromptVersionForUpdate(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.PromptVersionModel, error) {
	var item model.PromptVersionModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND id = ?", tenantID, id).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *AIRepo) PromptVersion(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.PromptVersionModel, error) {
	var item model.PromptVersionModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *AIRepo) UpdatePromptVersion(ctx context.Context, tx *gorm.DB, item *model.PromptVersionModel, updates map[string]any) error {
	return tx.WithContext(ctx).Model(item).Updates(updates).Error
}

func (r *AIRepo) CountPromptRuns(ctx context.Context, tx *gorm.DB, tenantID, promptID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.AIRunModel{}).
		Where("tenant_id = ? AND prompt_version_id = ?", tenantID, promptID).Count(&count).Error
	return count, err
}

func (r *AIRepo) DeletePromptVersion(ctx context.Context, tx *gorm.DB, item *model.PromptVersionModel) error {
	return tx.WithContext(ctx).Delete(item).Error
}

func (r *AIRepo) ArchiveActivePromptVersions(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, name string) error {
	return tx.WithContext(ctx).Model(&model.PromptVersionModel{}).
		Where("tenant_id = ? AND name = ? AND status = 'active'", tenantID, name).
		Update("status", "archived").Error
}

func (r *AIRepo) CountConversation(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.ConversationModel{}).
		Where("tenant_id = ? AND id = ?", tenantID, conversationID).Count(&count).Error
	return count, err
}

func (r *AIRepo) ListConversationRuns(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) ([]model.AIRunModel, error) {
	var items []model.AIRunModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND conversation_id = ?", tenantID, conversationID).
		Order("created_at DESC").Limit(100).Find(&items).Error
	return items, err
}

// ConversationForUpdate 在租户事务内对会话加行锁，不存在时返回 (nil, nil)。
func (r *AIRepo) ConversationForUpdate(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.ConversationModel, error) {
	var item model.ConversationModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND id = ?", tenantID, id).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *AIRepo) UpdateConversation(ctx context.Context, tx *gorm.DB, item *model.ConversationModel, updates map[string]any) error {
	return tx.WithContext(ctx).Model(item).Updates(updates).Error
}

func (r *AIRepo) CreateConversationEvent(ctx context.Context, tx *gorm.DB, event *model.ConversationEventModel) error {
	return tx.WithContext(ctx).Create(event).Error
}

func (r *AIRepo) CreateOutboxEvent(ctx context.Context, tx *gorm.DB, event *model.OutboxEventModel) error {
	return tx.WithContext(ctx).Create(event).Error
}

// --- worker 与 agent tools 使用的数据访问 ---

// ChannelActive 返回租户下 active 的渠道，不存在时返回 (nil, nil)。
func (r *AIRepo) ChannelActive(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID) (*model.ChannelModel, error) {
	var item model.ChannelModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ? AND status = 'active'", tenantID, channelID).
		First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *AIRepo) CustomerMessage(ctx context.Context, tx *gorm.DB, tenantID, messageID, conversationID uuid.UUID) (*model.MessageModel, error) {
	var item model.MessageModel
	err := tx.WithContext(ctx).
		Where("tenant_id = ? AND id = ? AND conversation_id = ? AND sender_type = 'customer'",
			tenantID, messageID, conversationID).First(&item).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *AIRepo) LatestMessageID(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) (string, error) {
	var id string
	err := tx.WithContext(ctx).Model(&model.MessageModel{}).
		Where("tenant_id = ? AND conversation_id = ?", tenantID, conversationID).
		Order("sequence_no DESC").Limit(1).Select("id").Scan(&id).Error
	return id, err
}

// AIRunByInput 返回输入消息对应的 AI 运行记录，不存在时返回 (nil, nil)。
func (r *AIRepo) AIRunByInput(ctx context.Context, tx *gorm.DB, tenantID, inputMessageID uuid.UUID) (*model.AIRunModel, error) {
	var run model.AIRunModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND input_message_id = ?", tenantID, inputMessageID).First(&run).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

func (r *AIRepo) CreateAIRun(ctx context.Context, tx *gorm.DB, run *model.AIRunModel) error {
	return tx.WithContext(ctx).Create(run).Error
}

func (r *AIRepo) UpdateAIRun(ctx context.Context, tx *gorm.DB, run *model.AIRunModel, updates map[string]any) error {
	return tx.WithContext(ctx).Model(run).Updates(updates).Error
}

func (r *AIRepo) UpdateAIRunByID(ctx context.Context, tx *gorm.DB, tenantID, runID uuid.UUID, updates map[string]any) error {
	return tx.WithContext(ctx).Model(&model.AIRunModel{}).
		Where("tenant_id = ? AND id = ?", tenantID, runID).Updates(updates).Error
}

func (r *AIRepo) AIRun(ctx context.Context, tx *gorm.DB, tenantID, runID uuid.UUID) (*model.AIRunModel, error) {
	var run model.AIRunModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, runID).First(&run).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// AIRunForUpdate 在租户事务内对 AI 运行记录加行锁，不存在时返回 (nil, nil)。
func (r *AIRepo) AIRunForUpdate(ctx context.Context, tx *gorm.DB, tenantID, runID uuid.UUID) (*model.AIRunModel, error) {
	var run model.AIRunModel
	err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND id = ?", tenantID, runID).First(&run).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &run, nil
}

// ActivePrompt 返回租户激活的 customer_support 提示词，不存在时返回 (nil, nil)。
func (r *AIRepo) ActivePrompt(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.PromptVersionModel, error) {
	var prompt model.PromptVersionModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND name = 'customer_support' AND status = 'active'", tenantID).
		Order("version DESC").First(&prompt).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &prompt, nil
}

func (r *AIRepo) Customer(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) (*model.CustomerModel, error) {
	var customer model.CustomerModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID).
		First(&customer).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

func (r *AIRepo) CustomerProfile(ctx context.Context, tx *gorm.DB, tenantID, customerID uuid.UUID) (*model.CustomerModel, error) {
	var customer model.CustomerModel
	err := tx.WithContext(ctx).Select("id", "display_name").
		Where("tenant_id = ? AND id = ? AND deleted_at IS NULL", tenantID, customerID).
		First(&customer).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &customer, nil
}

func (r *AIRepo) TenantByID(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (*model.TenantModel, error) {
	var tenant model.TenantModel
	err := tx.WithContext(ctx).Where("id = ?", tenantID).First(&tenant).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &tenant, nil
}

func (r *AIRepo) HistoryMessages(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID, limit int) ([]model.MessageModel, error) {
	var rows []model.MessageModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND conversation_id = ?", tenantID, conversationID).
		Order("sequence_no DESC").Limit(limit).Find(&rows).Error
	return rows, err
}

func (r *AIRepo) MessageAttachments(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, messageIDs []uuid.UUID) ([]model.MessageAttachmentModel, error) {
	var rows []model.MessageAttachmentModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND message_id IN ?", tenantID, messageIDs).
		Order("created_at ASC").Find(&rows).Error
	return rows, err
}

func (r *AIRepo) CountActiveChannel(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.ChannelModel{}).
		Where("tenant_id = ? AND id = ? AND status = 'active'", tenantID, channelID).Count(&count).Error
	return count, err
}

func (r *AIRepo) CountActiveTenant(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.TenantModel{}).
		Where("id = ? AND status = 'active'", tenantID).Count(&count).Error
	return count, err
}

func (r *AIRepo) CountHandoffToolCalls(ctx context.Context, tx *gorm.DB, tenantID, runID uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.AIToolCallModel{}).
		Where("tenant_id = ? AND ai_run_id = ? AND tool_name = 'handoff_to_human' AND status = 'success'",
			tenantID, runID).Count(&count).Error
	return count, err
}

func (r *AIRepo) NextMessageSequence(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) (int64, error) {
	var next int64
	err := tx.WithContext(ctx).Model(&model.MessageModel{}).
		Where("tenant_id = ? AND conversation_id = ?", tenantID, conversationID).
		Select("COALESCE(MAX(sequence_no), 0) + 1").Scan(&next).Error
	return next, err
}

func (r *AIRepo) CreateMessage(ctx context.Context, tx *gorm.DB, message *model.MessageModel) error {
	return tx.WithContext(ctx).Create(message).Error
}

func (r *AIRepo) CreateUsageRecord(ctx context.Context, tx *gorm.DB, record *model.UsageRecordModel) error {
	return tx.WithContext(ctx).Create(record).Error
}

func (r *AIRepo) CreateAIToolCall(ctx context.Context, tx *gorm.DB, call *model.AIToolCallModel) error {
	return tx.WithContext(ctx).Create(call).Error
}

func (r *AIRepo) UpdateAIToolCall(ctx context.Context, tx *gorm.DB, tenantID, callID uuid.UUID, updates map[string]any) error {
	return tx.WithContext(ctx).Model(&model.AIToolCallModel{}).
		Where("tenant_id = ? AND id = ?", tenantID, callID).Updates(updates).Error
}
