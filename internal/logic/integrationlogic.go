// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

// IntegrationLogic 持有 webhook 入口所需的根库句柄（原 handler.db 的行为）与凭据密钥。
type IntegrationLogic struct {
	ctx  context.Context
	repo *repo.IntegrationRepo
	db   *gorm.DB
	key  []byte
}

// NewIntegrationLogic 构造每请求一份的 IntegrationLogic；repo 在内部创建，infra/租户上下文从请求 context 读取。
func NewIntegrationLogic(ctx context.Context) *IntegrationLogic {
	in := infra.From(ctx)
	key, _ := parseKey(in.Config.AIEncryptionKey)
	return &IntegrationLogic{ctx: ctx, repo: repo.NewIntegrationRepo(), db: in.DB, key: key}
}

// Configured 报告凭据加密密钥是否可用，供 handler 保持原有校验顺序。
func (l *IntegrationLogic) Configured() bool { return len(l.key) == 32 }

func (l *IntegrationLogic) List(channelID uuid.UUID) ([]model.ChannelIntegrationModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	rows, err := l.repo.ListIntegrations(l.ctx, tx, tenantID, channelID)
	if err != nil {
		return nil, apperrors.Wrap(apperrors.CodeDatabase, "could not list channel integrations", http.StatusInternalServerError, err)
	}
	return rows, nil
}

func (l *IntegrationLogic) Create(in contract.IntegrationCreateInput) (model.ChannelIntegrationModel, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	if len(l.key) != 32 {
		return model.ChannelIntegrationModel{}, apperrors.New(apperrors.CodeCredentialEncryptionNotConfigured, "configure AI_CREDENTIALS_ENCRYPTION_KEY before adding channel integrations", http.StatusServiceUnavailable)
	}
	in.Provider = strings.ToLower(strings.TrimSpace(in.Provider))
	if len(in.ExternalAccountID) > 255 || len(in.WebhookSecret) > 256 {
		return model.ChannelIntegrationModel{}, apperrors.New(apperrors.CodeInvalidCredentials, "external_account_id or webhook_secret is too long", http.StatusBadRequest)
	}
	for key, value := range in.Credentials {
		if len(key) > 64 || len(value) > 4096 {
			return model.ChannelIntegrationModel{}, apperrors.New(apperrors.CodeInvalidCredentials, "credential field exceeds the supported length", http.StatusBadRequest)
		}
	}
	if in.Provider != "whatsapp" && in.Provider != "telegram" {
		return model.ChannelIntegrationModel{}, apperrors.New(apperrors.CodeInvalidProvider, "provider must be whatsapp or telegram", http.StatusBadRequest)
	}
	channel, err := l.repo.FindChannel(l.ctx, tx, in.TenantID, in.ChannelID)
	if err != nil || channel == nil {
		return model.ChannelIntegrationModel{}, apperrors.Wrap(apperrors.CodeChannelNotFound, "channel not found", http.StatusNotFound, err)
	}
	if channel.Type != in.Provider {
		return model.ChannelIntegrationModel{}, apperrors.New(apperrors.CodeChannelProviderMismatch, "channel type must match integration provider", http.StatusConflict)
	}
	if in.Provider == "whatsapp" {
		if in.Credentials["access_token"] == "" || in.Credentials["phone_number_id"] == "" || in.Credentials["app_secret"] == "" || in.Credentials["verify_token"] == "" {
			return model.ChannelIntegrationModel{}, apperrors.New(apperrors.CodeInvalidCredentials, "WhatsApp requires access_token, phone_number_id, app_secret and verify_token", http.StatusBadRequest)
		}
	} else {
		if in.Credentials["bot_token"] == "" || in.WebhookSecret == "" {
			return model.ChannelIntegrationModel{}, apperrors.New(apperrors.CodeInvalidCredentials, "Telegram requires bot_token and webhook_secret", http.StatusBadRequest)
		}
	}
	raw, _ := json.Marshal(in.Credentials)
	encrypted, err := encrypt(l.key, raw)
	if err != nil {
		return model.ChannelIntegrationModel{}, apperrors.Wrap(apperrors.CodeCredentialEncryptionFailed, "could not encrypt integration credentials", http.StatusInternalServerError, err)
	}
	now := time.Now().UTC()
	var external *string
	externalValue := strings.TrimSpace(in.ExternalAccountID)
	if externalValue == "" && in.Provider == "whatsapp" {
		externalValue = strings.TrimSpace(in.Credentials["phone_number_id"])
	}
	if externalValue != "" {
		external = &externalValue
	}
	secret := in.WebhookSecret
	if in.Provider == "whatsapp" {
		secret = in.Credentials["verify_token"]
	}
	var secretHash *string
	if secret != "" {
		v := integrationHashSecret(secret)
		secretHash = &v
	}
	item := model.ChannelIntegrationModel{
		ID: uuid.New(), TenantID: in.TenantID, ChannelID: in.ChannelID, Provider: in.Provider,
		ExternalAccountID: external, EncryptedCredentials: encrypted, WebhookSecretHash: secretHash,
		Config: json.RawMessage(`{}`), Status: "active", CreatedAt: now, UpdatedAt: now,
	}
	if err := l.repo.UpsertIntegration(l.ctx, tx, item); err != nil {
		return model.ChannelIntegrationModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not save channel integration", http.StatusInternalServerError, err)
	}
	reloaded, err := l.repo.ReloadIntegration(l.ctx, tx, in.TenantID, in.ChannelID)
	if err != nil || reloaded == nil {
		return model.ChannelIntegrationModel{}, apperrors.Wrap(apperrors.CodeDatabase, "could not reload channel integration", http.StatusInternalServerError, err)
	}
	return *reloaded, nil
}

