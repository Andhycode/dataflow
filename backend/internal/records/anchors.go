package records

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	defaultAnchorBatchSize  = 5_000
	maxAnchorBatchSize      = 50_000
	defaultAnchorProgress   = int64(100_000)
	anchorCleanupTimeout    = 10 * time.Second
	anchorUnlockTimeout     = 5 * time.Second
	anchorRollbackTimeout   = 5 * time.Second
	anchorAdvisoryLockScope = "dataflow:page-anchor:"
)

// AnchorScope adalah konteks anchor yang dibangun. Tahap ini hanya mendukung
// unfiltered, limit 20, sort created_at, order desc.
type AnchorScope struct {
	Limit    int
	Sort     Sort
	Order    Order
	Category string
	Status   string
	Query    string
}

// DefaultAnchorScope mengembalikan scope Direct Page Navigation tahap ini.
func DefaultAnchorScope() AnchorScope {
	return AnchorScope{
		Limit: DefaultLimit,
		Sort:  SortCreatedAt,
		Order: OrderDesc,
	}
}

// Validate memastikan scope masih berada dalam batasan yang didukung builder.
func (s AnchorScope) Validate() error {
	if s.Limit != DefaultLimit {
		return validationError("scope anchor saat ini hanya mendukung limit 20")
	}
	if s.Sort != SortCreatedAt {
		return validationError("scope anchor saat ini hanya mendukung sort created_at")
	}
	if s.Order != OrderDesc {
		return validationError("scope anchor saat ini hanya mendukung order desc")
	}
	if s.Category != "" || s.Status != "" || s.Query != "" {
		return validationError("scope anchor saat ini hanya mendukung dataset unfiltered")
	}
	return nil
}

// AnchorBuildOptions mengatur batch, progres, dan logging builder. Field
// afterBatch hanya dipakai test untuk mensimulasikan kegagalan staging.
type AnchorBuildOptions struct {
	BatchSize     int
	ProgressEvery int64
	Logf          func(format string, args ...any)
	AfterBatch    func(processed, anchors int64) error
}

func (o AnchorBuildOptions) normalized() (AnchorBuildOptions, error) {
	if o.BatchSize == 0 {
		o.BatchSize = defaultAnchorBatchSize
	}
	if o.BatchSize < 1 || o.BatchSize > maxAnchorBatchSize {
		return AnchorBuildOptions{}, fmt.Errorf("batch size anchor harus 1-%d", maxAnchorBatchSize)
	}
	if o.ProgressEvery == 0 {
		o.ProgressEvery = defaultAnchorProgress
	}
	if o.ProgressEvery < 1 {
		return AnchorBuildOptions{}, fmt.Errorf("interval progres anchor harus lebih dari 0")
	}
	if o.Logf == nil {
		o.Logf = log.Printf
	}
	return o, nil
}

// AnchorBuildResult merangkum hasil satu build generation.
type AnchorBuildResult struct {
	GenerationID int64
	RecordCount  int64
	AnchorCount  int64
	TotalPages   int64
	Duration     time.Duration
}

type anchorRow struct {
	PageNumber int
	Cursor     string
}

// buildAnchorScanQuery membaca records secara berurutan dengan keyset yang
// sama seperti list query. Tidak ada OFFSET dan tidak ada materialisasi penuh.
func buildAnchorScanQuery(sort Sort, order Order, cursor *Cursor, limit int) (string, []any, error) {
	if !validSort(sort) {
		return "", nil, validationError("sort tidak valid")
	}
	if !validOrder(order) {
		return "", nil, validationError("order tidak valid")
	}
	if limit < 1 {
		return "", nil, fmt.Errorf("limit scan anchor harus lebih dari 0")
	}

	spec, err := sortingSpec(sort, order)
	if err != nil {
		return "", nil, err
	}

	args := make([]any, 0, 3)
	where := ""
	if cursor != nil {
		if err := validateCursor(*cursor); err != nil {
			return "", nil, err
		}
		if cursor.Sort != sort || cursor.Order != order {
			return "", nil, validationError("cursor tidak sesuai dengan sort/order")
		}
		value, id, err := cursorArgs(*cursor, sort)
		if err != nil {
			return "", nil, err
		}
		args = append(args, value, id)
		where = " WHERE " + keysetPredicate(spec, DirectionForward, "$1", "$2")
	}

	args = append(args, limit)
	limitArg := "$" + strconv.Itoa(len(args))

	selectColumns := "id, created_at"
	if sort == SortAmount {
		selectColumns = "id, amount::text"
	}

	query := "SELECT " + selectColumns + " FROM records" + where +
		" ORDER BY " + spec.orderBy + " LIMIT " + limitArg
	return query, args, nil
}

