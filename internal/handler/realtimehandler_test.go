package handler

import (
	"testing"
	"time"
)

func TestStreamLifetime(t *testing.T) {
	tests := []struct {
		name         string
		writeTimeout time.Duration
		want         time.Duration
	}{
		{name: "disabled write timeout", writeTimeout: 0, want: 0},
		{name: "default 30s leaves headroom", writeTimeout: 30 * time.Second, want: 25 * time.Second},
		{name: "short timeout halves it", writeTimeout: 4 * time.Second, want: 2 * time.Second},
		{name: "tiny timeout has no safe lifetime", writeTimeout: 500 * time.Millisecond, want: 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := streamLifetime(tt.writeTimeout); got != tt.want {
				t.Fatalf("streamLifetime(%v) = %v, want %v", tt.writeTimeout, got, tt.want)
			}
		})
	}
}