// resolve 使用根库查询公开频道；无有效频道时返回 gorm.ErrRecordNotFound。
func (l *IntegrationLogic) resolve(ctx context.Context, publicKey string) (contract.IntegrationResolvedChannel, error) {
	out, err := l.repo.ResolvePublicChannel(ctx, l.db, publicKey)
	if err != nil {
		return out, err
	}
	if out.ChannelID == uuid.Nil || out.ChannelStatus != "active" || out.TenantStatus != "active" {
		return out, gorm.ErrRecordNotFound
	}
	return out, nil
}

func (l *IntegrationLogic) loadIntegration(ctx context.Context, resolved contract.IntegrationResolvedChannel) (model.ChannelIntegrationModel, map[string]string, error) {
	var item model.ChannelIntegrationModel
	err := l.repo.WithTenant(ctx, l.db, resolved.TenantID, func(tx *gorm.DB) error {
		var e error
		item, e = l.repo.LoadActiveIntegration(ctx, tx, resolved.TenantID, resolved.ChannelID)
		return e
	})
	if err != nil {
		return item, nil, err
	}
	raw, err := decrypt(l.key, item.EncryptedCredentials)
	if err != nil {
		return item, nil, err
	}
	var creds map[string]string
	if err := json.Unmarshal(raw, &creds); err != nil {
		return item, nil, err
	}
	return item, creds, nil
}

func (l *IntegrationLogic) VerifyWhatsApp(publicKey, mode, token, challenge string) (string, error) {
	resolved, err := l.resolve(l.ctx, publicKey)
	if err != nil || resolved.ChannelType != "whatsapp" {
		return "", apperrors.New(apperrors.CodeChannelNotFound, "channel not found", http.StatusNotFound)
	}
	_, creds, err := l.loadIntegration(l.ctx, resolved)
	if err != nil {
		return "", apperrors.New(apperrors.CodeIntegrationUnavailable, "channel integration is unavailable", http.StatusForbidden)
	}
	if mode != "subscribe" || token == "" || challenge == "" || !hmac.Equal([]byte(integrationHashSecret(token)), []byte(integrationHashSecret(creds["verify_token"]))) {
		return "", apperrors.New(apperrors.CodeForbidden, "", http.StatusForbidden)
	}
	return challenge, nil
}

