package dbtest

import (
	"context"
	"database/sql"
	"os"
	"testing"
	"time"

	"price-track-backend/internal/db"
)

// Open returns a migrated database for integration tests. Tests are
// skipped unless TEST_DATABASE_URL is set (CI and `make test` set it).
func Open(t testing.TB) *sql.DB {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping integration test")
	}
	ctx := context.Background()
	conn, err := db.Open(ctx, url, 10*time.Second)
	if err != nil {
		t.Fatalf("open test database: %v", err)
	}
	if err := db.Migrate(ctx, conn); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
	t.Cleanup(func() { conn.Close() })
	return conn
}
