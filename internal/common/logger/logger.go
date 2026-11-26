// Package logger 构造并管理 Zap 日志器。
package logger

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

// Field 是 Zap 结构化日志字段的别名。
type Field = zap.Field

// New 按日志级别与环境构造 Zap 日志器。
func New(level, env string) (*zap.Logger, error) {
	var atom zap.AtomicLevel
	if err := atom.UnmarshalText([]byte(level)); err != nil {
		atom = zap.NewAtomicLevelAt(zapcore.InfoLevel)
	}

	cfg := zap.NewProductionConfig()
	if env != "production" {
		cfg = zap.NewDevelopmentConfig()
	}
	cfg.Level = atom
	cfg.Encoding = "json"
	cfg.OutputPaths = []string{"stdout"}
	cfg.ErrorOutputPaths = []string{"stderr"}
	return cfg.Build()
}

// Err 构造错误字段。
func Err(err error) Field { return zap.Error(err) }

// String 构造字符串字段。
func String(k, v string) Field { return zap.String(k, v) }

// Int 构造整型字段。
func Int(k string, v int) Field { return zap.Int(k, v) }
