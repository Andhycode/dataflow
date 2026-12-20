package records

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"regexp"
	"time"
)

const (
	cursorVersion  = 2
	MaxCursorBytes = 512
)

var (
	amountCursorPattern = regexp.MustCompile(`^[0-9]{1,12}\.[0-9]{2}$`)
	contextHashPattern  = regexp.MustCompile(`^[A-Za-z0-9_-]{43}$`)
)

type filterContext struct {
	Category string `json:"category"`
	Status   string `json:"status"`
	Query    string `json:"q"`
}

// FilterContextHash menghitung hash SHA-256 dari konteks filter yang sudah
// dinormalisasi. Cursor menyimpan hash ini agar hanya berlaku untuk filter
// yang sama tanpa menyimpan nilai pencarian mentah.
func FilterContextHash(category, status, query string) (string, error) {
	payload, err := json.Marshal(filterContext{
		Category: category,
		Status:   status,
		Query:    query,
	})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(payload)
	return base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

// Cursor adalah posisi keyset. Value berisi nilai kolom sorting dan ID adalah
// tie-breaker. Context mengikat cursor ke konteks filter category/status/q.
// Cursor di-encode sebagai JSON base64url tanpa padding.
type Cursor struct {
	Version int    `json:"v"`
	Sort    Sort   `json:"sort"`
	Order   Order  `json:"order"`
	Context string `json:"ctx"`
	Value   string `json:"value"`
	ID      int64  `json:"id"`
}

// EncodeCursor memvalidasi lalu meng-encode cursor.
func EncodeCursor(cursor Cursor) (string, error) {
	if err := validateCursor(cursor); err != nil {
		return "", err
	}

	payload, err := json.Marshal(cursor)
	if err != nil {
		return "", err
	}
	encoded := base64.RawURLEncoding.EncodeToString(payload)
	if len(encoded) > MaxCursorBytes {
		return "", validationError("cursor tidak valid")
	}
	return encoded, nil
}

// DecodeCursor memvalidasi cursor dan memastikan sort/order/konteks filter
// cocok dengan request saat ini.
func DecodeCursor(encoded string, expectedSort Sort, expectedOrder Order, expectedContext string) (Cursor, error) {
	if encoded == "" || len(encoded) > MaxCursorBytes {
		return Cursor{}, validationError("cursor tidak valid")
	}

	payload, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(payload) > MaxCursorBytes {
		return Cursor{}, validationError("cursor tidak valid")
	}

	var cursor Cursor
	if err := json.Unmarshal(payload, &cursor); err != nil {
		return Cursor{}, validationError("cursor tidak valid")
	}
	if err := validateCursor(cursor); err != nil {
		return Cursor{}, err
	}
	if cursor.Sort != expectedSort || cursor.Order != expectedOrder {
		return Cursor{}, validationError("cursor tidak sesuai dengan sort/order")
	}
	if cursor.Context != expectedContext {
		return Cursor{}, validationError("cursor tidak sesuai dengan filter")
	}
	return cursor, nil
}

func validateCursor(cursor Cursor) error {
	if cursor.Version != cursorVersion || cursor.ID <= 0 || !contextHashPattern.MatchString(cursor.Context) {
		return validationError("cursor tidak valid")
	}
	if !validSort(cursor.Sort) || !validOrder(cursor.Order) {
		return validationError("cursor tidak valid")
	}

	switch cursor.Sort {
	case SortCreatedAt:
		if _, err := time.Parse(time.RFC3339Nano, cursor.Value); err != nil {
			return validationError("cursor tidak valid")
		}
	case SortAmount:
		if !amountCursorPattern.MatchString(cursor.Value) {
			return validationError("cursor tidak valid")
		}
	default:
		return validationError("cursor tidak valid")
	}
	return nil
}
