package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/bootstrap"
	"shield/control/internal/httpapi"
	"shield/control/internal/migrate"
)

func deadRedisClient(t *testing.T) *redis.Client {
	rdb := redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})
	t.Cleanup(func() { _ = rdb.Close() })
	return rdb
}

func assertErrorCodeInternal(t *testing.T, resp *http.Response) {
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusInternalServerError {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&errBody); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if errBody.Error.Code != "internal" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
}

func setupOperatorPool(t *testing.T) *pgxpool.Pool {
	url := testDatabaseURL(t)
	ctx := context.Background()
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	t.Cleanup(pool.Close)

	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	t.Setenv("OPERATOR_EMAIL", "op@example.com")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	t.Setenv("OPERATOR_PASSWORD", "op-secret-91")
	if err := bootstrap.EnsureOperator(ctx, pool); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	return pool
}

func TestLoginRedisUnavailable(t *testing.T) {
	pool := setupOperatorPool(t)
	rdb := deadRedisClient(t)
	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	body := []byte(`{"loginName":"admin","password":"op-secret-91"}`)
	resp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	assertErrorCodeInternal(t, resp)
}

func TestRegisterRedisUnavailable(t *testing.T) {
	pool := setupOperatorPool(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	rdb := deadRedisClient(t)
	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	body := []byte(`{"loginName":"redis_roll","email":"redis-roll@example.com","password":"secret-12"}`)
	resp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/register", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	assertErrorCodeInternal(t, resp)

	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*)::int FROM users WHERE email = $1", "redis-roll@example.com").Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Fatalf("users after redis failure: %d want 0", count)
	}
}

func TestLogoutRedisUnavailable(t *testing.T) {
	pool := setupOperatorPool(t)
	rdb := deadRedisClient(t)
	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	token := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/auth/logout", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("logout: %v", err)
	}
	assertErrorCodeInternal(t, resp)
}

func TestChangePasswordRedisUnavailable(t *testing.T) {
	pool := setupOperatorPool(t)
	rdb := deadRedisClient(t)
	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	token := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	body := []byte(`{"oldPassword":"op-secret-91","newPassword":"new-secret-12"}`)
	resp := postChangePassword(t, srv.URL, token, body)
	assertErrorCodeInternal(t, resp)
}
