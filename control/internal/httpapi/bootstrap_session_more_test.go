package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func postSessionContentType(t *testing.T, srvURL, contentType string, body []byte) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/session", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", contentType)
	resp, err := http.DefaultClient.Do(req)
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

func assertSessionBootstrap170TwoPlaces(t *testing.T, pool *pgxpool.Pool, ctx context.Context, resp *http.Response, raw []byte, before int) {
	t.Helper()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertBootstrapCode170BodyOnly(t, raw)
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func assertSessionBadRequestTwoPlaces(t *testing.T, pool *pgxpool.Pool, ctx context.Context, resp *http.Response, raw []byte, before int) {
	t.Helper()
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func TestSessionUnknownFieldP496(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
		"extra":      true,
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPlainContentTypeP497(t *testing.T) {
	pool, srvURL, _, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	resp, raw := postSessionContentType(t, srvURL, "text/plain", []byte(`no`))
	if resp.StatusCode != http.StatusUnsupportedMediaType {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var errBody struct {
		Error struct {
			Code string `json:"code"`
		} `json:"error"`
	}
	if err := json.Unmarshal(raw, &errBody); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if errBody.Error.Code != "unsupported_media_type" {
		t.Fatalf("code: %q", errBody.Error.Code)
	}
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func TestSessionDisabledInstanceP498(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'disabled', expire_at = '2099-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBootstrap170TwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionExpiredStatusP499(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'expired', expire_at = '2099-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBootstrap170TwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPastExpireAtP500(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'active', expire_at = '2020-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBootstrap170TwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionExpiredStatusBadPlatformP501(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'expired', expire_at = '2099-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "Windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPastExpireAtBadPlatformP502(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'active', expire_at = '2020-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "Windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionKeyMismatchBadPlatformP503(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        "sk_" + strings.Repeat("0", 64),
		"platform":   "Windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionExpiredStatusLongSDKVersionP504(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'expired', expire_at = '2099-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": strings.Repeat("测", 33),
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPastExpireAtLongSDKVersionP505(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'active', expire_at = '2020-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": strings.Repeat("测", 33),
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}
