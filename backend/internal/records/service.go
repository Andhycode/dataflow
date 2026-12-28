package records

import (
	"context"
	"fmt"
	"strconv"
	"strings"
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

// ListResult adalah satu halaman record dengan informasi pagination dua arah.
type ListResult struct {
	Records        []Record
	HasMoreForward bool
	HasMoreReverse bool
	NextCursor     string // cursor untuk Next (dari record terakhir dalam tampilan forward)
	PrevCursor     string // cursor untuk Previous (dari record pertama dalam tampilan forward)
}

// Service menangani pembacaan records dari database.
type Service struct {
	pool *pgxpool.Pool

	dashboardMu     sync.Mutex
	dashboardCache  *dashboardCacheEntry
	dashboardStale  *dashboardCacheEntry
	dashboardFlight *dashboardFlight

	countMu      sync.Mutex
	countCache   map[string]*countCacheEntry
	countFlights map[string]*countFlight

	// Override opsional untuk test.
	dashboardNow   func() time.Time
	dashboardTTL   time.Duration
	dashboardQuery func(context.Context) (dashboardStats, error)

	countNow   func() time.Time
	countTTL   time.Duration
	countQuery func(context.Context, CountParams) (int64, error)
}

func NewService(pool *pgxpool.Pool) *Service {
	return &Service{pool: pool}
}

// List mengambil satu halaman records dengan keyset pagination dua arah.
// Bila params.Page diisi, halaman 1 memakai keyset normal tanpa anchor dan
// halaman >= 2 memakai cursor anchor generation aktif sebagai titik awal
// query keyset yang sama.
func (s *Service) List(ctx context.Context, params ListParams) (ListResult, error) {
	if params.Page != nil {
		if err := params.Validate(); err != nil {
			return ListResult{}, err
		}
		page := *params.Page
		if page >= 2 {
			cursor, err := s.resolvePageCursor(ctx, params)
			if err != nil {
				return ListResult{}, err
			}
			params.Cursor = &cursor
		}
		params.Page = nil
	}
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

	hasMoreInQueryDirection := len(records) > params.Limit
	if hasMoreInQueryDirection {
		records = records[:params.Limit]
	}

	// Query reverse membaca dari ujung akhir urutan; balik agar tampilan data
	// selalu mengikuti sort/order forward yang dipilih pengguna.
	if params.Direction == DirectionReverse {
		for i, j := 0, len(records)-1; i < j; i, j = i+1, j-1 {
			records[i], records[j] = records[j], records[i]
		}
	}

	contextHash, err := FilterContextHash(params.Category, params.Status, params.Query)
	if err != nil {
		return ListResult{}, fmt.Errorf("hash konteks cursor: %w", err)
	}

	hasMoreForward := false
	hasMoreReverse := false
	if params.Direction == DirectionReverse {
		// Sisa baris dari query reverse berarti masih ada halaman sebelumnya.
		hasMoreReverse = hasMoreInQueryDirection
	} else {
		hasMoreForward = hasMoreInQueryDirection
	}

	// Probe arah lawan. Cursor diambil dari batas tampilan forward:
	// record pertama untuk memeriksa halaman sebelumnya (forward), atau
	// record terakhir untuk memeriksa halaman berikutnya (reverse).
	if len(records) > 0 {
		probeParams := ListParams{
			Limit:    1,
			Sort:     params.Sort,
			Order:    params.Order,
			Category: params.Category,
			Status:   params.Status,
			Query:    params.Query,
		}

		var boundary Record
		if params.Direction == DirectionReverse {
			probeParams.Direction = DirectionReverse
			boundary = records[len(records)-1]
		} else {
			probeParams.Direction = DirectionForward
			boundary = records[0]
		}
		probeParams.Cursor = &Cursor{
			Version: cursorVersion,
			Sort:    params.Sort,
			Order:   params.Order,
			Context: contextHash,
			Value:   cursorValue(boundary, params.Sort),
			ID:      boundary.ID,
		}

		probeQuery, probeArgs, err := buildProbeQuery(probeParams)
		if err != nil {
			return ListResult{}, err
		}
		probeRows, err := s.pool.Query(ctx, probeQuery, probeArgs...)
		if err != nil {
			return ListResult{}, fmt.Errorf("query probe: %w", err)
		}
		hasOpposite := probeRows.Next()
		probeRows.Close()
		if err := probeRows.Err(); err != nil {
			return ListResult{}, fmt.Errorf("baca probe: %w", err)
		}
		if params.Direction == DirectionReverse {
			hasMoreForward = hasOpposite
		} else {
			hasMoreReverse = hasOpposite
		}
	}

	result := ListResult{
		Records:        records,
		HasMoreForward: hasMoreForward,
		HasMoreReverse: hasMoreReverse,
	}

	// next_cursor menuju halaman berikutnya di tampilan forward.
	if len(records) > 0 && hasMoreForward {
		last := records[len(records)-1]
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
	}
	// prev_cursor dipakai dengan direction=reverse untuk menuju halaman sebelumnya.
	if len(records) > 0 && hasMoreReverse {
		first := records[0]
		prevCursor, err := EncodeCursor(Cursor{
			Version: cursorVersion,
			Sort:    params.Sort,
			Order:   params.Order,
			Context: contextHash,
			Value:   cursorValue(first, params.Sort),
			ID:      first.ID,
		})
		if err != nil {
			return ListResult{}, fmt.Errorf("encode cursor: %w", err)
		}
		result.PrevCursor = prevCursor
	}

	return result, nil
}

func mustFilterContextHash(category, status, query string) string {
	h, err := FilterContextHash(category, status, query)
	if err != nil {
		panic(err)
	}
	return h
}

// Count mengembalikan jumlah total record yang sesuai filter.
// Hasil di-cache per konteks filter dengan TTL 5 menit dan single-flight.
// Saat refresh setelah TTL sedang berjalan, pemanggil lain dengan konteks
// filter yang sama menerima nilai terakhir yang tersimpan (stale-while-revalidate).
func (s *Service) Count(ctx context.Context, params CountParams) (int64, error) {
	key := countCacheKey(params.Category, params.Status, params.Query)

	s.countMu.Lock()
	if s.countCache != nil {
		if entry, ok := s.countCache[key]; ok && s.countNowTime().Before(entry.expiresAt) {
			count := entry.count
			s.countMu.Unlock()
			return count, nil
		}
	}
	if s.countFlights != nil {
		if flight, ok := s.countFlights[key]; ok {
			if stale, hasStale := s.countCache[key]; hasStale {
				count := stale.count
				s.countMu.Unlock()
				return count, nil
			}
			s.countMu.Unlock()
			return s.waitCountFlight(ctx, flight)
		}
	}

	newFlight := &countFlight{done: make(chan struct{})}
	if s.countFlights == nil {
		s.countFlights = make(map[string]*countFlight)
	}
	s.countFlights[key] = newFlight
	s.countMu.Unlock()

	count, err := s.fetchCount(ctx, params)
	if err == nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			err = ctxErr
		}
	}

	s.countMu.Lock()
	if err == nil {
		if s.countCache == nil {
			s.countCache = make(map[string]*countCacheEntry)
		}
		s.countCache[key] = &countCacheEntry{
			count:     count,
			expiresAt: s.countNowTime().Add(s.countCacheTTLValue()),
		}
	}
	newFlight.count = count
	newFlight.err = err
	if s.countFlights[key] == newFlight {
		delete(s.countFlights, key)
	}
	close(newFlight.done)
	s.countMu.Unlock()

	if err != nil {
		return 0, err
	}
	return count, nil
}

