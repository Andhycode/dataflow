package records

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"testing"
)

func testCursorContext(t *testing.T, category, status, query string) string {
	t.Helper()
	hash, err := FilterContextHash(category, status, query)
	if err != nil {
		t.Fatalf("FilterContextHash() error = %v", err)
	}
	return hash
}

func TestFilterContextHash(t *testing.T) {
	base := testCursorContext(t, "electronics", "active", "falcon")
	if !contextHashPattern.MatchString(base) {
		t.Errorf("hash konteks %q tidak sesuai format", base)
	}
	if again := testCursorContext(t, "electronics", "active", "falcon"); again != base {
		t.Errorf("hash konteks tidak deterministik: %q vs %q", again, base)
	}

	tests := []struct {
		name                string
		category, status, q string
	}{
		{name: "category berbeda", category: "fashion", status: "active", q: "falcon"},
		{name: "status berbeda", category: "electronics", status: "inactive", q: "falcon"},
		{name: "q berbeda", category: "electronics", status: "active", q: "other"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := testCursorContext(t, tt.category, tt.status, tt.q); got == base {
				t.Errorf("hash untuk %s sama dengan hash default", tt.name)
			}
		})
	}
}

func TestCursorRoundTrip(t *testing.T) {
	tests := []struct {
		name   string
		cursor Cursor
	}{
		{
			name: "created_at desc",
			cursor: Cursor{
				Version: cursorVersion,
				Sort:    SortCreatedAt,
				Order:   OrderDesc,
				Context: testCursorContext(t, "electronics", "active", "falcon"),
				Value:   "2026-05-01T10:20:30.123456Z",
				ID:      123456,
			},
		},
		{
			name: "created_at asc",
			cursor: Cursor{
				Version: cursorVersion,
				Sort:    SortCreatedAt,
				Order:   OrderAsc,
				Context: testCursorContext(t, "", "", ""),
				Value:   "2026-05-01T10:20:30.123456Z",
				ID:      1,
			},
		},
		{
			name: "amount desc",
			cursor: Cursor{
				Version: cursorVersion,
				Sort:    SortAmount,
				Order:   OrderDesc,
				Context: testCursorContext(t, "books", "pending", "search term"),
				Value:   "125000.00",
				ID:      99,
			},
		},
		{
			name: "amount asc",
			cursor: Cursor{
				Version: cursorVersion,
				Sort:    SortAmount,
				Order:   OrderAsc,
				Context: testCursorContext(t, "", "active", ""),
				Value:   "0.00",
				ID:      5,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			encoded, err := EncodeCursor(tt.cursor)
			if err != nil {
				t.Fatalf("EncodeCursor() error = %v", err)
			}
			if strings.ContainsAny(encoded, "+/=") {
				t.Errorf("cursor bukan base64url tanpa padding: %q", encoded)
			}
			if len(encoded) > MaxCursorBytes {
				t.Errorf("panjang cursor = %d, want <= %d", len(encoded), MaxCursorBytes)
			}

			decoded, err := DecodeCursor(encoded, tt.cursor.Sort, tt.cursor.Order, tt.cursor.Context)
			if err != nil {
				t.Fatalf("DecodeCursor() error = %v", err)
			}
			if decoded != tt.cursor {
				t.Errorf("decoded = %+v, want %+v", decoded, tt.cursor)
			}
		})
	}
}

