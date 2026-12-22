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

	"dataflow/internal/auth"
	"dataflow/internal/database"
	"dataflow/internal/httpapi"
	"dataflow/internal/records"
	"dataflow/migrations"
)

// TestRBACIntegration membutuhkan database test yang boleh diubah.
// Jalankan dengan:
//
//	TEST_DATABASE_URL=postgres://... go test ./internal/httpapi -run RBACIntegration -v
func TestRBACIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; integration test RBAC dilewati")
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

	prefix := fmt.Sprintf("rbac-it-%d-", time.Now().UnixNano())
	adminEmail := prefix + "admin@example.com"
	viewerEmail := prefix + "viewer@example.com"
	operatorEmail := prefix + "operator@example.com"
	const password = "rahasia123"

	// Siapkan baseline admin global yang deterministik pada database test:
	// admin dari fixture lain (bila ada) diturunkan sementara lalu dipulihkan.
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
			t.Errorf("cleanup users RBAC gagal: %v", err)
		}
		for _, id := range otherAdminIDs {
			if _, err := pool.Exec(cleanupCtx, `UPDATE users SET role = 'admin' WHERE id = $1`, id); err != nil {
				t.Errorf("pulihkan admin fixture lain %d gagal: %v", id, err)
			}
		}
	})

	service, err := auth.NewService(pool, strings.Repeat("r", 32), time.Hour, auth.WithBootstrapAdminEmail(adminEmail))
	if err != nil {
		t.Fatalf("NewService() error = %v", err)
	}

	// 1. Registrasi biasa tanpa bootstrap tidak otomatis menjadi admin.
	viewer, err := service.Register(ctx, viewerEmail, password)
	if err != nil {
		t.Fatalf("register viewer: %v", err)
	}
	if viewer.Role != auth.RoleViewer {
		t.Fatalf("role user pertama non-bootstrap = %q, want viewer", viewer.Role)
	}

	// 1b. EnsureBootstrapAdmin untuk email yang belum terdaftar adalah no-op:
	// tidak membuat akun dan tidak mengubah role siapa pun.
	promotedMissing, err := service.EnsureBootstrapAdmin(ctx)
	if err != nil {
		t.Fatalf("EnsureBootstrapAdmin() email belum terdaftar error = %v", err)
	}
	if promotedMissing {
		t.Fatal("EnsureBootstrapAdmin() email belum terdaftar = true, want false")
	}
	var missingCount int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM users WHERE email = $1`, adminEmail).Scan(&missingCount); err != nil {
		t.Fatalf("hitung user email belum terdaftar: %v", err)
	}
	if missingCount != 0 {
		t.Fatalf("jumlah user email belum terdaftar = %d, want 0 (bootstrap tidak membuat akun)", missingCount)
	}

	// 2. EnsureBootstrapAdmin mempromosikan akun terdaftar hanya saat belum ada admin.
	promoteService, err := auth.NewService(pool, strings.Repeat("r", 32), time.Hour, auth.WithBootstrapAdminEmail(viewerEmail))
	if err != nil {
		t.Fatalf("NewService(promote) error = %v", err)
	}
	promoted, err := promoteService.EnsureBootstrapAdmin(ctx)
	if err != nil {
		t.Fatalf("EnsureBootstrapAdmin() error = %v", err)
	}
	if !promoted {
		t.Fatal("EnsureBootstrapAdmin() = false, want true saat belum ada admin")
	}
	promotedUser, err := service.GetByID(ctx, viewer.ID)
	if err != nil {
		t.Fatalf("GetByID(viewer) error = %v", err)
	}
	if promotedUser.Role != auth.RoleAdmin {
		t.Fatalf("role setelah EnsureBootstrapAdmin = %q, want admin", promotedUser.Role)
	}
	promotedAgain, err := promoteService.EnsureBootstrapAdmin(ctx)
	if err != nil {
		t.Fatalf("EnsureBootstrapAdmin() kedua error = %v", err)
	}
	if promotedAgain {
		t.Fatal("EnsureBootstrapAdmin() kedua = true, want false saat sudah ada admin")
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET role = 'viewer' WHERE id = $1`, viewer.ID); err != nil {
		t.Fatalf("reset role viewer fixture: %v", err)
	}

	// 3. Registrasi email BOOTSTRAP_ADMIN_EMAIL saat belum ada admin tetap viewer;
	// pengetahuan tentang email bukan bukti kepemilikan email.
	adminCandidate, err := service.Register(ctx, adminEmail, password)
	if err != nil {
		t.Fatalf("register admin candidate: %v", err)
	}
	if adminCandidate.Role != auth.RoleViewer {
		t.Fatalf("role registrasi email bootstrap = %q, want viewer (registrasi tidak boleh mempromosikan admin)", adminCandidate.Role)
	}
	operatorCandidate, err := service.Register(ctx, operatorEmail, password)
	if err != nil {
		t.Fatalf("register operator candidate: %v", err)
	}
	if operatorCandidate.Role != auth.RoleViewer {
		t.Fatalf("role registrasi setelah admin ada = %q, want viewer", operatorCandidate.Role)
	}

	// Promosi admin pertama hanya lewat startup bootstrap untuk akun terdaftar.
	promotedBootstrap, err := service.EnsureBootstrapAdmin(ctx)
	if err != nil {
		t.Fatalf("EnsureBootstrapAdmin() email terdaftar error = %v", err)
	}
	if !promotedBootstrap {
		t.Fatal("EnsureBootstrapAdmin() email terdaftar = false, want true saat belum ada admin")
	}
	admin, err := service.GetByID(ctx, adminCandidate.ID)
	if err != nil {
		t.Fatalf("GetByID(admin candidate) error = %v", err)
	}
	if admin.Role != auth.RoleAdmin {
		t.Fatalf("role setelah EnsureBootstrapAdmin = %q, want admin", admin.Role)
	}

	login := func(email string) (string, auth.User) {
		t.Helper()
		result, err := service.Login(ctx, email, password)
		if err != nil {
			t.Fatalf("login %s: %v", email, err)
		}
		return result.Token, result.User
	}
	adminToken, loggedAdmin := login(adminEmail)
	viewerToken, loggedViewer := login(viewerEmail)
	operatorToken, loggedOperator := login(operatorEmail)
	if loggedAdmin.Role != auth.RoleAdmin || loggedViewer.Role != auth.RoleViewer || loggedOperator.Role != auth.RoleViewer {
		t.Fatalf("role login tidak sesuai: admin=%q viewer=%q operator=%q", loggedAdmin.Role, loggedViewer.Role, loggedOperator.Role)
	}

	recordsService := records.NewService(pool)
	router := httpapi.NewRouter(pool, service, recordsService)

	request := func(method, path, body, authorization string) *httptest.ResponseRecorder {
		t.Helper()
		var requestBody []byte
		if body != "" {
			requestBody = []byte(body)
		}
		req := httptest.NewRequest(method, path, bytes.NewReader(requestBody))
		if body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	// Role dari database tampil di /me.
	rec := request(http.MethodGet, "/api/v1/auth/me", "", "Bearer "+viewerToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("me viewer status = %d, body=%s", rec.Code, rec.Body.String())
	}
	var meResp struct {
		Data auth.User `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &meResp); err != nil {
		t.Fatalf("decode me: %v", err)
	}
	if meResp.Data.Role != auth.RoleViewer || meResp.Data.Email != viewerEmail {
		t.Errorf("me viewer = %+v", meResp.Data)
	}

	// Semua role terautentikasi boleh membaca records; non-admin ditolak di /users.
	for _, token := range []string{adminToken, viewerToken, operatorToken} {
		rec := request(http.MethodGet, "/api/v1/records?limit=1", "", "Bearer "+token)
		if rec.Code != http.StatusOK {
			t.Fatalf("records status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
		}
	}
	for name, token := range map[string]string{"viewer": viewerToken, "operator": operatorToken} {
		t.Run(name+" ditolak dari users", func(t *testing.T) {
			rec := request(http.MethodGet, "/api/v1/users", "", "Bearer "+token)
			assertErrorResponse(t, rec, http.StatusForbidden, "FORBIDDEN")
			rec = request(http.MethodPatch, fmt.Sprintf("/api/v1/users/%d/role", viewer.ID), `{"role":"admin"}`, "Bearer "+token)
			assertErrorResponse(t, rec, http.StatusForbidden, "FORBIDDEN")
		})
	}

	// Admin dapat melihat daftar user dengan cursor pagination dan tanpa password_hash.
	var collected []auth.User
	cursor := ""
	pages := 0
	for {
		if pages > 3 {
			t.Fatal("pagination users berulang")
		}
		path := "/api/v1/users?limit=2"
		if cursor != "" {
			path += "&cursor=" + cursor
		}
		rec := request(http.MethodGet, path, "", "Bearer "+adminToken)
		if rec.Code != http.StatusOK {
			t.Fatalf("list users status = %d, body=%s", rec.Code, rec.Body.String())
		}
		if strings.Contains(rec.Body.String(), "password_hash") {
			t.Errorf("response list users memuat password_hash: %s", rec.Body.String())
		}
		var body struct {
			Data []auth.User `json:"data"`
			Page struct {
				Limit      int    `json:"limit"`
				HasMore    bool   `json:"has_more"`
				NextCursor string `json:"next_cursor"`
			} `json:"page"`
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode list users: %v", err)
		}
		pages++
		collected = append(collected, body.Data...)
		if !body.Page.HasMore {
			if body.Page.NextCursor != "" {
				t.Errorf("next_cursor = %q saat has_more=false", body.Page.NextCursor)
			}
			break
		}
		if body.Page.NextCursor == "" {
			t.Fatal("has_more=true tetapi next_cursor kosong")
		}
		cursor = body.Page.NextCursor
	}
	if len(collected) != 3 {
		t.Fatalf("jumlah user = %d, want 3 (%+v)", len(collected), collected)
	}
	roleByEmail := make(map[string]auth.Role, len(collected))
	for _, user := range collected {
		roleByEmail[user.Email] = user.Role
	}
	if roleByEmail[adminEmail] != auth.RoleAdmin || roleByEmail[viewerEmail] != auth.RoleViewer || roleByEmail[operatorEmail] != auth.RoleViewer {
		t.Errorf("role daftar user = %v", roleByEmail)
	}

	// Admin mengubah role viewer -> operator; token lama langsung melihat role baru.
	rec = request(http.MethodPatch, fmt.Sprintf("/api/v1/users/%d/role", viewer.ID), `{"role":"operator"}`, "Bearer "+adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch viewer->operator status = %d, body=%s", rec.Code, rec.Body.String())
	}
	var updated struct {
		Data auth.User `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &updated); err != nil {
		t.Fatalf("decode patch role: %v", err)
	}
	if updated.Data.Role != auth.RoleOperator || updated.Data.ID != viewer.ID {
		t.Errorf("data patch role = %+v", updated.Data)
	}
	rec = request(http.MethodGet, "/api/v1/auth/me", "", "Bearer "+viewerToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("me setelah ubah role status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &meResp); err != nil {
		t.Fatalf("decode me setelah ubah role: %v", err)
	}
	if meResp.Data.Role != auth.RoleOperator {
		t.Errorf("role /me setelah PATCH = %q, want operator", meResp.Data.Role)
	}

	// Dua admin: menurunkan salah satu boleh; menurunkan admin terakhir ditolak.
	rec = request(http.MethodPatch, fmt.Sprintf("/api/v1/users/%d/role", viewer.ID), `{"role":"admin"}`, "Bearer "+adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("patch viewer->admin status = %d, body=%s", rec.Code, rec.Body.String())
	}
	rec = request(http.MethodPatch, fmt.Sprintf("/api/v1/users/%d/role", viewer.ID), `{"role":"viewer"}`, "Bearer "+adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("demote admin kedua status = %d, body=%s", rec.Code, rec.Body.String())
	}
	rec = request(http.MethodPatch, fmt.Sprintf("/api/v1/users/%d/role", admin.ID), `{"role":"viewer"}`, "Bearer "+adminToken)
	assertErrorResponse(t, rec, http.StatusConflict, "LAST_ADMIN")
	rec = request(http.MethodGet, "/api/v1/auth/me", "", "Bearer "+adminToken)
	if rec.Code != http.StatusOK {
		t.Fatalf("me admin setelah LAST_ADMIN status = %d, body=%s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &meResp); err != nil {
		t.Fatalf("decode me admin: %v", err)
	}
	if meResp.Data.Role != auth.RoleAdmin {
		t.Errorf("role admin setelah percobaan turun = %q, want admin", meResp.Data.Role)
	}

	// Validasi role, user tidak ditemukan, dan constraint database.
	rec = request(http.MethodPatch, fmt.Sprintf("/api/v1/users/%d/role", viewer.ID), `{"role":"superadmin"}`, "Bearer "+adminToken)
	assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	rec = request(http.MethodPatch, fmt.Sprintf("/api/v1/users/%d/role", admin.ID+1_000_000), `{"role":"viewer"}`, "Bearer "+adminToken)
	assertErrorResponse(t, rec, http.StatusNotFound, "USER_NOT_FOUND")
	rec = request(http.MethodPatch, "/api/v1/users/abc/role", `{"role":"viewer"}`, "Bearer "+adminToken)
	assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")

	if _, err := pool.Exec(ctx, `UPDATE users SET role = 'guest' WHERE id = $1`, viewer.ID); err == nil {
		t.Error("constraint users_role_valid tidak menolak role guest")
	}
	afterInvalid, err := service.GetByID(ctx, viewer.ID)
	if err != nil {
		t.Fatalf("GetByID setelah update invalid: %v", err)
	}
	if afterInvalid.Role != auth.RoleViewer {
		t.Errorf("role berubah setelah update invalid: %q", afterInvalid.Role)
	}
}