func (s *Service) fetchCount(ctx context.Context, params CountParams) (int64, error) {
	if s.countQuery != nil {
		return s.countQuery(ctx, params)
	}
	return s.queryCount(ctx, params)
}

func (s *Service) queryCount(ctx context.Context, params CountParams) (int64, error) {
	query, args := buildCountQuery(params)

	var count int64
	err := s.pool.QueryRow(ctx, query, args...).Scan(&count)
	if err != nil {
		return 0, fmt.Errorf("query count: %w", err)
	}
	return count, nil
}

// buildCountQuery menyusun query count dengan filter yang sama seperti list:
// category/status exact dan pencarian kode exact atau substring nama.
func buildCountQuery(params CountParams) (string, []any) {
	query := "SELECT count(*) FROM records"
	args := make([]any, 0, 4)
	filters := make([]string, 0, 3)
	addArg := func(value any) string {
		args = append(args, value)
		return "$" + strconv.Itoa(len(args))
	}

	if params.Category != "" {
		filters = append(filters, "category = "+addArg(params.Category))
	}
	if params.Status != "" {
		filters = append(filters, "status = "+addArg(params.Status))
	}
	if params.Query != "" {
		codeArg := addArg(params.Query)
		nameArg := addArg("%" + escapeLike(params.Query) + "%")
		filters = append(filters, "(code = "+codeArg+" OR name ILIKE "+nameArg+" ESCAPE '\\')")
	}

	if len(filters) > 0 {
		query += " WHERE " + strings.Join(filters, " AND ")
	}
	return query, args
}

func (s *Service) waitCountFlight(ctx context.Context, flight *countFlight) (int64, error) {
	select {
	case <-flight.done:
		if err := ctx.Err(); err != nil {
			return 0, err
		}
		if flight.err != nil {
			return 0, flight.err
		}
		return flight.count, nil
	case <-ctx.Done():
		return 0, ctx.Err()
	}
}

func (s *Service) countNowTime() time.Time {
	if s.countNow != nil {
		return s.countNow()
	}
	return time.Now()
}

func (s *Service) countCacheTTLValue() time.Duration {
	if s.countTTL > 0 {
		return s.countTTL
	}
	return countCacheTTL
}

func countCacheKey(category, status, query string) string {
	return category + "|" + status + "|" + query
}

type countCacheEntry struct {
	count     int64
	expiresAt time.Time
}

type countFlight struct {
	done  chan struct{}
	count int64
	err   error
}

const countCacheTTL = 5 * time.Minute

// cursorValue mengembalikan nilai sorting dari record untuk encoding cursor.
func cursorValue(record Record, sort Sort) string {
	if sort == SortAmount {
		return record.Amount
	}
	return record.CreatedAt.UTC().Format(time.RFC3339Nano)
}
