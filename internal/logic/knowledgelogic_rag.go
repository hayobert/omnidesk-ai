// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	commonai "github.com/hayobert/omnidesk-ai/internal/common/ai"
	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"github.com/hayobert/omnidesk-ai/internal/model"
	"gorm.io/gorm"
)

// ---- merged from crypto.go ----

// decryptCredential 保持历史凭据解密格式与 AAD；加解密核心复用 security 包。
func decryptCredential(rawKey string, ciphertext []byte) (string, error) {
	key, err := security.ParseAES256Key(rawKey)
	if err != nil {
		return "", errors.New("AI credential encryption key is invalid")
	}
	gcm, err := security.NewGCM(key)
	if err != nil {
		return "", errors.New("AI credential encryption key is invalid")
	}
	if len(ciphertext) < gcm.NonceSize()+gcm.Overhead() {
		return "", errors.New("encrypted AI credential is malformed")
	}
	nonce, body := ciphertext[:gcm.NonceSize()], ciphertext[gcm.NonceSize():]
	plain, err := gcm.Open(nil, nonce, body, []byte(security.AADModelCredential))
	if err != nil {
		return "", errors.New("could not decrypt AI credential")
	}
	return string(plain), nil
}

// ---- merged from embedding.go ----

// EmbedTexts 保留按 tenant 查询 embedding 配置的能力。
func EmbedTexts(ctx context.Context, db *gorm.DB, tenantIDString, encryptionKey string, texts []string) ([][]float32, string, string, error) {
	var cfg model.AIModelConfigModel
	if err := db.Where("tenant_id = ? AND purpose = 'embedding' AND status = 'active'", tenantIDString).Order("is_default DESC, created_at DESC").First(&cfg).Error; err != nil {
		return nil, "", "", errors.New("no active embedding model is configured")
	}
	return EmbedTextsWithConfig(ctx, cfg, encryptionKey, texts)
}

// EmbedTextsWithConfig 解密凭据后调用公共 embedding provider 客户端。
func EmbedTextsWithConfig(ctx context.Context, cfg model.AIModelConfigModel, encryptionKey string, texts []string) ([][]float32, string, string, error) {
	apiKey := ""
	if len(cfg.EncryptedCredentials) > 0 {
		var err error
		apiKey, err = decryptCredential(encryptionKey, cfg.EncryptedCredentials)
		if err != nil {
			return nil, "", "", err
		}
	}
	return commonai.Embed(ctx, commonai.ModelConfig{Provider: cfg.Provider, ModelName: cfg.ModelName, BaseURL: cfg.BaseURL}, apiKey, texts)
}

// ---- merged from rerank.go ----

type rerankRequest struct {
	Model     string   `json:"model"`
	Query     string   `json:"query"`
	Documents []string `json:"documents"`
	TopN      int      `json:"top_n"`
}

type rerankResponse struct {
	Results []struct {
		Index          int     `json:"index"`
		RelevanceScore float64 `json:"relevance_score"`
	} `json:"results"`
}