// PrepareWhatsAppWebhook 保持历史调用顺序：先解析公开渠道并加载集成，再交给 handler 读取请求体。
func (l *IntegrationLogic) PrepareWhatsAppWebhook(publicKey string) (contract.IntegrationResolvedChannel, map[string]string, error) {
	resolved, err := l.resolve(l.ctx, publicKey)
	if err != nil || resolved.ChannelType != "whatsapp" {
		return contract.IntegrationResolvedChannel{}, nil, apperrors.New(apperrors.CodeChannelNotFound, "channel not found", http.StatusNotFound)
	}
	_, creds, err := l.loadIntegration(l.ctx, resolved)
	if err != nil {
		return contract.IntegrationResolvedChannel{}, nil, apperrors.New(apperrors.CodeIntegrationUnavailable, "channel integration is unavailable", http.StatusForbidden)
	}
	return resolved, creds, nil
}

// ProcessWhatsAppWebhook 校验签名并处理已读取的请求体。
func (l *IntegrationLogic) ProcessWhatsAppWebhook(resolved contract.IntegrationResolvedChannel, creds map[string]string, signature string, body []byte) (int, error) {
	mac := hmac.New(sha256.New, []byte(creds["app_secret"]))
	_, _ = mac.Write(body)
	if !hmac.Equal([]byte(signature), []byte(hex.EncodeToString(mac.Sum(nil)))) {
		return 0, apperrors.New(apperrors.CodeInvalidWebhookSignature, "webhook signature is invalid", http.StatusUnauthorized)
	}
	var payload contract.IntegrationWhatsAppPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return 0, apperrors.New(apperrors.CodeInvalidWebhook, "invalid WhatsApp webhook payload", http.StatusBadRequest)
	}
	processed := 0
	for _, entry := range payload.Entry {
		for _, change := range entry.Changes {
			for _, message := range change.Value.Messages {
				if message.ID == "" || message.From == "" || message.Type != "text" || strings.TrimSpace(message.Text.Body) == "" {
					continue
				}
				in := contract.IntegrationIngestInput{
					TenantID: resolved.TenantID, ChannelID: resolved.ChannelID, Provider: "whatsapp",
					EventID: message.ID, ExternalID: message.From, ReplyAddress: message.From, Content: message.Text.Body,
				}
				if err := l.Ingest(l.ctx, resolved, in); err != nil {
					return 0, apperrors.New(apperrors.CodeWebhookProcessingFailed, "could not process WhatsApp message", http.StatusInternalServerError)
				}
				processed++
			}
			for _, status := range change.Value.Statuses {
				if status.ID != "" {
					_ = l.UpdateDeliveryStatus(l.ctx, contract.IntegrationDeliveryUpdate{TenantID: resolved.TenantID, ProviderMessageID: status.ID, ProviderStatus: status.Status})
				}
			}
		}
	}
	return processed, nil
}

// WhatsAppWebhook 保留一次性调用入口，内部仍先 prepare 再 process。
func (l *IntegrationLogic) WhatsAppWebhook(ctx context.Context, publicKey, signature string, body []byte) (int, error) {
	resolved, creds, err := l.PrepareWhatsAppWebhook(publicKey)
	if err != nil {
		return 0, err
	}
	return l.ProcessWhatsAppWebhook(resolved, creds, signature, body)
}

// PrepareTelegramWebhook 保持历史调用顺序：先解析渠道、加载集成并校验 header，再交给 handler 绑定请求体。
func (l *IntegrationLogic) PrepareTelegramWebhook(publicKey, providedSecret string) (contract.IntegrationResolvedChannel, error) {
	resolved, err := l.resolve(l.ctx, publicKey)
	if err != nil || resolved.ChannelType != "telegram" {
		return contract.IntegrationResolvedChannel{}, apperrors.New(apperrors.CodeChannelNotFound, "channel not found", http.StatusNotFound)
	}
	integration, _, err := l.loadIntegration(l.ctx, resolved)
	if err != nil {
		return contract.IntegrationResolvedChannel{}, apperrors.New(apperrors.CodeIntegrationUnavailable, "channel integration is unavailable", http.StatusForbidden)
	}
	if providedSecret == "" || integration.WebhookSecretHash == nil || !hmac.Equal([]byte(integrationHashSecret(providedSecret)), []byte(*integration.WebhookSecretHash)) {
		return contract.IntegrationResolvedChannel{}, apperrors.New(apperrors.CodeInvalidWebhookSecret, "Telegram webhook secret is invalid", http.StatusUnauthorized)
	}
	return resolved, nil
}

