package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"dataflow/internal/records"
)

type fakeRecordsService struct {
	listFn      func(ctx context.Context, params records.ListParams) (records.ListResult, error)
	countFn     func(ctx context.Context, params records.CountParams) (int64, error)
	dashboardFn func(ctx context.Context) (records.DashboardResult, error)
	createFn    func(ctx context.Context, params records.CreateParams) (records.Record, error)
	getFn       func(ctx context.Context, id int64) (records.Record, error)
	updateFn    func(ctx context.Context, id int64, params records.UpdateParams) (records.Record, error)
	deleteFn    func(ctx context.Context, id int64) error
}

func (f *fakeRecordsService) List(ctx context.Context, params records.ListParams) (records.ListResult, error) {
	if f.listFn != nil {
		return f.listFn(ctx, params)
	}
	return records.ListResult{}, nil
}

func (f *fakeRecordsService) Count(ctx context.Context, params records.CountParams) (int64, error) {
	if f.countFn != nil {
		return f.countFn(ctx, params)
	}
	return 0, nil
}

func (f *fakeRecordsService) Dashboard(ctx context.Context) (records.DashboardResult, error) {
	if f.dashboardFn != nil {
		return f.dashboardFn(ctx)
	}
	return records.DashboardResult{}, nil
}

func (f *fakeRecordsService) Create(ctx context.Context, params records.CreateParams) (records.Record, error) {
	if f.createFn != nil {
		return f.createFn(ctx, params)
	}
	return records.Record{}, nil
}

func (f *fakeRecordsService) Get(ctx context.Context, id int64) (records.Record, error) {
	if f.getFn != nil {
		return f.getFn(ctx, id)
	}
	return records.Record{}, nil
}

func (f *fakeRecordsService) Update(ctx context.Context, id int64, params records.UpdateParams) (records.Record, error) {
	if f.updateFn != nil {
		return f.updateFn(ctx, id, params)
	}
	return records.Record{}, nil
}

func (f *fakeRecordsService) Delete(ctx context.Context, id int64) error {
	if f.deleteFn != nil {
		return f.deleteFn(ctx, id)
	}
	return nil
}

func TestRecordsHandlerRequiresAuth(t *testing.T) {
	service := &fakeRecordsService{
		listFn: func(context.Context, records.ListParams) (records.ListResult, error) {
			t.Fatal("service.List dipanggil tanpa token valid")
			return records.ListResult{}, nil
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
			rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/records", "", tt.header)
			assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
		})
	}
}

