package records

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

// PageErrorKind membedakan kegagalan akses halaman langsung yang berasal dari
// snapshot anchor (bukan kesalahan format parameter request).
type PageErrorKind string

const (
	PageErrorGenerationUnavailable PageErrorKind = "generation_unavailable"
	PageErrorAnchorNotFound        PageErrorKind = "anchor_not_found"
	PageErrorInvalidAnchorCursor   PageErrorKind = "invalid_anchor_cursor"
	PageErrorMetadataInconsistent  PageErrorKind = "metadata_inconsistent"
)

// PageError membawa pesan aman untuk client. Detail internal database tidak
// pernah dimasukkan ke pesan ini.
type PageError struct {
	Kind    PageErrorKind
	Message string
}

func (e *PageError) Error() string {
	return e.Message
}

func newPageError(kind PageErrorKind, message string) error {
	return &PageError{Kind: kind, Message: message}
}

type pageAnchorRecord struct {
	GenerationID int64
	Sort         Sort
	Order        Order
	Category     string
	Status       string
	Query        string
	Limit        int
	State        string
	RecordCount  int64
	AnchorCount  int64
	Dirty        bool
	Cursor       pgtype.Text
}

// buildActivePageAnchorQuery mengambil generation aktif beserta anchor halaman
// tujuan dalam satu statement. Satu snapshot statement menjamin generation dan
// anchor selalu berasal dari generation yang sama meskipun rebuild berjalan
// bersamaan. Query ini tidak memakai OFFSET dan hanya mengakses satu baris
// generation serta satu baris anchor.
func buildActivePageAnchorQuery(params ListParams) (string, []any, error) {
	if params.Page == nil || *params.Page < 2 {
		return "", nil, validationError("page anchor hanya berlaku untuk page >= 2")
	}
	if err := params.Validate(); err != nil {
		return "", nil, err
	}

	const query = `SELECT g.id, g.sort, g."order", g.filter_category, g.filter_status, g.filter_query,
        g.page_limit, g.state, g.record_count, g.anchor_count, g.dirty, a.cursor
FROM page_anchor_generations AS g
LEFT JOIN page_anchors AS a
  ON a.generation_id = g.id AND a.page_number = $7
WHERE g.state = 'active'
  AND g.sort = $1
  AND g."order" = $2
  AND g.filter_category = $3
  AND g.filter_status = $4
  AND g.filter_query = $5
  AND g.page_limit = $6
LIMIT 1`
	args := []any{
		string(params.Sort),
		string(params.Order),
		params.Category,
		params.Status,
		params.Query,
		params.Limit,
		*params.Page,
	}
	return query, args, nil
}

func totalPagesForRecordCount(recordCount int64, limit int) int64 {
	if recordCount <= 0 || limit <= 0 {
		return 0
	}
	return (recordCount + int64(limit) - 1) / int64(limit)
}

func expectedAnchorCountForRecordCount(recordCount int64, limit int) int64 {
	totalPages := totalPagesForRecordCount(recordCount, limit)
	if totalPages <= 1 {
		return 0
	}
	return totalPages - 1
}

func validatePageAnchorRecord(params ListParams, record pageAnchorRecord) (int64, error) {
	if record.GenerationID <= 0 ||
		record.State != "active" ||
		record.Sort != params.Sort ||
		record.Order != params.Order ||
		record.Category != params.Category ||
		record.Status != params.Status ||
		record.Query != params.Query ||
		record.Limit != params.Limit ||
		record.RecordCount < 0 ||
		record.AnchorCount < 0 {
		return 0, newPageError(
			PageErrorMetadataInconsistent,
			"metadata generation anchor tidak konsisten",
		)
	}

	totalPages := totalPagesForRecordCount(record.RecordCount, record.Limit)
	expectedAnchors := expectedAnchorCountForRecordCount(record.RecordCount, record.Limit)
	if record.AnchorCount != expectedAnchors {
		return 0, newPageError(
			PageErrorMetadataInconsistent,
			"metadata generation anchor tidak konsisten",
		)
	}
	return totalPages, nil
}

// resolvePageCursor menerjemahkan nomor halaman (>= 2) menjadi cursor keyset
// dari anchor generation aktif. Service.List kemudian memakai cursor ini pada
// query keyset yang sama seperti pagination biasa.
func (s *Service) resolvePageCursor(ctx context.Context, params ListParams) (Cursor, error) {
	query, args, err := buildActivePageAnchorQuery(params)
	if err != nil {
		return Cursor{}, err
	}
	if s.pool == nil {
		return Cursor{}, fmt.Errorf("pool database records nil")
	}

	var record pageAnchorRecord
	err = s.pool.QueryRow(ctx, query, args...).Scan(
		&record.GenerationID,
		&record.Sort,
		&record.Order,
		&record.Category,
		&record.Status,
		&record.Query,
		&record.Limit,
		&record.State,
		&record.RecordCount,
		&record.AnchorCount,
		&record.Dirty,
		&record.Cursor,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return Cursor{}, newPageError(
			PageErrorGenerationUnavailable,
			"anchor halaman langsung belum tersedia untuk konteks ini",
		)
	}
	if err != nil {
		return Cursor{}, fmt.Errorf("query anchor halaman: %w", err)
	}

	totalPages, err := validatePageAnchorRecord(params, record)
	if err != nil {
		return Cursor{}, err
	}
	if record.Dirty {
		return Cursor{}, newPageError(
			PageErrorGenerationUnavailable,
			"anchor generation untuk konteks ini layak rebuild karena data telah berubah",
		)
	}
	if int64(*params.Page) > totalPages {
		return Cursor{}, validationError("page melebihi total halaman")
	}
	if !record.Cursor.Valid || record.Cursor.String == "" {
		return Cursor{}, newPageError(
			PageErrorAnchorNotFound,
			"anchor halaman tujuan tidak ditemukan",
		)
	}

	contextHash, err := FilterContextHash(params.Category, params.Status, params.Query)
	if err != nil {
		return Cursor{}, fmt.Errorf("hash konteks anchor: %w", err)
	}
	cursor, err := DecodeCursor(record.Cursor.String, params.Sort, params.Order, contextHash)
	if err != nil {
		return Cursor{}, newPageError(
			PageErrorInvalidAnchorCursor,
			"cursor anchor halaman tujuan tidak valid",
		)
	}
	return cursor, nil
}
