package migrations

import "embed"

// FS berisi seluruh file migrasi SQL di direktori ini.
//
//go:embed *.sql
var FS embed.FS
