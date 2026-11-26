// Package main 是 omnidesk-ai 进程入口，同时承载 HTTP API 与后台 worker。
// main 只做四件事：加载配置、构造依赖、启动 worker、运行 HTTP Server。
package main

import (
	"context"
	"os/signal"
	"syscall"

	"go.uber.org/zap"
)

func main() {
	cfg := loadConfig()
	if err := validateConfig(cfg); err != nil {
		panic("invalid application configuration: " + err.Error())
	}

	// 基础设施与 handler 由 NewApp 装配，Close 统一释放。
	app, err := NewApp(cfg)
	if err != nil {
		panic("service initialization failed: " + err.Error())
	}
	defer app.Close()

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	startWorkers(ctx, app)
	if err := app.Redis.Ping(ctx).Err(); err != nil {
		app.Log.Warn("redis is not ready; outbox publisher will retry", zap.Error(err))
	}

	serve(ctx, cfg, newHTTPServer(cfg, newRouter(app)), app.Log)
}
