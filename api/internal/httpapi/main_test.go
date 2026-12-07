package httpapi

import (
	"io"
	"log/slog"
	"os"
	"testing"
)

// TestMain silences request and error logs; tests assert on responses.
func TestMain(m *testing.M) {
	slog.SetDefault(slog.New(slog.NewTextHandler(io.Discard, nil)))
	os.Exit(m.Run())
}
