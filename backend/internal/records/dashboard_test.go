package records

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func testDashboardStats(total int64) dashboardStats {
	return buildDashboardStats([]categoryStatusCount{
		{Category: "electronics", Status: "active", Count: total},
	})
}

func TestBuildDashboardStatsAggregatesCategoriesAndStatuses(t *testing.T) {
	stats := buildDashboardStats([]categoryStatusCount{
		{Category: "electronics", Status: "active", Count: 5},
		{Category: "electronics", Status: "pending", Count: 1},
		{Category: "books", Status: "inactive", Count: 3},
	})

	if stats.Summary.Total != 9 || stats.Summary.Active != 5 ||
		stats.Summary.Inactive != 3 || stats.Summary.Pending != 1 {
		t.Fatalf("summary = %+v", stats.Summary)
	}
	if len(stats.Categories) != len(categoryOrder) {
		t.Fatalf("jumlah categories = %d, want %d", len(stats.Categories), len(categoryOrder))
	}
	if stats.Categories[0].Category != "electronics" || stats.Categories[0].Count != 6 {
		t.Errorf("categories[0] = %+v", stats.Categories[0])
	}
	if stats.Categories[3].Category != "books" || stats.Categories[3].Count != 3 {
		t.Errorf("categories[3] = %+v", stats.Categories[3])
	}
	if len(stats.Statuses) != len(statusOrder) {
		t.Fatalf("jumlah statuses = %d, want %d", len(stats.Statuses), len(statusOrder))
	}
	if stats.Statuses[0].Status != "active" || stats.Statuses[0].Count != 5 ||
		stats.Statuses[1].Status != "inactive" || stats.Statuses[1].Count != 3 ||
		stats.Statuses[2].Status != "pending" || stats.Statuses[2].Count != 1 {
		t.Errorf("statuses = %+v", stats.Statuses)
	}
}

func TestBuildDashboardStatsEmptyKeepsAllZeroBuckets(t *testing.T) {
	stats := buildDashboardStats(nil)

	if stats.Summary != (DashboardSummary{}) {
		t.Errorf("summary = %+v, want zero", stats.Summary)
	}
	if len(stats.Categories) != len(categoryOrder) || len(stats.Statuses) != len(statusOrder) {
		t.Fatalf("bucket kosong tidak lengkap: categories=%d statuses=%d", len(stats.Categories), len(stats.Statuses))
	}
	for _, category := range stats.Categories {
		if category.Count != 0 {
			t.Errorf("category %q count = %d, want 0", category.Category, category.Count)
		}
	}
	for _, status := range stats.Statuses {
		if status.Count != 0 {
			t.Errorf("status %q count = %d, want 0", status.Status, status.Count)
		}
	}
}

func TestDashboardStatsCacheHitReturnsDefensiveCopies(t *testing.T) {
	var calls atomic.Int64
	service := &Service{
		dashboardNow: func() time.Time {
			return time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
		},
		dashboardQuery: func(context.Context) (dashboardStats, error) {
			calls.Add(1)
			return testDashboardStats(7), nil
		},
	}

	first, err := service.getDashboardStats(context.Background())
	if err != nil {
		t.Fatalf("getDashboardStats() pertama error = %v", err)
	}
	if first.Summary.Total != 7 {
		t.Fatalf("total pertama = %d, want 7", first.Summary.Total)
	}

	first.Categories[0].Count = 999
	first.Statuses[0].Count = 999

	second, err := service.getDashboardStats(context.Background())
	if err != nil {
		t.Fatalf("getDashboardStats() kedua error = %v", err)
	}
	if calls.Load() != 1 {
		t.Fatalf("query calls = %d, want 1 (cache hit)", calls.Load())
	}
	if second.Summary.Total != 7 || second.Categories[0].Count != 7 || second.Statuses[0].Count != 7 {
		t.Errorf("stats cache terpengaruh mutasi pemanggil: %+v", second)
	}
}

