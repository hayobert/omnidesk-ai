// Package logic contains the logic layer for OmniDesk AI.
package logic

import (
	"context"
	"encoding/base64"
	"fmt"
	"html"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	apperrors "github.com/hayobert/omnidesk-ai/internal/common/errors"
	"github.com/hayobert/omnidesk-ai/internal/common/tenant"
	"github.com/hayobert/omnidesk-ai/internal/contract"
	"gorm.io/gorm"
)

func (l *MarketingLogic) Click(token uuid.UUID) (string, error) {
	target, err := l.repo.TrackClick(l.ctx, l.db, token)
	if err != nil || target == nil || *target == "" {
		return "", apperrors.New(apperrors.CodeNotFound, "Link not found", 404)
	}
	parsed, ok := parseTrackableURL(*target)
	if !ok {
		return "", apperrors.New(apperrors.CodeNotFound, "Link not found", 404)
	}
	return parsed.String(), nil
}

func (l *MarketingLogic) Open(token uuid.UUID) {
	_ = l.repo.TrackOpen(l.ctx, l.db, token)
}

func (l *MarketingLogic) Unsubscribe(token uuid.UUID) error {
	ok, err := l.repo.Unsubscribe(l.ctx, l.db, token)
	if err != nil || !ok {
		return apperrors.New(apperrors.CodeNotFound, "Subscription not found", 404)
	}
	return nil
}

func (l *MarketingLogic) Stats(campaignID uuid.UUID) (contract.MarketingCampaignStats, error) {
	scope, _ := tenant.FromContext(l.ctx)
	tx := scope.DB
	stats, err := l.repo.CampaignStats(l.ctx, tx, campaignID)
	if err != nil {
		return contract.MarketingCampaignStats{}, apperrors.Wrap(apperrors.CodeDatabase, "could not load campaign stats", 500, err)
	}
	if campaign, findErr := l.repo.FindCampaign(l.ctx, tx, campaignID); findErr == nil && campaign != nil && normalizeCampaignChannel(campaign.Channel) == "sms" {
		stats.Opened, stats.Clicked = 0, 0
	}
	return stats, nil
}

// ---- merged from util.go ----

var trackedHrefPattern = regexp.MustCompile(`(?i)href\s*=\s*"([^"]+)"`)

func parseTrackableURL(raw string) (*url.URL, bool) {
	target, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (target.Scheme != "http" && target.Scheme != "https") || target.Host == "" {
		return nil, false
	}
	return target, true
}

func encodeSubject(s string) string {
	return "=?UTF-8?B?" + base64.StdEncoding.EncodeToString([]byte(s)) + "?="
}

// PublicMarketingBaseURL 返回可在邮件中安全出现的公开地址；本地地址不写入邮件，避免被判为垃圾邮件。
func PublicMarketingBaseURL() string {
	raw := strings.TrimRight(strings.TrimSpace(os.Getenv("PUBLIC_BASE_URL")), "/")
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return ""
	}
	host := strings.ToLower(u.Hostname())
	if host == "" || host == "localhost" || host == "127.0.0.1" || host == "::1" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return ""
	}
	return raw
}

var htmlTagPattern = regexp.MustCompile(`<[^>]*>`)

func htmlToPlainText(s string) string {
	return strings.Join(strings.Fields(html.UnescapeString(htmlTagPattern.ReplaceAllString(s, " "))), " ")
}

// BuildMarketingMessage 构造纯文本 + HTML 双部分邮件，兼容纯文本客户端并降低被判垃圾邮件的概率。
func BuildMarketingMessage(from, to, subject, textBody, htmlBody, unsubscribeURL string) []byte {
	boundary := "omnidesk_" + strings.ReplaceAll(uuid.NewString(), "-", "")
	var b strings.Builder
	fmt.Fprintf(&b, "From: %s\r\nTo: %s\r\nSubject: %s\r\nDate: %s\r\nMessage-ID: <%s@omnidesk>\r\nMIME-Version: 1.0\r\n",
		from, to, encodeSubject(subject), time.Now().UTC().Format(time.RFC1123Z), strings.ReplaceAll(uuid.NewString(), "-", ""))
	if unsubscribeURL != "" {
		fmt.Fprintf(&b, "List-Unsubscribe: <%s>\r\nList-Unsubscribe-Post: List-Unsubscribe=One-Click\r\n", unsubscribeURL)
	}
	fmt.Fprintf(&b, "Content-Type: multipart/alternative; boundary=\"%s\"\r\n\r\n", boundary)
	writePart := func(contentType, body string) {
		fmt.Fprintf(&b, "--%s\r\nContent-Type: %s; charset=UTF-8\r\nContent-Transfer-Encoding: base64\r\n\r\n", boundary, contentType)
		encoded := base64.StdEncoding.EncodeToString([]byte(body))
		for len(encoded) > 76 {
			b.WriteString(encoded[:76])
			b.WriteString("\r\n")
			encoded = encoded[76:]
		}
		b.WriteString(encoded)
		b.WriteString("\r\n")
	}
	text := textBody
	if strings.TrimSpace(text) == "" {
		text = htmlToPlainText(htmlBody)
	}
	writePart("text/plain", text)
	writePart("text/html", htmlBody)
	fmt.Fprintf(&b, "--%s--\r\n", boundary)
	return []byte(b.String())
}

// rewriteTrackedLinks 保留历史链接替换与点击记录写入顺序。
func (l *MarketingLogic) rewriteTrackedLinks(ctx context.Context, tx *gorm.DB, recipient contract.MarketingRecipient, body string) (string, error) {
	baseURL := strings.TrimRight(os.Getenv("PUBLIC_BASE_URL"), "/")
	var rewriteErr error
	rewritten := trackedHrefPattern.ReplaceAllStringFunc(body, func(match string) string {
		if rewriteErr != nil {
			return match
		}
		parts := trackedHrefPattern.FindStringSubmatch(match)
		if len(parts) != 2 {
			return match
		}
		target, ok := parseTrackableURL(parts[1])
		if !ok {
			return match
		}
		token := uuid.New()
		row := map[string]any{
			"id": uuid.New(), "tenant_id": recipient.TenantID,
			"recipient_id": recipient.ID, "click_token": token,
			"target_url": target.String(), "created_at": time.Now().UTC(),
		}
		if err := l.repo.CreateClick(ctx, tx, row); err != nil {
			rewriteErr = err
			return match
		}
		tracked := baseURL + "/api/v1/marketing/click/" + token.String()
		return strings.Replace(match, parts[1], html.EscapeString(tracked), 1)
	})
	return rewritten, rewriteErr
}