// BuildAnchors membangun generation anchor baru untuk scope yang didukung.
// Build berjalan di luar request HTTP, memakai satu koneksi, membaca records
// per batch dengan keyset, dan hanya mempublikasikan generation setelah semua
// anchor selesai ditulis.
func BuildAnchors(ctx context.Context, pool *pgxpool.Pool, scope AnchorScope, options AnchorBuildOptions) (AnchorBuildResult, error) {
	var result AnchorBuildResult
	if err := scope.Validate(); err != nil {
		return result, err
	}
	opts, err := options.normalized()
	if err != nil {
		return result, err
	}
	if pool == nil {
		return result, fmt.Errorf("pool database nil")
	}

	started := time.Now()
	contextHash, err := FilterContextHash(scope.Category, scope.Status, scope.Query)
	if err != nil {
		return result, fmt.Errorf("hash konteks anchor: %w", err)
	}

	conn, err := pool.Acquire(ctx)
	if err != nil {
		return result, fmt.Errorf("ambil koneksi anchor builder: %w", err)
	}
	defer conn.Release()

	if err := checkAnchorSchema(ctx, conn); err != nil {
		return result, err
	}

	lockKey := anchorAdvisoryLockScope + fmt.Sprintf(
		"%s|%s|%s|%s|%s|%d",
		scope.Sort, scope.Order, scope.Category, scope.Status, scope.Query, scope.Limit,
	)
	if _, err := conn.Exec(ctx, `SELECT pg_advisory_lock(hashtextextended($1, 0))`, lockKey); err != nil {
		return result, fmt.Errorf("ambil advisory lock anchor: %w", err)
	}
	defer func() {
		unlockCtx, cancel := context.WithTimeout(context.Background(), anchorUnlockTimeout)
		defer cancel()
		if _, err := conn.Exec(unlockCtx, `SELECT pg_advisory_unlock(hashtextextended($1, 0))`, lockKey); err != nil {
			opts.Logf("peringatan: gagal melepas advisory lock anchor: %v", err)
		}
	}()

	// Bersihkan sisa staging gagal/crash untuk konteks yang sama. Lock di atas
	// menjamin tidak ada builder lain untuk konteks ini yang sedang berjalan.
	if _, err := conn.Exec(ctx, `
		DELETE FROM page_anchor_generations
		WHERE state = 'building'
		  AND sort = $1 AND "order" = $2
		  AND filter_category = $3 AND filter_status = $4 AND filter_query = $5
		  AND page_limit = $6
	`, scope.Sort, scope.Order, scope.Category, scope.Status, scope.Query, scope.Limit); err != nil {
		return result, fmt.Errorf("bersihkan staging anchor lama: %w", err)
	}

	var generationID int64
	if err := conn.QueryRow(ctx, `
		INSERT INTO page_anchor_generations (
			sort, "order", filter_category, filter_status, filter_query, page_limit, state
		)
		VALUES ($1, $2, $3, $4, $5, $6, 'building')
		RETURNING id
	`, scope.Sort, scope.Order, scope.Category, scope.Status, scope.Query, scope.Limit).Scan(&generationID); err != nil {
		return result, fmt.Errorf("buat generation staging anchor: %w", err)
	}
	opts.Logf("generation anchor staging dibuat: id=%d scope=limit:%d sort:%s order:%s unfiltered",
		generationID, scope.Limit, scope.Sort, scope.Order)

	published := false
	defer func() {
		if published {
			return
		}
		cleanupCtx, cancel := context.WithTimeout(context.Background(), anchorCleanupTimeout)
		defer cancel()
		if _, cleanupErr := conn.Exec(cleanupCtx, `
			DELETE FROM page_anchor_generations
			WHERE id = $1 AND state = 'building'
		`, generationID); cleanupErr != nil {
			opts.Logf("peringatan: gagal membersihkan generation staging %d: %v", generationID, cleanupErr)
		}
	}()

	var (
		scanCursor   *Cursor
		processed    int64
		anchorCount  int64
		pending      *anchorRow
		nextProgress = opts.ProgressEvery
	)

	for {
		query, args, err := buildAnchorScanQuery(scope.Sort, scope.Order, scanCursor, opts.BatchSize)
		if err != nil {
			return result, err
		}

		rows, err := conn.Query(ctx, query, args...)
		if err != nil {
			return result, fmt.Errorf("query scan anchor: %w", err)
		}

		batchAnchors := make([]anchorRow, 0, opts.BatchSize/scope.Limit+2)
		var lastCursor *Cursor
		rowsRead := 0

		scanErr := func() error {
			defer rows.Close()
			for rows.Next() {
				var (
					id     int64
					value  string
					amount string
					ts     time.Time
				)
				if scope.Sort == SortCreatedAt {
					if err := rows.Scan(&id, &ts); err != nil {
						return fmt.Errorf("scan anchor record: %w", err)
					}
					value = ts.UTC().Format(time.RFC3339Nano)
				} else {
					if err := rows.Scan(&id, &amount); err != nil {
						return fmt.Errorf("scan anchor record: %w", err)
					}
					value = amount
				}

				current := Cursor{
					Version: cursorVersion,
					Sort:    scope.Sort,
					Order:   scope.Order,
					Context: contextHash,
					Value:   value,
					ID:      id,
				}

				if pending != nil {
					batchAnchors = append(batchAnchors, *pending)
					pending = nil
				}

				processed++
				rowsRead++
				if processed%int64(scope.Limit) == 0 {
					encoded, err := EncodeCursor(current)
					if err != nil {
						return fmt.Errorf("encode cursor anchor halaman %d: %w", processed/int64(scope.Limit)+1, err)
					}
					pending = &anchorRow{
						PageNumber: int(processed/int64(scope.Limit)) + 1,
						Cursor:     encoded,
					}
				}
				currentCopy := current
				lastCursor = &currentCopy
			}
			return rows.Err()
		}()
		if scanErr != nil {
			return result, scanErr
		}
		if rowsRead == 0 {
			break
		}

		if len(batchAnchors) > 0 {
			if err := insertAnchorRows(ctx, conn, generationID, batchAnchors); err != nil {
				return result, err
			}
			anchorCount += int64(len(batchAnchors))
		}
		if opts.AfterBatch != nil {
			if err := opts.AfterBatch(processed, anchorCount); err != nil {
				return result, err
			}
		}

		for processed >= nextProgress {
			opts.Logf("progres anchor: %d record diproses, %d anchor dibuat", processed, anchorCount)
			nextProgress += opts.ProgressEvery
		}

		if rowsRead < opts.BatchSize {
			break
		}
		scanCursor = lastCursor
	}

	expectedAnchors := int64(0)
	if processed > 0 {
		expectedAnchors = (processed - 1) / int64(scope.Limit)
	}
	if anchorCount != expectedAnchors {
		return result, fmt.Errorf(
			"jumlah anchor tidak konsisten: dibuat=%d, expected=%d untuk %d record",
			anchorCount, expectedAnchors, processed,
		)
	}
	totalPages := int64(0)
	if processed > 0 {
		totalPages = (processed + int64(scope.Limit) - 1) / int64(scope.Limit)
	}

	if err := publishAnchorGeneration(ctx, conn, scope, generationID, processed, anchorCount); err != nil {
		return result, err
	}
	published = true

	result = AnchorBuildResult{
		GenerationID: generationID,
		RecordCount:  processed,
		AnchorCount:  anchorCount,
		TotalPages:   totalPages,
		Duration:     time.Since(started),
	}
	return result, nil
}

