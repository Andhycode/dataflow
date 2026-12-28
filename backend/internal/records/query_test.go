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

	const want = `SELECT id, code, name, category, status, amount_text, created_at FROM (SELECT id, code, name, category, status, amount::text AS amount_text, amount, created_at FROM records WHERE category = $1 AND status = $2 AND (records.created_at, records.id) < ($3, $4) AND code = $6 UNION SELECT id, code, name, category, status, amount::text AS amount_text, amount, created_at FROM records WHERE category = $1 AND status = $2 AND (records.created_at, records.id) < ($3, $4) AND name ILIKE $7 ESCAPE '\' ) AS u ORDER BY created_at DESC, id DESC LIMIT $5`
	if query != want {
		t.Errorf("query =\n%s\nwant:\n%s", query, want)
	}
	if len(args) != 7 {
		t.Fatalf("argumen = %d, want 7", len(args))
	}
	if args[0] != "electronics" || args[1] != "active" {
		t.Errorf("args filter = %#v", args[:2])
	}
	gotTime, ok := args[2].(time.Time)
	if !ok || !gotTime.Equal(cursorCreatedAt) {
		t.Errorf("args cursor value = %#v, want %v", args[2], cursorCreatedAt)
	}
	if args[3] != int64(77) || args[4] != 6 {
		t.Errorf("args cursor id/limit = %#v, want 77 dan 6", args[3:5])
	}
	if args[5] != `a%b_c\d` || args[6] != `%a\%b\_c\\d%` {
		t.Errorf("args search = %#v", args[5:])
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
			wantPredicate := "(records.amount, records.id) " + tt.wantComparison + " ($1, $2)"
			if !strings.Contains(query, wantPredicate) {
				t.Errorf("query tidak memuat predikat %q: %s", wantPredicate, query)
			}
			if len(args) != 5 {
				t.Fatalf("argumen = %d, want 5", len(args))
			}
			numeric, ok := args[0].(pgtype.Numeric)
			if !ok || !numeric.Valid {
				t.Errorf("args[0] = %#v, want pgtype.Numeric valid", args[0])
			}
			if args[1] != int64(42) || args[2] != 11 {
				t.Errorf("args cursor id/limit = %#v, want [42 11]", args[1:3])
			}
			if args[3] != "falcon" || args[4] != "%falcon%" {
				t.Errorf("args search = %#v", args[3:])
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
			wantOrderBy:    "ORDER BY records.created_at ASC, records.id DESC",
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
			if tt.sort == SortCreatedAt && tt.order == OrderAsc {
				wantPredicate = "(records.created_at > $1 OR (records.created_at = $1 AND records.id < $2))"
			}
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

func TestBuildListQueryReverseDirection(t *testing.T) {
	tests := []struct {
		name        string
		sort        Sort
		order       Order
		wantOrderBy string
	}{
		{
			name:        "created_at asc reverse",
			sort:        SortCreatedAt,
			order:       OrderAsc,
			wantOrderBy: "ORDER BY records.created_at DESC, records.id ASC",
		},
		{
			name:        "created_at desc reverse",
			sort:        SortCreatedAt,
			order:       OrderDesc,
			wantOrderBy: "ORDER BY records.created_at ASC, records.id ASC",
		},
		{
			name:        "amount asc reverse",
			sort:        SortAmount,
			order:       OrderAsc,
			wantOrderBy: "ORDER BY records.amount DESC, records.id DESC",
		},
		{
			name:        "amount desc reverse",
			sort:        SortAmount,
			order:       OrderDesc,
			wantOrderBy: "ORDER BY records.amount ASC, records.id ASC",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, args, err := buildListQuery(ListParams{
				Limit:     2,
				Sort:      tt.sort,
				Order:     tt.order,
				Direction: DirectionReverse,
			})
			if err != nil {
				t.Fatalf("buildListQuery() error = %v", err)
			}
			if !strings.Contains(query, tt.wantOrderBy) {
				t.Errorf("query tidak memuat %q: %s", tt.wantOrderBy, query)
			}
			if len(args) != 1 || args[0] != 3 {
				t.Errorf("args = %#v, want [3]", args)
			}
			assertNoUnsafeSQL(t, query)
		})
	}
}

func TestBuildListQueryReverseCursorPredicate(t *testing.T) {
	tests := []struct {
		name           string
		sort           Sort
		order          Order
		cursorValue    string
		wantPredicate  string
		wantArgIsTime  bool
		wantArgNumeric bool
	}{
		{
			name:          "created_at asc reverse",
			sort:          SortCreatedAt,
			order:         OrderAsc,
			cursorValue:   "2026-05-01T10:20:30.123456Z",
			wantPredicate: "(records.created_at < $1 OR (records.created_at = $1 AND records.id > $2))",
			wantArgIsTime: true,
		},
		{
			name:           "amount desc reverse",
			sort:           SortAmount,
			order:          OrderDesc,
			cursorValue:    "125000.00",
			wantPredicate:  "(records.amount, records.id) > ($1, $2)",
			wantArgNumeric: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			query, args, err := buildListQuery(ListParams{
				Limit:     20,
				Sort:      tt.sort,
				Order:     tt.order,
				Direction: DirectionReverse,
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
			if !strings.Contains(query, tt.wantPredicate) {
				t.Errorf("query tidak memuat predikat %q: %s", tt.wantPredicate, query)
			}
			if len(args) != 3 || args[1] != int64(33) || args[2] != 21 {
				t.Errorf("args = %#v, want [nilai, 33, 21]", args)
			}
			if tt.wantArgIsTime {
				if _, ok := args[0].(time.Time); !ok {
					t.Errorf("args[0] = %T, want time.Time", args[0])
				}
			}
			if tt.wantArgNumeric {
				numeric, ok := args[0].(pgtype.Numeric)
				if !ok || !numeric.Valid {
					t.Errorf("args[0] = %#v, want pgtype.Numeric valid", args[0])
				}
			}
			assertNoUnsafeSQL(t, query)
		})
	}
}

func TestBuildListQueryReverseSearchKeepsForwardDisplayOrder(t *testing.T) {
	query, args, err := buildListQuery(ListParams{
		Limit:     2,
		Query:     "falcon",
		Sort:      SortCreatedAt,
		Order:     OrderDesc,
		Direction: DirectionReverse,
	})
	if err != nil {
		t.Fatalf("buildListQuery() error = %v", err)
	}
	if !strings.Contains(query, "ORDER BY created_at ASC, id ASC") {
		t.Errorf("query reverse search tidak memakai urutan reverse yang benar: %s", query)
	}
	if len(args) != 3 || args[0] != 3 || args[1] != "falcon" || args[2] != "%falcon%" {
		t.Errorf("args = %#v", args)
	}
	assertNoUnsafeSQL(t, query)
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
	if len(args) != 3 || args[1] != "abc' OR 1=1 --" || args[2] != "%abc' OR 1=1 --%" {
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
