package bootstrap_test

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/bootstrap"
	"shield/control/internal/migrate"
)

func TestEnsureSystemSettingsInsertsWhenMissing(t *testing.T) {
	url := testDatabaseURL(t)
	ctx := context.Background()
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, "DELETE FROM system_settings WHERE id = 1"); err != nil {
		t.Fatalf("delete settings: %v", err)
	}

	if err := bootstrap.EnsureSystemSettings(ctx, pool); err != nil {
		t.Fatalf("ensure: %v", err)
	}

	var name string
	if err := pool.QueryRow(ctx, "SELECT product_name FROM system_settings WHERE id = 1").Scan(&name); err != nil {
		t.Fatalf("select: %v", err)
	}
	if name != "SDK" {
		t.Fatalf("product_name: %q", name)
	}

	if err := bootstrap.EnsureSystemSettings(ctx, pool); err != nil {
		t.Fatalf("ensure again: %v", err)
	}
}