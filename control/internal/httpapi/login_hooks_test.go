package httpapi

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/bootstrap"
	"shield/control/internal/migrate"
)

func testDBURL(t *testing.T) string {
	url := os.Getenv("CONTROL_TEST_DATABASE_URL")
	if url == "" {
		url = os.Getenv("DATABASE_URL")
	}
	if url == "" {
		t.Skip("DATABASE_URL not set")
	}
	return url
}

func setupOperator(t *testing.T) (*pgxpool.Pool, *miniredis.Miniredis, *redis.Client) {
	ctx := context.Background()
	url := testDBURL(t)
	if err := migrate.Up(ctx, url); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	if _, err := pool.Exec(ctx, "TRUNCATE users CASCADE"); err != nil {
		t.Fatalf("truncate: %v", err)
	}
	t.Setenv("OPERATOR_EMAIL", "op@example.com")
	t.Setenv("OPERATOR_PASSWORD", "op-secret-91")
	if err := bootstrap.EnsureOperator(ctx, pool); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	return pool, mr, rdb
}

func TestLoginWithCharsetUTF8ContentType(t *testing.T) {
	pool, _, rdb := setupOperator(t)
	defer pool.Close()
	defer rdb.Close()

	srv := httptest.NewServer(New(pool, rdb))
	defer srv.Close()

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/auth/login", bytes.NewReader([]byte(`{"email":"op@example.com","password":"op-secret-91"}`)))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("do: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Token) != 64 {
		t.Fatalf("token: %q", out.Token)
	}
}

func TestLoginTokenTTL(t *testing.T) {
	pool, mr, rdb := setupOperator(t)
	defer pool.Close()
	defer rdb.Close()

	srv := httptest.NewServer(New(pool, rdb))
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader([]byte(`{"email":"op@example.com","password":"op-secret-91"}`)))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	var out struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	ttl := mr.TTL("console:" + out.Token)
	if ttl < 43100 || ttl > 43200 {
		t.Fatalf("ttl seconds: %d", ttl)
	}
}

func TestLoginSessionTTLNotRenewed(t *testing.T) {
	pool, mr, rdb := setupOperator(t)
	defer pool.Close()
	defer rdb.Close()

	srv := httptest.NewServer(New(pool, rdb))
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader([]byte(`{"email":"op@example.com","password":"op-secret-91"}`)))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	var out struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	before := mr.TTL("console:" + out.Token)

	req, err := http.NewRequest(http.MethodGet, srv.URL+"/v1/auth/session", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+out.Token)
	sessResp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("session: %v", err)
	}
	defer sessResp.Body.Close()
	if sessResp.StatusCode != http.StatusOK {
		t.Fatalf("session status: %d", sessResp.StatusCode)
	}

	after := mr.TTL("console:" + out.Token)
	if after > before {
		t.Fatalf("ttl increased from %d to %d", before, after)
	}
}

func TestLoginWrongPasswordUnauthorized(t *testing.T) {
	pool, _, rdb := setupOperator(t)
	defer pool.Close()
	defer rdb.Close()

	srv := httptest.NewServer(New(pool, rdb))
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader([]byte(`{"email":"op@example.com","password":"wrong-pass-99"}`)))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	assertLoginUnauthorized(t, resp)
}

func TestLoginUnknownUserUnauthorized(t *testing.T) {
	pool, _, rdb := setupOperator(t)
	defer pool.Close()
	defer rdb.Close()

	var compareCalls int
	prev := comparePasswordAndHash
	comparePasswordAndHash = func(password, hash string) (bool, error) {
		compareCalls++
		return prev(password, hash)
	}
	defer func() { comparePasswordAndHash = prev }()

	srv := httptest.NewServer(New(pool, rdb))
	defer srv.Close()

	resp, err := http.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader([]byte(`{"email":"nobody@example.com","password":"op-secret-91"}`)))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	assertLoginUnauthorized(t, resp)
	if compareCalls != 1 {
		t.Fatalf("expected 1 password compare for missing user, got %d", compareCalls)
	}
}

func assertLoginUnauthorized(t *testing.T, resp *http.Response) {
	if resp.StatusCode != http.StatusUnauthorized {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var body struct {
		Error struct {
			Code    string `json:"code"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Error.Code != "unauthorized" {
		t.Fatalf("code: %q", body.Error.Code)
	}
	if body.Error.Message != "邮箱或密码错误" {
		t.Fatalf("message: %q", body.Error.Message)
	}
}
