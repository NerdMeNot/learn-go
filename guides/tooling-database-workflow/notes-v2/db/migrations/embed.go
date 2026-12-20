// Package migrations holds the SQL migrations, embedded so the binary can migrate
// its own database.
package migrations

import "embed"

// FS holds every migration file in this directory.
//
//go:embed *.sql
var FS embed.FS
