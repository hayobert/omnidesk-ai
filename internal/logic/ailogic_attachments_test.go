package logic

import "testing"

func TestSafeImageMIMETable(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{"jpeg", "image/jpeg", "image/jpeg"},
		{"uppercase and trailing space", " IMAGE/PNG ", "image/png"},
		{"jpeg with parameter", "image/jpeg; charset=binary", "image/jpeg"},
		{"webp with multiple parameters", "IMAGE/WEBP ; q=0.8; v=2", "image/webp"},
		{"gif", "image/gif", "image/gif"},
		{"unsupported image type", "image/svg+xml", ""},
		{"plain text", "text/plain", ""},
		{"executable disguised as image", "image/png; ../../bin/sh", "image/png"},
		{"empty", "", ""},
		{"parameter only", ";image/png", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := safeImageMIME(tc.in); got != tc.want {
				t.Fatalf("safeImageMIME(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestTruncateRunesTable(t *testing.T) {
	const suffix = "\n[内容已截断]"
	tests := []struct {
		name string
		in   string
		n    int
		want string
	}{
		{"empty", "", 5, ""},
		{"shorter than limit", "abc", 5, "abc"},
		{"exactly at limit", "abcde", 5, "abcde"},
		{"ASCII truncated", "abcdef", 3, "abc" + suffix},
		{"multibyte exactly at limit", "你好", 2, "你好"},
		{"multibyte truncated", "你好世界", 2, "你好" + suffix},
		{"zero limit", "abc", 0, suffix},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := truncateRunes(tc.in, tc.n); got != tc.want {
				t.Fatalf("truncateRunes(%q, %d) = %q, want %q", tc.in, tc.n, got, tc.want)
			}
		})
	}
}
