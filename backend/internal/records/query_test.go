package records

import (
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestBuildListQueryDefault(t *testing.T) {
	query, args, err := buildListQuery(ListParams{
		Limit: DefaultLimit,
		Sort:  SortCreatedAt,
		Order: OrderDesc,
	})
	if err != nil {
		t.Fatalf("buildListQuery() error = %v", err)
	}

	const want = "SELECT id, code, name, category, status, amount::text AS amount_text, created_at FROM records ORDER BY records.created_at DESC, records.id DESC LIMIT $1"
	if query != want {
		t.Errorf("query =\n%s\nwant:\n%s", query, want)
	}
	if len(args) != 1 || args[0] != DefaultLimit+1 {
		t.Errorf("args = %#v, want [%d]", args, DefaultLimit+1)
	}
	assertNoUnsafeSQL(t, query)
}

func TestBuildListQueryFiltersSearchAndCursor(t *testing.T) {
	cursorCreatedAt := time.Date(2026, 5, 1, 10, 20, 30, 123456000, time.UTC)
	query, args, err := buildListQuery(ListParams{
		Limit:    5,
		Category: "electronics",
		Status:   "active",
		Query:    `a%b_c\d`,
		Sort:     SortCreatedAt,
		Order:    OrderDesc,
		Cursor: &Cursor{
			Version: cursorVersion,
			Sort:    SortCreatedAt,
			Order:   OrderDesc,
			Context: testCursorContext(t, "electronics", "active", `a%b_c\d`),
			Value:   "2026-05-01T10:20:30.123456Z",
			ID:      77,
		},
	})
	if err != nil {
		t.Fatalf("buildListQuery() error = %v", err)
	}

	const want = `SELECT id, code, name, category, status, amount_text, created_at FROM (SELECT id, code, name, category, status, amount::text AS amount_text, amount, created_at FROM records WHERE code = $1 AND category = $3 AND status = $4 AND (records.created_at, records.id) < ($5, $6) UNION SELECT id, code, name, category, status, amount::text AS amount_text, amount, created_at FROM records WHERE name ILIKE $2 ESCAPE '\' AND category = $3 AND status = $4 AND (records.created_at, records.id) < ($5, $6) ) AS u ORDER BY created_at DESC, id DESC LIMIT $7`
	if query != want {
		t.Errorf("query =\n%s\nwant:\n%s", query, want)
	}
	if len(args) != 7 {
		t.Fatalf("argumen = %d, want 7", len(args))
	}
	if args[0] != `a%b_c\d` || args[1] != `%a\%b\_c\\d%` {
		t.Errorf("args search = %#v", args[:2])
	}
	if args[2] != "electronics" || args[3] != "active" {
		t.Errorf("args filter = %#v", args[2:4])
	}
	gotTime, ok := args[4].(time.Time)
	if !ok || !gotTime.Equal(cursorCreatedAt) {
		t.Errorf("args cursor value = %#v, want %v", args[4], cursorCreatedAt)
	}
	if args[5] != int64(77) || args[6] != 6 {
		t.Errorf("args cursor id/limit = %#v, want 77 dan 6", args[5:])
	}
	assertNoUnsafeSQL(t, query)
}

func TestBuildListQuerySearchSortingByAmount(t *testing.T) {
	tests := []struct {
		name           string
		order          Order
		cursorValue    string
		wantOrderBy    string
		wantComparison string
	}{
		{
			name:           "amount asc",
			order:          OrderAsc,
			cursorValue:    "20.00",
			wantOrderBy:    "ORDER BY amount ASC, id ASC",
			wantComparison: ">",
		},
		{
			name:           "amount desc",
			order:          OrderDesc,
			cursorValue:    "100.00",
			wantOrderBy:    "ORDER BY amount DESC, id DESC",
			wantComparison: "<",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, args, err := buildListQuery(ListParams{
				Limit: 10,
				Query: "falcon",
				Sort:  SortAmount,
				Order: tt.order,
				Cursor: &Cursor{
					Version: cursorVersion,
					Sort:    SortAmount,
					Order:   tt.order,
					Context: testCursorContext(t, "", "", "falcon"),
					Value:   tt.cursorValue,
					ID:      42,
				},
			})
			if err != nil {
				t.Fatalf("buildListQuery() error = %v", err)
			}
			if !strings.Contains(query, "amount, created_at FROM records") {
				t.Errorf("query search tidak mengekspos kolom amount numerik untuk sorting: %s", query)
			}
			if !strings.Contains(query, tt.wantOrderBy) {
				t.Errorf("query tidak memuat %q: %s", tt.wantOrderBy, query)
			}
			if strings.Contains(query, "ORDER BY amount_text") {
				t.Errorf("query tidak boleh mengurutkan amount_text secara leksikografis: %s", query)
			}
			wantPredicate := "(records.amount, records.id) " + tt.wantComparison + " ($3, $4)"
			if !strings.Contains(query, wantPredicate) {
				t.Errorf("query tidak memuat predikat %q: %s", wantPredicate, query)
			}
			if len(args) != 5 {
				t.Fatalf("argumen = %d, want 5", len(args))
			}
			if args[0] != "falcon" || args[1] != "%falcon%" {
				t.Errorf("args search = %#v", args[:2])
			}
			numeric, ok := args[2].(pgtype.Numeric)
			if !ok || !numeric.Valid {
				t.Errorf("args[2] = %#v, want pgtype.Numeric valid", args[2])
			}
			if args[3] != int64(42) || args[4] != 11 {
				t.Errorf("args cursor id/limit = %#v, want [42 11]", args[3:])
			}
			assertNoUnsafeSQL(t, query)
		})
	}
}

