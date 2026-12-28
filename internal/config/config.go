// Package config reads service settings from the environment.
package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// Config holds the settings shared by the commands.
type Config struct {
	Addr              string
	BaseURL           string
	DatabasePath      string
	ReadHeaderTimeout time.Duration
	ShutdownTimeout   time.Duration
}

// Load reads the environment and falls back to local defaults.
func Load() (Config, error) {
	cfg := Config{
		Addr:         env("ADDR", "localhost:8080"),
		DatabasePath: env("DATABASE_PATH", "shortener.db"),
	}
	cfg.BaseURL = strings.TrimSuffix(env("BASE_URL", "http://"+cfg.Addr), "/")

	var err error
	if cfg.ReadHeaderTimeout, err = envDuration("READ_HEADER_TIMEOUT", 5*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = envDuration("SHUTDOWN_TIMEOUT", 3*time.Second); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

func envDuration(key string, fallback time.Duration) (time.Duration, error) {
	raw := os.Getenv(key)
	if raw == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("parse %s: %w", key, err)
	}
	return value, nil
}
