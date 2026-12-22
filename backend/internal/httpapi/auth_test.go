package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dataflow/internal/auth"
)

type fakeAuthService struct {
	registerFn       func(ctx context.Context, email, password string) (auth.User, error)
	loginFn          func(ctx context.Context, email, password string) (auth.LoginResult, error)
	getByIDFn        func(ctx context.Context, id int64) (auth.User, error)
	parseTokenFn     func(token string) (int64, error)
	listUsersFn      func(ctx context.Context, limit int, afterID int64) (auth.UserListResult, error)
	updateUserRoleFn func(ctx context.Context, targetID int64, role auth.Role) (auth.User, error)
}

func (f *fakeAuthService) Register(ctx context.Context, email, password string) (auth.User, error) {
	if f.registerFn != nil {
		return f.registerFn(ctx, email, password)
	}
	return auth.User{}, nil
}

func (f *fakeAuthService) Login(ctx context.Context, email, password string) (auth.LoginResult, error) {
	if f.loginFn != nil {
		return f.loginFn(ctx, email, password)
	}
	return auth.LoginResult{}, nil
}

func (f *fakeAuthService) GetByID(ctx context.Context, id int64) (auth.User, error) {
	if f.getByIDFn != nil {
		return f.getByIDFn(ctx, id)
	}
	return auth.User{ID: id, Email: "user@example.com", Role: auth.RoleViewer}, nil
}

func (f *fakeAuthService) ParseToken(token string) (int64, error) {
	if f.parseTokenFn != nil {
		return f.parseTokenFn(token)
	}
	return 0, auth.ErrInvalidToken
}

func (f *fakeAuthService) ListUsers(ctx context.Context, limit int, afterID int64) (auth.UserListResult, error) {
	if f.listUsersFn != nil {
		return f.listUsersFn(ctx, limit, afterID)
	}
	return auth.UserListResult{}, nil
}

func (f *fakeAuthService) UpdateUserRole(ctx context.Context, targetID int64, role auth.Role) (auth.User, error) {
	if f.updateUserRoleFn != nil {
		return f.updateUserRoleFn(ctx, targetID, role)
	}
	return auth.User{}, nil
}

func performJSONRequest(t *testing.T, router http.Handler, method, path, body, authorization string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, bytes.NewBufferString(body))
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

func decodeBody(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var body map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response body: %v (body=%s)", err, rec.Body.String())
	}
	return body
}

func TestRegisterHandlerSuccess(t *testing.T) {
	now := time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC)
	service := &fakeAuthService{
		registerFn: func(_ context.Context, email, password string) (auth.User, error) {
			if email != "user@example.com" || password != "rahasia123" {
				t.Fatalf("input register tidak sesuai: email=%q password=%q", email, password)
			}
			return auth.User{ID: 1, Email: "user@example.com", CreatedAt: now}, nil
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	rec := performJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register",
		`{"email":"user@example.com","password":"rahasia123"}`, "")

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusCreated, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Errorf("response tidak boleh memuat password_hash: %s", rec.Body.String())
	}
	body := decodeBody(t, rec)
	data, ok := body["data"].(map[string]any)
	if !ok {
		t.Fatalf("body data tidak ditemukan: %v", body)
	}
	if data["email"] != "user@example.com" || data["id"].(float64) != 1 {
		t.Errorf("data = %v", data)
	}
}

func TestRegisterHandlerErrors(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		serviceErr error
		wantStatus int
		wantCode   string
	}{
		{name: "JSON tidak valid", body: `{`, wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "email tidak valid", body: `{"email":"x","password":"rahasia123"}`, serviceErr: auth.ErrInvalidEmail, wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "password tidak valid", body: `{"email":"user@example.com","password":"x"}`, serviceErr: auth.ErrInvalidPassword, wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "email duplicate", body: `{"email":"user@example.com","password":"rahasia123"}`, serviceErr: auth.ErrEmailTaken, wantStatus: http.StatusConflict, wantCode: "EMAIL_TAKEN"},
		{name: "error internal", body: `{"email":"user@example.com","password":"rahasia123"}`, serviceErr: errors.New("detail database rahasia"), wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeAuthService{
				registerFn: func(context.Context, string, string) (auth.User, error) {
					return auth.User{}, tt.serviceErr
				},
			}
			router := NewRouter(fakePinger{}, service, nil)
			rec := performJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", tt.body, "")

			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body=%s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			body := decodeBody(t, rec)
			errObj, ok := body["error"].(map[string]any)
			if !ok {
				t.Fatalf("body error tidak ditemukan: %v", body)
			}
			if errObj["code"] != tt.wantCode {
				t.Errorf("error.code = %v, want %s", errObj["code"], tt.wantCode)
			}
			if strings.Contains(rec.Body.String(), "detail database rahasia") {
				t.Errorf("response membocorkan detail internal: %s", rec.Body.String())
			}
		})
	}
}

