package config

import (
	"testing"
	"time"
)

func TestLoadDefaults(t *testing.T) {
	t.Setenv("APP_ENV", "")
	t.Setenv("HTTP_ADDR", "")
	t.Setenv("DATABASE_URL", "postgres://dataflow:pass@127.0.0.1:5432/dataflow?sslmode=disable")
	t.Setenv("DB_MAX_CONNS", "")
	t.Setenv("DB_MIN_CONNS", "")
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("JWT_TTL", "")
	t.Setenv("SHUTDOWN_TIMEOUT", "")
	t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.BootstrapAdminEmail != "" {
		t.Errorf("BootstrapAdminEmail = %q, want kosong", cfg.BootstrapAdminEmail)
	}
	if cfg.Env != "development" {
		t.Errorf("Env = %q, want development", cfg.Env)
	}
	if cfg.HTTPAddr != ":8080" {
		t.Errorf("HTTPAddr = %q, want :8080", cfg.HTTPAddr)
	}
	if cfg.DBMaxConns != 5 {
		t.Errorf("DBMaxConns = %d, want 5", cfg.DBMaxConns)
	}
	if cfg.DBMinConns != 1 {
		t.Errorf("DBMinConns = %d, want 1", cfg.DBMinConns)
	}
	if cfg.ShutdownTimeout != 10*time.Second {
		t.Errorf("ShutdownTimeout = %v, want 10s", cfg.ShutdownTimeout)
	}
	if cfg.JWTTTL != time.Hour {
		t.Errorf("JWTTTL = %v, want 1h", cfg.JWTTTL)
	}
}

func TestLoadOverrides(t *testing.T) {
	t.Setenv("APP_ENV", "production")
	t.Setenv("HTTP_ADDR", "127.0.0.1:9090")
	t.Setenv("DATABASE_URL", "postgres://u:p@localhost:5432/db?sslmode=disable")
	t.Setenv("DB_MAX_CONNS", "3")
	t.Setenv("DB_MIN_CONNS", "2")
	t.Setenv("JWT_SECRET", "0123456789abcdef0123456789abcdef")
	t.Setenv("JWT_TTL", " 2h ")
	t.Setenv("SHUTDOWN_TIMEOUT", " 5s ")
	t.Setenv("BOOTSTRAP_ADMIN_EMAIL", " Admin@Example.COM ")

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if cfg.BootstrapAdminEmail != "admin@example.com" {
		t.Errorf("BootstrapAdminEmail = %q, want admin@example.com", cfg.BootstrapAdminEmail)
	}
	if cfg.Env != "production" || cfg.HTTPAddr != "127.0.0.1:9090" {
		t.Errorf("unexpected env/addr: %q %q", cfg.Env, cfg.HTTPAddr)
	}
	if cfg.DBMaxConns != 3 || cfg.DBMinConns != 2 {
		t.Errorf("unexpected pool config: max=%d min=%d", cfg.DBMaxConns, cfg.DBMinConns)
	}
	if cfg.ShutdownTimeout != 5*time.Second {
		t.Errorf("ShutdownTimeout = %v, want 5s", cfg.ShutdownTimeout)
	}
	if cfg.JWTSecret != "0123456789abcdef0123456789abcdef" {
		t.Errorf("JWTSecret tidak terbaca dari env")
	}
	if cfg.JWTTTL != 2*time.Hour {
		t.Errorf("JWTTTL = %v, want 2h", cfg.JWTTTL)
	}
}

func TestLoadMissingDatabaseURL(t *testing.T) {
	t.Setenv("DATABASE_URL", "   ")

	if _, err := Load(); err == nil {
		t.Fatal("Load() error = nil, want error")
	}
}

func TestLoadJWTSecretValidation(t *testing.T) {
	validURL := "postgres://u:p@localhost:5432/db?sslmode=disable"

	tests := []struct {
		name    string
		env     map[string]string
		wantErr bool
	}{
		{
			name: "jwt secret kurang dari 32 byte",
			env: map[string]string{
				"DATABASE_URL": validURL,
				"JWT_SECRET":   "pendek",
			},
			wantErr: true,
		},
		{
			name: "jwt secret tepat 32 byte diterima",
			env: map[string]string{
				"DATABASE_URL": validURL,
				"JWT_SECRET":   "0123456789abcdef0123456789abcdef",
			},
			wantErr: false,
		},
		{
			name: "produksi dengan jwt secret placeholder ditolak",
			env: map[string]string{
				"APP_ENV":      "production",
				"DATABASE_URL": validURL,
				"JWT_SECRET":   "ganti-dengan-secret-acak-minimal-32-byte",
			},
			wantErr: true,
		},
		{
			name: "produksi dengan jwt secret valid diterima",
			env: map[string]string{
				"APP_ENV":      "production",
				"DATABASE_URL": validURL,
				"JWT_SECRET":   "0123456789abcdef0123456789abcdef",
			},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("APP_ENV", "")
			t.Setenv("HTTP_ADDR", "")
			t.Setenv("DB_MAX_CONNS", "")
			t.Setenv("DB_MIN_CONNS", "")
			t.Setenv("JWT_TTL", "")
			t.Setenv("SHUTDOWN_TIMEOUT", "")
			t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "")
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			_, err := Load()
			if tt.wantErr && err == nil {
				t.Fatal("Load() error = nil, want error")
			}
			if !tt.wantErr && err != nil {
				t.Fatalf("Load() error = %v, want nil", err)
			}
		})
	}
}

func TestLoadInvalidValues(t *testing.T) {
	validURL := "postgres://u:p@localhost:5432/db?sslmode=disable"

	tests := []struct {
		name string
		env  map[string]string
	}{
		{
			name: "max conns melebihi batas",
			env:  map[string]string{"DATABASE_URL": validURL, "DB_MAX_CONNS": "6"},
		},
		{
			name: "max conns bukan angka",
			env:  map[string]string{"DATABASE_URL": validURL, "DB_MAX_CONNS": "abc"},
		},
		{
			name: "min conns lebih besar dari max",
			env:  map[string]string{"DATABASE_URL": validURL, "DB_MAX_CONNS": "2", "DB_MIN_CONNS": "3"},
		},
		{
			name: "shutdown timeout tidak valid",
			env:  map[string]string{"DATABASE_URL": validURL, "SHUTDOWN_TIMEOUT": "sepuluh"},
		},
		{
			name: "shutdown timeout nol",
			env:  map[string]string{"DATABASE_URL": validURL, "SHUTDOWN_TIMEOUT": "0s"},
		},
		{
			name: "jwt ttl tidak valid",
			env:  map[string]string{"DATABASE_URL": validURL, "JWT_TTL": "satu-jam"},
		},
		{
			name: "jwt ttl nol",
			env:  map[string]string{"DATABASE_URL": validURL, "JWT_TTL": "0s"},
		},
		{
			name: "bootstrap admin email tidak valid",
			env:  map[string]string{"DATABASE_URL": validURL, "BOOTSTRAP_ADMIN_EMAIL": "bukan-email"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("DB_MAX_CONNS", "")
			t.Setenv("DB_MIN_CONNS", "")
			t.Setenv("JWT_TTL", "")
			t.Setenv("SHUTDOWN_TIMEOUT", "")
			t.Setenv("BOOTSTRAP_ADMIN_EMAIL", "")
			for key, value := range tt.env {
				t.Setenv(key, value)
			}
			if _, err := Load(); err == nil {
				t.Fatal("Load() error = nil, want error")
			}
		})
	}
}
