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

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"dataflow/internal/auth"
	"dataflow/internal/database"
	"dataflow/internal/httpapi"
	"dataflow/internal/records"
	"dataflow/migrations"
)

func openDirectPageIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; integration test direct page dilewati")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	base, err := database.NewPool(ctx, databaseURL, 2, 1)
	if err != nil {
		t.Fatalf("NewPool(base) error = %v", err)
	}
	requireTestDatabase(t, ctx, base)

	schema := fmt.Sprintf("http_direct_page_%d", time.Now().UnixNano())
	schemaIdent := pgx.Identifier{schema}.Sanitize()
	if _, err := base.Exec(ctx, "CREATE SCHEMA "+schemaIdent); err != nil {
		base.Close()
		t.Fatalf("buat schema direct page: %v", err)
	}

	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		base.Close()
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	cfg.MaxConns = 4
	cfg.MinConns = 1
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ", public"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		base.Close()
		t.Fatalf("buat pool schema direct page: %v", err)
	}

	cleanup := func() {
		pool.Close()
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cleanupCancel()
		if _, err := base.Exec(cleanupCtx, "DROP SCHEMA "+schemaIdent+" CASCADE"); err != nil {
			t.Errorf("drop schema direct page gagal: %v", err)
		}
		base.Close()
	}

	migrationNames := []string{
		"001_init.sql",
		"002_records_indexes.sql",
		"003_records_category_status_amount_index.sql",
		"004_users_rbac.sql",
		"005_page_anchors.sql",
		"006_record_crud_anchor_dirty.sql",
	}
	for _, name := range migrationNames {
		content, err := migrations.FS.ReadFile(name)
		if err != nil {
			cleanup()
			t.Fatalf("baca migrasi %s: %v", name, err)
		}
		if _, err := pool.Exec(ctx, string(content), pgx.QueryExecModeSimpleProtocol); err != nil {
			cleanup()
			t.Fatalf("terapkan migrasi %s di schema direct page: %v", name, err)
		}
	}
	t.Cleanup(cleanup)
	return pool
}

