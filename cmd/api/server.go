package main

import (
	"context"
	"errors"
	"net/http"

	"github.com/hayobert/omnidesk-ai/internal/common/logger"
	"go.uber.org/zap"
)

// newHTTPServer 全部超时与请求头限制均来自配置，代码中不留魔法数字。
func newHTTPServer(cfg Config, handler http.Handler) *http.Server {
	return &http.Server{
		Addr:              ":" + cfg.AppPort,
		Handler:           handler,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
		MaxHeaderBytes:    cfg.MaxHeaderBytes,
	}
}

// serve 阻塞直到收到退出信号或 Server 异常退出；退出时执行优雅关闭。
func serve(ctx context.Context, cfg Config, srv *http.Server, log *zap.Logger) {
	errCh := make(chan error, 1)
	go func() {
		log.Info("API server starting", logger.String("addr", srv.Addr))
		errCh <- srv.ListenAndServe()
	}()

	select {
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatal("API server failed", logger.Err(err))
		}
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
		defer cancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Error("graceful shutdown failed", logger.Err(err))
			_ = srv.Close()
		}
		log.Info("API server stopped")
	}
}
