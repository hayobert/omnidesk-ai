package config

import (
	"testing"
	"time"
)

func TestValidateAllowsDevelopmentDefaults(t *testing.T) {
	cfg := Config{AppEnv: "development"}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("development config should remain permissive: %v", err)
	}
}

func TestValidateRejectsWeakProductionSecrets(t *testing.T) {
	t.Setenv("PLATFORM_ADMIN_API_KEY", "short")
	t.Setenv("POSTGRES_PASSWORD", "short")
	t.Setenv("APP_DB_PASSWORD", "short")
	cfg := Config{AppEnv: "production", JWTSecret: "short", RedisPassword: "short"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected production config validation error")
	}
}

func TestLoadWorkerTimeoutDefaults(t *testing.T) {
	t.Setenv("REDIS_READ_TIMEOUT", "")
	t.Setenv("APP_SLOW_SQL_THRESHOLD", "")
	cfg := Load()
	if cfg.RedisReadTimeout != 10*time.Second {
		t.Fatalf("RedisReadTimeout = %v, want 10s", cfg.RedisReadTimeout)
	}
	if cfg.SlowSQLThreshold != time.Second {
		t.Fatalf("SlowSQLThreshold = %v, want 1s", cfg.SlowSQLThreshold)
	}
}

func TestParseAES256Key(t *testing.T) {
	if _, err := parseAES256Key("01234567890123456789012345678901"); err != nil {
		t.Fatalf("valid 32-byte key rejected: %v", err)
	}
	if _, err := parseAES256Key("too-short"); err == nil {
		t.Fatal("expected invalid key error")
	}
}

func TestValidateAcceptsStrongProductionConfig(t *testing.T) {
	t.Setenv("PLATFORM_ADMIN_API_KEY", "platform-admin-key-0123456789-strong")
	t.Setenv("POSTGRES_PASSWORD", "postgres-password-0123456789-strong")
	t.Setenv("APP_DB_PASSWORD", "app-database-password-0123456789-strong")
	cfg := Config{
		AppEnv:            "production",
		JWTSecret:         "jwt-secret-0123456789-abcdefghijklmnopqrstuvwxyz",
		RedisPassword:     "redis-password-0123456789-strong",
		AIEncryptionKey:   "01234567890123456789012345678901",
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    1 << 20,
		ShutdownTimeout:   30 * time.Second,
	}
	if err := cfg.Validate(); err != nil {
		t.Fatalf("strong production config rejected: %v", err)
	}
}

func TestValidateRejectsProductionTemplatePlaceholders(t *testing.T) {
	t.Setenv("PLATFORM_ADMIN_API_KEY", "REPLACE_WITH_RANDOM_32_BYTE_HEX")
	t.Setenv("POSTGRES_PASSWORD", "REPLACE_WITH_RANDOM_32_BYTE_HEX")
	t.Setenv("APP_DB_PASSWORD", "REPLACE_WITH_RANDOM_32_BYTE_HEX")
	cfg := Config{AppEnv: "production", JWTSecret: "REPLACE_WITH_RANDOM_32_BYTE_HEX", RedisPassword: "REPLACE_WITH_RANDOM_32_BYTE_HEX"}
	if err := cfg.Validate(); err == nil {
		t.Fatal("expected placeholder secrets to be rejected")
	}
}
