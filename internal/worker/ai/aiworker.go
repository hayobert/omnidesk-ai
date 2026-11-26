// Package ai 是 ai 模块的后台 worker，负责消费消息事件并执行客服 Agent。
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/cloudwego/eino/adk"
	"github.com/cloudwego/eino/components/tool"
	"github.com/cloudwego/eino/compose"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	commonai "github.com/hayobert/omnidesk-ai/internal/common/ai"
	"github.com/hayobert/omnidesk-ai/internal/common/config"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/common/workerid"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Worker 消费 AI 任务并执行模型推理与工具调用。
type Worker struct {
	repo          *repo.AIRepo
	db            *gorm.DB
	redis         *redis.Client
	log           *zap.Logger
	stream        string
	group         string
	consumer      string
	block         time.Duration
	claimIdle     time.Duration
	runTimeout    time.Duration
	maxAttempts   int
	encryptionKey []byte
	search        *logic.KnowledgeLogic
}

type inboundEvent struct {
	MessageID      uuid.UUID `json:"message_id"`
	ConversationID uuid.UUID `json:"conversation_id"`
	CustomerID     uuid.UUID `json:"customer_id"`
	ChannelID      uuid.UUID `json:"channel_id"`
	ChannelType    string    `json:"channel_type"`
}

type runInput struct {
	run          model.AIRunModel
	conversation model.ConversationModel
	input        model.MessageModel
	customer     model.CustomerModel
	modelConfig  model.AIModelConfigModel
	prompt       string
	history      []*schema.Message
	options      commonai.ModelOptions
	apiKey       string
	tenantName   string
}

type agentResult struct {
	content      string
	inputTokens  int
	outputTokens int
}

type permanentAIError struct {
	err error
}

func (e permanentAIError) Error() string { return e.err.Error() }
func (e permanentAIError) Unwrap() error { return e.err }

func permanent(err error) error {
	if err == nil {
		return nil
	}
	return permanentAIError{err: err}
}

// NewWorker 构造 AI worker。
func NewWorker(repo *repo.AIRepo, db *gorm.DB, client *redis.Client, log *zap.Logger, cfg config.Config, search *logic.KnowledgeLogic) *Worker {
	return &Worker{
		repo: repo, db: db, redis: client, log: log, stream: cfg.RedisStream,
		group: cfg.AIWorkerGroup, consumer: workerid.ConsumerName("ai"),
		block: cfg.AIWorkerBlock, claimIdle: cfg.AIWorkerClaimIdle,
		runTimeout: cfg.AIRunTimeout, maxAttempts: cfg.AIWorkerMaxAttempts,
		encryptionKey: mustParseEncryptionKey(cfg.AIEncryptionKey), search: search,
	}
}

func mustParseEncryptionKey(raw string) []byte {
	key, _ := logic.ParseEncryptionKey(raw)
	return key
}

func (w *Worker) Run(ctx context.Context) {
	if w.block <= 0 {
		w.block = 5 * time.Second
	}
	if w.claimIdle <= 0 {
		w.claimIdle = 180 * time.Second
	}
	if w.runTimeout <= 0 {
		w.runTimeout = 90 * time.Second
	}
	if w.maxAttempts < 1 {
		w.maxAttempts = 3
	}
	if w.group == "" {
		w.group = "omnidesk-ai"
	}
	w.log.Info("AI worker started",
		zap.String("stream", w.stream), zap.String("group", w.group), zap.String("consumer", w.consumer))

	for ctx.Err() == nil {
		if err := w.ensureGroup(ctx); err != nil {
			w.log.Error("AI worker could not create consumer group", zap.Error(err))
			sleepContext(ctx, 3*time.Second)
			continue
		}
		claimed, err := w.claimPending(ctx)
		if err != nil && !errors.Is(err, redis.Nil) && !errors.Is(err, context.Canceled) {
			w.log.Warn("AI worker pending claim failed", zap.Error(err))
		}
		for _, message := range claimed {
			w.handleStreamMessage(ctx, message)
		}
		streams, err := w.redis.XReadGroup(ctx, &redis.XReadGroupArgs{
			Group: w.group, Consumer: w.consumer,
			Streams: []string{w.stream, ">"}, Count: 10, Block: w.block,
		}).Result()
		if err != nil {
			if errors.Is(err, redis.Nil) || errors.Is(err, context.Canceled) {
				continue
			}
			w.log.Warn("AI worker stream read failed", zap.Error(err))
			sleepContext(ctx, time.Second)
			continue
		}
		for _, stream := range streams {
			for _, message := range stream.Messages {
				w.handleStreamMessage(ctx, message)
			}
		}
	}
	w.log.Info("AI worker stopped", zap.String("consumer", w.consumer))
}