func TestRecordsHandlerSuccess(t *testing.T) {
	contextHash, err := records.FilterContextHash("electronics", "active", "falcon")
	if err != nil {
		t.Fatalf("FilterContextHash() error = %v", err)
	}
	cursor, err := records.EncodeCursor(records.Cursor{
		Version: 2,
		Sort:    records.SortAmount,
		Order:   records.OrderAsc,
		Context: contextHash,
		Value:   "125000.00",
		ID:      99,
	})
	if err != nil {
		t.Fatalf("EncodeCursor() error = %v", err)
	}

	var gotParams records.ListParams
	service := &fakeRecordsService{
		listFn: func(_ context.Context, params records.ListParams) (records.ListResult, error) {
			gotParams = params
			return records.ListResult{
				Records: []records.Record{
					{
						ID:        10,
						Code:      "REC-0000010",
						Name:      "Falcon Alpha",
						Category:  "electronics",
						Status:    "active",
						Amount:    "125000.00",
						CreatedAt: time.Date(2026, 5, 1, 10, 20, 30, 0, time.UTC),
					},
				},
				HasMoreForward: true,
				NextCursor:     "cursor-berikutnya",
			}, nil
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(token string) (int64, error) {
			if token != "token-valid" {
				t.Fatalf("token = %q, want token-valid", token)
			}
			return 7, nil
		},
	}
	router := NewRouter(fakePinger{}, authService, service)

	query := url.Values{
		"limit":    {"2"},
		"category": {"electronics"},
		"status":   {"active"},
		"q":        {"falcon"},
		"sort":     {"amount"},
		"order":    {"asc"},
		"cursor":   {cursor},
	}
	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/records?"+query.Encode(), "", "Bearer token-valid")

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, http.StatusOK, rec.Body.String())
	}
	if strings.Contains(rec.Body.String(), "password_hash") {
		t.Errorf("response tidak boleh memuat password_hash: %s", rec.Body.String())
	}
	if gotParams.Limit != 2 || gotParams.Category != "electronics" || gotParams.Status != "active" {
		t.Errorf("params ke service = %+v", gotParams)
	}
	if gotParams.Query != "falcon" || gotParams.Sort != records.SortAmount || gotParams.Order != records.OrderAsc {
		t.Errorf("search/sort ke service = %+v", gotParams)
	}
	if gotParams.Cursor == nil || gotParams.Cursor.ID != 99 || gotParams.Cursor.Value != "125000.00" {
		t.Errorf("cursor ke service = %+v", gotParams.Cursor)
	}

	var body struct {
		Data []struct {
			ID        int64     `json:"id"`
			Code      string    `json:"code"`
			Name      string    `json:"name"`
			Category  string    `json:"category"`
			Status    string    `json:"status"`
			Amount    string    `json:"amount"`
			CreatedAt time.Time `json:"created_at"`
		} `json:"data"`
		Page struct {
			Limit          int    `json:"limit"`
			HasMoreForward bool   `json:"has_more_forward"`
			NextCursor     string `json:"next_cursor"`
		} `json:"page"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
	}
	if len(body.Data) != 1 {
		t.Fatalf("jumlah data = %d, want 1", len(body.Data))
	}
	got := body.Data[0]
	if got.ID != 10 || got.Code != "REC-0000010" || got.Amount != "125000.00" {
		t.Errorf("data record = %+v", got)
	}
	if !got.CreatedAt.Equal(time.Date(2026, 5, 1, 10, 20, 30, 0, time.UTC)) {
		t.Errorf("created_at = %v", got.CreatedAt)
	}
	if body.Page.Limit != 2 || !body.Page.HasMoreForward || body.Page.NextCursor != "cursor-berikutnya" {
		t.Errorf("page = %+v", body.Page)
	}
}

func TestRecordsHandlerEmptyDataIsArray(t *testing.T) {
	service := &fakeRecordsService{
		listFn: func(context.Context, records.ListParams) (records.ListResult, error) {
			return records.ListResult{Records: nil, HasMoreForward: false}, nil
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	router := NewRouter(fakePinger{}, authService, service)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/records", "", "Bearer token-valid")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	var body struct {
		Data []json.RawMessage `json:"data"`
		Page struct {
			Limit          int    `json:"limit"`
			HasMoreForward bool   `json:"has_more_forward"`
			NextCursor     string `json:"next_cursor"`
		} `json:"page"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if body.Data == nil || len(body.Data) != 0 {
		t.Errorf("data = %#v, want array kosong", body.Data)
	}
	if body.Page.Limit != records.DefaultLimit || body.Page.HasMoreForward || body.Page.NextCursor != "" {
		t.Errorf("page = %+v", body.Page)
	}
}

func TestRecordsHandlerValidationErrors(t *testing.T) {
	service := &fakeRecordsService{
		listFn: func(context.Context, records.ListParams) (records.ListResult, error) {
			t.Fatal("service.List dipanggil untuk parameter tidak valid")
			return records.ListResult{}, nil
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	router := NewRouter(fakePinger{}, authService, service)

	contextHash, err := records.FilterContextHash("electronics", "active", "falcon")
	if err != nil {
		t.Fatalf("FilterContextHash() error = %v", err)
	}
	validCursor, err := records.EncodeCursor(records.Cursor{
		Version: 2,
		Sort:    records.SortCreatedAt,
		Order:   records.OrderDesc,
		Context: contextHash,
		Value:   "2026-05-01T10:20:30.123456Z",
		ID:      10,
	})
	if err != nil {
		t.Fatalf("EncodeCursor() error = %v", err)
	}

	paths := []string{
		"/api/v1/records?limit=0",
		"/api/v1/records?limit=101",
		"/api/v1/records?category=unknown",
		"/api/v1/records?status=deleted",
		"/api/v1/records?sort=name",
		"/api/v1/records?order=up",
		"/api/v1/records?q=ab",
		"/api/v1/records?cursor=bm90LWEtY3Vyc29y",
		"/api/v1/records?category=books&cursor=" + validCursor,
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			rec := performJSONRequest(t, router, http.MethodGet, path, "", "Bearer token-valid")
			assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		})
	}
}