func checkAnchorSchema(ctx context.Context, conn *pgxpool.Conn) error {
	var generationsExists, anchorsExists bool
	if err := conn.QueryRow(ctx, `
		SELECT to_regclass('page_anchor_generations') IS NOT NULL,
		       to_regclass('page_anchors') IS NOT NULL
	`).Scan(&generationsExists, &anchorsExists); err != nil {
		return fmt.Errorf("cek schema page anchors: %w", err)
	}
	if !generationsExists || !anchorsExists {
		return fmt.Errorf("tabel page anchors belum ada; terapkan migration 005_page_anchors.sql terlebih dahulu")
	}
	return nil
}

func insertAnchorRows(ctx context.Context, conn *pgxpool.Conn, generationID int64, rows []anchorRow) error {
	if len(rows) == 0 {
		return nil
	}
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi insert anchor: %w", err)
	}
	defer func() {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), anchorRollbackTimeout)
		defer cancel()
		if err := tx.Rollback(rollbackCtx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("rollback transaksi insert anchor gagal: %v", err)
		}
	}()

	copied, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"page_anchors"},
		[]string{"generation_id", "page_number", "cursor"},
		pgx.CopyFromSlice(len(rows), func(i int) ([]any, error) {
			return []any{generationID, rows[i].PageNumber, rows[i].Cursor}, nil
		}),
	)
	if err != nil {
		return fmt.Errorf("CopyFrom anchor: %w", err)
	}
	if copied != int64(len(rows)) {
		return fmt.Errorf("jumlah baris anchor CopyFrom = %d, want %d", copied, len(rows))
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaksi insert anchor: %w", err)
	}
	return nil
}

