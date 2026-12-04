package db_test

import (
	"context"
	"database/sql"
	"io/fs"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/du0wen/kiosk/internal/server/db"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

var expectedTables = []string{
	"users",
	"organizations",
	"user_identities",
	"sessions",
	"oidc_auth_codes",
	"oidc_access_tokens",
	"org_members",
	"org_invitations",
	"api_tokens",
	"storage_profiles",
	"page_content",
	"storage_migrations",
	"storage_migration_failures",
	"pages",
	"page_versions",
	"org_settings",
	"org_templates",
	"org_template_versions",
	"org_audit_logs",
	"abuse_reports",
}

func TestEmbeddedMigrationsParse(t *testing.T) {
	sub, err := fs.Sub(db.MigrationsFS, "migrations")
	if err != nil {
		t.Fatalf("fs.Sub(migrations) failed: %v", err)
	}

	raw, err := fs.ReadFile(sub, "00001_initial_schema.sql")
	if err != nil {
		t.Fatalf("read 00001_initial_schema.sql failed: %v", err)
	}
	sqlText := string(raw)
	if !strings.Contains(sqlText, "-- +goose Up") || !strings.Contains(sqlText, "-- +goose Down") {
		t.Fatal("00001_initial_schema.sql must contain both -- +goose Up and -- +goose Down")
	}

	for _, tbl := range expectedTables {
		if !strings.Contains(sqlText, "CREATE TABLE "+tbl) {
			t.Errorf("missing CREATE TABLE %s in 00001_initial_schema.sql", tbl)
		}
		if !strings.Contains(sqlText, "DROP TABLE IF EXISTS "+tbl) {
			t.Errorf("missing DROP TABLE IF EXISTS %s in 00001_initial_schema.sql", tbl)
		}
	}

	goose.SetBaseFS(db.MigrationsFS)
	defer goose.SetBaseFS(nil)
	sources, err := goose.CollectMigrations("migrations", 0, goose.MaxVersion)
	if err != nil {
		t.Fatalf("goose.CollectMigrations failed: %v", err)
	}
	if len(sources) < 3 {
		t.Fatalf("expected at least 3 goose migrations, got %d", len(sources))
	}

	raw003, err := fs.ReadFile(sub, "00003_org_member_disabled.sql")
	if err != nil {
		t.Fatalf("read 00003_org_member_disabled.sql failed: %v", err)
	}
	sql003 := string(raw003)
	if !strings.Contains(sql003, "-- +goose Up") || !strings.Contains(sql003, "-- +goose Down") {
		t.Fatal("00003_org_member_disabled.sql must contain both -- +goose Up and -- +goose Down")
	}
	if !strings.Contains(sql003, "org_members") || !strings.Contains(sql003, "disabled_at") {
		t.Fatal("00003_org_member_disabled.sql must alter org_members with disabled_at")
	}
}

func TestMigrationsUpDownIdempotent(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set; skipping live Postgres migration test")
	}

	adminDB, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatalf("sql.Open failed: %v", err)
	}
	defer adminDB.Close()

	ctx := context.Background()
	if err := adminDB.PingContext(ctx); err != nil {
		t.Fatalf("postgres ping failed: %v", err)
	}
	if _, err := adminDB.ExecContext(ctx, `DROP SCHEMA IF EXISTS kiosk_mig_test CASCADE; CREATE SCHEMA kiosk_mig_test`); err != nil {
		t.Fatalf("create isolated test schema failed: %v", err)
	}
	t.Cleanup(func() {
		_, _ = adminDB.ExecContext(context.Background(), `DROP SCHEMA IF EXISTS kiosk_mig_test CASCADE`)
	})

	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatalf("parse TEST_DATABASE_URL failed: %v", err)
	}
	q := u.Query()
	q.Set("search_path", "kiosk_mig_test")
	u.RawQuery = q.Encode()

	sqlDB, err := sql.Open("pgx", u.String())
	if err != nil {
		t.Fatalf("sql.Open isolated schema failed: %v", err)
	}
	defer sqlDB.Close()
	sqlDB.SetMaxOpenConns(1)

	// Clean slate
	if err := db.MigrateDownTo(ctx, sqlDB, 0); err != nil {
		t.Fatalf("initial MigrateDownTo(0) failed: %v", err)
	}

	if err := db.MigrateUp(ctx, sqlDB); err != nil {
		t.Fatalf("MigrateUp failed: %v", err)
	}

	for _, tbl := range expectedTables {
		var exists bool
		err := sqlDB.QueryRowContext(
			ctx,
			`SELECT EXISTS (
				SELECT 1 FROM information_schema.tables
				WHERE table_schema = 'kiosk_mig_test' AND table_name = $1
			)`,
			tbl,
		).Scan(&exists)
		if err != nil {
			t.Fatalf("check table %s failed: %v", tbl, err)
		}
		if !exists {
			t.Errorf("expected table %s to exist after MigrateUp", tbl)
		}
	}

	// Verify key constraints
	const orgID = "01936c00-0000-7000-8000-000000000001"
	const profID1 = "01936c00-0000-7000-8000-000000000002"
	const profID2 = "01936c00-0000-7000-8000-000000000003"

	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO organizations (id, name, slug) VALUES ($1, 'Acme', 'acme')`, orgID); err != nil {
		t.Fatalf("insert organization failed: %v", err)
	}

	// org_settings watermark_opacity CHECK (4..25)
	if _, err := sqlDB.ExecContext(ctx, `INSERT INTO org_settings (organization_id, watermark_opacity) VALUES ($1, 99)`, orgID); err == nil {
		t.Error("expected org_settings.watermark_opacity=99 to fail CHECK constraint")
	}

	// storage_profiles single default partial unique index
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO storage_profiles (id, name, provider, config, credentials_ciphertext, credentials_iv, credentials_tag, is_default)
		VALUES ($1, 'local-1', 'filesystem', '{}', 'c', 'i', 't', true)
	`, profID1); err != nil {
		t.Fatalf("insert storage_profile 1 failed: %v", err)
	}
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO storage_profiles (id, name, provider, config, credentials_ciphertext, credentials_iv, credentials_tag, is_default)
		VALUES ($1, 'local-2', 'filesystem', '{}', 'c', 'i', 't', true)
	`, profID2); err == nil {
		t.Error("expected second default storage_profile to fail partial unique index")
	}

	// page_content hash CHECK
	if _, err := sqlDB.ExecContext(ctx, `
		INSERT INTO page_content (id, organization_id, storage_profile_id, object_key, content_hash, size_bytes)
		VALUES ('01936c00-0000-7000-8000-000000000004', $1, $2, 'k', 'not-a-sha256', 100)
	`, orgID, profID1); err == nil {
		t.Error("expected invalid page_content.content_hash to fail CHECK constraint")
	}

	// Down to 0 and verify all tables removed
	if err := db.MigrateDownTo(ctx, sqlDB, 0); err != nil {
		t.Fatalf("MigrateDownTo(0) failed: %v", err)
	}
	for _, tbl := range expectedTables {
		var exists bool
		err := sqlDB.QueryRowContext(
			ctx,
			`SELECT EXISTS (
				SELECT 1 FROM information_schema.tables
				WHERE table_schema = 'kiosk_mig_test' AND table_name = $1
			)`,
			tbl,
		).Scan(&exists)
		if err != nil {
			t.Fatalf("check table %s after down failed: %v", tbl, err)
		}
		if exists {
			t.Errorf("expected table %s to be dropped after MigrateDownTo(0)", tbl)
		}
	}

	// Up again to prove idempotency
	if err := db.MigrateUp(ctx, sqlDB); err != nil {
		t.Fatalf("second MigrateUp failed: %v", err)
	}
}
