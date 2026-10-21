package migrate_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5"
	"shield/control/internal/migrate"
)

func TestRequireAppliedAfterMigrate(t *testing.T) {
	url := testDatabaseURL(t)
	ctx := context.Background()
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)
	if err := migrate.RequireApplied(ctx, conn); err != nil {
		t.Fatalf("require applied: %v", err)
	}
}

func TestRequireAppliedRejectsMissingRow(t *testing.T) {
	url := testDatabaseURL(t)
	ctx := context.Background()
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, "DELETE FROM schema_migrations"); err != nil {
		t.Fatalf("delete versions: %v", err)
	}
	if err := migrate.RequireApplied(ctx, conn); err == nil {
		t.Fatal("expected error when schema_migrations is empty")
	}
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("restore migrate: %v", err)
	}
}

func TestRequireAppliedRejectsExtraVersion(t *testing.T) {
	url := testDatabaseURL(t)
	ctx := context.Background()
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	conn, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer conn.Close(ctx)

	if _, err := conn.Exec(ctx, "INSERT INTO schema_migrations (version) VALUES (2)"); err != nil {
		t.Fatalf("insert version: %v", err)
	}
	if err := migrate.RequireApplied(ctx, conn); err == nil {
		t.Fatal("expected error when schema_migrations has extra row")
	}
	if _, err := conn.Exec(ctx, "DELETE FROM schema_migrations WHERE version = 2"); err != nil {
		t.Fatalf("cleanup version: %v", err)
	}
}
