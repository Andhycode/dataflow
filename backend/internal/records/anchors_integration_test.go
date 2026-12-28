package records

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"dataflow/internal/database"
	"dataflow/migrations"
)

const anchorIntegrationDatabase = "dataflow_test"

type anchorEntry struct {
	PageNumber int
	Cursor     string
}

type anchorTestRecord struct {
	ID        int64
	CreatedAt time.Time
	Value     string
}

func openAnchorIntegrationPool(t *testing.T) *pgxpool.Pool {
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

	schema := fmt.Sprintf("anchor_test_%d", time.Now().UnixNano())
	schemaIdent := pgx.Identifier{schema}.Sanitize()
	if _, err := base.Exec(ctx, "CREATE SCHEMA "+schemaIdent); err != nil {
		base.Close()
		t.Fatalf("buat schema test anchor: %v", err)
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
		t.Fatalf("buat pool schema anchor: %v", err)
	}

	cleanup := func() {
		pool.Close()
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cleanupCancel()
		if _, err := base.Exec(cleanupCtx, "DROP SCHEMA "+schemaIdent+" CASCADE"); err != nil {
			t.Errorf("drop schema test anchor gagal: %v", err)
		}
		base.Close()
	}

	migrationNames := []string{
		"001_init.sql",
		"002_records_indexes.sql",
		"003_records_category_status_amount_index.sql",
		"004_users_rbac.sql",
		"005_page_anchors.sql",
	}
	for _, name := range migrationNames {
		content, err := migrations.FS.ReadFile(name)
		if err != nil {
			cleanup()
			t.Fatalf("baca migrasi %s: %v", name, err)
		}
		if _, err := pool.Exec(ctx, string(content), pgx.QueryExecModeSimpleProtocol); err != nil {
			cleanup()
			t.Fatalf("terapkan migrasi %s di schema anchor test: %v", name, err)
		}
	}

	t.Cleanup(cleanup)
	return pool
}

func insertAnchorTestRecords(t *testing.T, ctx context.Context, pool *pgxpool.Pool, createdAt []time.Time) []int64 {
	t.Helper()
	ids := make([]int64, len(createdAt))
	for i, ts := range createdAt {
		var amount pgtype.Numeric
		if err := amount.Scan("125.50"); err != nil {
			t.Fatalf("parse amount: %v", err)
		}
		code := fmt.Sprintf("ANC-%07d", i+1)
		name := fmt.Sprintf("Anchor Test %d", i+1)
		if err := pool.QueryRow(ctx, `
			INSERT INTO records (code, name, category, status, amount, created_at)
			VALUES ($1, $2, 'electronics', 'active', $3, $4)
			RETURNING id
		`, code, name, amount, ts).Scan(&ids[i]); err != nil {
			t.Fatalf("insert record anchor test %d: %v", i+1, err)
		}
	}
	return ids
}

