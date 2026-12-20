package records

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

const (
	DefaultLimit = 20
	MinLimit     = 1
	MaxLimit     = 100

	MinQueryRunes = 3
	MaxQueryRunes = 100
)

// Sort adalah kolom sorting yang diizinkan.
type Sort string

const (
	SortCreatedAt Sort = "created_at"
	SortAmount    Sort = "amount"
)

// Order adalah arah sorting yang diizinkan.
type Order string

const (
	OrderAsc  Order = "asc"
	OrderDesc Order = "desc"
)

var validCategories = map[string]struct{}{
	"electronics": {},
	"fashion":     {},
	"home":        {},
	"books":       {},
	"sports":      {},
	"toys":        {},
	"food":        {},
	"health":      {},
}

var validStatuses = map[string]struct{}{
	"active":   {},
	"inactive": {},
	"pending":  {},
}

// ListParams adalah parameter list records yang sudah tervalidasi.
type ListParams struct {
	Limit    int
	Cursor   *Cursor
	Query    string
	Category string
	Status   string
	Sort     Sort
	Order    Order
}

// ValidationError menandai input request yang tidak valid. Pesan di dalamnya
// aman ditampilkan ke client.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string {
	return e.Message
}

// ParseParams memvalidasi query string dan mengisi nilai default.
func ParseParams(values url.Values) (ListParams, error) {
	for key, list := range values {
		switch key {
		case "limit", "cursor", "category", "status", "q", "sort", "order":
		default:
			return ListParams{}, validationError(fmt.Sprintf("parameter %q tidak dikenal", key))
		}
		if len(list) > 1 {
			return ListParams{}, validationError(fmt.Sprintf("parameter %q hanya boleh satu nilai", key))
		}
	}

	params := ListParams{
		Limit: DefaultLimit,
		Sort:  SortCreatedAt,
		Order: OrderDesc,
	}

	if raw := strings.TrimSpace(values.Get("limit")); raw != "" {
		limit, err := strconv.Atoi(raw)
		if err != nil || limit < MinLimit || limit > MaxLimit {
			return ListParams{}, validationError("limit harus 1-100")
		}
		params.Limit = limit
	}

	if raw := values.Get("category"); raw != "" {
		if _, ok := validCategories[raw]; !ok {
			return ListParams{}, validationError("category tidak valid")
		}
		params.Category = raw
	}

	if raw := values.Get("status"); raw != "" {
		if _, ok := validStatuses[raw]; !ok {
			return ListParams{}, validationError("status tidak valid")
		}
		params.Status = raw
	}

	if raw := values.Get("q"); raw != "" {
		query := strings.TrimSpace(raw)
		if query != "" {
			length := utf8.RuneCountInString(query)
			if length < MinQueryRunes || length > MaxQueryRunes {
				return ListParams{}, validationError("q harus 3-100 karakter")
			}
			params.Query = query
		}
	}

	if raw := values.Get("sort"); raw != "" {
		sort := Sort(raw)
		if !validSort(sort) {
			return ListParams{}, validationError("sort tidak valid")
		}
		params.Sort = sort
	}

	if raw := values.Get("order"); raw != "" {
		order := Order(raw)
		if !validOrder(order) {
			return ListParams{}, validationError("order tidak valid")
		}
		params.Order = order
	}

	if raw := values.Get("cursor"); raw != "" {
		contextHash, err := FilterContextHash(params.Category, params.Status, params.Query)
		if err != nil {
			return ListParams{}, fmt.Errorf("hash konteks cursor: %w", err)
		}
		cursor, err := DecodeCursor(raw, params.Sort, params.Order, contextHash)
		if err != nil {
			return ListParams{}, err
		}
		params.Cursor = &cursor
	}

	return params, nil
}

// Validate memeriksa ulang params, termasuk saat Service dipanggil langsung.
func (p ListParams) Validate() error {
	if p.Limit < MinLimit || p.Limit > MaxLimit {
		return validationError("limit harus 1-100")
	}
	if !validSort(p.Sort) {
		return validationError("sort tidak valid")
	}
	if !validOrder(p.Order) {
		return validationError("order tidak valid")
	}
	if p.Category != "" {
		if _, ok := validCategories[p.Category]; !ok {
			return validationError("category tidak valid")
		}
	}
	if p.Status != "" {
		if _, ok := validStatuses[p.Status]; !ok {
			return validationError("status tidak valid")
		}
	}
	if p.Query != "" {
		length := utf8.RuneCountInString(p.Query)
		if length < MinQueryRunes || length > MaxQueryRunes {
			return validationError("q harus 3-100 karakter")
		}
	}
	if p.Cursor != nil {
		if err := validateCursor(*p.Cursor); err != nil {
			return err
		}
		if p.Cursor.Sort != p.Sort || p.Cursor.Order != p.Order {
			return validationError("cursor tidak sesuai dengan sort/order")
		}
		contextHash, err := FilterContextHash(p.Category, p.Status, p.Query)
		if err != nil {
			return fmt.Errorf("hash konteks cursor: %w", err)
		}
		if p.Cursor.Context != contextHash {
			return validationError("cursor tidak sesuai dengan filter")
		}
	}
	return nil
}

func validSort(sort Sort) bool {
	return sort == SortCreatedAt || sort == SortAmount
}

func validOrder(order Order) bool {
	return order == OrderAsc || order == OrderDesc
}

func validationError(message string) error {
	return &ValidationError{Message: message}
}
