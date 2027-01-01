package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func postSessionRelease(t *testing.T, srvURL, instanceID, keyPlain, certSerial string) (*http.Response, []byte) {
	t.Helper()
	body, err := json.Marshal(map[string]string{
		"instanceId": instanceID,
		"key":        keyPlain,
		"certSerial": certSerial,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/session/release", bytes.NewReader(body))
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

func TestSessionReleaseAllowsSecondBootstrap(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE instances SET device_limit = 1, concurrency_limit = 100 WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)
	resp1, raw1 := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", "0.1.0"))
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp1, raw1, before)

	var first struct {
		Code       int    `json:"code"`
		CertSerial string `json:"certSerial"`
	}
	if err := json.Unmarshal(raw1, &first); err != nil {
		t.Fatalf("json: %v", err)
	}
	if first.CertSerial == "" {
		t.Fatal("missing certSerial in bootstrap 150")
	}

	resp2, raw2 := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", "0.1.0"))
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("status2=%d", resp2.StatusCode)
	}
	var block struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(raw2, &block); err != nil {
		t.Fatalf("json: %v", err)
	}
	if block.Code != 0 {
		t.Fatalf("second bootstrap code=%d want 0", block.Code)
	}

	respRel, _ := postSessionRelease(t, srvURL, instanceID, keyPlain, first.CertSerial)
	if respRel.StatusCode != http.StatusOK {
		t.Fatalf("release status=%d", respRel.StatusCode)
	}

	resp3, raw3 := postSession(t, srvURL, sessionBody(instanceID, keyPlain, "windows", "0.1.0"))
	assertSessionBootstrap150TwoPlaces(t, pool, ctx, resp3, raw3, sessionCount(t, pool, ctx))
}