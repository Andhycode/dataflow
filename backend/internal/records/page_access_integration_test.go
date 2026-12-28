package records

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"dataflow/internal/database"
	"dataflow/migrations"
)

func collectSequentialReferencePages(
	t *testing.T,
	ctx context.Context,
	service *Service,
	limit int,
) []ListResult {
	t.Helper()
	contextHash, err := FilterContextHash("", "", "")
	if err != nil {
		t.Fatalf("FilterContextHash() error = %v", err)
	}
	var pages []ListResult
	var cursor *Cursor
	for page := 1; ; page++ {
		if page > 100 {
			t.Fatal("referensi keyset melebihi 100 halaman")
		}
		result, err := service.List(ctx, ListParams{
			Limit:  limit,
			Cursor: cursor,
			Sort:   SortCreatedAt,
			Order:  OrderDesc,
		})
		if err != nil {
			t.Fatalf("Service.List referensi halaman %d error = %v", page, err)
		}
		pages = append(pages, result)
		if !result.HasMoreForward {
			if result.NextCursor != "" {
				t.Errorf("referensi halaman %d: next_cursor = %q saat has_more_forward=false", page, result.NextCursor)
			}
			break
		}
		if result.NextCursor == "" {
			t.Fatalf("referensi halaman %d: has_more_forward=true tetapi next_cursor kosong", page)
		}
		decoded, err := DecodeCursor(result.NextCursor, SortCreatedAt, OrderDesc, contextHash)
		if err != nil {
			t.Fatalf("decode next_cursor referensi halaman %d: %v", page, err)
		}
		cursor = &decoded
	}
	return pages
}

func assertListResultEqual(t *testing.T, label string, got, want ListResult) {
	t.Helper()
	if len(got.Records) != len(want.Records) {
		t.Fatalf("%s: jumlah records = %d, want %d", label, len(got.Records), len(want.Records))
	}
	for i := range want.Records {
		if got.Records[i] != want.Records[i] {
			t.Errorf("%s: record[%d] = %+v, want %+v", label, i, got.Records[i], want.Records[i])
		}
	}
	if got.HasMoreForward != want.HasMoreForward ||
		got.HasMoreReverse != want.HasMoreReverse ||
		got.NextCursor != want.NextCursor ||
		got.PrevCursor != want.PrevCursor {
		t.Errorf(
			"%s: pagination = (forward=%v reverse=%v next=%q prev=%q), want (forward=%v reverse=%v next=%q prev=%q)",
			label,
			got.HasMoreForward, got.HasMoreReverse, got.NextCursor, got.PrevCursor,
			want.HasMoreForward, want.HasMoreReverse, want.NextCursor, want.PrevCursor,
		)
	}
}

