package knowledge

import (
	"errors"
	"strings"
	"testing"

	"github.com/hayobert/omnidesk-ai/internal/contract"
)

func TestSafeIndexError(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want string
	}{
		{name: "empty", raw: "", want: ""},
		{name: "trims spaces", raw: "  index failed  ", want: "index failed"},
		{name: "short text unchanged", raw: "embedding timeout", want: "embedding timeout"},
		{name: "truncates long text", raw: strings.Repeat("e", 1200), want: strings.Repeat("e", 1000)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := safeIndexError(tt.raw); got != tt.want {
				t.Fatalf("safeIndexError() length = %d, want %d", len(got), len(tt.want))
			}
		})
	}
}

func TestErrIndexJobCancelled(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "cancelled job", err: errIndexJobCancelled, want: true},
		{name: "other error", err: errors.New("index failed"), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := errors.Is(tt.err, contract.KnowledgeErrIndexJobCancelled); got != tt.want {
				t.Fatalf("errors.Is(%v, cancelled) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
