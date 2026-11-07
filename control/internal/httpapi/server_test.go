package httpapi_test

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/httpapi"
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

func TestHealthzOKWithUnsetHTTPAddr(t *testing.T) {
	os.Unsetenv("HTTP_ADDR")
	testHealthzOK(t)
}

func TestHealthzOKWithEmptyHTTPAddr(t *testing.T) {
	t.Setenv("HTTP_ADDR", "")
	testHealthzOK(t)
}

func TestHealthzOKWhenRedisUnreachable(t *testing.T) {
	t.Setenv("REDIS_URL", "redis://127.0.0.1:1")
	testHealthzOK(t)
}

func TestHealthzOK(t *testing.T) {
	testHealthzOK(t)
}

func testHealthzOK(t *testing.T) {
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

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	resp, err := controlTestHTTPClient.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/plain" {
		t.Fatalf("content-type: %q", ct)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if !bytes.Equal(body, []byte("ok")) {
		t.Fatalf("body: %q", body)
	}
}

func TestHealthzUnavailable(t *testing.T) {
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, "postgres://127.0.0.1:1/shield?connect_timeout=1")
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	resp, err := controlTestHTTPClient.Get(srv.URL + "/healthz")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	if ct := resp.Header.Get("Content-Type"); ct != "text/plain" {
		t.Fatalf("content-type: %q", ct)
	}
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("read body: %v", err)
	}
	if !bytes.Equal(body, []byte("unavailable")) {
		t.Fatalf("body: %q", body)
	}
}