func TestDirectPageServiceIntegrationSmallDataset(t *testing.T) {
	pool := openAnchorIntegrationPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	base := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	times := make([]time.Time, 65)
	for i := range times {
		// Tiga record berbagi created_at yang sama agar tie-breaker id ikut teruji.
		times[i] = base.Add(time.Duration(i/3) * time.Minute)
	}
	insertAnchorTestRecords(t, ctx, pool, times)
	service := NewService(pool)

	// page=1 selalu memakai keyset normal, bahkan sebelum anchor dibangun.
	firstDirectPage := 1
	page1WithoutAnchors, err := service.List(ctx, ListParams{
		Limit: DefaultLimit,
		Page:  &firstDirectPage,
		Sort:  SortCreatedAt,
		Order: OrderDesc,
	})
	if err != nil {
		t.Fatalf("page=1 tanpa anchor error = %v", err)
	}
	if len(page1WithoutAnchors.Records) != DefaultLimit || !page1WithoutAnchors.HasMoreForward || page1WithoutAnchors.NextCursor == "" {
		t.Fatalf("page=1 tanpa anchor = %d records, pagination %+v", len(page1WithoutAnchors.Records), page1WithoutAnchors)
	}

	// page>=2 tanpa generation aktif harus gagal aman, bukan fallback.
	secondPage := 2
	if _, err := service.List(ctx, ListParams{
		Limit: DefaultLimit,
		Page:  &secondPage,
		Sort:  SortCreatedAt,
		Order: OrderDesc,
	}); err == nil {
		t.Fatal("page=2 tanpa anchor error = nil, want error")
	} else {
		var pageErr *PageError
		if !errors.As(err, &pageErr) || pageErr.Kind != PageErrorGenerationUnavailable {
			t.Fatalf("page=2 tanpa anchor error = %T %v, want PageError generation_unavailable", err, err)
		}
	}

	build, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{
		BatchSize: 17,
		Logf:      func(string, ...any) {},
	})
	if err != nil {
		t.Fatalf("BuildAnchors() error = %v", err)
	}
	if build.RecordCount != 65 || build.TotalPages != 4 || build.AnchorCount != 3 {
		t.Fatalf("hasil build = %+v, want 65 record / 4 halaman / 3 anchor", build)
	}

	referencePages := collectSequentialReferencePages(t, ctx, service, DefaultLimit)
	if len(referencePages) != 4 {
		t.Fatalf("halaman referensi = %d, want 4", len(referencePages))
	}
	if len(referencePages[3].Records) != 5 {
		t.Fatalf("halaman terakhir referensi = %d records, want 5", len(referencePages[3].Records))
	}

	seen := make(map[int64]bool)
	for i, want := range referencePages {
		page := i + 1
		got, err := service.List(ctx, ListParams{
			Limit: DefaultLimit,
			Page:  &page,
			Sort:  SortCreatedAt,
			Order: OrderDesc,
		})
		if err != nil {
			t.Fatalf("direct page=%d error = %v", page, err)
		}
		assertListResultEqual(t, fmt.Sprintf("direct page=%d", page), got, want)
		for _, record := range got.Records {
			if seen[record.ID] {
				t.Errorf("record id %d duplikat antar halaman direct", record.ID)
			}
			seen[record.ID] = true
		}
	}
	if len(seen) != 65 {
		t.Errorf("record unik terkumpul dari direct page = %d, want 65 tanpa terlewat", len(seen))
	}

	outOfRange := 5
	_, err = service.List(ctx, ListParams{
		Limit: DefaultLimit,
		Page:  &outOfRange,
		Sort:  SortCreatedAt,
		Order: OrderDesc,
	})
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) || !strings.Contains(err.Error(), "page melebihi total halaman") {
		t.Fatalf("page=5 error = %T %v, want ValidationError page melebihi total halaman", err, err)
	}
}

func TestDirectPageServiceIntegrationSnapshotErrors(t *testing.T) {
	pool := openAnchorIntegrationPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	base := time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC)
	times := make([]time.Time, 60)
	for i := range times {
		times[i] = base.Add(time.Duration(i) * time.Second)
	}
	insertAnchorTestRecords(t, ctx, pool, times)
	service := NewService(pool)
	listPage := func(page int) (ListResult, error) {
		pageCopy := page
		return service.List(ctx, ListParams{
			Limit: DefaultLimit,
			Page:  &pageCopy,
			Sort:  SortCreatedAt,
			Order: OrderDesc,
		})
	}
	buildFresh := func() {
		t.Helper()
		if _, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{
			BatchSize: 13,
			Logf:      func(string, ...any) {},
		}); err != nil {
			t.Fatalf("BuildAnchors() error = %v", err)
		}
	}
	assertPageError := func(page int, wantKind PageErrorKind) {
		t.Helper()
		_, err := listPage(page)
		var pageErr *PageError
		if !errors.As(err, &pageErr) || pageErr.Kind != wantKind {
			t.Fatalf("page=%d error = %T %v, want PageError kind %q", page, err, err, wantKind)
		}
	}

	// Belum ada generation aktif.
	assertPageError(2, PageErrorGenerationUnavailable)

	// Cursor anchor rusak.
	buildFresh()
	if _, err := pool.Exec(ctx, `UPDATE page_anchors SET cursor = 'rusak' WHERE page_number = 2`); err != nil {
		t.Fatalf("rusak cursor anchor: %v", err)
	}
	assertPageError(2, PageErrorInvalidAnchorCursor)

	// Anchor hilang.
	buildFresh()
	if _, err := pool.Exec(ctx, `DELETE FROM page_anchors WHERE page_number = 3`); err != nil {
		t.Fatalf("hapus anchor page 3: %v", err)
	}
	assertPageError(3, PageErrorAnchorNotFound)

	// Metadata generation tidak konsisten.
	buildFresh()
	if _, err := pool.Exec(ctx, `
		UPDATE page_anchor_generations
		SET record_count = 61
		WHERE state = 'active'
	`); err != nil {
		t.Fatalf("ubah metadata generation: %v", err)
	}
	assertPageError(2, PageErrorMetadataInconsistent)

	// Generation tidak aktif (tidak boleh dipakai).
	buildFresh()
	if _, err := pool.Exec(ctx, `
		UPDATE page_anchor_generations
		SET state = 'building', activated_at = NULL, completed_at = NULL
		WHERE state = 'active'
	`); err != nil {
		t.Fatalf("nonaktifkan generation: %v", err)
	}
	assertPageError(2, PageErrorGenerationUnavailable)
}

