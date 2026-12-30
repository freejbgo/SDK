package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/bootstrap"
	"shield/control/internal/httpapi"
	"shield/control/internal/migrate"
)

func TestLogoutSuccess(t *testing.T) {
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
	loginResp, err := controlTestHTTPClient.Post(srv.URL+"/v1/auth/login", "application/json", bytes.NewReader(loginBody))
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer loginResp.Body.Close()
	if loginResp.StatusCode != http.StatusOK {
		t.Fatalf("login status: %d", loginResp.StatusCode)
	}
	var loginOut struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(loginResp.Body).Decode(&loginOut); err != nil {
		t.Fatalf("decode login: %v", err)
	}

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/auth/logout", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+loginOut.Token)
	logoutResp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("logout: %v", err)
	}
	defer logoutResp.Body.Close()
	if logoutResp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout status: %d", logoutResp.StatusCode)
	}
	if logoutResp.ContentLength != 0 && logoutResp.ContentLength != -1 {
		t.Fatalf("content length: %d", logoutResp.ContentLength)
	}

	if _, err := mr.Get("console:" + loginOut.Token); err == nil {
		t.Fatal("token still in redis")
	}
}

func loginToken(t *testing.T, srvURL string, body []byte) string {
	resp, err := controlTestHTTPClient.Post(srvURL+"/v1/auth/login", "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("login status: %d", resp.StatusCode)
	}
	var out struct {
		Token string `json:"token"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode login: %v", err)
	}
	return out.Token
}

func TestLogoutOtherTokenRemainsValid(t *testing.T) {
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
	if tokenA == tokenB {
		t.Fatal("expected distinct session tokens")
	}

	req, err := http.NewRequest(http.MethodPost, srv.URL+"/v1/auth/logout", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+tokenA)
	logoutResp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("logout: %v", err)
	}
	logoutResp.Body.Close()
	if logoutResp.StatusCode != http.StatusNoContent {
		t.Fatalf("logout status: %d", logoutResp.StatusCode)
	}

	if _, err := mr.Get("console:" + tokenA); err == nil {
		t.Fatal("logged-out token still in redis")
	}
	if _, err := mr.Get("console:" + tokenB); err != nil {
		t.Fatalf("other token missing: %v", err)
	}

	whoami, err := http.NewRequest(http.MethodGet, srv.URL+"/v1/auth/session", nil)
	if err != nil {
		t.Fatalf("whoami request: %v", err)
	}
	whoami.Header.Set("Authorization", "Bearer "+tokenB)
	sessResp, err := controlTestHTTPClient.Do(whoami)
	if err != nil {
		t.Fatalf("whoami: %v", err)
	}
	defer sessResp.Body.Close()
	if sessResp.StatusCode != http.StatusOK {
		t.Fatalf("whoami status: %d", sessResp.StatusCode)
	}
}
