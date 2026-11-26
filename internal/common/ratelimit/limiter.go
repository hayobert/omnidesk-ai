// Package ratelimit 提供与 HTTP 框架无关的进程内固定窗口限流器。
package ratelimit

import (
	"sync"
	"time"
)

const defaultMaxItems = 8192

type rateWindow struct {
	started time.Time
	count   int
}

// FixedWindowLimiter 是基于客户端 key 的固定窗口计数器，线程安全。
type FixedWindowLimiter struct {
	mu       sync.Mutex
	limit    int
	window   time.Duration
	clients  map[string]rateWindow
	maxItems int
}

// NewFixedWindow 创建限流器；maxItems<=0 时使用默认值 8192。
func NewFixedWindow(limit int, window time.Duration, maxItems int) *FixedWindowLimiter {
	if maxItems <= 0 {
		maxItems = defaultMaxItems
	}
	return &FixedWindowLimiter{
		limit:    limit,
		window:   window,
		clients:  make(map[string]rateWindow),
		maxItems: maxItems,
	}
}

// Allow 记录一次请求并返回是否放行、剩余额度与窗口重置秒数。
func (l *FixedWindowLimiter) Allow(key string, now time.Time) (allowed bool, remaining int, resetSeconds int) {
	l.mu.Lock()
	defer l.mu.Unlock()

	state, ok := l.clients[key]
	if !ok || now.Sub(state.started) >= l.window {
		state = rateWindow{started: now}
	}
	state.count++
	l.clients[key] = state
	if len(l.clients) > l.maxItems {
		for client, entry := range l.clients {
			if now.Sub(entry.started) >= l.window {
				delete(l.clients, client)
			}
		}
		// Bound memory even during a burst of unique source addresses.
		for client := range l.clients {
			if len(l.clients) <= l.maxItems {
				break
			}
			delete(l.clients, client)
		}
	}

	allowed = state.count <= l.limit
	remaining = l.limit - state.count
	if remaining < 0 {
		remaining = 0
	}
	resetSeconds = int(time.Until(state.started.Add(l.window)).Seconds())
	return allowed, remaining, resetSeconds
}