func TestDirectPageServiceIntegrationConcurrentRebuild(t *testing.T) {
	pool := openAnchorIntegrationPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	base := time.Date(2026, 8, 1, 0, 0, 0, 0, time.UTC)
	times := make([]time.Time, 60)
	for i := range times {
		times[i] = base.Add(time.Duration(i) * time.Second)
	}
	insertAnchorTestRecords(t, ctx, pool, times)
	service := NewService(pool)
	if _, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{
		BatchSize: 19,
		Logf:      func(string, ...any) {},
	}); err != nil {
		t.Fatalf("BuildAnchors() awal error = %v", err)
	}

	sorted := loadSortedAnchorTestRecords(t, ctx, pool)
	expected := map[int][]int64{
		2: make([]int64, 20),
		3: make([]int64, 20),
	}
	for i := 0; i < 20; i++ {
		expected[2][i] = sorted[20+i].ID
		expected[3][i] = sorted[40+i].ID
	}

	stop := make(chan struct{})
	errCh := make(chan error, 8)
	var reads atomic.Int64
	var wg sync.WaitGroup
	for reader := 0; reader < 4; reader++ {
		page := 2 + reader%2
		wg.Add(1)
		go func(page int) {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
				}
				result, err := service.List(ctx, ListParams{
					Limit: DefaultLimit,
					Page:  &page,
					Sort:  SortCreatedAt,
					Order: OrderDesc,
				})
				if err != nil {
					select {
					case errCh <- fmt.Errorf("page=%d saat rebuild: %w", page, err):
					default:
					}
					return
				}
				reads.Add(1)
				if len(result.Records) != len(expected[page]) {
					select {
					case errCh <- fmt.Errorf("page=%d jumlah records=%d, want %d", page, len(result.Records), len(expected[page])):
					default:
					}
					return
				}
				for i, record := range result.Records {
					if record.ID != expected[page][i] {
						select {
						case errCh <- fmt.Errorf("page=%d record[%d].id=%d, want %d", page, i, record.ID, expected[page][i]):
						default:
						}
						return
					}
				}
			}
		}(page)
	}

	for i := 0; i < 8; i++ {
		result, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{
			BatchSize:     5,
			ProgressEvery: 1,
			Logf:          func(string, ...any) {},
		})
		if err != nil {
			close(stop)
			wg.Wait()
			t.Fatalf("rebuild ke-%d error = %v", i+1, err)
		}
		if result.AnchorCount != 2 || result.RecordCount != 60 {
			close(stop)
			wg.Wait()
			t.Fatalf("rebuild ke-%d result = %+v", i+1, result)
		}
	}
	close(stop)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Error(err)
	}
	if reads.Load() == 0 {
		t.Fatal("tidak ada pembacaan direct page yang berjalan selama rebuild")
	}
}

