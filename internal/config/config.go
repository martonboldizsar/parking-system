package config

import (
	"fmt"
	"os"
	"time"
)

// Config holds all runtime configuration loaded from environment variables.
type Config struct {
	Port            string
	DatabaseURL     string
	JWTSecret       string
	JWTExpiry       time.Duration
	UnifiURL        string // e.g. https://192.168.1.1
	UnifiAPIToken   string // local Access API token
	IntegrationMode string // "native" | "noop"
	LogLevel        string // "debug" | "info" | "warn" | "error"
	ReadTimeout     time.Duration
	WriteTimeout    time.Duration
	StaleSessionAge time.Duration // flag sessions older than this for review
}

func Load() (*Config, error) {
	cfg := &Config{
		Port:            getEnv("PORT", "8080"),
		DatabaseURL:     getEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/parking?sslmode=disable"),
		JWTSecret:       getEnv("JWT_SECRET", ""),
		UnifiURL:        getEnv("UNIFI_URL", "https://192.168.1.1"),
		UnifiAPIToken:   getEnv("UNIFI_API_TOKEN", ""),
		IntegrationMode: getEnv("INTEGRATION_MODE", "noop"),
		LogLevel:        getEnv("LOG_LEVEL", "info"),
	}

	if cfg.JWTSecret == "" {
		return nil, fmt.Errorf("JWT_SECRET environment variable is required")
	}

	var err error
	if cfg.JWTExpiry, err = time.ParseDuration(getEnv("JWT_EXPIRY", "24h")); err != nil {
		return nil, fmt.Errorf("invalid JWT_EXPIRY: %w", err)
	}
	if cfg.ReadTimeout, err = time.ParseDuration(getEnv("HTTP_READ_TIMEOUT", "10s")); err != nil {
		return nil, fmt.Errorf("invalid HTTP_READ_TIMEOUT: %w", err)
	}
	if cfg.WriteTimeout, err = time.ParseDuration(getEnv("HTTP_WRITE_TIMEOUT", "30s")); err != nil {
		return nil, fmt.Errorf("invalid HTTP_WRITE_TIMEOUT: %w", err)
	}
	if cfg.StaleSessionAge, err = time.ParseDuration(getEnv("STALE_SESSION_AGE", "24h")); err != nil {
		return nil, fmt.Errorf("invalid STALE_SESSION_AGE: %w", err)
	}

	return cfg, nil
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
