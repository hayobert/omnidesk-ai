package workflow

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestRedisString(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "string", value: "ticket.created", want: "ticket.created"},
		{name: "bytes", value: []byte("tenant-1"), want: "tenant-1"},
		{name: "integer", value: 3, want: "3"},
		{name: "nil", value: nil, want: "<nil>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := redisString(tt.value); got != tt.want {
				t.Fatalf("redisString(%v) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestUUIDString(t *testing.T) {
	id := uuid.New()
	tests := []struct {
		name  string
		value *uuid.UUID
		want  any
	}{
		{name: "nil", value: nil, want: nil},
		{name: "uuid", value: &id, want: id.String()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := uuidString(tt.value); got != tt.want {
				t.Fatalf("uuidString() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStringPtr(t *testing.T) {
	tests := []struct {
		name  string
		value *string
		want  any
	}{
		{name: "nil", value: nil, want: nil},
		{name: "value", value: func() *string { s := "active"; return &s }(), want: "active"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := stringPtr(tt.value); got != tt.want {
				t.Fatalf("stringPtr() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestConvContextID(t *testing.T) {
	convID := uuid.New()
	tests := []struct {
		name    string
		context map[string]any
		want    uuid.UUID
	}{
		{name: "missing context", context: nil, want: uuid.Nil},
		{name: "conversation is not a map", context: map[string]any{"conversation": "bad"}, want: uuid.Nil},
		{name: "invalid id", context: map[string]any{"conversation": map[string]any{"id": "not-a-uuid"}}, want: uuid.Nil},
		{name: "valid id", context: map[string]any{"conversation": map[string]any{"id": convID.String()}}, want: convID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := convContextID(tt.context); got != tt.want {
				t.Fatalf("convContextID() = %s, want %s", got, tt.want)
			}
		})
	}
}

func TestSafeError(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "empty", raw: "", want: ""},
		{name: "trims spaces", raw: "  run failed  ", want: "run failed"},
		{name: "short text unchanged", raw: "step 1 failed", want: "step 1 failed"},
		{name: "truncates long text", raw: strings.Repeat("x", 1200), want: strings.Repeat("x", 1000)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := safeError(tt.raw); got != tt.want {
				t.Fatalf("safeError() length = %d, want %d", len(got), len(tt.want))
			}
		})
	}
}

func TestWorkflowSnapshotRoundTrip(t *testing.T) {
	snap := workflowSnapshot{
		Name:        "auto assign",
		Version:     2,
		TriggerType: "ticket.created",
		Conditions:  json.RawMessage(`{"all":[{"field":"priority","op":"gte","value":3}]}`),
		Actions:     json.RawMessage(`[{"type":"set_status","config":{"status":"open"}}]`),
	}
	raw, err := json.Marshal(snap)
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}
	var decoded workflowSnapshot
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v", err)
	}
	tests := []struct {
		name string
		got  any
		want any
	}{
		{name: "name", got: decoded.Name, want: snap.Name},
		{name: "version", got: decoded.Version, want: snap.Version},
		{name: "trigger type", got: decoded.TriggerType, want: snap.TriggerType},
		{name: "conditions", got: string(decoded.Conditions), want: string(snap.Conditions)},
		{name: "actions", got: string(decoded.Actions), want: string(snap.Actions)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %v, want %v", tt.got, tt.want)
			}
		})
	}
}

func TestExecuteActionRequiresConversation(t *testing.T) {
	tests := []struct {
		name string
		kind string
	}{
		{name: "set priority", kind: "set_priority"},
		{name: "set status", kind: "set_status"},
		{name: "unknown action", kind: "unknown"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &Worker{}
			got, err := w.executeAction(context.Background(), nil, uuid.New(), uuid.Nil, tt.kind, map[string]any{})
			if err == nil || err.Error() != "event has no conversation context" {
				t.Fatalf("executeAction() error = %v, want missing conversation error", err)
			}
			if got != nil {
				t.Fatalf("executeAction() = %v, want nil output", got)
			}
		})
	}
}

func TestSleepHonorsCancelledContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		sleep(ctx, time.Hour)
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("sleep did not return after context cancellation")
	}
}
