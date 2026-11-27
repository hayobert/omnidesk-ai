// Package handler contains the handler layer for OmniDesk AI.
package handler

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/infra"

	commonhttp "github.com/hayobert/omnidesk-ai/internal/common/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/logic"
	"github.com/hayobert/omnidesk-ai/internal/model"
)

// RealtimeHandler 是 realtime 模块的 HTTP 层，负责请求解析与响应封装。
type RealtimeHandler struct{}

// NewRealtimeHandler 构造 realtime 模块的 RealtimeHandler。
func NewRealtimeHandler() *RealtimeHandler { return &RealtimeHandler{} }

func (h *RealtimeHandler) ConversationEvents(c *gin.Context) {
	in := infra.From(c.Request.Context())
	l := logic.NewRealtimeLogic(c.Request.Context())

	tenantID, err := uuid.Parse(c.GetString(tenant.ContextTenantIDKey))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodeInvalidTenant, "tenant identity is invalid", http.StatusUnauthorized, err))
		return
	}
	conversationID, err := uuid.Parse(c.Param("conversationID"))
	if err != nil {
		apperrors.AbortWithError(c, apperrors.WrapPublic(apperrors.CodeInvalidConversationId, "conversationID must be a UUID", http.StatusBadRequest, err))
		return
	}
	since := time.Now().UTC().Add(-30 * time.Second)
	if raw := c.Query("since"); raw != "" {
		if parsed, e := time.Parse(time.RFC3339Nano, raw); e == nil {
			since = parsed.UTC()
		}
	}
	var lastEventID *uuid.UUID
	if raw := commonhttp.Header(c, tenant.ContextHeaderLastEventID); raw != "" {
		if id, e := uuid.Parse(raw); e == nil {
			lastEventID = &id
		}
	}
	since = l.Since(in.DB, tenantID, conversationID, since, lastEventID)
	// Validate access before committing to the long-lived stream. Each poll uses
	// its own short tenant-scoped transaction so the stream never pins a DB tx.
	if err := l.EnsureConversation(in.DB, tenantID, conversationID); err != nil {
		apperrors.AbortWithError(c, err)
		return
	}
	flusher, ok := c.Writer.(http.Flusher)
	if !ok {
		apperrors.AbortWithError(c, apperrors.NewPublic(streamUnsupportedCode, "streaming is not supported", http.StatusInternalServerError))
		return
	}
	c.Header("Content-Type", "text/event-stream")
	c.Header("Cache-Control", "no-cache, no-transform")
	c.Header("Connection", "keep-alive")
	c.Header("X-Accel-Buffering", "no")
	c.Status(http.StatusOK)
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	heartbeat := time.NewTicker(15 * time.Second)
	defer heartbeat.Stop()
	// Close the stream before http.Server.WriteTimeout cuts the response off
	// mid-chunk; the client reconnects and resumes from Last-Event-ID.
	var streamTimer <-chan time.Time
	if lifetime := streamLifetime(in.Config.WriteTimeout); lifetime > 0 {
		timer := time.NewTimer(lifetime)
		defer timer.Stop()
		streamTimer = timer.C
	}
	for {
		select {
		case <-c.Request.Context().Done():
			return
		case <-streamTimer:
			return
		case <-heartbeat.C:
			_, _ = fmt.Fprint(c.Writer, ": keep-alive\n\n")
			flusher.Flush()
		case <-ticker.C:
			rows, err := l.Events(in.DB, tenantID, conversationID, since)
			if err != nil {
				payload, _ := json.Marshal(newStreamErrorResponse(contract.RealtimeStreamError{Code: streamQueryFailedCode, TraceID: c.GetString(tenant.ContextRequestIDKey)}))
				_, _ = fmt.Fprintf(c.Writer, "event: error\ndata: %s\n\n", payload)
				flusher.Flush()
				return
			}
			for _, row := range rows {
				payload, _ := json.Marshal(newStreamEventResponse(row, c.GetString(tenant.ContextRequestIDKey)))
				_, _ = fmt.Fprintf(c.Writer, "id: %s\nevent: %s\ndata: %s\n\n", row.ID, row.EventType, payload)
				flusher.Flush()
				since = row.CreatedAt
			}
		}
	}
}

const lastEventIDHeader = "Last-Event-ID"

// streamLifetime returns how long an SSE response may stay open before the
// handler closes it cleanly. It leaves headroom for http.Server.WriteTimeout
// so browsers never see ERR_INCOMPLETE_CHUNKED_ENCODING. Zero means no limit.
func streamLifetime(writeTimeout time.Duration) time.Duration {
	if writeTimeout <= 0 {
		return 0
	}
	lifetime := writeTimeout - 5*time.Second
	if lifetime < time.Second {
		lifetime = writeTimeout / 2
	}
	if lifetime < 500*time.Millisecond {
		return 0
	}
	return lifetime
}

// 历史 SSE 错误码，在 internal/common/errors/code*.go 中尚无常量。
const (
	streamUnsupportedCode = "STREAM_UNSUPPORTED"
	streamQueryFailedCode = "STREAM_QUERY_FAILED"
)

func newStreamEventResponse(row model.ConversationEventModel, traceID string) contract.StreamEventResponse {
	return contract.StreamEventResponse{
		ID:             row.ID,
		ConversationID: row.ConversationID,
		ActorType:      row.ActorType,
		ActorID:        row.ActorID,
		EventType:      row.EventType,
		Payload:        row.Payload,
		CreatedAt:      row.CreatedAt,
		TraceID:        traceID,
	}
}

func newStreamErrorResponse(view contract.RealtimeStreamError) contract.StreamErrorResponse {
	return contract.StreamErrorResponse{Code: view.Code, TraceID: view.TraceID}
}
