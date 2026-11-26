// Package config 集中定义、加载并校验应用配置。
package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/hayobert/omnidesk-ai/internal/common/security"
)

// Config 是应用配置的完整快照，由 Load 从环境变量读取。
type Config struct {
	AppEnv            string
	AppName           string
	AppPort           string
	LogLevel          string
	ReadHeaderTimeout time.Duration
	ReadTimeout       time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxHeaderBytes    int
	ShutdownTimeout   time.Duration
	SlowSQLThreshold  time.Duration

	PostgresDSN      string
	PostgresMaxOpen  int
	PostgresMaxIdle  int
	PostgresConnLife time.Duration

	JWTSecret     string
	JWTIssuer     string
	JWTAudience   string
	JWTAccessTTL  time.Duration
	JWTRefreshTTL time.Duration

	RedisAddr          string
	RedisPassword      string
	RedisDB            int
	RedisReadTimeout   time.Duration
	RedisStream        string
	VisitorTokenTTL    time.Duration
	OutboxPollInterval time.Duration

	AIEncryptionKey       string
	AIWorkerEnabled       bool
	AIWorkerGroup         string
	AIWorkerBlock         time.Duration
	AIWorkerClaimIdle     time.Duration
	AIRunTimeout          time.Duration
	AIWorkerMaxAttempts   int
	WorkflowWorkerEnabled bool
}

// Load 读取环境变量并返回带有默认值的配置。
func Load() Config {
	appEnv := env("APP_ENV", "development")
	defaultLogLevel := "debug"
	if strings.EqualFold(appEnv, "production") {
		defaultLogLevel = "info"
	}
	host := env("POSTGRES_HOST", "127.0.0.1")
	port := env("POSTGRES_PORT", "5432")
	user := env("POSTGRES_USER", "omnidesk")
	password := env("POSTGRES_PASSWORD", "change-me")
	dbname := env("POSTGRES_DB", "omnidesk")
	sslmode := env("POSTGRES_SSLMODE", "disable")
	timezone := env("POSTGRES_TIMEZONE", "UTC")

	dsn := fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s TimeZone=%s",
		host, port, user, password, dbname, sslmode, timezone,
	)

	return Config{
		AppEnv:                appEnv,
		AppName:               env("APP_NAME", "omnidesk-api"),
		AppPort:               env("APP_PORT", "8080"),
		LogLevel:              env("LOG_LEVEL", defaultLogLevel),
		ReadHeaderTimeout:     duration("APP_READ_HEADER_TIMEOUT", 5*time.Second),
		ReadTimeout:           duration("APP_READ_TIMEOUT", 15*time.Second),
		WriteTimeout:          duration("APP_WRITE_TIMEOUT", 30*time.Second),
		IdleTimeout:           duration("APP_IDLE_TIMEOUT", 60*time.Second),
		MaxHeaderBytes:        integer("APP_MAX_HEADER_BYTES", 1<<20),
		ShutdownTimeout:       duration("APP_SHUTDOWN_TIMEOUT", 10*time.Second),
		SlowSQLThreshold:      duration("APP_SLOW_SQL_THRESHOLD", time.Second),
		PostgresDSN:           dsn,
		PostgresMaxOpen:       integer("POSTGRES_MAX_OPEN_CONNS", 25),
		PostgresMaxIdle:       integer("POSTGRES_MAX_IDLE_CONNS", 10),
		PostgresConnLife:      duration("POSTGRES_CONN_MAX_LIFETIME", 30*time.Minute),
		JWTSecret:             os.Getenv("JWT_SECRET"),
		JWTIssuer:             env("JWT_ISSUER", "omnidesk-ai"),
		JWTAudience:           env("JWT_AUDIENCE", "omnidesk-api"),
		JWTAccessTTL:          duration("JWT_ACCESS_TTL", 15*time.Minute),
		JWTRefreshTTL:         duration("JWT_REFRESH_TTL", 30*24*time.Hour),
		RedisAddr:             env("REDIS_ADDR", "127.0.0.1:6379"),
		RedisPassword:         os.Getenv("REDIS_PASSWORD"),
		RedisDB:               integer("REDIS_DB", 0),
		RedisReadTimeout:      duration("REDIS_READ_TIMEOUT", 10*time.Second),
		RedisStream:           env("REDIS_STREAM", "omnidesk:events"),
		VisitorTokenTTL:       duration("VISITOR_TOKEN_TTL", 30*24*time.Hour),
		OutboxPollInterval:    duration("OUTBOX_POLL_INTERVAL", time.Second),
		AIEncryptionKey:       os.Getenv("AI_CREDENTIALS_ENCRYPTION_KEY"),
		AIWorkerEnabled:       boolean("AI_WORKER_ENABLED", true),
		AIWorkerGroup:         env("AI_WORKER_GROUP", "omnidesk-ai"),
		AIWorkerBlock:         duration("AI_WORKER_BLOCK", 5*time.Second),
		AIWorkerClaimIdle:     duration("AI_WORKER_CLAIM_IDLE", 180*time.Second),
		AIRunTimeout:          duration("AI_RUN_TIMEOUT", 90*time.Second),
		AIWorkerMaxAttempts:   integer("AI_WORKER_MAX_ATTEMPTS", 3),
		WorkflowWorkerEnabled: boolean("WORKFLOW_WORKER_ENABLED", true),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func integer(key string, fallback int) int {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 {
		return fallback
	}
	return n
}

func duration(key string, fallback time.Duration) time.Duration {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback
	}
	d, err := time.ParseDuration(raw)
	if err != nil {
		return fallback
	}
	return d
}

