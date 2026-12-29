package httpapi_test

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestSessionUsesNodeWithMostPortsP588(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServerWithCA(t)
	enableRegistration(t, pool, context.Background())
	custToken := registerCustomer(t, srvURL, "session-p588@example.com")

	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)

	type ruleInfo struct {
		id       string
		nodePort int
	}
	var rules []ruleInfo
	for i, spec := range []struct {
		name      string
		localPort int
	}{
		{"r1", testLocalRulePort0},
		{"r2", testLocalRulePort1},
		{"r3", testLocalRulePort2},
	} {
		body, _ := json.Marshal(map[string]any{
			"name":       spec.name,
			"localPort":  spec.localPort,
			"originHost": "origin-9f3c.example",
			"originPort": 7000 + i,
		})
		resp := postInstanceRule(t, srvURL, custToken, instanceID, body)
		if resp.StatusCode != http.StatusOK {
			raw, _ := io.ReadAll(resp.Body)
			t.Fatalf("rule %d status: %d body=%s", i, resp.StatusCode, raw)
		}
		var out struct {
			ID       string `json:"id"`
			NodePort int    `json:"nodePort"`
		}
		if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
			t.Fatalf("decode: %v", err)
		}
		resp.Body.Close()
		rules = append(rules, ruleInfo{id: strings.ToLower(out.ID), nodePort: out.NodePort})
	}

	respA := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p588-a",
		"host":"node-p588-a.example",
		"dialAddrs":["203.0.113.40"],
		"egressIps":["203.0.113.41"],
		"region":"cn",
		"isp":""
	}`))
	var nodeA struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respA.Body).Decode(&nodeA)
	respA.Body.Close()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeA.ID, nodeA.Secret,
		[]int{rules[0].nodePort, rules[1].nodePort}, strings.Repeat("a", 64))

	respB := postOperatorNode(t, srvURL, opToken, []byte(`{
		"name":"node-p588-b",
		"host":"node-p588-b.example",
		"dialAddrs":["203.0.113.50"],
		"egressIps":["203.0.113.51"],
		"region":"cn",
		"isp":""
	}`))
	var nodeB struct {
		ID     string `json:"id"`
		Secret string `json:"secret"`
	}
	json.NewDecoder(respB.Body).Decode(&nodeB)
	respB.Body.Close()
	sessionHeartbeatAndTrustPorts(t, srvURL, opToken, nodeB.ID, nodeB.Secret,
		[]int{rules[1].nodePort, rules[2].nodePort}, strings.Repeat("b", 64))

	raw := postSession150Response(t, srvURL, instanceID, keyPlain, nil)
	var out struct {
		Rules []struct {
			ID string `json:"id"`
		} `json:"rules"`
		AccessPoints []struct {
			Host     string `json:"host"`
			DialAddr string `json:"dialAddr"`
		} `json:"accessPoints"`
	}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("decode: %v body=%s", err, raw)
	}
	wantRuleIDs := []string{rules[1].id, rules[2].id}
	if len(out.Rules) != 2 {
		t.Fatalf("rules: %s", raw)
	}
	for i, want := range wantRuleIDs {
		if out.Rules[i].ID != want {
			t.Fatalf("rule[%d]: %q want %q body=%s", i, out.Rules[i].ID, want, raw)
		}
	}
	if len(out.AccessPoints) != 1 {
		t.Fatalf("accessPoints: %s", raw)
	}
	if out.AccessPoints[0].Host != "node-p588-b.example" {
		t.Fatalf("host: %q", out.AccessPoints[0].Host)
	}
	if out.AccessPoints[0].DialAddr != "203.0.113.50" {
		t.Fatalf("dialAddr: %q", out.AccessPoints[0].DialAddr)
	}
}
