// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/attachment 定义的 AttachmentRepo 接口。
package repo

import (
	"context"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// AttachmentRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type AttachmentRepo struct{}

// NewAttachmentRepo 构造 attachment 模块的 AttachmentRepo。
func NewAttachmentRepo() *AttachmentRepo { return &AttachmentRepo{} }

func (r *AttachmentRepo) ListConversation(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID) ([]contract.AttachmentAttachmentItem, error) {
	items := make([]contract.AttachmentAttachmentItem, 0)
	err := tx.WithContext(ctx).Table("message_attachments AS attachment_record").
		Select(`attachment_record.id AS id,
			attachment_record.message_id AS message_id,
			attachment_record.filename AS filename,
			attachment_record.mime_type AS mime_type,
			attachment_record.file_size AS file_size,
			attachment_record.created_at AS created_at`).
		Joins(`JOIN messages AS message_record
			ON message_record.tenant_id = attachment_record.tenant_id
			AND message_record.id = attachment_record.message_id`).
		Where("attachment_record.tenant_id = ? AND message_record.conversation_id = ?", tenantID, conversationID).
		Order("attachment_record.created_at ASC, attachment_record.id ASC").
		Scan(&items).Error
	return items, err
}

func (r *AttachmentRepo) FindMessage(ctx context.Context, tx *gorm.DB, tenantID, conversationID, messageID uuid.UUID) (*model.MessageModel, error) {
	var row model.MessageModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND conversation_id = ? AND id = ?", tenantID, conversationID, messageID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *AttachmentRepo) FindVisitorConversation(ctx context.Context, tx *gorm.DB, tenantID, conversationID, channelID, customerID uuid.UUID) (*model.ConversationModel, error) {
	var row model.ConversationModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ? AND channel_id = ? AND customer_id = ?", tenantID, conversationID, channelID, customerID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *AttachmentRepo) FindVisitorMessage(ctx context.Context, tx *gorm.DB, tenantID, conversationID, messageID uuid.UUID) (*model.MessageModel, error) {
	var row model.MessageModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND conversation_id = ? AND id = ? AND sender_type = 'customer'", tenantID, conversationID, messageID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *AttachmentRepo) FindAttachment(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.MessageAttachmentModel, error) {
	var row model.MessageAttachmentModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *AttachmentRepo) FindVisitorAttachment(ctx context.Context, tx *gorm.DB, tenantID, conversationID, id uuid.UUID) (*model.MessageAttachmentModel, error) {
	var row model.MessageAttachmentModel
	err := tx.WithContext(ctx).Table("message_attachments AS ma").Select("ma.*").
		Joins("JOIN messages m ON m.id = ma.message_id AND m.tenant_id = ma.tenant_id").
		Where("ma.tenant_id = ? AND ma.id = ? AND m.conversation_id = ?", tenantID, id, conversationID).First(&row).Error
	if err == gorm.ErrRecordNotFound {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

func (r *AttachmentRepo) CreateAttachment(ctx context.Context, tx *gorm.DB, row model.MessageAttachmentModel) error {
	return tx.WithContext(ctx).Create(&row).Error
}
