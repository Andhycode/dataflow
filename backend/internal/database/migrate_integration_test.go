package database

import (
	"context"
	"os"
	"testing"
	"time"

	"dataflow/migrations"
)

// TestMigrateIntegration membutuhkan database PostgreSQL yang boleh diubah.
// Jalankan dengan:
//
//	TEST_DATABASE_URL=postgres://... go test ./internal/database -run Integration -v
func TestMigrateIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; integration test dilewati")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := NewPool(ctx, databaseURL, 2, 1)
	if err != nil {
		t.Fatalf("NewPool() error = %v", err)
	}
	defer pool.Close()

	var databaseName string
	if err := pool.QueryRow(ctx, `SELECT current_database()`).Scan(&databaseName); err != nil {
		t.Fatalf("cek current_database(): %v", err)
	}
	if databaseName != "dataflow_test" {
		t.Fatalf(
			"TEST_DATABASE_URL menunjuk database tidak aman %q; integration test hanya boleh memakai database %q",
			databaseName,
			"dataflow_test",
		)
	}

	if err := Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatalf("Migrate() pertama error = %v", err)
	}
	if err := Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatalf("Migrate() kedua (idempoten) error = %v", err)
	}

	for _, table := range []string{"users", "records", "schema_migrations", "page_anchor_generations", "page_anchors"} {
		var exists bool
		if err := pool.QueryRow(ctx,
			`SELECT to_regclass($1) IS NOT NULL`,
			table,
		).Scan(&exists); err != nil {
			t.Fatalf("cek tabel %s: %v", table, err)
		}
		if !exists {
			t.Errorf("tabel %s tidak ditemukan setelah migrasi", table)
		}
	}
}
