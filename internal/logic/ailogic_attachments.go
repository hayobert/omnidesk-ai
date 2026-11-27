// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/cloudwego/eino/schema"
	"github.com/google/uuid"
	commonai "github.com/hayobert/omnidesk-ai/internal/common/ai"
	"github.com/hayobert/omnidesk-ai/internal/repo"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
	"gorm.io/gorm"
)

// ---- merged from attachment.go ----

const (
	maxAIFileBytes  = 20 << 20
	maxAITextRunes  = 24000
	maxAIImageBytes = 6 << 20
)

// AddMessageAttachments enriches customer messages with private attachments.
// It only reads rows belonging to the current tenant and message IDs already
// selected from the current conversation history.
func AddMessageAttachments(ctx context.Context, tx *gorm.DB, tenantID uuid.UUID, messages []*schema.Message, messageIDs []uuid.UUID, repo *repo.AIRepo) error {
	if len(messageIDs) == 0 {
		return nil
	}
	rows, err := repo.MessageAttachments(ctx, tx, tenantID, messageIDs)
	if err != nil {
		return fmt.Errorf("load message attachments: %w", err)
	}
	if len(rows) == 0 {
		return nil
	}
	endpoint := strings.TrimSpace(os.Getenv("S3_ENDPOINT"))
	access, secret, bucket := strings.TrimSpace(os.Getenv("S3_ACCESS_KEY")), os.Getenv("S3_SECRET_KEY"), strings.TrimSpace(os.Getenv("S3_BUCKET"))
	if endpoint == "" || access == "" || secret == "" || bucket == "" {
		return errors.New("attachments exist but S3 storage is not configured")
	}
	client, err := minio.New(endpoint, &minio.Options{Creds: credentials.NewStaticV4(access, secret, ""), Secure: strings.EqualFold(os.Getenv("S3_USE_SSL"), "true"), Region: aiEnvOr("S3_REGION", "us-east-1")})
	if err != nil {
		return fmt.Errorf("initialize attachment reader: %w", err)
	}
	byID := make(map[uuid.UUID]*schema.Message, len(messages))
	for i, id := range messageIDs {
		if i < len(messages) && messages[i] != nil {
			byID[id] = messages[i]
		}
	}
	for _, row := range rows {
		msg := byID[row.MessageID]
		if msg == nil || msg.Role != schema.User {
			continue
		}
		if row.FileSize <= 0 || row.FileSize > maxAIFileBytes {
			msg.Content += fmt.Sprintf("\n[附件 %s 超出 AI 读取大小限制，未读取]", row.Filename)
			continue
		}
		obj, err := client.GetObject(ctx, bucket, row.StorageKey, minio.GetObjectOptions{})
		if err != nil {
			return fmt.Errorf("open attachment %s: %w", row.ID, err)
		}
		data, readErr := io.ReadAll(io.LimitReader(obj, maxAIFileBytes+1))
		closeErr := obj.Close()
		if readErr != nil {
			return fmt.Errorf("read attachment %s: %w", row.ID, readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close attachment %s: %w", row.ID, closeErr)
		}
		if int64(len(data)) > maxAIFileBytes {
			return fmt.Errorf("attachment %s exceeds size limit", row.ID)
		}
		ext := strings.ToLower(filepath.Ext(row.Filename))
		switch {
		case strings.HasPrefix(strings.ToLower(row.MimeType), "image/"):
			if len(data) > maxAIImageBytes {
				msg.Content += fmt.Sprintf("\n[图片 %s 超过视觉输入限制，未发送给模型]", row.Filename)
				continue
			}
			mime := safeImageMIME(row.MimeType)
			if mime == "" {
				msg.Content += fmt.Sprintf("\n[图片 %s 格式暂不支持 AI 识别]", row.Filename)
				continue
			}
			dataURI := "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
			if len(msg.MultiContent) == 0 && strings.TrimSpace(msg.Content) == "" {
				msg.Content = "请理解客户附带的图片，并结合上下文回答。"
			}
			msg.MultiContent = append(msg.MultiContent, schema.ChatMessagePart{Type: schema.ChatMessagePartTypeImageURL, ImageURL: &schema.ChatMessageImageURL{URL: dataURI, MIMEType: mime, Detail: schema.ImageURLDetailHigh}})
		case ext == ".pdf" || ext == ".docx" || ext == ".xlsx" || ext == ".txt" || ext == ".md" || ext == ".csv":
			text, err := extractAttachmentText(ctx, row.Filename, data)
			if err != nil {
				msg.Content += fmt.Sprintf("\n[附件 %s 暂时无法提取文本：%s]", row.Filename, SafeError(err.Error(), 180))
				continue
			}
			text = truncateRunes(strings.TrimSpace(text), maxAITextRunes)
			if text != "" {
				msg.Content += fmt.Sprintf("\n\n[客户附件：%s]\n%s\n[附件内容结束]", row.Filename, text)
			} else {
				msg.Content += fmt.Sprintf("\n[附件 %s 没有可提取的文本层；扫描件需要 OCR]", row.Filename)
			}
		default:
			msg.Content += fmt.Sprintf("\n[客户发送了附件 %s（%s），当前不支持内容解析]", row.Filename, row.MimeType)
		}
	}
	for _, msg := range messages {
		if msg == nil || len(msg.MultiContent) == 0 {
			continue
		}
		updated := false
		for i := range msg.MultiContent {
			if msg.MultiContent[i].Type == schema.ChatMessagePartTypeText {
				msg.MultiContent[i].Text = msg.Content
				updated = true
				break
			}
		}
		if !updated {
			msg.MultiContent = append([]schema.ChatMessagePart{{Type: schema.ChatMessagePartTypeText, Text: msg.Content}}, msg.MultiContent...)
		}
	}
	return nil
}

func extractAttachmentText(ctx context.Context, filename string, data []byte) (string, error) {
	return commonai.Extract(ctx, filename, data)
}

func safeImageMIME(raw string) string {
	switch strings.ToLower(strings.TrimSpace(strings.Split(raw, ";")[0])) {
	case "image/jpeg", "image/png", "image/webp", "image/gif":
		return strings.ToLower(strings.TrimSpace(strings.Split(raw, ";")[0]))
	}
	return ""
}

func truncateRunes(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n]) + "\n[内容已截断]"
}
