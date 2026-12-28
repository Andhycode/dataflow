package records

import (
	"fmt"
	"net/url"
	"regexp"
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

// Direction adalah arah traversal keyset pagination.
type Direction string

const (
	DirectionForward Direction = "forward"
	DirectionReverse Direction = "reverse"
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
	Limit     int
	Cursor    *Cursor
	Page      *int
	Query     string
	Category  string
	Status    string
	Sort      Sort
	Order     Order
	Direction Direction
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
		case "limit", "cursor", "page", "category", "status", "q", "sort", "order", "direction":
		default:
			return ListParams{}, validationError(fmt.Sprintf("parameter %q tidak dikenal", key))
		}
		if len(list) > 1 {
			return ListParams{}, validationError(fmt.Sprintf("parameter %q hanya boleh satu nilai", key))
		}
	}

	params := ListParams{
		Limit:     DefaultLimit,
		Sort:      SortCreatedAt,
		Order:     OrderDesc,
		Direction: DirectionForward,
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

	if raw := values.Get("direction"); raw != "" {
		direction := Direction(raw)
		if !validDirection(direction) {
			return ListParams{}, validationError("direction tidak valid")
		}
		params.Direction = direction
	}

	if rawPage, ok := values["page"]; ok {
		page, err := parsePageValue(rawPage[0])
		if err != nil {
			return ListParams{}, err
		}
		if _, hasCursor := values["cursor"]; hasCursor {
			return ListParams{}, validationError("page tidak boleh digunakan bersamaan dengan cursor")
		}
		params.Page = &page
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

	if params.Page != nil {
		if err := validateDirectPageContext(params); err != nil {
			return ListParams{}, err
		}
	}

	return params, nil
}

func parsePageValue(raw string) (int, error) {
	if raw == "" {
		return 0, validationError("page harus bilangan bulat positif")
	}
	for i := 0; i < len(raw); i++ {
		if raw[i] < '0' || raw[i] > '9' {
			return 0, validationError("page harus bilangan bulat positif")
		}
	}
	page, err := strconv.ParseInt(raw, 10, 32)
	if err != nil || page < 1 {
		return 0, validationError("page harus bilangan bulat positif")
	}
	return int(page), nil
}

func validateDirectPageContext(params ListParams) error {
	if params.Limit != DefaultLimit ||
		params.Sort != SortCreatedAt ||
		params.Order != OrderDesc ||
		params.Category != "" ||
		params.Status != "" ||
		params.Query != "" ||
		(params.Direction != "" && params.Direction != DirectionForward) {
		return validationError("page hanya didukung untuk limit=20, sort=created_at, order=desc, arah forward, tanpa category, status, atau q")
	}
	return nil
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
	if p.Direction == "" {
		p.Direction = DirectionForward
	}
	if !validDirection(p.Direction) {
		return validationError("direction tidak valid")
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
	if p.Page != nil {
		if *p.Page < 1 {
			return validationError("page harus bilangan bulat positif")
		}
		if p.Cursor != nil {
			return validationError("page tidak boleh digunakan bersamaan dengan cursor")
		}
		if err := validateDirectPageContext(p); err != nil {
			return err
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

func validDirection(direction Direction) bool {
	return direction == DirectionForward || direction == DirectionReverse
}

// ParseCountParams memvalidasi query string untuk count endpoint.
func ParseCountParams(values url.Values) (CountParams, error) {
	params := CountParams{}

	if raw := values.Get("category"); raw != "" {
		if _, ok := validCategories[raw]; !ok {
			return CountParams{}, validationError("category tidak valid")
		}
		params.Category = raw
	}

	if raw := values.Get("status"); raw != "" {
		if _, ok := validStatuses[raw]; !ok {
			return CountParams{}, validationError("status tidak valid")
		}
		params.Status = raw
	}

	if raw := values.Get("q"); raw != "" {
		query := strings.TrimSpace(raw)
		if query != "" {
			length := utf8.RuneCountInString(query)
			if length < MinQueryRunes || length > MaxQueryRunes {
				return CountParams{}, validationError("q harus 3-100 karakter")
			}
			params.Query = query
		}
	}

	return params, nil
}

func validationError(message string) error {
	return &ValidationError{Message: message}
}

// NewValidationError adalah versi exported dari validationError untuk paket
// luar (mis. handler HTTP) yang perlu menghasilkan error validasi.
func NewValidationError(message string) error {
	return &ValidationError{Message: message}
}

// CountParams adalah parameter untuk count endpoint.
type CountParams struct {
	Category string
	Status   string
	Query    string
}

// CreateParams adalah parameter input untuk membuat record baru.
type CreateParams struct {
	Code     string
	Name     string
	Category string
	Status   string
	Amount   string
}

// UpdateParams adalah parameter input untuk memperbarui record. Setiap field
// bersifat opsional; hanya field yang diisi yang akan diperbarui.
type UpdateParams struct {
	Code     *string
	Name     *string
	Category *string
	Status   *string
	Amount   *string
}

// NotFoundError menandai record yang tidak ditemukan dalam database.
type NotFoundError struct {
	ID int64
}

func (e *NotFoundError) Error() string {
	return fmt.Sprintf("record dengan id %d tidak ditemukan", e.ID)
}

var amountPattern = regexp.MustCompile(`^[0-9]+(\.[0-9]{1,2})?$`)

// Validate memeriksa CreateParams sebelum disimpan ke database.
func (p CreateParams) Validate() error {
	if strings.TrimSpace(p.Code) == "" {
		return validationError("code wajib diisi")
	}
	if len(p.Code) > 32 {
		return validationError("code maksimal 32 karakter")
	}
	if strings.TrimSpace(p.Name) == "" {
		return validationError("name wajib diisi")
	}
	if len(p.Name) > 160 {
		return validationError("name maksimal 160 karakter")
	}
	if _, ok := validCategories[p.Category]; !ok {
		return validationError("category tidak valid")
	}
	if _, ok := validStatuses[p.Status]; !ok {
		return validationError("status tidak valid")
	}
	if err := validateAmount(p.Amount); err != nil {
		return err
	}
	return nil
}

// Validate memeriksa UpdateParams. Minimal satu field wajib diisi.
func (p UpdateParams) Validate() error {
	hasField := false
	if p.Code != nil {
		hasField = true
		if strings.TrimSpace(*p.Code) == "" {
			return validationError("code tidak boleh kosong")
		}
		if len(*p.Code) > 32 {
			return validationError("code maksimal 32 karakter")
		}
	}
	if p.Name != nil {
		hasField = true
		if strings.TrimSpace(*p.Name) == "" {
			return validationError("name tidak boleh kosong")
		}
		if len(*p.Name) > 160 {
			return validationError("name maksimal 160 karakter")
		}
	}
	if p.Category != nil {
		hasField = true
		if _, ok := validCategories[*p.Category]; !ok {
			return validationError("category tidak valid")
		}
	}
	if p.Status != nil {
		hasField = true
		if _, ok := validStatuses[*p.Status]; !ok {
			return validationError("status tidak valid")
		}
	}
	if p.Amount != nil {
		hasField = true
		if err := validateAmount(*p.Amount); err != nil {
			return err
		}
	}
	if !hasField {
		return validationError("minimal satu field wajib diisi untuk pembaruan")
	}
	return nil
}

func validateAmount(value string) error {
	if value == "" {
		return validationError("amount wajib diisi")
	}
	if !amountPattern.MatchString(value) {
		return validationError("amount harus desimal non-negatif maksimal 2 angka di belakang koma")
	}
	// NUMERIC(14,2): maksimal 12 digit di depan koma dan 2 di belakang koma.
	parts := strings.SplitN(value, ".", 2)
	if len(parts[0]) > 12 {
		return validationError("amount melebihi batas NUMERIC(14,2)")
	}
	return nil
}
