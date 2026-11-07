package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/httpapi"
	"shield/control/internal/migrate"
)

func TestGetBrandingMissingSystemSettings(t *testing.T) {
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

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	resp, err := controlTestHTTPClient.Get(srv.URL + "/v1/branding")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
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

	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM system_settings").Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Fatalf("system_settings rows: %d", count)
	}
}

func TestGetBrandingCacheControlNoStore(t *testing.T) {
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

	resp, err := controlTestHTTPClient.Get(srv.URL + "/v1/branding")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.Header.Get("Cache-Control") != "no-store" {
		t.Fatalf("Cache-Control: %q", resp.Header.Get("Cache-Control"))
	}
}

func TestGetBrandingEmailVerificationRequired(t *testing.T) {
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

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET email_verification_required = true WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	resp, err := controlTestHTTPClient.Get(srv.URL + "/v1/branding")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	var out struct {
		EmailVerificationRequired bool `json:"emailVerificationRequired"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !out.EmailVerificationRequired {
		t.Fatal("expected emailVerificationRequired true")
	}

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET email_verification_required = false WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}
	resp2, err := controlTestHTTPClient.Get(srv.URL + "/v1/branding")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp2.Body.Close()
	if err := json.NewDecoder(resp2.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.EmailVerificationRequired {
		t.Fatal("expected emailVerificationRequired false")
	}
}

func TestGetBrandingFaviconURL(t *testing.T) {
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

	resp, err := controlTestHTTPClient.Get(srv.URL + "/v1/branding")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		FaviconURL string `json:"faviconUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.FaviconURL != "/v1/branding/favicon" {
		t.Fatalf("faviconUrl: %q", out.FaviconURL)
	}
}

func TestGetBrandingLogoURL(t *testing.T) {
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

	resp, err := controlTestHTTPClient.Get(srv.URL + "/v1/branding")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		LogoURL string `json:"logoUrl"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.LogoURL != "/v1/branding/logo" {
		t.Fatalf("logoUrl: %q", out.LogoURL)
	}
}

func TestGetBrandingFooter(t *testing.T) {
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

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET footer = '© Example' WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	resp, err := controlTestHTTPClient.Get(srv.URL + "/v1/branding")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Footer string `json:"footer"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.Footer != "© Example" {
		t.Fatalf("footer: %q", out.Footer)
	}
}

func TestGetBrandingProductName(t *testing.T) {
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

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET product_name = 'My Product' WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	resp, err := controlTestHTTPClient.Get(srv.URL + "/v1/branding")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		ProductName string `json:"productName"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.ProductName != "My Product" {
		t.Fatalf("productName: %q", out.ProductName)
	}
}

func TestGetBrandingRegistrationEnabled(t *testing.T) {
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

	if _, err := pool.Exec(ctx, `
		UPDATE system_settings SET
			registration_enabled = true,
			browser_title = 'Browser Tab',
			customer_console_title = 'Customer UI',
			operator_console_title = 'Operator UI',
			show_version = false
		WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()

	srv := httptest.NewServer(httpapi.New(pool, rdb))
	defer srv.Close()

	resp, err := controlTestHTTPClient.Get(srv.URL + "/v1/branding")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		BrowserTitle         string `json:"browserTitle"`
		CustomerConsoleTitle string `json:"customerConsoleTitle"`
		OperatorConsoleTitle string `json:"operatorConsoleTitle"`
		ShowVersion          bool   `json:"showVersion"`
		RegistrationEnabled  bool   `json:"registrationEnabled"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.BrowserTitle != "Browser Tab" {
		t.Fatalf("browserTitle: %q", out.BrowserTitle)
	}
	if out.CustomerConsoleTitle != "Customer UI" {
		t.Fatalf("customerConsoleTitle: %q", out.CustomerConsoleTitle)
	}
	if out.OperatorConsoleTitle != "Operator UI" {
		t.Fatalf("operatorConsoleTitle: %q", out.OperatorConsoleTitle)
	}
	if out.ShowVersion {
		t.Fatal("expected showVersion false")
	}
	if !out.RegistrationEnabled {
		t.Fatal("expected registrationEnabled true")
	}

	if _, err := pool.Exec(ctx, "UPDATE system_settings SET registration_enabled = false WHERE id = 1"); err != nil {
		t.Fatalf("settings: %v", err)
	}
	resp2, err := controlTestHTTPClient.Get(srv.URL + "/v1/branding")
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	defer resp2.Body.Close()
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp2.StatusCode)
	}
	if err := json.NewDecoder(resp2.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.RegistrationEnabled {
		t.Fatal("expected registrationEnabled false")
	}
}
