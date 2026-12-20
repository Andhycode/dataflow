package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"math/big"
	"math/rand"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"dataflow/internal/database"
)

const (
	defaultRecords   int64 = 1_500_000
	defaultBatchSize       = 5_000
	maxBatchSize           = 50_000
	progressEvery    int64 = 100_000
	generatorSeed    int64 = 42

	minAmountCents      int64 = 1_000      // 10.00
	maxAmountCents      int64 = 50_000_000 // 500000.00
	maxNumeric14_2Cents int64 = 99_999_999_999_999
	rollbackTimeout           = 5 * time.Second
)

const (
	statusActive   = "active"
	statusInactive = "inactive"
	statusPending  = "pending"
)

var (
	// Nilai-nilai ini harus sama dengan CHECK constraint di migrations/001_init.sql.
	recordCategories = []string{
		"electronics", "fashion", "home", "books",
		"sports", "toys", "food", "health",
	}
	recordStatuses = []string{
		statusActive, statusInactive, statusPending,
	}
	recordCopyColumns = []string{
		"code", "name", "category", "status", "amount", "created_at",
	}

	nameAdjectives = []string{
		"Alpha", "Bright", "Calm", "Delta", "Fresh", "Grand",
		"Happy", "Indigo", "Jolly", "Keen", "Lucky", "Mellow",
		"Noble", "Quick", "Solid", "Warm",
	}
	nameNouns = []string{
		"Anchor", "Beacon", "Cobalt", "Drift", "Ember", "Falcon",
		"Glacier", "Harbor", "Ivory", "Juniper", "Kestrel", "Lantern",
		"Meadow", "Nimbus", "Orchid", "Pioneer",
	}

	createdAtBase               = time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	createdAtRangeSeconds int64 = 2 * 365 * 24 * 60 * 60
	createdAtMax                = createdAtBase.Add(time.Duration(createdAtRangeSeconds) * time.Second)
)

type seedConfig struct {
	databaseURL string
	records     int64
	batchSize   int
	truncate    bool
}

type seedRecord struct {
	Code        string
	Name        string
	Category    string
	Status      string
	AmountCents int64
	CreatedAt   time.Time
}

type recordGenerator struct {
	rng       *rand.Rand
	nextIndex int64
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		log.Fatalf("dataflow seed: %v", err)
	}
}

func run(args []string) error {
	cfg, err := parseConfig(args, os.Getenv)
	if err != nil {
		return err
	}

	target, err := describeTarget(cfg.databaseURL)
	if err != nil {
		return err
	}
	log.Printf("database target: %s", target)
	log.Printf("konfigurasi: records=%d batch_size=%d truncate=%t", cfg.records, cfg.batchSize, cfg.truncate)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.databaseURL, 1, 1)
	if err != nil {
		return err
	}
	defer pool.Close()

	return seedRecords(ctx, pool, cfg.records, cfg.batchSize, cfg.truncate)
}

func parseConfig(args []string, getenv func(string) string) (seedConfig, error) {
	fs := flag.NewFlagSet("seed", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	records := fs.Int64("records", defaultRecords, "jumlah record yang dibuat")
	batchSize := fs.Int("batch-size", defaultBatchSize, "jumlah record per batch CopyFrom")
	truncate := fs.Bool("truncate", false, "kosongkan tabel records sebelum seed")
	confirmTruncate := fs.Bool("confirm-truncate", false, "konfirmasi eksplisit untuk --truncate")

	if err := fs.Parse(args); err != nil {
		return seedConfig{}, fmt.Errorf("parse flag: %w", err)
	}
	if fs.NArg() != 0 {
		return seedConfig{}, fmt.Errorf("argumen posisi tidak didukung: %s", strings.Join(fs.Args(), " "))
	}

	databaseURL := strings.TrimSpace(getenv("SEED_DATABASE_URL"))
	if databaseURL == "" {
		return seedConfig{}, fmt.Errorf("SEED_DATABASE_URL wajib diatur secara eksplisit; tidak ada fallback ke DATABASE_URL")
	}
	if *records <= 0 {
		return seedConfig{}, fmt.Errorf("--records harus lebih dari 0")
	}
	if *batchSize <= 0 || *batchSize > maxBatchSize {
		return seedConfig{}, fmt.Errorf("--batch-size harus 1-%d", maxBatchSize)
	}
	if *truncate && !*confirmTruncate {
		return seedConfig{}, fmt.Errorf("--truncate wajib disertai --confirm-truncate")
	}
	if *confirmTruncate && !*truncate {
		return seedConfig{}, fmt.Errorf("--confirm-truncate hanya boleh digunakan bersama --truncate")
	}

	return seedConfig{
		databaseURL: databaseURL,
		records:     *records,
		batchSize:   *batchSize,
		truncate:    *truncate,
	}, nil
}

func describeTarget(databaseURL string) (string, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return "", fmt.Errorf("SEED_DATABASE_URL tidak valid: %w", err)
	}

	host := cfg.ConnConfig.Host
	if host == "" {
		host = "(default)"
	}
	databaseName := cfg.ConnConfig.Database
	if databaseName == "" {
		databaseName = "(default)"
	}
	user := cfg.ConnConfig.User
	if user == "" {
		user = "(default)"
	}

	// Sengaja tidak menampilkan password atau query parameter koneksi.
	return fmt.Sprintf("host=%s port=%d database=%s user=%s", host, cfg.ConnConfig.Port, databaseName, user), nil
}

