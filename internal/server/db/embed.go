package db

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"
)

// MigrationsFS holds all embedded SQL migrations for kioskd.
//
//go:embed migrations/*.sql
var MigrationsFS embed.FS

func newProvider(sqlDB *sql.DB) (*goose.Provider, error) {
	sub, err := fs.Sub(MigrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("sub migrations fs: %w", err)
	}
	provider, err := goose.NewProvider(goose.DialectPostgres, sqlDB, sub)
	if err != nil {
		return nil, fmt.Errorf("create goose provider: %w", err)
	}
	return provider, nil
}

// MigrateUp applies all pending Postgres migrations.
func MigrateUp(ctx context.Context, sqlDB *sql.DB) error {
	provider, err := newProvider(sqlDB)
	if err != nil {
		return err
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("goose up: %w", err)
	}
	return nil
}

// MigrateDownTo rolls back Postgres migrations down to the target version.
func MigrateDownTo(ctx context.Context, sqlDB *sql.DB, version int64) error {
	provider, err := newProvider(sqlDB)
	if err != nil {
		return err
	}
	if _, err := provider.DownTo(ctx, version); err != nil {
		return fmt.Errorf("goose down to %d: %w", version, err)
	}
	return nil
}
