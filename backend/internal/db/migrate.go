package db

import (
	"context"
	"embed"
	"fmt"
	"io/fs"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
	"github.com/pressly/goose/v3/lock"
)

// The migration files are compiled into the binary, so the backend
// doesn't need the .sql files next to it at runtime.
//
//go:embed migrations/*.sql
var embeddedMigrations embed.FS

// Migrate applies every migration in migrations/ that hasn't run yet.
// goose records applied versions in the goose_db_version table, so
// calling this on every startup is safe.
func Migrate(ctx context.Context, pool *pgxpool.Pool) error {
	migrations, err := fs.Sub(embeddedMigrations, "migrations")
	if err != nil {
		return fmt.Errorf("open embedded migrations: %w", err)
	}

	// goose works with database/sql, so wrap the pgx pool in a *sql.DB.
	// Closing it does not close the pool.
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	// A Postgres advisory lock makes concurrent callers (two backend
	// instances starting together, or test packages running in parallel)
	// wait for each other instead of racing to apply the same migration.
	locker, err := lock.NewPostgresSessionLocker()
	if err != nil {
		return fmt.Errorf("create migration lock: %w", err)
	}

	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, migrations,
		goose.WithSessionLocker(locker))
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}

	results, err := provider.Up(ctx)
	if err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	for _, r := range results {
		log.Printf("applied migration %s (%s)", r.Source.Path, r.Duration)
	}
	return nil
}
