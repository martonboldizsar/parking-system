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
	UnifiAPIBaseURL string // optional explicit API base URL override
	UnifiWSURL      string // optional explicit websocket URL override
	UnifiUnlockURL  string // optional explicit unlock URL template override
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
		UnifiAPIBaseURL: getEnv("UNIFI_API_BASE_URL", ""),
		UnifiWSURL:      getEnv("UNIFI_WS_URL", ""),
		UnifiUnlockURL:  getEnv("UNIFI_UNLOCK_URL_TEMPLATE", ""),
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
	// Prefer READ/WRITE_TIMEOUT to match compose/docs; keep HTTP_* fallback for compatibility.
	readTimeout := os.Getenv("READ_TIMEOUT")
	if readTimeout == "" {
		readTimeout = getEnv("HTTP_READ_TIMEOUT", "10s")
	}
	if cfg.ReadTimeout, err = time.ParseDuration(readTimeout); err != nil {
		return nil, fmt.Errorf("invalid READ_TIMEOUT/HTTP_READ_TIMEOUT: %w", err)
	}

	writeTimeout := os.Getenv("WRITE_TIMEOUT")
	if writeTimeout == "" {
		writeTimeout = getEnv("HTTP_WRITE_TIMEOUT", "30s")
	}
	if cfg.WriteTimeout, err = time.ParseDuration(writeTimeout); err != nil {
		return nil, fmt.Errorf("invalid WRITE_TIMEOUT/HTTP_WRITE_TIMEOUT: %w", err)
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
