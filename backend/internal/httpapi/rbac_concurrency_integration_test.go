package httpapi_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"testing"
	"time"

	"dataflow/internal/auth"
	"dataflow/internal/database"
	"dataflow/migrations"
)

// TestRBACConcurrentLastAdminIntegration memastikan dua demosi admin yang
// dijalankan bersamaan tidak dapat menghabiskan seluruh admin. Urutan eksekusi
// ditentukan oleh pg_advisory_xact_lock di service, sehingga hasilnya
// deterministik: satu sukses, satu ErrLastAdmin, dan tepat satu admin tersisa.
func TestRBACConcurrentLastAdminIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; integration test konkurensi RBAC dilewati")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, databaseURL, 4, 1)
	if err != nil {
		t.Fatalf("NewPool() error = %v", err)
	}
	t.Cleanup(pool.Close)

	requireTestDatabase(t, ctx, pool)

	if err := database.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	prefix := fmt.Sprintf("rbac-race-it-%d-", time.Now().UnixNano())
	emailA := prefix + "admin-a@example.com"
	emailB := prefix + "admin-b@example.com"
	const password = "rahasia123"

	// Isolasi baseline: turunkan sementara admin fixture lain agar hanya dua
	// admin dari test ini yang terhitung, lalu pulihkan saat cleanup.
	var otherAdminIDs []int64
	rows, err := pool.Query(ctx, `SELECT id FROM users WHERE role = 'admin' AND email NOT LIKE $1`, prefix+"%")
	if err != nil {
		t.Fatalf("query admin lain: %v", err)
	}
	for rows.Next() {
		var id int64
		if err := rows.Scan(&id); err != nil {
			rows.Close()
			t.Fatalf("scan admin lain: %v", err)
		}
		otherAdminIDs = append(otherAdminIDs, id)
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		t.Fatalf("iterasi admin lain: %v", err)
	}
	rows.Close()
	for _, id := range otherAdminIDs {
		if _, err := pool.Exec(ctx, `UPDATE users SET role = 'viewer' WHERE id = $1`, id); err != nil {
			t.Fatalf("turunkan admin fixture lain %d: %v", id, err)
		}
	}
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE email LIKE $1`, prefix+"%"); err != nil {
			t.Errorf("cleanup users RBAC konkurensi gagal: %v", err)
		}
		for _, id := range otherAdminIDs {
			if _, err := pool.Exec(cleanupCtx, `UPDATE users SET role = 'admin' WHERE id = $1`, id); err != nil {
				t.Errorf("pulihkan admin fixture lain %d gagal: %v", id, err)
			}
		}
	})

	service, err := auth.NewService(pool, strings.Repeat("c", 32), time.Hour)
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	userA, err := service.Register(ctx, emailA, password)
	if err != nil {
		t.Fatalf("register user A: %v", err)
	}
	userB, err := service.Register(ctx, emailB, password)
	if err != nil {
		t.Fatalf("register user B: %v", err)
	}
	for _, user := range []auth.User{userA, userB} {
		if _, err := service.UpdateUserRole(ctx, user.ID, auth.RoleAdmin); err != nil {
			t.Fatalf("promosikan %s menjadi admin: %v", user.Email, err)
		}
	}

	start := make(chan struct{})
	errs := make([]error, 2)
	var wg sync.WaitGroup
	for i, id := range []int64{userA.ID, userB.ID} {
		wg.Add(1)
		go func(index int, targetID int64) {
			defer wg.Done()
			<-start
			_, err := service.UpdateUserRole(ctx, targetID, auth.RoleViewer)
			errs[index] = err
		}(i, id)
	}
	close(start)
	wg.Wait()

	successes := 0
	lastAdminErrors := 0
	for i, err := range errs {
		switch {
		case err == nil:
			successes++
		case errors.Is(err, auth.ErrLastAdmin):
			lastAdminErrors++
		default:
			t.Errorf("goroutine %d error tak terduga: %v", i, err)
		}
	}
	if successes != 1 || lastAdminErrors != 1 {
		t.Fatalf("demosi bersamaan: sukses=%d LAST_ADMIN=%d, want 1 dan 1 (errors=%v)", successes, lastAdminErrors, errs)
	}

	var adminCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE role = 'admin'`).Scan(&adminCount); err != nil {
		t.Fatalf("hitung admin tersisa: %v", err)
	}
	if adminCount != 1 {
		t.Fatalf("jumlah admin tersisa = %d, want 1", adminCount)
	}
}
