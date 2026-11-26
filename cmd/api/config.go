package main

import (
	commonconfig "github.com/hayobert/omnidesk-ai/internal/common/config"
	"github.com/hayobert/omnidesk-ai/internal/logic"
)

// Config 是配置结构的别名。定义保留在 internal/common/config，
// 因为 database/auth/ai 等 internal 包需要使用它，不能反向依赖 cmd。
// 配置的加载与校验入口统一放在 cmd/config.go。
type Config = commonconfig.Config

func loadConfig() Config {
	return commonconfig.Load()
}

func validateConfig(cfg Config) error {
	if err := commonconfig.Config(cfg).Validate(); err != nil {
		return err
	}
	// 原 auth.New 启动时执行的 JWT 校验迁移到配置阶段，错误文案保持不变。
	return logic.ValidateConfig(commonconfig.Config(cfg))
}
