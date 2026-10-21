package migrate_test

import (
	"context"
	"os"
	"testing"

	"shield/control/internal/migrate"
)

func testDatabaseURL(t *testing.T) string {
	url := os.Getenv("CONTROL_TEST_DATABASE_URL")
	if url == "" {
		url = os.Getenv("DATABASE_URL")
	}
	if url == "" {
		t.Skip("CONTROL_TEST_DATABASE_URL or DATABASE_URL not set")
	}
	return url
}

func TestMigrateTwice(t *testing.T) {
	url := testDatabaseURL(t)
	ctx := context.Background()
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("first migrate: %v", err)
	}
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
}