func TestDashboardStatsCacheExpiresAfterTTL(t *testing.T) {
	now := time.Date(2026, 12, 23, 10, 0, 0, 0, time.UTC)
	var calls atomic.Int64
	service := &Service{
		dashboardNow: func() time.Time { return now },
		dashboardQuery: func(context.Context) (dashboardStats, error) {
			return testDashboardStats(calls.Add(1)), nil
		},
	}

	first, err := service.getDashboardStats(context.Background())
	if err != nil {
		t.Fatalf("getDashboardStats() pertama error = %v", err)
	}
	if first.Summary.Total != 1 {
		t.Fatalf("total pertama = %d, want 1", first.Summary.Total)
	}

	now = now.Add(dashboardCacheTTL - time.Second)
	second, err := service.getDashboardStats(context.Background())
	if err != nil {
		t.Fatalf("getDashboardStats() kedua error = %v", err)
	}
	if calls.Load() != 1 || second.Summary.Total != 1 {
		t.Fatalf("sebelum TTL harus cache hit: calls=%d total=%d", calls.Load(), second.Summary.Total)
	}

	now = now.Add(2 * time.Second)
	third, err := service.getDashboardStats(context.Background())
	if err != nil {
		t.Fatalf("getDashboardStats() ketiga error = %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("query calls setelah TTL = %d, want 2", calls.Load())
	}
	if third.Summary.Total != 2 {
		t.Errorf("total setelah TTL = %d, want 2", third.Summary.Total)
	}
}

func TestDashboardStatsQueryFailureDoesNotPopulateCache(t *testing.T) {
	var calls atomic.Int64
	boom := errors.New("query dashboard gagal")
	service := &Service{
		dashboardQuery: func(context.Context) (dashboardStats, error) {
			if calls.Add(1) == 1 {
				return dashboardStats{}, boom
			}
			return testDashboardStats(5), nil
		},
	}

	if _, err := service.getDashboardStats(context.Background()); !errors.Is(err, boom) {
		t.Fatalf("error pertama = %v, want %v", err, boom)
	}
	stats, err := service.getDashboardStats(context.Background())
	if err != nil {
		t.Fatalf("getDashboardStats() kedua error = %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("query calls = %d, want 2", calls.Load())
	}
	if stats.Summary.Total != 5 {
		t.Errorf("total = %d, want 5", stats.Summary.Total)
	}

	if _, err := service.getDashboardStats(context.Background()); err != nil {
		t.Fatalf("getDashboardStats() ketiga error = %v", err)
	}
	if calls.Load() != 2 {
		t.Errorf("query calls setelah sukses = %d, want 2 (cache hit)", calls.Load())
	}
}

func TestDashboardStatsConcurrentCallsShareInFlightQuery(t *testing.T) {
	const callers = 8

	started := make(chan struct{})
	release := make(chan struct{})
	var startedOnce sync.Once
	var calls atomic.Int64
	service := &Service{
		dashboardQuery: func(ctx context.Context) (dashboardStats, error) {
			calls.Add(1)
			startedOnce.Do(func() { close(started) })
			select {
			case <-release:
				return testDashboardStats(42), nil
			case <-ctx.Done():
				return dashboardStats{}, ctx.Err()
			}
		},
	}

	type result struct {
		stats dashboardStats
		err   error
	}
	start := make(chan struct{})
	results := make(chan result, callers)
	for i := 0; i < callers; i++ {
		go func() {
			<-start
			stats, err := service.getDashboardStats(context.Background())
			results <- result{stats: stats, err: err}
		}()
	}
	close(start)
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("query dashboard tidak pernah dimulai")
	}
	time.Sleep(20 * time.Millisecond)
	close(release)

	for i := 0; i < callers; i++ {
		select {
		case got := <-results:
			if got.err != nil {
				t.Fatalf("caller %d error = %v", i, got.err)
			}
			if got.stats.Summary.Total != 42 {
				t.Errorf("caller %d total = %d, want 42", i, got.stats.Summary.Total)
			}
		case <-time.After(time.Second):
			t.Fatalf("caller %d tidak selesai", i)
		}
	}
	if calls.Load() != 1 {
		t.Errorf("query calls = %d, want 1 (single-flight)", calls.Load())
	}
}

func TestDashboardStatsWaitingCallerRespectsCancellationAndDeadline(t *testing.T) {
	tests := []struct {
		name    string
		newCtx  func() (context.Context, context.CancelFunc)
		cancel  func(context.CancelFunc)
		wantErr error
	}{
		{
			name: "cancel",
			newCtx: func() (context.Context, context.CancelFunc) {
				return context.WithCancel(context.Background())
			},
			cancel: func(cancel context.CancelFunc) {
				time.Sleep(15 * time.Millisecond)
				cancel()
			},
			wantErr: context.Canceled,
		},
		{
			name: "deadline",
			newCtx: func() (context.Context, context.CancelFunc) {
				return context.WithTimeout(context.Background(), 30*time.Millisecond)
			},
			cancel:  func(context.CancelFunc) {},
			wantErr: context.DeadlineExceeded,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			started := make(chan struct{})
			release := make(chan struct{})
			var calls atomic.Int64
			service := &Service{
				dashboardQuery: func(ctx context.Context) (dashboardStats, error) {
					calls.Add(1)
					close(started)
					select {
					case <-release:
						return testDashboardStats(11), nil
					case <-ctx.Done():
						return dashboardStats{}, ctx.Err()
					}
				},
			}

			leaderDone := make(chan error, 1)
			go func() {
				_, err := service.getDashboardStats(context.Background())
				leaderDone <- err
			}()
			select {
			case <-started:
			case <-time.After(time.Second):
				t.Fatal("leader tidak memulai query")
			}

			waiterCtx, cancel := tt.newCtx()
			defer cancel()
			waiterDone := make(chan error, 1)
			go func() {
				_, err := service.getDashboardStats(waiterCtx)
				waiterDone <- err
			}()
			tt.cancel(cancel)

			select {
			case err := <-waiterDone:
				if !errors.Is(err, tt.wantErr) {
					t.Fatalf("waiter error = %v, want %v", err, tt.wantErr)
				}
			case <-time.After(time.Second):
				t.Fatal("waiter tidak berhenti setelah context selesai")
			}

			close(release)
			select {
			case err := <-leaderDone:
				if err != nil {
					t.Fatalf("leader error = %v", err)
				}
			case <-time.After(time.Second):
				t.Fatal("leader tidak selesai")
			}

			stats, err := service.getDashboardStats(context.Background())
			if err != nil {
				t.Fatalf("getDashboardStats() setelah leader error = %v", err)
			}
			if stats.Summary.Total != 11 {
				t.Errorf("total = %d, want 11", stats.Summary.Total)
			}
			if calls.Load() != 1 {
				t.Errorf("query calls = %d, want 1 (leader tetap menyelesaikan query)", calls.Load())
			}
		})
	}
}