func boolean(key string, fallback bool) bool {
	raw := strings.ToLower(strings.TrimSpace(os.Getenv(key)))
	if raw == "" {
		return fallback
	}
	switch raw {
	case "1", "true", "yes", "on":
		return true
	case "0", "false", "no", "off":
		return false
	default:
		return fallback
	}
}

// Validate rejects unsafe production configuration before the API starts.
// Development remains permissive so local contributors can bootstrap services.
func (c Config) Validate() error {
	if strings.ToLower(strings.TrimSpace(c.AppEnv)) != "production" {
		return nil
	}
	if len(strings.TrimSpace(c.JWTSecret)) < 32 || isPlaceholder(c.JWTSecret) {
		return fmt.Errorf("JWT_SECRET must be at least 32 characters of random material in production")
	}
	if len(strings.TrimSpace(os.Getenv("PLATFORM_ADMIN_API_KEY"))) < 32 || isPlaceholder(os.Getenv("PLATFORM_ADMIN_API_KEY")) {
		return fmt.Errorf("PLATFORM_ADMIN_API_KEY must be configured with at least 32 random characters in production")
	}
	for _, item := range []struct{ name, value string }{
		{"POSTGRES_PASSWORD", os.Getenv("POSTGRES_PASSWORD")},
		{"APP_DB_PASSWORD", os.Getenv("APP_DB_PASSWORD")},
		{"REDIS_PASSWORD", c.RedisPassword},
	} {
		if len(item.value) < 24 || isPlaceholder(item.value) {
			return fmt.Errorf("%s must be configured with at least 24 characters in production", item.name)
		}
	}
	if _, err := parseAES256Key(c.AIEncryptionKey); err != nil {
		return fmt.Errorf("AI_CREDENTIALS_ENCRYPTION_KEY: %w", err)
	}
	if c.ReadHeaderTimeout < time.Second || c.ReadTimeout < time.Second ||
		c.WriteTimeout < time.Second || c.IdleTimeout < time.Second || c.ShutdownTimeout < time.Second {
		return fmt.Errorf("HTTP and shutdown timeouts must be at least one second")
	}
	if c.MaxHeaderBytes < 1024 {
		return fmt.Errorf("APP_MAX_HEADER_BYTES must be at least 1024")
	}
	return nil
}

// parseAES256Key 复用安全包的密钥解析，但保留配置校验原有的错误文案。
func parseAES256Key(raw string) ([]byte, error) {
	key, err := security.ParseAES256Key(raw)
	if err != nil {
		return nil, fmt.Errorf("must be 32 raw bytes, 64 hex characters, or base64-encoded 32 bytes")
	}
	return key, nil
}

func isPlaceholder(value string) bool {
	value = strings.ToLower(strings.TrimSpace(value))
	return strings.Contains(value, "replace") || strings.Contains(value, "change-me") || strings.Contains(value, "change-this") || value == "password" || value == "secret"
}
