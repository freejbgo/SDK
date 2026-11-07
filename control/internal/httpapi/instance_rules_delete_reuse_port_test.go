package httpapi_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func deleteInstanceRule(t *testing.T, srvURL, token, instanceID, ruleID string) *http.Response {
	req, err := http.NewRequest(http.MethodDelete, srvURL+"/v1/instances/"+instanceID+"/rules/"+ruleID, nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("delete: %v", err)
	}
	return resp
}

func TestDeleteRuleReusesLowestFreedNodePort(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"reuse-port"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp1 := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"first","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer resp1.Body.Close()
	var rule1 struct {
		ID       string `json:"id"`
		NodePort int    `json:"nodePort"`
	}
	if err := json.NewDecoder(resp1.Body).Decode(&rule1); err != nil {
		t.Fatalf("decode rule1: %v", err)
	}

	resp2 := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"second","localPort":%d,"originHost":"203.0.113.11","originPort":7000}`, testLocalRulePort1)))
	defer resp2.Body.Close()
	var rule2 struct {
		NodePort int `json:"nodePort"`
	}
	if err := json.NewDecoder(resp2.Body).Decode(&rule2); err != nil {
		t.Fatalf("decode rule2: %v", err)
	}
	if rule2.NodePort <= rule1.NodePort {
		t.Fatalf("expected ascending node ports: %d then %d", rule1.NodePort, rule2.NodePort)
	}

	del := deleteInstanceRule(t, srvURL, token, created.ID, rule1.ID)
	defer del.Body.Close()
	if del.StatusCode != http.StatusNoContent {
		t.Fatalf("delete status: %d", del.StatusCode)
	}

	resp3 := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"third","localPort":%d,"originHost":"203.0.113.12","originPort":7000}`, testLocalRulePort2)))
	defer resp3.Body.Close()
	if resp3.StatusCode != http.StatusOK {
		t.Fatalf("create third: %d", resp3.StatusCode)
	}
	var rule3 struct {
		NodePort int `json:"nodePort"`
	}
	if err := json.NewDecoder(resp3.Body).Decode(&rule3); err != nil {
		t.Fatalf("decode rule3: %v", err)
	}
	if rule3.NodePort != rule1.NodePort {
		t.Fatalf("reused node_port: got %d want %d", rule3.NodePort, rule1.NodePort)
	}
}