func newRecordGenerator(seed int64) *recordGenerator {
	return &recordGenerator{
		rng:       rand.New(rand.NewSource(seed)),
		nextIndex: 1,
	}
}

func (g *recordGenerator) next() seedRecord {
	index := g.nextIndex
	g.nextIndex++

	adjective := nameAdjectives[g.rng.Intn(len(nameAdjectives))]
	noun := nameNouns[g.rng.Intn(len(nameNouns))]
	category := recordCategories[(index-1)%int64(len(recordCategories))]
	status := statusForIndex(index)
	amountCents := minAmountCents + g.rng.Int63n(maxAmountCents-minAmountCents+1)
	offsetSeconds := g.rng.Int63n(createdAtRangeSeconds + 1)
	createdAt := createdAtBase.Add(time.Duration(offsetSeconds) * time.Second)

	return seedRecord{
		Code:        fmt.Sprintf("REC-%07d", index),
		Name:        fmt.Sprintf("%s %s %d", adjective, noun, index),
		Category:    category,
		Status:      status,
		AmountCents: amountCents,
		CreatedAt:   createdAt,
	}
}

func statusForIndex(index int64) string {
	switch (index - 1) % 10 {
	case 0, 1, 2, 3, 4, 5:
		return statusActive
	case 6, 7, 8:
		return statusInactive
	default:
		return statusPending
	}
}

func generateBatch(g *recordGenerator, size int) ([]seedRecord, error) {
	if size <= 0 {
		return nil, fmt.Errorf("ukuran batch harus lebih dari 0")
	}

	batch := make([]seedRecord, 0, size)
	for i := 0; i < size; i++ {
		record := g.next()
		if err := validateRecord(record); err != nil {
			return nil, err
		}
		batch = append(batch, record)
	}
	return batch, nil
}

func validateRecord(record seedRecord) error {
	if record.Code == "" || len(record.Code) > 32 {
		return fmt.Errorf("code tidak valid: %q", record.Code)
	}
	if strings.TrimSpace(record.Name) == "" {
		return fmt.Errorf("name tidak boleh kosong")
	}
	if utf8.RuneCountInString(record.Name) > 160 {
		return fmt.Errorf("name melebihi 160 karakter: %d", utf8.RuneCountInString(record.Name))
	}
	if !containsString(recordCategories, record.Category) {
		return fmt.Errorf("category tidak valid: %q", record.Category)
	}
	if !containsString(recordStatuses, record.Status) {
		return fmt.Errorf("status tidak valid: %q", record.Status)
	}
	if record.AmountCents < 0 || record.AmountCents > maxNumeric14_2Cents {
		return fmt.Errorf("amount di luar NUMERIC(14,2): %d sen", record.AmountCents)
	}
	if record.CreatedAt.IsZero() {
		return fmt.Errorf("created_at tidak boleh kosong")
	}
	if record.CreatedAt.Before(createdAtBase) || record.CreatedAt.After(createdAtMax) {
		return fmt.Errorf("created_at di luar rentang generator: %s", record.CreatedAt)
	}
	return nil
}