func (w *Worker) ensureGroup(ctx context.Context) error {
	err := w.redis.XGroupCreateMkStream(ctx, w.stream, w.group, "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return err
	}
	return nil
}

func (w *Worker) claimPending(ctx context.Context) ([]redis.XMessage, error) {
	messages, _, err := w.redis.XAutoClaim(ctx, &redis.XAutoClaimArgs{
		Stream: w.stream, Group: w.group, Consumer: w.consumer,
		MinIdle: w.claimIdle, Start: "0-0", Count: 10,
	}).Result()
	return messages, err
}

func (w *Worker) handleStreamMessage(ctx context.Context, message redis.XMessage) {
	eventType := redisValue(message.Values["type"])
	if eventType != "message.received" {
		w.ack(ctx, message.ID)
		return
	}
	tenantID, err := uuid.Parse(redisValue(message.Values["tenant_id"]))
	if err != nil {
		w.deadLetter(ctx, message, "invalid tenant_id in stream entry")
		return
	}
	var event inboundEvent
	if err := json.Unmarshal([]byte(redisValue(message.Values["payload"])), &event); err != nil ||
		event.MessageID == uuid.Nil || event.ConversationID == uuid.Nil {
		w.deadLetter(ctx, message, "invalid message.received payload")
		return
	}
	retryable, err := w.processInbound(ctx, tenantID, event, redisValue(message.Values["event_id"]))
	if err != nil {
		w.log.Error("AI message processing failed",
			zap.String("tenant_id", tenantID.String()),
			zap.String("message_id", event.MessageID.String()),
			zap.String("error_type", fmt.Sprintf("%T", err)),
			zap.Bool("retryable", retryable),
			zap.Error(err))
		if retryable {
			return
		}
		w.deadLetter(ctx, message, err.Error())
		return
	}
	w.ack(ctx, message.ID)
}

func (w *Worker) processInbound(ctx context.Context, tenantID uuid.UUID, event inboundEvent, eventID string) (bool, error) {
	input, skip, err := w.prepareRun(ctx, tenantID, event, eventID)
	if err != nil {
		var terminal permanentAIError
		if errors.As(err, &terminal) {
			return false, err
		}
		return true, err
	}
	if skip {
		return false, nil
	}

	ctx, cancel := context.WithTimeout(ctx, w.runTimeout)
	defer cancel()
	started := time.Now()
	result, err := w.executeAgent(ctx, tenantID, event, input)
	if err != nil {
		retryable := w.finishFailure(context.Background(), tenantID, input.run.ID, err, input.run.AttemptCount)
		return retryable, err
	}
	if strings.TrimSpace(result.content) == "" {
		err := errors.New("agent returned an empty response")
		retryable := w.finishFailure(context.Background(), tenantID, input.run.ID, err, input.run.AttemptCount)
		return retryable, err
	}
	if err := w.finishSuccess(context.Background(), tenantID, event, input, result, time.Since(started)); err != nil {
		retryable := w.finishFailure(context.Background(), tenantID, input.run.ID, err, input.run.AttemptCount)
		return retryable, err
	}
	return false, nil
}

