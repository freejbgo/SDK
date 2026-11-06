package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
)

func decodeHeartbeatServices(t *testing.T, raw []byte) []struct {
	Name        string `json:"name"`
	ListenPort  int    `json:"listenPort"`
	OriginHost  string `json:"originHost"`
	OriginPort  int    `json:"originPort"`
	InstanceID  string `json:"instanceId"`
	ClientCaPem string `json:"clientCaPem"`
} {
	t.Helper()
	var out struct {
		Services []struct {
			Name        string `json:"name"`
			ListenPort  int    `json:"listenPort"`
			OriginHost  string `json:"originHost"`
			OriginPort  int    `json:"originPort"`
			InstanceID  string `json:"instanceId"`
			ClientCaPem string `json:"clientCaPem"`
		} `json:"services"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode heartbeat: %v body=%s", err, raw)
	}
	if out.Services == nil {
		t.Fatal("services field missing")
	}
	return out.Services
}

func heartbeatOriginHosts(services []struct {
	Name        string `json:"name"`
	ListenPort  int    `json:"listenPort"`
	OriginHost  string `json:"originHost"`
	OriginPort  int    `json:"originPort"`
	InstanceID  string `json:"instanceId"`
	ClientCaPem string `json:"clientCaPem"`
}) []string {
	hosts := make([]string, 0, len(services))
	for _, s := range services {
		hosts = append(hosts, s.OriginHost)
	}
	return hosts
}

func TestNodeHeartbeatServicesActiveRuleP458(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-svc-p458@example.com")

	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p458", "node-p458.example")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "hb-inst-p458")

	ruleBody := []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.50","originPort":7000}`, testLocalRulePort0))
	respRule := postInstanceRule(t, srvURL, custToken, instanceID, ruleBody)
	defer respRule.Body.Close()
	if respRule.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(respRule.Body)
		t.Fatalf("rule status: %d body=%s", respRule.StatusCode, raw)
	}
	var ruleOut struct {
		ID       string `json:"id"`
		NodePort int    `json:"nodePort"`
	}
	if err := json.NewDecoder(respRule.Body).Decode(&ruleOut); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	bodyBytes, err := json.Marshal(map[string]any{
		"configEpoch":    1,
		"gostOk":         true,
		"listeningPorts": []int{ruleOut.NodePort},
		"spkiSha256":     "",
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", bodyBytes, true)
	raw, err := io.ReadAll(resp.Body)
	resp.Body.Close()
	if err != nil {
		t.Fatalf("read: %v", err)
	}
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}

	services := decodeHeartbeatServices(t, raw)
	if len(services) != 1 {
		t.Fatalf("services len: %d", len(services))
	}
	svc := services[0]
	if svc.ListenPort != ruleOut.NodePort {
		t.Fatalf("listenPort: %d want %d", svc.ListenPort, ruleOut.NodePort)
	}
	if svc.OriginHost != "203.0.113.50" || svc.OriginPort != 7000 {
		t.Fatalf("origin: %+v", svc)
	}
	if svc.InstanceID != strings.ToLower(instanceID) {
		t.Fatalf("instanceId: %q", svc.InstanceID)
	}
	wantName := "rule-" + strings.ToLower(ruleOut.ID)
	if svc.Name != wantName {
		t.Fatalf("name: %q want %q", svc.Name, wantName)
	}
	if !strings.Contains(svc.ClientCaPem, "BEGIN CERTIFICATE") {
		t.Fatalf("clientCaPem missing cert: %q", svc.ClientCaPem)
	}
	if strings.Contains(svc.ClientCaPem, "PRIVATE KEY") {
		t.Fatal("clientCaPem contains private key")
	}
}

func TestNodeHeartbeatServicesNoRulesEmptyArrayP458(t *testing.T) {
	_, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p458-empty", "node-p458-empty.example")

	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", validHeartbeatJSON(), true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	services := decodeHeartbeatServices(t, raw)
	if len(services) != 0 {
		t.Fatalf("services: %+v", services)
	}
}

