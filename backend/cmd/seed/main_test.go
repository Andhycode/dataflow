package main

import (
	"fmt"
	"reflect"
	"strings"
	"testing"
	"time"

	"dataflow/migrations"
)

func TestParseConfigRequiresExplicitSeedDatabaseURL(t *testing.T) {
	var accessed []string
	_, err := parseConfig(nil, func(key string) string {
		accessed = append(accessed, key)
		if key == "DATABASE_URL" {
			return "postgres://dev:pass@127.0.0.1:5432/dataflow_dev?sslmode=disable"
		}
		return ""
	})
	if err == nil {
		t.Fatal("parseConfig() error = nil, want error saat SEED_DATABASE_URL kosong")
	}
	if len(accessed) != 1 || accessed[0] != "SEED_DATABASE_URL" {
		t.Fatalf("environment yang dibaca = %v, want hanya SEED_DATABASE_URL", accessed)
	}
	if !strings.Contains(err.Error(), "SEED_DATABASE_URL") {
		t.Errorf("error = %q, want menyebut SEED_DATABASE_URL", err)
	}
}

func TestParseConfigDefaults(t *testing.T) {
	cfg, err := parseConfig(nil, envMap{
		"SEED_DATABASE_URL": "postgres://u:p@127.0.0.1:5432/dataflow_test?sslmode=disable",
	}.get)
	if err != nil {
		t.Fatalf("parseConfig() error = %v", err)
	}
	if cfg.records != defaultRecords {
		t.Errorf("records = %d, want %d", cfg.records, defaultRecords)
	}
	if cfg.batchSize != defaultBatchSize {
		t.Errorf("batchSize = %d, want %d", cfg.batchSize, defaultBatchSize)
	}
	if cfg.truncate {
		t.Error("truncate = true, want false")
	}
}

func TestParseConfigTruncateRequiresConfirmation(t *testing.T) {
	getenv := envMap{
		"SEED_DATABASE_URL": "postgres://u:p@127.0.0.1:5432/dataflow_test?sslmode=disable",
	}

	if _, err := parseConfig([]string{"--truncate"}, getenv.get); err == nil {
		t.Fatal("parseConfig(--truncate) error = nil, want error")
	}
	if _, err := parseConfig([]string{"--confirm-truncate"}, getenv.get); err == nil {
		t.Fatal("parseConfig(--confirm-truncate) error = nil, want error")
	}

	cfg, err := parseConfig([]string{"--truncate", "--confirm-truncate"}, getenv.get)
	if err != nil {
		t.Fatalf("parseConfig(both flags) error = %v", err)
	}
	if !cfg.truncate {
		t.Error("truncate = false, want true")
	}
}

func TestParseConfigRejectsInvalidValues(t *testing.T) {
	getenv := envMap{
		"SEED_DATABASE_URL": "postgres://u:p@127.0.0.1:5432/dataflow_test?sslmode=disable",
	}

	tests := []struct {
		name string
		args []string
	}{
		{name: "records nol", args: []string{"--records", "0"}},
		{name: "records negatif", args: []string{"--records", "-1"}},
		{name: "batch nol", args: []string{"--batch-size", "0"}},
		{name: "batch terlalu besar", args: []string{"--batch-size", fmt.Sprintf("%d", maxBatchSize+1)}},
		{name: "argumen posisi", args: []string{"extra"}},
		{name: "flag tidak dikenal", args: []string{"--tidak-ada"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseConfig(tt.args, getenv.get); err == nil {
				t.Fatal("parseConfig() error = nil, want error")
			}
		})
	}
}

func TestDescribeTargetHidesPassword(t *testing.T) {
	target, err := describeTarget("postgres://alice:s3cret@db.example:5432/dataflow_test?sslmode=disable")
	if err != nil {
		t.Fatalf("describeTarget() error = %v", err)
	}
	for _, want := range []string{"host=db.example", "port=5432", "database=dataflow_test", "user=alice"} {
		if !strings.Contains(target, want) {
			t.Errorf("target = %q, want memuat %q", target, want)
		}
	}
	if strings.Contains(target, "s3cret") {
		t.Errorf("target membocorkan password: %q", target)
	}
}

func TestGeneratorDeterministicAndBatchSizeIndependent(t *testing.T) {
	generateAll := func(batchSize int) []seedRecord {
		t.Helper()
		random := newRecordGenerator(generatorSeed)
		const total int64 = 257
		var records []seedRecord
		for int64(len(records)) < total {
			size := batchSize
			remaining := int(total - int64(len(records)))
			if size > remaining {
				size = remaining
			}
			batch, err := generateBatch(random, size)
			if err != nil {
				t.Fatalf("generateBatch(size=%d) error = %v", size, err)
			}
			records = append(records, batch...)
		}
		return records
	}

	batchesOne := generateAll(1)
	batchesSmall := generateAll(17)
	batchesLarge := generateAll(5000)
	batchesAgain := generateAll(17)

	if !reflect.DeepEqual(batchesOne, batchesSmall) {
		t.Error("data berbeda antara batch size 1 dan 17")
	}
	if !reflect.DeepEqual(batchesSmall, batchesLarge) {
		t.Error("data berbeda antara batch size 17 dan 5000")
	}
	if !reflect.DeepEqual(batchesSmall, batchesAgain) {
		t.Error("data tidak deterministik pada seed dan batch size yang sama")
	}
}