// openLargeAnchorIntegrationPool membuat schema sementara dengan tabel records
// dan anchor saja. Indeks sekunder records dibuat setelah insert massal agar
// integration test 1,5 juta record tetap praktis pada mesin 2 core.
func openLargeAnchorIntegrationPool(t *testing.T) *pgxpool.Pool {
	t.Helper()
	databaseURL := os.Getenv("TEST_DATABASE_URL")
	if databaseURL == "" {
		t.Skip("TEST_DATABASE_URL tidak diatur; integration test anchor dilewati")
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	base, err := database.NewPool(ctx, databaseURL, 2, 1)
	if err != nil {
		t.Fatalf("NewPool(base) error = %v", err)
	}
	var databaseName string
	if err := base.QueryRow(ctx, `SELECT current_database()`).Scan(&databaseName); err != nil {
		base.Close()
		t.Fatalf("cek current_database(): %v", err)
	}
	if databaseName != anchorIntegrationDatabase {
		base.Close()
		t.Fatalf(
			"TEST_DATABASE_URL menunjuk database tidak aman %q; integration test anchor hanya boleh memakai %q",
			databaseName,
			anchorIntegrationDatabase,
		)
	}

	schema := fmt.Sprintf("anchor_large_test_%d", time.Now().UnixNano())
	schemaIdent := pgx.Identifier{schema}.Sanitize()
	if _, err := base.Exec(ctx, "CREATE SCHEMA "+schemaIdent); err != nil {
		base.Close()
		t.Fatalf("buat schema test anchor besar: %v", err)
	}

	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		base.Close()
		t.Fatalf("parse TEST_DATABASE_URL: %v", err)
	}
	cfg.MaxConns = 4
	cfg.MinConns = 1
	cfg.ConnConfig.RuntimeParams["search_path"] = schema + ", public"
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		base.Close()
		t.Fatalf("buat pool schema anchor besar: %v", err)
	}

	cleanup := func() {
		pool.Close()
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cleanupCancel()
		if _, err := base.Exec(cleanupCtx, "DROP SCHEMA "+schemaIdent+" CASCADE"); err != nil {
			t.Errorf("drop schema test anchor besar gagal: %v", err)
		}
		base.Close()
	}

	for _, name := range []string{"001_init.sql", "005_page_anchors.sql"} {
		content, err := migrations.FS.ReadFile(name)
		if err != nil {
			cleanup()
			t.Fatalf("baca migrasi %s: %v", name, err)
		}
		if _, err := pool.Exec(ctx, string(content), pgx.QueryExecModeSimpleProtocol); err != nil {
			cleanup()
			t.Fatalf("terapkan migrasi %s di schema anchor besar: %v", name, err)
		}
	}
	t.Cleanup(cleanup)
	return pool
}

