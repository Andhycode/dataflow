package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	defaultHTTPAddr        = ":8080"
	defaultDBMaxConns      = 5
	defaultDBMinConns      = 1
	maxAllowedDBConns      = 5
	defaultShutdownTimeout = 10 * time.Second
)

// Config berisi konfigurasi runtime backend.
type Config struct {
	Env             string
	HTTPAddr        string
	DatabaseURL     string
	DBMaxConns      int32
	DBMinConns      int32
	ShutdownTimeout time.Duration
}

// Load membaca konfigurasi dari environment variable.
func Load() (Config, error) {
	cfg := Config{
		Env:             envOrDefault("APP_ENV", "development"),
		HTTPAddr:        envOrDefault("HTTP_ADDR", defaultHTTPAddr),
		DatabaseURL:     strings.TrimSpace(os.Getenv("DATABASE_URL")),
		ShutdownTimeout: defaultShutdownTimeout,
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL wajib diatur")
	}

	maxConns, err := intEnv("DB_MAX_CONNS", defaultDBMaxConns)
	if err != nil {
		return Config{}, err
	}
	if maxConns < 1 || maxConns > maxAllowedDBConns {
		return Config{}, fmt.Errorf("DB_MAX_CONNS harus 1-%d", maxAllowedDBConns)
	}
	cfg.DBMaxConns = int32(maxConns)

	minConns, err := intEnv("DB_MIN_CONNS", defaultDBMinConns)
	if err != nil {
		return Config{}, err
	}
	if minConns < 0 || minConns > maxConns {
		return Config{}, fmt.Errorf("DB_MIN_CONNS harus 0-%d", maxConns)
	}
	cfg.DBMinConns = int32(minConns)

	if raw := strings.TrimSpace(os.Getenv("SHUTDOWN_TIMEOUT")); raw != "" {
		timeout, err := time.ParseDuration(raw)
		if err != nil {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT tidak valid: %w", err)
		}
		if timeout <= 0 {
			return Config{}, fmt.Errorf("SHUTDOWN_TIMEOUT harus lebih dari 0")
		}
		cfg.ShutdownTimeout = timeout
	}

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func intEnv(key string, fallback int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s harus berupa angka", key)
	}
	return value, nil
}
