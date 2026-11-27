// Package repo contains the repo layer for OmniDesk AI.
// 不包含业务规则。它实现 internal/logic/channel 定义的 ChannelRepo 接口。
package repo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// ChannelRepo 无状态；租户事务由调用方通过 tx 传入，保证 RLS 上下文不被绕过。
type ChannelRepo struct{}

// NewChannelRepo 构造 channel 模块的 ChannelRepo。
func NewChannelRepo() *ChannelRepo { return &ChannelRepo{} }

// ResolvePublicChannel 调用数据库函数解析公共频道。
// 记录不存在时返回 (nil, nil)。
func (r *ChannelRepo) ResolvePublicChannel(ctx context.Context, tx *gorm.DB, publicKey string) (*contract.ChannelResolvedChannel, error) {
	var item contract.ChannelResolvedChannel
	err := tx.WithContext(ctx).Raw(
		"SELECT * FROM resolve_public_channel(?)", publicKey,
	).Scan(&item).Error
	if err != nil {
		return nil, err
	}
	if item.ChannelID == uuid.Nil {
		return nil, nil
	}
	return &item, nil
}

// ResolveAPIKey 调用数据库函数解析 API Key。
// 记录不存在时返回 (nil, nil)。
func (r *ChannelRepo) ResolveAPIKey(ctx context.Context, tx *gorm.DB, hash string) (*contract.ChannelResolvedAPIKey, error) {
	var key contract.ChannelResolvedAPIKey
	if err := tx.WithContext(ctx).Raw(
		"SELECT * FROM resolve_api_key(?)", hash,
	).Scan(&key).Error; err != nil {
		return nil, err
	}
	if key.APIKeyID == uuid.Nil {
		return nil, nil
	}
	return &key, nil
}

func (r *ChannelRepo) TenantStatus(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) (string, error) {
	var status string
	err := tx.WithContext(ctx).Raw("SELECT status FROM tenants WHERE id = ?", tenantID).Scan(&status).Error
	return status, err
}

func (r *ChannelRepo) TouchAPIKey(ctx context.Context, tx *gorm.DB, keyID uuid.UUID) error {
	return tx.WithContext(ctx).Exec("SELECT touch_api_key(?)", keyID).Error
}

func (r *ChannelRepo) ListChannels(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) ([]model.ChannelModel, error) {
	var items []model.ChannelModel
	err := tx.WithContext(ctx).Where("tenant_id = ?", tenantID).Order("created_at DESC").Find(&items).Error
	return items, err
}

// GetChannel 返回指定频道；记录不存在时返回 (nil, nil)。
func (r *ChannelRepo) GetChannel(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (*model.ChannelModel, error) {
	var item model.ChannelModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).First(&item).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *ChannelRepo) CreateChannel(ctx context.Context, tx *gorm.DB, item model.ChannelModel) error {
	return tx.WithContext(ctx).Create(&item).Error
}

func (r *ChannelRepo) UpdateChannel(ctx context.Context, tx *gorm.DB, item *model.ChannelModel, updates map[string]any) error {
	return tx.WithContext(ctx).Model(item).Updates(updates).Error
}

func (r *ChannelRepo) WriteAuditLog(ctx context.Context, tx *gorm.DB, tenantID, actorID uuid.UUID, action, resourceType string, resourceID any, ip, userAgent, requestID, details string) error {
	return tx.WithContext(ctx).Exec(`
		INSERT INTO audit_logs
		(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id,
		 ip_address, user_agent, request_id, details)
		VALUES (?, ?, 'user', ?, 'channel.created', 'channel', ?, NULLIF(?, '')::inet,
		        NULLIF(?, ''), NULLIF(?, ''), ?::jsonb)
	`, uuid.New(), tenantID, actorID, resourceID, ip, userAgent, requestID, details).Error
}

