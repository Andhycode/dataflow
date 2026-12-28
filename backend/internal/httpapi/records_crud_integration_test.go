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

	"dataflow/internal/auth"
	"dataflow/internal/database"
	"dataflow/internal/httpapi"
	"dataflow/internal/records"
	"dataflow/migrations"
)

// TestRecordsCRUDIntegration menguji endpoint CRUD records dengan RBAC,
// validasi input, dan respons 404. Membutuhkan database PostgreSQL khusus test
// yang boleh diubah. Jalankan dengan:
//
//	TEST_DATABASE_URL=postgres://... go test ./internal/httpapi -run RecordsCRUDIntegration -v
func TestRecordsCRUDIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; integration test records CRUD dilewati")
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
	emailPrefix := fmt.Sprintf("crud-test-%d", now)
	codePrefix := fmt.Sprintf("CRUD-%d-", now)

	// Daftarkan tiga user dengan role berbeda; role diubah langsung lewat SQL
	// karena registrasi publik selalu viewer.
	emails := map[auth.Role]string{
		auth.RoleAdmin:    fmt.Sprintf("%s-admin@example.com", emailPrefix),
		auth.RoleOperator: fmt.Sprintf("%s-operator@example.com", emailPrefix),
		auth.RoleViewer:   fmt.Sprintf("%s-viewer@example.com", emailPrefix),
	}
	tokens := map[auth.Role]string{}

	authService, err := auth.NewService(pool, strings.Repeat("s", 32), time.Hour)
	if err != nil {
		t.Fatalf("auth.NewService() error = %v", err)
	}

	for role, email := range emails {
		if _, err := authService.Register(ctx, email, "rahasia123"); err != nil {
			t.Fatalf("register %s: %v", role, err)
		}
		// Naikkan role langsung di database untuk keperluan pengujian RBAC.
		if _, err := pool.Exec(ctx, `UPDATE users SET role = $1 WHERE email = $2`, string(role), email); err != nil {
			t.Fatalf("set role %s: %v", role, err)
		}
		login, err := authService.Login(ctx, email, "rahasia123")
		if err != nil {
			t.Fatalf("login %s: %v", role, err)
		}
		tokens[role] = login.Token
	}

	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM records WHERE code LIKE $1`, codePrefix+"%"); err != nil {
			t.Errorf("cleanup records gagal: %v", err)
		}
		for _, email := range emails {
			if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE email = $1`, email); err != nil {
				t.Errorf("cleanup user %s gagal: %v", email, err)
			}
		}
	})

	// Masihkan satu record lewat SQL untuk uji get/update/delete.
	baseTime := time.Date(2026, 1, 15, 0, 0, 0, 0, time.UTC)
	var existingID int64
	var existingCode string
	if err := pool.QueryRow(ctx, `
		INSERT INTO records (code, name, category, status, amount, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, code
	`, codePrefix+"00", "Existing Record", "electronics", "active", "100.00", baseTime).Scan(&existingID, &existingCode); err != nil {
		t.Fatalf("insert existing record: %v", err)
	}

	recordService := records.NewService(pool)
	router := httpapi.NewRouter(pool, authService, recordService)

	request := func(method, path string, body interface{}, authorization string) *httptest.ResponseRecorder {
		t.Helper()
		var bodyReader *strings.Reader
		if body != nil {
			b, _ := json.Marshal(body)
			bodyReader = strings.NewReader(string(b))
		} else {
			bodyReader = strings.NewReader("")
		}
		req := httptest.NewRequest(method, path, bodyReader)
		req.Header.Set("Content-Type", "application/json")
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	authHeader := func(role auth.Role) string { return "Bearer " + tokens[role] }

	assertCreated := func(t *testing.T, rec *httptest.ResponseRecorder, wantCode, wantName string) {
		t.Helper()
		if rec.Code != http.StatusCreated {
			t.Fatalf("status = %d, want 201 (body=%s)", rec.Code, rec.Body.String())
		}
		var body struct {
			Data records.Record `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
		}
		if body.Data.Code != wantCode || body.Data.Name != wantName {
			t.Errorf("record dibuat tidak sesuai: %+v", body.Data)
		}
	}

	assertOK := func(t *testing.T, rec *httptest.ResponseRecorder) records.Record {
		t.Helper()
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
		}
		var body struct {
			Data records.Record `json:"data"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
		}
		return body.Data
	}

	t.Run("create valid as admin", func(t *testing.T) {
		rec := request(http.MethodPost, "/api/v1/records", map[string]any{
			"code":     codePrefix + "01",
			"name":     "Created Record",
			"category": "electronics",
			"status":   "active",
			"amount":   "250.00",
		}, authHeader(auth.RoleAdmin))
		assertCreated(t, rec, codePrefix+"01", "Created Record")
	})

	t.Run("create valid as operator", func(t *testing.T) {
		rec := request(http.MethodPost, "/api/v1/records", map[string]any{
			"code":     codePrefix + "02",
			"name":     "Operator Record",
			"category": "fashion",
			"status":   "inactive",
			"amount":   "10.50",
		}, authHeader(auth.RoleOperator))
		assertCreated(t, rec, codePrefix+"02", "Operator Record")
	})

	t.Run("create ditolak viewer", func(t *testing.T) {
		rec := request(http.MethodPost, "/api/v1/records", map[string]any{
			"code":     codePrefix + "03",
			"name":     "Viewer Record",
			"category": "books",
			"status":   "pending",
			"amount":   "5.00",
		}, authHeader(auth.RoleViewer))
		assertErrorResponse(t, rec, http.StatusForbidden, "FORBIDDEN")
	})

	t.Run("create tanpa autentikasi", func(t *testing.T) {
		rec := request(http.MethodPost, "/api/v1/records", map[string]any{
			"code":     codePrefix + "04",
			"name":     "No Auth",
			"category": "books",
			"status":   "pending",
			"amount":   "5.00",
		}, "")
		assertErrorResponse(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("create input tidak valid", func(t *testing.T) {
		rec := request(http.MethodPost, "/api/v1/records", map[string]any{
			"code":     "",
			"name":     "X",
			"category": "unknown",
			"status":   "deleted",
			"amount":   "abc",
		}, authHeader(auth.RoleAdmin))
		assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("get detail ditemukan sebagai viewer", func(t *testing.T) {
		rec := request(http.MethodGet, "/api/v1/records/"+fmt.Sprintf("%d", existingID), nil, authHeader(auth.RoleViewer))
		record := assertOK(t, rec)
		if record.ID != existingID || record.Code != existingCode {
			t.Errorf("record = %+v, want id=%d code=%s", record, existingID, existingCode)
		}
	})

	t.Run("get detail tidak ditemukan", func(t *testing.T) {
		rec := request(http.MethodGet, "/api/v1/records/999999999", nil, authHeader(auth.RoleAdmin))
		assertErrorResponse(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("get detail id tidak valid", func(t *testing.T) {
		rec := request(http.MethodGet, "/api/v1/records/abc", nil, authHeader(auth.RoleAdmin))
		assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("update valid sebagai admin", func(t *testing.T) {
		rec := request(http.MethodPatch, "/api/v1/records/"+fmt.Sprintf("%d", existingID), map[string]any{
			"name":   "Updated Record",
			"status": "inactive",
			"amount": "999.99",
		}, authHeader(auth.RoleAdmin))
		record := assertOK(t, rec)
		if record.Name != "Updated Record" || record.Status != "inactive" || record.Amount != "999.99" {
			t.Errorf("record diupdate tidak sesuai: %+v", record)
		}
		if record.Code != existingCode {
			t.Errorf("code berubah = %q, want %q", record.Code, existingCode)
		}
	})

	t.Run("update record tidak ditemukan", func(t *testing.T) {
		rec := request(http.MethodPatch, "/api/v1/records/999999999", map[string]any{"name": "X"}, authHeader(auth.RoleAdmin))
		assertErrorResponse(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("update input tidak valid", func(t *testing.T) {
		rec := request(http.MethodPatch, "/api/v1/records/"+fmt.Sprintf("%d", existingID), map[string]any{
			"amount": "not-a-number",
		}, authHeader(auth.RoleAdmin))
		assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	})

	t.Run("update ditolak viewer", func(t *testing.T) {
		rec := request(http.MethodPatch, "/api/v1/records/"+fmt.Sprintf("%d", existingID), map[string]any{"name": "X"}, authHeader(auth.RoleViewer))
		assertErrorResponse(t, rec, http.StatusForbidden, "FORBIDDEN")
	})

	t.Run("delete berhasil sebagai operator", func(t *testing.T) {
		// Buat record baru untuk dihapus.
		var deleteID int64
		if err := pool.QueryRow(ctx, `
			INSERT INTO records (code, name, category, status, amount, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`, codePrefix+"99", "To Be Deleted", "health", "active", "1.00", baseTime).Scan(&deleteID); err != nil {
			t.Fatalf("insert to-delete record: %v", err)
		}

		rec := request(http.MethodDelete, "/api/v1/records/"+fmt.Sprintf("%d", deleteID), nil, authHeader(auth.RoleOperator))
		if rec.Code != http.StatusNoContent {
			t.Fatalf("status = %d, want 204 (body=%s)", rec.Code, rec.Body.String())
		}

		// Pastikan record benar-benar hilang.
		var remaining int
		if err := pool.QueryRow(ctx, `SELECT count(*) FROM records WHERE id = $1`, deleteID).Scan(&remaining); err != nil {
			t.Fatalf("cek delete: %v", err)
		}
		if remaining != 0 {
			t.Errorf("record masih ada setelah delete, count=%d", remaining)
		}
	})

	t.Run("delete record tidak ditemukan", func(t *testing.T) {
		rec := request(http.MethodDelete, "/api/v1/records/999999998", nil, authHeader(auth.RoleAdmin))
		assertErrorResponse(t, rec, http.StatusNotFound, "NOT_FOUND")
	})

	t.Run("delete ditolak viewer", func(t *testing.T) {
		rec := request(http.MethodDelete, "/api/v1/records/"+fmt.Sprintf("%d", existingID), nil, authHeader(auth.RoleViewer))
		assertErrorResponse(t, rec, http.StatusForbidden, "FORBIDDEN")
	})

	// Pastikan tidak ada password_hash yang bocor.
	t.Run("tidak ada password_hash dalam respons", func(t *testing.T) {
		rec := request(http.MethodGet, "/api/v1/records/"+fmt.Sprintf("%d", existingID), nil, authHeader(auth.RoleAdmin))
		if strings.Contains(rec.Body.String(), "password_hash") {
			t.Error("response memuat password_hash")
		}
	})

	// Verifikasi count berubah setelah create (cache invalidasi).
	t.Run("count bertambah setelah create", func(t *testing.T) {
		count := func() int64 {
			rec := request(http.MethodGet, "/api/v1/records/count", nil, authHeader(auth.RoleAdmin))
			if rec.Code != http.StatusOK {
				t.Fatalf("count status = %d", rec.Code)
			}
			var body struct {
				Count int64 `json:"count"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode count: %v", err)
			}
			return body.Count
		}
		before := count()

		rec := request(http.MethodPost, "/api/v1/records", map[string]any{
			"code":     codePrefix + "50",
			"name":     "Count Test",
			"category": "books",
			"status":   "pending",
			"amount":   "7.77",
		}, authHeader(auth.RoleAdmin))
		if rec.Code != http.StatusCreated {
			t.Fatalf("create for count test: status = %d", rec.Code)
		}

		after := count()
		if after <= before {
			t.Errorf("count tidak bertambah setelah create: before=%d after=%d", before, after)
		}
	})
}
