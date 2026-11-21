// Package testdb sets up the database for tests that need a real
// PostgreSQL. Those tests are skipped unless TEST_DATABASE_URL is set,
// so `go test ./...` works without Docker running.
package testdb

import (
	"context"
	"fmt"
	"os"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"storyteller/internal/db"
)

// Setup connects db.DB to TEST_DATABASE_URL and applies the migrations.
// It skips the test if the variable isn't set.
func Setup(t *testing.T) {
	t.Helper()
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping database test")
	}
	if err := db.Connect(url); err != nil {
		t.Fatalf("connect to test database: %v", err)
	}
	t.Cleanup(func() {
		db.DB.Close()
		db.DB = nil
	})
	if err := db.Migrate(context.Background(), db.DB); err != nil {
		t.Fatalf("migrate test database: %v", err)
	}
}

var counter atomic.Int64

// UniqueName returns a username no other test run will use. Tests don't
// wipe the table, because packages run in parallel against the same DB.
func UniqueName(prefix string) string {
	return fmt.Sprintf("%s_%d_%d", prefix, time.Now().UnixNano(), counter.Add(1))
}

// UniqueUsername is like UniqueName, but short enough (at most 20
// characters) to pass the signup rules, e.g. "u_dc8kq1z2w0ab_3".
func UniqueUsername() string {
	return "u_" + strconv.FormatInt(time.Now().UnixNano(), 36) + "_" + strconv.FormatInt(counter.Add(1), 36)
}