// WriteAuditLogWithAction 使用传入的 action/resource_type 写审计日志。
func (r *ChannelRepo) WriteAuditLogWithAction(ctx context.Context, tx *gorm.DB, tenantID, actorID uuid.UUID, action, resourceType string, resourceID any, ip, userAgent, requestID, details string) error {
	return tx.WithContext(ctx).Exec(`
		INSERT INTO audit_logs
		(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id,
		 ip_address, user_agent, request_id, details)
		VALUES (?, ?, 'user', ?, ?, ?, ?, NULLIF(?, '')::inet,
		        NULLIF(?, ''), NULLIF(?, ''), ?::jsonb)
	`, uuid.New(), tenantID, actorID, action, resourceType, resourceID, ip, userAgent, requestID, details).Error
}

// WriteAuditLogEmptyDetails 与历史行为一致，details 直接使用 '{}'::jsonb 字面量。
func (r *ChannelRepo) WriteAuditLogEmptyDetails(ctx context.Context, tx *gorm.DB, tenantID, actorID uuid.UUID, action, resourceType string, resourceID any, ip, userAgent, requestID string) error {
	return tx.WithContext(ctx).Exec(`
		INSERT INTO audit_logs
		(id, tenant_id, actor_type, actor_id, action, resource_type, resource_id,
		 ip_address, user_agent, request_id, details)
		VALUES (?, ?, 'user', ?, 'api_key.revoked', 'api_key', ?, NULLIF(?, '')::inet,
		        NULLIF(?, ''), NULLIF(?, ''), '{}'::jsonb)
	`, uuid.New(), tenantID, actorID, resourceID, ip, userAgent, requestID).Error
}

func (r *ChannelRepo) ListAPIKeys(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID) ([]contract.ChannelAPIKeyListItem, error) {
	var items []contract.ChannelAPIKeyListItem
	err := tx.WithContext(ctx).Model(&model.APIKeyModel{}).
		Select("id, name, key_prefix, scopes, last_used_at, expires_at, revoked_at, created_at").
		Where("tenant_id = ?", tenantID).Order("created_at DESC").Scan(&items).Error
	return items, err
}

func (r *ChannelRepo) CreateAPIKey(ctx context.Context, tx *gorm.DB, key model.APIKeyModel) error {
	return tx.WithContext(ctx).Create(&key).Error
}

func (r *ChannelRepo) RevokeAPIKey(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID, now time.Time) (int64, error) {
	result := tx.WithContext(ctx).Model(&model.APIKeyModel{}).
		Where("tenant_id = ? AND id = ? AND revoked_at IS NULL", tenantID, id).
		Update("revoked_at", now)
	return result.RowsAffected, result.Error
}

func (r *ChannelRepo) CountAPIKey(ctx context.Context, tx *gorm.DB, tenantID, id uuid.UUID) (int64, error) {
	var count int64
	err := tx.WithContext(ctx).Model(&model.APIKeyModel{}).Where("tenant_id = ? AND id = ?", tenantID, id).Count(&count).Error
	return count, err
}

// APIChannelByPublicKey 返回有效的 API 频道；记录不存在时返回 (nil, nil)。
func (r *ChannelRepo) APIChannelByPublicKey(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, publicKey string) (*model.ChannelModel, error) {
	var channel model.ChannelModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND public_key = ? AND type = 'api' AND status = 'active'",
		tenantID, publicKey).First(&channel).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &channel, nil
}

// ConversationByIDForChannel 返回频道下的会话；记录不存在时返回 (nil, nil)。
func (r *ChannelRepo) ConversationByIDForChannel(ctx context.Context, tx *gorm.DB, tenantID, conversationID, channelID uuid.UUID) (*model.ConversationModel, error) {
	var conv model.ConversationModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ? AND channel_id = ?", tenantID, conversationID, channelID).First(&conv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conv, nil
}

// ConversationForVisitor 返回访客令牌对应的会话；记录不存在时返回 (nil, nil)。
func (r *ChannelRepo) ConversationForVisitor(ctx context.Context, tx *gorm.DB, tenantID, conversationID, channelID, customerID uuid.UUID) (*model.ConversationModel, error) {
	var conversation model.ConversationModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND id = ? AND channel_id = ? AND customer_id = ?",
		tenantID, conversationID, channelID, customerID).First(&conversation).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &conversation, nil
}

