package httpapi_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

const allowedIntegrationDatabase = "dataflow_test"

// requireTestDatabase memastikan koneksi menunjuk database test yang
// diizinkan sebelum test menjalankan migrasi atau mengubah data.
func requireTestDatabase(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	var databaseName string
	if err := pool.QueryRow(ctx, `SELECT current_database()`).Scan(&databaseName); err != nil {
		t.Fatalf("cek current_database(): %v", err)
	}
	if databaseName != allowedIntegrationDatabase {
		t.Fatalf(
			"TEST_DATABASE_URL menunjuk database tidak aman %q; integration test hanya boleh memakai database %q",
			databaseName,
			allowedIntegrationDatabase,
		)
	}
}
