package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"dataflow/internal/database"
	"dataflow/internal/records"
)

var allowedTargetDatabases = map[string]string{
	"benchmark": "dataflow_benchmark",
	"test":      "dataflow_test",
}

type builderConfig struct {
	databaseURL      string
	target           string
	expectedDatabase string
	limit            int
	sort             records.Sort
	order            records.Order
}

func main() {
	if err := run(os.Args[1:], os.Getenv); err != nil {
		log.Fatalf("dataflow anchor-builder: %v", err)
	}
}

func run(args []string, getenv func(string) string) error {
	cfg, err := parseConfig(args, getenv)
	if err != nil {
		return err
	}

	target, err := describeTarget(cfg.databaseURL)
	if err != nil {
		return err
	}
	log.Printf("database target: %s (wajib current_database=%s)", target, cfg.expectedDatabase)
	log.Printf("konfigurasi: limit=%d sort=%s order=%s filter=unfiltered", cfg.limit, cfg.sort, cfg.order)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := database.NewPool(ctx, cfg.databaseURL, 1, 1)
	if err != nil {
		return err
	}
	defer pool.Close()

	var currentDatabase string
	if err := pool.QueryRow(ctx, `SELECT current_database()`).Scan(&currentDatabase); err != nil {
		return fmt.Errorf("cek current_database: %w", err)
	}
	if currentDatabase != cfg.expectedDatabase {
		return fmt.Errorf(
			"--database %s mewajibkan database %q, tetapi koneksi menunjuk %q",
			cfg.target, cfg.expectedDatabase, currentDatabase,
		)
	}

	scope := records.AnchorScope{
		Limit: cfg.limit,
		Sort:  cfg.sort,
		Order: cfg.order,
	}
	result, err := records.BuildAnchors(ctx, pool, scope, records.AnchorBuildOptions{
		Logf: log.Printf,
	})
	if err != nil {
		return err
	}

	var anchorsSize, anchorsIndexSize, generationsSize string
	if err := pool.QueryRow(ctx, `
		SELECT pg_size_pretty(pg_total_relation_size('page_anchors')),
		       pg_size_pretty(pg_indexes_size('page_anchors')),
		       pg_size_pretty(pg_total_relation_size('page_anchor_generations'))
	`).Scan(&anchorsSize, &anchorsIndexSize, &generationsSize); err != nil {
		log.Printf("peringatan: gagal membaca ukuran storage anchor: %v", err)
	}

	log.Printf(
		"selesai: generation=%d record=%d halaman=%d anchor=%d durasi=%s storage_page_anchors=%s (index=%s) storage_generations=%s",
		result.GenerationID,
		result.RecordCount,
		result.TotalPages,
		result.AnchorCount,
		result.Duration.Round(time.Millisecond),
		anchorsSize,
		anchorsIndexSize,
		generationsSize,
	)
	return nil
}

func parseConfig(args []string, getenv func(string) string) (builderConfig, error) {
	fs := flag.NewFlagSet("anchor-builder", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	database := fs.String("database", "", "target database: benchmark atau test")
	limit := fs.Int("limit", records.DefaultLimit, "ukuran halaman anchor (saat ini hanya 20)")
	sort := fs.String("sort", string(records.SortCreatedAt), "kolom sorting (saat ini hanya created_at)")
	order := fs.String("order", string(records.OrderDesc), "arah sorting (saat ini hanya desc)")

	if err := fs.Parse(args); err != nil {
		return builderConfig{}, fmt.Errorf("parse flag: %w", err)
	}
	if fs.NArg() != 0 {
		return builderConfig{}, fmt.Errorf("argumen posisi tidak didukung: %s", strings.Join(fs.Args(), " "))
	}

	target := strings.TrimSpace(*database)
	if target == "" {
		return builderConfig{}, fmt.Errorf("--database wajib diisi (benchmark atau test)")
	}
	expectedDatabase, ok := allowedTargetDatabases[target]
	if !ok {
		return builderConfig{}, fmt.Errorf("--database %q tidak diizinkan; pilih benchmark atau test", target)
	}

	if *limit != records.DefaultLimit {
		return builderConfig{}, fmt.Errorf("scope anchor saat ini hanya mendukung --limit 20")
	}
	if records.Sort(*sort) != records.SortCreatedAt {
		return builderConfig{}, fmt.Errorf("scope anchor saat ini hanya mendukung --sort created_at")
	}
	if records.Order(*order) != records.OrderDesc {
		return builderConfig{}, fmt.Errorf("scope anchor saat ini hanya mendukung --order desc")
	}

	databaseURL := strings.TrimSpace(getenv("ANCHOR_DATABASE_URL"))
	if databaseURL == "" {
		return builderConfig{}, fmt.Errorf("ANCHOR_DATABASE_URL wajib diatur secara eksplisit; tidak ada fallback ke DATABASE_URL")
	}

	return builderConfig{
		databaseURL:      databaseURL,
		target:           target,
		expectedDatabase: expectedDatabase,
		limit:            *limit,
		sort:             records.Sort(*sort),
		order:            records.Order(*order),
	}, nil
}

func describeTarget(databaseURL string) (string, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return "", fmt.Errorf("ANCHOR_DATABASE_URL tidak valid: %w", err)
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