func (w *Worker) prepareRun(ctx context.Context, tenantID uuid.UUID, event inboundEvent, eventID string) (runInput, bool, error) {
	var result runInput
	tx, err := beginTenantTx(ctx, w.db, tenantID)
	if err != nil {
		return result, false, err
	}
	defer func() { _ = tx.Rollback().Error }()

	conversation, err := w.repo.ConversationForUpdate(ctx, tx, tenantID, event.ConversationID)
	if err != nil {
		return result, false, err
	}
	if conversation == nil {
		return result, false, permanent(errors.New("record not found"))
	}
	if conversation.HandlingMode != "ai" || conversation.Status == "closed" || conversation.Status == "resolved" {
		return result, true, nil
	}
	if event.ChannelID != uuid.Nil && event.ChannelID != conversation.ChannelID {
		return result, false, permanent(errors.New("message event channel does not match conversation channel"))
	}
	channel, err := w.repo.ChannelActive(ctx, tx, tenantID, conversation.ChannelID)
	if err != nil {
		return result, false, err
	}
	if channel == nil {
		return result, true, nil
	}
	input, err := w.repo.CustomerMessage(ctx, tx, tenantID, event.MessageID, event.ConversationID)
	if err != nil {
		return result, false, err
	}
	if input == nil {
		return result, false, permanent(errors.New("record not found"))
	}
	latestMessageIDText, err := w.repo.LatestMessageID(ctx, tx, tenantID, event.ConversationID)
	if err != nil {
		return result, false, err
	}
	latestMessageID, err := uuid.Parse(latestMessageIDText)
	if err != nil {
		return result, false, fmt.Errorf("parse latest message UUID: %w", err)
	}
	if latestMessageID != input.ID {
		return result, true, nil
	}

	run, err := w.repo.AIRunByInput(ctx, tx, tenantID, input.ID)
	if err != nil {
		return result, false, err
	}
	switch {
	case run != nil:
		if run.Status == "success" || run.Status == "cancelled" {
			return result, true, nil
		}
		if run.Status == "running" && time.Since(run.CreatedAt) < w.claimIdle {
			return result, true, nil
		}
		if run.AttemptCount >= int32(w.maxAttempts) {
			return result, false, permanent(fmt.Errorf("AI run %s exhausted %d attempts", run.ID, w.maxAttempts))
		}
		run.AttemptCount++
		run.Status = "running"
		run.ErrorCode, run.ErrorMessage = nil, nil
		run.CompletedAt = nil
		if err := w.repo.UpdateAIRun(ctx, tx, run, map[string]any{
			"status": "running", "attempt_count": run.AttemptCount,
			"error_code": nil, "error_message": nil, "completed_at": nil,
		}); err != nil {
			return result, false, err
		}
	default:
		run = &model.AIRunModel{
			ID: uuid.New(), TenantID: tenantID, ConversationID: conversation.ID,
			InputMessageID: input.ID, Status: "running", AttemptCount: 1,
			TraceID: &eventID, CreatedAt: time.Now().UTC(),
		}
		if err := w.repo.CreateAIRun(ctx, tx, run); err != nil {
			return result, false, err
		}
	}

	modelConfig, err := w.repo.DefaultChatModelConfig(ctx, tx, tenantID)
	if err != nil {
		return result, false, err
	}
	if modelConfig == nil {
		message := "tenant has no active default chat model configured"
		now := time.Now().UTC()
		_ = w.repo.UpdateAIRunByID(ctx, tx, tenantID, run.ID, map[string]any{
			"status": "failed", "error_code": apperrors.CodeModelConfigMissing,
			"error_message": message, "completed_at": now,
		})
		_ = tx.Commit().Error
		return result, false, permanent(errors.New(message))
	}
	options, err := logic.ParseModelOptions(modelConfig.Config)
	if err != nil {
		_ = w.repo.UpdateAIRunByID(ctx, tx, tenantID, run.ID, map[string]any{
			"status": "failed", "error_code": "MODEL_CONFIG_INVALID",
			"error_message": logic.SafeError(err.Error(), 500), "completed_at": time.Now().UTC(),
		})
		_ = tx.Commit().Error
		return result, false, permanent(err)
	}

	prompt, promptErr := w.repo.ActivePrompt(ctx, tx, tenantID)
	if promptErr != nil {
		return result, false, promptErr
	}
	promptContent := defaultCustomerSupportPrompt
	var promptID *uuid.UUID
	if prompt != nil {
		promptContent = prompt.Content
		promptID = &prompt.ID
	}

	customer, err := w.repo.Customer(ctx, tx, tenantID, conversation.CustomerID)
	if err != nil {
		return result, false, err
	}
	if customer == nil {
		return result, true, nil
	}
	tenant, err := w.repo.TenantByID(ctx, tx, tenantID)
	if err != nil {
		return result, false, err
	}
	if tenant == nil {
		return result, false, errors.New("record not found")
	}
	if tenant.Status != "active" {
		return result, true, nil
	}

	historyRows, err := w.repo.HistoryMessages(ctx, tx, tenantID, conversation.ID, options.MaxHistoryMessages)
	if err != nil {
		return result, false, err
	}
	hasInput := false
	for _, row := range historyRows {
		if row.ID == input.ID {
			hasInput = true
			break
		}
	}
	if !hasInput {
		historyRows = append([]model.MessageModel{*input}, historyRows...)
	}
	history := make([]*schema.Message, 0, len(historyRows))
	historyMessageIDs := make([]uuid.UUID, 0, len(historyRows))
	for i := len(historyRows) - 1; i >= 0; i-- {
		row := historyRows[i]
		content := ""
		if row.Content != nil {
			content = *row.Content
		}
		role := schema.User
		switch row.SenderType {
		case "agent", "ai":
			role = schema.Assistant
		case "system":
			role = schema.System
		default:
			role = schema.User
		}
		history = append(history, &schema.Message{Role: role, Content: content})
		historyMessageIDs = append(historyMessageIDs, row.ID)
	}

	apiKey := ""
	if len(modelConfig.EncryptedCredentials) > 0 {
		if len(w.encryptionKey) != 32 {
			err = errors.New("AI_CREDENTIALS_ENCRYPTION_KEY is not configured or invalid")
		} else {
			apiKey, err = logic.DecryptSecret(w.encryptionKey, modelConfig.EncryptedCredentials)
		}
		if err != nil {
			_ = w.repo.UpdateAIRunByID(ctx, tx, tenantID, run.ID, map[string]any{
				"status": "failed", "error_code": "MODEL_CONFIGURATION_ERROR",
				"error_message": logic.SafeError(err.Error(), 500), "completed_at": time.Now().UTC(),
			})
			_ = tx.Commit().Error
			return result, false, permanent(err)
		}
	}
	run.ModelConfigID = &modelConfig.ID
	run.PromptVersionID = promptID
	provider := modelConfig.Provider
	modelName := modelConfig.ModelName
	run.Provider, run.ModelName = &provider, &modelName
	if err := w.repo.UpdateAIRun(ctx, tx, run, map[string]any{
		"model_config_id": modelConfig.ID, "prompt_version_id": promptID,
		"provider": provider, "model_name": modelName,
	}); err != nil {
		return result, false, err
	}
	customerName := ""
	if customer.DisplayName != nil {
		customerName = *customer.DisplayName
	}
	subject := ""
	if conversation.Subject != nil {
		subject = *conversation.Subject
	}
	renderedPrompt, err := logic.RenderPrompt(promptContent, map[string]string{
		"TenantName": tenant.Name, "CustomerName": customerName,
		"ConversationSubject": subject, "ChannelType": event.ChannelType,
		"CurrentTime": time.Now().UTC().Format(time.RFC3339),
	})
	if err != nil {
		_ = w.repo.UpdateAIRunByID(ctx, tx, tenantID, run.ID, map[string]any{
			"status": "failed", "error_code": "PROMPT_RENDER_FAILED",
			"error_message": logic.SafeError(err.Error(), 500), "completed_at": time.Now().UTC(),
		})
		_ = tx.Commit().Error
		return result, false, permanent(fmt.Errorf("render customer support prompt: %w", err))
	}
	if err := tx.Commit().Error; err != nil {
		return result, false, err
	}
	if len(historyMessageIDs) > 0 {
		attachmentTx, attachmentErr := beginTenantTx(ctx, w.db, tenantID)
		if attachmentErr != nil {
			return result, false, attachmentErr
		}
		attachmentErr = logic.AddMessageAttachments(ctx, attachmentTx, tenantID, history, historyMessageIDs, w.repo)
		if attachmentErr != nil {
			_ = attachmentTx.Rollback().Error
			return result, false, attachmentErr
		}
		if attachmentErr = attachmentTx.Commit().Error; attachmentErr != nil {
			return result, false, attachmentErr
		}
	}
	result = runInput{
		run: *run, conversation: *conversation, input: *input, customer: *customer,
		modelConfig: *modelConfig, prompt: renderedPrompt, history: history,
		options: options, apiKey: apiKey, tenantName: tenant.Name,
	}
	return result, false, nil
}

