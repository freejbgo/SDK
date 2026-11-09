package httpapi_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

const testMaxAPIBodyBytes = 1 << 20

func oversizedJSONStringField(t *testing.T, field string) []byte {
	t.Helper()
	padding := strings.Repeat("a", testMaxAPIBodyBytes)
	m := map[string]string{field: padding}
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	return raw
}

func TestSessionBodyTooLargeP943(t *testing.T) {
	_, srvURL, _, _ := setupSessionBootstrap150Fixtures(t)
	padding := strings.Repeat("a", testMaxAPIBodyBytes)
	body := []byte(`{"instanceId":"00000000-0000-4000-8000-000000000001","key":"` + padding + `"}`)
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/session", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	defer resp.Body.Close()
	assertAPIError(t, resp, http.StatusRequestEntityTooLarge, "body_too_large")
}

func TestNodeHeartbeatBodyTooLargeP943(t *testing.T) {
	_, srvURL, _, secret, _ := setupHeartbeatNode(t, "node-p943-body")
	body := oversizedJSONStringField(t, "spkiSha256")
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	defer resp.Body.Close()
	assertAPIError(t, resp, http.StatusRequestEntityTooLarge, "body_too_large")
}