func containsString(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func (r seedRecord) copyRow() []any {
	return []any{
		r.Code,
		r.Name,
		r.Category,
		r.Status,
		pgtype.Numeric{Int: big.NewInt(r.AmountCents), Exp: -2, Valid: true},
		r.CreatedAt.UTC(),
	}
}

func checkSchema(ctx context.Context, pool *pgxpool.Pool) error {
	var tableExists bool
	if err := pool.QueryRow(ctx,
		`SELECT to_regclass($1) IS NOT NULL`,
		"records",
	).Scan(&tableExists); err != nil {
		return fmt.Errorf("cek tabel records: %w", err)
	}
	if !tableExists {
		return fmt.Errorf("tabel records tidak ditemukan; terapkan migrasi 001_init.sql terlebih dahulu")
	}

	var columnCount int
	if err := pool.QueryRow(ctx, `
		SELECT count(*)
		FROM information_schema.columns
		WHERE table_schema = current_schema()
		  AND table_name = 'records'
		  AND column_name IN ('id', 'code', 'name', 'category', 'status', 'amount', 'created_at')
	`).Scan(&columnCount); err != nil {
		return fmt.Errorf("cek kolom records: %w", err)
	}
	if columnCount != 7 {
		return fmt.Errorf("kolom tabel records tidak sesuai 001_init.sql: ditemukan %d dari 7 kolom", columnCount)
	}

	rows, err := pool.Query(ctx, `
		SELECT conname
		FROM pg_constraint
		WHERE conrelid = to_regclass($1) AND contype = 'c'
	`, "records")
	if err != nil {
		return fmt.Errorf("cek constraint records: %w", err)
	}
	defer rows.Close()

	found := make(map[string]bool)
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return fmt.Errorf("baca constraint records: %w", err)
		}
		found[name] = true
	}
	if err := rows.Err(); err != nil {
		return fmt.Errorf("baca constraint records: %w", err)
	}

	required := []string{
		"records_name_not_blank",
		"records_amount_non_negative",
		"records_category_valid",
		"records_status_valid",
	}
	for _, name := range required {
		if !found[name] {
			return fmt.Errorf("constraint %s tidak ditemukan pada tabel records; pastikan 001_init.sql telah diterapkan", name)
		}
	}

	return nil
}

func seedRecords(ctx context.Context, pool *pgxpool.Pool, total int64, batchSize int, truncate bool) error {
	if err := checkSchema(ctx, pool); err != nil {
		return err
	}

	var hasRows bool
	if err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM records)`).Scan(&hasRows); err != nil {
		return fmt.Errorf("cek isi tabel records: %w", err)
	}

	if truncate {
		if _, err := pool.Exec(ctx, `TRUNCATE TABLE records RESTART IDENTITY`); err != nil {
			return fmt.Errorf("truncate records: %w", err)
		}
		log.Println("tabel records dikosongkan (TRUNCATE ... RESTART IDENTITY)")
	} else if hasRows {
		return fmt.Errorf("tabel records sudah berisi data; gunakan --truncate --confirm-truncate untuk mengosongkan lalu seed ulang")
	}

	start := time.Now()
	generator := newRecordGenerator(generatorSeed)
	var inserted int64
	batchNumber := 0
	nextProgress := progressEvery

	for inserted < total {
		remaining := total - inserted
		size := int64(batchSize)
		if remaining < size {
			size = remaining
		}
		batchNumber++

		batch, err := generateBatch(generator, int(size))
		if err != nil {
			return fmt.Errorf("membuat batch %d gagal pada offset %d (sudah commit %d record): %w",
				batchNumber, inserted, inserted, err)
		}

		if err := insertBatch(ctx, pool, batch); err != nil {
			return fmt.Errorf("batch %d gagal pada offset %d (sudah commit %d record): %w; batch sebelumnya tidak dibersihkan. Jalankan ulang dengan --truncate --confirm-truncate untuk seed bersih",
				batchNumber, inserted, inserted, err)
		}

		inserted += size
		for inserted >= nextProgress {
			log.Printf("progres: %d/%d record (%.1f%%)", inserted, total, float64(inserted)*100/float64(total))
			nextProgress += progressEvery
		}
	}

	var count int64
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM records`).Scan(&count); err != nil {
		return fmt.Errorf("verifikasi jumlah records: %w", err)
	}
	if count != total {
		return fmt.Errorf("verifikasi jumlah records gagal: count=%d, want=%d", count, total)
	}

	log.Printf("selesai: %d record ter-commit dalam %d batch selama %s",
		inserted, batchNumber, time.Since(start).Round(time.Millisecond))
	return nil
}

func insertBatch(ctx context.Context, pool *pgxpool.Pool, batch []seedRecord) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("mulai transaksi: %w", err)
	}
	defer func() {
		rollbackCtx, cancel := context.WithTimeout(context.Background(), rollbackTimeout)
		defer cancel()
		_ = tx.Rollback(rollbackCtx)
	}()

	copied, err := tx.CopyFrom(
		ctx,
		pgx.Identifier{"records"},
		recordCopyColumns,
		pgx.CopyFromSlice(len(batch), func(i int) ([]any, error) {
			return batch[i].copyRow(), nil
		}),
	)
	if err != nil {
		return fmt.Errorf("CopyFrom: %w", err)
	}
	if copied != int64(len(batch)) {
		return fmt.Errorf("jumlah baris CopyFrom = %d, want %d", copied, len(batch))
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit transaksi: %w", err)
	}
	return nil
}
