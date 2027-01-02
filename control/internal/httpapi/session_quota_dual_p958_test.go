package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func sessionCodeFromRaw(t *testing.T, raw []byte) int {
	t.Helper()
	var out struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out.Code
}

func TestSessionQuotaIgnoresLegacyConcurrencyOnlyCap(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	// Product cap is device_limit; concurrency_limit is kept in sync and no longer enforced separately.
	if _, err := pool.Exec(ctx, `UPDATE instances SET device_limit = 10, concurrency_limit = 1 WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	_, raw1 := postSession(t, srvURL, body)
	c1 := sessionCodeFromRaw(t, raw1)
	if c1 != 150 {
		t.Fatalf("first code %d want 150", c1)
	}
	_, raw2 := postSession(t, srvURL, body)
	c2 := sessionCodeFromRaw(t, raw2)
	if c2 != 150 {
		t.Fatalf("same device refresh code %d want 150", c2)
	}
}

func TestSessionDualQuotaDeviceDistinctP958(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE instances SET device_limit = 2, concurrency_limit = 100 WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")

	postWithIP := func(ip string) int {
		t.Helper()
		_, raw := postSessionWithRequest(t, srvURL, body, func(req *http.Request) {
			req.Header.Set("X-Forwarded-For", ip)
		})
		return sessionCodeFromRaw(t, raw)
	}
	if c := postWithIP("203.0.113.10"); c != 150 {
		t.Fatalf("ip1 %d", c)
	}
	if c := postWithIP("203.0.113.11"); c != 150 {
		t.Fatalf("ip2 %d", c)
	}
	if c := postWithIP("203.0.113.12"); c != 0 {
		t.Fatalf("ip3 %d want 0", c)
	}
}