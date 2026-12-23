package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"dataflow/internal/auth"
	"dataflow/internal/database"
	"dataflow/internal/httpapi"
	"dataflow/internal/records"
	"dataflow/migrations"
)

// TestDashboardIntegration membutuhkan database test yang boleh diubah.
func TestDashboardIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; integration test dashboard dilewati")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	pool, err := database.NewPool(ctx, databaseURL, 2, 1)
	if err != nil {
		t.Fatalf("NewPool() error = %v", err)
	}
	t.Cleanup(pool.Close)

	requireTestDatabase(t, ctx, pool)

	if err := database.Migrate(ctx, pool, migrations.FS); err != nil {
		t.Fatalf("Migrate() error = %v", err)
	}

	now := time.Now().UnixNano()
	email := fmt.Sprintf("dashboard-test-%d@example.com", now)
	codePrefix := fmt.Sprintf("DASH-IT-%d-", now)
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM records WHERE code LIKE $1`, codePrefix+"%"); err != nil {
			t.Errorf("cleanup records gagal: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE email = $1`, email); err != nil {
			t.Errorf("cleanup users gagal: %v", err)
		}
	})

	authService, err := auth.NewService(pool, strings.Repeat("d", 32), time.Hour)
	if err != nil {
		t.Fatalf("auth.NewService() error = %v", err)
	}
	if _, err := authService.Register(ctx, email, "rahasia123"); err != nil {
		t.Fatalf("register user test: %v", err)
	}
	login, err := authService.Login(ctx, email, "rahasia123")
	if err != nil {
		t.Fatalf("login user test: %v", err)
	}
	token := login.Token

	baseTime := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
	insertRows := []struct {
		name      string
		category  string
		status    string
		amount    string
		createdAt time.Time
	}{
		{name: "Dashboard Alpha", category: "electronics", status: "active", amount: "10.00", createdAt: baseTime},
		{name: "Dashboard Beta", category: "books", status: "pending", amount: "20.00", createdAt: baseTime.Add(time.Minute)},
		{name: "Dashboard Gamma", category: "fashion", status: "inactive", amount: "30.00", createdAt: baseTime.Add(2 * time.Minute)},
	}
	codes := make([]string, len(insertRows))
	for i, row := range insertRows {
		codes[i] = fmt.Sprintf("%s%02d", codePrefix, i+1)
		var amount pgtype.Numeric
		if err := amount.Scan(row.amount); err != nil {
			t.Fatalf("parse amount %q: %v", row.amount, err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO records (code, name, category, status, amount, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, codes[i], row.name, row.category, row.status, amount, row.createdAt); err != nil {
			t.Fatalf("insert record %d: %v", i, err)
		}
	}

	var wantTotal, wantActive, wantInactive, wantPending int64
	if err := pool.QueryRow(ctx, `
		SELECT
			count(*),
			count(*) FILTER (WHERE status = 'active'),
			count(*) FILTER (WHERE status = 'inactive'),
			count(*) FILTER (WHERE status = 'pending')
		FROM records
	`).Scan(&wantTotal, &wantActive, &wantInactive, &wantPending); err != nil {
		t.Fatalf("hitung expected summary: %v", err)
	}

	var wantBooks int64
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM records WHERE category = 'books'`).Scan(&wantBooks); err != nil {
		t.Fatalf("hitung expected category books: %v", err)
	}

	var wantRecentCodes []string
	recentRows, err := pool.Query(ctx, `
		SELECT code
		FROM records
		ORDER BY created_at DESC, id DESC
		LIMIT 5
	`)
	if err != nil {
		t.Fatalf("query expected recent: %v", err)
	}
	for recentRows.Next() {
		var code string
		if err := recentRows.Scan(&code); err != nil {
			recentRows.Close()
			t.Fatalf("scan expected recent: %v", err)
		}
		wantRecentCodes = append(wantRecentCodes, code)
	}
	if err := recentRows.Err(); err != nil {
		recentRows.Close()
		t.Fatalf("iterasi expected recent: %v", err)
	}
	recentRows.Close()

	router := httpapi.NewRouter(pool, authService, records.NewService(pool))

	// Endpoint wajib dilindungi JWT.
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	assertErrorResponse(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")

	req = httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Errorf("response dashboard memuat password_hash: %s", rec.Body.String())
	}

	var body struct {
		Data records.DashboardResult `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
	}
	if body.Data.Summary.Total != wantTotal || body.Data.Summary.Active != wantActive ||
		body.Data.Summary.Inactive != wantInactive || body.Data.Summary.Pending != wantPending {
		t.Errorf("summary = %+v, want total=%d active=%d inactive=%d pending=%d",
			body.Data.Summary, wantTotal, wantActive, wantInactive, wantPending)
	}
	if len(body.Data.Categories) != 8 || len(body.Data.Statuses) != 3 {
		t.Fatalf("jumlah bucket = categories %d statuses %d", len(body.Data.Categories), len(body.Data.Statuses))
	}
	var gotBooks, gotCategoryTotal, gotStatusTotal int64
	for _, category := range body.Data.Categories {
		gotCategoryTotal += category.Count
		if category.Category == "books" {
			gotBooks = category.Count
		}
	}
	for _, status := range body.Data.Statuses {
		gotStatusTotal += status.Count
	}
	if gotCategoryTotal != wantTotal || gotStatusTotal != wantTotal {
		t.Errorf("total distribusi = categories %d statuses %d, want %d", gotCategoryTotal, gotStatusTotal, wantTotal)
	}
	if gotBooks != wantBooks {
		t.Errorf("books count = %d, want %d", gotBooks, wantBooks)
	}
	if len(body.Data.RecentRecords) != len(wantRecentCodes) {
		t.Fatalf("recent records = %d, want %d", len(body.Data.RecentRecords), len(wantRecentCodes))
	}
	for i, wantCode := range wantRecentCodes {
		if body.Data.RecentRecords[i].Code != wantCode {
			t.Errorf("recent[%d].code = %q, want %q", i, body.Data.RecentRecords[i].Code, wantCode)
		}
		if body.Data.RecentRecords[i].Amount == "" {
			t.Errorf("recent[%d].amount kosong", i)
		}
	}
}
