package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"dataflow/internal/auth"
	"dataflow/internal/records"
)

func TestDashboardHandlerRequiresAuth(t *testing.T) {
	service := &fakeRecordsService{
		dashboardFn: func(context.Context) (records.DashboardResult, error) {
			t.Fatal("service.Dashboard dipanggil tanpa token valid")
			return records.DashboardResult{}, nil
		},
	}
	router := NewRouter(fakePinger{}, &fakeAuthService{}, service)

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
			rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/dashboard", "", tt.header)
			assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
		})
	}
}

func TestDashboardAllowedForAllRolesAndDeniedUnknownRole(t *testing.T) {
	for _, role := range []auth.Role{auth.RoleAdmin, auth.RoleOperator, auth.RoleViewer} {
		t.Run(string(role), func(t *testing.T) {
			authService := &fakeAuthService{
				parseTokenFn: func(string) (int64, error) { return 3, nil },
				getByIDFn: func(_ context.Context, id int64) (auth.User, error) {
					return auth.User{ID: id, Email: "user@example.com", Role: role}, nil
				},
			}
			router := NewRouter(fakePinger{}, authService, &fakeRecordsService{})

			rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/dashboard", "", "Bearer token-valid")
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
	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/dashboard", "", "Bearer token-valid")
	assertAPIError(t, rec, http.StatusForbidden, "FORBIDDEN")
}

func TestDashboardHandlerSuccess(t *testing.T) {
	createdAt := time.Date(2026, 5, 1, 10, 20, 30, 0, time.UTC)
	service := &fakeRecordsService{
		dashboardFn: func(context.Context) (records.DashboardResult, error) {
			return records.DashboardResult{
				Summary: records.DashboardSummary{
					Total:    10,
					Active:   6,
					Inactive: 3,
					Pending:  1,
				},
				Categories: []records.CategoryCount{
					{Category: "electronics", Count: 7},
					{Category: "books", Count: 3},
				},
				Statuses: []records.StatusCount{
					{Status: "active", Count: 6},
					{Status: "inactive", Count: 3},
					{Status: "pending", Count: 1},
				},
				RecentRecords: []records.Record{
					{
						ID:        10,
						Code:      "REC-0000010",
						Name:      "Falcon Alpha",
						Category:  "electronics",
						Status:    "active",
						Amount:    "125000.00",
						CreatedAt: createdAt,
					},
				},
			}, nil
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 7, nil },
	}
	router := NewRouter(fakePinger{}, authService, service)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/dashboard", "", "Bearer token-valid")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}

	var body struct {
		Data records.DashboardResult `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
	}
	if body.Data.Summary.Total != 10 || body.Data.Summary.Active != 6 ||
		body.Data.Summary.Inactive != 3 || body.Data.Summary.Pending != 1 {
		t.Errorf("summary = %+v", body.Data.Summary)
	}
	if len(body.Data.Categories) != 2 || body.Data.Categories[0].Category != "electronics" ||
		body.Data.Categories[0].Count != 7 {
		t.Errorf("categories = %+v", body.Data.Categories)
	}
	if len(body.Data.Statuses) != 3 || body.Data.Statuses[2].Status != "pending" ||
		body.Data.Statuses[2].Count != 1 {
		t.Errorf("statuses = %+v", body.Data.Statuses)
	}
	if len(body.Data.RecentRecords) != 1 || body.Data.RecentRecords[0].ID != 10 ||
		body.Data.RecentRecords[0].Code != "REC-0000010" {
		t.Errorf("recent_records = %+v", body.Data.RecentRecords)
	}
}

func TestDashboardHandlerNilServiceDoesNotPanic(t *testing.T) {
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	router := NewRouter(fakePinger{}, authService, nil)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/dashboard", "", "Bearer token-valid")
	assertAPIError(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
	if strings.Contains(rec.Body.String(), "records service tidak tersedia") {
		t.Errorf("response membocorkan detail internal: %s", rec.Body.String())
	}
}

func TestDashboardHandlerInternalErrorDoesNotLeak(t *testing.T) {
	service := &fakeRecordsService{
		dashboardFn: func(context.Context) (records.DashboardResult, error) {
			return records.DashboardResult{}, errors.New("detail database rahasia")
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	router := NewRouter(fakePinger{}, authService, service)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/dashboard", "", "Bearer token-valid")
	assertAPIError(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
	if strings.Contains(rec.Body.String(), "detail database rahasia") {
		t.Errorf("response membocorkan detail internal: %s", rec.Body.String())
	}
}

func TestDashboardHandlerSetsQueryDeadline(t *testing.T) {
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	var deadline time.Time
	var hasDeadline bool
	service := &fakeRecordsService{
		dashboardFn: func(ctx context.Context) (records.DashboardResult, error) {
			deadline, hasDeadline = ctx.Deadline()
			return records.DashboardResult{}, nil
		},
	}
	router := NewRouter(fakePinger{}, authService, service)

	before := time.Now()
	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/dashboard", "", "Bearer token-valid")
	after := time.Now()
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	if !hasDeadline {
		t.Fatal("service.Dashboard tidak menerima context dengan deadline")
	}
	minimum := before.Add(dashboardQueryTimeout - time.Second)
	maximum := after.Add(dashboardQueryTimeout + time.Second)
	if deadline.Before(minimum) || deadline.After(maximum) {
		t.Fatalf("deadline = %v, want di antara %v dan %v", deadline, minimum, maximum)
	}
}

func TestDashboardHandlerPropagatesRequestCancellation(t *testing.T) {
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	started := make(chan struct{})
	observed := make(chan error, 1)
	service := &fakeRecordsService{
		dashboardFn: func(ctx context.Context) (records.DashboardResult, error) {
			close(started)
			<-ctx.Done()
			observed <- ctx.Err()
			return records.DashboardResult{}, ctx.Err()
		},
	}
	router := NewRouter(fakePinger{}, authService, service)

	reqCtx, cancel := context.WithCancel(context.Background())
	req := httptest.NewRequest(http.MethodGet, "/api/v1/dashboard", nil).WithContext(reqCtx)
	req.Header.Set("Authorization", "Bearer token-valid")
	rec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		router.ServeHTTP(rec, req)
		close(done)
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("service.Dashboard tidak pernah dipanggil")
	}
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handler tidak berhenti setelah request dibatalkan")
	}
	select {
	case err := <-observed:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("context error = %v, want context.Canceled", err)
		}
	default:
		t.Fatal("service.Dashboard tidak melaporkan context error")
	}
	if rec.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500 (body=%s)", rec.Code, rec.Body.String())
	}
	assertAPIError(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
}

func TestDashboardHandlerNormalizesNilSlices(t *testing.T) {
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	service := &fakeRecordsService{
		dashboardFn: func(context.Context) (records.DashboardResult, error) {
			return records.DashboardResult{}, nil
		},
	}
	router := NewRouter(fakePinger{}, authService, service)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/dashboard", "", "Bearer token-valid")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}

	var raw struct {
		Data map[string]json.RawMessage `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &raw); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
	}
	for _, field := range []string{"categories", "statuses", "recent_records"} {
		value, ok := raw.Data[field]
		if !ok {
			t.Errorf("field %q tidak ada dalam respons", field)
			continue
		}
		if string(value) != "[]" {
			t.Errorf("%s = %s, want []", field, value)
		}
	}
}