func (w *Worker) executeAgent(ctx context.Context, tenantID uuid.UUID, event inboundEvent, input runInput) (agentResult, error) {
	var result agentResult
	chatModel, options, err := logic.NewAIChatModel(ctx, input.modelConfig, input.apiKey)
	if err != nil {
		return result, err
	}
	agent, err := adk.NewChatModelAgent(ctx, &adk.ChatModelAgentConfig{
		Name:        "omnidesk-customer-support",
		Description: "Customer support assistant for a tenant's customer conversations",
		Instruction: input.prompt,
		Model:       chatModel,
		ToolsConfig: adk.ToolsConfig{
			ToolsNodeConfig: compose.ToolsNodeConfig{
				Tools: w.buildTools(ctx, tenantID, event, input),
			},
		},
		MaxIterations: options.MaxIterations,
	})
	if err != nil {
		return result, err
	}
	runner := adk.NewRunner(ctx, adk.RunnerConfig{Agent: agent})
	iter := runner.Run(ctx, input.history)
	for {
		event, ok := iter.Next()
		if !ok {
			break
		}
		if event.Err != nil {
			return result, event.Err
		}
		if event.Output == nil || event.Output.MessageOutput == nil {
			continue
		}
		message, err := event.Output.MessageOutput.GetMessage()
		if err != nil {
			return result, err
		}
		if message == nil {
			continue
		}
		if message.Role == schema.Assistant && strings.TrimSpace(message.Content) != "" {
			result.content = strings.TrimSpace(message.Content)
		}
		if message.ResponseMeta != nil && message.ResponseMeta.Usage != nil {
			result.inputTokens += message.ResponseMeta.Usage.PromptTokens
			result.outputTokens += message.ResponseMeta.Usage.CompletionTokens
		}
	}
	return result, nil
}

