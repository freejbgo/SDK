package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
	"shield/control/internal/bootstrap"
	"shield/control/internal/ca"
	"shield/control/internal/httpapi"
	"shield/control/internal/migrate"
)

func postSessionFlexible(t *testing.T, srvURL string, body []byte, contentType string, edit func(*http.Request)) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/session", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if edit != nil {
		edit(req)
	}
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	return resp, raw
}

func assertHTTPJSONCode(t *testing.T, resp *http.Response, raw []byte, wantStatus int, wantCode string) {
	t.Helper()
	if resp.StatusCode != wantStatus {
		t.Fatalf("status: %d want %d body=%s", resp.StatusCode, wantStatus, raw)
	}
	var out struct {
		Code string `json:"code"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if out.Code != wantCode {
		t.Fatalf("code: %q want %q body=%s", out.Code, wantCode, raw)
	}
}

func setupSessionHTTPServerWithRedis(t *testing.T, rdb *redis.Client) (*pgxpool.Pool, string) {
	t.Helper()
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
	srv := httptest.NewServer(httpapi.New(pool, rdb))
	t.Cleanup(srv.Close)
	return pool, srv.URL
}

func TestSessionRateLimit31stBeforeBodyP608(t *testing.T) {
	_, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	wrongKeyBody := sessionBody(instanceID, keyPlain+"x", "windows", "0.1.0")

	for i := 0; i < 30; i++ {
		resp, raw := postSession(t, srvURL, wrongKeyBody)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("request %d status: %d body=%s", i+1, resp.StatusCode, raw)
		}
		var out struct {
			Code int `json:"code"`
		}
		if err := json.Unmarshal(raw, &out); err != nil || out.Code != 170 {
			t.Fatalf("request %d: %s", i+1, raw)
		}
	}

	resp, raw := postSessionFlexible(t, srvURL, []byte("not-json"), "application/json", nil)
	assertHTTPJSONCode(t, resp, raw, http.StatusTooManyRequests, "rate_limited")
}

func TestSessionRateLimitRedisUnavailableP608(t *testing.T) {
	caDir := t.TempDir()
	t.Setenv("CA_DIR", caDir)
	if err := ca.EnsureServerCAOnStartup(caDir); err != nil {
		t.Fatalf("server ca: %v", err)
	}

	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })
	pool, srvURL := setupSessionHTTPServerWithRedis(t, rdb)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p608-redis@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)
	before := sessionCount(t, pool, ctx)

	mr.SetError("ERR simulated redis failure")

	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	resp, raw := postSession(t, srvURL, body)
	assertHTTPJSONCode(t, resp, raw, http.StatusServiceUnavailable, "unavailable")
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func TestSessionRateLimitCountsBadPlatformP609(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	badBody := sessionBody(instanceID, keyPlain, "Windows", "0.1.0")
	for i := 0; i < 30; i++ {
		resp, raw := postSession(t, srvURL, badBody)
		assertHTTPJSONCode(t, resp, raw, http.StatusBadRequest, "invalid_body")
	}

	goodBody := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	resp, raw := postSession(t, srvURL, goodBody)
	assertHTTPJSONCode(t, resp, raw, http.StatusTooManyRequests, "rate_limited")
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func TestSessionRateLimitCounts415P610(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	goodBody := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	for i := 0; i < 30; i++ {
		resp, raw := postSessionFlexible(t, srvURL, goodBody, "text/plain", nil)
		assertHTTPJSONCode(t, resp, raw, http.StatusUnsupportedMediaType, "unsupported_media_type")
	}

	resp, raw := postSession(t, srvURL, goodBody)
	assertHTTPJSONCode(t, resp, raw, http.StatusTooManyRequests, "rate_limited")
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func TestSessionRateLimit31stNot415P611(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	goodBody := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	for i := 0; i < 30; i++ {
		resp, raw := postSessionFlexible(t, srvURL, goodBody, "text/plain", nil)
		assertHTTPJSONCode(t, resp, raw, http.StatusUnsupportedMediaType, "unsupported_media_type")
	}
	resp, raw := postSessionFlexible(t, srvURL, goodBody, "text/plain", nil)
	assertHTTPJSONCode(t, resp, raw, http.StatusTooManyRequests, "rate_limited")
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func TestSessionRateLimit31stNot400P612(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	badBody := sessionBody(instanceID, keyPlain, "Windows", "0.1.0")
	for i := 0; i < 30; i++ {
		resp, raw := postSession(t, srvURL, badBody)
		assertHTTPJSONCode(t, resp, raw, http.StatusBadRequest, "invalid_body")
	}
	resp, raw := postSession(t, srvURL, badBody)
	assertHTTPJSONCode(t, resp, raw, http.StatusTooManyRequests, "rate_limited")
	assertSessionCountUnchanged(t, pool, ctx, before)
}
