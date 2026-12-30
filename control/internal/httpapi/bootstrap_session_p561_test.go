package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func setupSessionBootstrap150Fixtures(t *testing.T) (pool *pgxpool.Pool, srvURL, instanceID, keyPlain string) {
	t.Helper()
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-p561@example.com")

	nodeID, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p561", "node-p561.example")
	instanceID, keyPlain = createInstanceWithKey(t, srvURL, custToken)

	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"origin-9f3c.example","originPort":7000}`, testLocalRulePort0)))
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

	spki := strings.Repeat("d", 64)
	hbBody, err := json.Marshal(map[string]any{
		"configEpoch":    1,
		"gostOk":         true,
		"listeningPorts": []int{ruleOut.NodePort},
		"spkiSha256":     spki,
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

	trustResp := postOperatorNodeTrust(t, srvURL, opToken, nodeID)
	trustRaw, _ := io.ReadAll(trustResp.Body)
	trustResp.Body.Close()
	if trustResp.StatusCode != http.StatusNoContent {
		t.Fatalf("trust status: %d body=%s", trustResp.StatusCode, trustRaw)
	}
	return pool, srvURL, instanceID, keyPlain
}

func setupSessionBootstrap150WithNodeBody(t *testing.T, nodeBody []byte) (pool *pgxpool.Pool, srvURL, opToken, nodeID, instanceID, keyPlain string) {
	t.Helper()
	pool, srvURL, opToken = setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-bootstrap@example.com")

	respNode := postOperatorNode(t, srvURL, opToken, nodeBody)
	defer respNode.Body.Close()
	if respNode.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(respNode.Body)
		t.Fatalf("node status: %d body=%s", respNode.StatusCode, raw)
	}
	var nodeOut struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	if err := json.NewDecoder(respNode.Body).Decode(&nodeOut); err != nil {
		t.Fatalf("decode node: %v", err)
	}

	instanceID, keyPlain = createInstanceWithKey(t, srvURL, custToken)
	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"origin-9f3c.example","originPort":7000}`, testLocalRulePort0)))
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

	sessionHeartbeatAndTrust(t, srvURL, opToken, nodeOut.ID, nodeOut.Secret, ruleOut.NodePort, strings.Repeat("f", 64))
	return pool, srvURL, opToken, nodeOut.ID, instanceID, keyPlain
}

func sessionHeartbeatAndTrust(t *testing.T, srvURL, opToken, nodeID, secret string, nodePort int, spki string) {
	t.Helper()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeID, secret, []int{nodePort}, spki)
}

func sessionHeartbeatAndTrustPorts(t *testing.T, srvURL, opToken, nodeID, secret string, ports []int, spki string) {
	t.Helper()
	hbBody, err := json.Marshal(map[string]any{
		"configEpoch":    1,
		"gostOk":         true,
		"listeningPorts": ports,
		"spkiSha256":     spki,
	})
	if err != nil {
		t.Fatalf("marshal heartbeat: %v", err)
	}
	hbResp := postNodeHeartbeat(t, srvURL, secret, "application/json", hbBody, true)
	hbResp.Body.Close()
	if hbResp.StatusCode != http.StatusOK {
		t.Fatalf("heartbeat status: %d", hbResp.StatusCode)
	}
	trustResp := postOperatorNodeTrust(t, srvURL, opToken, nodeID)
	trustResp.Body.Close()
	if trustResp.StatusCode != http.StatusNoContent {
		t.Fatalf("trust status: %d", trustResp.StatusCode)
	}
}

func decodeSession150DialAddrs(t *testing.T, raw []byte) []string {
	t.Helper()
	var out struct {
		Code         int `json:"code"`
		AccessPoints []struct {
			DialAddr string `json:"dialAddr"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if out.Code != 150 {
		t.Fatalf("code: %d body=%s", out.Code, raw)
	}
	addrs := make([]string, 0, len(out.AccessPoints))
	for _, ap := range out.AccessPoints {
		addrs = append(addrs, ap.DialAddr)
	}
	return addrs
}

func TestSessionOmitsOriginP561(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	body, _ := json.Marshal(map[string]any{
		"instanceId": instanceID,
		"key":        keyPlain,
		"platform":   "windows",
		"sdkVersion": "0.1.0",
	})
	resp, raw := postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	if strings.Contains(string(raw), "origin-9f3c.example") {
		t.Fatalf("response must omit origin host: %s", raw)
	}

	var out struct {
		Code          int              `json:"code"`
		Rules         []map[string]any `json:"rules"`
		AccessPoints  []map[string]any `json:"accessPoints"`
		ClientCertPem string           `json:"clientCertPem"`
		ClientKeyPem  string           `json:"clientKeyPem"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	if out.Code != 150 {
		t.Fatalf("code: %d body=%s", out.Code, raw)
	}
	if len(out.Rules) == 0 || len(out.AccessPoints) == 0 {
		t.Fatalf("rules/accessPoints: %s", raw)
	}
	if !strings.Contains(out.ClientCertPem, "BEGIN CERTIFICATE") {
		t.Fatalf("clientCertPem missing: %q", out.ClientCertPem)
	}
	if !strings.Contains(out.ClientKeyPem, "BEGIN PRIVATE KEY") {
		t.Fatalf("clientKeyPem missing: %q", out.ClientKeyPem)
	}
	after := sessionCount(t, pool, ctx)
	if after != before+1 {
		t.Fatalf("sessions: before=%d after=%d", before, after)
	}
}
