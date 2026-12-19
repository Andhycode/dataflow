package database

import (
	"context"
	"testing"
	"testing/fstest"
	"time"
)

func TestMigrationFiles(t *testing.T) {
	fsys := fstest.MapFS{
		"002_indexes.sql": {Data: []byte("SELECT 2;")},
		"001_init.sql":    {Data: []byte("SELECT 1;")},
		"README.md":       {Data: []byte("bukan migrasi")},
		"notes.txt":       {Data: []byte("diabaikan")},
	}

	files, err := migrationFiles(fsys)
	if err != nil {
		t.Fatalf("migrationFiles() error = %v", err)
	}
	if len(files) != 2 {
		t.Fatalf("len(files) = %d, want 2: %v", len(files), files)
	}
	if files[0] != "001_init.sql" || files[1] != "002_indexes.sql" {
		t.Errorf("files = %v, want urutan [001_init.sql 002_indexes.sql]", files)
	}
}

func TestMigrationFilesRejectsInvalidNames(t *testing.T) {
	invalidNames := []string{
		"1_init.sql",
		"01_init.sql",
		"0001_init.sql",
		"001-init.sql",
		"001_.sql",
		"abc_init.sql",
	}

	for _, name := range invalidNames {
		t.Run(name, func(t *testing.T) {
			fsys := fstest.MapFS{name: {Data: []byte("SELECT 1;")}}
			if _, err := migrationFiles(fsys); err == nil {
				t.Errorf("migrationFiles() error = nil, want error untuk nama %q", name)
			}
		})
	}
}

func TestNewPoolInvalidURL(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	if _, err := NewPool(ctx, "bukan-url-postgres", 5, 1); err == nil {
		t.Fatal("NewPool() error = nil, want error untuk URL tidak valid")
	}
}

func TestNewPoolRejectsExcessiveConns(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()

	validURL := "postgres://u:p@127.0.0.1:5432/db?sslmode=disable"
	if _, err := NewPool(ctx, validURL, 6, 1); err == nil {
		t.Fatal("NewPool() error = nil, want error untuk MaxConns > 5")
	}
	if _, err := NewPool(ctx, validURL, 2, 3); err == nil {
		t.Fatal("NewPool() error = nil, want error untuk MinConns > MaxConns")
	}
}
