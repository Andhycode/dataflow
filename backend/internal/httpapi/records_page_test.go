package httpapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"testing"

	"dataflow/internal/records"
)

func TestRecordsHandlerPassesValidatedPageToService(t *testing.T) {
	var gotParams records.ListParams
	service := &fakeRecordsService{
		listFn: func(_ context.Context, params records.ListParams) (records.ListResult, error) {
			gotParams = params
			return records.ListResult{
				Records: []records.Record{
					{ID: 1, Code: "REC-0000001", Name: "Direct Page", Category: "books", Status: "active", Amount: "10.00"},
				},
				HasMoreForward: true,
				HasMoreReverse: true,
				NextCursor:     "next",
				PrevCursor:     "prev",
			}, nil
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(token string) (int64, error) { return 7, nil },
	}
	router := NewRouter(fakePinger{}, authService, service)

	query := url.Values{
		"page":  {"500"},
		"limit": {"20"},
		"sort":  {"created_at"},
		"order": {"desc"},
	}
	rec := performJSONRequest(t, router, http.MethodGet, "/api/v1/records?"+query.Encode(), "", "Bearer token-valid")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	if gotParams.Page == nil || *gotParams.Page != 500 {
		t.Fatalf("params.Page = %v, want 500", gotParams.Page)
	}
	if gotParams.Cursor != nil {
		t.Errorf("params.Cursor = %+v, want nil sebelum service resolve anchor", gotParams.Cursor)
	}
	if gotParams.Limit != 20 || gotParams.Sort != records.SortCreatedAt || gotParams.Order != records.OrderDesc {
		t.Errorf("params = %+v", gotParams)
	}

	var body struct {
		Data []records.Record `json:"data"`
		Page struct {
			Limit          int    `json:"limit"`
			HasMoreForward bool   `json:"has_more_forward"`
			HasMoreReverse bool   `json:"has_more_reverse"`
			NextCursor     string `json:"next_cursor"`
			PrevCursor     string `json:"prev_cursor"`
		} `json:"page"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
	}
	if len(body.Data) != 1 || body.Data[0].ID != 1 {
		t.Errorf("data = %+v, want 1 record id 1", body.Data)
	}
	if body.Page.Limit != 20 || !body.Page.HasMoreForward || !body.Page.HasMoreReverse ||
		body.Page.NextCursor != "next" || body.Page.PrevCursor != "prev" {
		t.Errorf("page response berubah: %+v", body.Page)
	}
}

func TestRecordsHandlerRejectsInvalidPageBeforeService(t *testing.T) {
	service := &fakeRecordsService{
		listFn: func(context.Context, records.ListParams) (records.ListResult, error) {
			t.Fatal("service.List dipanggil untuk page tidak valid")
			return records.ListResult{}, nil
		},
	}
	authService := &fakeAuthService{
		parseTokenFn: func(string) (int64, error) { return 1, nil },
	}
	router := NewRouter(fakePinger{}, authService, service)

	paths := []string{
		"/api/v1/records?page=0",
		"/api/v1/records?page=-1",
		"/api/v1/records?page=1.5",
		"/api/v1/records?page=abc",
		"/api/v1/records?page=",
		"/api/v1/records?page=2&cursor=abc",
		"/api/v1/records?page=2&limit=10",
		"/api/v1/records?page=2&sort=amount",
		"/api/v1/records?page=2&order=asc",
		"/api/v1/records?page=2&category=books",
		"/api/v1/records?page=2&status=active",
		"/api/v1/records?page=2&q=falcon",
		"/api/v1/records?page=2&direction=reverse",
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			rec := performJSONRequest(t, router, http.MethodGet, path, "", "Bearer token-valid")
			assertAPIError(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		})
	}
}

func TestRecordsHandlerDocumentsDirectPageErrorsSafely(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{
			name:       "generation tidak tersedia",
			err:        &records.PageError{Kind: records.PageErrorGenerationUnavailable, Message: "anchor halaman langsung belum tersedia untuk konteks ini"},
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "PAGE_GENERATION_UNAVAILABLE",
		},
		{
			name:       "anchor tidak ditemukan",
			err:        &records.PageError{Kind: records.PageErrorAnchorNotFound, Message: "anchor halaman tujuan tidak ditemukan"},
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "PAGE_ANCHOR_NOT_FOUND",
		},
		{
			name:       "cursor anchor rusak",
			err:        &records.PageError{Kind: records.PageErrorInvalidAnchorCursor, Message: "cursor anchor halaman tujuan tidak valid"},
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "PAGE_ANCHOR_INVALID",
		},
		{
			name:       "metadata tidak konsisten",
			err:        &records.PageError{Kind: records.PageErrorMetadataInconsistent, Message: "metadata generation anchor tidak konsisten"},
			wantStatus: http.StatusServiceUnavailable,
			wantCode:   "PAGE_GENERATION_INVALID",
		},
		{
			name:       "page melebihi total",
			err:        &records.ValidationError{Message: "page melebihi total halaman"},
			wantStatus: http.StatusBadRequest,
			wantCode:   "VALIDATION_ERROR",
		},
		{
			name:       "error database internal",
			err:        errors.New("postgres://user:secret@host/db detail internal"),
			wantStatus: http.StatusInternalServerError,
			wantCode:   "INTERNAL_ERROR",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeRecordsService{
				listFn: func(context.Context, records.ListParams) (records.ListResult, error) {
					return records.ListResult{}, tt.err
				},
			}
			authService := &fakeAuthService{
				parseTokenFn: func(string) (int64, error) { return 1, nil },
			}
			router := NewRouter(fakePinger{}, authService, service)
			rec := performJSONRequest(
				t,
				router,
				http.MethodGet,
				"/api/v1/records?page=2",
				"",
				"Bearer token-valid",
			)
			assertAPIError(t, rec, tt.wantStatus, tt.wantCode)
			if strings.Contains(rec.Body.String(), "secret") || strings.Contains(rec.Body.String(), "postgres://") {
				t.Errorf("response membocorkan detail internal: %s", rec.Body.String())
			}
			if tt.wantStatus == http.StatusServiceUnavailable && strings.TrimSpace(rec.Body.String()) == "" {
				t.Error("response error kosong")
			}
		})
	}
}
