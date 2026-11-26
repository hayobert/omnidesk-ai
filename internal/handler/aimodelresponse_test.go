package handler

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/hayobert/omnidesk-ai/internal/contract"
)

// TestModelConfigItemResponseJSONFields 确保模型列表接口使用前端约定的 snake_case 字段名，
// 否则 AI 模型配置页会把模型名显示为空、凭据显示为“未配置”。
func TestModelConfigItemResponseJSONFields(t *testing.T) {
	out := newModelConfigItemResponses([]contract.AIModelConfigItem{{
		ID:               uuid.New(),
		Provider:         "openai-compatible",
		ModelName:        "agnes-3.0-flash",
		Purpose:          "chat",
		Status:           "active",
		IsDefault:        true,
		APIKeyConfigured: true,
	}})
	raw, err := json.Marshal(out)
	if err != nil {
		t.Fatalf("marshal model config response: %v", err)
	}
	text := string(raw)
	for _, key := range []string{`"model_name"`, `"api_key_configured"`, `"is_default"`, `"provider"`, `"purpose"`, `"status"`, `"id"`} {
		if !strings.Contains(text, key) {
			t.Fatalf("response missing %s: %s", key, text)
		}
	}
	if strings.Contains(text, `"ModelName"`) || strings.Contains(text, `"APIKeyConfigured"`) {
		t.Fatalf("response still uses Go field names: %s", text)
	}
}
