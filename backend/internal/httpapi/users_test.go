package httpapi

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"dataflow/internal/auth"
	"dataflow/internal/records"
)

func TestUsersListRequiresAdminRole(t *testing.T) {
	tests := []struct {
		name       string
		authHeader string
		userRole   auth.Role
		wantStatus int
		wantCode   string
	}{
		{name: "tanpa token", authHeader: "", wantStatus: http.StatusUnauthorized, wantCode: "UNAUTHORIZED"},
		{name: "viewer ditolak", authHeader: "Bearer token-valid", userRole: auth.RoleViewer, wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN"},
		{name: "operator ditolak", authHeader: "Bearer token-valid", userRole: auth.RoleOperator, wantStatus: http.StatusForbidden, wantCode: "FORBIDDEN"},
		{name: "admin diizinkan", authHeader: "Bearer token-valid", userRole: auth.RoleAdmin, wantStatus: http.StatusOK},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			called := false
			service := &fakeAuthService{
				parseTokenFn: func(token string) (int64, error) {
					if token != "token-valid" {
						t.Fatalf("token = %q, want token-valid", token)
					}
					return 5, nil
				},
				getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
					return auth.User{ID: id, Email: "user@example.com", Role: tt.userRole}, nil
				},
				listUsersFn: func(context.Context, int, int64) (auth.UserListResult, error) {
					called = true
					return auth.UserListResult{Users: []auth.User{{
						ID:        5,
						Email:     "user@example.com",
						Role:      auth.RoleViewer,
						CreatedAt: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC),
					}}}, nil
				},
			}
			router := NewRouter(fakePinger{}, service, nil)

			rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/users", "", tt.authHeader)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body=%s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if tt.wantCode != "" {
				assertAPIError(t, rec, tt.wantStatus, tt.wantCode)
				if called {
					t.Error("service.ListUsers dipanggil untuk request yang ditolak")
				}
			} else if !called {
				t.Error("service.ListUsers tidak dipanggil untuk admin")
			}
			if strings.Contains(rec.Body.String(), "password_hash") {
				t.Errorf("response memuat password_hash: %s", rec.Body.String())
			}
		})
	}
}

func TestUsersListHandlerPagination(t *testing.T) {
	var gotLimit int
	var gotAfterID int64
	service := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
		getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
			return auth.User{ID: id, Email: "admin@example.com", Role: auth.RoleAdmin}, nil
		},
		listUsersFn: func(_ context.Context, limit int, afterID int64) (auth.UserListResult, error) {
			gotLimit = limit
			gotAfterID = afterID
			return auth.UserListResult{
				Users: []auth.User{
					{ID: 10, Email: "a@example.com", Role: auth.RoleViewer, CreatedAt: time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)},
					{ID: 20, Email: "b@example.com", Role: auth.RoleOperator, CreatedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)},
				},
				HasMore: true,
			}, nil
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/users?limit=2", "", "Bearer token-valid")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	if gotLimit != 2 || gotAfterID != 0 {
		t.Errorf("service menerima limit=%d afterID=%d, want 2, 0", gotLimit, gotAfterID)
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
		t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
	}
	if len(body.Data) != 2 || body.Page.Limit != 2 || !body.Page.HasMore || body.Page.NextCursor == "" {
		t.Fatalf("response tidak sesuai: data=%d page=%+v", len(body.Data), body.Page)
	}

	decoded, err := base64.RawURLEncoding.DecodeString(body.Page.NextCursor)
	if err != nil || string(decoded) != "20" {
		t.Fatalf("next_cursor tidak menunjuk id 20: decoded=%q err=%v", decoded, err)
	}

	rec = performJSONRequest(t, router, http.MethodGet, "/api/v1/users?limit=2&cursor="+body.Page.NextCursor, "", "Bearer token-valid")
	if rec.Code != http.StatusOK {
		t.Fatalf("status halaman kedua = %d, body=%s", rec.Code, rec.Body.String())
	}
	if gotAfterID != 20 {
		t.Errorf("afterID halaman kedua = %d, want 20", gotAfterID)
	}
}

