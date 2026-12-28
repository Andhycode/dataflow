package records

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestBuildCountQueryMatchesListSearchSemantics(t *testing.T) {
	query, args := buildCountQuery(CountParams{
		Category: "electronics",
		Status:   "active",
		Query:    `a%b_c\d`,
	})

	const want = `SELECT count(*) FROM records WHERE category = $1 AND status = $2 AND (code = $3 OR name ILIKE $4 ESCAPE '\')`
	if query != want {
		t.Errorf("query =\n%s\nwant:\n%s", query, want)
	}
	if len(args) != 4 {
		t.Fatalf("argumen = %d, want 4", len(args))
	}
	if args[0] != "electronics" || args[1] != "active" {
		t.Errorf("args filter = %#v", args[:2])
	}
	if args[2] != `a%b_c\d` || args[3] != `%a\%b\_c\\d%` {
		t.Errorf("args search = %#v", args[2:])
	}
	if strings.Contains(query, "a%b_c") {
		t.Errorf("input user masuk ke SQL mentah: %s", query)
	}

	emptyQuery, emptyArgs := buildCountQuery(CountParams{})
	if emptyQuery != "SELECT count(*) FROM records" || len(emptyArgs) != 0 {
		t.Errorf("query tanpa filter = %q args=%#v", emptyQuery, emptyArgs)
	}
}

func TestCountCacheScopedByFilterAndExpiresAfterTTL(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	var calls atomic.Int64
	service := &Service{
		countNow: func() time.Time { return now },
		countQuery: func(_ context.Context, params CountParams) (int64, error) {
			calls.Add(1)
			switch params.Category {
			case "electronics":
				return 10, nil
			case "books":
				return 3, nil
			default:
				return 100, nil
			}
		},
	}

	assertCount := func(params CountParams, want int64) {
		t.Helper()
		got, err := service.Count(context.Background(), params)
		if err != nil {
			t.Fatalf("Count(%+v) error = %v", params, err)
		}
		if got != want {
			t.Fatalf("Count(%+v) = %d, want %d", params, got, want)
		}
	}

	assertCount(CountParams{}, 100)
	assertCount(CountParams{Category: "electronics"}, 10)
	assertCount(CountParams{Category: "books"}, 3)
	if calls.Load() != 3 {
		t.Fatalf("query calls = %d, want 3 (satu per konteks filter)", calls.Load())
	}

	assertCount(CountParams{}, 100)
	assertCount(CountParams{Category: "electronics"}, 10)
	if calls.Load() != 3 {
		t.Fatalf("query calls = %d, want 3 (cache hit)", calls.Load())
	}

	now = now.Add(countCacheTTL + time.Second)
	assertCount(CountParams{Category: "electronics"}, 10)
	if calls.Load() != 4 {
		t.Fatalf("query calls = %d, want 4 setelah TTL", calls.Load())
	}
	assertCount(CountParams{Category: "books"}, 3)
	assertCount(CountParams{}, 100)
	if calls.Load() != 6 {
		t.Fatalf("query calls = %d, want 6 (cache per konteks filter)", calls.Load())
	}
}

func TestCountStaleWhileRevalidate(t *testing.T) {
	now := time.Date(2026, 12, 28, 10, 0, 0, 0, time.UTC)
	var calls atomic.Int64
	started := make(chan struct{})
	release := make(chan struct{})
	service := &Service{
		countNow: func() time.Time { return now },
		countQuery: func(_ context.Context, _ CountParams) (int64, error) {
			call := calls.Add(1)
			if call == 1 {
				return 10, nil
			}
			close(started)
			<-release
			return 20, nil
		},
	}

	first, err := service.Count(context.Background(), CountParams{})
	if err != nil || first != 10 {
		t.Fatalf("Count pertama = %d, err=%v; want 10", first, err)
	}

	now = now.Add(countCacheTTL + time.Second)
	refreshed := make(chan int64, 1)
	go func() {
		count, err := service.Count(context.Background(), CountParams{})
		if err != nil {
			t.Errorf("Count refresh error = %v", err)
			return
		}
		refreshed <- count
	}()
	<-started

	stale, err := service.Count(context.Background(), CountParams{})
	if err != nil {
		t.Fatalf("Count stale error = %v", err)
	}
	if stale != 10 {
		t.Fatalf("Count stale = %d, want 10", stale)
	}
	close(release)
	if got := <-refreshed; got != 20 {
		t.Fatalf("Count setelah refresh = %d, want 20", got)
	}
	if calls.Load() != 2 {
		t.Fatalf("query calls = %d, want 2", calls.Load())
	}
}

func TestCountConcurrentDifferentFiltersDoNotShareFlight(t *testing.T) {
	startedElectronics := make(chan struct{})
	releaseElectronics := make(chan struct{})
	var calls atomic.Int64
	service := &Service{
		countQuery: func(_ context.Context, params CountParams) (int64, error) {
			calls.Add(1)
			if params.Category == "electronics" {
				close(startedElectronics)
				<-releaseElectronics
				return 10, nil
			}
			return 3, nil
		},
	}

	electronicsCh := make(chan int64, 1)
	go func() {
		count, err := service.Count(context.Background(), CountParams{Category: "electronics"})
		if err != nil {
			t.Errorf("Count electronics error = %v", err)
			return
		}
		electronicsCh <- count
	}()
	<-startedElectronics

	books, err := service.Count(context.Background(), CountParams{Category: "books"})
	if err != nil {
		t.Fatalf("Count books error = %v", err)
	}
	if books != 3 {
		t.Fatalf("Count books = %d, want 3", books)
	}
	close(releaseElectronics)
	if got := <-electronicsCh; got != 10 {
		t.Fatalf("Count electronics = %d, want 10", got)
	}
	if calls.Load() != 2 {
		t.Fatalf("query calls = %d, want 2", calls.Load())
	}
}
