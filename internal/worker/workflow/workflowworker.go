// Package workflow 实现工作流执行 worker。
package workflow

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/common/workerid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// workflowSnapshot 保留原有 JSONB 字段名，保证运行快照格式不变。
type workflowSnapshot struct {
	Name        string          `json:"name"`
	Version     int             `json:"version"`
	TriggerType string          `json:"trigger_type"`
	Conditions  json.RawMessage `json:"conditions"`
	Actions     json.RawMessage `json:"actions"`
}

// Worker 消费工作流运行任务并执行流程步骤。
type Worker struct {
	db                      *gorm.DB
	repo                    *repo.WorkflowRepo
	redis                   *redis.Client
	log                     *zap.Logger
	stream, group, consumer string
	block, claimIdle        time.Duration
	maxAttempts             int
}

// NewWorker 构造工作流 worker。
func NewWorker(repo *repo.WorkflowRepo, db *gorm.DB, client *redis.Client, log *zap.Logger, stream string) *Worker {
	return &Worker{
		db: db, repo: repo, redis: client, log: log, stream: stream,
		group: "omnidesk-workflows", consumer: workerid.ConsumerName("workflow"),
		block: 3 * time.Second, claimIdle: 120 * time.Second, maxAttempts: 5,
	}
}

func (w *Worker) Run(ctx context.Context) {
	if w.stream == "" {
		w.stream = "omnidesk:events"
	}
	w.log.Info("workflow worker started", zap.String("stream", w.stream), zap.String("group", w.group))
	for ctx.Err() == nil {
		if err := w.ensureGroup(ctx); err != nil {
			w.log.Error("workflow consumer group init failed", zap.Error(err))
			sleep(ctx, 2*time.Second)
			continue
		}
		if run, err := w.runOne(ctx); err != nil {
			w.log.Error("workflow run execution failed", zap.Error(err))
		} else if run {
			continue
		}
		pending, _, err := w.redis.XAutoClaim(ctx, &redis.XAutoClaimArgs{Stream: w.stream, Group: w.group, Consumer: w.consumer, MinIdle: w.claimIdle, Start: "0-0", Count: 10}).Result()
		if err == nil {
			for _, m := range pending {
				w.handleStream(ctx, m)
			}
		}
		streams, err := w.redis.XReadGroup(ctx, &redis.XReadGroupArgs{Group: w.group, Consumer: w.consumer, Streams: []string{w.stream, ">"}, Count: 20, Block: w.block}).Result()
		if err != nil {
			if !errors.Is(err, redis.Nil) && !errors.Is(err, context.Canceled) {
				w.log.Warn("workflow stream read failed", zap.Error(err))
			}
			continue
		}
		for _, s := range streams {
			for _, m := range s.Messages {
				w.handleStream(ctx, m)
			}
		}
	}
	w.log.Info("workflow worker stopped")
}

func (w *Worker) ensureGroup(ctx context.Context) error {
	// 从 0 开始消费历史事件；BUSYGROUP 时保留现有游标，workflow_runs 唯一约束保证重放幂等。
	err := w.redis.XGroupCreateMkStream(ctx, w.stream, w.group, "0").Err()
	if err != nil && !strings.Contains(err.Error(), "BUSYGROUP") {
		return err
	}
	return nil
}

func (w *Worker) handleStream(ctx context.Context, m redis.XMessage) {
	typ := redisString(m.Values["type"])
	if !logic.SupportedTrigger(typ) {
		_ = w.redis.XAck(ctx, w.stream, w.group, m.ID).Err()
		return
	}
	eventID, err := uuid.Parse(redisString(m.Values["event_id"]))
	if err != nil {
		w.log.Warn("workflow event has invalid id")
		_ = w.redis.XAck(ctx, w.stream, w.group, m.ID).Err()
		return
	}
	tenantID, err := uuid.Parse(redisString(m.Values["tenant_id"]))
	if err != nil {
		_ = w.redis.XAck(ctx, w.stream, w.group, m.ID).Err()
		return
	}
	raw := redisString(m.Values["payload"])
	var payload map[string]any
	if err := json.Unmarshal([]byte(raw), &payload); err != nil {
		w.log.Warn("workflow event payload invalid", zap.Error(err))
		_ = w.redis.XAck(ctx, w.stream, w.group, m.ID).Err()
		return
	}
	if err := w.enqueueForEvent(ctx, eventID, tenantID, typ, payload); err != nil {
		w.log.Error("workflow event enqueue failed", zap.Error(err))
		return
	}
	_ = w.redis.XAck(ctx, w.stream, w.group, m.ID).Err()
}