// ChannelByIDForVisitor 返回可用的 web 频道；记录不存在时返回 (nil, nil)。
func (r *ChannelRepo) ChannelByIDForVisitor(ctx context.Context, tx *gorm.DB, channelID uuid.UUID) (*model.ChannelModel, error) {
	var channel model.ChannelModel
	err := tx.WithContext(ctx).Where("id = ? AND type = 'web' AND status = 'active'", channelID).First(&channel).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &channel, nil
}

func (r *ChannelRepo) ListMessagesAfter(ctx context.Context, tx *gorm.DB, tenantID, conversationID uuid.UUID, after int64, limit int) ([]model.MessageModel, error) {
	var items []model.MessageModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND conversation_id = ? AND sequence_no > ?", tenantID, conversationID, after).
		Order("sequence_no ASC").Limit(limit).Find(&items).Error
	return items, err
}

func writeConversationEvent(tx *gorm.DB, tenantID, conversationID uuid.UUID, actorType, eventType string, actorID *uuid.UUID, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return tx.Create(&model.ConversationEventModel{
		ID: uuid.New(), TenantID: tenantID, ConversationID: conversationID,
		ActorType: actorType, ActorID: actorID, EventType: eventType, Payload: raw,
	}).Error
}

func writeOutbox(tx *gorm.DB, tenantID uuid.UUID, aggregateType string, aggregateID uuid.UUID, eventType string, payload any) error {
	raw, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return tx.Create(&model.OutboxEventModel{
		ID: uuid.New(), TenantID: tenantID, AggregateType: aggregateType,
		AggregateID: aggregateID, EventType: eventType, Payload: raw,
		Status: "pending", Attempts: 0, AvailableAt: time.Now().UTC(), CreatedAt: time.Now().UTC(),
	}).Error
}

// EnsureCustomerConversation 以事务锁串行化客户身份与会话的创建。
func (r *ChannelRepo) EnsureCustomerConversation(ctx context.Context, tx *gorm.DB, tenantID, channelID uuid.UUID, externalID string, displayName, email, subject *string) (uuid.UUID, uuid.UUID, error) {
	// Serialize identity creation for this tenant/channel/external identity.
	lockKey := tenantID.String() + ":" + channelID.String() + ":" + externalID
	if err := tx.WithContext(ctx).Exec("SELECT pg_advisory_xact_lock(hashtextextended(?, 0))", lockKey).Error; err != nil {
		return uuid.Nil, uuid.Nil, err
	}

	var identity model.CustomerIdentityModel
	err := tx.WithContext(ctx).Where("tenant_id = ? AND channel_id = ? AND external_id = ?", tenantID, channelID, externalID).
		First(&identity).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		customer := model.CustomerModel{
			ID: uuid.New(), TenantID: tenantID, DisplayName: displayName, Email: email,
			Metadata: json.RawMessage(`{}`), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
		}
		if err := tx.WithContext(ctx).Create(&customer).Error; err != nil {
			return uuid.Nil, uuid.Nil, err
		}
		identity = model.CustomerIdentityModel{
			ID: uuid.New(), TenantID: tenantID, CustomerID: customer.ID,
			ChannelID: channelID, ExternalID: externalID, CreatedAt: time.Now().UTC(),
		}
		if err := tx.WithContext(ctx).Create(&identity).Error; err != nil {
			return uuid.Nil, uuid.Nil, err
		}
	} else if err != nil {
		return uuid.Nil, uuid.Nil, err
	}

	var conv model.ConversationModel
	err = tx.WithContext(ctx).Where("tenant_id = ? AND channel_id = ? AND customer_id = ? AND status IN ('open','pending')",
		tenantID, channelID, identity.CustomerID).
		Order("last_message_at DESC NULLS LAST").Order("created_at DESC").First(&conv).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		now := time.Now().UTC()
		conv = model.ConversationModel{
			ID: uuid.New(), TenantID: tenantID, CustomerID: identity.CustomerID,
			ChannelID: channelID, Subject: subject, Status: "open",
			HandlingMode: "ai", Priority: 0, Version: 1, CreatedAt: now, UpdatedAt: now,
		}
		if err := tx.WithContext(ctx).Create(&conv).Error; err != nil {
			return uuid.Nil, uuid.Nil, err
		}
		if err := writeConversationEvent(tx, tenantID, conv.ID, "customer", "conversation.created", nil,
			map[string]any{"channel_id": channelID, "customer_id": identity.CustomerID}); err != nil {
			return uuid.Nil, uuid.Nil, err
		}
		if err := writeOutbox(tx, tenantID, "conversation", conv.ID, "conversation.created",
			map[string]any{"conversation_id": conv.ID, "customer_id": identity.CustomerID, "channel_id": channelID}); err != nil {
			return uuid.Nil, uuid.Nil, err
		}
	} else if err != nil {
		return uuid.Nil, uuid.Nil, err
	}
	return identity.CustomerID, conv.ID, nil
}

