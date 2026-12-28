package records

import (
	"errors"
	"net/url"
	"strings"
	"testing"
)

func intPtr(v int) *int { return &v }

func TestParseParamsPageValid(t *testing.T) {
	for _, page := range []int{1, 2, 500, 10000, 75000} {
		values := url.Values{
			"page":  {intToString(page)},
			"limit": {"20"},
		}
		params, err := ParseParams(values)
		if err != nil {
			t.Fatalf("ParseParams(page=%d) error = %v", page, err)
		}
		if params.Page == nil || *params.Page != page {
			t.Fatalf("params.Page = %v, want %d", params.Page, page)
		}
		if params.Cursor != nil {
			t.Errorf("page=%d: Cursor = %+v, want nil", page, params.Cursor)
		}
		if params.Limit != DefaultLimit || params.Sort != SortCreatedAt || params.Order != OrderDesc {
			t.Errorf("page=%d: defaults berubah: %+v", page, params)
		}
	}
}

func intToString(v int) string {
	if v == 0 {
		return "0"
	}
	digits := make([]byte, 0, 12)
	for v > 0 {
		digits = append(digits, byte('0'+v%10))
		v /= 10
	}
	for i, j := 0, len(digits)-1; i < j; i, j = i+1, j-1 {
		digits[i], digits[j] = digits[j], digits[i]
	}
	return string(digits)
}

func TestParseParamsPageWithoutPageKeepsLegacyBehavior(t *testing.T) {
	params, err := ParseParams(url.Values{"limit": {"10"}, "sort": {"amount"}, "order": {"asc"}})
	if err != nil {
		t.Fatalf("ParseParams() error = %v", err)
	}
	if params.Page != nil {
		t.Errorf("Page = %v, want nil", params.Page)
	}
	if params.Limit != 10 || params.Sort != SortAmount || params.Order != OrderAsc {
		t.Errorf("params legacy berubah: %+v", params)
	}
}

func TestParseParamsRejectsInvalidPage(t *testing.T) {
	tests := []struct {
		name string
		page string
	}{
		{name: "kosong eksplisit", page: ""},
		{name: "nol", page: "0"},
		{name: "negatif", page: "-1"},
		{name: "desimal", page: "2.5"},
		{name: "non angka", page: "abc"},
		{name: "spasi", page: " 2"},
		{name: "plus", page: "+2"},
		{name: "terlalu besar", page: "999999999999999999999999"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseParams(url.Values{"page": {tt.page}})
			assertValidationError(t, err)
			if !strings.Contains(err.Error(), "page") {
				t.Errorf("error = %q, want menyebut page", err)
			}
		})
	}
}

func TestParseParamsRejectsPageWithCursor(t *testing.T) {
	cursor, err := EncodeCursor(Cursor{
		Version: cursorVersion,
		Sort:    SortCreatedAt,
		Order:   OrderDesc,
		Context: testCursorContext(t, "", "", ""),
		Value:   "2026-05-01T10:20:30.123456Z",
		ID:      10,
	})
	if err != nil {
		t.Fatalf("EncodeCursor() error = %v", err)
	}
	for _, values := range []url.Values{
		{"page": {"2"}, "cursor": {cursor}},
		{"page": {"1"}, "cursor": {cursor}},
		{"page": {"2"}, "cursor": {""}},
	} {
		_, err := ParseParams(values)
		assertValidationError(t, err)
		if !strings.Contains(err.Error(), "page") || !strings.Contains(err.Error(), "cursor") {
			t.Errorf("error = %q, want menyebut page dan cursor", err)
		}
	}
}

func TestParseParamsRejectsPageUnsupportedContext(t *testing.T) {
	tests := []struct {
		name   string
		values url.Values
	}{
		{name: "limit selain 20", values: url.Values{"page": {"2"}, "limit": {"10"}}},
		{name: "sort amount", values: url.Values{"page": {"2"}, "sort": {"amount"}}},
		{name: "order asc", values: url.Values{"page": {"2"}, "order": {"asc"}}},
		{name: "category terisi", values: url.Values{"page": {"2"}, "category": {"electronics"}}},
		{name: "status terisi", values: url.Values{"page": {"2"}, "status": {"active"}}},
		{name: "q terisi", values: url.Values{"page": {"2"}, "q": {"falcon"}}},
		{name: "direction reverse", values: url.Values{"page": {"2"}, "direction": {"reverse"}}},
		{name: "page 1 context tidak didukung", values: url.Values{"page": {"1"}, "limit": {"10"}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseParams(tt.values)
			assertValidationError(t, err)
			if !strings.Contains(err.Error(), "page hanya didukung") {
				t.Errorf("error = %q, want pesan konteks direct page", err)
			}
		})
	}
}

func TestListParamsValidatePage(t *testing.T) {
	base := ListParams{Limit: DefaultLimit, Sort: SortCreatedAt, Order: OrderDesc}
	withPage := func(page int) ListParams {
		p := base
		p.Page = intPtr(page)
		return p
	}

	if err := withPage(2).Validate(); err != nil {
		t.Fatalf("Validate(page=2) error = %v", err)
	}
	if err := withPage(0).Validate(); err == nil {
		t.Fatal("Validate(page=0) error = nil, want error")
	}
	conflict := withPage(2)
	conflict.Cursor = &Cursor{
		Version: cursorVersion,
		Sort:    SortCreatedAt,
		Order:   OrderDesc,
		Context: testCursorContext(t, "", "", ""),
		Value:   "2026-05-01T10:20:30.123456Z",
		ID:      1,
	}
	if err := conflict.Validate(); err == nil {
		t.Fatal("Validate(page+cursor) error = nil, want error")
	}
	unsupported := withPage(2)
	unsupported.Category = "electronics"
	if err := unsupported.Validate(); err == nil {
		t.Fatal("Validate(page+category) error = nil, want error")
	}
}