// rerankSearchResults 调用 Cohere 兼容的 /rerank 端点；配置存在但调用失败时返回显式错误。
func rerankSearchResults(ctx context.Context, cfg model.AIModelConfigModel, encryptionKey, query string, candidates []contract.KnowledgeSearchResult, topK int) ([]contract.KnowledgeSearchResult, error) {
	if len(candidates) == 0 {
		return candidates, nil
	}
	baseURL := ""
	if cfg.BaseURL != nil {
		baseURL = strings.TrimRight(strings.TrimSpace(*cfg.BaseURL), "/")
	}
	if baseURL == "" {
		return nil, errors.New("rerank model base_url is not configured")
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.Fragment != "" || (parsed.Scheme != "https" && parsed.Scheme != "http") {
		return nil, errors.New("rerank model base_url is invalid")
	}
	if parsed.Scheme == "http" && !strings.EqualFold(parsed.Hostname(), "localhost") && !strings.EqualFold(parsed.Hostname(), "127.0.0.1") && !strings.EqualFold(cfg.Provider, "ollama") && !strings.EqualFold(cfg.Provider, "openai-compatible") {
		return nil, errors.New("non-local rerank provider must use HTTPS")
	}
	apiKey := ""
	if len(cfg.EncryptedCredentials) > 0 {
		apiKey, err = decryptCredential(encryptionKey, cfg.EncryptedCredentials)
		if err != nil {
			return nil, err
		}
	}
	documents := make([]string, len(candidates))
	for i := range candidates {
		documents[i] = candidates[i].Content
	}
	if topK < 1 {
		topK = 5
	}
	if topK > len(documents) {
		topK = len(documents)
	}
	body, err := json.Marshal(rerankRequest{Model: cfg.ModelName, Query: query, Documents: documents, TopN: topK})
	if err != nil {
		return nil, err
	}
	endpoint := baseURL + "/rerank"
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	client := &http.Client{Timeout: 45 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("rerank provider request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("rerank provider returned HTTP %d", resp.StatusCode)
	}
	var decoded rerankResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&decoded); err != nil {
		return nil, fmt.Errorf("decode rerank response: %w", err)
	}
	if len(decoded.Results) == 0 {
		return []contract.KnowledgeSearchResult{}, nil
	}
	seen := make(map[int]struct{}, len(decoded.Results))
	out := make([]contract.KnowledgeSearchResult, 0, len(decoded.Results))
	for _, result := range decoded.Results {
		if result.Index < 0 || result.Index >= len(candidates) || result.RelevanceScore < 0 || result.RelevanceScore > 1 {
			return nil, errors.New("rerank provider returned an invalid result")
		}
		if _, exists := seen[result.Index]; exists {
			return nil, errors.New("rerank provider returned duplicate result indices")
		}
		seen[result.Index] = struct{}{}
		item := candidates[result.Index]
		item.Score = result.RelevanceScore
		item.Source += "+rerank"
		out = append(out, item)
	}
	return out, nil
}

// ---- merged from text.go ----

// SplitText 按 rune 切分文本，优先在句子边界结束，保留重叠窗口。
func SplitText(s string, maxRunes, overlap int) []string {
	r := []rune(strings.TrimSpace(s))
	if len(r) == 0 {
		return nil
	}
	if maxRunes < 1 {
		maxRunes = 1200
	}
	if overlap < 0 {
		overlap = 0
	}
	if overlap >= maxRunes {
		overlap = maxRunes / 8
	}
	var out []string
	for start := 0; start < len(r); {
		end := start + maxRunes
		if end > len(r) {
			end = len(r)
		}
		if end < len(r) {
			minBoundary := start + maxRunes*3/4
			for i := end - 1; i >= minBoundary; i-- {
				if r[i] == '\n' || r[i] == '。' || r[i] == '！' || r[i] == '？' || r[i] == '.' || r[i] == '!' || r[i] == '?' || r[i] == '；' || r[i] == ';' {
					end = i + 1
					break
				}
			}
		}
		part := strings.TrimSpace(string(r[start:end]))
		if part != "" {
			out = append(out, part)
		}
		if end == len(r) {
			break
		}
		next := end - overlap
		if next <= start {
			next = end
		}
		start = next
	}
	return out
}

// SupportedExtension 判断文件扩展名是否允许上传。
func SupportedExtension(ext string) bool {
	switch ext {
	case ".pdf", ".docx", ".xlsx", ".txt", ".md", ".csv":
		return true
	}
	return false
}

// ValidFileSignature 校验文件内容签名与扩展名是否匹配。
func ValidFileSignature(ext string, data []byte) bool {
	switch ext {
	case ".pdf":
		return len(data) >= 5 && string(data[:5]) == "%PDF-"
	case ".docx", ".xlsx":
		return len(data) >= 4 && bytes.Equal(data[:4], []byte{'P', 'K', 3, 4})
	case ".txt", ".md", ".csv":
		return utf8.Valid(data)
	}
	return false
}

// MimeType 返回扩展名对应的 MIME 类型。
func MimeType(ext string) string {
	switch ext {
	case ".pdf":
		return "application/pdf"
	case ".docx":
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	case ".xlsx":
		return "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"
	case ".csv":
		return "text/csv; charset=utf-8"
	case ".md":
		return "text/markdown; charset=utf-8"
	default:
		return "text/plain; charset=utf-8"
	}
}
