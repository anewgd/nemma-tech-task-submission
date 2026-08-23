// Package migrations provides the embedded SQL migration files.
package migrations

import "embed"

// FS contains all *.up.sql migration files.
//
//go:embed *.up.sql
var FS embed.FS
