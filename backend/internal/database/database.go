package database

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	startupPingTimeout = 5 * time.Second
	maxConnLifetime    = 30 * time.Minute
	maxConnIdleTime    = 5 * time.Minute
	healthCheckPeriod  = 1 * time.Minute
	maxPoolConns       = 5
)

// NewPool membuat pgxpool dengan batas koneksi yang sudah divalidasi config,
// lalu memastikan koneksi database dapat dipakai.
func NewPool(ctx context.Context, databaseURL string, maxConns, minConns int32) (*pgxpool.Pool, error) {
	if maxConns < 1 || maxConns > maxPoolConns {
		return nil, fmt.Errorf("MaxConns harus 1-%d", maxPoolConns)
	}
	if minConns < 0 || minConns > maxConns {
		return nil, fmt.Errorf("MinConns harus 0-%d", maxConns)
	}

	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse DATABASE_URL: %w", err)
	}

	poolConfig.MaxConns = maxConns
	poolConfig.MinConns = minConns
	poolConfig.MaxConnLifetime = maxConnLifetime
	poolConfig.MaxConnIdleTime = maxConnIdleTime
	poolConfig.HealthCheckPeriod = healthCheckPeriod

	pool, err := pgxpool.NewWithConfig(ctx, poolConfig)
	if err != nil {
		return nil, fmt.Errorf("buat connection pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, startupPingTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	return pool, nil
}
