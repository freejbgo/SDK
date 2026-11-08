package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func TestSessionQuotaBlocksSecondDeviceP907(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE instances SET device_limit = 1, concurrency_limit = 100 WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)
	resp1, raw1 := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", "0.1.0"))
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp1, raw1, before)

	afterFirst := sessionCount(t, pool, ctx)
	if afterFirst != before+1 {
		t.Fatalf("sessions after first=%d want %d", afterFirst, before+1)
	}

	resp2, raw2 := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", "0.1.0"))
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status2=%d", resp2.StatusCode)
	}
	var out struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(raw2, &out); err != nil {
		t.Fatalf("json: %v", err)
	}
	if out.Code != 0 {
		t.Fatalf("second code=%d want 0", out.Code)
	}
	if after := sessionCount(t, pool, ctx); after != afterFirst {
		t.Fatalf("sessions after second=%d want %d", after, afterFirst)
	}
}

func TestSessionQuotaConcurrencyLimitP907(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE instances SET device_limit = 10, concurrency_limit = 1 WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)
	resp1, raw1 := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "android", "0.1.0"))
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp1, raw1, before)

	_, raw2 := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "android", "0.1.0"))
	var out struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(raw2, &out); err != nil {
		t.Fatalf("json: %v", err)
	}
	if out.Code != 0 {
		t.Fatalf("second code=%d want 0", out.Code)
	}
}