func (w *Worker) finishSuccess(ctx context.Context, tenantID uuid.UUID, event inboundEvent, input runInput, result agentResult, latency time.Duration) error {
	tx, err := beginTenantTx(ctx, w.db, tenantID)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback().Error }()
	conversation, err := w.repo.ConversationForUpdate(ctx, tx, tenantID, event.ConversationID)
	if err != nil {
		return err
	}
	if conversation == nil {
		return errors.New("record not found")
	}
	currentRun, err := w.repo.AIRunForUpdate(ctx, tx, tenantID, input.run.ID)
	if err != nil {
		return err
	}
	if currentRun == nil {
		return errors.New("record not found")
	}
	if currentRun.Status == "success" {
		return tx.Commit().Error
	}
	channelCount, err := w.repo.CountActiveChannel(ctx, tx, tenantID, conversation.ChannelID)
	if err != nil {
		return err
	}
	activeTenantCount, err := w.repo.CountActiveTenant(ctx, tx, tenantID)
	if err != nil {
		return err
	}
	handoffCount, err := w.repo.CountHandoffToolCalls(ctx, tx, tenantID, input.run.ID)
	if err != nil {
		return err
	}
	if channelCount == 0 || activeTenantCount == 0 ||
		conversation.Status == "closed" || conversation.Status == "resolved" ||
		(conversation.HandlingMode != "ai" && handoffCount == 0) {
		now := time.Now().UTC()
		if err := w.repo.UpdateAIRunByID(ctx, tx, tenantID, input.run.ID, map[string]any{
			"status": "cancelled", "completed_at": now,
			"input_tokens": result.inputTokens, "output_tokens": result.outputTokens,
			"latency_ms": latency.Milliseconds(),
		}); err != nil {
			return err
		}
		return tx.Commit().Error
	}
	content := strings.TrimSpace(result.content)
	if content == "" && handoffCount > 0 {
		content = "已为您请求人工客服协助，请稍候。"
	}
	if content == "" {
		return errors.New("AI response is empty")
	}
	next, err := w.repo.NextMessageSequence(ctx, tx, tenantID, conversation.ID)
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	metadata, _ := json.Marshal(map[string]any{
		"ai_run_id": input.run.ID, "provider": input.modelConfig.Provider,
		"model": input.modelConfig.ModelName,
	})
	output := model.MessageModel{
		ID: uuid.New(), TenantID: tenantID, ConversationID: conversation.ID,
		SenderType: "ai", MessageType: "text", Content: &content,
		Metadata: metadata, SequenceNo: next, Status: "queued", CreatedAt: now,
	}
	if err := w.repo.CreateMessage(ctx, tx, &output); err != nil {
		return err
	}
	if err := w.repo.UpdateConversation(ctx, tx, conversation, map[string]any{
		"last_message_at": now, "updated_at": now, "version": gorm.Expr("version + 1"),
	}); err != nil {
		return err
	}
	payload, _ := json.Marshal(map[string]any{
		"ai_run_id": input.run.ID, "input_message_id": input.input.ID,
		"output_message_id": output.ID, "sequence_no": output.SequenceNo,
	})
	if err := w.repo.CreateConversationEvent(ctx, tx, &model.ConversationEventModel{
		ID: uuid.New(), TenantID: tenantID, ConversationID: conversation.ID,
		ActorType: "ai", EventType: "ai.reply.generated", Payload: payload, CreatedAt: now,
	}); err != nil {
		return err
	}
	outboxPayload, _ := json.Marshal(map[string]any{
		"message_id": output.ID, "conversation_id": conversation.ID,
		"sequence_no": output.SequenceNo, "sender_type": "ai",
		"channel_id": conversation.ChannelID, "ai_run_id": input.run.ID,
	})
	if err := w.repo.CreateOutboxEvent(ctx, tx, &model.OutboxEventModel{
		ID: uuid.New(), TenantID: tenantID, AggregateType: "message",
		AggregateID: output.ID, EventType: "message.queued",
		Payload: outboxPayload, Status: "pending", AvailableAt: now, CreatedAt: now,
	}); err != nil {
		return err
	}
	latencyMs := latency.Milliseconds()
	if err := w.repo.UpdateAIRunByID(ctx, tx, tenantID, input.run.ID, map[string]any{
		"status": "success", "output_message_id": output.ID,
		"input_tokens": result.inputTokens, "output_tokens": result.outputTokens,
		"latency_ms": latencyMs, "completed_at": now,
	}); err != nil {
		return err
	}
	if result.inputTokens > 0 {
		if err := w.repo.CreateUsageRecord(ctx, tx, &model.UsageRecordModel{
			ID: uuid.New(), TenantID: tenantID, Metric: "ai.input_tokens",
			Quantity: int64(result.inputTokens), Unit: "tokens",
			SourceType: stringPtr("ai_run"), SourceID: &input.run.ID,
			RecordedAt: now, Metadata: json.RawMessage(`{}`),
		}); err != nil {
			return err
		}
	}
	if result.outputTokens > 0 {
		if err := w.repo.CreateUsageRecord(ctx, tx, &model.UsageRecordModel{
			ID: uuid.New(), TenantID: tenantID, Metric: "ai.output_tokens",
			Quantity: int64(result.outputTokens), Unit: "tokens",
			SourceType: stringPtr("ai_run"), SourceID: &input.run.ID,
			RecordedAt: now, Metadata: json.RawMessage(`{}`),
		}); err != nil {
			return err
		}
	}
	return tx.Commit().Error
}

