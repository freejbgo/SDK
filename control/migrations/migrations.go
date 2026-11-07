package migrations

import "embed"

// Files holds embedded SQL migration files for control.
//
//go:embed *.sql
var Files embed.FS