func TestLoginHandlerSuccess(t *testing.T) {
	expiresAt := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	service := &fakeAuthService{
		loginFn: func(_ context.Context, email, password string) (auth.LoginResult, error) {
			if email != "user@example.com" || password != "rahasia123" {
				t.Fatalf("input login tidak sesuai: email=%q password=%q", email, password)
			}
			return auth.LoginResult{
				Token:     "token.jwt.valid",
				ExpiresAt: expiresAt,
				User:      auth.User{ID: 7, Email: "user@example.com", Role: auth.RoleOperator},
			}, nil
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	rec := performJSONRequest(t, router, http.MethodPost, "/api/v1/auth/login",
		`{"email":"user@example.com","password":"rahasia123"}`, "")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Errorf("response tidak boleh memuat password_hash: %s", rec.Body.String())
	}
	body := decodeBody(t, rec)
	data := body["data"].(map[string]any)
	if data["token"] != "token.jwt.valid" || data["token_type"] != "Bearer" {
		t.Errorf("data login = %v", data)
	}
	user := data["user"].(map[string]any)
	if user["id"].(float64) != 7 || user["email"] != "user@example.com" || user["role"] != "operator" {
		t.Errorf("user login = %v", user)
	}
	if _, exists := user["created_at"]; exists {
		t.Errorf("login user tidak perlu memuat created_at: %v", user)
	}
}

func TestLoginHandlerInvalidCredentialsGeneric(t *testing.T) {
	service := &fakeAuthService{
		loginFn: func(context.Context, string, string) (auth.LoginResult, error) {
			return auth.LoginResult{}, auth.ErrInvalidCredentials
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	rec := performJSONRequest(t, router, http.MethodPost, "/api/v1/auth/login",
		`{"email":"user@example.com","password":"salah123"}`, "")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
	body := decodeBody(t, rec)
	errObj := body["error"].(map[string]any)
	if errObj["code"] != "INVALID_CREDENTIALS" || errObj["message"] != "email atau password salah" {
		t.Errorf("error login = %v", errObj)
	}
}

func TestLoginHandlerInternalErrorDoesNotLeak(t *testing.T) {
	service := &fakeAuthService{
		loginFn: func(context.Context, string, string) (auth.LoginResult, error) {
			return auth.LoginResult{}, errors.New("detail internal login")
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	rec := performJSONRequest(t, router, http.MethodPost, "/api/v1/auth/login",
		`{"email":"user@example.com","password":"rahasia123"}`, "")

	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusInternalServerError)
	}
	if strings.Contains(rec.Body.String(), "detail internal login") {
		t.Errorf("response membocorkan detail internal: %s", rec.Body.String())
	}
}

func TestMeHandlerRequiresValidToken(t *testing.T) {
	service := &fakeAuthService{}
	router := NewRouter(fakePinger{}, service, nil)

	tests := []struct {
		name   string
		header string
	}{
		{name: "tanpa header", header: ""},
		{name: "skema salah", header: "Basic abc"},
		{name: "tanpa token", header: "Bearer"},
		{name: "token invalid", header: "Bearer token-salah"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/auth/me", "", tt.header)
			if rec.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusUnauthorized, rec.Body.String())
			}
		})
	}
}

func TestMeHandlerSuccess(t *testing.T) {
	var receivedID int64
	service := &fakeAuthService{
		parseTokenFn: func(token string) (int64, error) {
			if token != "token-valid" {
				t.Fatalf("token = %q, want token-valid", token)
			}
			return 9, nil
		},
		getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
			receivedID = id
			return auth.User{
				ID:        id,
				Email:     "user@example.com",
				Role:      auth.RoleViewer,
				CreatedAt: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC),
			}, nil
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/auth/me", "", "Bearer token-valid")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if receivedID != 9 {
		t.Errorf("GetByID id = %d, want 9", receivedID)
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Errorf("response tidak boleh memuat password_hash: %s", rec.Body.String())
	}
}

func TestMeHandlerUserNotFound(t *testing.T) {
	service := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 9, nil },
		getByIDFn: func(context.Context, int64) (auth.User, error) {
			return auth.User{}, auth.ErrUserNotFound
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/auth/me", "", "Bearer token-valid")

	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusUnauthorized)
	}
}

func TestLoginHandlerBodyOversized(t *testing.T) {
	service := &fakeAuthService{}
	router := NewRouter(fakePinger{}, service, nil)

	// Body JSON valid tapi lebih besar dari authRequestBodyLimit (4096 byte).
	payload := `{"email":"` + strings.Repeat("a", 5000) + `@contoh.id","password":"rahasia123"}`

	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", strings.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusRequestEntityTooLarge, rec.Body.String())
	}
	body := rec.Body.String()
	if !strings.Contains(body, "PAYLOAD_TOO_LARGE") {
		t.Errorf("error code tidak sesuai: %s", body)
	}
}

func TestLoginHandlerBodyNormal(t *testing.T) {
	service := &fakeAuthService{
		loginFn: func(_ context.Context, email, password string) (auth.LoginResult, error) {
			return auth.LoginResult{
				Token: "token.jwt.valid",
				User:  auth.User{ID: 7, Email: "user@example.com"},
			}, nil
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	body := `{"email":"user@example.com","password":"rahasia123"}`
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
}
