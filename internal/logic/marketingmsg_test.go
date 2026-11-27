package logic

import (
	"strings"
	"testing"
)

func TestSMSRegionTable(t *testing.T) {
	tests := []struct {
		name     string
		cfg      MarketingSMSConfig
		fallback string
		want     string
	}{
		{"configured region is trimmed", MarketingSMSConfig{Region: " cn-hangzhou "}, "ap-southeast-1", "cn-hangzhou"},
		{"blank region uses fallback", MarketingSMSConfig{Region: "  "}, "ap-southeast-1", "ap-southeast-1"},
		{"empty region uses fallback", MarketingSMSConfig{}, "eu-central-1", "eu-central-1"},
		{"empty fallback", MarketingSMSConfig{}, "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := smsRegion(tc.cfg, tc.fallback); got != tc.want {
				t.Fatalf("smsRegion() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTruncateSMSResponseTable(t *testing.T) {
	exact300 := strings.Repeat("x", 300)
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"whitespace only", " \t\n ", ""},
		{"whitespace is collapsed", "  a \t b\n c  ", "a b c"},
		{"exactly 300 bytes", exact300, exact300},
		{"301 bytes", exact300 + "y", exact300},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := truncateSMSResponse(tc.in); got != tc.want {
				t.Fatalf("truncateSMSResponse(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestSMSResponseMessageIDTable(t *testing.T) {
	tests := []struct {
		name string
		data string
		keys []string
		want string
	}{
		{"invalid JSON", `{`, []string{"id"}, ""},
		{"top-level string", `{"id":"msg-1"}`, []string{"id"}, "msg-1"},
		{"top-level number", `{"id":123}`, []string{"id"}, "123"},
		{"top-level decimal", `{"id":1.5}`, []string{"id"}, "1.5"},
		{"first missing key falls through", `{"message_id":"msg-2"}`, []string{"id", "message_id"}, "msg-2"},
		{"null value is skipped", `{"id":null,"message_id":"msg-3"}`, []string{"id", "message_id"}, "msg-3"},
		{"nested data object", `{"data":{"id":"msg-4"}}`, []string{"id"}, "msg-4"},
		{"nested data object falls through keys", `{"data":{"message_id":"msg-5"}}`, []string{"id", "message_id"}, "msg-5"},
		{"data is not an object", `{"data":"msg-6"}`, []string{"id"}, ""},
		{"key not present", `{"other":"msg-7"}`, []string{"id"}, ""},
		{"no keys requested", `{"id":"msg-8","data":{"id":"msg-9"}}`, nil, ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := smsResponseMessageID([]byte(tc.data), tc.keys...); got != tc.want {
				t.Fatalf("smsResponseMessageID(%s, %v) = %q, want %q", tc.data, tc.keys, got, tc.want)
			}
		})
	}
}

func TestAliyunPercentEncodeTable(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"unreserved characters", "abcXYZ019-_.~", "abcXYZ019-_.~"},
		{"space", "a b", "a%20b"},
		{"plus", "a+b", "a%2Bb"},
		{"asterisk", "a*b", "a*b"},
		{"tilde", "a~b", "a~b"},
		{"reserved query characters", "a/b?c&d=e", "a%2Fb%3Fc%26d%3De"},
		{"combined", "a b+c*d~e/f?g&h=i", "a%20b%2Bc*d~e%2Ff%3Fg%26h%3Di"},
		{"escaped percent", "%2A", "%252A"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := aliyunPercentEncode(tc.in); got != tc.want {
				t.Fatalf("aliyunPercentEncode(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}
