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
	"dataflow/internal/httpapi"
	"dataflow/internal/records"
)

// TestRecordsDirectPageConcurrencyMutationDuringBuild memverifikasi bahwa
// jika mutasi CRUD terjadi selama proses BuildAnchors berjalan, generation baru
// tidak boleh dipublikasikan sebagai clean; generation harus dirty agar direct
// page navigation tidak menggunakan snapshot yang tidak mencakup mutasi.
func TestRecordsDirectPageConcurrencyMutationDuringBuild(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; integration test dilewati")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 120*time.Second)
	defer cancel()

	pool := openDirectPageIntegrationPool(t)
	defer pool.Close()

	baseTime := time.Date(2026, 9, 1, 0, 0, 0, 0, time.UTC)
	const total = 45
	for i := 0; i < total; i++ {
		var amount pgtype.Numeric
		if err := amount.Scan("125.50"); err != nil {
			t.Fatalf("parse amount: %v", err)
		}
		if _, err := pool.Exec(ctx, `
			INSERT INTO records (code, name, category, status, amount, created_at)
			VALUES ($1, $2, 'electronics', 'active', $3, $4)
		`, fmt.Sprintf("CC-%03d", i+1), fmt.Sprintf("Concurrency %d", i+1), amount,
			baseTime.Add(time.Duration(i)*time.Second)); err != nil {
			t.Fatalf("insert record %d: %v", i, err)
		}
	}

	// Build pertama untuk membuat generation aktif (clean).
	if _, err := records.BuildAnchors(ctx, pool, records.DefaultAnchorScope(), records.AnchorBuildOptions{
		BatchSize: 11,
		Logf:      func(string, ...any) {},
	}); err != nil {
		t.Fatalf("BuildAnchors pertama error = %v", err)
	}

	// Build kedua: selama scan, sisipkan satu record baru (mutasi).
	mutationDone := make(chan struct{})
	if _, err := records.BuildAnchors(ctx, pool, records.DefaultAnchorScope(), records.AnchorBuildOptions{
		BatchSize: 11,
		Logf:      func(string, ...any) {},
		AfterBatch: func(processed, anchors int64) error {
			select {
			case <-mutationDone:
				return nil
			default:
			}
			// Sisipkan record baru selama build berlangsung.
			var amount pgtype.Numeric
			if err := amount.Scan("999.99"); err != nil {
				return err
			}
			if _, err := pool.Exec(ctx, `
				INSERT INTO records (code, name, category, status, amount, created_at)
				VALUES ($1, $2, 'electronics', 'active', $3, $4)
			`, "CC-MUT", "Mutation During Build", amount, time.Now().UTC()); err != nil {
				return err
			}
			// Tandai generation dirty seperti yang dilakukan Service.Create.
			if err := records.MarkAnchorGenerationDirty(ctx, pool, records.DefaultAnchorScope()); err != nil {
				return err
			}
			close(mutationDone)
			return nil
		},
	}); err != nil {
		t.Fatalf("BuildAnchors kedua error = %v", err)
	}

	// Periksa generation aktif terbaru: harus dirty.
	var dirty bool
	if err := pool.QueryRow(ctx, `
		SELECT dirty FROM page_anchor_generations
		WHERE state = 'active'
		  AND sort = 'created_at' AND "order" = 'desc'
		  AND filter_category = '' AND filter_status = '' AND filter_query = ''
		  AND page_limit = 20
		LIMIT 1
	`).Scan(&dirty); err != nil {
		t.Fatalf("query dirty generation aktif: %v", err)
	}
	if !dirty {
		t.Fatal("generation aktif tidak dirty setelah mutasi selama build; snapshot tidak aman")
	}

	// Direct page harus gagal aman (503) karena generation dirty.
	authService, err := auth.NewService(pool, strings.Repeat("p", 32), time.Hour)
	if err != nil {
		t.Fatalf("auth.NewService() error = %v", err)
	}
	const email = "concurrency-dp@example.com"
	if _, err := authService.Register(ctx, email, "rahasia123"); err != nil {
		t.Fatalf("register user: %v", err)
	}
	login, err := authService.Login(ctx, email, "rahasia123")
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	token := login.Token

	router := httpapi.NewRouter(pool, authService, records.NewService(pool))
	req := httptest.NewRequest(http.MethodGet, "/api/v1/records?page=2&limit=20&sort=created_at&order=desc", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503 (generation dirty) (body=%s)", rec.Code, rec.Body.String())
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
	}
	if body.Error.Code != "PAGE_GENERATION_UNAVAILABLE" {
		t.Errorf("error.code = %q, want PAGE_GENERATION_UNAVAILABLE", body.Error.Code)
	}
}
