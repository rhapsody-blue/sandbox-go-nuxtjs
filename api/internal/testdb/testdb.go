// Package testdb gives integration tests a migrated, empty PostgreSQL
// database (TEST_DATABASE_URL, the postgres-test Compose service).
//
// Tests that use it share one database, so `go test` must run packages one at
// a time (`-p 1`, as the Compose test service does).
package testdb

import (
	"context"
	"database/sql"
	"io/fs"
	"os"
	"sync"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver for goose
	"github.com/pressly/goose/v3"

	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/db"
)

var migrate = sync.OnceValue(func() error {
	sqlDB, err := sql.Open("pgx", os.Getenv("TEST_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer func() { _ = sqlDB.Close() }()
	migrations, err := fs.Sub(db.Migrations, "migrations")
	if err != nil {
		return err
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations)
	if err != nil {
		return err
	}
	_, err = provider.Up(context.Background())
	return err
})

// New returns a pool on the test database with every table emptied. It skips
// the test when TEST_DATABASE_URL is not set (e.g. `make check` with --no-deps).
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL is not set; run `docker compose --profile test run --rm test`")
	}
	if err := migrate(); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("connect test database: %v", err)
	}
	t.Cleanup(pool.Close)
	if _, err := pool.Exec(ctx, "TRUNCATE tasks"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	return pool
}
