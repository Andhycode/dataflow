package records

import (
	"errors"
	"net/url"
	"strings"
	"testing"

	"dataflow/migrations"
)

func TestParseParamsDefaults(t *testing.T) {
	params, err := ParseParams(nil)
	if err != nil {
		t.Fatalf("ParseParams() error = %v", err)
	}
	if params.Limit != DefaultLimit {
		t.Errorf("Limit = %d, want %d", params.Limit, DefaultLimit)
	}
	if params.Sort != SortCreatedAt {
		t.Errorf("Sort = %q, want %q", params.Sort, SortCreatedAt)
	}
	if params.Order != OrderDesc {
		t.Errorf("Order = %q, want %q", params.Order, OrderDesc)
	}
	if params.Cursor != nil || params.Query != "" || params.Category != "" || params.Status != "" {
		t.Errorf("params default tidak bersih: %+v", params)
	}
}

func TestParseParamsValid(t *testing.T) {
	cursor, err := EncodeCursor(Cursor{
		Version: cursorVersion,
		Sort:    SortAmount,
		Order:   OrderAsc,
		Context: testCursorContext(t, "electronics", "active", "falcon"),
		Value:   "125000.00",
		ID:      42,
	})
	if err != nil {
		t.Fatalf("EncodeCursor() error = %v", err)
	}

	params, err := ParseParams(url.Values{
		"limit":    {"100"},
		"category": {"electronics"},
		"status":   {"active"},
		"q":        {"  falcon  "},
		"sort":     {"amount"},
		"order":    {"asc"},
		"cursor":   {cursor},
	})
	if err != nil {
		t.Fatalf("ParseParams() error = %v", err)
	}
	if params.Limit != 100 || params.Category != "electronics" || params.Status != "active" {
		t.Errorf("params filter tidak sesuai: %+v", params)
	}
	if params.Query != "falcon" || params.Sort != SortAmount || params.Order != OrderAsc {
		t.Errorf("params search/sort tidak sesuai: %+v", params)
	}
	if params.Cursor == nil || params.Cursor.ID != 42 || params.Cursor.Value != "125000.00" {
		t.Errorf("params cursor tidak sesuai: %+v", params.Cursor)
	}
}

func TestParseParamsCursorFilterBinding(t *testing.T) {
	cursor, err := EncodeCursor(Cursor{
		Version: cursorVersion,
		Sort:    SortCreatedAt,
		Order:   OrderDesc,
		Context: testCursorContext(t, "electronics", "active", "falcon"),
		Value:   "2026-05-01T10:20:30.123456Z",
		ID:      10,
	})
	if err != nil {
		t.Fatalf("EncodeCursor() error = %v", err)
	}

	base := url.Values{
		"category": {"electronics"},
		"status":   {"active"},
		"q":        {"falcon"},
		"sort":     {"created_at"},
		"order":    {"desc"},
		"cursor":   {cursor},
	}
	clone := func() url.Values {
		values := url.Values{}
		for key, list := range base {
			values[key] = append([]string(nil), list...)
		}
		return values
	}

	t.Run("konteks sama diterima", func(t *testing.T) {
		params, err := ParseParams(clone())
		if err != nil {
			t.Fatalf("ParseParams() error = %v", err)
		}
		if params.Cursor == nil || params.Cursor.ID != 10 {
			t.Errorf("cursor = %+v", params.Cursor)
		}
	})

	t.Run("q dengan spasi dinormalisasi", func(t *testing.T) {
		values := clone()
		values.Set("q", "  falcon  ")
		params, err := ParseParams(values)
		if err != nil {
			t.Fatalf("ParseParams() error = %v", err)
		}
		if params.Query != "falcon" {
			t.Errorf("Query = %q, want falcon", params.Query)
		}
	})

	t.Run("limit berbeda tetap diterima", func(t *testing.T) {
		values := clone()
		values.Set("limit", "100")
		params, err := ParseParams(values)
		if err != nil {
			t.Fatalf("ParseParams() error = %v", err)
		}
		if params.Limit != 100 {
			t.Errorf("Limit = %d, want 100", params.Limit)
		}
	})

	t.Run("category berbeda ditolak", func(t *testing.T) {
		values := clone()
		values.Set("category", "fashion")
		assertValidationError(t, parseParamsError(values))
	})

	t.Run("status berbeda ditolak", func(t *testing.T) {
		values := clone()
		values.Set("status", "inactive")
		assertValidationError(t, parseParamsError(values))
	})

	t.Run("q berbeda ditolak", func(t *testing.T) {
		values := clone()
		values.Set("q", "other")
		assertValidationError(t, parseParamsError(values))
	})

	t.Run("filter dihapus ditolak", func(t *testing.T) {
		values := clone()
		values.Del("category")
		values.Del("status")
		values.Del("q")
		assertValidationError(t, parseParamsError(values))
	})
}

