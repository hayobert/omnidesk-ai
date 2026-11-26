package logic

import (
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"
)

// SendMarketingSMS 按渠道配置调用对应短信网关；返回网关消息 ID 供回执使用。
func SendMarketingSMS(ctx context.Context, cfg MarketingSMSConfig, provider, phone, text string) (string, error) {
	if strings.TrimSpace(phone) == "" {
		return "", fmt.Errorf("recipient phone is empty")
	}
	if strings.TrimSpace(text) == "" {
		return "", fmt.Errorf("sms body is empty")
	}
	client := &http.Client{Timeout: 15 * time.Second}
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "aliyun":
		return sendAliyunSMS(ctx, client, cfg, phone, text)
	case "tencent":
		return sendTencentSMS(ctx, client, cfg, phone, text)
	case "twilio":
		return sendTwilioSMS(ctx, client, cfg, phone, text)
	case "custom":
		return sendCustomSMS(ctx, client, cfg, phone, text)
	default:
		return "", fmt.Errorf("unsupported sms provider %q", provider)
	}
}

func smsRegion(cfg MarketingSMSConfig, fallback string) string {
	if region := strings.TrimSpace(cfg.Region); region != "" {
		return region
	}
	return fallback
}

func postSMS(ctx context.Context, client *http.Client, endpoint string, body []byte, headers map[string]string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("sms gateway returned %d: %s", resp.StatusCode, truncateSMSResponse(string(data)))
	}
	return data, nil
}

func truncateSMSResponse(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 300 {
		return s[:300]
	}
	return s
}

func smsResponseMessageID(data []byte, keys ...string) string {
	var out map[string]any
	if json.Unmarshal(data, &out) != nil {
		return ""
	}
	for _, key := range keys {
		if value, ok := out[key]; ok && value != nil {
			return fmt.Sprint(value)
		}
	}
	if nested, ok := out["data"].(map[string]any); ok {
		for _, key := range keys {
			if value, ok := nested[key]; ok && value != nil {
				return fmt.Sprint(value)
			}
		}
	}
	return ""
}

// ---------- 阿里云短信 ----------

func aliyunPercentEncode(raw string) string {
	escaped := url.QueryEscape(raw)
	escaped = strings.ReplaceAll(escaped, "+", "%20")
	escaped = strings.ReplaceAll(escaped, "%2A", "*")
	escaped = strings.ReplaceAll(escaped, "%7E", "~")
	return escaped
}

