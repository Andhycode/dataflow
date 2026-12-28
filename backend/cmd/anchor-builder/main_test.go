package main

import (
	"strings"
	"testing"

	"dataflow/internal/records"
)

func TestParseConfigRequiresExplicitAnchorDatabaseURL(t *testing.T) {
	var accessed []string
	_, err := parseConfig([]string{"--database", "benchmark"}, func(key string) string {
		accessed = append(accessed, key)
		if key == "DATABASE_URL" {
			return "postgres://dev:pass@127.0.0.1:5432/dataflow_dev?sslmode=disable"
		}
		return ""
	})
	if err == nil {
		t.Fatal("parseConfig() error = nil, want error saat ANCHOR_DATABASE_URL kosong")
	}
	if len(accessed) != 1 || accessed[0] != "ANCHOR_DATABASE_URL" {
		t.Fatalf("environment yang dibaca = %v, want hanya ANCHOR_DATABASE_URL", accessed)
	}
	if !strings.Contains(err.Error(), "ANCHOR_DATABASE_URL") {
		t.Errorf("error = %q, want menyebut ANCHOR_DATABASE_URL", err)
	}
}

func TestParseConfigValidBenchmarkDefaults(t *testing.T) {
	cfg, err := parseConfig([]string{"--database", "benchmark"}, envMap{
		"ANCHOR_DATABASE_URL": "postgres://u:p@127.0.0.1:5432/dataflow_benchmark?sslmode=disable",
	}.get)
	if err != nil {
		t.Fatalf("parseConfig() error = %v", err)
	}
	if cfg.target != "benchmark" || cfg.expectedDatabase != "dataflow_benchmark" {
		t.Errorf("target = %q/%q", cfg.target, cfg.expectedDatabase)
	}
	if cfg.limit != records.DefaultLimit {
		t.Errorf("limit = %d, want %d", cfg.limit, records.DefaultLimit)
	}
	if cfg.sort != records.SortCreatedAt || cfg.order != records.OrderDesc {
		t.Errorf("sort/order = %q/%q, want created_at/desc", cfg.sort, cfg.order)
	}
}

func TestParseConfigRejectsUnsupportedScopeAndTarget(t *testing.T) {
	getenv := envMap{
		"ANCHOR_DATABASE_URL": "postgres://u:p@127.0.0.1:5432/dataflow_benchmark?sslmode=disable",
	}.get

	tests := []struct {
		name string
		args []string
	}{
		{name: "database kosong", args: nil},
		{name: "database dev ditolak", args: []string{"--database", "dataflow_dev"}},
		{name: "database salah", args: []string{"--database", "development"}},
		{name: "limit selain 20", args: []string{"--database", "benchmark", "--limit", "10"}},
		{name: "sort amount belum didukung", args: []string{"--database", "benchmark", "--sort", "amount"}},
		{name: "order asc belum didukung", args: []string{"--database", "benchmark", "--order", "asc"}},
		{name: "argumen posisi", args: []string{"--database", "benchmark", "extra"}},
		{name: "flag tidak dikenal", args: []string{"--database", "benchmark", "--tidak-ada"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := parseConfig(tt.args, getenv); err == nil {
				t.Fatal("parseConfig() error = nil, want error")
			}
		})
	}
}

func TestParseConfigAllowsTestTarget(t *testing.T) {
	cfg, err := parseConfig([]string{"--database", "test"}, envMap{
		"ANCHOR_DATABASE_URL": "postgres://u:p@127.0.0.1:5432/dataflow_test?sslmode=disable",
	}.get)
	if err != nil {
		t.Fatalf("parseConfig() error = %v", err)
	}
	if cfg.expectedDatabase != "dataflow_test" {
		t.Errorf("expectedDatabase = %q, want dataflow_test", cfg.expectedDatabase)
	}
}

func TestDescribeTargetHidesPassword(t *testing.T) {
	target, err := describeTarget("postgres://alice:s3cret@db.example:5432/dataflow_benchmark?sslmode=disable")
	if err != nil {
		t.Fatalf("describeTarget() error = %v", err)
	}
	for _, want := range []string{"host=db.example", "port=5432", "database=dataflow_benchmark", "user=alice"} {
		if !strings.Contains(target, want) {
			t.Errorf("target = %q, want memuat %q", target, want)
		}
	}
	if strings.Contains(target, "s3cret") {
		t.Errorf("target membocorkan password: %q", target)
	}
}

type envMap map[string]string

func (m envMap) get(key string) string {
	return m[key]
}