// SelectReopenAgent 选择会话重新激活后的坐席：优先沿用仍有容量的原负责人，
// 没有席位时退回负载最低的在线坐席；都没有可用坐席时返回 uuid.Nil。
func (r *ChannelRepo) SelectReopenAgent(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, preferred *uuid.UUID, teamID *uuid.UUID) (uuid.UUID, error) {
	if preferred != nil && *preferred != uuid.Nil {
		var raw string
		err := tx.WithContext(ctx).Raw(`SELECT u.id::text FROM users u JOIN agent_presence p ON p.tenant_id=u.tenant_id AND p.user_id=u.id
			WHERE u.tenant_id=? AND u.id=? AND u.status='active' AND p.status='available'
			AND (SELECT COUNT(*) FROM conversations x WHERE x.tenant_id=u.tenant_id AND x.assigned_user_id=u.id AND x.status IN ('open','pending')) < p.max_concurrent
			LIMIT 1 FOR UPDATE OF u SKIP LOCKED`, tenantID, *preferred).Scan(&raw).Error
		if err != nil {
			return uuid.Nil, err
		}
		if raw != "" {
			return uuid.Parse(raw)
		}
	}
	var raw string
	err := tx.WithContext(ctx).Raw(`SELECT u.id::text FROM users u JOIN agent_presence p ON p.tenant_id=u.tenant_id AND p.user_id=u.id
		WHERE u.tenant_id=? AND u.status='active' AND p.status='available'
		AND (SELECT COUNT(*) FROM conversations x WHERE x.tenant_id=u.tenant_id AND x.assigned_user_id=u.id AND x.status IN ('open','pending')) < p.max_concurrent
		AND (?::uuid IS NULL OR EXISTS(SELECT 1 FROM support_team_members tm WHERE tm.tenant_id=u.tenant_id AND tm.user_id=u.id AND tm.team_id=?))
		ORDER BY (SELECT COUNT(*) FROM conversations x WHERE x.tenant_id=u.tenant_id AND x.assigned_user_id=u.id AND x.status IN ('open','pending')),p.updated_at,u.id
		LIMIT 1 FOR UPDATE OF u SKIP LOCKED`, tenantID, teamID, teamID).Scan(&raw).Error
	if err != nil || raw == "" {
		return uuid.Nil, err
	}
	return uuid.Parse(raw)
}

