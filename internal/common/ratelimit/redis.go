package ratelimit

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

// redisFixedWindowScript increments a counter atomically and gives it a
// one-window TTL. A single script keeps every API replica on the same counter.
var redisFixedWindowScript = redis.NewScript(`
local n = redis.call("INCR", KEYS[1])
if n == 1 then redis.call("EXPIRE", KEYS[1], ARGV[1]) end
return n
`)

// RedisFixedWindowAllow applies a fixed-window limit in Redis.
//
// resetSeconds is derived from the requested window rather than the key TTL so
// callers always report the same value, even if Redis evicts the key early.
func RedisFixedWindowAllow(ctx context.Context, rdb redis.Cmdable, key string, limit int, window time.Duration) (allowed bool, remaining int, resetSeconds int, err error) {
	resetSeconds = int(window.Seconds())
	if resetSeconds < 1 {
		resetSeconds = 1
	}
	count, err := redisFixedWindowScript.Run(ctx, rdb, []string{key}, resetSeconds).Int()
	if err != nil {
		return false, 0, resetSeconds, err
	}
	remaining = limit - count
	if remaining < 0 {
		remaining = 0
	}
	return count <= limit, remaining, resetSeconds, nil
}