func (w *Worker) finishFailure(ctx context.Context, tenantID, runID uuid.UUID, cause error, attempt int32) bool {
	now := time.Now().UTC()
	code := "MODEL_CALL_FAILED"
	rawError := strings.ToLower(cause.Error())
	message := "AI execution failed; review the model configuration and service logs."
	if strings.Contains(rawError, "encryption key") ||
		strings.Contains(rawError, "decrypt") ||
		strings.Contains(rawError, "unsupported provider") ||
		strings.Contains(rawError, "configuration") ||
		strings.Contains(rawError, "invalid temperature") ||
		strings.Contains(rawError, "base_url") ||
		strings.Contains(rawError, "api key is not configured") ||
		strings.Contains(rawError, "timeout_seconds") ||
		strings.Contains(rawError, "max_history_messages") ||
		strings.Contains(rawError, "max_iterations") {
		code = "MODEL_CONFIGURATION_ERROR"
		message = "AI model configuration is invalid or incomplete."
	}
	if attempt >= int32(w.maxAttempts) {
		code = apperrors.CodeAIRetryExhausted
	}
	tx, err := beginTenantTx(ctx, w.db, tenantID)
	if err != nil {
		w.log.Error("could not start failure transaction", zap.Error(err))
		return true
	}
	defer func() { _ = tx.Rollback().Error }()
	current, err := w.repo.AIRun(ctx, tx, tenantID, runID)
	if err != nil || current == nil {
		return true
	}
	if current.Status == "success" {
		return false
	}
	if err := w.repo.UpdateAIRunByID(ctx, tx, tenantID, runID, map[string]any{
		"status": "failed", "error_code": code, "error_message": message,
		"completed_at": now,
	}); err != nil {
		w.log.Error("could not persist AI run failure", zap.String("ai_run_id", runID.String()), zap.Error(err))
		return true
	}
	if err := tx.Commit().Error; err != nil {
		w.log.Error("could not commit AI run failure", zap.String("ai_run_id", runID.String()), zap.Error(err))
		return true
	}
	return attempt < int32(w.maxAttempts) && code != "MODEL_CONFIGURATION_ERROR"
}

func (w *Worker) ack(ctx context.Context, id string) {
	if err := w.redis.XAck(ctx, w.stream, w.group, id).Err(); err != nil && !errors.Is(err, context.Canceled) {
		w.log.Warn("AI worker acknowledgement failed", zap.String("stream_id", id), zap.Error(err))
	}
}

func (w *Worker) deadLetter(ctx context.Context, message redis.XMessage, reason string) {
	values := map[string]any{
		"original_stream_id": message.ID, "reason": logic.SafeError(reason, 1000),
		"failed_at": time.Now().UTC().Format(time.RFC3339Nano),
	}
	for key, value := range message.Values {
		values[key] = value
	}
	if err := w.redis.XAdd(ctx, &redis.XAddArgs{
		Stream: w.stream + ":dead", MaxLen: 10000, Approx: true, Values: values,
	}).Err(); err != nil {
		w.log.Error("AI worker dead-letter write failed", zap.String("stream_id", message.ID), zap.Error(err))
		return
	}
	w.ack(ctx, message.ID)
}

