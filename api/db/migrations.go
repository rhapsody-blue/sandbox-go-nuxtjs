// Package db embeds the SQL migrations so tests can apply them with goose.
package db

import "embed"

// Migrations holds the goose migrations in migrations/.
//
//go:embed migrations/*.sql
var Migrations embed.FS
