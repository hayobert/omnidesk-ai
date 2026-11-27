// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"

	einomodel "github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	commonai "github.com/hayobert/omnidesk-ai/internal/common/ai"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	dbmodel "github.com/hayobert/omnidesk-ai/internal/model"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"gorm.io/gorm"
)

func aiEnvOr(k, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return fallback
}

// ---- merged from crypto.go ----

// modelCredentialAAD 保持历史值，确保已加密的模型凭据仍可解密。
var modelCredentialAAD = []byte(security.AADModelCredential)

// ParseEncryptionKey 解析并校验 AES-256 密钥字符串。
func ParseEncryptionKey(raw string) ([]byte, error) {
	return security.ParseAES256Key(raw)
}

// EncryptSecret 使用模型凭据 AAD 加密敏感配置。
func EncryptSecret(key []byte, plaintext string) ([]byte, error) {
	return security.EncryptGCM(key, plaintext, modelCredentialAAD)
}

// DecryptSecret 使用模型凭据 AAD 解密敏感配置。
func DecryptSecret(key, ciphertext []byte) (string, error) {
	return security.DecryptGCM(key, ciphertext, modelCredentialAAD)
}

// DecryptCredential 负责凭据解密，供 provider 适配器使用。
func DecryptCredential(rawKey string, ciphertext []byte) (string, error) {
	key, err := ParseEncryptionKey(rawKey)
	if err != nil {
		return "", err
	}
	return DecryptSecret(key, ciphertext)
}

// ---- merged from commonai.go ----

// Package ai 的 provider 辅助函数集中委托给 internal/common/ai 下的公共实现，
// 保留本包入口是为了兼容已有调用方（worker 等）。

// ParseModelOptions 解析模型配置 JSON，委托给 common/ai。
func ParseModelOptions(raw json.RawMessage) (commonai.ModelOptions, error) {
	return commonai.ParseModelOptions(raw)
}

// MarshalModelOptions 序列化模型配置，委托给 common/ai。
func MarshalModelOptions(options commonai.ModelOptions) ([]byte, error) {
	return commonai.MarshalModelOptions(options)
}

// NormalizeProvider 归一化 provider 名称与 BaseURL，委托给 common/ai。
func NormalizeProvider(provider, baseURL string) (string, string, error) {
	return commonai.NormalizeProvider(provider, baseURL)
}

// NewAIChatModel 根据租户模型配置构建可调用工具的聊天模型。
func NewAIChatModel(ctx context.Context, cfg dbmodel.AIModelConfigModel, apiKey string) (einomodel.ToolCallingChatModel, commonai.ModelOptions, error) {
	return commonai.NewChatModel(ctx, commonai.ModelConfig{Provider: cfg.Provider, ModelName: cfg.ModelName, BaseURL: cfg.BaseURL, Options: cfg.Config}, apiKey)
}

// RenderPrompt 用变量表渲染提示词模板。
func RenderPrompt(content string, values map[string]string) (string, error) {
	return commonai.Render(content, values)
}

// SafeError 截断错误文案，避免把内部细节回显给调用方。
func SafeError(value string, max int) string {
	return commonai.ClipError(value, max)
}

// ---- merged from quality.go ----

// EvaluateQualityTranscript asks the tenant's active default chat model to assess
// a support transcript. The caller is responsible for tenant-scoped DB context.
func EvaluateQualityTranscript(ctx context.Context, tx *gorm.DB, repo *repo.AIRepo, tenantID uuid.UUID, transcript string) (string, error) {
	if strings.TrimSpace(transcript) == "" {
		return "", errors.New("conversation transcript is empty")
	}
	cfg, err := repo.DefaultChatModelConfig(ctx, tx, tenantID)
	if err != nil {
		return "", errors.New("tenant has no active default chat model configured")
	}
	if cfg == nil {
		return "", errors.New("tenant has no active default chat model configured")
	}
	rawKey := os.Getenv("AI_CREDENTIALS_ENCRYPTION_KEY")
	key, err := ParseEncryptionKey(rawKey)
	if err != nil {
		return "", errors.New("AI credential encryption key is unavailable")
	}
	apiKey := ""
	if len(cfg.EncryptedCredentials) > 0 {
		apiKey, err = DecryptSecret(key, cfg.EncryptedCredentials)
		if err != nil {
			return "", err
		}
	}
	chatModel, opts, err := NewAIChatModel(ctx, *cfg, apiKey)
	if err != nil {
		return "", err
	}
	prompt := `你是客服质量评估员。只根据对话证据评估客服人员，不评价客户。输出严格 JSON，不要 Markdown，结构为：
{"overall_score":0到100整数,"summary":"简短总结","strengths":["..."],"improvements":["..."],"flags":[{"category":"礼貌|准确性|响应效率|流程合规|问题解决|隐私安全|沟通表达","severity":"low|medium|high|critical","evidence":"对话中的简短证据","recommendation":"改进建议"}],"criteria":[{"name":"需求理解","score":0到100,"feedback":"..."}]}
没有证据的事项不要臆测；客户情绪不能直接归责客服；若对话不足以判断，应降低置信度并在总结中说明。`
	msgs := []*schema.Message{
		{Role: schema.System, Content: prompt},
		{Role: schema.User, Content: "请评估以下客服对话：\n\n" + transcript},
	}
	callCtx, cancel := context.WithTimeout(ctx, time.Duration(opts.TimeoutSeconds)*time.Second)
	defer cancel()
	out, err := chatModel.Generate(callCtx, msgs)
	if err != nil {
		return "", err
	}
	if out == nil || strings.TrimSpace(out.Content) == "" {
		return "", errors.New("quality model returned empty response")
	}
	return strings.TrimSpace(out.Content), nil
}

// EvaluateQualityTranscript 是 AILogic 上的业务方法，供其它模块直接调用。
func (l *AILogic) EvaluateQualityTranscript(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, transcript string) (string, error) {
	return EvaluateQualityTranscript(ctx, tx, l.repo, tenantID, transcript)
}
