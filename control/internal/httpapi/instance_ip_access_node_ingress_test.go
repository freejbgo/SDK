package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"shield/control/internal/ipaccess"
)

func putOperatorInstanceNodeIngressIPAccess(t *testing.T, srvURL, opToken, instanceID string, body []byte) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, srvURL+"/v1/operator/instances/"+instanceID+"/ip-access/node-ingress", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+opToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode
}

func putCustomerInstanceNodeIngressIPAccess(t *testing.T, srvURL, custToken, instanceID string, body []byte) int {
	t.Helper()
	req, err := http.NewRequest(http.MethodPut, srvURL+"/v1/instances/"+instanceID+"/ip-access/node-ingress", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	io.Copy(io.Discard, resp.Body)
	resp.Body.Close()
	return resp.StatusCode
}

func decodeHeartbeatIngressPolicy(t *testing.T, raw []byte) map[string]any {
	t.Helper()
	var out struct {
		Ingress map[string]any `json:"ingressIpPolicy"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode ingress: %v body=%s", err, raw)
	}
	if out.Ingress == nil {
		t.Fatal("ingressIpPolicy missing")
	}
	return out.Ingress
}

func TestNodeHeartbeatIngressPortPoliciesForInstanceOverride(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "inst-ing-pp@example.com")

	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-ing-pp", "node-ing-pp.example")
	instanceID, _ := createInstanceWithKey(t, srvURL, custToken)

	respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(
		`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`,
		testLocalRulePort0,
	)))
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

	putPlatformSessionIPAccess(t, srvURL, opToken, ipaccess.ModeOpen, nil)
	payload, _ := json.Marshal(map[string]any{
		"mode": ipaccess.ModeBlacklist, "entries": []string{"203.0.113.8/32"}, "geoRegions": []string{},
	})
	if st := putOperatorInstanceNodeIngressIPAccess(t, srvURL, opToken, instanceID, payload); st != http.StatusNoContent {
		t.Fatalf("put node ingress: %d", st)
	}

	hbBody, _ := json.Marshal(map[string]any{
		"configEpoch":    1,
		"gostOk":         true,
		"listeningPorts": []int{ruleOut.NodePort},
	})
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", hbBody, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("heartbeat: %d body=%s", resp.StatusCode, raw)
	}

	pol := decodeHeartbeatIngressPolicy(t, raw)
	if pol["mode"] != ipaccess.ModeOpen {
		t.Fatalf("top-level mode: %v", pol["mode"])
	}
	groups, ok := pol["portPolicies"].([]any)
	if !ok || len(groups) != 1 {
		t.Fatalf("portPolicies: %v", pol["portPolicies"])
	}
	g0, _ := groups[0].(map[string]any)
	if g0["mode"] != ipaccess.ModeBlacklist {
		t.Fatalf("group mode: %v", g0["mode"])
	}
	ports, _ := g0["ports"].([]any)
	if len(ports) != 1 {
		t.Fatalf("ports: %v", ports)
	}
	if int(ports[0].(float64)) != ruleOut.NodePort {
		t.Fatalf("port want %d got %v", ruleOut.NodePort, ports[0])
	}
	entries, _ := g0["entries"].([]any)
	if len(entries) != 1 || entries[0] != "203.0.113.8/32" {
		t.Fatalf("entries: %v", g0["entries"])
	}
}

func TestCustomerInstanceNodeIngressIPAccessGetPut(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "cust-ing@example.com")
	instanceID, _ := createInstanceWithKey(t, srvURL, custToken)

	putPlatformSessionIPAccess(t, srvURL, opToken, ipaccess.ModeOpen, nil)
	payload, _ := json.Marshal(map[string]any{
		"mode": ipaccess.ModeWhitelist, "entries": []string{"10.0.0.0/8"}, "geoRegions": []string{},
	})
	if st := putCustomerInstanceNodeIngressIPAccess(t, srvURL, custToken, instanceID, payload); st != http.StatusNoContent {
		t.Fatalf("customer put: %d", st)
	}

	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances/"+instanceID+"/ip-access/node-ingress", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("customer get: %d body=%s", resp.StatusCode, raw)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["mode"] != ipaccess.ModeWhitelist {
		t.Fatalf("mode: %v", body["mode"])
	}
}

func TestCustomerInstanceSessionIPAccessGetPut(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "cust-sess@example.com")
	instanceID, _ := createInstanceWithKey(t, srvURL, custToken)

	putPlatformSessionIPAccess(t, srvURL, opToken, ipaccess.ModeOpen, nil)
	payload, _ := json.Marshal(map[string]any{
		"mode": ipaccess.ModeBlacklist, "entries": []string{"198.51.100.0/24"}, "geoRegions": []string{},
	})
	if st := putCustomerInstanceSessionIPAccess(t, srvURL, custToken, instanceID, payload); st != http.StatusNoContent {
		t.Fatalf("customer put session: %d", st)
	}

	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances/"+instanceID+"/ip-access/session", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+custToken)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("customer get session: %d body=%s", resp.StatusCode, raw)
	}
	var body map[string]any
	if err := json.Unmarshal(raw, &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["mode"] != ipaccess.ModeBlacklist {
		t.Fatalf("mode: %v", body["mode"])
	}
}

func TestNodeHeartbeatIngressPortPoliciesTwoInstances(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "two-inst-ing@example.com")

	_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-two-ing", "node-two-ing.example")
	instA, _ := createInstanceWithKey(t, srvURL, custToken)
	instB, _ := createInstanceWithKey(t, srvURL, custToken)

	respA := postInstanceRule(t, srvURL, custToken, instA, []byte(fmt.Sprintf(
		`{"name":"game-a","localPort":%d,"originHost":"203.0.113.11","originPort":7000}`,
		testLocalRulePort0,
	)))
	defer respA.Body.Close()
	if respA.StatusCode != http.StatusOK {
		t.Fatalf("rule A: %d", respA.StatusCode)
	}
	var ruleA struct {
		NodePort int `json:"nodePort"`
	}
	if err := json.NewDecoder(respA.Body).Decode(&ruleA); err != nil {
		t.Fatalf("decode A: %v", err)
	}

	respB := postInstanceRule(t, srvURL, custToken, instB, []byte(fmt.Sprintf(
		`{"name":"game-b","localPort":%d,"originHost":"203.0.113.12","originPort":7000}`,
		testLocalRulePort1,
	)))
	defer respB.Body.Close()
	if respB.StatusCode != http.StatusOK {
		t.Fatalf("rule B: %d", respB.StatusCode)
	}
	var ruleB struct {
		NodePort int `json:"nodePort"`
	}
	if err := json.NewDecoder(respB.Body).Decode(&ruleB); err != nil {
		t.Fatalf("decode B: %v", err)
	}

	putPlatformSessionIPAccess(t, srvURL, opToken, ipaccess.ModeOpen, nil)
	bodyA, _ := json.Marshal(map[string]any{
		"mode": ipaccess.ModeBlacklist, "entries": []string{"203.0.113.8/32"}, "geoRegions": []string{},
	})
	bodyB, _ := json.Marshal(map[string]any{
		"mode": ipaccess.ModeWhitelist, "entries": []string{"10.0.0.0/8"}, "geoRegions": []string{},
	})
	if st := putOperatorInstanceNodeIngressIPAccess(t, srvURL, opToken, instA, bodyA); st != http.StatusNoContent {
		t.Fatalf("put A: %d", st)
	}
	if st := putOperatorInstanceNodeIngressIPAccess(t, srvURL, opToken, instB, bodyB); st != http.StatusNoContent {
		t.Fatalf("put B: %d", st)
	}

	hbBody, _ := json.Marshal(map[string]any{
		"configEpoch":    1,
		"gostOk":         true,
		"listeningPorts": []int{ruleA.NodePort, ruleB.NodePort},
	})
	resp := postNodeHeartbeat(t, srvURL, secret, "application/json", hbBody, true)
	raw, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("heartbeat: %d body=%s", resp.StatusCode, raw)
	}

	pol := decodeHeartbeatIngressPolicy(t, raw)
	groups, ok := pol["portPolicies"].([]any)
	if !ok || len(groups) != 2 {
		t.Fatalf("portPolicies: %v", pol["portPolicies"])
	}

	modes := map[string]bool{}
	for _, g := range groups {
		gm, _ := g.(map[string]any)
		modes[gm["mode"].(string)] = true
	}
	if !modes[ipaccess.ModeBlacklist] || !modes[ipaccess.ModeWhitelist] {
		t.Fatalf("modes: %v", modes)
	}
}

func putPlatformNodeIngress(t *testing.T, srvURL, opToken, mode string, entries []string) {
	t.Helper()
	putPlatformIPAccess(t, srvURL, opToken,
		map[string]any{"mode": ipaccess.ModeOpen, "entries": []string{}, "geoRegions": []string{}},
		map[string]any{"mode": ipaccess.ModeOpen, "entries": []string{}, "geoRegions": []string{}},
		map[string]any{"mode": mode, "entries": entries, "geoRegions": []string{}},
	)
}

// Table-style heartbeat JSON cases (legacy vs portPolicies).
func TestNodeHeartbeatIngressPolicyJSONShapes(t *testing.T) {
	t.Run("legacy_platform_blacklist_all_inherit", func(t *testing.T) {
		pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
		ctx := context.Background()
		enableRegistration(t, pool, ctx)
		custToken := registerCustomer(t, srvURL, "ing-legacy@example.com")
		_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-ing-leg", "node-ing-leg.example")
		instanceID, _ := createInstanceWithKey(t, srvURL, custToken)

		respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(
			`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`,
			testLocalRulePort0,
		)))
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

		putPlatformNodeIngress(t, srvURL, opToken, ipaccess.ModeBlacklist, []string{"198.51.100.0/24"})

		var stored string
		if err := pool.QueryRow(ctx, `SELECT ip_access_node_ingress_mode FROM instances WHERE id = $1`, instanceID).Scan(&stored); err != nil {
			t.Fatalf("instance mode: %v", err)
		}
		if stored != ipaccess.ModeInherit {
			t.Fatalf("default node ingress mode: %q", stored)
		}

		hbBody, _ := json.Marshal(map[string]any{
			"configEpoch":    1,
			"gostOk":         true,
			"listeningPorts": []int{ruleOut.NodePort},
		})
		resp := postNodeHeartbeat(t, srvURL, secret, "application/json", hbBody, true)
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("heartbeat: %d body=%s", resp.StatusCode, raw)
		}

		pol := decodeHeartbeatIngressPolicy(t, raw)
		if pol["mode"] != ipaccess.ModeBlacklist {
			t.Fatalf("mode: %v", pol["mode"])
		}
		if _, has := pol["portPolicies"]; has {
			t.Fatalf("expected legacy shape without portPolicies, got %v", pol)
		}
		entries, _ := pol["entries"].([]any)
		if len(entries) != 1 || entries[0] != "198.51.100.0/24" {
			t.Fatalf("entries: %v", pol["entries"])
		}
	})

	t.Run("instance_open_skips_platform_portPolicies_empty", func(t *testing.T) {
		pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
		ctx := context.Background()
		enableRegistration(t, pool, ctx)
		custToken := registerCustomer(t, srvURL, "ing-open@example.com")
		_, secret := createOperatorNodeWithSecret(t, srvURL, opToken, "node-ing-open", "node-ing-open.example")
		instanceID, _ := createInstanceWithKey(t, srvURL, custToken)

		respRule := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(
			`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`,
			testLocalRulePort0,
		)))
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

		putPlatformNodeIngress(t, srvURL, opToken, ipaccess.ModeBlacklist, []string{"198.51.100.0/24"})
		openBody, _ := json.Marshal(map[string]any{
			"mode": ipaccess.ModeOpen, "entries": []string{"1.2.3.4/32"}, "geoRegions": []string{},
		})
		if st := putOperatorInstanceNodeIngressIPAccess(t, srvURL, opToken, instanceID, openBody); st != http.StatusNoContent {
			t.Fatalf("put open: %d", st)
		}

		hbBody, _ := json.Marshal(map[string]any{
			"configEpoch":    1,
			"gostOk":         true,
			"listeningPorts": []int{ruleOut.NodePort},
		})
		resp := postNodeHeartbeat(t, srvURL, secret, "application/json", hbBody, true)
		raw, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("heartbeat: %d body=%s", resp.StatusCode, raw)
		}

		pol := decodeHeartbeatIngressPolicy(t, raw)
		if pol["mode"] != ipaccess.ModeOpen {
			t.Fatalf("mode: %v", pol["mode"])
		}
		groups, ok := pol["portPolicies"].([]any)
		if !ok {
			t.Fatalf("portPolicies type: %T", pol["portPolicies"])
		}
		if len(groups) != 0 {
			t.Fatalf("open override should clear port groups, got %v", groups)
		}
	})
}