func TestDecodeCursorRejectsInvalidPayload(t *testing.T) {
	validContext := testCursorContext(t, "", "", "")
	rawPayload := func(value any) string {
		t.Helper()
		payload, err := json.Marshal(value)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		return base64.RawURLEncoding.EncodeToString(payload)
	}

	tests := []struct {
		name    string
		encoded string
	}{
		{name: "kosong", encoded: ""},
		{name: "bukan base64", encoded: "%%%"},
		{name: "terlalu panjang", encoded: strings.Repeat("a", MaxCursorBytes+1)},
		{name: "bukan JSON", encoded: base64.RawURLEncoding.EncodeToString([]byte("bukan-json"))},
		{name: "versi lama", encoded: rawPayload(Cursor{
			Version: 1, Sort: SortCreatedAt, Order: OrderDesc, Context: validContext,
			Value: "2026-05-01T10:20:30.123456Z", ID: 1,
		})},
		{name: "versi salah", encoded: rawPayload(Cursor{
			Version: 3, Sort: SortCreatedAt, Order: OrderDesc, Context: validContext,
			Value: "2026-05-01T10:20:30.123456Z", ID: 1,
		})},
		{name: "tanpa ctx", encoded: rawPayload(Cursor{
			Version: cursorVersion, Sort: SortCreatedAt, Order: OrderDesc,
			Value: "2026-05-01T10:20:30.123456Z", ID: 1,
		})},
		{name: "ctx tidak valid", encoded: rawPayload(Cursor{
			Version: cursorVersion, Sort: SortCreatedAt, Order: OrderDesc, Context: "abc",
			Value: "2026-05-01T10:20:30.123456Z", ID: 1,
		})},
		{name: "sort salah", encoded: rawPayload(Cursor{
			Version: cursorVersion, Sort: "name", Order: OrderDesc, Context: validContext,
			Value: "2026-05-01T10:20:30.123456Z", ID: 1,
		})},
		{name: "order salah", encoded: rawPayload(Cursor{
			Version: cursorVersion, Sort: SortCreatedAt, Order: "up", Context: validContext,
			Value: "2026-05-01T10:20:30.123456Z", ID: 1,
		})},
		{name: "id nol", encoded: rawPayload(Cursor{
			Version: cursorVersion, Sort: SortCreatedAt, Order: OrderDesc, Context: validContext,
			Value: "2026-05-01T10:20:30.123456Z", ID: 0,
		})},
		{name: "timestamp salah", encoded: rawPayload(Cursor{
			Version: cursorVersion, Sort: SortCreatedAt, Order: OrderDesc, Context: validContext,
			Value: "bukan-waktu", ID: 1,
		})},
		{name: "amount salah", encoded: rawPayload(Cursor{
			Version: cursorVersion, Sort: SortAmount, Order: OrderDesc, Context: validContext,
			Value: "10.00; DROP TABLE records", ID: 1,
		})},
		{name: "amount tanpa dua desimal", encoded: rawPayload(Cursor{
			Version: cursorVersion, Sort: SortAmount, Order: OrderDesc, Context: validContext,
			Value: "10", ID: 1,
		})},
		{name: "amount terlalu besar", encoded: rawPayload(Cursor{
			Version: cursorVersion, Sort: SortAmount, Order: OrderDesc, Context: validContext,
			Value: "1234567890123.00", ID: 1,
		})},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DecodeCursor(tt.encoded, SortCreatedAt, OrderDesc, validContext)
			if err == nil {
				t.Fatal("DecodeCursor() error = nil, want validation error")
			}
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("error type = %T, want *ValidationError (%v)", err, err)
			}
		})
	}
}

func TestDecodeCursorRejectsSortOrderMismatch(t *testing.T) {
	for _, cursor := range []Cursor{
		{
			Version: cursorVersion,
			Sort:    SortCreatedAt,
			Order:   OrderDesc,
			Context: testCursorContext(t, "", "", ""),
			Value:   "2026-05-01T10:20:30.123456Z",
			ID:      10,
		},
		{
			Version: cursorVersion,
			Sort:    SortAmount,
			Order:   OrderAsc,
			Context: testCursorContext(t, "", "", ""),
			Value:   "125000.00",
			ID:      10,
		},
	} {
		encoded, err := EncodeCursor(cursor)
		if err != nil {
			t.Fatalf("EncodeCursor() error = %v", err)
		}

		wrongSort := SortAmount
		if cursor.Sort == SortAmount {
			wrongSort = SortCreatedAt
		}
		_, err = DecodeCursor(encoded, wrongSort, cursor.Order, cursor.Context)
		if err == nil {
			t.Errorf("DecodeCursor() error = nil untuk sort tidak cocok")
		}

		wrongOrder := OrderAsc
		if cursor.Order == OrderAsc {
			wrongOrder = OrderDesc
		}
		_, err = DecodeCursor(encoded, cursor.Sort, wrongOrder, cursor.Context)
		if err == nil {
			t.Errorf("DecodeCursor() error = nil untuk order tidak cocok")
		}
	}
}

