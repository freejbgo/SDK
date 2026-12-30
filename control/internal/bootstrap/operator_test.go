package bootstrap_test

import (
	"context"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/bootstrap"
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

func TestEnsureOperatorCreatesFirstOperator(t *testing.T) {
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

	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate users: %v", err)
	}

	t.Setenv("OPERATOR_EMAIL", "op@example.com")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	t.Setenv("OPERATOR_PASSWORD", "op-secret-91")

	if err := bootstrap.EnsureOperator(ctx, pool); err != nil {
		t.Fatalf("ensure operator: %v", err)
	}

	var role, hash string
	err = pool.QueryRow(ctx, "SELECT role, password_hash FROM users WHERE email = $1", "op@example.com").Scan(&role, &hash)
	if err != nil {
		t.Fatalf("query user: %v", err)
	}
	if role != "operator" {
		t.Fatalf("role: %q", role)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=2,p=2$") {
		t.Fatalf("password_hash prefix unexpected: %q", hash)
	}
}

func TestEnsureOperatorEmailLowercase(t *testing.T) {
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

	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate users: %v", err)
	}

	t.Setenv("OPERATOR_EMAIL", "Op@Example.com")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	t.Setenv("OPERATOR_PASSWORD", "op-secret-91")

	if err := bootstrap.EnsureOperator(ctx, pool); err != nil {
		t.Fatalf("ensure operator: %v", err)
	}

	var email string
	if err := pool.QueryRow(ctx, "SELECT email FROM users").Scan(&email); err != nil {
		t.Fatalf("query email: %v", err)
	}
	if email != "op@example.com" {
		t.Fatalf("email: %q", email)
	}
}

func TestEnsureOperatorEmailTrimsWhitespace(t *testing.T) {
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

	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate users: %v", err)
	}

	t.Setenv("OPERATOR_EMAIL", " op@example.com ")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	t.Setenv("OPERATOR_PASSWORD", "op-secret-91")

	if err := bootstrap.EnsureOperator(ctx, pool); err != nil {
		t.Fatalf("ensure operator: %v", err)
	}

	var email string
	if err := pool.QueryRow(ctx, "SELECT email FROM users").Scan(&email); err != nil {
		t.Fatalf("query email: %v", err)
	}
	if email != "op@example.com" {
		t.Fatalf("email: %q", email)
	}
}

func TestEnsureOperatorRejectsMissingEnvWhenUsersEmpty(t *testing.T) {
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

	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate users: %v", err)
	}

	os.Unsetenv("OPERATOR_EMAIL")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	os.Unsetenv("OPERATOR_PASSWORD")

	if err := bootstrap.EnsureOperator(ctx, pool); err == nil {
		t.Fatal("expected error when operator env is missing")
	}

	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != 0 {
		t.Fatalf("expected no users, got %d", count)
	}
}

func TestEnsureOperatorRejectsShortPassword(t *testing.T) {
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

	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate users: %v", err)
	}

	t.Setenv("OPERATOR_EMAIL", "op@example.com")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	t.Setenv("OPERATOR_PASSWORD", "1234567")

	if err := bootstrap.EnsureOperator(ctx, pool); err == nil {
		t.Fatal("expected error for 7-byte password")
	}
	assertUserCount(ctx, pool, t, 0)
}

func TestEnsureOperatorRejectsLongPassword(t *testing.T) {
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

	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate users: %v", err)
	}

	t.Setenv("OPERATOR_EMAIL", "op@example.com")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	t.Setenv("OPERATOR_PASSWORD", strings.Repeat("a", 73))

	if err := bootstrap.EnsureOperator(ctx, pool); err == nil {
		t.Fatal("expected error for 73-byte password")
	}
	assertUserCount(ctx, pool, t, 0)
}

func TestEnsureOperatorSkipsWhenUsersExist(t *testing.T) {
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

	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate users: %v", err)
	}

	t.Setenv("OPERATOR_EMAIL", "op@example.com")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	t.Setenv("OPERATOR_PASSWORD", "op-secret-91")
	if err := bootstrap.EnsureOperator(ctx, pool); err != nil {
		t.Fatalf("first ensure: %v", err)
	}

	t.Setenv("OPERATOR_EMAIL", "other@example.com")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	t.Setenv("OPERATOR_PASSWORD", "other-secret-99")
	if err := bootstrap.EnsureOperator(ctx, pool); err != nil {
		t.Fatalf("second ensure: %v", err)
	}

	assertUserCount(ctx, pool, t, 1)
	var email string
	if err := pool.QueryRow(ctx, "SELECT email FROM users").Scan(&email); err != nil {
		t.Fatalf("query email: %v", err)
	}
	if email != "op@example.com" {
		t.Fatalf("email: %q", email)
	}
}

func assertUserCount(ctx context.Context, pool *pgxpool.Pool, t *testing.T, want int) {
	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM users").Scan(&count); err != nil {
		t.Fatalf("count users: %v", err)
	}
	if count != want {
		t.Fatalf("expected %d users, got %d", want, count)
	}
}
