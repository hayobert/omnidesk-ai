// Package integration 实现渠道消息投递 worker。
package integration

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/common/workerid"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// DeliveryWorker 将渠道消息从 outbox 投递到外部渠道。
type DeliveryWorker struct {
	db                      *gorm.DB
	repo                    *repo.IntegrationRepo
	redis                   *redis.Client
	log                     *zap.Logger
	stream, group, consumer string
	key                     []byte
	block, claimIdle        time.Duration
}

// NewDeliveryWorker 构造渠道投递 worker。
func NewDeliveryWorker(repo *repo.IntegrationRepo, db *gorm.DB, client *redis.Client, log *zap.Logger, stream, rawKey string) *DeliveryWorker {
	key, _ := parseKey(rawKey)
	return &DeliveryWorker{
		db: db, repo: repo, redis: client, log: log, stream: stream,
		group: "omnidesk-delivery", consumer: workerid.ConsumerName("delivery"),
		key: key, block: 5 * time.Second, claimIdle: 90 * time.Second,
	}
}

func (w *DeliveryWorker) Run(ctx context.Context) {
	w.log.Info("channel delivery worker started", zap.String("stream", w.stream), zap.String("group", w.group))
	for ctx.Err() == nil {
		if err := w.redis.XGroupCreateMkStream(ctx, w.stream, w.group, "0").Err(); err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
			w.log.Warn("delivery consumer group unavailable", zap.Error(err))
			sleep(ctx, 3*time.Second)
			continue
		}
		pending, _, err := w.redis.XAutoClaim(ctx, &redis.XAutoClaimArgs{Stream: w.stream, Group: w.group, Consumer: w.consumer, MinIdle: w.claimIdle, Start: "0-0", Count: 10}).Result()
		if err == nil {
			for _, m := range pending {
				w.handle(ctx, m)
			}
		}
		streams, err := w.redis.XReadGroup(ctx, &redis.XReadGroupArgs{Group: w.group, Consumer: w.consumer, Streams: []string{w.stream, ">"}, Count: 10, Block: w.block}).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) || errors.Is(err, context.Canceled) {
				continue
			}
			w.log.Warn("delivery stream read failed", zap.Error(err))
			sleep(ctx, time.Second)
			continue
		}
		for _, s := range streams {
			for _, m := range s.Messages {
				w.handle(ctx, m)
			}
		}
	}
	w.log.Info("channel delivery worker stopped")
}

func (w *DeliveryWorker) handle(ctx context.Context, msg redis.XMessage) {
	if redisString(msg.Values["type"]) != "message.queued" {
		_ = w.redis.XAck(ctx, w.stream, w.group, msg.ID).Err()
		return
	}
	tenantID, err := uuid.Parse(redisString(msg.Values["tenant_id"]))
	if err != nil {
		w.ack(ctx, msg.ID)
		return
	}
	var payload struct {
		MessageID      uuid.UUID `json:"message_id"`
		ConversationID uuid.UUID `json:"conversation_id"`
		ChannelID      uuid.UUID `json:"channel_id"`
	}
	if err := json.Unmarshal([]byte(redisString(msg.Values["payload"])), &payload); err != nil || payload.MessageID == uuid.Nil || payload.ChannelID == uuid.Nil {
		w.ack(ctx, msg.ID)
		return
	}
	if err := w.deliver(ctx, tenantID, payload); err != nil {
		w.log.Error("channel message delivery failed", zap.String("tenant_id", tenantID.String()), zap.String("message_id", payload.MessageID.String()), zap.Error(err))
	}
	w.ack(ctx, msg.ID)
}

func (w *DeliveryWorker) ack(ctx context.Context, id string) {
	if err := w.redis.XAck(ctx, w.stream, w.group, id).Err(); err != nil {
		w.log.Warn("delivery event ack failed", zap.Error(err))
	}
}

type deliveryInput struct {
	channel      model.ChannelModel
	integration  model.ChannelIntegrationModel
	message      model.MessageModel
	conversation model.ConversationModel
	recipient    string
	credentials  map[string]string
	delivery     model.ChannelDeliveryModel
}

