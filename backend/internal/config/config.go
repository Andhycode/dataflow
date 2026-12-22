package config

import (
	"bytes"
	"fmt"
	"net/mail"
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
	defaultJWTTTL          = 1 * time.Hour
	minJWTSecretBytes      = 32
)

// placeholderJWTSecret adalah nilai contoh yang tidak boleh digunakan dalam produksi.
var placeholderJWTSecret = []byte("ganti-dengan-secret-acak-minimal-32-byte")

// Config berisi konfigurasi runtime backend.
type Config struct {
	Env                 string
	HTTPAddr            string
	DatabaseURL         string
	JWTSecret           string
	JWTTTL              time.Duration
	BootstrapAdminEmail string
	DBMaxConns          int32
	DBMinConns          int32
	ShutdownTimeout     time.Duration
}

// Load membaca konfigurasi dari environment variable.
func Load() (Config, error) {
	cfg := Config{
		Env:             envOrDefault("APP_ENV", "development"),
		HTTPAddr:        envOrDefault("HTTP_ADDR", defaultHTTPAddr),
		DatabaseURL:     strings.TrimSpace(os.Getenv("DATABASE_URL")),
		JWTSecret:       strings.TrimSpace(os.Getenv("JWT_SECRET")),
		ShutdownTimeout: defaultShutdownTimeout,
		JWTTTL:          defaultJWTTTL,
	}

	if cfg.DatabaseURL == "" {
		return Config{}, fmt.Errorf("DATABASE_URL wajib diatur")
	}

	bootstrapEmail, err := normalizeOptionalEmail(os.Getenv("BOOTSTRAP_ADMIN_EMAIL"))
	if err != nil {
		return Config{}, err
	}
	cfg.BootstrapAdminEmail = bootstrapEmail

	// Validasi JWT_SECRET: minimal panjang dan tidak boleh nilai placeholder.
	if len(cfg.JWTSecret) < minJWTSecretBytes {
		return Config{}, fmt.Errorf("JWT_SECRET wajib diatur minimal %d byte", minJWTSecretBytes)
	}
	if cfg.Env == "production" && bytes.Equal([]byte(cfg.JWTSecret), placeholderJWTSecret) {
		return Config{}, fmt.Errorf("JWT_SECRET tidak boleh menggunakan nilai placeholder dalam produksi")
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

	shutdownTimeout, err := durationEnv("SHUTDOWN_TIMEOUT", defaultShutdownTimeout)
	if err != nil {
		return Config{}, err
	}
	cfg.ShutdownTimeout = shutdownTimeout

	jwtTTL, err := durationEnv("JWT_TTL", defaultJWTTTL)
	if err != nil {
		return Config{}, err
	}
	cfg.JWTTTL = jwtTTL

	return cfg, nil
}

func envOrDefault(key, fallback string) string {
	value := strings.TrimSpace(os.Getenv(key))
	if value == "" {
		return fallback
	}
	return value
}

func normalizeOptionalEmail(raw string) (string, error) {
	email := strings.ToLower(strings.TrimSpace(raw))
	if email == "" {
		return "", nil
	}
	if len(email) > 254 || !strings.Contains(email, "@") {
		return "", fmt.Errorf("BOOTSTRAP_ADMIN_EMAIL tidak valid")
	}
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return "", fmt.Errorf("BOOTSTRAP_ADMIN_EMAIL tidak valid")
	}
	return email, nil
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

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("%s tidak valid: %w", key, err)
	}
	if value <= 0 {
		return 0, fmt.Errorf("%s harus lebih dari 0", key)
	}
	return value, nil
}
