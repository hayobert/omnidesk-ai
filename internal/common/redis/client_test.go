package redis

import (
	"testing"
	"time"
)

func TestNewClientUsesConfiguredReadTimeout(t *testing.T) {
	client := NewClient(Options{Addr: "127.0.0.1:6379", ReadTimeout: 10 * time.Second})
	defer client.Close()

	if got := client.Options().ReadTimeout; got != 10*time.Second {
		t.Fatalf("ReadTimeout = %v, want 10s", got)
	}
}
