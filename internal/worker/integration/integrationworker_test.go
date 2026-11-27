package integration

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"strings"
	"testing"

	"github.com/hayobert/omnidesk-ai/internal/common/security"
	"github.com/hayobert/omnidesk-ai/internal/model"
)

func TestRedisString(t *testing.T) {
	tests := []struct {
		name  string
		value any
		want  string
	}{
		{name: "string", value: "message.queued", want: "message.queued"},
		{name: "bytes", value: []byte("tenant-1"), want: "[116 101 110 97 110 116 45 49]"},
		{name: "integer", value: 7, want: "7"},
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

func TestSafeDeliveryError(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "empty", raw: "", want: ""},
		{name: "trims spaces", raw: "  provider unavailable  ", want: "provider unavailable"},
		{name: "short text unchanged", raw: "HTTP 500", want: "HTTP 500"},
		{name: "truncates long text", raw: strings.Repeat("x", 1200), want: strings.Repeat("x", 1000)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := safeDeliveryError(tt.raw); got != tt.want {
				t.Fatalf("safeDeliveryError() length = %d, want %d", len(got), len(tt.want))
			}
		})
	}
}

func TestErrDeliveryAlreadySent(t *testing.T) {
	if got := (errDeliveryAlreadySent{}).Error(); got != "delivery already sent" {
		t.Fatalf("Error() = %q, want %q", got, "delivery already sent")
	}
}

func TestParseKey(t *testing.T) {
	rawKey := strings.Repeat("b", 32)
	tests := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "raw", raw: rawKey, want: rawKey},
		{name: "hex", raw: hex.EncodeToString([]byte(rawKey)), want: rawKey},
		{name: "base64", raw: base64.StdEncoding.EncodeToString([]byte(rawKey)), want: rawKey},
		{name: "invalid", raw: "invalid", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseKey(tt.raw)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseKey() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if string(got) != tt.want {
				t.Fatalf("key = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestDecrypt(t *testing.T) {
	key := []byte(strings.Repeat("c", 32))
	plaintext := []byte(`{"bot_token":"test-token"}`)
	ciphertext, err := security.EncryptChannelCredential(key, plaintext)
	if err != nil {
		t.Fatalf("EncryptChannelCredential() error = %v", err)
	}
	tests := []struct {
		name       string
		key        []byte
		ciphertext []byte
		want       string
		wantErr    bool
	}{
		{name: "round trip", key: key, ciphertext: ciphertext, want: string(plaintext)},
		{name: "wrong key", key: []byte(strings.Repeat("d", 32)), ciphertext: ciphertext, wantErr: true},
		{name: "short ciphertext", key: key, ciphertext: []byte("short"), wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := decrypt(tt.key, tt.ciphertext)
			if (err != nil) != tt.wantErr {
				t.Fatalf("decrypt() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && string(got) != tt.want {
				t.Fatalf("decrypt() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSendRejectsMissingCredentials(t *testing.T) {
	content := "hello"
	tests := []struct {
		name        string
		channelType string
		credentials map[string]string
		wantErr     string
	}{
		{name: "telegram without token", channelType: "telegram", credentials: map[string]string{}, wantErr: "Telegram bot token is missing"},
		{name: "whatsapp without credentials", channelType: "whatsapp", credentials: map[string]string{}, wantErr: "WhatsApp access token or phone number ID is missing"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w := &DeliveryWorker{}
			in := deliveryInput{
				channel:     model.ChannelModel{Type: tt.channelType},
				message:     model.MessageModel{Content: &content},
				credentials: tt.credentials,
			}
			_, err := w.send(context.Background(), in)
			if err == nil || err.Error() != tt.wantErr {
				t.Fatalf("send() error = %v, want %q", err, tt.wantErr)
			}
		})
	}
}