func TestDirectPageServiceIntegrationLargeDataset(t *testing.T) {
	pool := openLargeAnchorIntegrationPool(t)
	ctx, cancel := context.WithTimeout(context.Background(), 240*time.Second)
	defer cancel()

	const totalRecords = 1500000
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("mulai transaksi insert besar: %v", err)
	}
	if _, err := tx.Exec(ctx, `SET LOCAL synchronous_commit TO OFF`); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("set synchronous_commit test: %v", err)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO records (code, name, category, status, amount, created_at)
		SELECT
			'BIG-' || lpad(g::text, 7, '0'),
			'Bulk Direct Page ' || g,
			(ARRAY['electronics','fashion','home','books','sports','toys','food','health'])[(g % 8) + 1],
			(ARRAY['active','inactive','pending'])[(g % 3) + 1],
			((g % 100000)::numeric / 100)::numeric(14,2),
			TIMESTAMPTZ '2026-01-01 00:00:00+00' + (g * INTERVAL '1 millisecond')
		FROM generate_series(1, $1) AS g
	`, totalRecords); err != nil {
		_ = tx.Rollback(ctx)
		t.Fatalf("insert %d records test: %v", totalRecords, err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatalf("commit insert besar: %v", err)
	}
	if _, err := pool.Exec(ctx, `CREATE INDEX records_created_at_id_idx ON records (created_at DESC, id DESC)`); err != nil {
		t.Fatalf("buat index created_at test besar: %v", err)
	}

	build, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{
		BatchSize: 20000,
		Logf:      func(string, ...any) {},
	})
	if err != nil {
		t.Fatalf("BuildAnchors() 1.5 juta error = %v", err)
	}
	if build.RecordCount != totalRecords || build.TotalPages != 75000 || build.AnchorCount != 74999 {
		t.Fatalf("hasil build besar = %+v, want 1.500.000 record / 75.000 halaman / 74.999 anchor", build)
	}

	service := NewService(pool)
	tests := []struct {
		page           int
		wantFirstID    int64
		wantLastID     int64
		wantHasMoreFwd bool
	}{
		{page: 2, wantFirstID: 1499980, wantLastID: 1499961, wantHasMoreFwd: true},
		{page: 500, wantFirstID: 1490020, wantLastID: 1490001, wantHasMoreFwd: true},
		{page: 10000, wantFirstID: 1300020, wantLastID: 1300001, wantHasMoreFwd: true},
		{page: 75000, wantFirstID: 20, wantLastID: 1, wantHasMoreFwd: false},
	}
	for _, tt := range tests {
		page := tt.page
		result, err := service.List(ctx, ListParams{
			Limit: DefaultLimit,
			Page:  &page,
			Sort:  SortCreatedAt,
			Order: OrderDesc,
		})
		if err != nil {
			t.Fatalf("direct page=%d error = %v", page, err)
		}
		if len(result.Records) != DefaultLimit {
			t.Fatalf("direct page=%d jumlah records = %d, want %d", page, len(result.Records), DefaultLimit)
		}
		if result.Records[0].ID != tt.wantFirstID || result.Records[len(result.Records)-1].ID != tt.wantLastID {
			t.Errorf(
				"direct page=%d id range = [%d..%d], want [%d..%d]",
				page,
				result.Records[0].ID, result.Records[len(result.Records)-1].ID,
				tt.wantFirstID, tt.wantLastID,
			)
		}
		for i := 1; i < len(result.Records); i++ {
			if result.Records[i-1].ID-1 != result.Records[i].ID {
				t.Errorf("direct page=%d id tidak berurutan pada posisi %d: %d lalu %d", page, i, result.Records[i-1].ID, result.Records[i].ID)
			}
		}
		if result.HasMoreForward != tt.wantHasMoreFwd {
			t.Errorf("direct page=%d has_more_forward = %v, want %v", page, result.HasMoreForward, tt.wantHasMoreFwd)
		}
		if !result.HasMoreForward && result.NextCursor != "" {
			t.Errorf("direct page=%d next_cursor = %q saat halaman terakhir", page, result.NextCursor)
		}
		if !result.HasMoreReverse || result.PrevCursor == "" {
			t.Errorf("direct page=%d harus punya halaman sebelumnya: reverse=%v prev=%q", page, result.HasMoreReverse, result.PrevCursor)
		}
	}

	// Batas antarhalaman 500/501 harus bersambung tanpa duplikat/terlewat.
	page500 := 500
	page501 := 501
	result500, err := service.List(ctx, ListParams{Limit: DefaultLimit, Page: &page500, Sort: SortCreatedAt, Order: OrderDesc})
	if err != nil {
		t.Fatalf("page=500 error = %v", err)
	}
	result501, err := service.List(ctx, ListParams{Limit: DefaultLimit, Page: &page501, Sort: SortCreatedAt, Order: OrderDesc})
	if err != nil {
		t.Fatalf("page=501 error = %v", err)
	}
	if result500.Records[len(result500.Records)-1].ID != 1490001 ||
		result501.Records[0].ID != 1490000 {
		t.Errorf(
			"batas halaman 500/501 = %d/%d, want 1490001/1490000",
			result500.Records[len(result500.Records)-1].ID,
			result501.Records[0].ID,
		)
	}

	outOfRange := 75001
	_, err = service.List(ctx, ListParams{
		Limit: DefaultLimit,
		Page:  &outOfRange,
		Sort:  SortCreatedAt,
		Order: OrderDesc,
	})
	var validationErr *ValidationError
	if !errors.As(err, &validationErr) || !strings.Contains(err.Error(), "page melebihi total halaman") {
		t.Fatalf("page=75001 error = %T %v, want ValidationError page melebihi total halaman", err, err)
	}
}
