package records

import (
	"context"
	"fmt"
	"time"
)

const (
	// DashboardRecentLimit membatasi jumlah record terbaru pada overview.
	DashboardRecentLimit = 5

	// Agregasi seluruh tabel pada 1,5 juta record membutuhkan beberapa detik.
	// Cache in-memory singkat menghindari pengulangan scan penuh pada setiap
	// request dashboard; data records di aplikasi ini hanya berubah lewat seed.
	dashboardCacheTTL = 5 * time.Minute
)

var categoryOrder = []string{
	"electronics",
	"fashion",
	"home",
	"books",
	"sports",
	"toys",
	"food",
	"health",
}

var statusOrder = []string{"active", "inactive", "pending"}

// DashboardSummary adalah ringkasan jumlah record per status.
type DashboardSummary struct {
	Total    int64 `json:"total"`
	Active   int64 `json:"active"`
	Inactive int64 `json:"inactive"`
	Pending  int64 `json:"pending"`
}

// CategoryCount adalah jumlah record untuk satu kategori.
type CategoryCount struct {
	Category string `json:"category"`
	Count    int64  `json:"count"`
}

// StatusCount adalah jumlah record untuk satu status.
type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
}

// DashboardResult adalah data overview dashboard.
type DashboardResult struct {
	Summary       DashboardSummary `json:"summary"`
	Categories    []CategoryCount  `json:"categories"`
	Statuses      []StatusCount    `json:"statuses"`
	RecentRecords []Record         `json:"recent_records"`
}

type dashboardStats struct {
	Summary    DashboardSummary
	Categories []CategoryCount
	Statuses   []StatusCount
}

type dashboardCacheEntry struct {
	stats     dashboardStats
	expiresAt time.Time
}

// dashboardFlight mewakili satu query agregasi yang sedang berjalan. Waiters
// menunggu channel done dan tidak menjalankan query baru selama flight aktif.
type dashboardFlight struct {
	done  chan struct{}
	stats dashboardStats
	err   error
}

type categoryStatusCount struct {
	Category string
	Status   string
	Count    int64
}

// Dashboard mengambil ringkasan agregat dan record terbaru. Hasil agregat
// di-cache singkat di memori; record terbaru selalu dibaca dari database agar
// tetap aktual dan hanya memakai indeks created_at.
func (s *Service) Dashboard(ctx context.Context) (DashboardResult, error) {
	stats, err := s.getDashboardStats(ctx)
	if err != nil {
		return DashboardResult{}, err
	}

	recent, err := s.List(ctx, ListParams{
		Limit: DashboardRecentLimit,
		Sort:  SortCreatedAt,
		Order: OrderDesc,
	})
	if err != nil {
		return DashboardResult{}, fmt.Errorf("query recent records: %w", err)
	}

	return DashboardResult{
		Summary:       stats.Summary,
		Categories:    append([]CategoryCount(nil), stats.Categories...),
		Statuses:      append([]StatusCount(nil), stats.Statuses...),
		RecentRecords: recent.Records,
	}, nil
}

func (s *Service) getDashboardStats(ctx context.Context) (dashboardStats, error) {
	if err := ctx.Err(); err != nil {
		return dashboardStats{}, err
	}

	s.dashboardMu.Lock()
	if stats, ok := s.cachedDashboardStatsLocked(); ok {
		s.dashboardMu.Unlock()
		return stats, nil
	}
	flight := s.dashboardFlight
	var stale *dashboardCacheEntry
	if s.dashboardStale != nil {
		stale = s.dashboardStale
	}
	s.dashboardMu.Unlock()

	// Saat agregasi sedang berjalan dan ada hasil sukses terakhir, sajikan
	// hasil lama segera agar request tidak ikut menunggu query penuh.
	if flight != nil && stale != nil {
		return cloneDashboardStats(stale.stats), nil
	}
	if flight != nil {
		return s.waitDashboardFlight(ctx, flight)
	}

	s.dashboardMu.Lock()
	if s.dashboardFlight != nil {
		flight = s.dashboardFlight
		if s.dashboardStale != nil {
			stale = s.dashboardStale
		}
		s.dashboardMu.Unlock()
		if stale != nil {
			return cloneDashboardStats(stale.stats), nil
		}
		return s.waitDashboardFlight(ctx, flight)
	}

	newFlight := &dashboardFlight{done: make(chan struct{})}
	s.dashboardFlight = newFlight
	s.dashboardMu.Unlock()

	stats, err := s.fetchDashboardStats(ctx)
	if err == nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			err = ctxErr
		}
	}

	s.dashboardMu.Lock()
	if err == nil {
		entry := &dashboardCacheEntry{
			stats:     cloneDashboardStats(stats),
			expiresAt: s.dashboardNowTime().Add(s.dashboardCacheTTLValue()),
		}
		s.dashboardCache = entry
		s.dashboardStale = entry
	}
	newFlight.stats = cloneDashboardStats(stats)
	newFlight.err = err
	if s.dashboardFlight == newFlight {
		s.dashboardFlight = nil
	}
	close(newFlight.done)
	s.dashboardMu.Unlock()

	if err != nil {
		return dashboardStats{}, err
	}
	return cloneDashboardStats(stats), nil
}