func publishAnchorGeneration(
	ctx context.Context,
	conn *pgxpool.Conn,
	scope AnchorScope,
	generationID int64,
	recordCount int64,
	anchorCount int64,
) error {
	tx, err := conn.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi publikasi anchor: %w", err)
	}
	defer func() {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), anchorRollbackTimeout)
		defer cancel()
		if err := tx.Rollback(rollbackCtx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			log.Printf("rollback transaksi publikasi anchor gagal: %v", err)
		}
	}()

	// Sebelum mempublikasikan generation baru, periksa apakah generation aktif
	// yang sedang berjalan (sebelum rebuild) ATAU generation building yang
	// sedang dipublikasikan telah ditandai dirty oleh mutasi CRUD yang terjadi
	// selama proses build. Jika salah satu dirty, generation baru juga harus
	// dirty agar direct page tidak menggunakan snapshot yang tidak mencakup
	// mutasi terbaru.
	//
	// Ini menutup race PostgreSQL READ COMMITTED: jika mutation UPDATE dimulai
	// sebelum publish commit lalu menunggu row lock, setelah lock dilepas
	// kondisi WHERE state='active' mungkin tidak lagi cocok (generation lama
	// sudah retired). Dengan menargetkan state IN ('active','building') pada
	// mutation dan memeriksa kedua generation di sini, dirty marking tidak
	// lolos meskipun publish sedang berlangsung.
	var oldDirty, buildingDirty bool
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(dirty, FALSE)
		FROM page_anchor_generations
		WHERE state = 'active'
		  AND sort = $1 AND "order" = $2
		  AND filter_category = $3 AND filter_status = $4 AND filter_query = $5
		  AND page_limit = $6
		LIMIT 1
	`, scope.Sort, scope.Order, scope.Category, scope.Status, scope.Query, scope.Limit).Scan(&oldDirty); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("cek dirty generation aktif lama: %w", err)
	}
	if err := tx.QueryRow(ctx, `
		SELECT COALESCE(dirty, FALSE)
		FROM page_anchor_generations
		WHERE id = $1 AND state = 'building'
	`, generationID).Scan(&buildingDirty); err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return fmt.Errorf("cek dirty generation building: %w", err)
	}
	newDirty := oldDirty || buildingDirty

	if _, err := tx.Exec(ctx, `
		UPDATE page_anchor_generations
		SET state = 'retired', retired_at = now()
		WHERE state = 'active'
		  AND sort = $1 AND "order" = $2
		  AND filter_category = $3 AND filter_status = $4 AND filter_query = $5
		  AND page_limit = $6
	`, scope.Sort, scope.Order, scope.Category, scope.Status, scope.Query, scope.Limit); err != nil {
		return fmt.Errorf("pensiunkan generation aktif lama: %w", err)
	}

	tag, err := tx.Exec(ctx, `
		UPDATE page_anchor_generations
		SET state = 'active',
		    record_count = $2,
		    anchor_count = $3,
		    dirty = $4,
		    completed_at = now(),
		    activated_at = now()
		WHERE id = $1 AND state = 'building'
	`, generationID, recordCount, anchorCount, newDirty)
	if err != nil {
		return fmt.Errorf("publikasikan generation anchor: %w", err)
	}
	if tag.RowsAffected() != 1 {
		return fmt.Errorf("generation anchor %d tidak dapat dipublikasikan (rows=%d)", generationID, tag.RowsAffected())
	}

	// Generation pengganti sudah aktif; generation retired untuk konteks yang
	// sama boleh dihapus agar storage tidak menumpuk.
	if _, err := tx.Exec(ctx, `
		DELETE FROM page_anchor_generations
		WHERE state = 'retired'
		  AND sort = $1 AND "order" = $2
		  AND filter_category = $3 AND filter_status = $4 AND filter_query = $5
		  AND page_limit = $6
	`, scope.Sort, scope.Order, scope.Category, scope.Status, scope.Query, scope.Limit); err != nil {
		return fmt.Errorf("hapus generation retired: %w", err)
	}

	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit publikasi generation anchor: %w", err)
	}
	return nil
}

// MarkAnchorGenerationDirty menandai semua generation anchor aktif untuk scope
// tertentu sebagai dirty. Generation dirty tidak boleh digunakan untuk direct
// page navigation hingga generation baru dipublikasikan oleh builder. Panggilan
// ini dilakukan setelah transaksi mutasi record berhasil commit agar direct page
// jangan mengembalikan halaman yang mungkin sudah tidak akurat.
func MarkAnchorGenerationDirty(ctx context.Context, pool *pgxpool.Pool, scope AnchorScope) error {
	if pool == nil {
		return fmt.Errorf("pool database nil")
	}
	if _, err := pool.Exec(ctx, `
		UPDATE page_anchor_generations
		SET dirty = TRUE
		WHERE state IN ('active', 'building')
		  AND sort = $1 AND "order" = $2
		  AND filter_category = $3 AND filter_status = $4 AND filter_query = $5
		  AND page_limit = $6
	`, scope.Sort, scope.Order, scope.Category, scope.Status, scope.Query, scope.Limit); err != nil {
		return fmt.Errorf("tandai generation anchor dirty: %w", err)
	}
	return nil
}
