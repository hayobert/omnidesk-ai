package logic

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestNormalizeSettings(t *testing.T) {
	cases := []struct {
		name    string
		raw     string
		want    string
		wantErr bool
	}{
		{name: "object", raw: `{ "theme": "dark" }`, want: `{"theme":"dark"}`},
		{name: "empty object", raw: `{}`, want: `{}`},
		{name: "null", raw: `null`, wantErr: true},
		{name: "array", raw: `[]`, wantErr: true},
		{name: "invalid json", raw: `{`, wantErr: true},
		{name: "too large", raw: `{"x":"` + strings.Repeat("a", maxSettingsBytes) + `"}`, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := normalizeSettings(json.RawMessage(tc.raw))
			if tc.wantErr {
				if err == nil {
					t.Fatalf("expected error, got %s", got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if string(got) != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}
