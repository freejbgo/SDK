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

func assertSessionUnsupportedMediaTypeThreePlaces(t *testing.T, pool *pgxpool.Pool, ctx context.Context, resp *http.Response, raw []byte, before int) {
	t.Helper()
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

func TestSessionKeyMismatchLongSDKVersionP506(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        "sk_" + strings.Repeat("0", 64),
		"platform":   "windows",
		"sdkVersion": strings.Repeat("测", 33),
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionDisabledBadPlatformP507(t *testing.T) {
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
		"platform":   "Windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionDisabledLongSDKVersionP508(t *testing.T) {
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
		"sdkVersion": strings.Repeat("测", 33),
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionRevokedKeyBadPlatformP509(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	var keyID string
	if err := pool.QueryRow(ctx, `SELECT id FROM instance_keys WHERE instance_id = $1`, instanceID).Scan(&keyID); err != nil {
		t.Fatalf("key id: %v", err)
	}
	revokeResp := postRevokeInstanceKey(t, srvURL, token, instanceID, keyID)
	revokeResp.Body.Close()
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

func TestSessionRevokedKeyLongSDKVersionP510(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	var keyID string
	if err := pool.QueryRow(ctx, `SELECT id FROM instance_keys WHERE instance_id = $1`, instanceID).Scan(&keyID); err != nil {
		t.Fatalf("key id: %v", err)
	}
	revokeResp := postRevokeInstanceKey(t, srvURL, token, instanceID, keyID)
	revokeResp.Body.Close()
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

func TestSessionWrongKeyLengthBadPlatformP511(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain[:66],
		"platform":   "Windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionWrongKeyLengthLongSDKVersionP512(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain[:66],
		"platform":   "windows",
		"sdkVersion": strings.Repeat("测", 33),
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionEmptyKeyBadPlatformP513(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	base := map[string]any{
		"instanceId": instanceID,
		"platform":   "Windows",
		"sdkVersion": "0.1.0",
	}
	for _, tc := range []struct {
		name string
		mut  func(m map[string]any)
	}{
		{"missing_key", func(m map[string]any) {}},
		{"empty_key", func(m map[string]any) { m["key"] = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{}
			for k, v := range base {
				m[k] = v
			}
			tc.mut(m)
			body, _ := json.Marshal(m)
			resp, raw := postSession(t, srvURL, body)
			assertSessionBootstrap170TwoPlaces(t, pool, ctx, resp, raw, before)
		})
	}
}

func TestSessionEmptyKeyLongSDKVersionP514(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	longSDK := strings.Repeat("测", 33)
	base := map[string]any{
		"instanceId": instanceID,
		"platform":   "windows",
		"sdkVersion": longSDK,
	}
	for _, tc := range []struct {
		name string
		mut  func(m map[string]any)
	}{
		{"missing_key", func(m map[string]any) {}},
		{"empty_key", func(m map[string]any) { m["key"] = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{}
			for k, v := range base {
				m[k] = v
			}
			tc.mut(m)
			body, _ := json.Marshal(m)
			resp, raw := postSession(t, srvURL, body)
			assertSessionBootstrap170TwoPlaces(t, pool, ctx, resp, raw, before)
		})
	}
}

func TestSessionEmptyPlatformP515(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionKeyMismatchEmptyPlatformP516(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        "sk_" + strings.Repeat("0", 64),
		"platform":   "",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionKeyMismatchEmptySDKVersionP517(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        "sk_" + strings.Repeat("0", 64),
		"platform":   "windows",
		"sdkVersion": "",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionEmptyInstanceIDP518(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	_, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "",
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionWrongKeyLengthBadInstanceIDP519(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	_, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "not-a-uuid",
		"key":        keyPlain[:66],
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionKeyMismatchUnknownFieldP520(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        "sk_" + strings.Repeat("0", 64),
		"platform":   "windows",
		"sdkVersion": "0.1.0",
		"extra":      true,
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionEmptyKeyUnknownFieldP521(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	base := map[string]any{
		"instanceId": instanceID,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
		"extra":      true,
	}
	for _, tc := range []struct {
		name string
		mut  func(m map[string]any)
	}{
		{"missing_key", func(m map[string]any) {}},
		{"empty_key", func(m map[string]any) { m["key"] = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{}
			for k, v := range base {
				m[k] = v
			}
			tc.mut(m)
			body, _ := json.Marshal(m)
			resp, raw := postSession(t, srvURL, body)
			assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
		})
	}
}

func TestSessionBadPlatformPlainContentTypeP522(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "Windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSessionContentType(t, srvURL, "text/plain", body)
	assertSessionUnsupportedMediaTypeThreePlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionKeyMismatchPlainContentTypeP523(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        "sk_" + strings.Repeat("0", 64),
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSessionContentType(t, srvURL, "text/plain", body)
	assertSessionUnsupportedMediaTypeThreePlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionEmptyKeyPlainContentTypeP524(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	base := map[string]any{
		"instanceId": instanceID,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	}
	for _, tc := range []struct {
		name string
		mut  func(m map[string]any)
	}{
		{"missing_key", func(m map[string]any) {}},
		{"empty_key", func(m map[string]any) { m["key"] = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{}
			for k, v := range base {
				m[k] = v
			}
			tc.mut(m)
			body, _ := json.Marshal(m)
			resp, raw := postSessionContentType(t, srvURL, "text/plain", body)
			assertSessionUnsupportedMediaTypeThreePlaces(t, pool, ctx, resp, raw, before)
		})
	}
}

func TestSessionEmptyKeyEmptyPlatformP525(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	base := map[string]any{
		"instanceId": instanceID,
		"platform":   "",
		"sdkVersion": "0.1.0",
	}
	for _, tc := range []struct {
		name string
		mut  func(m map[string]any)
	}{
		{"missing_key", func(m map[string]any) {}},
		{"empty_key", func(m map[string]any) { m["key"] = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{}
			for k, v := range base {
				m[k] = v
			}
			tc.mut(m)
			body, _ := json.Marshal(m)
			resp, raw := postSession(t, srvURL, body)
			assertSessionBootstrap170TwoPlaces(t, pool, ctx, resp, raw, before)
		})
	}
}

func TestSessionEmptyKeyEmptySDKVersionP526(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	base := map[string]any{
		"instanceId": instanceID,
		"platform":   "windows",
		"sdkVersion": "",
	}
	for _, tc := range []struct {
		name string
		mut  func(m map[string]any)
	}{
		{"missing_key", func(m map[string]any) {}},
		{"empty_key", func(m map[string]any) { m["key"] = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{}
			for k, v := range base {
				m[k] = v
			}
			tc.mut(m)
			body, _ := json.Marshal(m)
			resp, raw := postSession(t, srvURL, body)
			assertSessionBootstrap170TwoPlaces(t, pool, ctx, resp, raw, before)
		})
	}
}

func TestSessionEmptyKeyEmptyInstanceIDP527(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	_, _ = createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	base := map[string]any{
		"instanceId": "",
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	}
	for _, tc := range []struct {
		name string
		mut  func(m map[string]any)
	}{
		{"missing_key", func(m map[string]any) {}},
		{"empty_key", func(m map[string]any) { m["key"] = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{}
			for k, v := range base {
				m[k] = v
			}
			tc.mut(m)
			body, _ := json.Marshal(m)
			resp, raw := postSession(t, srvURL, body)
			assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
		})
	}
}

func TestSessionEmptyKeyBadInstanceIDP528(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	_, _ = createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	base := map[string]any{
		"instanceId": "not-a-uuid",
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	}
	for _, tc := range []struct {
		name string
		mut  func(m map[string]any)
	}{
		{"missing_key", func(m map[string]any) {}},
		{"empty_key", func(m map[string]any) { m["key"] = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{}
			for k, v := range base {
				m[k] = v
			}
			tc.mut(m)
			body, _ := json.Marshal(m)
			resp, raw := postSession(t, srvURL, body)
			assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
		})
	}
}

func TestSessionKeyMismatchBadInstanceIDP529(t *testing.T) {
	pool, srvURL, _, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "not-a-uuid",
		"key":        "sk_" + strings.Repeat("0", 64),
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionKeyMismatchEmptyInstanceIDP530(t *testing.T) {
	pool, srvURL, _, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "",
		"key":        "sk_" + strings.Repeat("0", 64),
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionWrongKeyLengthEmptyInstanceIDP531(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	_, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "",
		"key":        keyPlain[:66],
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionDisabledEmptyPlatformP532(t *testing.T) {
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
		"platform":   "",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionExpiredStatusEmptyPlatformP533(t *testing.T) {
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
		"platform":   "",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPastExpireAtEmptyPlatformP534(t *testing.T) {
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
		"platform":   "",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionRevokedKeyEmptyPlatformP535(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	var keyID string
	if err := pool.QueryRow(ctx, `SELECT id FROM instance_keys WHERE instance_id = $1`, instanceID).Scan(&keyID); err != nil {
		t.Fatalf("key id: %v", err)
	}
	revokeResp := postRevokeInstanceKey(t, srvURL, token, instanceID, keyID)
	revokeResp.Body.Close()
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionWrongKeyLengthEmptyPlatformP536(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain[:66],
		"platform":   "",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionDisabledEmptySDKVersionP537(t *testing.T) {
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
		"sdkVersion": "",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionExpiredStatusEmptySDKVersionP538(t *testing.T) {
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
		"sdkVersion": "",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPastExpireAtEmptySDKVersionP539(t *testing.T) {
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
		"sdkVersion": "",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionRevokedKeyEmptySDKVersionP540(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	var keyID string
	if err := pool.QueryRow(ctx, `SELECT id FROM instance_keys WHERE instance_id = $1`, instanceID).Scan(&keyID); err != nil {
		t.Fatalf("key id: %v", err)
	}
	revokeResp := postRevokeInstanceKey(t, srvURL, token, instanceID, keyID)
	revokeResp.Body.Close()
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionWrongKeyLengthEmptySDKVersionP541(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain[:66],
		"platform":   "windows",
		"sdkVersion": "",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionDisabledEmptyInstanceIDP542(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'disabled', expire_at = '2099-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "",
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionExpiredStatusEmptyInstanceIDP543(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'expired', expire_at = '2099-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "",
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPastExpireAtEmptyInstanceIDP544(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'active', expire_at = '2020-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "",
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionRevokedKeyEmptyInstanceIDP545(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	var keyID string
	if err := pool.QueryRow(ctx, `SELECT id FROM instance_keys WHERE instance_id = $1`, instanceID).Scan(&keyID); err != nil {
		t.Fatalf("key id: %v", err)
	}
	revokeResp := postRevokeInstanceKey(t, srvURL, token, instanceID, keyID)
	revokeResp.Body.Close()
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "",
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionDisabledBadInstanceIDP546(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'disabled', expire_at = '2099-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "not-a-uuid",
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionExpiredStatusBadInstanceIDP547(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'expired', expire_at = '2099-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "not-a-uuid",
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPastExpireAtBadInstanceIDP548(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'active', expire_at = '2020-01-01T00:00:00Z'::timestamptz WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "not-a-uuid",
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionRevokedKeyBadInstanceIDP549(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	var keyID string
	if err := pool.QueryRow(ctx, `SELECT id FROM instance_keys WHERE instance_id = $1`, instanceID).Scan(&keyID); err != nil {
		t.Fatalf("key id: %v", err)
	}
	revokeResp := postRevokeInstanceKey(t, srvURL, token, instanceID, keyID)
	revokeResp.Body.Close()
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "not-a-uuid",
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionDisabledUnknownFieldP550(t *testing.T) {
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
		"extra":      true,
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionExpiredStatusUnknownFieldP551(t *testing.T) {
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
		"extra":      true,
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPastExpireAtUnknownFieldP552(t *testing.T) {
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
		"extra":      true,
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionRevokedKeyUnknownFieldP553(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	var keyID string
	if err := pool.QueryRow(ctx, `SELECT id FROM instance_keys WHERE instance_id = $1`, instanceID).Scan(&keyID); err != nil {
		t.Fatalf("key id: %v", err)
	}
	revokeResp := postRevokeInstanceKey(t, srvURL, token, instanceID, keyID)
	revokeResp.Body.Close()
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

func TestSessionWrongKeyLengthUnknownFieldP554(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain[:66],
		"platform":   "windows",
		"sdkVersion": "0.1.0",
		"extra":      true,
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBadRequestTwoPlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionDisabledPlainContentTypeP555(t *testing.T) {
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
	resp, raw := postSessionContentType(t, srvURL, "text/plain", body)
	assertSessionUnsupportedMediaTypeThreePlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionExpiredStatusPlainContentTypeP556(t *testing.T) {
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
	resp, raw := postSessionContentType(t, srvURL, "text/plain", body)
	assertSessionUnsupportedMediaTypeThreePlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionPastExpireAtPlainContentTypeP557(t *testing.T) {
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
	resp, raw := postSessionContentType(t, srvURL, "text/plain", body)
	assertSessionUnsupportedMediaTypeThreePlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionRevokedKeyPlainContentTypeP558(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	var keyID string
	if err := pool.QueryRow(ctx, `SELECT id FROM instance_keys WHERE instance_id = $1`, instanceID).Scan(&keyID); err != nil {
		t.Fatalf("key id: %v", err)
	}
	revokeResp := postRevokeInstanceKey(t, srvURL, token, instanceID, keyID)
	revokeResp.Body.Close()
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSessionContentType(t, srvURL, "text/plain", body)
	assertSessionUnsupportedMediaTypeThreePlaces(t, pool, ctx, resp, raw, before)
}

func TestSessionWrongKeyLengthPlainContentTypeP559(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain[:66],
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSessionContentType(t, srvURL, "text/plain", body)
	assertSessionUnsupportedMediaTypeThreePlaces(t, pool, ctx, resp, raw, before)
}
