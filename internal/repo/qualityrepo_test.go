package repo

import "testing"

func TestJSONStringArray(t *testing.T) {
	tests := []struct {
		name   string
		values []string
		want   string
	}{
		{name: "nil stays json empty array", values: nil, want: "[]"},
		{name: "empty stays json empty array", values: []string{}, want: "[]"},
		{name: "values serialize as json array", values: []string{"a", "b"}, want: `["a","b"]`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := jsonStringArray(tt.values); got != tt.want {
				t.Fatalf("jsonStringArray(%v) = %s, want %s", tt.values, got, tt.want)
			}
		})
	}
}
