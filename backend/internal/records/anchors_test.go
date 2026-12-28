package records

import (
	"strings"
	"testing"
	"time"
)

func TestAnchorScopeValidateSupportedScopeOnly(t *testing.T) {
	valid := DefaultAnchorScope()
	if err := valid.Validate(); err != nil {
		t.Fatalf("DefaultAnchorScope().Validate() error = %v", err)
	}

	tests := []struct {
		name   string
		mutate func(*AnchorScope)
	}{
		{name: "limit selain 20", mutate: func(s *AnchorScope) { s.Limit = 10 }},
		{name: "sort amount", mutate: func(s *AnchorScope) { s.Sort = SortAmount }},
		{name: "order asc", mutate: func(s *AnchorScope) { s.Order = OrderAsc }},
		{name: "filter category", mutate: func(s *AnchorScope) { s.Category = "electronics" }},
		{name: "filter status", mutate: func(s *AnchorScope) { s.Status = "active" }},
		{name: "search", mutate: func(s *AnchorScope) { s.Query = "falcon" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scope := valid
			tt.mutate(&scope)
			if err := scope.Validate(); err == nil {
				t.Fatal("Validate() error = nil, want error")
			}
		})
	}
}

func TestBuildAnchorScanQueryUsesKeysetWithoutOffset(t *testing.T) {
	query, args, err := buildAnchorScanQuery(SortCreatedAt, OrderDesc, nil, 5000)
	if err != nil {
		t.Fatalf("buildAnchorScanQuery() error = %v", err)
	}
	const want = "SELECT id, created_at FROM records ORDER BY records.created_at DESC, records.id DESC LIMIT $1"
	if query != want {
		t.Errorf("query =\n%s\nwant:\n%s", query, want)
	}
	if len(args) != 1 || args[0] != 5000 {
		t.Errorf("args = %#v, want [5000]", args)
	}
	if strings.Contains(strings.ToUpper(query), "OFFSET") {
		t.Errorf("query tidak boleh memakai OFFSET: %s", query)
	}

	cursorTime := time.Date(2026, 5, 1, 10, 20, 30, 123456000, time.UTC)
	cursor := Cursor{
		Version: cursorVersion,
		Sort:    SortCreatedAt,
		Order:   OrderDesc,
		Context: testCursorContext(t, "", "", ""),
		Value:   "2026-05-01T10:20:30.123456Z",
		ID:      77,
	}
	query, args, err = buildAnchorScanQuery(SortCreatedAt, OrderDesc, &cursor, 1000)
	if err != nil {
		t.Fatalf("buildAnchorScanQuery(cursor) error = %v", err)
	}
	const wantWithCursor = "SELECT id, created_at FROM records WHERE (records.created_at, records.id) < ($1, $2) ORDER BY records.created_at DESC, records.id DESC LIMIT $3"
	if query != wantWithCursor {
		t.Errorf("query cursor =\n%s\nwant:\n%s", query, wantWithCursor)
	}
	if len(args) != 3 {
		t.Fatalf("args cursor = %d, want 3", len(args))
	}
	gotTime, ok := args[0].(time.Time)
	if !ok || !gotTime.Equal(cursorTime) {
		t.Errorf("args[0] = %#v, want %v", args[0], cursorTime)
	}
	if args[1] != int64(77) || args[2] != 1000 {
		t.Errorf("args = %#v, want id 77 dan limit 1000", args)
	}
	if strings.Contains(strings.ToUpper(query), "OFFSET") {
		t.Errorf("query cursor tidak boleh memakai OFFSET: %s", query)
	}
}

func TestBuildAnchorScanQueryRejectsMismatchedCursor(t *testing.T) {
	cursor := Cursor{
		Version: cursorVersion,
		Sort:    SortCreatedAt,
		Order:   OrderDesc,
		Context: testCursorContext(t, "", "", ""),
		Value:   "2026-05-01T10:20:30.123456Z",
		ID:      77,
	}
	if _, _, err := buildAnchorScanQuery(SortCreatedAt, OrderAsc, &cursor, 100); err == nil {
		t.Fatal("buildAnchorScanQuery() error = nil, want error untuk order cursor yang berbeda")
	}
	if _, _, err := buildAnchorScanQuery(SortCreatedAt, OrderDesc, nil, 0); err == nil {
		t.Fatal("buildAnchorScanQuery() error = nil, want error untuk limit 0")
	}
}
