package integration_test

import (
	"context"
	"crypto/rand"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func database(t *testing.T, projectWorkspaces string) (*pgxpool.Pool, *goose.Provider) {
	t.Helper()

	dsn := os.Getenv("ROLES_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("set ROLES_TEST_DATABASE_URL to run PostgreSQL integration tests")
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}

	schema := pgx.Identifier{"roles_test_" + rand.Text()}.Sanitize()
	cfg.ConnConfig.RuntimeParams["search_path"] = schema

	if projectWorkspaces != "" {
		cfg.ConnConfig.RuntimeParams["roles.project_workspaces"] = projectWorkspaces
	}

	cfg.ConnConfig.RuntimeParams["statement_timeout"] = "15000"

	db, err := pgxpool.NewWithConfig(t.Context(), cfg)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(db.Close)

	if _, err := db.Exec(t.Context(), "CREATE SCHEMA "+schema); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 10*time.Second)
		defer cancel()

		if _, err := db.Exec(ctx, "DROP SCHEMA "+schema+" CASCADE"); err != nil {
			t.Error(err)
		}
	})

	sqlDB := stdlib.OpenDBFromPool(db)

	t.Cleanup(func() {
		if err := sqlDB.Close(); err != nil {
			t.Error(err)
		}
	})

	migrations, err := goose.NewProvider(goose.DialectPostgres, sqlDB, os.DirFS("../../migrations/postgresql/master"))
	if err != nil {
		t.Fatal(err)
	}

	return db, migrations
}

func checkCount(t *testing.T, db *pgxpool.Pool, want int, query string, args ...any) {
	t.Helper()

	var got int
	if err := db.QueryRow(t.Context(), query, args...).Scan(&got); err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Fatalf("%s %v: got %d, want %d", query, args, got, want)
	}
}