func TestRecordsDirectPageHTTPIntegration(t *testing.T) {
	pool := openDirectPageIntegrationPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	baseTime := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	const total = 45
	ids := make([]int64, total)
	for i := 0; i < total; i++ {
		var amount pgtype.Numeric
		if err := amount.Scan("125.50"); err != nil {
			t.Fatalf("parse amount: %v", err)
		}
		if err := pool.QueryRow(ctx, `
			INSERT INTO records (code, name, category, status, amount, created_at)
			VALUES ($1, $2, 'electronics', 'active', $3, $4)
			RETURNING id
		`, fmt.Sprintf("HTTP-DP-%03d", i+1), fmt.Sprintf("HTTP Direct Page %d", i+1), amount,
			baseTime.Add(time.Duration(i)*time.Second)).Scan(&ids[i]); err != nil {
			t.Fatalf("insert record direct page %d: %v", i, err)
		}
	}

	if _, err := records.BuildAnchors(ctx, pool, records.DefaultAnchorScope(), records.AnchorBuildOptions{
		BatchSize: 11,
		Logf:      func(string, ...any) {},
	}); err != nil {
		t.Fatalf("BuildAnchors() error = %v", err)
	}

	authService, err := auth.NewService(pool, strings.Repeat("p", 32), time.Hour)
	if err != nil {
		t.Fatalf("auth.NewService() error = %v", err)
	}
	const email = "direct-page@example.com"
	if _, err := authService.Register(ctx, email, "rahasia123"); err != nil {
		t.Fatalf("register user direct page: %v", err)
	}
	login, err := authService.Login(ctx, email, "rahasia123")
	if err != nil {
		t.Fatalf("login user direct page: %v", err)
	}
	router := httpapi.NewRouter(pool, authService, records.NewService(pool))

	type listResponse struct {
		Data []records.Record `json:"data"`
		Page struct {
			Limit          int    `json:"limit"`
			HasMoreForward bool   `json:"has_more_forward"`
			HasMoreReverse bool   `json:"has_more_reverse"`
			NextCursor     string `json:"next_cursor"`
			PrevCursor     string `json:"prev_cursor"`
		} `json:"page"`
	}
	request := func(target string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, target, nil)
		req.Header.Set("Authorization", "Bearer "+login.Token)
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	requestOK := func(target string) listResponse {
		t.Helper()
		rec := request(target)
		if rec.Code != http.StatusOK {
			t.Fatalf("GET %s status = %d, want 200 (body=%s)", target, rec.Code, rec.Body.String())
		}
		var body listResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode GET %s: %v (body=%s)", target, err, rec.Body.String())
		}
		return body
	}

	directPage2 := requestOK("/api/v1/records?page=2&limit=20&sort=created_at&order=desc")
	if len(directPage2.Data) != 20 {
		t.Fatalf("page=2 data = %d, want 20", len(directPage2.Data))
	}
	for i := 0; i < 20; i++ {
		wantID := ids[24-i]
		if directPage2.Data[i].ID != wantID {
			t.Errorf("page=2 data[%d].id = %d, want %d", i, directPage2.Data[i].ID, wantID)
		}
	}
	if directPage2.Page.Limit != 20 || !directPage2.Page.HasMoreForward || !directPage2.Page.HasMoreReverse ||
		directPage2.Page.NextCursor == "" || directPage2.Page.PrevCursor == "" {
		t.Errorf("page=2 pagination = %+v", directPage2.Page)
	}

	// Hasil direct page harus identik dengan halaman yang dicapai lewat cursor.
	page1 := requestOK("/api/v1/records?limit=20&sort=created_at&order=desc")
	if page1.Page.NextCursor == "" {
		t.Fatal("page=1 next_cursor kosong")
	}
	cursorPage2 := requestOK("/api/v1/records?limit=20&sort=created_at&order=desc&cursor=" + page1.Page.NextCursor)
	if len(cursorPage2.Data) != len(directPage2.Data) {
		t.Fatalf("cursor page2 data = %d, want %d", len(cursorPage2.Data), len(directPage2.Data))
	}
	for i := range cursorPage2.Data {
		if cursorPage2.Data[i] != directPage2.Data[i] {
			t.Errorf("cursor page2[%d] = %+v, want direct %+v", i, cursorPage2.Data[i], directPage2.Data[i])
		}
	}
	if cursorPage2.Page != directPage2.Page {
		t.Errorf("cursor page2 pagination = %+v, want direct %+v", cursorPage2.Page, directPage2.Page)
	}

	lastPage := requestOK("/api/v1/records?page=3&limit=20&sort=created_at&order=desc")
	if len(lastPage.Data) != 5 {
		t.Fatalf("page=3 data = %d, want 5", len(lastPage.Data))
	}
	for i := 0; i < 5; i++ {
		wantID := ids[4-i]
		if lastPage.Data[i].ID != wantID {
			t.Errorf("page=3 data[%d].id = %d, want %d", i, lastPage.Data[i].ID, wantID)
		}
	}
	if lastPage.Page.HasMoreForward || lastPage.Page.NextCursor != "" ||
		!lastPage.Page.HasMoreReverse || lastPage.Page.PrevCursor == "" {
		t.Errorf("page=3 pagination = %+v", lastPage.Page)
	}

	badRequests := []string{
		"/api/v1/records?page=0",
		"/api/v1/records?page=-1",
		"/api/v1/records?page=1.5",
		"/api/v1/records?page=abc",
		"/api/v1/records?page=",
		"/api/v1/records?page=2&cursor=" + page1.Page.NextCursor,
		"/api/v1/records?page=2&limit=10",
		"/api/v1/records?page=2&sort=amount",
		"/api/v1/records?page=2&order=asc",
		"/api/v1/records?page=2&category=electronics",
		"/api/v1/records?page=2&status=active",
		"/api/v1/records?page=2&q=direct",
		"/api/v1/records?page=2&direction=reverse",
	}
	for _, target := range badRequests {
		rec := request(target)
		assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	}

	rec := request("/api/v1/records?page=4&limit=20&sort=created_at&order=desc")
	assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	if !strings.Contains(rec.Body.String(), "page melebihi total halaman") {
		t.Errorf("error page out of range = %s, want pesan page melebihi total halaman", rec.Body.String())
	}

	// Error snapshot: generation tidak aktif, cursor rusak, anchor hilang,
	// metadata tidak konsisten. Response tidak boleh membocorkan detail DB.
	if _, err := pool.Exec(ctx, `UPDATE page_anchor_generations SET state = 'building' WHERE state = 'active'`); err != nil {
		t.Fatalf("nonaktifkan generation: %v", err)
	}
	rec = request("/api/v1/records?page=2")
	assertErrorResponse(t, rec, http.StatusServiceUnavailable, "PAGE_GENERATION_UNAVAILABLE")

	rebuild := func() {
		t.Helper()
		if _, err := records.BuildAnchors(ctx, pool, records.DefaultAnchorScope(), records.AnchorBuildOptions{
			BatchSize: 11,
			Logf:      func(string, ...any) {},
		}); err != nil {
			t.Fatalf("rebuild anchor error = %v", err)
		}
	}
	rebuild()
	if _, err := pool.Exec(ctx, `UPDATE page_anchors SET cursor = 'rusak' WHERE page_number = 2`); err != nil {
		t.Fatalf("rusak cursor anchor: %v", err)
	}
	rec = request("/api/v1/records?page=2")
	assertErrorResponse(t, rec, http.StatusServiceUnavailable, "PAGE_ANCHOR_INVALID")

	rebuild()
	if _, err := pool.Exec(ctx, `DELETE FROM page_anchors WHERE page_number = 3`); err != nil {
		t.Fatalf("hapus anchor: %v", err)
	}
	rec = request("/api/v1/records?page=3")
	assertErrorResponse(t, rec, http.StatusServiceUnavailable, "PAGE_ANCHOR_NOT_FOUND")

	rebuild()
	if _, err := pool.Exec(ctx, `UPDATE page_anchor_generations SET record_count = 61 WHERE state = 'active'`); err != nil {
		t.Fatalf("ubah metadata generation: %v", err)
	}
	rec = request("/api/v1/records?page=2")
	assertErrorResponse(t, rec, http.StatusServiceUnavailable, "PAGE_GENERATION_INVALID")
	for _, body := range []string{"postgres://", "schema", "SQLSTATE"} {
		if strings.Contains(strings.ToLower(rec.Body.String()), strings.ToLower(body)) {
			t.Errorf("response error membocorkan detail internal %q: %s", body, rec.Body.String())
		}
	}
}