func (s *Service) waitDashboardFlight(ctx context.Context, flight *dashboardFlight) (dashboardStats, error) {
	select {
	case <-flight.done:
		if err := ctx.Err(); err != nil {
			return dashboardStats{}, err
		}

		// Recheck cache setelah menunggu; hasil leader mungkin sudah tersedia.
		s.dashboardMu.Lock()
		cached, ok := s.cachedDashboardStatsLocked()
		s.dashboardMu.Unlock()
		if ok {
			return cached, nil
		}
		if flight.err != nil {
			return dashboardStats{}, flight.err
		}
		return cloneDashboardStats(flight.stats), nil
	case <-ctx.Done():
		return dashboardStats{}, ctx.Err()
	}
}

func (s *Service) cachedDashboardStatsLocked() (dashboardStats, bool) {
	if s.dashboardCache == nil || !s.dashboardNowTime().Before(s.dashboardCache.expiresAt) {
		return dashboardStats{}, false
	}
	return cloneDashboardStats(s.dashboardCache.stats), true
}

func (s *Service) fetchDashboardStats(ctx context.Context) (dashboardStats, error) {
	if s.dashboardQuery != nil {
		return s.dashboardQuery(ctx)
	}
	return s.queryDashboardStats(ctx)
}

func (s *Service) dashboardNowTime() time.Time {
	if s.dashboardNow != nil {
		return s.dashboardNow()
	}
	return time.Now()
}

func (s *Service) dashboardCacheTTLValue() time.Duration {
	if s.dashboardTTL > 0 {
		return s.dashboardTTL
	}
	return dashboardCacheTTL
}

func cloneDashboardStats(stats dashboardStats) dashboardStats {
	cloned := dashboardStats{Summary: stats.Summary}
	if stats.Categories != nil {
		cloned.Categories = append([]CategoryCount(nil), stats.Categories...)
	}
	if stats.Statuses != nil {
		cloned.Statuses = append([]StatusCount(nil), stats.Statuses...)
	}
	return cloned
}

func (s *Service) queryDashboardStats(ctx context.Context) (dashboardStats, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT category, status, count(*)
		FROM records
		GROUP BY category, status
	`)
	if err != nil {
		return dashboardStats{}, fmt.Errorf("query dashboard stats: %w", err)
	}
	defer rows.Close()

	counts := make([]categoryStatusCount, 0, 24)
	for rows.Next() {
		var row categoryStatusCount
		if err := rows.Scan(&row.Category, &row.Status, &row.Count); err != nil {
			return dashboardStats{}, fmt.Errorf("scan dashboard stats: %w", err)
		}
		counts = append(counts, row)
	}
	if err := rows.Err(); err != nil {
		return dashboardStats{}, fmt.Errorf("baca dashboard stats: %w", err)
	}

	return buildDashboardStats(counts), nil
}

func buildDashboardStats(counts []categoryStatusCount) dashboardStats {
	byCategory := make(map[string]int64, len(categoryOrder))
	byStatus := make(map[string]int64, len(statusOrder))
	var total int64

	for _, row := range counts {
		byCategory[row.Category] += row.Count
		byStatus[row.Status] += row.Count
		total += row.Count
	}

	categories := make([]CategoryCount, 0, len(categoryOrder))
	for _, category := range categoryOrder {
		categories = append(categories, CategoryCount{
			Category: category,
			Count:    byCategory[category],
		})
	}

	statuses := make([]StatusCount, 0, len(statusOrder))
	for _, status := range statusOrder {
		statuses = append(statuses, StatusCount{
			Status: status,
			Count:  byStatus[status],
		})
	}

	return dashboardStats{
		Summary: DashboardSummary{
			Total:    total,
			Active:   byStatus["active"],
			Inactive: byStatus["inactive"],
			Pending:  byStatus["pending"],
		},
		Categories: categories,
		Statuses:   statuses,
	}
}