func redisString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []byte:
		return string(x)
	default:
		return fmt.Sprint(v)
	}
}

func (w *Worker) enqueueForEvent(ctx context.Context, eventID, tenantID uuid.UUID, typ string, payload map[string]any) error {
	return w.repo.WithTenant(ctx, w.db, tenantID, func(tx *gorm.DB) error {
		defs, err := w.repo.FindActiveDefinitions(ctx, tx, tenantID, typ)
		if err != nil {
			return err
		}
		rawPayload, err := json.Marshal(payload)
		if err != nil {
			return err
		}
		for _, d := range defs {
			snap, _ := json.Marshal(workflowSnapshot{Name: d.Name, Version: d.Version, TriggerType: d.TriggerType, Conditions: d.Conditions, Actions: d.Actions})
			run := model.WorkflowRunModel{
				ID: uuid.New(), TenantID: tenantID, WorkflowID: d.ID, WorkflowVersion: d.Version,
				EventID: eventID, EventType: typ, Status: "queued", TriggerPayload: rawPayload,
				DefinitionSnapshot: snap, Result: json.RawMessage(`{}`),
				AvailableAt: time.Now().UTC(), CreatedAt: time.Now().UTC(), UpdatedAt: time.Now().UTC(),
			}
			if err := w.repo.CreateRun(ctx, tx, run); err != nil {
				return err
			}
		}
		return nil
	})
}

func (w *Worker) runOne(ctx context.Context) (bool, error) {
	job, err := w.repo.ClaimRun(ctx, w.db)
	if err != nil {
		return false, err
	}
	if job.ID == uuid.Nil {
		return false, nil
	}
	err = w.executeRun(ctx, job)
	if err != nil {
		delay := 5 * time.Second
		updateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		markErr := w.repo.WithTenant(updateCtx, w.db, job.TenantID, func(tx *gorm.DB) error {
			run, e := w.repo.FindRunByID(updateCtx, tx, job.ID)
			if e != nil {
				return e
			}
			if run == nil {
				return gorm.ErrRecordNotFound
			}
			status := "queued"
			var completed any
			if run.Attempts >= w.maxAttempts {
				status = "failed"
				now := time.Now().UTC()
				completed = now
			}
			return w.repo.UpdateRun(updateCtx, tx, run, map[string]any{
				"status": status, "last_error": safeError(err.Error()),
				"available_at": time.Now().UTC().Add(delay), "locked_at": nil,
				"completed_at": completed, "updated_at": time.Now().UTC(),
			})
		})
		return true, errors.Join(err, markErr)
	}
	return true, nil
}