func beginTenantTx(ctx context.Context, db *gorm.DB, tenantID uuid.UUID) (*gorm.DB, error) {
	tx := db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	if err := tenant.SetContext(tx, tenantID); err != nil {
		_ = tx.Rollback().Error
		return nil, err
	}
	return tx, nil
}

func redisValue(value any) string {
	switch v := value.(type) {
	case string:
		return v
	case []byte:
		return string(v)
	default:
		return fmt.Sprint(v)
	}
}

func stringPtr(value string) *string { return &value }

func sleepContext(ctx context.Context, duration time.Duration) {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-ctx.Done():
	case <-timer.C:
	}
}

// ---- merged from tools.go ----

type aiTool struct {
	repo        *repo.AIRepo
	db          *gorm.DB
	tenantID    uuid.UUID
	runID       uuid.UUID
	name        string
	description string
	params      *schema.ParamsOneOf
	execute     func(context.Context, json.RawMessage) (any, error)
}

func (t *aiTool) Info(context.Context) (*schema.ToolInfo, error) {
	params := t.params
	if params == nil {
		params = schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{})
	}
	return commonai.Spec{Name: t.name, Description: t.description, Params: params}.Info(), nil
}

func (t *aiTool) InvokableRun(ctx context.Context, arguments string, _ ...tool.Option) (string, error) {
	raw := json.RawMessage(arguments)
	if len(raw) == 0 {
		raw = json.RawMessage(`{}`)
	}
	if !json.Valid(raw) {
		return "", errors.New("tool arguments must be valid JSON")
	}
	call := model.AIToolCallModel{
		ID: uuid.New(), TenantID: t.tenantID, AIRunID: t.runID,
		ToolName: t.name, Arguments: raw, ResultSummary: json.RawMessage(`{}`),
		Status: "pending", CreatedAt: time.Now().UTC(),
	}
	tx, err := beginTenantTx(ctx, t.db, t.tenantID)
	if err != nil {
		return "", err
	}
	if err := t.repo.CreateAIToolCall(ctx, tx, &call); err != nil {
		_ = tx.Rollback().Error
		return "", err
	}
	if err := tx.Commit().Error; err != nil {
		return "", err
	}

	started := time.Now()
	result, runErr := t.execute(ctx, raw)
	duration := time.Since(started).Milliseconds()
	status, resultJSON := commonai.Summarize(result, runErr, logic.SafeError)
	tx, err = beginTenantTx(ctx, t.db, t.tenantID)
	if err != nil {
		if runErr != nil {
			return "", runErr
		}
		return "", err
	}
	if err := t.repo.UpdateAIToolCall(ctx, tx, t.tenantID, call.ID, map[string]any{
		"status": status, "result_summary": resultJSON, "duration_ms": duration,
	}); err != nil {
		_ = tx.Rollback().Error
		if runErr != nil {
			return "", runErr
		}
		return "", err
	}
	if err := tx.Commit().Error; err != nil {
		if runErr != nil {
			return "", runErr
		}
		return "", err
	}
	if runErr != nil {
		return "", runErr
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("encode tool result: %w", err)
	}
	return string(encoded), nil
}