// ProcessTelegramWebhook 处理已经通过 secret 校验并绑定的 Telegram 更新。
func (l *IntegrationLogic) ProcessTelegramWebhook(resolved contract.IntegrationResolvedChannel, update contract.IntegrationTelegramUpdate) error {
	if update.Message.Text != "" && update.Message.From.ID != 0 {
		external := strconv.FormatInt(update.Message.Chat.ID, 10)
		eventID := strconv.FormatInt(update.UpdateID, 10)
		in := contract.IntegrationIngestInput{
			TenantID: resolved.TenantID, ChannelID: resolved.ChannelID, Provider: "telegram",
			EventID: eventID, ExternalID: external, ReplyAddress: external, Content: update.Message.Text,
		}
		if err := l.Ingest(l.ctx, resolved, in); err != nil {
			return apperrors.New(apperrors.CodeWebhookProcessingFailed, "could not process Telegram message", http.StatusInternalServerError)
		}
	}
	return nil
}

// TelegramWebhook 保留一次性调用入口，内部仍先 prepare 再 process。
func (l *IntegrationLogic) TelegramWebhook(ctx context.Context, publicKey, providedSecret string, update contract.IntegrationTelegramUpdate) error {
	resolved, err := l.PrepareTelegramWebhook(publicKey, providedSecret)
	if err != nil {
		return err
	}
	return l.ProcessTelegramWebhook(resolved, update)
}

func (l *IntegrationLogic) UpdateDeliveryStatus(ctx context.Context, in contract.IntegrationDeliveryUpdate) error {
	mapped := ""
	switch in.ProviderStatus {
	case "sent":
		mapped = "sent"
	case "delivered":
		mapped = "delivered"
	case "read":
		mapped = "read"
	case "failed":
		mapped = "failed"
	default:
		return nil
	}
	return l.repo.WithTenant(ctx, l.db, in.TenantID, func(tx *gorm.DB) error {
		delivery, err := l.repo.FindDeliveryByProviderMessageID(ctx, tx, in.TenantID, in.ProviderMessageID)
		if err != nil {
			return err
		}
		if delivery == nil {
			return gorm.ErrRecordNotFound
		}
		updates := map[string]any{"status": mapped, "updated_at": time.Now().UTC()}
		now := time.Now().UTC()
		if mapped == "delivered" {
			updates["delivered_at"] = now
		}
		if mapped == "read" {
			updates["read_at"] = now
		}
		if err := l.repo.UpdateDelivery(ctx, tx, in.TenantID, delivery.ID, updates); err != nil {
			return err
		}
		message, err := l.repo.FindMessage(ctx, tx, in.TenantID, delivery.MessageID)
		if err != nil {
			return err
		}
		if message == nil {
			return gorm.ErrRecordNotFound
		}
		conv, err := l.repo.FindConversation(ctx, tx, in.TenantID, delivery.ConversationID)
		if err != nil {
			return err
		}
		if conv == nil {
			return gorm.ErrRecordNotFound
		}
		payload, _ := json.Marshal(map[string]any{"message_id": message.ID, "delivery_id": delivery.ID, "provider_message_id": in.ProviderMessageID, "status": mapped})
		return l.repo.CreateConversationEvent(ctx, tx, model.ConversationEventModel{
			ID: uuid.New(), TenantID: in.TenantID, ConversationID: conv.ID, ActorType: "system",
			EventType: "delivery.updated", Payload: payload, CreatedAt: now,
		})
	})
}