func TestBuildListQuerySortingAndCursor(t *testing.T) {
	tests := []struct {
		name           string
		sort           Sort
		order          Order
		cursorValue    string
		wantOrderBy    string
		wantComparison string
	}{
		{
			name:           "created_at asc",
			sort:           SortCreatedAt,
			order:          OrderAsc,
			cursorValue:    "2026-05-01T10:20:30.123456Z",
			wantOrderBy:    "ORDER BY records.created_at ASC, records.id ASC",
			wantComparison: ">",
		},
		{
			name:           "created_at desc",
			sort:           SortCreatedAt,
			order:          OrderDesc,
			cursorValue:    "2026-05-01T10:20:30.123456Z",
			wantOrderBy:    "ORDER BY records.created_at DESC, records.id DESC",
			wantComparison: "<",
		},
		{
			name:           "amount asc",
			sort:           SortAmount,
			order:          OrderAsc,
			cursorValue:    "125000.00",
			wantOrderBy:    "ORDER BY records.amount ASC, records.id ASC",
			wantComparison: ">",
		},
		{
			name:           "amount desc",
			sort:           SortAmount,
			order:          OrderDesc,
			cursorValue:    "125000.00",
			wantOrderBy:    "ORDER BY records.amount DESC, records.id DESC",
			wantComparison: "<",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, args, err := buildListQuery(ListParams{
				Limit: 20,
				Sort:  tt.sort,
				Order: tt.order,
				Cursor: &Cursor{
					Version: cursorVersion,
					Sort:    tt.sort,
					Order:   tt.order,
					Context: testCursorContext(t, "", "", ""),
					Value:   tt.cursorValue,
					ID:      33,
				},
			})
			if err != nil {
				t.Fatalf("buildListQuery() error = %v", err)
			}
			if !strings.Contains(query, "amount::text AS amount_text") {
				t.Errorf("query tidak mengirim amount sebagai teks dengan alias aman: %s", query)
			}
			if !strings.Contains(query, tt.wantOrderBy) {
				t.Errorf("query tidak memuat %q: %s", tt.wantOrderBy, query)
			}
			wantPredicate := "(records." + string(tt.sort) + ", records.id) " + tt.wantComparison + " ($1, $2)"
			if !strings.Contains(query, wantPredicate) {
				t.Errorf("query tidak memuat predikat %q: %s", wantPredicate, query)
			}
			if len(args) != 3 || args[1] != int64(33) || args[2] != 21 {
				t.Errorf("args = %#v, want [nilai, 33, 21]", args)
			}
			if tt.sort == SortAmount {
				numeric, ok := args[0].(pgtype.Numeric)
				if !ok || !numeric.Valid {
					t.Errorf("args[0] = %#v, want pgtype.Numeric valid", args[0])
				}
			} else if _, ok := args[0].(time.Time); !ok {
				t.Errorf("args[0] = %T, want time.Time", args[0])
			}
			assertNoUnsafeSQL(t, query)
		})
	}
}

func TestBuildListQueryDoesNotInterpolateUserInput(t *testing.T) {
	query, args, err := buildListQuery(ListParams{
		Limit: 20,
		Sort:  SortCreatedAt,
		Order: OrderDesc,
		Query: "abc' OR 1=1 --",
	})
	if err != nil {
		t.Fatalf("buildListQuery() error = %v", err)
	}
	if strings.Contains(query, "OR 1=1") || strings.Contains(query, "abc") {
		t.Errorf("input user masuk ke SQL mentah: %s", query)
	}
	if len(args) != 3 || args[0] != "abc' OR 1=1 --" || args[1] != "%abc' OR 1=1 --%" {
		t.Errorf("args = %#v", args)
	}
}

func TestBuildListQueryRejectsInvalidParams(t *testing.T) {
	valid := ListParams{Limit: 20, Sort: SortCreatedAt, Order: OrderDesc}
	cursor := &Cursor{
		Version: cursorVersion,
		Sort:    SortCreatedAt,
		Order:   OrderDesc,
		Context: testCursorContext(t, "", "", ""),
		Value:   "2026-05-01T10:20:30.123456Z",
		ID:      1,
	}

	tests := []struct {
		name   string
		mutate func(*ListParams)
	}{
		{name: "limit nol", mutate: func(p *ListParams) { p.Limit = 0 }},
		{name: "limit terlalu besar", mutate: func(p *ListParams) { p.Limit = 101 }},
		{name: "sort tidak valid", mutate: func(p *ListParams) { p.Sort = "name" }},
		{name: "order tidak valid", mutate: func(p *ListParams) { p.Order = "up" }},
		{name: "category tidak valid", mutate: func(p *ListParams) { p.Category = "unknown" }},
		{name: "status tidak valid", mutate: func(p *ListParams) { p.Status = "deleted" }},
		{name: "q terlalu pendek", mutate: func(p *ListParams) { p.Query = "ab" }},
		{name: "cursor tidak cocok", mutate: func(p *ListParams) {
			p.Sort = SortAmount
			p.Cursor = cursor
		}},
		{name: "cursor filter tidak cocok", mutate: func(p *ListParams) {
			p.Category = "electronics"
			p.Cursor = cursor
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			params := valid
			tt.mutate(&params)
			_, _, err := buildListQuery(params)
			assertValidationError(t, err)
		})
	}
}

func assertNoUnsafeSQL(t *testing.T, query string) {
	t.Helper()
	upper := strings.ToUpper(query)
	for _, forbidden := range []string{"OFFSET", "COUNT(", "SELECT *"} {
		if strings.Contains(upper, forbidden) {
			t.Errorf("query memuat %q yang dilarang: %s", forbidden, query)
		}
	}
}
