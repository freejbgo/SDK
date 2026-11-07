package httpapi_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func putInstanceRule(t *testing.T, srvURL, token, instanceID, ruleID string, body []byte) *http.Response {
	req, err := http.NewRequest(http.MethodPut, srvURL+"/v1/instances/"+instanceID+"/rules/"+ruleID, bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("put: %v", err)
	}
	return resp
}

func TestPutInstanceRuleRejectsLocalPort(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"put-ports"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer resp.Body.Close()
	var rule struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rule); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	body, err := json.Marshal(map[string]interface{}{
		"name":       "game",
		"localPort":  testLocalRulePort0,
		"originHost": "203.0.113.10",
		"originPort": 7000,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	put := putInstanceRule(t, srvURL, token, created.ID, rule.ID, body)
	assertInvalidBody(t, put)
}

func TestPutInstanceRuleRejectsNodePort(t *testing.T) {
	_, srvURL, token, _ := setupCustomerHTTPServer(t)

	create := postInstance(t, srvURL, token, []byte(`{"name":"put-node-port"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer resp.Body.Close()
	var rule struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rule); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	body, err := json.Marshal(map[string]interface{}{
		"name":       "game",
		"nodePort":   testGlobalLimitNodePortBase,
		"originHost": "203.0.113.10",
		"originPort": 7000,
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	put := putInstanceRule(t, srvURL, token, created.ID, rule.ID, body)
	assertInvalidBody(t, put)
}