func loadAnchorEntries(t *testing.T, ctx context.Context, pool *pgxpool.Pool, generationID int64) []anchorEntry {
	t.Helper()
	rows, err := pool.Query(ctx, `
		SELECT page_number, cursor
		FROM page_anchors
		WHERE generation_id = $1
		ORDER BY page_number
	`, generationID)
	if err != nil {
		t.Fatalf("query page anchors: %v", err)
	}
	defer rows.Close()

	var entries []anchorEntry
	for rows.Next() {
		var entry anchorEntry
		if err := rows.Scan(&entry.PageNumber, &entry.Cursor); err != nil {
			t.Fatalf("scan page anchor: %v", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterasi page anchors: %v", err)
	}
	return entries
}

func loadSortedAnchorTestRecords(t *testing.T, ctx context.Context, pool *pgxpool.Pool) []anchorTestRecord {
	t.Helper()
	rows, err := pool.Query(ctx, `
		SELECT id, created_at
		FROM records
		ORDER BY created_at DESC, id DESC
	`)
	if err != nil {
		t.Fatalf("query sorted records: %v", err)
	}
	defer rows.Close()

	var result []anchorTestRecord
	for rows.Next() {
		var record anchorTestRecord
		if err := rows.Scan(&record.ID, &record.CreatedAt); err != nil {
			t.Fatalf("scan sorted record: %v", err)
		}
		record.CreatedAt = record.CreatedAt.UTC()
		record.Value = record.CreatedAt.Format(time.RFC3339Nano)
		result = append(result, record)
	}
	if err := rows.Err(); err != nil {
		t.Fatalf("iterasi sorted records: %v", err)
	}
	return result
}

func requireActiveAnchorGeneration(t *testing.T, ctx context.Context, pool *pgxpool.Pool) (int64, int64, int64) {
	t.Helper()
	var activeCount int
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM page_anchor_generations WHERE state = 'active'`,
	).Scan(&activeCount); err != nil {
		t.Fatalf("hitung active generation: %v", err)
	}
	if activeCount != 1 {
		t.Fatalf("active generation = %d, want 1", activeCount)
	}

	var id, recordCount, anchorCount int64
	if err := pool.QueryRow(ctx, `
		SELECT id, record_count, anchor_count
		FROM page_anchor_generations
		WHERE state = 'active'
	`).Scan(&id, &recordCount, &anchorCount); err != nil {
		t.Fatalf("ambil active generation: %v", err)
	}
	return id, recordCount, anchorCount
}

func assertAnchorSetAndPages(
	t *testing.T,
	ctx context.Context,
	pool *pgxpool.Pool,
	generationID int64,
	limit int,
) {
	t.Helper()
	sorted := loadSortedAnchorTestRecords(t, ctx, pool)
	entries := loadAnchorEntries(t, ctx, pool, generationID)

	wantAnchors := 0
	if len(sorted) > 0 {
		wantAnchors = (len(sorted) - 1) / limit
	}
	if len(entries) != wantAnchors {
		t.Fatalf("jumlah anchor = %d, want %d", len(entries), wantAnchors)
	}

	var count, distinctPages, distinctCursors int
	if err := pool.QueryRow(ctx, `
		SELECT count(*), count(DISTINCT page_number), count(DISTINCT cursor)
		FROM page_anchors
		WHERE generation_id = $1
	`, generationID).Scan(&count, &distinctPages, &distinctCursors); err != nil {
		t.Fatalf("cek duplikasi anchor: %v", err)
	}
	if count != wantAnchors || distinctPages != wantAnchors || distinctCursors != wantAnchors {
		t.Errorf(
			"anchor count=%d distinct_pages=%d distinct_cursors=%d, want semua %d tanpa duplikat",
			count, distinctPages, distinctCursors, wantAnchors,
		)
	}

	contextHash, err := FilterContextHash("", "", "")
	if err != nil {
		t.Fatalf("FilterContextHash() error = %v", err)
	}
	decodedByPage := make(map[int]Cursor, len(entries))
	for i, entry := range entries {
		wantPage := i + 2
		if entry.PageNumber != wantPage {
			t.Fatalf("anchor[%d].page_number = %d, want %d", i, entry.PageNumber, wantPage)
		}
		decoded, err := DecodeCursor(entry.Cursor, SortCreatedAt, OrderDesc, contextHash)
		if err != nil {
			t.Fatalf("DecodeCursor(page %d) error = %v", entry.PageNumber, err)
		}
		boundaryIndex := (entry.PageNumber-1)*limit - 1
		if boundaryIndex < 0 || boundaryIndex >= len(sorted) {
			t.Fatalf("boundary index page %d = %d di luar %d record", entry.PageNumber, boundaryIndex, len(sorted))
		}
		wantBoundary := sorted[boundaryIndex]
		if decoded.ID != wantBoundary.ID || decoded.Value != wantBoundary.Value {
			t.Errorf(
				"anchor page %d = (id=%d, value=%s), want boundary (%d, %s)",
				entry.PageNumber, decoded.ID, decoded.Value, wantBoundary.ID, wantBoundary.Value,
			)
		}
		decodedByPage[entry.PageNumber] = decoded
	}

	service := NewService(pool)
	totalPages := 0
	if len(sorted) > 0 {
		totalPages = (len(sorted) + limit - 1) / limit
	}
	seen := make(map[int64]bool, len(sorted))
	var collected []int64
	for page := 1; page <= totalPages; page++ {
		params := ListParams{
			Limit: limit,
			Sort:  SortCreatedAt,
			Order: OrderDesc,
		}
		if page >= 2 {
			cursor := decodedByPage[page]
			params.Cursor = &cursor
		}
		result, err := service.List(ctx, params)
		if err != nil {
			t.Fatalf("Service.List(page %d) error = %v", page, err)
		}
		wantStart := (page - 1) * limit
		wantEnd := page * limit
		if wantEnd > len(sorted) {
			wantEnd = len(sorted)
		}
		if len(result.Records) != wantEnd-wantStart {
			t.Fatalf("page %d records = %d, want %d", page, len(result.Records), wantEnd-wantStart)
		}
		for i, record := range result.Records {
			want := sorted[wantStart+i]
			if record.ID != want.ID {
				t.Errorf("page %d record[%d].id = %d, want %d", page, i, record.ID, want.ID)
			}
			if seen[record.ID] {
				t.Errorf("record id %d muncul lebih dari sekali", record.ID)
			}
			seen[record.ID] = true
			collected = append(collected, record.ID)
		}
		if page == totalPages && result.HasMoreForward {
			t.Errorf("halaman terakhir masih has_more_forward=true")
		}
		if page < totalPages && !result.HasMoreForward {
			t.Errorf("halaman %d/%d has_more_forward=false", page, totalPages)
		}
	}
	if len(collected) != len(sorted) || len(seen) != len(sorted) {
		t.Errorf("record terkumpul = %d (unik %d), want %d tanpa terlewat", len(collected), len(seen), len(sorted))
	}
}

func TestBuildAnchorsIntegration(t *testing.T) {
	logNoop := func(string, ...any) {}

	t.Run("boundary halaman 1 2 3 dan total habis dibagi 20", func(t *testing.T) {
		pool := openAnchorIntegrationPool(t)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
		times := make([]time.Time, 60)
		for i := range times {
			times[i] = base.Add(time.Duration(i) * time.Minute)
		}
		ids := insertAnchorTestRecords(t, ctx, pool, times)

		result, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{
			BatchSize: 25,
			Logf:      logNoop,
		})
		if err != nil {
			t.Fatalf("BuildAnchors() error = %v", err)
		}
		if result.RecordCount != 60 || result.TotalPages != 3 || result.AnchorCount != 2 {
			t.Fatalf("result = %+v, want record=60 pages=3 anchors=2", result)
		}
		if result.GenerationID <= 0 || result.Duration <= 0 {
			t.Errorf("result generation/duration tidak valid: %+v", result)
		}
		activeID, recordCount, anchorCount := requireActiveAnchorGeneration(t, ctx, pool)
		if activeID != result.GenerationID || recordCount != 60 || anchorCount != 2 {
			t.Errorf("active generation = id:%d record:%d anchors:%d, want %+v", activeID, recordCount, anchorCount, result)
		}
		entries := loadAnchorEntries(t, ctx, pool, activeID)
		if len(entries) != 2 || entries[0].PageNumber != 2 || entries[1].PageNumber != 3 {
			t.Fatalf("anchor pages = %+v, want halaman 2 dan 3", entries)
		}
		hash, _ := FilterContextHash("", "", "")
		page2, err := DecodeCursor(entries[0].Cursor, SortCreatedAt, OrderDesc, hash)
		if err != nil {
			t.Fatalf("decode anchor page 2: %v", err)
		}
		page3, err := DecodeCursor(entries[1].Cursor, SortCreatedAt, OrderDesc, hash)
		if err != nil {
			t.Fatalf("decode anchor page 3: %v", err)
		}
		if page2.ID != ids[40] || page3.ID != ids[20] {
			t.Errorf("boundary page2=%d page3=%d, want %d dan %d", page2.ID, page3.ID, ids[40], ids[20])
		}
		assertAnchorSetAndPages(t, ctx, pool, activeID, 20)
	})

	t.Run("dataset tidak habis dibagi 20", func(t *testing.T) {
		pool := openAnchorIntegrationPool(t)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		base := time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC)
		times := make([]time.Time, 45)
		for i := range times {
			times[i] = base.Add(time.Duration(i) * time.Second)
		}
		ids := insertAnchorTestRecords(t, ctx, pool, times)

		result, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{
			BatchSize: 20,
			Logf:      logNoop,
		})
		if err != nil {
			t.Fatalf("BuildAnchors() error = %v", err)
		}
		if result.RecordCount != 45 || result.TotalPages != 3 || result.AnchorCount != 2 {
			t.Fatalf("result = %+v, want record=45 pages=3 anchors=2", result)
		}
		entries := loadAnchorEntries(t, ctx, pool, result.GenerationID)
		hash, _ := FilterContextHash("", "", "")
		page2, _ := DecodeCursor(entries[0].Cursor, SortCreatedAt, OrderDesc, hash)
		page3, _ := DecodeCursor(entries[1].Cursor, SortCreatedAt, OrderDesc, hash)
		if page2.ID != ids[25] || page3.ID != ids[5] {
			t.Errorf("boundary page2=%d page3=%d, want %d dan %d", page2.ID, page3.ID, ids[25], ids[5])
		}
		assertAnchorSetAndPages(t, ctx, pool, result.GenerationID, 20)
	})

	t.Run("created_at sama banyak record", func(t *testing.T) {
		pool := openAnchorIntegrationPool(t)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		sameTime := time.Date(2026, 3, 1, 12, 0, 0, 0, time.UTC)
		times := make([]time.Time, 50)
		for i := range times {
			times[i] = sameTime
		}
		ids := insertAnchorTestRecords(t, ctx, pool, times)

		result, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{
			BatchSize: 15,
			Logf:      logNoop,
		})
		if err != nil {
			t.Fatalf("BuildAnchors() error = %v", err)
		}
		if result.RecordCount != 50 || result.TotalPages != 3 || result.AnchorCount != 2 {
			t.Fatalf("result = %+v, want record=50 pages=3 anchors=2", result)
		}
		entries := loadAnchorEntries(t, ctx, pool, result.GenerationID)
		hash, _ := FilterContextHash("", "", "")
		page2, _ := DecodeCursor(entries[0].Cursor, SortCreatedAt, OrderDesc, hash)
		page3, _ := DecodeCursor(entries[1].Cursor, SortCreatedAt, OrderDesc, hash)
		if page2.ID != ids[30] || page3.ID != ids[10] {
			t.Errorf("boundary tie page2=%d page3=%d, want %d dan %d", page2.ID, page3.ID, ids[30], ids[10])
		}
		assertAnchorSetAndPages(t, ctx, pool, result.GenerationID, 20)
	})

	t.Run("dataset kosong", func(t *testing.T) {
		pool := openAnchorIntegrationPool(t)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		result, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{Logf: logNoop})
		if err != nil {
			t.Fatalf("BuildAnchors() error = %v", err)
		}
		if result.RecordCount != 0 || result.TotalPages != 0 || result.AnchorCount != 0 {
			t.Fatalf("result = %+v, want 0 record/pages/anchors", result)
		}
		activeID, recordCount, anchorCount := requireActiveAnchorGeneration(t, ctx, pool)
		if activeID != result.GenerationID || recordCount != 0 || anchorCount != 0 {
			t.Errorf("active generation = %d/%d/%d, want %+v", activeID, recordCount, anchorCount, result)
		}
		if entries := loadAnchorEntries(t, ctx, pool, activeID); len(entries) != 0 {
			t.Errorf("anchor dataset kosong = %d, want 0", len(entries))
		}
	})

	t.Run("build gagal tidak mengganti generation aktif dan rebuild membuat generation baru", func(t *testing.T) {
		pool := openAnchorIntegrationPool(t)
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		base := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
		times := make([]time.Time, 60)
		for i := range times {
			times[i] = base.Add(time.Duration(i) * time.Minute)
		}
		insertAnchorTestRecords(t, ctx, pool, times)

		first, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{Logf: logNoop})
		if err != nil {
			t.Fatalf("BuildAnchors() pertama error = %v", err)
		}
		firstEntries := loadAnchorEntries(t, ctx, pool, first.GenerationID)
		if len(firstEntries) != 2 {
			t.Fatalf("anchor pertama = %d, want 2", len(firstEntries))
		}

		calls := 0
		_, err = BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{
			BatchSize: 30,
			Logf:      logNoop,
			AfterBatch: func(processed, anchors int64) error {
				calls++
				if anchors == 0 {
					t.Fatalf("simulasi gagal seharusnya berjalan setelah ada anchor staging")
				}
				return fmt.Errorf("simulasi kegagalan build pada %d record", processed)
			},
		})
		if err == nil {
			t.Fatal("BuildAnchors() gagal simulasi error = nil, want error")
		}
		if calls != 1 {
			t.Fatalf("afterBatch dipanggil %d kali, want 1", calls)
		}

		activeID, _, _ := requireActiveAnchorGeneration(t, ctx, pool)
		if activeID != first.GenerationID {
			t.Fatalf("active generation berubah setelah build gagal: got %d, want %d", activeID, first.GenerationID)
		}
		var totalGenerations, buildingCount int
		if err := pool.QueryRow(ctx, `
			SELECT count(*),
			       count(*) FILTER (WHERE state = 'building')
			FROM page_anchor_generations
		`).Scan(&totalGenerations, &buildingCount); err != nil {
			t.Fatalf("cek generation setelah gagal: %v", err)
		}
		if totalGenerations != 1 || buildingCount != 0 {
			t.Errorf("generation setelah gagal total=%d building=%d, want 1/0", totalGenerations, buildingCount)
		}
		afterFailureEntries := loadAnchorEntries(t, ctx, pool, first.GenerationID)
		if len(afterFailureEntries) != len(firstEntries) {
			t.Fatalf("anchor aktif berubah setelah build gagal")
		}
		for i := range firstEntries {
			if afterFailureEntries[i] != firstEntries[i] {
				t.Errorf("anchor aktif[%d] berubah setelah build gagal: %+v vs %+v", i, afterFailureEntries[i], firstEntries[i])
			}
		}

		second, err := BuildAnchors(ctx, pool, DefaultAnchorScope(), AnchorBuildOptions{Logf: logNoop})
		if err != nil {
			t.Fatalf("BuildAnchors() rebuild error = %v", err)
		}
		if second.GenerationID == first.GenerationID {
			t.Fatalf("generation rebuild = %d, want berbeda dari %d", second.GenerationID, first.GenerationID)
		}
		activeID, recordCount, anchorCount := requireActiveAnchorGeneration(t, ctx, pool)
		if activeID != second.GenerationID || recordCount != 60 || anchorCount != 2 {
			t.Errorf("active generation rebuild = %d/%d/%d, want %+v", activeID, recordCount, anchorCount, second)
		}
		var retiredCount int
		if err := pool.QueryRow(ctx,
			`SELECT count(*) FROM page_anchor_generations WHERE id = $1`, first.GenerationID,
		).Scan(&retiredCount); err != nil {
			t.Fatalf("cek generation lama: %v", err)
		}
		if retiredCount != 0 {
			t.Errorf("generation lama masih tersimpan = %d baris, want 0 setelah digantikan", retiredCount)
		}
		assertAnchorSetAndPages(t, ctx, pool, second.GenerationID, 20)
	})
}