func parseParamsError(values url.Values) error {
	_, err := ParseParams(values)
	return err
}

func assertValidationError(t *testing.T, err error) {
	t.Helper()
	if err == nil {
		t.Fatal("error = nil, want validation error")
	}
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) {
		t.Fatalf("error type = %T, want *ValidationError (%v)", err, err)
	}
	if validationErr.Message == "" {
		t.Error("pesan validation error kosong")
	}
}

func TestParseParamsRejectsInvalidInput(t *testing.T) {
	cursorCreatedDesc, err := EncodeCursor(Cursor{
		Version: cursorVersion,
		Sort:    SortCreatedAt,
		Order:   OrderDesc,
		Context: testCursorContext(t, "", "", ""),
		Value:   "2026-05-01T10:20:30.123456Z",
		ID:      7,
	})
	if err != nil {
		t.Fatalf("EncodeCursor() error = %v", err)
	}

	tests := []struct {
		name   string
		values url.Values
	}{
		{name: "limit nol", values: url.Values{"limit": {"0"}}},
		{name: "limit terlalu besar", values: url.Values{"limit": {"101"}}},
		{name: "limit bukan angka", values: url.Values{"limit": {"abc"}}},
		{name: "category tidak valid", values: url.Values{"category": {"unknown"}}},
		{name: "status tidak valid", values: url.Values{"status": {"deleted"}}},
		{name: "sort tidak valid", values: url.Values{"sort": {"name"}}},
		{name: "order tidak valid", values: url.Values{"order": {"up"}}},
		{name: "q terlalu pendek", values: url.Values{"q": {"ab"}}},
		{name: "q terlalu panjang", values: url.Values{"q": {strings.Repeat("a", 101)}}},
		{name: "parameter tidak dikenal", values: url.Values{"foo": {"bar"}}},
		{name: "parameter duplikat", values: url.Values{"limit": {"10", "20"}}},
		{name: "cursor rusak", values: url.Values{"cursor": {"%%%"}}},
		{name: "cursor terlalu panjang", values: url.Values{"cursor": {strings.Repeat("a", MaxCursorBytes+1)}}},
		{name: "cursor sort tidak cocok", values: url.Values{
			"sort":   {"amount"},
			"order":  {"desc"},
			"cursor": {cursorCreatedDesc},
		}},
		{name: "cursor order tidak cocok", values: url.Values{
			"sort":   {"created_at"},
			"order":  {"asc"},
			"cursor": {cursorCreatedDesc},
		}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseParams(tt.values)
			assertValidationError(t, err)
		})
	}
}

func TestValidFilterValuesMatchMigration(t *testing.T) {
	schemaBytes, err := migrations.FS.ReadFile("001_init.sql")
	if err != nil {
		t.Fatalf("baca 001_init.sql: %v", err)
	}
	schemaSQL := string(schemaBytes)

	if len(validCategories) != 8 {
		t.Errorf("jumlah category = %d, want 8", len(validCategories))
	}
	if len(validStatuses) != 3 {
		t.Errorf("jumlah status = %d, want 3", len(validStatuses))
	}
	for category := range validCategories {
		if !strings.Contains(schemaSQL, "'"+category+"'") {
			t.Errorf("category %q tidak ada di 001_init.sql", category)
		}
	}
	for status := range validStatuses {
		if !strings.Contains(schemaSQL, "'"+status+"'") {
			t.Errorf("status %q tidak ada di 001_init.sql", status)
		}
	}
}
