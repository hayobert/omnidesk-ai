// Package redis 集中 Redis 客户端的构造与健康检查。
package redis

import (
	"context"
	"time"

	goredis "github.com/redis/go-redis/v9"
)

// Options 是构造 Redis 客户端所需的配置。
type Options struct {
	Addr        string
	Password    string
	DB          int
	ReadTimeout time.Duration
}

// NewClient 创建 Redis 客户端。ReadTimeout 必须大于 worker 的 XREADGROUP BLOCK，
// 否则空闲流会先触发客户端读超时，产生误导性的 stream read failed 告警。
func NewClient(opts Options) *goredis.Client {
	return goredis.NewClient(&goredis.Options{
		Addr:        opts.Addr,
		Password:    opts.Password,
		DB:          opts.DB,
		ReadTimeout: opts.ReadTimeout,
	})
}

// Ping 检查 Redis 连通性。
func Ping(ctx context.Context, client *goredis.Client) error {
	pingCtx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return client.Ping(pingCtx).Err()
}