func TestNodeHeartbeatServicesSkipsDisabledInstanceP459(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-svc-p459@example.com")
	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p459", "node-p459.example")

	disabledInst := createCustomerInstanceID(t, srvURL, custToken, "disabled-p459")
	resp := postInstanceRule(t, srvURL, custToken, disabledInst, []byte(fmt.Sprintf(`{"name":"off","localPort":%d,"originHost":"origin-disabled.example","originPort":7000}`, testLocalRulePort1)))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("disabled rule status: %d", resp.StatusCode)
	}
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'disabled', expire_at = '2099-01-01T00:00:00Z'::timestamptz WHERE id = $1`, disabledInst); err != nil {
		t.Fatalf("disable: %v", err)
	}

	activeInst := createCustomerInstanceID(t, srvURL, custToken, "active-p459")
	resp = postInstanceRule(t, srvURL, custToken, activeInst, []byte(fmt.Sprintf(`{"name":"on","localPort":%d,"originHost":"origin-9f3c.example","originPort":7000}`, testLocalRulePort2)))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("active rule status: %d", resp.StatusCode)
	}

	resp = postNodeHeartbeat(t, srvURL, secret, "application/json", validHeartbeatJSON(), true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("heartbeat status: %d body=%s", resp.StatusCode, raw)
	}
	hosts := heartbeatOriginHosts(decodeHeartbeatServices(t, raw))
	for _, h := range hosts {
		if h == "origin-disabled.example" {
			t.Fatalf("disabled rule present: %v", hosts)
		}
	}
	found := false
	for _, h := range hosts {
		if h == "origin-9f3c.example" {
			found = true
		}
	}
	if !found {
		t.Fatalf("active rule missing: %v", hosts)
	}
}

func TestNodeHeartbeatServicesSkipsExpiredStatusP460(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-svc-p460@example.com")
	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p460", "node-p460.example")

	expiredInst := createCustomerInstanceID(t, srvURL, custToken, "expired-p460")
	resp := postInstanceRule(t, srvURL, custToken, expiredInst, []byte(fmt.Sprintf(`{"name":"exp","localPort":%d,"originHost":"origin-expired.example","originPort":7000}`, testLocalRulePort3)))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("expired rule status: %d", resp.StatusCode)
	}
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'expired', expire_at = '2099-01-01T00:00:00Z'::timestamptz WHERE id = $1`, expiredInst); err != nil {
		t.Fatalf("expire status: %v", err)
	}

	activeInst := createCustomerInstanceID(t, srvURL, custToken, "active-p460")
	resp = postInstanceRule(t, srvURL, custToken, activeInst, []byte(fmt.Sprintf(`{"name":"on","localPort":%d,"originHost":"origin-9f3c.example","originPort":7000}`, testLocalRulePort4)))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("active rule status: %d", resp.StatusCode)
	}

	resp = postNodeHeartbeat(t, srvURL, secret, "application/json", validHeartbeatJSON(), true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	hosts := heartbeatOriginHosts(decodeHeartbeatServices(t, raw))
	for _, h := range hosts {
		if h == "origin-expired.example" {
			t.Fatalf("expired-status rule present: %v", hosts)
		}
	}
	if !containsString(hosts, "origin-9f3c.example") {
		t.Fatalf("active rule missing: %v", hosts)
	}
}

func TestNodeHeartbeatServicesSkipsPastExpireAtP461(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "hb-svc-p461@example.com")
	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-p461", "node-p461.example")

	dueInst := createCustomerInstanceID(t, srvURL, custToken, "due-p461")
	resp := postInstanceRule(t, srvURL, custToken, dueInst, []byte(fmt.Sprintf(`{"name":"due","localPort":%d,"originHost":"origin-due.example","originPort":7000}`, testLocalRulePort5)))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("due rule status: %d", resp.StatusCode)
	}
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'active', expire_at = '2020-01-01T00:00:00Z'::timestamptz WHERE id = $1`, dueInst); err != nil {
		t.Fatalf("expire_at: %v", err)
	}

	activeInst := createCustomerInstanceID(t, srvURL, custToken, "active-p461")
	resp = postInstanceRule(t, srvURL, custToken, activeInst, []byte(fmt.Sprintf(`{"name":"on","localPort":%d,"originHost":"origin-9f3c.example","originPort":7000}`, testLocalRulePort6)))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("active rule status: %d", resp.StatusCode)
	}

	resp = postNodeHeartbeat(t, srvURL, secret, "application/json", validHeartbeatJSON(), true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	hosts := heartbeatOriginHosts(decodeHeartbeatServices(t, raw))
	for _, h := range hosts {
		if h == "origin-due.example" {
			t.Fatalf("past expire rule present: %v", hosts)
		}
	}
	if !containsString(hosts, "origin-9f3c.example") {
		t.Fatalf("active rule missing: %v", hosts)
	}
}

func containsString(list []string, want string) bool {
	for _, s := range list {
		if s == want {
			return true
		}
	}
	return false
}
