package database

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log"
	"path"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	migrationLockKey int64 = 0x64617461666c6f77 // "dataflow"
	unlockTimeout          = 5 * time.Second
	rollbackTimeout        = 5 * time.Second
)

var migrationFileName = regexp.MustCompile(`^[0-9]{3}_[a-z0-9_]+\.sql$`)

// Migrate menerapkan file .sql dari fsys secara berurutan. Setiap migrasi
// dicatat di schema_migrations dan dijalankan dalam transaksi sendiri.
func Migrate(ctx context.Context, pool *pgxpool.Pool, fsys fs.FS) error {
	files, err := migrationFiles(fsys)
	if err != nil {
		return err
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("ambil koneksi migrasi: %w", err)
	}
	defer conn.Release()

	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock($1)`, migrationLockKey); err != nil {
		return fmt.Errorf("ambil advisory lock migrasi: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), unlockTimeout)
		defer cancel()
		if _, err := conn.Exec(unlockCtx, `SELECT pg_advisory_unlock($1)`, migrationLockKey); err != nil {
			log.Printf("lepas advisory lock migrasi gagal: %v", err)
		}
	}()

	if _, err := conn.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("buat tabel schema_migrations: %w", err)
	}

	for _, name := range files {
		var applied bool
		if err := conn.QueryRow(ctx,
			`SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE version = $1)`,
			name,
		).Scan(&applied); err != nil {
			return fmt.Errorf("cek migrasi %s: %w", name, err)
		}
		if applied {
			continue
		}

		if err := applyMigration(ctx, conn, fsys, name); err != nil {
			return err
		}

		log.Printf("migrasi diterapkan: %s", name)
	}

	return nil
}

func applyMigration(ctx context.Context, conn *pgxpool.Conn, fsys fs.FS, name string) error {
	content, err := fs.ReadFile(fsys, name)
	if err != nil {
		return fmt.Errorf("baca migrasi %s: %w", name, err)
	}

	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi migrasi %s: %w", name, err)
	}
	defer func() {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), rollbackTimeout)
		defer cancel()
		if err := tx.Rollback(rollbackCtx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("rollback transaksi migrasi %s gagal: %v", name, err)
		}
	}()

	// File migrasi berisi banyak statement SQL, jadi gunakan simple protocol.
	if _, err := tx.Exec(ctx, string(content), pgx.QueryExecModeSimpleProtocol); err != nil {
		return fmt.Errorf("terapkan migrasi %s: %w", name, err)
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO schema_migrations (version) VALUES ($1)`,
		name,
	); err != nil {
		return fmt.Errorf("catat migrasi %s: %w", name, err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit migrasi %s: %w", name, err)
	}

	return nil
}

func migrationFiles(fsys fs.FS) ([]string, error) {
	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("baca direktori migrasi: %w", err)
	}

	files := make([]string, 0, len(entries))
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".sql") {
			if !migrationFileName.MatchString(name) {
				return nil, fmt.Errorf("nama file migrasi tidak valid: %q (harus format tiga digit, mis. 001_init.sql)", name)
			}
			files = append(files, name)
		}
	}
	sort.Slice(files, func(i, j int) bool {
		return path.Clean(files[i]) < path.Clean(files[j])
	})
	return files, nil
}