// Ingest 在根库上开启租户事务，完整保留旧 webhook 入站消息的写入顺序与幂等逻辑。
func (l *IntegrationLogic) Ingest(ctx context.Context, resolved contract.IntegrationResolvedChannel, in contract.IntegrationIngestInput) error {
	return l.repo.WithTenant(ctx, l.db, resolved.TenantID, func(tx *gorm.DB) error {
		hookPayload, _ := json.Marshal(map[string]any{"external_id": in.ExternalID, "content": in.Content})
		hook := model.ChannelWebhookEventModel{
			ID: uuid.New(), TenantID: resolved.TenantID, ChannelID: resolved.ChannelID, Provider: in.Provider,
			ProviderEventID: in.EventID, EventType: "message.inbound", Payload: hookPayload, CreatedAt: time.Now().UTC(),
		}
		res, err := l.repo.CreateWebhookEvent(ctx, tx, hook)
		if err != nil {
			return err
		}
		if res == 0 {
			return nil
		}
		identity, err := l.repo.FindCustomerIdentity(ctx, tx, resolved.TenantID, resolved.ChannelID, in.ExternalID)
		var customerID uuid.UUID
		if identity == nil {
			if err != nil {
				return err
			}
			now := time.Now().UTC()
			customer := model.CustomerModel{ID: uuid.New(), TenantID: resolved.TenantID, Metadata: json.RawMessage(`{}`), CreatedAt: now, UpdatedAt: now}
			if in.Provider == "whatsapp" {
				customer.Phone = &in.ExternalID
			}
			if e := l.repo.CreateCustomer(ctx, tx, customer); e != nil {
				return e
			}
			customerID = customer.ID
			identity = &model.CustomerIdentityModel{
				ID: uuid.New(), TenantID: resolved.TenantID, CustomerID: customerID,
				ChannelID: resolved.ChannelID, ExternalID: in.ExternalID, CreatedAt: now,
			}
			if e := l.repo.CreateCustomerIdentity(ctx, tx, *identity); e != nil {
				return e
			}
		} else if err != nil {
			return err
		} else {
			customerID = identity.CustomerID
		}
		lockKey := resolved.TenantID.String() + ":" + customerID.String() + ":" + resolved.ChannelID.String()
		if err := l.repo.AdvisoryLock(ctx, tx, lockKey); err != nil {
			return err
		}
		conv, err := l.repo.LockOpenConversation(ctx, tx, resolved.TenantID, customerID, resolved.ChannelID)
		if err != nil {
			return err
		}
		if conv == nil {
			now := time.Now().UTC()
			candidate := model.ConversationModel{
				ID: uuid.New(), TenantID: resolved.TenantID, CustomerID: customerID, ChannelID: resolved.ChannelID,
				Status: "open", HandlingMode: "ai", Priority: 0, Version: 1, CreatedAt: now, UpdatedAt: now,
			}
			if e := l.repo.CreateConversation(ctx, tx, candidate); e != nil {
				return e
			}
			conv = &candidate
		}
		next, err := l.repo.NextMessageSequence(ctx, tx, resolved.TenantID, conv.ID)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		metadata, _ := json.Marshal(map[string]any{"provider": in.Provider, "provider_event_id": in.EventID, "external_reply_address": in.ReplyAddress})
		contentCopy := in.Content
		msg := model.MessageModel{
			ID: uuid.New(), TenantID: resolved.TenantID, ConversationID: conv.ID, SenderType: "customer",
			MessageType: "text", Content: &contentCopy, Metadata: metadata, SequenceNo: next, Status: "sent", CreatedAt: now,
		}
		if err := l.repo.CreateMessage(ctx, tx, msg); err != nil {
			return err
		}
		if err := l.repo.TouchConversation(ctx, tx, resolved.TenantID, conv.ID, map[string]any{
			"last_message_at": now, "updated_at": now, "version": gorm.Expr("version + 1"),
		}); err != nil {
			return err
		}
		eventPayload, _ := json.Marshal(map[string]any{"message_id": msg.ID, "sequence_no": next, "channel_id": resolved.ChannelID})
		if err := l.repo.CreateConversationEvent(ctx, tx, model.ConversationEventModel{
			ID: uuid.New(), TenantID: resolved.TenantID, ConversationID: conv.ID, ActorType: "customer",
			EventType: "message.received", Payload: eventPayload, CreatedAt: now,
		}); err != nil {
			return err
		}
		if err := l.repo.CreateTimelineEvent(ctx, tx, model.CustomerTimelineEventModel{
			ID: uuid.New(), TenantID: resolved.TenantID, CustomerID: customerID, ActorType: "customer",
			EventType: "message.received", Title: "Incoming message", Payload: eventPayload, OccurredAt: now, CreatedAt: now,
		}); err != nil {
			return err
		}
		usageMeta, _ := json.Marshal(map[string]any{"provider": in.Provider})
		usageSource := "channel_message"
		if err := l.repo.CreateUsageRecord(ctx, tx, model.UsageRecordModel{
			ID: uuid.New(), TenantID: resolved.TenantID, Metric: "message.inbound", Quantity: 1, Unit: "messages",
			SourceType: &usageSource, SourceID: &msg.ID, RecordedAt: now, Metadata: usageMeta,
		}); err != nil {
			return err
		}
		if err := l.repo.TouchIntegration(ctx, tx, resolved.TenantID, resolved.ChannelID, now); err != nil {
			return err
		}
		outPayload, _ := json.Marshal(map[string]any{
			"message_id": msg.ID, "conversation_id": conv.ID, "customer_id": customerID,
			"channel_id": resolved.ChannelID, "channel_type": in.Provider,
		})
		return l.repo.CreateOutboxEvent(ctx, tx, model.OutboxEventModel{
			ID: uuid.New(), TenantID: resolved.TenantID, AggregateType: "message", AggregateID: msg.ID,
			EventType: "message.received", Payload: outPayload, Status: "pending", AvailableAt: now, CreatedAt: now,
		})
	})
}

