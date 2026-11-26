// Package ai provides reusable AI infrastructure capabilities.
// 凭据解密留在各业务模块，本包只接收已解密的 API key。
package ai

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
)

type embeddingResponse struct {
	Data []struct {
		Index     int       `json:"index"`
		Embedding []float32 `json:"embedding"`
	} `json:"data"`
}

// Embed 调用提供方的 /embeddings 接口并返回按输入顺序排列的向量。
// 返回的 provider / modelName 直接取自配置，供索引记录使用。
func Embed(ctx context.Context, cfg ModelConfig, apiKey string, texts []string) ([][]float32, string, string, error) {
	baseURL := "https://api.openai.com/v1"
	if cfg.BaseURL != nil && strings.TrimSpace(*cfg.BaseURL) != "" {
		baseURL = strings.TrimRight(strings.TrimSpace(*cfg.BaseURL), "/")
	}
	provider := strings.ToLower(cfg.Provider)
	if provider == "ollama" && !strings.HasSuffix(baseURL, "/v1") {
		baseURL += "/v1"
	}
	parsedURL, parseErr := url.Parse(baseURL)
	if parseErr != nil || parsedURL.Host == "" || parsedURL.User != nil || parsedURL.Fragment != "" || (parsedURL.Scheme != "https" && parsedURL.Scheme != "http") {
		return nil, "", "", errors.New("embedding base_url is invalid")
	}
	if parsedURL.Scheme == "http" && !strings.EqualFold(parsedURL.Hostname(), "localhost") && !strings.EqualFold(parsedURL.Hostname(), "127.0.0.1") && provider != "ollama" && provider != "openai-compatible" && provider != "openai_compatible" {
		return nil, "", "", errors.New("non-local embedding provider must use HTTPS")
	}
	body, _ := json.Marshal(map[string]any{"model": cfg.ModelName, "input": texts})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, baseURL+"/embeddings", bytes.NewReader(body))
	if err != nil {
		return nil, "", "", err
	}
	req.Header.Set("Content-Type", "application/json")
	if apiKey != "" {
		req.Header.Set("Authorization", "Bearer "+apiKey)
	}
	client := &http.Client{Timeout: 60 * time.Second, CheckRedirect: func(req *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Do(req)
	if err != nil {
		return nil, "", "", fmt.Errorf("embedding provider request failed: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, "", "", fmt.Errorf("embedding provider returned HTTP %d", resp.StatusCode)
	}
	var decoded embeddingResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, 20<<20)).Decode(&decoded); err != nil {
		return nil, "", "", fmt.Errorf("decode embedding response: %w", err)
	}
	if len(decoded.Data) != len(texts) {
		return nil, "", "", errors.New("embedding provider returned an unexpected vector count")
	}
	vectors := make([][]float32, len(texts))
	for _, item := range decoded.Data {
		if item.Index < 0 || item.Index >= len(vectors) || len(item.Embedding) == 0 || len(vectors[item.Index]) != 0 {
			return nil, "", "", errors.New("embedding provider returned an invalid vector")
		}
		vectors[item.Index] = item.Embedding
	}
	for _, vector := range vectors {
		if len(vector) == 0 {
			return nil, "", "", errors.New("embedding provider omitted a vector")
		}
	}
	return vectors, cfg.Provider, cfg.ModelName, nil
}
