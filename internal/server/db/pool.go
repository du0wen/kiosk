package db

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

// OpenPool connects a pgxpool.Pool to PostgreSQL and optionally runs embedded goose migrations.
func OpenPool(ctx context.Context, databaseURL string, runMigrations bool) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pgx pool: %w", err)
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	if runMigrations {
		sqlDB := stdlib.OpenDBFromPool(pool)
		defer sqlDB.Close()
		if err := MigrateUp(ctx, sqlDB); err != nil {
			pool.Close()
			return nil, err
		}
	}
	return pool, nil
}

// TestConnection verifies PostgreSQL connectivity for a candidate URL.
func TestConnection(ctx context.Context, databaseURL string) error {
	sqlDB, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return err
	}
	defer sqlDB.Close()
	return sqlDB.PingContext(ctx)
}
