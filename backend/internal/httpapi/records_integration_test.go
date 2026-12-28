package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"

	"dataflow/internal/auth"
	"dataflow/internal/database"
	"dataflow/internal/httpapi"
	"dataflow/internal/records"
	"dataflow/migrations"
)

// TestRecordsListIntegration membutuhkan database PostgreSQL khusus test yang
// boleh diubah. Jalankan dengan:
//
//	TEST_DATABASE_URL=postgres://... go test ./internal/httpapi -run RecordsListIntegration -v
func TestRecordsListIntegration(t *testing.T) {
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; integration test records dilewati")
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
	email := fmt.Sprintf("records-test-%d@example.com", now)
	codePrefix := fmt.Sprintf("IT-%d-", now)
	marker := fmt.Sprintf("itest%d", now)
	t.Cleanup(func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cleanupCancel()
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM records WHERE code LIKE $1`, codePrefix+"%"); err != nil {
			t.Errorf("cleanup records gagal: %v", err)
		}
		if _, err := pool.Exec(cleanupCtx, `DELETE FROM users WHERE email = $1`, email); err != nil {
			t.Errorf("cleanup users gagal: %v", err)
		}
	})

	authService, err := auth.NewService(pool, strings.Repeat("s", 32), time.Hour)
	if err != nil {
		t.Fatalf("auth.NewService() error = %v", err)
	}
	if _, err := authService.Register(ctx, email, "rahasia123"); err != nil {
		t.Fatalf("register user test: %v", err)
	}
	login, err := authService.Login(ctx, email, "rahasia123")
	if err != nil {
		t.Fatalf("login user test: %v", err)
	}
	token := login.Token

	baseTime := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	insertRows := []struct {
		name      string
		category  string
		status    string
		amount    string
		createdAt time.Time
	}{
		{name: "Alpha " + marker, category: "electronics", status: "active", amount: "9.99", createdAt: baseTime},
		{name: "Beta " + marker, category: "electronics", status: "active", amount: "100.00", createdAt: baseTime},
		{name: "Gamma " + marker, category: "fashion", status: "inactive", amount: "1000.00", createdAt: baseTime.Add(time.Minute)},
		{name: "Delta " + marker, category: "electronics", status: "active", amount: "10.05", createdAt: baseTime.Add(2 * time.Minute)},
		{name: "Epsilon " + marker, category: "books", status: "pending", amount: "20.00", createdAt: baseTime.Add(3 * time.Minute)},
		{name: "Zeta " + marker, category: "electronics", status: "inactive", amount: "100.00", createdAt: baseTime.Add(4 * time.Minute)},
		{name: "Eta " + marker, category: "electronics", status: "active", amount: "9999.96", createdAt: baseTime.Add(5 * time.Minute)},
		{name: "Theta " + marker, category: "toys", status: "active", amount: "99999.30", createdAt: baseTime.Add(6 * time.Minute)},
	}

	ids := make([]int64, len(insertRows))
	codes := make([]string, len(insertRows))
	amounts := make([]string, len(insertRows))
	for i, row := range insertRows {
		code := fmt.Sprintf("%s%02d", codePrefix, i+1)
		codes[i] = code
		amounts[i] = row.amount
		var amount pgtype.Numeric
		if err := amount.Scan(row.amount); err != nil {
			t.Fatalf("parse amount %q: %v", row.amount, err)
		}
		if err := pool.QueryRow(ctx, `
			INSERT INTO records (code, name, category, status, amount, created_at)
			VALUES ($1, $2, $3, $4, $5, $6)
			RETURNING id
		`, code, row.name, row.category, row.status, amount, row.createdAt).Scan(&ids[i]); err != nil {
			t.Fatalf("insert record %d: %v", i, err)
		}
	}

	recordService := records.NewService(pool)
	router := httpapi.NewRouter(pool, authService, recordService)

	request := func(path, authorization string) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(http.MethodGet, path, nil)
		if authorization != "" {
			req.Header.Set("Authorization", authorization)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}

	type listResponse struct {
		Data []records.Record `json:"data"`
		Page struct {
			Limit          int    `json:"limit"`
			HasMoreForward bool   `json:"has_more_forward"`
			HasMoreReverse bool   `json:"has_more_reverse"`
			NextCursor     string `json:"next_cursor"`
			PrevCursor     string `json:"prev_cursor"`
		} `json:"page"`
	}

	collectPages := func(values url.Values) ([]records.Record, int) {
		t.Helper()
		var all []records.Record
		pages := 0
		for {
			if pages > 10 {
				t.Fatal("pagination melebihi 10 halaman; kemungkinan cursor berulang")
			}
			rec := request("/api/v1/records?"+values.Encode(), "Bearer "+token)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
			}
			if strings.Contains(rec.Body.String(), "password_hash") {
				t.Errorf("response records memuat password_hash: %s", rec.Body.String())
			}
			var body listResponse
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
			}
			pages++
			all = append(all, body.Data...)
			if !body.Page.HasMoreForward {
				if body.Page.NextCursor != "" {
					t.Errorf("next_cursor = %q saat has_more_forward=false", body.Page.NextCursor)
				}
				break
			}
			if body.Page.NextCursor == "" {
				t.Fatal("has_more_forward=true tetapi next_cursor kosong")
			}
			values.Set("cursor", body.Page.NextCursor)
		}
		return all, pages
	}

	// Endpoint wajib dilindungi JWT.
	rec := request("/api/v1/records", "")
	assertErrorResponse(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")
	rec = request("/api/v1/records", "Bearer token-invalid")
	assertErrorResponse(t, rec, http.StatusUnauthorized, "UNAUTHORIZED")

	// Uji keyset pagination untuk kedua sorting dan kedua arah.
	sortTests := []struct {
		name    string
		sort    string
		order   string
		wantIdx []int
	}{
		{
			name:    "created_at desc",
			sort:    "created_at",
			order:   "desc",
			wantIdx: []int{7, 6, 5, 4, 3, 2, 1, 0},
		},
		{
			name:    "created_at asc",
			sort:    "created_at",
			order:   "asc",
			wantIdx: []int{1, 0, 2, 3, 4, 5, 6, 7},
		},
		{
			name:    "amount desc",
			sort:    "amount",
			order:   "desc",
			wantIdx: []int{7, 6, 2, 5, 1, 4, 3, 0},
		},
		{
			name:    "amount asc",
			sort:    "amount",
			order:   "asc",
			wantIdx: []int{0, 3, 4, 1, 5, 2, 6, 7},
		},
	}
	for _, tt := range sortTests {
		t.Run(tt.name, func(t *testing.T) {
			values := url.Values{
				"q":     {marker},
				"sort":  {tt.sort},
				"order": {tt.order},
				"limit": {"3"},
			}
			got, pages := collectPages(values)
			if pages != 3 {
				t.Errorf("jumlah halaman = %d, want 3", pages)
			}
			if len(got) != len(tt.wantIdx) {
				t.Fatalf("jumlah record = %d, want %d", len(got), len(tt.wantIdx))
			}
			seen := make(map[int64]bool, len(got))
			for i, record := range got {
				wantID := ids[tt.wantIdx[i]]
				if record.ID != wantID {
					t.Errorf("record[%d].id = %d, want %d", i, record.ID, wantID)
				}
				if record.Amount != amounts[tt.wantIdx[i]] {
					t.Errorf("record[%d].amount = %q, want %q", i, record.Amount, amounts[tt.wantIdx[i]])
				}
				if seen[record.ID] {
					t.Errorf("record id %d muncul lebih dari sekali", record.ID)
				}
				seen[record.ID] = true
			}
		})
	}

	requestList := func(values url.Values) listResponse {
		t.Helper()
		rec := request("/api/v1/records?"+values.Encode(), "Bearer "+token)
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
		}
		var body listResponse
		if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
			t.Fatalf("decode response: %v (body=%s)", err, rec.Body.String())
		}
		return body
	}

	cloneValues := func(base url.Values) url.Values {
		cloned := make(url.Values, len(base)+4)
		for key, values := range base {
			cloned[key] = append([]string(nil), values...)
		}
		return cloned
	}

	// Lompatan langsung ke halaman terakhir memakai reverse keyset tanpa
	// cursor dan limit sebesar sisa halaman (totalCount % limit atau limit).
	lastPageCases := []struct {
		name               string
		pageSize           int
		wantLastLen        int
		prevHasMoreReverse bool
	}{
		{name: "total tidak habis dibagi limit", pageSize: 3, wantLastLen: 2, prevHasMoreReverse: true},
		{name: "total habis dibagi limit", pageSize: 4, wantLastLen: 4, prevHasMoreReverse: false},
	}
	for _, sortCase := range sortTests {
		for _, pageCase := range lastPageCases {
			t.Run("last "+sortCase.name+" "+pageCase.name, func(t *testing.T) {
				lastLen := len(sortCase.wantIdx) % pageCase.pageSize
				if lastLen == 0 {
					lastLen = pageCase.pageSize
				}
				if lastLen != pageCase.wantLastLen {
					t.Fatalf("lastPageSize = %d, want %d", lastLen, pageCase.wantLastLen)
				}
				lastStart := len(sortCase.wantIdx) - lastLen

				lastValues := url.Values{
					"q":         {marker},
					"sort":      {sortCase.sort},
					"order":     {sortCase.order},
					"limit":     {fmt.Sprintf("%d", lastLen)},
					"direction": {"reverse"},
				}
				last := requestList(lastValues)
				if len(last.Data) != lastLen {
					t.Fatalf("jumlah data halaman terakhir = %d, want %d", len(last.Data), lastLen)
				}
				if last.Page.HasMoreForward || last.Page.NextCursor != "" {
					t.Errorf("halaman terakhir harus tanpa halaman berikutnya: page=%+v", last.Page)
				}
				if !last.Page.HasMoreReverse || last.Page.PrevCursor == "" {
					t.Errorf("halaman terakhir harus punya halaman sebelumnya: page=%+v", last.Page)
				}
				for i, record := range last.Data {
					wantIdx := sortCase.wantIdx[lastStart+i]
					if record.ID != ids[wantIdx] {
						t.Errorf("last.data[%d].id = %d, want %d", i, record.ID, ids[wantIdx])
					}
					if record.Amount != amounts[wantIdx] {
						t.Errorf("last.data[%d].amount = %q, want %q", i, record.Amount, amounts[wantIdx])
					}
				}

				prevValues := url.Values{
					"q":         {marker},
					"sort":      {sortCase.sort},
					"order":     {sortCase.order},
					"limit":     {fmt.Sprintf("%d", pageCase.pageSize)},
					"direction": {"reverse"},
					"cursor":    {last.Page.PrevCursor},
				}
				previous := requestList(prevValues)
				wantPrevLen := pageCase.pageSize
				if lastStart < wantPrevLen {
					wantPrevLen = lastStart
				}
				if len(previous.Data) != wantPrevLen {
					t.Fatalf("jumlah data previous = %d, want %d", len(previous.Data), wantPrevLen)
				}
				prevStart := lastStart - wantPrevLen
				for i, record := range previous.Data {
					wantIdx := sortCase.wantIdx[prevStart+i]
					if record.ID != ids[wantIdx] {
						t.Errorf("previous.data[%d].id = %d, want %d", i, record.ID, ids[wantIdx])
					}
				}
				if previous.Page.HasMoreReverse != pageCase.prevHasMoreReverse {
					t.Errorf("previous.has_more_reverse = %v, want %v", previous.Page.HasMoreReverse, pageCase.prevHasMoreReverse)
				}
				if !previous.Page.HasMoreForward || previous.Page.NextCursor == "" {
					t.Errorf("previous harus punya halaman berikutnya: page=%+v", previous.Page)
				}
				if pageCase.prevHasMoreReverse && previous.Page.PrevCursor == "" {
					t.Error("previous.prev_cursor kosong padahal masih ada halaman sebelumnya")
				}
				if !pageCase.prevHasMoreReverse && previous.Page.PrevCursor != "" {
					t.Errorf("previous.prev_cursor = %q padahal halaman pertama", previous.Page.PrevCursor)
				}

				nextValues := cloneValues(prevValues)
				nextValues.Del("direction")
				nextValues.Set("limit", fmt.Sprintf("%d", pageCase.pageSize))
				nextValues.Set("cursor", previous.Page.NextCursor)
				backToLast := requestList(nextValues)
				if len(backToLast.Data) != lastLen {
					t.Fatalf("jumlah data kembali ke halaman terakhir = %d, want %d", len(backToLast.Data), lastLen)
				}
				if backToLast.Page.HasMoreForward || backToLast.Page.NextCursor != "" {
					t.Errorf("berikutnya dari halaman sebelum terakhir harus berhenti di halaman terakhir: page=%+v", backToLast.Page)
				}
				for i, record := range backToLast.Data {
					wantIdx := sortCase.wantIdx[lastStart+i]
					if record.ID != ids[wantIdx] {
						t.Errorf("backToLast.data[%d].id = %d, want %d", i, record.ID, ids[wantIdx])
					}
				}
			})
		}
	}

	// Last tetap mempertahankan filter, search, sort, dan order aktif.
	lastFilterCases := []struct {
		name    string
		base    url.Values
		sort    string
		order   string
		limit   int
		wantIdx []int
	}{
		{
			name: "filter dan search aktif",
			base: url.Values{
				"q":        {marker},
				"category": {"electronics"},
				"status":   {"active"},
			},
			sort:    "created_at",
			order:   "desc",
			limit:   3,
			wantIdx: []int{6, 3, 1, 0},
		},
		{
			name:    "search kode exact",
			base:    url.Values{"q": {codes[2]}},
			sort:    "amount",
			order:   "asc",
			limit:   20,
			wantIdx: []int{2},
		},
	}
	for _, tt := range lastFilterCases {
		t.Run("last "+tt.name, func(t *testing.T) {
			lastLen := len(tt.wantIdx) % tt.limit
			if lastLen == 0 {
				lastLen = tt.limit
			}
			lastStart := len(tt.wantIdx) - lastLen
			lastValues := cloneValues(tt.base)
			lastValues.Set("sort", tt.sort)
			lastValues.Set("order", tt.order)
			lastValues.Set("limit", fmt.Sprintf("%d", lastLen))
			lastValues.Set("direction", "reverse")

			last := requestList(lastValues)
			if len(last.Data) != lastLen {
				t.Fatalf("jumlah data halaman terakhir = %d, want %d", len(last.Data), lastLen)
			}
			if last.Page.HasMoreForward || last.Page.NextCursor != "" {
				t.Errorf("halaman terakhir = %+v, want has_more_forward=false", last.Page)
			}
			for i, record := range last.Data {
				if record.ID != ids[tt.wantIdx[lastStart+i]] {
					t.Errorf("last.data[%d].id = %d, want %d", i, record.ID, ids[tt.wantIdx[lastStart+i]])
				}
			}
			if lastStart == 0 {
				if last.Page.HasMoreReverse || last.Page.PrevCursor != "" {
					t.Errorf("halaman terakhir satu-satunya = %+v, want tanpa prev", last.Page)
				}
				return
			}
			if !last.Page.HasMoreReverse || last.Page.PrevCursor == "" {
				t.Errorf("halaman terakhir = %+v, want prev_cursor", last.Page)
			}
			prevValues := cloneValues(lastValues)
			prevValues.Set("limit", fmt.Sprintf("%d", tt.limit))
			prevValues.Set("cursor", last.Page.PrevCursor)
			previous := requestList(prevValues)
			prevStart := lastStart - len(previous.Data)
			if len(previous.Data) == 0 || prevStart < 0 {
				t.Fatalf("jumlah data previous = %d, lastStart = %d", len(previous.Data), lastStart)
			}
			for i, record := range previous.Data {
				if record.ID != ids[tt.wantIdx[prevStart+i]] {
					t.Errorf("previous.data[%d].id = %d, want %d", i, record.ID, ids[tt.wantIdx[prevStart+i]])
				}
			}
			for _, record := range previous.Data {
				if record.Category != tt.base.Get("category") && tt.base.Get("category") != "" {
					t.Errorf("filter category berubah: %q", record.Category)
				}
			}
		})
	}

	// Uji filter kategori/status bersama pencarian.
	filterTests := []struct {
		name    string
		values  url.Values
		wantIdx []int
	}{
		{
			name:    "category electronics",
			values:  url.Values{"category": {"electronics"}},
			wantIdx: []int{6, 5, 3, 1, 0},
		},
		{
			name:    "status active",
			values:  url.Values{"status": {"active"}},
			wantIdx: []int{7, 6, 3, 1, 0},
		},
		{
			name: "category dan status",
			values: url.Values{
				"category": {"electronics"},
				"status":   {"active"},
			},
			wantIdx: []int{6, 3, 1, 0},
		},
		{
			name:    "category books",
			values:  url.Values{"category": {"books"}},
			wantIdx: []int{4},
		},
	}
	for _, tt := range filterTests {
		t.Run(tt.name, func(t *testing.T) {
			values := tt.values
			values.Set("q", marker)
			values.Set("limit", "100")
			got, pages := collectPages(values)
			if pages != 1 {
				t.Errorf("jumlah halaman = %d, want 1", pages)
			}
			if len(got) != len(tt.wantIdx) {
				t.Fatalf("jumlah record = %d, want %d", len(got), len(tt.wantIdx))
			}
			for i, record := range got {
				if record.ID != ids[tt.wantIdx[i]] {
					t.Errorf("record[%d].id = %d, want %d", i, record.ID, ids[tt.wantIdx[i]])
				}
			}
		})
	}

	// Tie-breaker id harus menyeberang batas halaman pada sort amount.
	amountTieTests := []struct {
		name    string
		order   string
		wantIdx []int
	}{
		{name: "amount asc tie di batas halaman", order: "asc", wantIdx: []int{0, 3, 4, 1, 5, 2, 6, 7}},
		{name: "amount desc tie di batas halaman", order: "desc", wantIdx: []int{7, 6, 2, 5, 1, 4, 3, 0}},
	}
	for _, tt := range amountTieTests {
		t.Run(tt.name, func(t *testing.T) {
			values := url.Values{
				"q":     {marker},
				"sort":  {"amount"},
				"order": {tt.order},
				"limit": {"4"},
			}
			got, pages := collectPages(values)
			if pages != 2 {
				t.Errorf("jumlah halaman = %d, want 2", pages)
			}
			if len(got) != len(tt.wantIdx) {
				t.Fatalf("jumlah record = %d, want %d", len(got), len(tt.wantIdx))
			}
			seen := make(map[int64]bool, len(got))
			for i, record := range got {
				wantID := ids[tt.wantIdx[i]]
				if record.ID != wantID {
					t.Errorf("record[%d].id = %d, want %d", i, record.ID, wantID)
				}
				if record.Amount != amounts[tt.wantIdx[i]] {
					t.Errorf("record[%d].amount = %q, want %q", i, record.Amount, amounts[tt.wantIdx[i]])
				}
				if seen[record.ID] {
					t.Errorf("record id %d muncul lebih dari sekali", record.ID)
				}
				seen[record.ID] = true
			}
		})
	}

	// Filter category/status/gabungan dengan sort amount dan cursor.
	amountFilterTests := []struct {
		name      string
		values    url.Values
		wantIdx   []int
		wantPages int
	}{
		{
			name:      "category amount desc",
			values:    url.Values{"category": {"electronics"}, "sort": {"amount"}, "order": {"desc"}, "limit": {"2"}},
			wantIdx:   []int{6, 5, 1, 3, 0},
			wantPages: 3,
		},
		{
			name:      "category amount asc",
			values:    url.Values{"category": {"electronics"}, "sort": {"amount"}, "order": {"asc"}, "limit": {"2"}},
			wantIdx:   []int{0, 3, 1, 5, 6},
			wantPages: 3,
		},
		{
			name:      "status amount desc",
			values:    url.Values{"status": {"active"}, "sort": {"amount"}, "order": {"desc"}, "limit": {"2"}},
			wantIdx:   []int{7, 6, 1, 3, 0},
			wantPages: 3,
		},
		{
			name:      "status amount asc",
			values:    url.Values{"status": {"active"}, "sort": {"amount"}, "order": {"asc"}, "limit": {"2"}},
			wantIdx:   []int{0, 3, 1, 6, 7},
			wantPages: 3,
		},
		{
			name:      "category dan status amount desc",
			values:    url.Values{"category": {"electronics"}, "status": {"active"}, "sort": {"amount"}, "order": {"desc"}, "limit": {"2"}},
			wantIdx:   []int{6, 1, 3, 0},
			wantPages: 2,
		},
		{
			name:      "category dan status amount asc",
			values:    url.Values{"category": {"electronics"}, "status": {"active"}, "sort": {"amount"}, "order": {"asc"}, "limit": {"2"}},
			wantIdx:   []int{0, 3, 1, 6},
			wantPages: 2,
		},
	}
	for _, tt := range amountFilterTests {
		t.Run(tt.name, func(t *testing.T) {
			values := tt.values
			values.Set("q", marker)
			got, pages := collectPages(values)
			if pages != tt.wantPages {
				t.Errorf("jumlah halaman = %d, want %d", pages, tt.wantPages)
			}
			if len(got) != len(tt.wantIdx) {
				t.Fatalf("jumlah record = %d, want %d", len(got), len(tt.wantIdx))
			}
			seen := make(map[int64]bool, len(got))
			for i, record := range got {
				wantID := ids[tt.wantIdx[i]]
				if record.ID != wantID {
					t.Errorf("record[%d].id = %d, want %d", i, record.ID, wantID)
				}
				if record.Amount != amounts[tt.wantIdx[i]] {
					t.Errorf("record[%d].amount = %q, want %q", i, record.Amount, amounts[tt.wantIdx[i]])
				}
				if seen[record.ID] {
					t.Errorf("record id %d muncul lebih dari sekali", record.ID)
				}
				seen[record.ID] = true
			}
		})
	}

	// Kombinasi filter tanpa baris tetap 200 dengan data kosong.
	emptyValues := url.Values{
		"q":        {marker},
		"category": {"electronics"},
		"status":   {"pending"},
		"sort":     {"amount"},
		"order":    {"desc"},
		"limit":    {"2"},
	}
	rec = request("/api/v1/records?"+emptyValues.Encode(), "Bearer "+token)
	if rec.Code != http.StatusOK {
		t.Fatalf("kombinasi kosong status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
	}
	var emptyPage listResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &emptyPage); err != nil {
		t.Fatalf("decode response kosong: %v", err)
	}
	if len(emptyPage.Data) != 0 || emptyPage.Page.HasMoreForward || emptyPage.Page.NextCursor != "" {
		t.Errorf("kombinasi kosong = data %d, page %+v; want data kosong", len(emptyPage.Data), emptyPage.Page)
	}

	// Pencarian kode exact lewat q.
	codeValues := url.Values{
		"q":     {codes[2]},
		"limit": {"100"},
	}
	got, pages := collectPages(codeValues)
	if pages != 1 || len(got) != 1 || got[0].ID != ids[2] || got[0].Code != codes[2] {
		t.Errorf("pencarian code exact = %+v (pages=%d), want record id %d", got, pages, ids[2])
	}

	// Count mengikuti filter dan semantik pencarian list (kode exact atau nama).
	countTests := []struct {
		name   string
		values url.Values
		want   int64
	}{
		{name: "semua marker", values: url.Values{"q": {marker}}, want: int64(len(insertRows))},
		{name: "kategori electronics", values: url.Values{"q": {marker}, "category": {"electronics"}}, want: 5},
		{name: "electronics active", values: url.Values{"q": {marker}, "category": {"electronics"}, "status": {"active"}}, want: 4},
		{name: "kode exact", values: url.Values{"q": {codes[2]}}, want: 1},
		{name: "kombinasi kosong", values: url.Values{"q": {marker}, "category": {"electronics"}, "status": {"pending"}}, want: 0},
	}
	for _, tt := range countTests {
		t.Run("count "+tt.name, func(t *testing.T) {
			rec := request("/api/v1/records/count?"+tt.values.Encode(), "Bearer "+token)
			if rec.Code != http.StatusOK {
				t.Fatalf("status = %d, want 200 (body=%s)", rec.Code, rec.Body.String())
			}
			var body struct {
				Count int64 `json:"count"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("decode count: %v (body=%s)", err, rec.Body.String())
			}
			if body.Count != tt.want {
				t.Errorf("count = %d, want %d", body.Count, tt.want)
			}
		})
	}

	// Validasi parameter dan cursor invalid.
	invalidPaths := []string{
		"/api/v1/records?limit=0",
		"/api/v1/records?limit=101",
		"/api/v1/records?category=unknown",
		"/api/v1/records?status=deleted",
		"/api/v1/records?q=ab",
		"/api/v1/records?cursor=bukan-cursor",
		"/api/v1/records?direction=sideways",
	}
	for _, path := range invalidPaths {
		rec := request(path, "Bearer "+token)
		assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
	}

	// Cursor dari sort/order lain harus ditolak.
	firstPageValues := url.Values{
		"q":     {marker},
		"sort":  {"created_at"},
		"order": {"desc"},
		"limit": {"3"},
	}
	rec = request("/api/v1/records?"+firstPageValues.Encode(), "Bearer "+token)
	if rec.Code != http.StatusOK {
		t.Fatalf("halaman pertama status = %d, body=%s", rec.Code, rec.Body.String())
	}
	var firstPage listResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &firstPage); err != nil {
		t.Fatalf("decode halaman pertama: %v", err)
	}
	mismatchValues := url.Values{
		"q":      {marker},
		"sort":   {"amount"},
		"order":  {"desc"},
		"limit":  {"3"},
		"cursor": {firstPage.Page.NextCursor},
	}
	rec = request("/api/v1/records?"+mismatchValues.Encode(), "Bearer "+token)
	assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")

	// Cursor yang sama harus ditolak bila konteks filter berubah.
	filterMismatchValues := url.Values{
		"q":      {marker + "x"},
		"sort":   {"created_at"},
		"order":  {"desc"},
		"limit":  {"3"},
		"cursor": {firstPage.Page.NextCursor},
	}
	rec = request("/api/v1/records?"+filterMismatchValues.Encode(), "Bearer "+token)
	assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")

	categoryMismatchValues := url.Values{
		"q":        {marker},
		"category": {"electronics"},
		"sort":     {"created_at"},
		"order":    {"desc"},
		"limit":    {"3"},
		"cursor":   {firstPage.Page.NextCursor},
	}
	rec = request("/api/v1/records?"+categoryMismatchValues.Encode(), "Bearer "+token)
	assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")

	// Cursor amount terikat pada konteks filter/sort/order yang sama.
	amountFirstValues := url.Values{
		"q":        {marker},
		"category": {"electronics"},
		"status":   {"active"},
		"sort":     {"amount"},
		"order":    {"desc"},
		"limit":    {"2"},
	}
	rec = request("/api/v1/records?"+amountFirstValues.Encode(), "Bearer "+token)
	if rec.Code != http.StatusOK {
		t.Fatalf("halaman pertama amount status = %d, body=%s", rec.Code, rec.Body.String())
	}
	var amountFirstPage listResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &amountFirstPage); err != nil {
		t.Fatalf("decode halaman pertama amount: %v", err)
	}
	if len(amountFirstPage.Data) != 2 || amountFirstPage.Page.NextCursor == "" {
		t.Fatalf("halaman pertama amount = %d data, next_cursor=%q", len(amountFirstPage.Data), amountFirstPage.Page.NextCursor)
	}
	if amountFirstPage.Data[0].ID != ids[6] || amountFirstPage.Data[1].ID != ids[1] {
		t.Errorf("halaman pertama amount id = [%d,%d], want [%d,%d]", amountFirstPage.Data[0].ID, amountFirstPage.Data[1].ID, ids[6], ids[1])
	}

	amountNextValues := url.Values{
		"q":        {marker},
		"category": {"electronics"},
		"status":   {"active"},
		"sort":     {"amount"},
		"order":    {"desc"},
		"limit":    {"2"},
		"cursor":   {amountFirstPage.Page.NextCursor},
	}
	rec = request("/api/v1/records?"+amountNextValues.Encode(), "Bearer "+token)
	if rec.Code != http.StatusOK {
		t.Fatalf("halaman kedua amount status = %d, body=%s", rec.Code, rec.Body.String())
	}
	var amountSecondPage listResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &amountSecondPage); err != nil {
		t.Fatalf("decode halaman kedua amount: %v", err)
	}
	if len(amountSecondPage.Data) != 2 || amountSecondPage.Page.HasMoreForward || amountSecondPage.Page.NextCursor != "" {
		t.Fatalf("halaman kedua amount = %d data, page=%+v; want 2 data tanpa halaman berikutnya", len(amountSecondPage.Data), amountSecondPage.Page)
	}
	if amountSecondPage.Data[0].ID != ids[3] || amountSecondPage.Data[1].ID != ids[0] {
		t.Errorf("halaman kedua amount id = [%d,%d], want [%d,%d]", amountSecondPage.Data[0].ID, amountSecondPage.Data[1].ID, ids[3], ids[0])
	}

	amountCursor := amountFirstPage.Page.NextCursor
	amountCursorMismatchTests := []struct {
		name   string
		mutate func(url.Values)
	}{
		{name: "q berubah", mutate: func(v url.Values) { v.Set("q", marker+"x") }},
		{name: "category berubah", mutate: func(v url.Values) { v.Set("category", "fashion") }},
		{name: "status berubah", mutate: func(v url.Values) { v.Set("status", "inactive") }},
		{name: "filter dihapus", mutate: func(v url.Values) {
			v.Del("category")
			v.Del("status")
		}},
		{name: "sort berubah", mutate: func(v url.Values) { v.Set("sort", "created_at") }},
		{name: "order berubah", mutate: func(v url.Values) { v.Set("order", "asc") }},
	}
	for _, tt := range amountCursorMismatchTests {
		t.Run("cursor amount "+tt.name, func(t *testing.T) {
			values := url.Values{
				"q":        {marker},
				"category": {"electronics"},
				"status":   {"active"},
				"sort":     {"amount"},
				"order":    {"desc"},
				"limit":    {"2"},
				"cursor":   {amountCursor},
			}
			tt.mutate(values)
			rec := request("/api/v1/records?"+values.Encode(), "Bearer "+token)
			assertErrorResponse(t, rec, http.StatusBadRequest, "VALIDATION_ERROR")
		})
	}
}
