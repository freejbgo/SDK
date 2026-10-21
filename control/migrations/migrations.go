package migrations

import "embed"

// SQL files for control migrate.
//
//go:embed *.sql
var Files embed.FS