func (w *Worker) buildTools(ctx context.Context, tenantID uuid.UUID, event inboundEvent, input runInput) []tool.BaseTool {
	conversationID := event.ConversationID
	customerID := input.conversation.CustomerID
	runID := input.run.ID
	handoffParams := schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
		"reason": {Type: schema.String, Desc: "Briefly explain why a human agent should take over.", Required: true},
	})
	handoff := &aiTool{
		repo: w.repo, db: w.db, tenantID: tenantID, runID: runID,
		name:        toolHandoffToHuman,
		description: "Transfer this customer conversation to a human support agent when the request needs human judgment, the customer asks for a person, or you cannot safely resolve the issue. Provide a short reason.",
		params:      handoffParams,
		execute: func(ctx context.Context, raw json.RawMessage) (any, error) {
			var input struct {
				Reason string `json:"reason"`
			}
			if err := json.Unmarshal(raw, &input); err != nil {
				return nil, err
			}
			reason := strings.TrimSpace(input.Reason)
			if reason == "" || len(reason) > 500 {
				return nil, errors.New("reason must be between 1 and 500 characters")
			}
			tx, err := beginTenantTx(ctx, w.db, tenantID)
			if err != nil {
				return nil, err
			}
			conversation, err := w.repo.ConversationForUpdate(ctx, tx, tenantID, conversationID)
			if err != nil {
				_ = tx.Rollback().Error
				return nil, err
			}
			if conversation == nil {
				_ = tx.Rollback().Error
				return nil, errors.New("record not found")
			}
			if conversation.Status == "closed" || conversation.Status == "resolved" {
				_ = tx.Rollback().Error
				return nil, errors.New("cannot hand off a closed or resolved conversation")
			}
			if conversation.HandlingMode != "human" {
				now := time.Now().UTC()
				if err := w.repo.UpdateConversation(ctx, tx, conversation, map[string]any{
					"handling_mode": "human", "status": "pending",
					"updated_at": now, "version": gorm.Expr("version + 1"),
				}); err != nil {
					_ = tx.Rollback().Error
					return nil, err
				}
				payload, _ := json.Marshal(map[string]any{
					"reason": reason, "ai_run_id": runID, "customer_id": customerID,
				})
				if err := w.repo.CreateConversationEvent(ctx, tx, &model.ConversationEventModel{
					ID: uuid.New(), TenantID: tenantID, ConversationID: conversationID,
					ActorType: "ai", EventType: "conversation.handoff_requested",
					Payload: payload, CreatedAt: now,
				}); err != nil {
					_ = tx.Rollback().Error
					return nil, err
				}
				outboxPayload, _ := json.Marshal(map[string]any{
					"conversation_id": conversationID, "ai_run_id": runID,
					"reason": reason, "channel_id": conversation.ChannelID,
				})
				if err := w.repo.CreateOutboxEvent(ctx, tx, &model.OutboxEventModel{
					ID: uuid.New(), TenantID: tenantID, AggregateType: "conversation",
					AggregateID: conversationID, EventType: "conversation.handoff_requested",
					Payload: outboxPayload, Status: "pending", AvailableAt: now, CreatedAt: now,
				}); err != nil {
					_ = tx.Rollback().Error
					return nil, err
				}
			}
			if err := tx.Commit().Error; err != nil {
				return nil, err
			}
			return map[string]any{"handed_off": true, "message": "A human support agent has been requested."}, nil
		},
	}

	profileParams := schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{})
	profile := &aiTool{
		repo: w.repo, db: w.db, tenantID: tenantID, runID: runID,
		name:        toolLookupCustomerProfile,
		params:      profileParams,
		description: "Retrieve the customer's display name from the current support conversation. Use only when the name is relevant to the reply.",
		execute: func(ctx context.Context, _ json.RawMessage) (any, error) {
			tx, err := beginTenantTx(ctx, w.db, tenantID)
			if err != nil {
				return nil, err
			}
			defer func() { _ = tx.Rollback().Error }()
			customer, err := w.repo.CustomerProfile(ctx, tx, tenantID, customerID)
			if err != nil {
				return nil, err
			}
			if customer == nil {
				return nil, errors.New("record not found")
			}
			name := ""
			if customer.DisplayName != nil {
				name = *customer.DisplayName
			}
			return map[string]any{"display_name": name}, nil
		},
	}
	ragParams := schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{
		"query": {Type: schema.String, Desc: "The customer's question or the precise topic to retrieve from the tenant knowledge base.", Required: true},
	})
	rag := &aiTool{
		repo: w.repo, db: w.db, tenantID: tenantID, runID: runID,
		name:        toolSearchKnowledgeBase,
		description: "Search the tenant's indexed knowledge bases for verified product, policy, troubleshooting and support information. Use this before answering questions that depend on company-specific facts. Base the answer on returned passages and say when the knowledge base does not contain the answer.",
		params:      ragParams,
		execute: func(ctx context.Context, raw json.RawMessage) (any, error) {
			var input struct {
				Query string `json:"query"`
			}
			if err := json.Unmarshal(raw, &input); err != nil {
				return nil, err
			}
			query := strings.TrimSpace(input.Query)
			if query == "" || len(query) > 4000 {
				return nil, errors.New("query must be between 1 and 4000 characters")
			}
			items, err := w.search.SearchTenant(ctx, w.db, tenantID, nil, string(w.encryptionKey), query, 5)
			if err != nil {
				return nil, err
			}
			out := make([]ragSearchItem, 0, len(items))
			for _, item := range items {
				out = append(out, ragSearchItem{
					KnowledgeBaseID: item.KnowledgeBaseID, KnowledgeBaseName: item.KnowledgeBaseName,
					ChunkID: item.ChunkID, DocumentID: item.DocumentID, Filename: item.Filename,
					Content: item.Content, Score: item.Score, SemanticScore: item.SemanticScore,
					LexicalScore: item.LexicalScore, ChunkIndex: item.ChunkIndex, Source: item.Source,
				})
			}
			return out, nil
		},
	}
	return []tool.BaseTool{handoff, profile, rag}
}