func TestGeneratedRecordsMatchMigrationSchema(t *testing.T) {
	schemaBytes, err := migrations.FS.ReadFile("001_init.sql")
	if err != nil {
		t.Fatalf("baca 001_init.sql: %v", err)
	}
	schemaSQL := string(schemaBytes)

	for _, want := range []string{
		"VARCHAR(32)", "VARCHAR(160)", "VARCHAR(16)", "NUMERIC(14,2)",
		"btrim(name) <> ''", "amount >= 0",
	} {
		if !strings.Contains(schemaSQL, want) {
			t.Errorf("001_init.sql tidak memuat %q", want)
		}
	}
	for _, category := range recordCategories {
		if !strings.Contains(schemaSQL, "'"+category+"'") {
			t.Errorf("category %q tidak ada di 001_init.sql", category)
		}
	}
	for _, status := range recordStatuses {
		if !strings.Contains(schemaSQL, "'"+status+"'") {
			t.Errorf("status %q tidak ada di 001_init.sql", status)
		}
	}

	const sampleSize = 10_000
	random := newRecordGenerator(generatorSeed)
	records, err := generateBatch(random, sampleSize)
	if err != nil {
		t.Fatalf("generateBatch() error = %v", err)
	}

	seenCodes := make(map[string]bool, sampleSize)
	categoryCounts := make(map[string]int)
	statusCounts := make(map[string]int)

	for i, record := range records {
		if err := validateRecord(record); err != nil {
			t.Fatalf("record %d tidak valid: %v", i+1, err)
		}
		if wantCode := fmt.Sprintf("REC-%07d", i+1); record.Code != wantCode {
			t.Fatalf("record %d code = %q, want %q", i+1, record.Code, wantCode)
		}
		if seenCodes[record.Code] {
			t.Fatalf("code duplikat: %q", record.Code)
		}
		seenCodes[record.Code] = true

		if record.AmountCents < minAmountCents || record.AmountCents > maxAmountCents {
			t.Errorf("record %d amount = %d sen, di luar rentang generator", i+1, record.AmountCents)
		}
		if record.CreatedAt.Before(createdAtBase) || record.CreatedAt.After(createdAtMax) {
			t.Errorf("record %d created_at = %v, di luar rentang", i+1, record.CreatedAt)
		}
		categoryCounts[record.Category]++
		statusCounts[record.Status]++
	}

	for _, category := range recordCategories {
		if want := sampleSize / len(recordCategories); categoryCounts[category] != want {
			t.Errorf("category %s = %d, want %d", category, categoryCounts[category], want)
		}
	}
	for status, want := range map[string]int{
		statusActive:   6000,
		statusInactive: 3000,
		statusPending:  1000,
	} {
		if statusCounts[status] != want {
			t.Errorf("status %s = %d, want %d", status, statusCounts[status], want)
		}
	}
}

func TestValidateRecordRejectsInvalidData(t *testing.T) {
	base := newRecordGenerator(generatorSeed).next()

	tests := []struct {
		name   string
		mutate func(*seedRecord)
	}{
		{name: "code kosong", mutate: func(r *seedRecord) { r.Code = "" }},
		{name: "code terlalu panjang", mutate: func(r *seedRecord) { r.Code = strings.Repeat("x", 33) }},
		{name: "name kosong", mutate: func(r *seedRecord) { r.Name = "" }},
		{name: "name hanya spasi", mutate: func(r *seedRecord) { r.Name = "   " }},
		{name: "name terlalu panjang", mutate: func(r *seedRecord) { r.Name = strings.Repeat("a", 161) }},
		{name: "category tidak valid", mutate: func(r *seedRecord) { r.Category = "unknown" }},
		{name: "status tidak valid", mutate: func(r *seedRecord) { r.Status = "archived" }},
		{name: "amount negatif", mutate: func(r *seedRecord) { r.AmountCents = -1 }},
		{name: "amount melebihi NUMERIC(14,2)", mutate: func(r *seedRecord) { r.AmountCents = maxNumeric14_2Cents + 1 }},
		{name: "created_at kosong", mutate: func(r *seedRecord) { r.CreatedAt = time.Time{} }},
		{name: "created_at terlalu awal", mutate: func(r *seedRecord) { r.CreatedAt = createdAtBase.Add(-time.Second) }},
		{name: "created_at terlalu akhir", mutate: func(r *seedRecord) { r.CreatedAt = createdAtMax.Add(time.Second) }},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			record := base
			tt.mutate(&record)
			if err := validateRecord(record); err == nil {
				t.Fatal("validateRecord() error = nil, want error")
			}
		})
	}
}

type envMap map[string]string

func (m envMap) get(key string) string {
	return m[key]
}
