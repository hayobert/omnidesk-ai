// Package eventbus 基于 Outbox 模式发布领域事件。
package eventbus

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/redis/go-redis/v9"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// Publisher 将事务性 outbox 记录投递到 Redis Streams。
type Publisher struct {
	db     *gorm.DB
	redis  *redis.Client
	log    *zap.Logger
	stream string
}

type claimedEvent struct {
	EventID   uuid.UUID       `gorm:"column:event_id"`
	TenantID  uuid.UUID       `gorm:"column:event_tenant_id"`
	EventType string          `gorm:"column:event_type"`
	Payload   json.RawMessage `gorm:"column:event_payload"`
	Attempts  int             `gorm:"column:event_attempts"`
}

// NewPublisher 构造事件发布器。
func NewPublisher(db *gorm.DB, client *redis.Client, log *zap.Logger, stream string) *Publisher {
	return &Publisher{db: db, redis: client, log: log, stream: stream}
}

// Run publishes transactional outbox records to Redis Streams.
// Delivery is at-least-once: consumers must deduplicate by event_id.
func (p *Publisher) Run(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = time.Second
	}
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	p.publishBatch(ctx)
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			p.publishBatch(ctx)
		}
	}
}

func (p *Publisher) publishBatch(ctx context.Context) {
	var events []claimedEvent
	if err := p.db.WithContext(ctx).
		Raw("SELECT * FROM claim_outbox_events(?, ?)", 50, 60).
		Scan(&events).Error; err != nil {
		if !errors.Is(err, context.Canceled) {
			p.log.Error("claim outbox events failed", zap.Error(err))
		}
		return
	}

	for _, event := range events {
		values := map[string]any{
			"event_id":  event.EventID.String(),
			"tenant_id": event.TenantID.String(),
			"type":      event.EventType,
			"payload":   string(event.Payload),
		}
		err := p.redis.XAdd(ctx, &redis.XAddArgs{
			Stream: p.stream,
			MaxLen: 100000,
			Approx: true,
			Values: values,
		}).Err()
		if err != nil {
			p.log.Error("outbox event publish failed",
				zap.String("event_id", event.EventID.String()),
				zap.String("event_type", event.EventType),
				zap.Int("attempts", event.Attempts),
				zap.Error(err))
			retry := retrySeconds(event.Attempts)
			if markErr := p.db.WithContext(ctx).Exec(
				"SELECT mark_outbox_failed(?, ?, ?)",
				event.EventID, err.Error(), retry,
			).Error; markErr != nil {
				p.log.Error("mark outbox failure failed", zap.String("event_id", event.EventID.String()), zap.Error(markErr))
			}
			continue
		}

		if err := p.db.WithContext(ctx).Exec(
			"SELECT mark_outbox_published(?)", event.EventID,
		).Error; err != nil {
			// The Redis entry may already exist. The lease makes this retryable;
			// downstream consumers deduplicate by event_id.
			p.log.Error("mark outbox published failed", zap.String("event_id", event.EventID.String()), zap.Error(err))
		}
	}
}

func retrySeconds(attempt int) int {
	if attempt < 1 {
		attempt = 1
	}
	delay := 1 << min(attempt, 10)
	if delay > 3600 {
		return 3600
	}
	return delay
}
