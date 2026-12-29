package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
	"shield/control/internal/ca"
)

func TestNodeHeartbeatServiceNameFixedRuleIDP462(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-p462@example.com")
	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p462", "node-p462.example")

	instanceID := createCustomerInstanceID(t, srvURL, custToken, "inst-p462")
	instUUID, err := uuid.Parse(instanceID)
	if err != nil {
		t.Fatalf("instance id: %v", err)
	}
	ruleID := uuid.MustParse("abcdefab-cdef-4abc-8def-abcdefabcdef")
	var nodePort int
	if err := pool.QueryRow(ctx, `SELECT COALESCE(MAX(node_port), $1) + 1 FROM forward_rules`, testListenPortBelowForwardRange).Scan(&nodePort); err != nil {
		t.Fatalf("node_port: %v", err)
	}
	insertTestInstanceRule(t, pool, ctx, instUUID, ruleID, testLocalRulePort0, nodePort, mustNowUTC(t))

	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", validHeartbeatJSON(), true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	services := decodeHeartbeatServices(t, raw)
	if len(services) != 1 {
		t.Fatalf("services: %d", len(services))
	}
	want := "rule-abcdefab-cdef-4abc-8def-abcdefabcdef"
	if services[0].Name != want {
		t.Fatalf("name: %q want %q", services[0].Name, want)
	}
}

func TestNodeHeartbeatClientCaPemStableAcrossHeartbeatsP463(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-p463@example.com")
	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p463", "node-p463.example")

	instanceID := createCustomerInstanceID(t, srvURL, custToken, "inst-p463")
	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	respRule.Body.Close()
	if respRule.StatusCode != http.StatusOK {
		t.Fatalf("rule status: %d", respRule.StatusCode)
	}

	first := heartbeatResponseRaw(t, srvURL, secret)
	second := heartbeatResponseRaw(t, srvURL, secret)
	pem1 := decodeHeartbeatServices(t, first)[0].ClientCaPem
	pem2 := decodeHeartbeatServices(t, second)[0].ClientCaPem
	if pem1 == "" || pem2 == "" {
		t.Fatal("empty clientCaPem")
	}
	if pem1 != pem2 {
		t.Fatal("clientCaPem changed between heartbeats")
	}
}

func TestNodeHeartbeatClientCaPemMatchesInstanceFileP464(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-p464@example.com")
	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p464", "node-p464.example")

	instanceID := createCustomerInstanceID(t, srvURL, custToken, "inst-p464")
	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	respRule.Body.Close()
	if respRule.StatusCode != http.StatusOK {
		t.Fatalf("rule status: %d", respRule.StatusCode)
	}

	caBase, err := ca.Dir()
	if err != nil {
		t.Fatalf("ca dir: %v", err)
	}
	filePEM, err := os.ReadFile(ca.InstanceCertPath(caBase, strings.ToLower(instanceID)))
	if err != nil {
		t.Fatalf("read cert: %v", err)
	}

	raw := heartbeatResponseRaw(t, srvURL, secret)
	services := decodeHeartbeatServices(t, raw)
	if services[0].ClientCaPem != string(filePEM) {
		t.Fatal("clientCaPem bytes differ from instance .crt file")
	}
}

func TestNodeHeartbeatDualStackNodeOneServiceNoAddrP465(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-p465@example.com")

	nodeBody := []byte(`{
		"name":"node-p465",
		"host":"node-p465.example",
		"dialAddrs":["203.0.113.10"],
		"egressIps":["203.0.113.11"],
		"dialAddrs6":["2001:db8::1"],
		"egressIps6":["2001:db8::2"],
		"region":"cn",
		"isp":""
	}`)
	respNode := postOperatorNode(t, srvURL, opToken, nodeBody)
	defer respNode.Body.Close()
	if respNode.StatusCode != http.StatusOK {
		t.Fatalf("node status: %d", respNode.StatusCode)
	}
	var nodeOut struct {
		Secret string `json:"secret"`
	}
	if err := json.NewDecoder(respNode.Body).Decode(&nodeOut); err != nil {
		t.Fatalf("decode node: %v", err)
	}

	instanceID := createCustomerInstanceID(t, srvURL, custToken, "inst-p465")
	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer respRule.Body.Close()
	if respRule.StatusCode != http.StatusOK {
		t.Fatalf("rule status: %d", respRule.StatusCode)
	}
	var ruleOut struct {
		NodePort int `json:"nodePort"`
	}
	if err := json.NewDecoder(respRule.Body).Decode(&ruleOut); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	raw := heartbeatResponseRaw(t, srvURL, nodeOut.Secret)
	var envelope struct {
		Services []json.RawMessage `json:"services"`
	}
	if err := json.Unmarshal(raw, &envelope); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(envelope.Services) != 1 {
		t.Fatalf("services len: %d", len(envelope.Services))
	}
	var svc map[string]json.RawMessage
	if err := json.Unmarshal(envelope.Services[0], &svc); err != nil {
		t.Fatalf("service: %v", err)
	}
	if _, ok := svc["addr"]; ok {
		t.Fatal("service contains addr field")
	}
	var listenPort int
	if err := json.Unmarshal(svc["listenPort"], &listenPort); err != nil {
		t.Fatalf("listenPort: %v", err)
	}
	if listenPort != ruleOut.NodePort {
		t.Fatalf("listenPort: %d want %d", listenPort, ruleOut.NodePort)
	}
}

func TestNodeHeartbeatServiceOriginHostIPv6TextP466(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-p466@example.com")
	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p466", "node-p466.example")

	instanceID := createCustomerInstanceID(t, srvURL, custToken, "inst-p466")
	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"2001:db8::1","originPort":7000}`, testLocalRulePort0)))
	respRule.Body.Close()
	if respRule.StatusCode != http.StatusOK {
		t.Fatalf("rule status: %d", respRule.StatusCode)
	}

	raw := heartbeatResponseRaw(t, srvURL, secret)
	services := decodeHeartbeatServices(t, raw)
	if len(services) == 0 {
		t.Fatal("no services")
	}
	if services[0].OriginHost != "2001:db8::1" {
		t.Fatalf("originHost: %q", services[0].OriginHost)
	}
	if strings.Contains(services[0].OriginHost, "[") {
		t.Fatalf("originHost has brackets: %q", services[0].OriginHost)
	}
}

func TestNodeHeartbeatFullServicesWhenRequestEpochMatchesP467(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-p467@example.com")
	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p467", "node-p467.example")

	instanceID := createCustomerInstanceID(t, srvURL, custToken, "inst-p467")
	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	respRule.Body.Close()
	if respRule.StatusCode != http.StatusOK {
		t.Fatalf("rule status: %d", respRule.StatusCode)
	}

	var configEpoch int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&configEpoch); err != nil {
		t.Fatalf("epoch: %v", err)
	}
	body, err := json.Marshal(map[string]any{
		"configEpoch":    configEpoch,
		"gostOk":         true,
		"listeningPorts": []int{testNodePortA},
		"spkiSha256":     "",
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", body, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	services := decodeHeartbeatServices(t, raw)
	if len(services) != 1 {
		t.Fatalf("services: %+v", services)
	}
	if services[0].OriginHost != "203.0.113.10" {
		t.Fatalf("originHost: %q", services[0].OriginHost)
	}
}

func heartbeatResponseRaw(t *testing.T, srvURL, secret string) []byte {
	t.Helper()
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", validHeartbeatJSON(), true)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("heartbeat status: %d body=%s", resp.StatusCode, raw)
	}
	return raw
}

func mustNowUTC(t *testing.T) time.Time {
	t.Helper()
	return time.Now().UTC()
}