func aliyunSignature(params url.Values, secret string) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	pairs := make([]string, 0, len(keys))
	for _, key := range keys {
		pairs = append(pairs, aliyunPercentEncode(key)+"="+aliyunPercentEncode(params.Get(key)))
	}
	canonical := strings.Join(pairs, "&")
	stringToSign := "POST&" + aliyunPercentEncode("/") + "&" + aliyunPercentEncode(canonical)
	mac := hmac.New(sha1.New, []byte(secret+"&"))
	_, _ = mac.Write([]byte(stringToSign))
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func sendAliyunSMS(ctx context.Context, client *http.Client, cfg MarketingSMSConfig, phone, text string) (string, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		endpoint = "https://dysmsapi.aliyuncs.com/"
	}
	templateParam := cfg.TemplateCode
	param := map[string]string{"content": text}
	if raw, err := json.Marshal(param); err == nil {
		templateParam = string(raw)
	}
	params := url.Values{
		"Action":           {"SendSms"},
		"Version":          {"2017-05-25"},
		"Format":           {"JSON"},
		"SignatureMethod":  {"HMAC-SHA1"},
		"SignatureVersion": {"1.0"},
		"SignatureNonce":   {strconv.FormatInt(time.Now().UnixNano(), 10)},
		"Timestamp":        {time.Now().UTC().Format("2006-01-02T15:04:05Z")},
		"AccessKeyId":      {cfg.AccessKeyID},
		"RegionId":         {smsRegion(cfg, "cn-hangzhou")},
		"PhoneNumbers":     {phone},
		"SignName":         {cfg.SignName},
		"TemplateCode":     {cfg.TemplateCode},
		"TemplateParam":    {templateParam},
	}
	params.Set("Signature", aliyunSignature(params, cfg.AccessKeySecret))
	body := []byte(params.Encode())
	data, err := postSMS(ctx, client, endpoint, body, map[string]string{
		"Content-Type": "application/x-www-form-urlencoded; charset=utf-8",
	})
	if err != nil {
		return "", err
	}
	var result struct {
		Code      string `json:"Code"`
		Message   string `json:"Message"`
		BizId     string `json:"BizId"`
		RequestID string `json:"RequestId"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("invalid aliyun sms response: %w", err)
	}
	if result.Code != "OK" {
		return "", fmt.Errorf("aliyun sms failed: %s %s", result.Code, result.Message)
	}
	if result.BizId != "" {
		return result.BizId, nil
	}
	return result.RequestID, nil
}

// ---------- 腾讯云短信 ----------

func tc3HMAC(key []byte, text string) []byte {
	mac := hmac.New(sha256.New, key)
	_, _ = mac.Write([]byte(text))
	return mac.Sum(nil)
}

func sendTencentSMS(ctx context.Context, client *http.Client, cfg MarketingSMSConfig, phone, text string) (string, error) {
	if strings.TrimSpace(cfg.AppID) == "" {
		return "", fmt.Errorf("tencent sms requires app_id")
	}
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		endpoint = "https://sms.tencentcloudapi.com/"
	}
	region := smsRegion(cfg, "ap-guangzhou")
	payload, err := json.Marshal(map[string]any{
		"PhoneNumberSet":   []string{phone},
		"SmsSdkAppId":      cfg.AppID,
		"SignName":         cfg.SignName,
		"TemplateID":       cfg.TemplateCode,
		"TemplateParamSet": []string{text},
	})
	if err != nil {
		return "", err
	}
	timestamp := time.Now().Unix()
	date := time.Unix(timestamp, 0).UTC().Format("2006-01-02")
	scope := date + "/sms/tc3_request"
	hashedPayload := sha256.Sum256(payload)
	stringToSign := "TC3-HMAC-SHA256\n" + strconv.FormatInt(timestamp, 10) + "\n" + scope + "\n" + hex.EncodeToString(hashedPayload[:])
	secretDate := tc3HMAC([]byte("TC3"+cfg.AccessKeySecret), date)
	secretService := tc3HMAC(secretDate, "sms")
	secretSigning := tc3HMAC(secretService, "tc3_request")
	signature := hex.EncodeToString(tc3HMAC(secretSigning, stringToSign))
	authorization := "TC3-HMAC-SHA256 Credential=" + cfg.AccessKeyID + "/" + scope + ", SignedHeaders=content-type;host, Signature=" + signature
	data, err := postSMS(ctx, client, endpoint, payload, map[string]string{
		"Authorization":  authorization,
		"Content-Type":   "application/json; charset=utf-8",
		"Host":           "sms.tencentcloudapi.com",
		"X-TC-Action":    "SendSms",
		"X-TC-Timestamp": strconv.FormatInt(timestamp, 10),
		"X-TC-Version":   "2020-09-23",
		"X-TC-Region":    region,
	})
	if err != nil {
		return "", err
	}
	var result struct {
		Response struct {
			SendStatusSet []struct {
				Code     string `json:"Code"`
				Message  string `json:"Message"`
				SerialNo string `json:"SerialNo"`
			} `json:"SendStatusSet"`
			RequestID string `json:"RequestId"`
			Error     struct {
				Code    string `json:"Code"`
				Message string `json:"Message"`
			} `json:"Error"`
		} `json:"Response"`
	}
	if err := json.Unmarshal(data, &result); err != nil {
		return "", fmt.Errorf("invalid tencent sms response: %w", err)
	}
	if result.Response.Error.Code != "" {
		return "", fmt.Errorf("tencent sms failed: %s %s", result.Response.Error.Code, result.Response.Error.Message)
	}
	if len(result.Response.SendStatusSet) == 0 {
		return "", fmt.Errorf("tencent sms returned no status")
	}
	status := result.Response.SendStatusSet[0]
	if status.Code != "Ok" {
		return "", fmt.Errorf("tencent sms failed: %s %s", status.Code, status.Message)
	}
	if status.SerialNo != "" {
		return status.SerialNo, nil
	}
	return result.Response.RequestID, nil
}

// ---------- Twilio / 自定义网关 ----------

func sendTwilioSMS(ctx context.Context, client *http.Client, cfg MarketingSMSConfig, phone, text string) (string, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		endpoint = "https://api.twilio.com/2010-04-01/Accounts/" + url.PathEscape(cfg.AccessKeyID) + "/Messages.json"
	}
	form := url.Values{"To": {phone}, "From": {cfg.Sender}, "Body": {text}}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.SetBasicAuth(cfg.AccessKeyID, cfg.AccessKeySecret)
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded; charset=utf-8")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return "", err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return "", fmt.Errorf("twilio sms returned %d: %s", resp.StatusCode, truncateSMSResponse(string(data)))
	}
	if id := smsResponseMessageID(data, "sid", "Sid"); id != "" {
		return id, nil
	}
	return "twilio-accepted", nil
}

func sendCustomSMS(ctx context.Context, client *http.Client, cfg MarketingSMSConfig, phone, text string) (string, error) {
	endpoint := strings.TrimSpace(cfg.Endpoint)
	if endpoint == "" {
		return "", fmt.Errorf("custom sms gateway requires endpoint")
	}
	payload, err := json.Marshal(map[string]any{
		"phone": phone, "message": text, "sign_name": cfg.SignName,
		"template_code": cfg.TemplateCode, "access_key": cfg.AccessKeyID, "region": cfg.Region,
	})
	if err != nil {
		return "", err
	}
	data, err := postSMS(ctx, client, endpoint, payload, map[string]string{"Content-Type": "application/json; charset=utf-8"})
	if err != nil {
		return "", err
	}
	if id := smsResponseMessageID(data, "message_id", "messageId", "msg_id", "sid", "id"); id != "" {
		return id, nil
	}
	return "custom-accepted", nil
}

// marshalSMSConfig 仅用于日志/调试，不返回密钥。
func marshalSMSConfig(cfg MarketingSMSConfig) string {
	return fmt.Sprintf("region=%s sign=%s template=%s sender=%s", cfg.Region, cfg.SignName, cfg.TemplateCode, cfg.Sender)
}