func (w *Worker) executeRun(ctx context.Context, job contract.WorkflowClaimedRun) error {
	return w.repo.WithTenant(ctx, w.db, job.TenantID, func(tx *gorm.DB) error {
		run, err := w.repo.LoadRunLocked(ctx, tx, job.TenantID, job.ID)
		if err != nil {
			return err
		}
		if run == nil {
			return gorm.ErrRecordNotFound
		}
		if run.Status == "succeeded" || run.Status == "skipped" || run.Status == "failed" {
			return nil
		}
		var snap workflowSnapshot
		if err := json.Unmarshal(run.DefinitionSnapshot, &snap); err != nil {
			return err
		}
		conditions, err := logic.UnmarshalConditions(snap.Conditions)
		if err != nil {
			return err
		}
		actions, err := logic.UnmarshalActions(snap.Actions)
		if err != nil {
			return err
		}
		contextMap, err := w.loadEventContext(ctx, tx, job.TenantID, run.EventType, run.TriggerPayload)
		if err != nil {
			return err
		}
		matched, reason := logic.EvaluateConditions(conditions, contextMap)
		now := time.Now().UTC()
		if !matched {
			result, _ := json.Marshal(map[string]any{"matched": false, "reason": reason})
			return w.repo.UpdateRun(ctx, tx, run, map[string]any{"status": "skipped", "result": result, "completed_at": now, "locked_at": nil, "updated_at": now})
		}
		results := make([]map[string]any, 0, len(actions))
		for i, a := range actions {
			existing, e := w.repo.FindStep(ctx, tx, job.TenantID, run.ID, i)
			if e != nil {
				return e
			}
			if existing != nil && existing.Status == "succeeded" {
				results = append(results, map[string]any{"step": i, "type": a.Type, "status": "succeeded", "output": json.RawMessage(existing.Output)})
				continue
			}
			cfg := map[string]any{}
			if err := json.Unmarshal(a.Config, &cfg); err != nil {
				return err
			}
			output, err := w.executeAction(ctx, tx, job.TenantID, convContextID(contextMap), a.Type, cfg)
			if err != nil {
				return fmt.Errorf("step %d (%s): %w", i+1, a.Type, err)
			}
			inRaw, _ := json.Marshal(cfg)
			outRaw, _ := json.Marshal(output)
			step := model.WorkflowRunStepModel{
				ID: uuid.New(), TenantID: job.TenantID, WorkflowRunID: run.ID, StepOrder: i,
				ActionType: a.Type, Status: "succeeded", Input: inRaw, Output: outRaw,
				StartedAt: now, CompletedAt: time.Now().UTC(),
			}
			if existing != nil {
				if err := w.repo.UpdateStep(ctx, tx, existing, map[string]any{"status": "succeeded", "input": inRaw, "output": outRaw, "error_message": nil, "completed_at": step.CompletedAt}); err != nil {
					return err
				}
			} else if err := w.repo.CreateStep(ctx, tx, step); err != nil {
				return err
			}
			results = append(results, map[string]any{"step": i, "type": a.Type, "status": "succeeded", "output": output})
		}
		result, _ := json.Marshal(map[string]any{"matched": true, "steps": results})
		return w.repo.UpdateRun(ctx, tx, run, map[string]any{"status": "succeeded", "result": result, "last_error": nil, "completed_at": time.Now().UTC(), "locked_at": nil, "updated_at": time.Now().UTC()})
	})
}

func (w *Worker) loadEventContext(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, eventType string, raw json.RawMessage) (map[string]any, error) {
	var payload map[string]any
	if err := json.Unmarshal(raw, &payload); err != nil {
		return nil, err
	}
	ctxMap := map[string]any{
		"event":        map[string]any{"type": eventType, "payload": payload},
		"conversation": map[string]any{}, "customer": map[string]any{},
		"channel": map[string]any{}, "message": map[string]any{},
	}
	convID, err := uuid.Parse(fmt.Sprint(payload["conversation_id"]))
	if err != nil {
		return ctxMap, nil
	}
	row, err := w.repo.LoadConversationContext(ctx, tx, tenantID, convID)
	if err != nil {
		return nil, err
	}
	ctxMap["conversation"] = map[string]any{
		"id": row.ID.String(), "status": row.Status, "priority": row.Priority,
		"handling_mode": row.HandlingMode, "assigned_user_id": uuidString(row.AssignedUserID),
	}
	email, _ := w.repo.LoadCustomerEmail(ctx, tx, tenantID, row.CustomerID)
	ctxMap["customer"] = map[string]any{"email": stringPtr(email), "id": row.CustomerID.String()}
	channelType, _ := w.repo.LoadChannelType(ctx, tx, tenantID, row.ChannelID)
	ctxMap["channel"] = map[string]any{"type": channelType, "id": row.ChannelID.String()}
	if messageID, parseErr := uuid.Parse(fmt.Sprint(payload["message_id"])); parseErr == nil {
		message, _ := w.repo.LoadMessageContext(ctx, tx, tenantID, messageID, convID)
		if message != nil {
			ctxMap["message"] = map[string]any{"content": message.Content, "sender_type": message.SenderType}
		}
	}
	return ctxMap, nil
}

