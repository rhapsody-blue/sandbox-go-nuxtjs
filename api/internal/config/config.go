// Package config reads the API settings from environment variables.
package config

import (
	"fmt"
	"log/slog"
	"os"
)

// Config holds the API settings.
type Config struct {
	// Port is the TCP port the HTTP server listens on (PORT, default 8080).
	Port string
	// LogLevel is the minimum slog level (LOG_LEVEL: debug, info, warn, error; default info).
	LogLevel slog.Level
	// DatabaseURL is the PostgreSQL connection string (DATABASE_URL).
	DatabaseURL string
}

// Load reads the settings from the environment.
func Load() (Config, error) {
	cfg := Config{
		Port:        getenv("PORT", "8080"),
		DatabaseURL: os.Getenv("DATABASE_URL"),
	}
	if err := cfg.LogLevel.UnmarshalText([]byte(getenv("LOG_LEVEL", "info"))); err != nil {
		return Config{}, fmt.Errorf("invalid LOG_LEVEL: %w", err)
	}
	return cfg, nil
}

func getenv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}