func (l *IntegrationLogic) RetryDelivery(channelID, deliveryID uuid.UUID) (contract.IntegrationRetryResult, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	tenantID := scope.TenantID
	delivery, err := l.repo.FindDeliveryForRetry(l.ctx, tx, tenantID, channelID, deliveryID)
	if err != nil {
		return contract.IntegrationRetryResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load delivery", http.StatusInternalServerError, err)
	}
	if delivery == nil {
		return contract.IntegrationRetryResult{}, apperrors.New(apperrors.CodeDeliveryNotFound, "delivery not found", http.StatusNotFound)
	}
	if delivery.Status != "failed" && delivery.Status != "dead" {
		return contract.IntegrationRetryResult{}, apperrors.New(apperrors.CodeDeliveryNotRetryable, "only failed deliveries can be retried", http.StatusConflict)
	}
	message, err := l.repo.FindMessage(l.ctx, tx, tenantID, delivery.MessageID)
	if err != nil || message == nil {
		return contract.IntegrationRetryResult{}, apperrors.Wrap(apperrors.CodeMessageNotFound, "message not found", http.StatusNotFound, err)
	}
	payload, _ := json.Marshal(map[string]any{
		"message_id": delivery.MessageID, "conversation_id": delivery.ConversationID,
		"channel_id": delivery.ChannelID, "sender_type": message.SenderType,
	})
	now := time.Now().UTC()
	if err := l.repo.ResetDelivery(l.ctx, tx, tenantID, delivery.ID, now); err != nil {
		return contract.IntegrationRetryResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not reset delivery", http.StatusInternalServerError, err)
	}
	if err := l.repo.SetMessageStatus(l.ctx, tx, tenantID, message.ID, "queued"); err != nil {
		return contract.IntegrationRetryResult{}, apperrors.Wrap(apperrors.CodeDatabase, "could not reset message status", http.StatusInternalServerError, err)
	}
	if err := l.repo.CreateOutboxEvent(l.ctx, tx, model.OutboxEventModel{
		ID: uuid.New(), TenantID: tenantID, AggregateType: "message", AggregateID: message.ID,
		EventType: "message.queued", Payload: payload, Status: "pending", AvailableAt: now, CreatedAt: now,
	}); err != nil {
		return contract.IntegrationRetryResult{}, apperrors.Wrap(apperrors.CodeOutboxWriteFailed, "could not queue delivery retry", http.StatusInternalServerError, err)
	}
	return contract.IntegrationRetryResult{DeliveryID: delivery.ID, Status: "queued"}, nil
}

// ---- merged from crypto.go ----

// 密钥格式、AAD 与错误信息为历史约定，确保已有密文仍可解密。
func parseKey(raw string) ([]byte, error) { return security.ParseCredentialKey(raw) }

func encrypt(key, plaintext []byte) ([]byte, error) {
	return security.EncryptChannelCredential(key, plaintext)
}

func decrypt(key, ciphertext []byte) ([]byte, error) {
	return security.DecryptChannelCredential(key, ciphertext)
}

// integrationHashSecret 生成渠道 Webhook 签名比对用的稳定摘要。
func integrationHashSecret(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}
