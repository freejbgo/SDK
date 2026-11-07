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

func postSession(t *testing.T, srvURL string, body []byte) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/session", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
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

func postSessionWithRequest(t *testing.T, srvURL string, body []byte, edit func(*http.Request)) (*http.Response, []byte) {
	t.Helper()
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/session", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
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

func sessionCount(t *testing.T, pool *pgxpool.Pool, ctx context.Context) int {
	t.Helper()
	var n int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM sessions").Scan(&n); err != nil {
		t.Fatalf("sessions: %v", err)
	}
	return n
}

func assertSessionCountUnchanged(t *testing.T, pool *pgxpool.Pool, ctx context.Context, before int) {
	t.Helper()
	after := sessionCount(t, pool, ctx)
	if after != before {
		t.Fatalf("sessions: before=%d after=%d", before, after)
	}
}

func createInstanceWithKey(t *testing.T, srvURL, token string) (instanceID, keyPlain string) {
	t.Helper()
	create := postInstance(t, srvURL, token, []byte(`{"name":"session-inst"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	resp := postInstanceKeys(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	var keyOut struct {
		Key string `json:"key"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&keyOut); err != nil {
		t.Fatalf("decode key: %v", err)
	}
	return created.ID, keyOut.Key
}

func assertBootstrapCode170BodyOnly(t *testing.T, raw []byte) {
	t.Helper()
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if len(out) != 1 {
		t.Fatalf("field count: %d body=%s", len(out), raw)
	}
	codeRaw, ok := out["code"]
	if !ok {
		t.Fatalf("missing code: %s", raw)
	}
	var code int
	if err := json.Unmarshal(codeRaw, &code); err != nil || code != 170 {
		t.Fatalf("code: %s", raw)
	}
}

func assertBootstrapCode0BodyOnly(t *testing.T, raw []byte) {
	t.Helper()
	var out map[string]json.RawMessage
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if len(out) != 1 {
		t.Fatalf("field count: %d body=%s", len(out), raw)
	}
	codeRaw, ok := out["code"]
	if !ok {
		t.Fatalf("missing code: %s", raw)
	}
	var code int
	if err := json.Unmarshal(codeRaw, &code); err != nil || code != 0 {
		t.Fatalf("code: %s", raw)
	}
}

func assertSessionBootstrapCode0TwoPlaces(t *testing.T, pool *pgxpool.Pool, ctx context.Context, resp *http.Response, raw []byte, before int) {
	t.Helper()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertBootstrapCode0BodyOnly(t, raw)
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func assertSessionBootstrap150TwoPlaces(t *testing.T, pool *pgxpool.Pool, ctx context.Context, resp *http.Response, raw []byte, before int) {
	t.Helper()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if out.Code != 150 {
		t.Fatalf("code: %d body=%s", out.Code, raw)
	}
	after := sessionCount(t, pool, ctx)
	if after != before+1 {
		t.Fatalf("sessions: before=%d after=%d", before, after)
	}
}

func TestSessionEmptyKeyP488(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	base := func() map[string]any {
		return map[string]any{
			"instanceId": instanceID,
			"platform":   "windows",
			"sdkVersion": "0.1.0",
		}
	}

	for _, name := range []string{"missing_key", "empty_key"} {
		t.Run(name, func(t *testing.T) {
			m := base()
			if name == "empty_key" {
				m["key"] = ""
			}
			body, err := json.Marshal(m)
			if err != nil {
				t.Fatalf("marshal: %v", err)
			}
			resp, raw := postSession(t, srvURL, body)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
			}
			assertBootstrapCode170BodyOnly(t, raw)
			assertSessionCountUnchanged(t, pool, ctx, before)
		})
	}
}

func TestSessionRejectsKeyP489(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	post := postInstanceKeys(t, srvURL, token, instanceID)
	var revokedKey struct {
		ID  string `json:"id"`
		Key string `json:"key"`
	}
	json.NewDecoder(post.Body).Decode(&revokedKey)
	post.Body.Close()
	revokeResp := postRevokeInstanceKey(t, srvURL, token, instanceID, revokedKey.ID)
	revokeResp.Body.Close()

	cases := []struct {
		name string
		key  string
	}{
		{"wrong_length", keyPlain[:66]},
		{"hash_mismatch", "sk_" + strings.Repeat("0", 64)},
		{"revoked", revokedKey.Key},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body, _ := json.Marshal(map[string]any{
				"instanceId": instanceID,
				"key":        tc.key,
				"platform":   "windows",
				"sdkVersion": "0.1.0",
			})
			resp, raw := postSession(t, srvURL, body)
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
			}
			assertBootstrapCode170BodyOnly(t, raw)
			assertSessionCountUnchanged(t, pool, ctx, before)
		})
	}
}

func TestSession170ResponseBodyP490(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)
	instanceID, _ := createInstanceWithKey(t, srvURL, token)
	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        "",
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	_, raw := postSession(t, srvURL, body)
	assertBootstrapCode170BodyOnly(t, raw)
	if strings.Contains(string(raw), "message") {
		t.Fatalf("unexpected fields: %s", raw)
	}
}

func TestSessionCrossInstanceKeyP491(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	instA, _ := createInstanceWithKey(t, srvURL, token)
	create := postInstance(t, srvURL, token, []byte(`{"name":"session-b"}`))
	var instB struct {
		ID string `json:"id"`
	}
	json.NewDecoder(create.Body).Decode(&instB)
	create.Body.Close()
	post := postInstanceKeys(t, srvURL, token, instB.ID)
	var keyB struct {
		Key string `json:"key"`
	}
	json.NewDecoder(post.Body).Decode(&keyB)
	post.Body.Close()

	body, _ := json.Marshal(map[string]any{
		"instanceId": instA,
		"key":        keyB.Key,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertBootstrapCode170BodyOnly(t, raw)
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func TestSessionPlatformWindowsRejectedP492(t *testing.T) {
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
	resp, raw := postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func TestSessionInstanceIDNotUUIDP493(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	_, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": "not-a-uuid",
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertSessionCountUnchanged(t, pool, ctx, before)
}

func TestSessionSDKVersionMissingOrEmptyP494(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	for _, tc := range []struct {
		name string
		mut  func(map[string]any)
	}{
		{"missing", func(m map[string]any) { delete(m, "sdkVersion") }},
		{"empty", func(m map[string]any) { m["sdkVersion"] = "" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			m := map[string]any{
				"instanceId": instanceID,
				"key":        keyPlain,
				"platform":   "windows",
				"sdkVersion": "0.1.0",
			}
			tc.mut(m)
			body, _ := json.Marshal(m)
			resp, raw := postSession(t, srvURL, body)
			if resp.StatusCode != http.StatusBadRequest {
				t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
			}
			assertSessionCountUnchanged(t, pool, ctx, before)
		})
	}
}

func TestSessionSDKVersionTooLongP495(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, token)
	before := sessionCount(t, pool, ctx)

	longSDK := strings.Repeat("测", 33)
	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": longSDK,
	})
	resp, raw := postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusBadRequest {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	assertSessionCountUnchanged(t, pool, ctx, before)
}
