package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"dataflow/internal/auth"
	"dataflow/internal/database"
	"dataflow/internal/httpapi"
	"dataflow/migrations"
)

// TestAuthFlowIntegration membutuhkan database PostgreSQL yang boleh diubah.
// Jalankan dengan:
//
//	TEST_DATABASE_URL=postgres://... go test ./internal/httpapi -run AuthFlowIntegration -v
func TestAuthFlowIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; integration test auth dilewati")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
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

	service, err := auth.NewService(pool, strings.Repeat("s", 32), time.Hour)
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}
	router := httpapi.NewRouter(pool, service, nil)

	email := fmt.Sprintf("auth-test-%d@example.com", time.Now().UnixNano())
	t.Cleanup(func() {
		cleanupCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE email = $1`, email); err != nil {
			t.Errorf("cleanup user auth gagal: %v", err)
		}
	})

	request := func(method, path string, body any, authorization string) *httptest.ResponseRecorder {
		t.Helper()
		var requestBody []byte
		if body != nil {
			var err error
			requestBody, err = json.Marshal(body)
			if err != nil {
				t.Fatalf("marshal request: %v", err)
			}
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(requestBody))
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// Register dengan email huruf besar dan spasi; harus disimpan lowercase.
	rec := request(http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    "  " + strings.ToUpper(email) + "  ",
		"password": "rahasia123",
	}, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("register status = %d, want %d (body=%s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Errorf("response register memuat password_hash: %s", rec.Body.String())
	}
	var registerResp struct {
		Data struct {
			ID        int64     `json:"id"`
			Email     string    `json:"email"`
			Role      string    `json:"role"`
			CreatedAt time.Time `json:"created_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &registerResp); err != nil {
		t.Fatalf("decode register response: %v", err)
	}
	if registerResp.Data.Email != email {
		t.Errorf("email tersimpan = %q, want %q", registerResp.Data.Email, email)
	}
	if registerResp.Data.ID <= 0 {
		t.Errorf("id user = %d, want > 0", registerResp.Data.ID)
	}
	if registerResp.Data.Role != string(auth.RoleViewer) {
		t.Errorf("role register = %q, want %q", registerResp.Data.Role, auth.RoleViewer)
	}

	var storedHash string
	if err := pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, registerResp.Data.ID).Scan(&storedHash); err != nil {
		t.Fatalf("ambil password_hash: %v", err)
	}
	if storedHash == "rahasia123" {
		t.Fatal("password tersimpan dalam bentuk plaintext")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(storedHash), []byte("rahasia123")); err != nil {
		t.Fatalf("password_hash bcrypt tidak cocok: %v", err)
	}

	// Email yang sama (beda kapital/spasi) harus 409.
	rec = request(http.MethodPost, "/api/v1/auth/register", map[string]string{
		"email":    " " + strings.ToUpper(email),
		"password": "rahasia123",
	}, "")
	assertErrorResponse(t, rec, http.StatusConflict, "EMAIL_TAKEN")

	// Password salah dan email tidak terdaftar harus memberi error generik yang sama.
	recWrongPassword := request(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    email,
		"password": "password-salah",
	}, "")
	recUnknownEmail := request(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    "unknown-" + email,
		"password": "rahasia123",
	}, "")
	assertErrorResponse(t, recWrongPassword, http.StatusUnauthorized, "INVALID_CREDENTIALS")
	assertErrorResponse(t, recUnknownEmail, http.StatusUnauthorized, "INVALID_CREDENTIALS")
	if recWrongPassword.Body.String() != recUnknownEmail.Body.String() {
		t.Errorf("pesan login gagal tidak generik: %s vs %s",
			recWrongPassword.Body.String(), recUnknownEmail.Body.String())
	}

	// Login benar menghasilkan token.
	rec = request(http.MethodPost, "/api/v1/auth/login", map[string]string{
		"email":    " " + strings.ToUpper(email) + " ",
		"password": "rahasia123",
	}, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("login status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Errorf("response login memuat password_hash: %s", rec.Body.String())
	}
	var loginResp struct {
		Data struct {
			Token     string    `json:"token"`
			TokenType string    `json:"token_type"`
			ExpiresAt time.Time `json:"expires_at"`
			User      struct {
				ID    int64  `json:"id"`
				Email string `json:"email"`
				Role  string `json:"role"`
			} `json:"user"`
		} `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("decode login response: %v", err)
	}
	if loginResp.Data.Token == "" || loginResp.Data.TokenType != "Bearer" {
		t.Fatalf("data login tidak lengkap: %+v", loginResp.Data)
	}
	if loginResp.Data.User.Email != email || loginResp.Data.User.ID != registerResp.Data.ID {
		t.Errorf("user login = %+v, tidak sesuai user terdaftar", loginResp.Data.User)
	}
	if loginResp.Data.User.Role != string(auth.RoleViewer) {
		t.Errorf("role login = %q, want %q", loginResp.Data.User.Role, auth.RoleViewer)
	}
	remaining := time.Until(loginResp.Data.ExpiresAt)
	if remaining < 59*time.Minute || remaining > 61*time.Minute {
		t.Errorf("expires_at di luar sekitar 1 jam: sisa %v", remaining)
	}

	// /me wajib token valid.
	rec = request(http.MethodGet, "/api/v1/auth/me", nil, "")
	assertErrorResponse(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")

	rec = request(http.MethodGet, "/api/v1/auth/me", nil, "Bearer "+loginResp.Data.Token)
	if rec.Code != http.StatusOK {
		t.Fatalf("me status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Errorf("response me memuat password_hash: %s", rec.Body.String())
	}
	var meResp struct {
		Data auth.User `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &meResp); err != nil {
		t.Fatalf("decode me response: %v", err)
	}
	if meResp.Data.ID != registerResp.Data.ID || meResp.Data.Email != email {
		t.Errorf("me data = %+v, tidak sesuai user terdaftar", meResp.Data)
	}
	if meResp.Data.Role != auth.RoleViewer {
		t.Errorf("role me = %q, want %q", meResp.Data.Role, auth.RoleViewer)
	}
}

func assertErrorResponse(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, wantStatus, rec.Body.String())
	}
	var body struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v (body=%s)", err, rec.Body.String())
	}
	if body.Error.Code != wantCode {
		t.Errorf("error.code = %q, want %q", body.Error.Code, wantCode)
	}
}
