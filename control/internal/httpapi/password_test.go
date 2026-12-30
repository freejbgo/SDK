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

func TestChangePasswordWrongPassword(t *testing.T) {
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

	token := loginToken(t, srv.URL, []byte(`{"loginName":"admin","password":"op-secret-91"}`))

	body := []byte(`{"oldPassword":"wrong-pass-99","newPassword":"new-secret-12"}`)
	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/auth/password", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("password: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusUnauthorized {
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
	if errBody.Error.Code != "wrong_password" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}

	var hashBefore, hashAfter string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", "op@example.com").Scan(&hashBefore); err != nil {
		t.Fatalf("hash before: %v", err)
	}
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", "op@example.com").Scan(&hashAfter); err != nil {
		t.Fatalf("hash after: %v", err)
	}
	if hashBefore != hashAfter {
		t.Fatal("password_hash changed")
	}

	if _, err := mr.Get("console:" + token); err != nil {
		t.Fatalf("session token removed: %v", err)
	}
}

func postChangePassword(t *testing.T, srvURL, token string, body []byte) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/auth/password", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("password: %v", err)
	}
	return resp
}

func TestChangePasswordShortNewPassword(t *testing.T) {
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

	token := loginToken(t, srv.URL, []byte(`{"loginName":"admin","password":"op-secret-91"}`))

	var hashBefore string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", "op@example.com").Scan(&hashBefore); err != nil {
		t.Fatalf("hash before: %v", err)
	}

	body := []byte(`{"oldPassword":"op-secret-91","newPassword":"1234567"}`)
	resp := postChangePassword(t, srv.URL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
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
	if errBody.Error.Code != "invalid_body" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}

	var hashAfter string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", "op@example.com").Scan(&hashAfter); err != nil {
		t.Fatalf("hash after: %v", err)
	}
	if hashBefore != hashAfter {
		t.Fatal("password_hash changed")
	}
}

func TestChangePasswordLongNewPassword(t *testing.T) {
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

	token := loginToken(t, srv.URL, []byte(`{"loginName":"admin","password":"op-secret-91"}`))

	var hashBefore string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", "op@example.com").Scan(&hashBefore); err != nil {
		t.Fatalf("hash before: %v", err)
	}

	newPassword := strings.Repeat("a", 73)
	body := []byte(`{"oldPassword":"op-secret-91","newPassword":"` + newPassword + `"}`)
	resp := postChangePassword(t, srv.URL, token, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusBadRequest {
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
	if errBody.Error.Code != "invalid_body" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}

	var hashAfter string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", "op@example.com").Scan(&hashAfter); err != nil {
		t.Fatalf("hash after: %v", err)
	}
	if hashBefore != hashAfter {
		t.Fatal("password_hash changed")
	}
}

func TestChangePasswordSuccessRevokesAllTokens(t *testing.T) {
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

	loginBody := []byte(`{"loginName":"admin","password":"op-secret-91"}`)
	tokenA := loginToken(t, srv.URL, loginBody)
	tokenB := loginToken(t, srv.URL, loginBody)

	var hashBefore string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", "op@example.com").Scan(&hashBefore); err != nil {
		t.Fatalf("hash before: %v", err)
	}

	changeBody := []byte(`{"oldPassword":"op-secret-91","newPassword":"new-secret-12"}`)
	resp := postChangePassword(t, srv.URL, tokenA, changeBody)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusNoContent {
		t.Fatalf("status: %d", resp.StatusCode)
	}

	var hashAfter string
	if err := pool.QueryRow(ctx, "SELECT password_hash FROM users WHERE email = $1", "op@example.com").Scan(&hashAfter); err != nil {
		t.Fatalf("hash after: %v", err)
	}
	if hashBefore == hashAfter {
		t.Fatal("password_hash unchanged")
	}

	if _, err := mr.Get("console:" + tokenA); err == nil {
		t.Fatal("token A still in redis")
	}
	if _, err := mr.Get("console:" + tokenB); err == nil {
		t.Fatal("token B still in redis")
	}
	for _, k := range mr.Keys() {
		if strings.HasPrefix(k, "user-tokens:") {
			t.Fatalf("user-tokens key remains: %s", k)
		}
	}

	loginToken(t, srv.URL, []byte(`{"loginName":"opusr","email":"op@example.com","password":"new-secret-12"}`))
}
