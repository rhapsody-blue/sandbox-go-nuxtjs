// Command seed inserts the sample tasks into DATABASE_URL. It is idempotent:
// tasks whose title already exists are skipped.
package main

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/rhapsody-blue/sandbox-go-nuxtjs/api/internal/config"
)

// The same sample tasks as the other sandboxes. They are inserted one second
// apart in this order, so the newest-first list shows them reversed.
var samples = []struct {
	title       string
	description *string
	status      string
}{
	{"Set up CI pipeline", nil, "DONE"},
	{"Review pull requests", ptr("Check the open PRs before the weekly sync."), "TODO"},
	{"Prepare project proposal", ptr("Outline goals, scope, and timeline."), "IN_PROGRESS"},
}

func ptr(s string) *string { return &s }

func main() {
	if err := run(context.Background()); err != nil {
		slog.Error("seed failed", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if cfg.DatabaseURL == "" {
		return errors.New("DATABASE_URL is required")
	}
	conn, err := pgx.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close(ctx) }()

	base := time.Now().UTC().Add(-time.Duration(len(samples)) * time.Second)
	inserted := 0
	for i, sample := range samples {
		createdAt := base.Add(time.Duration(i) * time.Second)
		tag, err := conn.Exec(ctx, `
			INSERT INTO tasks (title, description, status, created_at, updated_at)
			SELECT $1, $2, $3, $4, $4
			WHERE NOT EXISTS (SELECT 1 FROM tasks WHERE title = $1)`,
			sample.title, sample.description, sample.status, createdAt)
		if err != nil {
			return fmt.Errorf("insert %q: %w", sample.title, err)
		}
		inserted += int(tag.RowsAffected())
	}
	fmt.Printf("Seeded %d of %d sample tasks.\n", inserted, len(samples))
	return nil
}