func TestDashboardStatsQueryContextCancellationDoesNotPopulateCache(t *testing.T) {
	started := make(chan struct{})
	var calls atomic.Int64
	service := &Service{
		dashboardQuery: func(ctx context.Context) (dashboardStats, error) {
			if calls.Add(1) == 1 {
				close(started)
				<-ctx.Done()
				return dashboardStats{}, ctx.Err()
			}
			return testDashboardStats(5), nil
		},
	}

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)
	go func() {
		_, err := service.getDashboardStats(ctx)
		errCh <- err
	}()
	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("query dashboard tidak pernah dimulai")
	}
	cancel()

	select {
	case err := <-errCh:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("getDashboardStats() tidak berhenti setelah context dibatalkan")
	}

	stats, err := service.getDashboardStats(context.Background())
	if err != nil {
		t.Fatalf("getDashboardStats() berikutnya error = %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("query calls = %d, want 2 (cache tidak terisi)", calls.Load())
	}
	if stats.Summary.Total != 5 {
		t.Errorf("total = %d, want 5", stats.Summary.Total)
	}
}

func TestDashboardStatsQueryTimeoutDoesNotPopulateCache(t *testing.T) {
	var calls atomic.Int64
	service := &Service{
		dashboardQuery: func(ctx context.Context) (dashboardStats, error) {
			if calls.Add(1) == 1 {
				<-ctx.Done()
				return dashboardStats{}, ctx.Err()
			}
			return testDashboardStats(3), nil
		},
	}

	ctx, cancel := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := service.getDashboardStats(ctx)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v, want context.DeadlineExceeded", err)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("durasi timeout = %v, terlalu lama", elapsed)
	}

	stats, err := service.getDashboardStats(context.Background())
	if err != nil {
		t.Fatalf("getDashboardStats() berikutnya error = %v", err)
	}
	if calls.Load() != 2 {
		t.Fatalf("query calls = %d, want 2 (cache tidak terisi)", calls.Load())
	}
	if stats.Summary.Total != 3 {
		t.Errorf("total = %d, want 3", stats.Summary.Total)
	}
}
