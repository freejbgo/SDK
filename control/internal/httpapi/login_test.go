package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/bootstrap"
	"shield/control/internal/httpapi"
	"shield/control/internal/migrate"
)

func TestLoginOperatorSuccess(t *testing.T) {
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
		t.Fatalf("truncate: %v", err)
	}
	t.Setenv("OPERATOR_EMAIL", "op@example.com")
	t.Setenv("OPERATOR_LOGIN_NAME", "admin")
	t.Setenv("OPERATOR_PASSWORD", "op-secret-91")
	if err := bootstrap.EnsureOperator(ctx, pool); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	body := []byte(`{"loginName":"admin","password":"op-secret-91"}`)
	resp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Token string `json:"token"`
		Role  string `json:"role"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Role != "operator" {
		t.Fatalf("role: %q", out.Role)
	}
	if len(out.Token) != 64 || strings.Trim(out.Token, "0123456789abcdef") != "" {
		t.Fatalf("token format: %q", out.Token)
	}

	stored, err := mr.Get("console:" + out.Token)
	if err != nil {
		t.Fatalf("redis get: %v", err)
	}
	if !strings.Contains(stored, `"role":"operator"`) {
		t.Fatalf("redis payload: %s", stored)
	}

	var hash string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", "op@example.com").Scan(&hash); err != nil {
		t.Fatalf("hash: %v", err)
	}
	if !strings.HasPrefix(hash, "$argon2id$v=19$m=65536,t=2,p=2$") {
		t.Fatalf("unexpected phc params in stored hash: %q", hash)
	}
}

func TestLoginCustomerSuccess(t *testing.T) {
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
		t.Fatalf("truncate: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	regBody := []byte(`{"loginName":"customer","email":"customer@example.com","password":"secret-12"}`)
	regResp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/register", "application/json", bytes.NewReader(regBody))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	regResp.Body.Close()
	if regResp.StatusCode != http.StatusOK {
		t.Fatalf("register status: %d", regResp.StatusCode)
	}

	loginBody := []byte(`{"loginName":"customer","password":"secret-12"}`)
	resp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Token string `json:"token"`
		Role  string `json:"role"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Role != "customer" {
		t.Fatalf("role: %q", out.Role)
	}
	if len(out.Token) != 64 {
		t.Fatalf("token: %q", out.Token)
	}
}

func TestLoginCustomerLoginNameCaseInsensitive(t *testing.T) {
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
		t.Fatalf("truncate: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	regBody := []byte(`{"loginName":"user","email":"user@example.com","password":"secret-12"}`)
	regResp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/register", "application/json", bytes.NewReader(regBody))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	regResp.Body.Close()
	if regResp.StatusCode != http.StatusOK {
		t.Fatalf("register status: %d", regResp.StatusCode)
	}

	loginBody := []byte(`{"loginName":"USER","password":"secret-12"}`)
	resp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Token string `json:"token"`
		Role  string `json:"role"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Role != "customer" {
		t.Fatalf("role: %q", out.Role)
	}
	if len(out.Token) != 64 {
		t.Fatalf("token: %q", out.Token)
	}
}

func TestLoginCustomerLoginNameTrimmed(t *testing.T) {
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
		t.Fatalf("truncate: %v", err)
	}
	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = true WHERE id = 1"); err != nil {
		t.Fatalf("registration: %v", err)
	}

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	regBody := []byte(`{"loginName":"user","email":"user@example.com","password":"secret-12"}`)
	regResp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/register", "application/json", bytes.NewReader(regBody))
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	regResp.Body.Close()
	if regResp.StatusCode != http.StatusOK {
		t.Fatalf("register status: %d", regResp.StatusCode)
	}

	loginBody := []byte(`{"loginName":" user ","password":"secret-12"}`)
	resp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Token string `json:"token"`
		Role  string `json:"role"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Role != "customer" {
		t.Fatalf("role: %q", out.Role)
	}
	if len(out.Token) != 64 {
		t.Fatalf("token: %q", out.Token)
	}
}
