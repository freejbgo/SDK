package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

func TestSessionQualifiedNodeCode0P560(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p560@example.com")

	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p560", "node-p560.example")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)

	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(`{"name":"game","localPort":15000,"originHost":"203.0.113.50","originPort":7000}`))
	defer respRule.Body.Close()
	if respRule.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(respRule.Body)
		t.Fatalf("rule status: %d body=%s", respRule.StatusCode, raw)
	}
	var ruleOut struct {
		NodePort int `json:"nodePort"`
	}
	if err := json.NewDecoder(respRule.Body).Decode(&ruleOut); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	hbBody, err := json.Marshal(map[string]any{
		"configEpoch":    1,
		"gostOk":         true,
		"listeningPorts": []int{ruleOut.NodePort},
		"spkiSha256":     "",
	})
	if err != nil {
		t.Fatalf("marshal heartbeat: %v", err)
	}
	hbResp := postNodeHeartbeat(t, srvURL, secret, "application/json", hbBody, true)
	hbRaw, _ := io.ReadAll(hbResp.Body)
	hbResp.Body.Close()
	if hbResp.StatusCode != http.StatusOK {
		t.Fatalf("heartbeat status: %d body=%s", hbResp.StatusCode, hbRaw)
	}
	services := decodeHeartbeatServices(t, hbRaw)
	if len(services) != 1 {
		t.Fatalf("expected qualified node with one service, got %d", len(services))
	}

	before := sessionCount(t, pool, ctx)
	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	assertSessionBootstrapCode0TwoPlaces(t, pool, ctx, resp, raw, before)
}
