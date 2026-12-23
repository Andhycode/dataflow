package records

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Record adalah data record yang aman dikembalikan ke client.
type Record struct {
	ID        int64     `json:"id"`
	Code      string    `json:"code"`
	Name      string    `json:"name"`
	Category  string    `json:"category"`
	Status    string    `json:"status"`
	Amount    string    `json:"amount"`
	CreatedAt time.Time `json:"created_at"`
}

// ListResult adalah satu halaman record.
type ListResult struct {
	Records    []Record
	HasMore    bool
	NextCursor string
}

// Service menangani pembacaan records dari database.
type Service struct {
	pool *pgxpool.Pool

	dashboardMu     sync.Mutex
	dashboardCache  *dashboardCacheEntry
	dashboardStale  *dashboardCacheEntry
	dashboardFlight *dashboardFlight

	// Override opsional untuk test; produksi memakai time.Now, dashboardCacheTTL,
	// dan queryDashboardStats.
	dashboardNow   func() time.Time
	dashboardTTL   time.Duration
	dashboardQuery func(context.Context) (dashboardStats, error)
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// List mengambil satu halaman records dengan keyset pagination.
func (s *Service) List(ctx context.Context, params ListParams) (ListResult, error) {
	query, args, err := buildListQuery(params)
	if err != nil {
		return ListResult{}, err
	}

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return ListResult{}, fmt.Errorf("query records: %w", err)
	}
	defer rows.Close()

	records := make([]Record, 0, params.Limit+1)
	for rows.Next() {
		var record Record
		if err := rows.Scan(
			&record.ID,
			&record.Code,
			&record.Name,
			&record.Category,
			&record.Status,
			&record.Amount,
			&record.CreatedAt,
		); err != nil {
			return ListResult{}, fmt.Errorf("scan record: %w", err)
		}
		record.CreatedAt = record.CreatedAt.UTC()
		records = append(records, record)
	}
	if err := rows.Err(); err != nil {
		return ListResult{}, fmt.Errorf("baca records: %w", err)
	}

	hasMore := len(records) > params.Limit
	if hasMore {
		records = records[:params.Limit]
	}

	result := ListResult{
		Records: records,
		HasMore: hasMore,
	}
	if !hasMore {
		return result, nil
	}

	last := records[len(records)-1]
	contextHash, err := FilterContextHash(params.Category, params.Status, params.Query)
	if err != nil {
		return ListResult{}, fmt.Errorf("hash konteks cursor: %w", err)
	}
	nextCursor, err := EncodeCursor(Cursor{
		Version: cursorVersion,
		Sort:    params.Sort,
		Order:   params.Order,
		Context: contextHash,
		Value:   cursorValue(last, params.Sort),
		ID:      last.ID,
	})
	if err != nil {
		return ListResult{}, fmt.Errorf("encode cursor: %w", err)
	}
	result.NextCursor = nextCursor
	return result, nil
}

func cursorValue(record Record, sort Sort) string {
	if sort == SortAmount {
		return record.Amount
	}
	return record.CreatedAt.UTC().Format(time.RFC3339Nano)
}