func TestDecodeCursorBindsFilterContext(t *testing.T) {
	cursor := Cursor{
		Version: cursorVersion,
		Sort:    SortAmount,
		Order:   OrderDesc,
		Context: testCursorContext(t, "electronics", "active", "falcon"),
		Value:   "125000.00",
		ID:      42,
	}
	encoded, err := EncodeCursor(cursor)
	if err != nil {
		t.Fatalf("EncodeCursor() error = %v", err)
	}

	if _, err := DecodeCursor(encoded, cursor.Sort, cursor.Order, cursor.Context); err != nil {
		t.Fatalf("DecodeCursor() dengan konteks sama error = %v", err)
	}

	tests := []struct {
		name    string
		context string
	}{
		{name: "category berbeda", context: testCursorContext(t, "fashion", "active", "falcon")},
		{name: "status berbeda", context: testCursorContext(t, "electronics", "inactive", "falcon")},
		{name: "q berbeda", context: testCursorContext(t, "electronics", "active", "other")},
		{name: "tanpa filter", context: testCursorContext(t, "", "", "")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := DecodeCursor(encoded, cursor.Sort, cursor.Order, tt.context)
			if err == nil {
				t.Fatal("DecodeCursor() error = nil, want validation error")
			}
			var validationErr *ValidationError
			if !errors.As(err, &validationErr) {
				t.Fatalf("error type = %T, want *ValidationError (%v)", err, err)
			}
		})
	}
}

func TestCursorDoesNotStoreRawFilterValues(t *testing.T) {
	const query = "rahasia-search"
	cursor := Cursor{
		Version: cursorVersion,
		Sort:    SortCreatedAt,
		Order:   OrderDesc,
		Context: testCursorContext(t, "electronics", "active", query),
		Value:   "2026-05-01T10:20:30.123456Z",
		ID:      1,
	}
	encoded, err := EncodeCursor(cursor)
	if err != nil {
		t.Fatalf("EncodeCursor() error = %v", err)
	}
	payload, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil {
		t.Fatalf("decode payload: %v", err)
	}
	if strings.Contains(string(payload), query) {
		t.Errorf("cursor memuat nilai q mentah: %s", string(payload))
	}
}

func TestEncodeCursorRejectsInvalidCursor(t *testing.T) {
	validContext := testCursorContext(t, "", "", "")
	tests := []Cursor{
		{Version: 0, Sort: SortCreatedAt, Order: OrderDesc, Context: validContext, Value: "2026-05-01T10:20:30Z", ID: 1},
		{Version: 1, Sort: SortCreatedAt, Order: OrderDesc, Context: validContext, Value: "2026-05-01T10:20:30Z", ID: 1},
		{Version: cursorVersion, Sort: SortCreatedAt, Order: OrderDesc, Value: "2026-05-01T10:20:30Z", ID: 1},
		{Version: cursorVersion, Sort: SortCreatedAt, Order: OrderDesc, Context: "abc", Value: "2026-05-01T10:20:30Z", ID: 1},
		{Version: cursorVersion, Sort: "", Order: OrderDesc, Context: validContext, Value: "2026-05-01T10:20:30Z", ID: 1},
		{Version: cursorVersion, Sort: SortCreatedAt, Order: "", Context: validContext, Value: "2026-05-01T10:20:30Z", ID: 1},
		{Version: cursorVersion, Sort: SortCreatedAt, Order: OrderDesc, Context: validContext, Value: "x", ID: 1},
		{Version: cursorVersion, Sort: SortCreatedAt, Order: OrderDesc, Context: validContext, Value: "2026-05-01T10:20:30Z", ID: 0},
		{Version: cursorVersion, Sort: SortAmount, Order: OrderDesc, Context: validContext, Value: "1.0", ID: 1},
	}
	for _, cursor := range tests {
		if _, err := EncodeCursor(cursor); err == nil {
			t.Errorf("EncodeCursor(%+v) error = nil, want error", cursor)
		}
	}
}