func TestUsersListHandlerValidationErrors(t *testing.T) {
	service := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
		getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
			return auth.User{ID: id, Role: auth.RoleAdmin}, nil
		},
		listUsersFn: func(context.Context, int, int64) (auth.UserListResult, error) {
			t.Fatal("service.ListUsers dipanggil untuk query invalid")
			return auth.UserListResult{}, nil
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	for _, path := range []string{
		"/api/v1/users?limit=0",
		"/api/v1/users?limit=101",
		"/api/v1/users?limit=abc",
		"/api/v1/users?cursor=",
		"/api/v1/users?cursor=" + strings.Repeat("a", maxUserCursorLength+1),
		"/api/v1/users?cursor=bukan-cursor",
		"/api/v1/users?cursor=" + base64RawURL([]byte("0")),
		"/api/v1/users?cursor=" + base64RawURL([]byte("negatif")),
	} {
		t.Run(path, func(t *testing.T) {
			rec := performJSONRequest(t, router, http.MethodGet, path, "", "Bearer token-valid")
			assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		})
	}
}

func TestUpdateUserRoleHandlerSuccess(t *testing.T) {
	var gotTargetID int64
	var gotRole auth.Role
	service := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
		getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
			return auth.User{ID: id, Role: auth.RoleAdmin}, nil
		},
		updateUserRoleFn: func(_ context.Context, targetID int64, role auth.Role) (auth.User, error) {
			gotTargetID = targetID
			gotRole = role
			return auth.User{
				ID:        targetID,
				Email:     "target@example.com",
				Role:      role,
				CreatedAt: time.Date(2026, 12, 19, 10, 0, 0, 0, time.UTC),
			}, nil
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	rec := performJSONRequest(t, router, http.MethodPatch, "/api/v1/users/42/role", `{"role":"operator"}`, "Bearer token-valid")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	if gotTargetID != 42 || gotRole != auth.RoleOperator {
		t.Errorf("service menerima target=%d role=%q, want 42 operator", gotTargetID, gotRole)
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Errorf("response memuat password_hash: %s", rec.Body.String())
	}
	var body struct {
		Data auth.User `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Data.ID != 42 || body.Data.Role != auth.RoleOperator {
		t.Errorf("data response = %+v", body.Data)
	}
}

func TestUpdateUserRoleHandlerRequiresAdminRole(t *testing.T) {
	for _, role := range []auth.Role{auth.RoleViewer, auth.RoleOperator} {
		t.Run(string(role), func(t *testing.T) {
			called := false
			service := &fakeAuthService{
				parseTokenFn: func(string) (int64, error) { return 1, nil },
				getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
					return auth.User{ID: id, Role: role}, nil
				},
				updateUserRoleFn: func(context.Context, int64, auth.Role) (auth.User, error) {
					called = true
					return auth.User{}, nil
				},
			}
			router := NewRouter(fakePinger{}, service, nil)

			rec := performJSONRequest(t, router, http.MethodPatch, "/api/v1/users/2/role", `{"role":"viewer"}`, "Bearer token-valid")
			assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
			if called {
				t.Error("service.UpdateUserRole dipanggil oleh non-admin")
			}
		})
	}
}

func TestUpdateUserRoleHandlerErrors(t *testing.T) {
	tests := []struct {
		name        string
		path        string
		body        string
		serviceErr  error
		wantStatus  int
		wantCode    string
		wantLeakAbs string
	}{
		{name: "id bukan angka", path: "/api/v1/users/abc/role", body: `{"role":"viewer"}`, wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "id nol", path: "/api/v1/users/0/role", body: `{"role":"viewer"}`, wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "JSON tidak valid", path: "/api/v1/users/2/role", body: `{`, wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "role tidak dikenal", path: "/api/v1/users/2/role", body: `{"role":"superadmin"}`, wantStatus: http.StatusBadRequest, wantCode: "VALIDATION_ERROR"},
		{name: "user tidak ditemukan", path: "/api/v1/users/99/role", body: `{"role":"viewer"}`, serviceErr: auth.ErrUserNotFound, wantStatus: http.StatusNotFound, wantCode: "USER_NOT_FOUND"},
		{name: "admin terakhir", path: "/api/v1/users/1/role", body: `{"role":"viewer"}`, serviceErr: auth.ErrLastAdmin, wantStatus: http.StatusConflict, wantCode: "LAST_ADMIN"},
		{name: "error internal", path: "/api/v1/users/2/role", body: `{"role":"viewer"}`, serviceErr: errors.New("detail database rahasia"), wantStatus: http.StatusInternalServerError, wantCode: "INTERNAL_ERROR", wantLeakAbs: "detail database rahasia"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeAuthService{
				parseTokenFn: func(string) (int64, error) { return 1, nil },
				getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
					return auth.User{ID: id, Role: auth.RoleAdmin}, nil
				},
				updateUserRoleFn: func(context.Context, int64, auth.Role) (auth.User, error) {
					return auth.User{}, tt.serviceErr
				},
			}
			router := NewRouter(fakePinger{}, service, nil)

			rec := performJSONRequest(t, router, http.MethodPatch, tt.path, tt.body, "Bearer token-valid")
			assertAPIError(t, rec, tt.wantStatus, tt.wantCode)
			if tt.wantLeakAbs != "" && strings.Contains(rec.Body.String(), tt.wantLeakAbs) {
				t.Errorf("response membocorkan detail internal: %s", rec.Body.String())
			}
		})
	}
}

func TestRoleIsLoadedFromDatabaseOnEveryRequest(t *testing.T) {
	getByIDCalls := 0
	service := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 9, nil },
		getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
			getByIDCalls++
			role := auth.RoleAdmin
			if getByIDCalls > 1 {
				role = auth.RoleViewer
			}
			return auth.User{ID: id, Email: "admin@example.com", Role: role}, nil
		},
		listUsersFn: func(context.Context, int, int64) (auth.UserListResult, error) {
			return auth.UserListResult{}, nil
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/users", "", "Bearer token-yang-sama")
	if rec.Code != http.StatusOK {
		t.Fatalf("request pertama status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	rec = performJSONRequest(t, router, http.MethodGet, "/api/v1/users", "", "Bearer token-yang-sama")
	assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
	if getByIDCalls != 2 {
		t.Errorf("GetByID dipanggil %d kali, want 2 (role harus dibaca ulang tiap request)", getByIDCalls)
	}
}

func TestRecordsAllowedForAllRolesAndDeniedUnknownRole(t *testing.T) {
	for _, role := range []auth.Role{auth.RoleAdmin, auth.RoleOperator, auth.RoleViewer} {
		t.Run(string(role), func(t *testing.T) {
			authService := &fakeAuthService{
				parseTokenFn: func(string) (int64, error) { return 3, nil },
				getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
					return auth.User{ID: id, Email: "user@example.com", Role: role}, nil
				},
			}
			recordsService := &fakeRecordsService{
				listFn: func(context.Context, records.ListParams) (records.ListResult, error) {
					return records.ListResult{}, nil
				},
			}
			router := NewRouter(fakePinger{}, authService, recordsService)

			rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/records", "", "Bearer token-valid")
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
			}
		})
	}

	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 3, nil },
		getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
			return auth.User{ID: id, Role: auth.Role("guest")}, nil
		},
	}
	router := NewRouter(fakePinger{}, authService, &fakeRecordsService{})
	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/records", "", "Bearer token-valid")
	assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
}

func TestRequireAuthUserLookupErrors(t *testing.T) {
	t.Run("user tidak ditemukan", func(t *testing.T) {
		service := &fakeAuthService{
			parseTokenFn: func(string) (int64, error) { return 3, nil },
			getByIDFn: func(context.Context, int64) (auth.User, error) {
				return auth.User{}, auth.ErrUserNotFound
			},
		}
		router := NewRouter(fakePinger{}, service, nil)
		rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/auth/me", "", "Bearer token-valid")
		assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	})

	t.Run("error database", func(t *testing.T) {
		service := &fakeAuthService{
			parseTokenFn: func(string) (int64, error) { return 3, nil },
			getByIDFn: func(context.Context, int64) (auth.User, error) {
				return auth.User{}, errors.New("detail database rahasia")
			},
		}
		router := NewRouter(fakePinger{}, service, nil)
		rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/auth/me", "", "Bearer token-valid")
		assertAPIError(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
		if strings.Contains(rec.Body.String(), "detail database rahasia") {
			t.Errorf("response membocorkan detail internal: %s", rec.Body.String())
		}
	})
}

func base64RawURL(raw []byte) string {
	return base64.RawURLEncoding.EncodeToString(raw)
}