// PersistInboundMessage 在会话行锁下写入入站消息并派发事件。
// 已关闭会话收到客户新消息时会被重新激活，并优先回到原坐席。
func (r *ChannelRepo) PersistInboundMessage(ctx context.Context, tx *gorm.DB, in contract.ChannelInboundMessageInput) (contract.ChannelMessageResult, error) {
	var conv model.ConversationModel
	if err := tx.WithContext(ctx).Clauses(clause.Locking{Strength: "UPDATE"}).
		Where("tenant_id = ? AND id = ? AND channel_id = ? AND customer_id = ?",
			in.TenantID, in.ConversationID, in.ChannelID, in.CustomerID).First(&conv).Error; err != nil {
		return contract.ChannelMessageResult{}, err
	}
	// The conversation row lock serializes retries and sequence allocation.
	if in.ClientMessageID != nil {
		var existing model.MessageModel
		err := tx.WithContext(ctx).Where("tenant_id = ? AND conversation_id = ? AND client_message_id = ?",
			in.TenantID, in.ConversationID, *in.ClientMessageID).First(&existing).Error
		if err == nil {
			return contract.ChannelMessageResult{Message: model.ToAPIMessage(existing), Duplicate: true}, nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return contract.ChannelMessageResult{}, err
		}
	}
	now := time.Now().UTC()
	updates := map[string]any{
		"last_message_at": now, "updated_at": now, "version": gorm.Expr("version + 1"),
	}
	if conv.Status == "closed" {
		// 客户继续咨询时重新激活会话；优先原坐席，满席则另选有容量的坐席。
		chosen, err := r.SelectReopenAgent(ctx, tx, in.TenantID, conv.AssignedUserID, conv.TeamID)
		if err != nil {
			return contract.ChannelMessageResult{}, err
		}
		if err := tx.WithContext(ctx).Exec("UPDATE conversation_assignments SET unassigned_at=? WHERE tenant_id=? AND conversation_id=? AND unassigned_at IS NULL",
			now, in.TenantID, in.ConversationID).Error; err != nil {
			return contract.ChannelMessageResult{}, err
		}
		reopenPayload := map[string]any{"from": "closed", "to": "open", "reason": "customer_message"}
		updates["status"] = "open"
		updates["closed_at"] = nil
		if chosen != uuid.Nil {
			updates["assigned_user_id"] = chosen
			updates["handling_mode"] = "human"
			if err := tx.WithContext(ctx).Exec("INSERT INTO conversation_assignments(id,tenant_id,conversation_id,agent_id,assigned_by,assigned_at) VALUES(?,?,?,?,?,?)",
				uuid.New(), in.TenantID, in.ConversationID, chosen, chosen, now).Error; err != nil {
				return contract.ChannelMessageResult{}, err
			}
			reopenPayload["assigned_user_id"] = chosen
		} else {
			// 所有坐席均无席位时先回到 AI 接待，等待后续自动分配。
			updates["assigned_user_id"] = nil
			updates["handling_mode"] = "ai"
		}
		if err := writeConversationEvent(tx, in.TenantID, in.ConversationID, "system", "conversation.reopened", nil, reopenPayload); err != nil {
			return contract.ChannelMessageResult{}, err
		}
	} else if conv.Status == "pending" {
		updates["status"] = "open"
	}
	var next int64
	if err := tx.WithContext(ctx).Model(&model.MessageModel{}).Where("tenant_id = ? AND conversation_id = ?", in.TenantID, in.ConversationID).
		Select("COALESCE(MAX(sequence_no), 0) + 1").Scan(&next).Error; err != nil {
		return contract.ChannelMessageResult{}, err
	}
	content := in.Content
	metadata, _ := json.Marshal(map[string]any{"channel_type": in.ChannelType})
	message := model.MessageModel{
		ID: uuid.New(), TenantID: in.TenantID, ConversationID: in.ConversationID,
		SenderType: "customer", MessageType: "text", Content: &content,
		Metadata: metadata, ClientMessageID: in.ClientMessageID,
		SequenceNo: next, Status: "sent", CreatedAt: now,
	}
	if err := tx.WithContext(ctx).Create(&message).Error; err != nil {
		return contract.ChannelMessageResult{}, err
	}
	if err := tx.WithContext(ctx).Model(&conv).Updates(updates).Error; err != nil {
		return contract.ChannelMessageResult{}, err
	}
	if err := writeConversationEvent(tx, in.TenantID, in.ConversationID, "customer", "message.received", nil,
		map[string]any{"message_id": message.ID, "sequence_no": message.SequenceNo, "channel_type": in.ChannelType}); err != nil {
		return contract.ChannelMessageResult{}, err
	}
	if err := writeOutbox(tx, in.TenantID, "message", message.ID, "message.received",
		map[string]any{"message_id": message.ID, "conversation_id": in.ConversationID,
			"customer_id": in.CustomerID, "channel_id": in.ChannelID, "sequence_no": message.SequenceNo,
			"channel_type": in.ChannelType}); err != nil {
		return contract.ChannelMessageResult{}, err
	}
	return contract.ChannelMessageResult{Message: model.ToAPIMessage(message)}, nil
}