func TestBuildActivePageAnchorQueryUsesSingleSnapshotAndIndex(t *testing.T) {
	params := ListParams{
		Limit: DefaultLimit,
		Page:  intPtr(75000),
		Sort:  SortCreatedAt,
		Order: OrderDesc,
	}
	query, args, err := buildActivePageAnchorQuery(params)
	if err != nil {
		t.Fatalf("buildActivePageAnchorQuery() error = %v", err)
	}
	if strings.Contains(strings.ToUpper(query), "OFFSET") {
		t.Errorf("query anchor tidak boleh memakai OFFSET: %s", query)
	}
	for _, want := range []string{
		"FROM page_anchor_generations AS g",
		"LEFT JOIN page_anchors AS a",
		"a.generation_id = g.id AND a.page_number = $7",
		"g.state = 'active'",
		"g.sort = $1",
		`g."order" = $2`,
		"g.filter_category = $3",
		"g.filter_status = $4",
		"g.filter_query = $5",
		"g.page_limit = $6",
	} {
		if !strings.Contains(query, want) {
			t.Errorf("query tidak memuat %q: %s", want, query)
		}
	}
	if len(args) != 7 {
		t.Fatalf("args = %d, want 7", len(args))
	}
	if args[0] != "created_at" || args[1] != "desc" || args[2] != "" || args[3] != "" ||
		args[4] != "" || args[5] != 20 || args[6] != 75000 {
		t.Errorf("args = %#v", args)
	}

	if _, _, err := buildActivePageAnchorQuery(ListParams{
		Limit: DefaultLimit, Page: intPtr(1), Sort: SortCreatedAt, Order: OrderDesc,
	}); err == nil {
		t.Fatal("page=1 tidak boleh membangun query anchor")
	}
}

func TestValidatePageAnchorRecordMetadata(t *testing.T) {
	params := ListParams{Limit: DefaultLimit, Page: intPtr(2), Sort: SortCreatedAt, Order: OrderDesc}
	valid := pageAnchorRecord{
		GenerationID: 1,
		Sort:         SortCreatedAt,
		Order:        OrderDesc,
		Limit:        DefaultLimit,
		State:        "active",
		RecordCount:  60,
		AnchorCount:  2,
	}
	if pages, err := validatePageAnchorRecord(params, valid); err != nil || pages != 3 {
		t.Fatalf("record valid = pages %d, err %v; want 3, nil", pages, err)
	}

	empty := valid
	empty.RecordCount = 0
	empty.AnchorCount = 0
	if pages, err := validatePageAnchorRecord(params, empty); err != nil || pages != 0 {
		t.Fatalf("record kosong = pages %d, err %v; want 0, nil", pages, err)
	}

	tests := []struct {
		name   string
		mutate func(*pageAnchorRecord)
	}{
		{name: "state bukan active", mutate: func(r *pageAnchorRecord) { r.State = "building" }},
		{name: "sort beda", mutate: func(r *pageAnchorRecord) { r.Sort = SortAmount }},
		{name: "order beda", mutate: func(r *pageAnchorRecord) { r.Order = OrderAsc }},
		{name: "category beda", mutate: func(r *pageAnchorRecord) { r.Category = "electronics" }},
		{name: "status beda", mutate: func(r *pageAnchorRecord) { r.Status = "active" }},
		{name: "query beda", mutate: func(r *pageAnchorRecord) { r.Query = "falcon" }},
		{name: "limit beda", mutate: func(r *pageAnchorRecord) { r.Limit = 10 }},
		{name: "record count negatif", mutate: func(r *pageAnchorRecord) { r.RecordCount = -1 }},
		{name: "anchor count negatif", mutate: func(r *pageAnchorRecord) { r.AnchorCount = -1 }},
		{name: "anchor count tidak cocok", mutate: func(r *pageAnchorRecord) { r.AnchorCount = 1 }},
		{name: "generation id invalid", mutate: func(r *pageAnchorRecord) { r.GenerationID = 0 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := valid
			tt.mutate(&record)
			_, err := validatePageAnchorRecord(params, record)
			var pageErr *PageError
			if !errors.As(err, &pageErr) || pageErr.Kind != PageErrorMetadataInconsistent {
				t.Fatalf("error = %T %v, want PageError metadata_inconsistent", err, err)
			}
		})
	}
}

func TestExpectedAnchorCountFormulaMatchesBuilder(t *testing.T) {
	for _, tc := range []struct {
		records int64
		anchors int64
		pages   int64
	}{
		{0, 0, 0},
		{1, 0, 1},
		{20, 0, 1},
		{21, 1, 2},
		{40, 1, 2},
		{41, 2, 3},
		{45, 2, 3},
		{60, 2, 3},
		{61, 3, 4},
	} {
		if got := expectedAnchorCountForRecordCount(tc.records, DefaultLimit); got != tc.anchors {
			t.Errorf("expectedAnchorCount(%d) = %d, want %d", tc.records, got, tc.anchors)
		}
		if got := totalPagesForRecordCount(tc.records, DefaultLimit); got != tc.pages {
			t.Errorf("totalPages(%d) = %d, want %d", tc.records, got, tc.pages)
		}
	}
}