func (w *DeliveryWorker) deliver(ctx context.Context, tenantID uuid.UUID, payload struct {
	MessageID      uuid.UUID `json:"message_id"`
	ConversationID uuid.UUID `json:"conversation_id"`
	ChannelID      uuid.UUID `json:"channel_id"`
}) error {
	var input deliveryInput
	err := w.repo.WithTenant(ctx, w.db, tenantID, func(tx *gorm.DB) error {
		channel, err := w.repo.FindActiveChannel(ctx, tx, tenantID, payload.ChannelID)
		if err != nil {
			return err
		}
		input.channel = channel
		if input.channel.Type != "whatsapp" && input.channel.Type != "telegram" {
			return nil
		}
		integration, err := w.repo.LoadActiveIntegration(ctx, tx, tenantID, payload.ChannelID)
		if err != nil {
			return fmt.Errorf("channel integration is not configured: %w", err)
		}
		input.integration = integration
		message, err := w.repo.FindMessage(ctx, tx, tenantID, payload.MessageID)
		if err != nil {
			return err
		}
		if message == nil {
			return gorm.ErrRecordNotFound
		}
		input.message = *message
		conv, err := w.repo.FindConversation(ctx, tx, tenantID, payload.ConversationID)
		if err != nil {
			return err
		}
		if conv == nil {
			return gorm.ErrRecordNotFound
		}
		input.conversation = *conv
		identity, err := w.repo.FindIdentityByCustomer(ctx, tx, tenantID, payload.ChannelID, input.conversation.CustomerID)
		if err != nil {
			return fmt.Errorf("customer channel identity not found: %w", err)
		}
		if identity == nil {
			return fmt.Errorf("customer channel identity not found: %w", gorm.ErrRecordNotFound)
		}
		input.recipient = identity.ExternalID
		key := payload.MessageID.String()
		input.delivery = model.ChannelDeliveryModel{
			ID: uuid.New(), TenantID: tenantID, ChannelID: payload.ChannelID, ConversationID: payload.ConversationID,
			MessageID: payload.MessageID, Provider: input.channel.Type, IdempotencyKey: key, Status: "queued",
			NextAttemptAt: time.Now().UTC(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
		}
		if err := w.repo.CreateDelivery(ctx, tx, input.delivery); err != nil {
			return err
		}
		delivery, err := w.repo.LoadDeliveryByKey(ctx, tx, tenantID, key)
		if err != nil {
			return err
		}
		input.delivery = delivery
		if input.delivery.Status == "sent" || input.delivery.Status == "delivered" || input.delivery.Status == "read" {
			return errDeliveryAlreadySent{}
		}
		return w.repo.MarkDeliverySending(ctx, tx, tenantID, input.delivery.ID, time.Now().UTC())
	})
	if err != nil {
		var sent errDeliveryAlreadySent
		if errors.As(err, &sent) {
			return nil
		}
		return err
	}
	if input.channel.Type != "whatsapp" && input.channel.Type != "telegram" {
		return nil
	}
	raw, err := decrypt(w.key, input.integration.EncryptedCredentials)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(raw, &input.credentials); err != nil {
		return err
	}
	if input.message.Content == nil || strings.TrimSpace(*input.message.Content) == "" {
		return errors.New("message content is empty")
	}
	providerID, sendErr := w.send(ctx, input)
	updateErr := w.repo.WithTenant(ctx, w.db, tenantID, func(tx *gorm.DB) error {
		now := time.Now().UTC()
		updates := map[string]any{"updated_at": now}
		messageStatus := "sent"
		eventType := "delivery.sent"
		if sendErr != nil {
			updates["status"] = "failed"
			updates["last_error"] = safeDeliveryError(sendErr.Error())
			messageStatus = "failed"
			eventType = "delivery.failed"
		} else {
			updates["status"] = "sent"
			updates["provider_message_id"] = providerID
			updates["sent_at"] = now
			updates["last_error"] = nil
		}
		if err := w.repo.UpdateDeliveryResult(ctx, tx, tenantID, input.delivery.ID, updates); err != nil {
			return err
		}
		if err := w.repo.SetMessageStatus(ctx, tx, tenantID, input.message.ID, messageStatus); err != nil {
			return err
		}
		if sendErr == nil {
			usageSource := "channel_message"
			usageMeta, _ := json.Marshal(map[string]any{"provider": input.channel.Type})
			if err := w.repo.CreateUsageRecord(ctx, tx, model.UsageRecordModel{
				ID: uuid.New(), TenantID: tenantID, Metric: "message.outbound", Quantity: 1, Unit: "messages",
				SourceType: &usageSource, SourceID: &input.message.ID, RecordedAt: now, Metadata: usageMeta,
			}); err != nil {
				return err
			}
		}
		payload, _ := json.Marshal(map[string]any{"message_id": input.message.ID, "delivery_id": input.delivery.ID, "provider_message_id": providerID, "status": messageStatus})
		return w.repo.CreateConversationEvent(ctx, tx, model.ConversationEventModel{
			ID: uuid.New(), TenantID: tenantID, ConversationID: input.conversation.ID,
			ActorType: "system", EventType: eventType, Payload: payload, CreatedAt: now,
		})
	})
	if updateErr != nil {
		return updateErr
	}
	return sendErr
}

type errDeliveryAlreadySent struct{}

func (errDeliveryAlreadySent) Error() string { return "delivery already sent" }

func (w *DeliveryWorker) send(ctx context.Context, in deliveryInput) (string, error) {
	body := strings.TrimSpace(*in.message.Content)
	client := &http.Client{Timeout: 20 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	var url string
	var payload any
	reqHeaders := map[string]string{"Content-Type": "application/json"}
	if in.channel.Type == "telegram" {
		token := in.credentials["bot_token"]
		if token == "" {
			return "", errors.New("Telegram bot token is missing")
		}
		url = "https://api.telegram.org/bot" + token + "/sendMessage"
		payload = map[string]any{"chat_id": in.recipient, "text": body}
	}
	if in.channel.Type == "whatsapp" {
		token := in.credentials["access_token"]
		phoneID := in.credentials["phone_number_id"]
		if token == "" || phoneID == "" {
			return "", errors.New("WhatsApp access token or phone number ID is missing")
		}
		version := in.credentials["graph_api_version"]
		if version == "" {
			version = "v21.0"
		}
		base := in.credentials["graph_api_base_url"]
		if base == "" {
			base = "https://graph.facebook.com"
		}
		url = strings.TrimRight(base, "/") + "/" + version + "/" + phoneID + "/messages"
		reqHeaders["Authorization"] = "Bearer " + token
		payload = map[string]any{"messaging_product": "whatsapp", "recipient_type": "individual", "to": in.recipient, "type": "text", "text": map[string]any{"preview_url": false, "body": body}}
	}
	encoded, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, strings.NewReader(string(encoded)))
	if err != nil {
		return "", err
	}
	for k, v := range reqHeaders {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("provider returned HTTP %d: %s", resp.StatusCode, safeDeliveryError(string(raw)))
	}
	if in.channel.Type == "telegram" {
		var result struct {
			OK     bool `json:"ok"`
			Result struct {
				MessageID int64 `json:"message_id"`
			} `json:"result"`
			Description string `json:"description"`
		}
		if err := json.Unmarshal(raw, &result); err != nil {
			return "", err
		}
		if !result.OK {
			return "", errors.New(result.Description)
		}
		return fmt.Sprint(result.Result.MessageID), nil
	}
	var result struct {
		Messages []struct {
			ID string `json:"id"`
		} `json:"messages"`
	}
	if err := json.Unmarshal(raw, &result); err != nil {
		return "", err
	}
	if len(result.Messages) == 0 {
		return "", errors.New("WhatsApp response did not contain a message ID")
	}
	return result.Messages[0].ID, nil
}

func redisString(v any) string {
	if s, ok := v.(string); ok {
		return s
	}
	return fmt.Sprint(v)
}

func safeDeliveryError(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 1000 {
		s = s[:1000]
	}
	return s
}

func sleep(ctx context.Context, d time.Duration) {
	timer := time.NewTimer(d)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

// ---- merged from crypto.go ----

// 与 logic/integration 共用同一份实现，密钥格式、AAD 与错误信息保持历史一致。
func parseKey(raw string) ([]byte, error) { return security.ParseCredentialKey(raw) }

func decrypt(key, ciphertext []byte) ([]byte, error) {
	return security.DecryptChannelCredential(key, ciphertext)
}
