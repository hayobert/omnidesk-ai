package ai

import (
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/model"
)

func TestRedisValue(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "string", value: "message.received", want: "message.received"},
		{name: "bytes", value: []byte("tenant-1"), want: "tenant-1"},
		{name: "integer", value: 42, want: "42"},
		{name: "boolean", value: true, want: "true"},
		{name: "nil", value: nil, want: "<nil>"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := redisValue(tt.value); got != tt.want {
				t.Fatalf("redisValue(%v) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

func TestPermanent(t *testing.T) {
	cause := errors.New("record not found")
	tests := []struct {
		name string
		err  error
		wrap bool
	}{
		{name: "nil stays nil", err: nil},
		{name: "wraps error", err: cause, wrap: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := permanent(tt.err)
			if !tt.wrap {
				if got != nil {
					t.Fatalf("permanent(nil) = %v, want nil", got)
				}
				return
			}
			var terminal permanentAIError
			if !errors.As(got, &terminal) {
				t.Fatalf("error %v is not a permanentAIError", got)
			}
			if !errors.Is(got, cause) {
				t.Fatalf("error %v does not unwrap to cause", got)
			}
			if got.Error() != cause.Error() {
				t.Fatalf("Error() = %q, want %q", got.Error(), cause.Error())
			}
		})
	}
}

func TestMustParseEncryptionKey(t *testing.T) {
	rawKey := strings.Repeat("a", 32)
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "raw bytes", raw: rawKey, want: rawKey},
		{name: "hex", raw: hex.EncodeToString([]byte(rawKey)), want: rawKey},
		{name: "base64", raw: base64.StdEncoding.EncodeToString([]byte(rawKey)), want: rawKey},
		{name: "invalid returns nil", raw: "too-short", want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string(mustParseEncryptionKey(tt.raw))
			if got != tt.want {
				t.Fatalf("key = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestInboundEventJSON(t *testing.T) {
	messageID := uuid.New()
	conversationID := uuid.New()
	customerID := uuid.New()
	channelID := uuid.New()
	tests := []struct {
		name        string
		raw         string
		wantErr     bool
		wantMessage uuid.UUID
		wantConv    uuid.UUID
		wantType    string
	}{
		{
			name:        "full payload",
			raw:         `{"message_id":"` + messageID.String() + `","conversation_id":"` + conversationID.String() + `","customer_id":"` + customerID.String() + `","channel_id":"` + channelID.String() + `","channel_type":"whatsapp"}`,
			wantMessage: messageID, wantConv: conversationID, wantType: "whatsapp",
		},
		{
			name:     "missing ids stay nil",
			raw:      `{"channel_type":"telegram"}`,
			wantType: "telegram",
		},
		{
			name:    "invalid json",
			raw:     `{"message_id":`,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var event inboundEvent
			err := json.Unmarshal([]byte(tt.raw), &event)
			if (err != nil) != tt.wantErr {
				t.Fatalf("json.Unmarshal error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if event.MessageID != tt.wantMessage || event.ConversationID != tt.wantConv {
				t.Fatalf("ids = (%s, %s), want (%s, %s)", event.MessageID, event.ConversationID, tt.wantMessage, tt.wantConv)
			}
			if event.ChannelType != tt.wantType {
				t.Fatalf("channel_type = %q, want %q", event.ChannelType, tt.wantType)
			}
		})
	}
}

func TestAIToolInfo(t *testing.T) {
	tests := []struct {
		name        string
		description string
		params      bool
	}{
		{name: "with params", description: "hand off", params: true},
		{name: "without params", description: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tool := &aiTool{
				name:        "test_tool",
				description: tt.description,
			}
			if tt.params {
				tool.params = schema.NewParamsOneOfByParams(map[string]*schema.ParameterInfo{})
			}
			info, err := tool.Info(t.Context())
			if err != nil {
				t.Fatalf("Info() error = %v", err)
			}
			if info == nil || info.Name != "test_tool" || info.Desc != tt.description {
				t.Fatalf("Info() = %+v, want name=test_tool desc=%q", info, tt.description)
			}
			if info.ParamsOneOf == nil {
				t.Fatal("Info() returned nil params")
			}
		})
	}
}

func TestBuildTools(t *testing.T) {
	tenantID := uuid.New()
	runID := uuid.New()
	customerID := uuid.New()
	conversationID := uuid.New()
	w := &Worker{}
	tools := w.buildTools(t.Context(), tenantID, inboundEvent{ConversationID: conversationID}, runInput{
		run:          model.AIRunModel{ID: runID},
		conversation: model.ConversationModel{CustomerID: customerID},
	})

	wantNames := []string{toolHandoffToHuman, toolLookupCustomerProfile, toolSearchKnowledgeBase}
	if len(tools) != len(wantNames) {
		t.Fatalf("buildTools returned %d tools, want %d", len(tools), len(wantNames))
	}
	for i, wantName := range wantNames {
		t.Run(wantName, func(t *testing.T) {
			typed, ok := tools[i].(*aiTool)
			if !ok {
				t.Fatalf("tool %d has type %T, want *aiTool", i, tools[i])
			}
			if typed.name != wantName || typed.tenantID != tenantID || typed.runID != runID {
				t.Fatalf("tool fields = (%s, %s, %s), want (%s, %s, %s)", typed.name, typed.tenantID, typed.runID, wantName, tenantID, runID)
			}
			if typed.execute == nil {
				t.Fatal("tool has no execute function")
			}
			info, err := tools[i].Info(t.Context())
			if err != nil {
				t.Fatalf("Info() error = %v", err)
			}
			if info.Name != wantName || info.Desc == "" {
				t.Fatalf("Info() = %+v, want name %s and non-empty description", info, wantName)
			}
		})
	}
}

func TestDefaultCustomerSupportPrompt(t *testing.T) {
	if !strings.Contains(defaultCustomerSupportPrompt, toolHandoffToHuman) {
		t.Fatal("default prompt does not mention handoff tool")
	}
	if !strings.Contains(defaultCustomerSupportPrompt, toolLookupCustomerProfile) {
		t.Fatal("default prompt does not mention customer profile tool")
	}
}
