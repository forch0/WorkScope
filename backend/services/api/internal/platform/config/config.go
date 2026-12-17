// Package config loads environment-based configuration with fail-fast
// validation. Secrets (DATABASE_URL, tokens) must never be logged.
package config

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Env                       string // development | production
	Port                      int
	DatabaseURL               string
	LogLevel                  string
	HTTPTimeout               time.Duration
	ShutdownGracePeriod       time.Duration
	SessionTTL                time.Duration
	CredentialKey             string // base64 key for AES-GCM credential encryption
	UploadDir                 string // shared volume for CSV uploads
	IntelligenceRetentionDays int    // conversation retention window (SECURITY.md)
	OTLPEndpoint              string // OTel trace exporter; empty = tracing disabled
	Version                   string // build stamp injected via -ldflags
}

func Load() (Config, error) {
	cfg := Config{
		Env:                       getEnv("APP_ENV", "development"),
		Port:                      getEnvInt("PORT", 8080),
		DatabaseURL:               os.Getenv("DATABASE_URL"),
		LogLevel:                  getEnv("LOG_LEVEL", "info"),
		HTTPTimeout:               getEnvDuration("HTTP_TIMEOUT", 15*time.Second),
		ShutdownGracePeriod:       getEnvDuration("SHUTDOWN_GRACE_PERIOD", 10*time.Second),
		SessionTTL:                getEnvDuration("SESSION_TTL", 24*time.Hour),
		CredentialKey:             os.Getenv("CREDENTIAL_ENCRYPTION_KEY"),
		UploadDir:                 getEnv("UPLOAD_DIR", "/data/uploads"),
		IntelligenceRetentionDays: getEnvInt("INTELLIGENCE_RETENTION_DAYS", 90),
		OTLPEndpoint:              os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT"),
		Version:                   "dev", // overridden by -ldflags -X main.version
	}
	return cfg, cfg.validate()
}

func (c Config) validate() error {
	if c.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	if c.Port < 1 || c.Port > 65535 {
		return fmt.Errorf("PORT %d out of range", c.Port)
	}
	if c.CredentialKey == "" {
		return errors.New("CREDENTIAL_ENCRYPTION_KEY is required")
	}
	return nil
}

func (c Config) Production() bool { return c.Env == "production" }

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func getEnvDuration(key string, fallback time.Duration) time.Duration {
	if v := os.Getenv(key); v != "" {
		if d, err := time.ParseDuration(v); err == nil {
			return d
		}
	}
	return fallback
}
