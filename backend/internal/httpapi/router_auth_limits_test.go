package httpapi

import (
	"context"
	"net/http"
	"testing"
	"time"

	"dataflow/internal/auth"
)

func TestMeEndpointNotRateLimited(t *testing.T) {
	service := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 7, nil },
		getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
			return auth.User{ID: id, Email: "user@example.com", Role: auth.RoleViewer}, nil
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	for i := 0; i < 15; i++ {
		rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/auth/me", "", "Bearer token-valid")
		if rec.Code != http.StatusOK {
			t.Fatalf("request /me ke-%d status = %d, want 200 (body=%s)", i+1, rec.Code, rec.Body.String())
		}
	}
}

func TestAuthRateLimiterAppliesToRegisterAndLogin(t *testing.T) {
	service := &fakeAuthService{
		registerFn: func(context.Context, string, string) (auth.User, error) {
			return auth.User{ID: 1, Email: "user@example.com", Role: auth.RoleViewer}, nil
		},
		loginFn: func(context.Context, string, string) (auth.LoginResult, error) {
			return auth.LoginResult{
				Token:     "token-valid",
				ExpiresAt: time.Now().Add(time.Hour),
				User:      auth.User{ID: 1, Email: "user@example.com", Role: auth.RoleViewer},
			}, nil
		},
	}
	router := NewRouter(fakePinger{}, service, nil)

	for i := 0; i < 5; i++ {
		rec := performJSONRequest(t, router, http.MethodPost, "/api/v1/auth/register", `{"email":"user@example.com","password":"rahasia123"}`, "")
		if rec.Code != http.StatusCreated {
			t.Fatalf("register ke-%d status = %d, want 201 (body=%s)", i+1, rec.Code, rec.Body.String())
		}
	}
	for i := 0; i < 5; i++ {
		rec := performJSONRequest(t, router, http.MethodPost, "/api/v1/auth/login", `{"email":"user@example.com","password":"rahasia123"}`, "")
		if rec.Code != http.StatusOK {
			t.Fatalf("login ke-%d status = %d, want 200 (body=%s)", i+1, rec.Code, rec.Body.String())
		}
	}

	rec := performJSONRequest(t, router, http.MethodPost, "/api/v1/auth/login", `{"email":"user@example.com","password":"rahasia123"}`, "")
	assertAPIError(t, rec, http.StatusTooManyRequests, "RATE_LIMITED")
}