func TestCountRecordsHandlerSuccess(t *testing.T) {
	var gotParams records.CountParams
	service := &fakeRecordsService{
		countFn: func(_ context.Context, params records.CountParams) (int64, error) {
			gotParams = params
			return 1500000, nil
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(token string) (int64, error) {
			if token != "token-valid" {
				t.Fatalf("token = %q, want token-valid", token)
			}
			return 7, nil
		},
	}
	router := NewRouter(fakePinger{}, authService, service)

	rec := performJSONRequest(
		t,
		router,
		http.MethodGet,
		"/api/v1/records/count?category=electronics&status=active&q=falcon",
		"",
		"Bearer token-valid",
	)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	if gotParams.Category != "electronics" || gotParams.Status != "active" || gotParams.Query != "falcon" {
		t.Errorf("params ke service = %+v", gotParams)
	}
	var body struct {
		Count int64 `json:"count"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
	}
	if body.Count != 1500000 {
		t.Errorf("count = %d, want 1500000", body.Count)
	}
}

func TestCountRecordsHandlerRequiresAuthAndValidatesParams(t *testing.T) {
	service := &fakeRecordsService{
		countFn: func(context.Context, records.CountParams) (int64, error) {
			t.Fatal("service.Count dipanggil untuk request tidak valid")
			return 0, nil
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	router := NewRouter(fakePinger{}, authService, service)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/records/count", "", "")
	assertAPIError(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")

	paths := []string{
		"/api/v1/records/count?category=unknown",
		"/api/v1/records/count?status=deleted",
		"/api/v1/records/count?q=ab",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			rec := performJSONRequest(t, router, http.MethodGet, path, "", "Bearer token-valid")
			assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		})
	}
}

func TestCountRecordsHandlerInternalErrorDoesNotLeak(t *testing.T) {
	service := &fakeRecordsService{
		countFn: func(context.Context, records.CountParams) (int64, error) {
			return 0, errors.New("detail database rahasia")
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	router := NewRouter(fakePinger{}, authService, service)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/records/count", "", "Bearer token-valid")
	assertAPIError(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
	if strings.Contains(rec.Body.String(), "detail database rahasia") {
		t.Errorf("response membocorkan detail internal: %s", rec.Body.String())
	}
}

func TestRecordsHandlerNilServiceDoesNotPanic(t *testing.T) {
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	router := NewRouter(fakePinger{}, authService, nil)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/records", "", "Bearer token-valid")
	assertAPIError(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
	if strings.Contains(rec.Body.String(), "records service tidak tersedia") {
		t.Errorf("response membocorkan detail internal: %s", rec.Body.String())
	}
}

func TestRecordsHandlerInternalErrorDoesNotLeak(t *testing.T) {
	service := &fakeRecordsService{
		listFn: func(context.Context, records.ListParams) (records.ListResult, error) {
			return records.ListResult{}, errors.New("detail database rahasia")
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	router := NewRouter(fakePinger{}, authService, service)

	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/records", "", "Bearer token-valid")
	assertAPIError(t, rec, http.StatusInternalServerError, "INTERNAL_ERROR")
	if strings.Contains(rec.Body.String(), "detail database rahasia") {
		t.Errorf("response membocorkan detail internal: %s", rec.Body.String())
	}
}

func TestRecordsHandlerPostRequiresAuth(t *testing.T) {
	router := NewRouter(fakePinger{}, &fakeAuthService{}, &fakeRecordsService{})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/records", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("status = %d, want 401 (POST kini memerlukan autentikasi)", rec.Code)
	}
}

func assertAPIError(t *testing.T, rec *httptest.ResponseRecorder, wantStatus int, wantCode string) {
	t.Helper()
	if rec.Code != wantStatus {
		t.Fatalf("status = %d, want %d (body=%s)", rec.Code, wantStatus, rec.Body.String())
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode error response: %v (body=%s)", err, rec.Body.String())
	}
	if body.Error.Code != wantCode {
		t.Errorf("error.code = %q, want %q", body.Error.Code, wantCode)
	}
	if body.Error.Message == "" {
		t.Error("error.message kosong")
	}
}
