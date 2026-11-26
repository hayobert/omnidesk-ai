// Package ai provides reusable AI infrastructure capabilities.
package ai

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/cloudwego/eino-ext/components/model/openai"
	einomodel "github.com/cloudwego/eino/components/model"
)

// ModelConfig is the infrastructure-facing model configuration required by providers.
type ModelConfig struct {
	Provider  string
	ModelName string
	BaseURL   *string
	Options   json.RawMessage
}

// ModelOptions contains normalized runtime options for an AI model.
type ModelOptions struct {
	Temperature         *float32
	MaxCompletionTokens *int
	TimeoutSeconds      int
	MaxHistoryMessages  int
	MaxIterations       int
}

// modelOptionsJSON 仅用于解析配置 JSON；对外使用无 tag 的 ModelOptions。
type modelOptionsJSON struct {
	Temperature         *float32 `json:"temperature"`
	MaxCompletionTokens *int     `json:"max_completion_tokens"`
	TimeoutSeconds      int      `json:"timeout_seconds"`
	MaxHistoryMessages  int      `json:"max_history_messages"`
	MaxIterations       int      `json:"max_iterations"`
}

// ParseModelOptions 解析并校验模型配置 JSON，返回归一化后的模型选项。
func ParseModelOptions(raw json.RawMessage) (ModelOptions, error) {
	var options ModelOptions
	var parsed modelOptionsJSON
	if len(raw) > 0 {
		trimmed := strings.TrimSpace(string(raw))
		if trimmed != "" && !strings.HasPrefix(trimmed, "{") {
			return options, errors.New("model config must be a JSON object")
		}
		if err := json.Unmarshal(raw, &parsed); err != nil {
			return options, fmt.Errorf("model config must be a JSON object: %w", err)
		}
	}
	if parsed.Temperature != nil && (*parsed.Temperature < 0 || *parsed.Temperature > 2) {
		return options, errors.New("temperature must be between 0 and 2")
	}
	if parsed.MaxCompletionTokens != nil && (*parsed.MaxCompletionTokens < 1 || *parsed.MaxCompletionTokens > 32768) {
		return options, errors.New("max_completion_tokens must be between 1 and 32768")
	}
	if parsed.TimeoutSeconds == 0 {
		parsed.TimeoutSeconds = 60
	}
	if parsed.TimeoutSeconds < 5 || parsed.TimeoutSeconds > 300 {
		return options, errors.New("timeout_seconds must be between 5 and 300")
	}
	if parsed.MaxHistoryMessages == 0 {
		parsed.MaxHistoryMessages = 20
	}
	if parsed.MaxHistoryMessages < 2 || parsed.MaxHistoryMessages > 100 {
		return options, errors.New("max_history_messages must be between 2 and 100")
	}
	if parsed.MaxIterations == 0 {
		parsed.MaxIterations = 6
	}
	if parsed.MaxIterations < 1 || parsed.MaxIterations > 12 {
		return options, errors.New("max_iterations must be between 1 and 12")
	}
	return ModelOptions{
		Temperature:         parsed.Temperature,
		MaxCompletionTokens: parsed.MaxCompletionTokens,
		TimeoutSeconds:      parsed.TimeoutSeconds,
		MaxHistoryMessages:  parsed.MaxHistoryMessages,
		MaxIterations:       parsed.MaxIterations,
	}, nil
}

// MarshalModelOptions 使用与历史配置一致的 JSON 键名序列化模型参数。
func MarshalModelOptions(options ModelOptions) ([]byte, error) {
	return json.Marshal(modelOptionsJSON{
		Temperature:         options.Temperature,
		MaxCompletionTokens: options.MaxCompletionTokens,
		TimeoutSeconds:      options.TimeoutSeconds,
		MaxHistoryMessages:  options.MaxHistoryMessages,
		MaxIterations:       options.MaxIterations,
	})
}

// NormalizeProvider 归一化模型供应商名称并补全默认 API 地址。
func NormalizeProvider(provider, baseURL string) (string, string, error) {
	provider = strings.ToLower(strings.TrimSpace(provider))
	baseURL = strings.TrimSpace(baseURL)
	defaults := map[string]string{
		"deepseek":   "https://api.deepseek.com/v1",
		"qwen":       "https://dashscope.aliyuncs.com/compatible-mode/v1",
		"moonshot":   "https://api.moonshot.cn/v1",
		"openrouter": "https://openrouter.ai/api/v1",
		"cohere":     "https://api.cohere.com/v2",
		"sensenova":  "https://token.sensenova.cn/v1",
	}
	switch provider {
	case "sensenova":
		provider = "openai-compatible"
		if baseURL == "" {
			baseURL = defaults["sensenova"]
		}
	case "openai":
		if baseURL == "" {
			baseURL = "https://api.openai.com/v1"
		}
	case "openai-compatible", "openai_compatible":
		provider = "openai-compatible"
		if baseURL == "" {
			return "", "", errors.New("base_url is required for openai-compatible providers")
		}
	case "deepseek", "qwen", "moonshot", "openrouter", "cohere":
		if baseURL == "" {
			baseURL = defaults[provider]
		}
	case "ollama":
		if baseURL == "" {
			return "", "", errors.New("base_url is required for Ollama; use the Docker-reachable host URL")
		}
	default:
		return "", "", fmt.Errorf("unsupported provider %q", provider)
	}
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.User != nil || u.Fragment != "" {
		return "", "", errors.New("base_url must be a valid http or https endpoint")
	}
	if u.Scheme == "http" && !strings.EqualFold(u.Hostname(), "localhost") && !strings.EqualFold(u.Hostname(), "127.0.0.1") {
		if provider != "ollama" && provider != "openai-compatible" {
			return "", "", errors.New("non-local provider base_url must use HTTPS")
		}
	}
	return provider, strings.TrimRight(baseURL, "/"), nil
}

// NewChatModel 按模型配置构造带工具调用能力的聊天模型。
func NewChatModel(ctx context.Context, cfg ModelConfig, apiKey string) (einomodel.ToolCallingChatModel, ModelOptions, error) {
	provider, baseURL, err := NormalizeProvider(cfg.Provider, stringValue(cfg.BaseURL))
	if err != nil {
		return nil, ModelOptions{}, err
	}
	options, err := ParseModelOptions(cfg.Options)
	if err != nil {
		return nil, ModelOptions{}, err
	}
	if apiKey == "" && provider != "ollama" && provider != "openai-compatible" {
		return nil, options, errors.New("model API key is not configured")
	}
	timeoutCtx, cancel := context.WithTimeout(ctx, time.Duration(options.TimeoutSeconds)*time.Second)
	defer cancel()
	chatModel, err := openai.NewChatModel(timeoutCtx, &openai.ChatModelConfig{
		APIKey:              apiKey,
		Model:               cfg.ModelName,
		BaseURL:             baseURL,
		Temperature:         options.Temperature,
		MaxCompletionTokens: options.MaxCompletionTokens,
		Timeout:             time.Duration(options.TimeoutSeconds) * time.Second,
	})
	if err != nil {
		return nil, options, fmt.Errorf("initialize %s model: %w", provider, err)
	}
	return chatModel, options, nil
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}
	return *value
}