func uuidString(v *uuid.UUID) any {
	if v == nil {
		return nil
	}
	return v.String()
}

func stringPtr(v *string) any {
	if v == nil {
		return nil
	}
	return *v
}

func convContextID(ctx map[string]any) uuid.UUID {
	conv, ok := ctx["conversation"].(map[string]any)
	if !ok {
		return uuid.Nil
	}
	id, _ := uuid.Parse(fmt.Sprint(conv["id"]))
	return id
}

func (w *Worker) executeAction(ctx context.Context, tx *gorm.DB, tenantID, convID uuid.UUID, kind string, cfg map[string]any) (map[string]any, error) {
	if convID == uuid.Nil {
		return nil, errors.New("event has no conversation context")
	}
	now := time.Now().UTC()
	switch kind {
	case "set_priority":
		n, _ := logic.Number(cfg["priority"])
		res, err := w.repo.UpdateConversation(ctx, tx, tenantID, convID, map[string]any{"priority": int(n), "updated_at": now, "version": gorm.Expr("version+1")})
		if err != nil {
			return nil, err
		}
		if res != 1 {
			return nil, errors.New("conversation not found")
		}
		return map[string]any{"priority": int(n)}, nil
	case "set_status":
		status := logic.StringValue(cfg["status"])
		updates := map[string]any{"status": status, "updated_at": now, "version": gorm.Expr("version+1")}
		if status == "closed" {
			updates["closed_at"] = now
		} else {
			updates["closed_at"] = nil
		}
		res, err := w.repo.UpdateConversation(ctx, tx, tenantID, convID, updates)
		if err != nil {
			return nil, err
		}
		if res != 1 {
			return nil, errors.New("conversation not found")
		}
		return map[string]any{"status": status}, nil
	case "set_handling_mode":
		mode := logic.StringValue(cfg["mode"])
		res, err := w.repo.UpdateConversation(ctx, tx, tenantID, convID, map[string]any{"handling_mode": mode, "updated_at": now, "version": gorm.Expr("version+1")})
		if err != nil {
			return nil, err
		}
		if res != 1 {
			return nil, errors.New("conversation not found")
		}
		return map[string]any{"mode": mode}, nil
	case "assign_to_team":
		teamID, err := uuid.Parse(logic.StringValue(cfg["team_id"]))
		if err != nil {
			return nil, errors.New("invalid team_id")
		}
		count, err := w.repo.CountSupportTeam(ctx, tx, tenantID, teamID)
		if err != nil {
			return nil, err
		}
		if count == 0 {
			return nil, errors.New("support team not found")
		}
		if _, err := w.repo.UpdateConversation(ctx, tx, tenantID, convID, map[string]any{"team_id": teamID, "updated_at": now, "version": gorm.Expr("version+1")}); err != nil {
			return nil, err
		}
		return map[string]any{"team_id": teamID.String()}, nil
	case "auto_assign":
		conversationStatus, err := w.repo.SelectConversationStatus(ctx, tx, tenantID, convID)
		if err != nil {
			return nil, err
		}
		if conversationStatus == "closed" {
			return nil, errors.New("closed conversation cannot be auto-assigned")
		}
		teamID := uuid.Nil
		if raw := logic.StringValue(cfg["team_id"]); raw != "" {
			parsedTeamID, parseErr := uuid.Parse(raw)
			if parseErr != nil {
				return nil, errors.New("invalid team_id")
			}
			teamID = parsedTeamID
		}
		if teamID != uuid.Nil {
			teamCount, err := w.repo.CountSupportTeam(ctx, tx, tenantID, teamID)
			if err != nil {
				return nil, err
			}
			if teamCount == 0 {
				return nil, errors.New("support team not found")
			}
		}
		var teamArg any
		if teamID != uuid.Nil {
			teamArg = teamID
		}
		picked, err := w.repo.PickAvailableAgent(ctx, tx, tenantID, teamArg)
		if err != nil {
			return nil, err
		}
		if picked.ID == uuid.Nil {
			return nil, errors.New("no available agent has capacity")
		}
		if err := w.repo.CloseAssignments(ctx, tx, now, tenantID, convID); err != nil {
			return nil, err
		}
		if err := w.repo.InsertAssignment(ctx, tx, uuid.New(), tenantID, convID, picked.ID, now); err != nil {
			return nil, err
		}
		updates := map[string]any{"assigned_user_id": picked.ID, "handling_mode": "human", "updated_at": now, "version": gorm.Expr("version+1")}
		if teamID != uuid.Nil {
			updates["team_id"] = teamID
		}
		if _, err := w.repo.UpdateConversation(ctx, tx, tenantID, convID, updates); err != nil {
			return nil, err
		}
		return map[string]any{"agent_id": picked.ID.String()}, nil
	case "add_customer_tag":
		tagID, err := uuid.Parse(logic.StringValue(cfg["tag_id"]))
		if err != nil {
			return nil, errors.New("invalid tag_id")
		}
		customerID, err := w.repo.SelectConversationCustomerID(ctx, tx, tenantID, convID)
		if err != nil {
			return nil, err
		}
		if customerID == uuid.Nil {
			return nil, errors.New("conversation customer not found")
		}
		rows, err := w.repo.InsertCustomerTagRelation(ctx, tx, uuid.New(), tenantID, customerID, tagID, now)
		if err != nil {
			return nil, err
		}
		if rows == 0 {
			count, err := w.repo.CountCustomerTag(ctx, tx, tenantID, tagID)
			if err != nil {
				return nil, err
			}
			if count == 0 {
				return nil, errors.New("customer tag not found")
			}
		}
		return map[string]any{"tag_id": tagID.String(), "customer_id": customerID.String()}, nil
	case "set_customer_lifecycle":
		stage := logic.StringValue(cfg["stage"])
		if stage != "new" && stage != "active" && stage != "at_risk" && stage != "dormant" && stage != "churned" {
			return nil, errors.New("invalid customer lifecycle stage")
		}
		customerID, err := w.repo.SelectConversationCustomerID(ctx, tx, tenantID, convID)
		if err != nil {
			return nil, err
		}
		if customerID == uuid.Nil {
			return nil, errors.New("conversation customer not found")
		}
		current, err := w.repo.SelectCustomerLifecycleStage(ctx, tx, tenantID, customerID)
		if err != nil {
			return nil, err
		}
		if current == "" {
			return nil, errors.New("customer not found")
		}
		if current != stage {
			now := time.Now().UTC()
			if err := w.repo.UpdateCustomerLifecycle(ctx, tx, tenantID, customerID, stage, now); err != nil {
				return nil, err
			}
			if err := w.repo.InsertLifecycleEvent(ctx, tx, uuid.New(), tenantID, customerID, current, stage, now); err != nil {
				return nil, err
			}
			title := "自动化更新客户阶段：" + current + " → " + stage
			if err := w.repo.InsertTimelineEvent(ctx, tx, uuid.New(), tenantID, customerID, title, current, stage, now); err != nil {
				return nil, err
			}
		}
		return map[string]any{"customer_id": customerID.String(), "lifecycle_stage": stage}, nil
	}
	return nil, fmt.Errorf("unsupported action %s", kind)
}

func safeError(s string) string {
	s = strings.TrimSpace(s)
	if len(s) > 1000 {
		s = s[:1000]
	}
	return s
}

func sleep(ctx context.Context, d time.Duration) {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
	case <-t.C:
	}
}
