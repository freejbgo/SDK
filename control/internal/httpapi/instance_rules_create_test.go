package httpapi_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"
)

func postInstanceRule(t *testing.T, srvURL, token, instanceID string, body []byte) *http.Response {
	req, err := http.NewRequest(http.MethodPost, srvURL+"/v1/instances/"+instanceID+"/rules", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Content-Type", "application/json")
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("post: %v", err)
	}
	return resp
}

func TestPostInstanceRuleSuccess(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	create := postInstance(t, srvURL, token, []byte(`{"name":"rule-host"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	body := []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0))
	resp := postInstanceRule(t, srvURL, token, created.ID, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		ID         string `json:"id"`
		Name       string `json:"name"`
		LocalPort  int    `json:"localPort"`
		NodePort   int    `json:"nodePort"`
		OriginHost string `json:"originHost"`
		OriginPort int    `json:"originPort"`
		CreatedAt  string `json:"createdAt"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if out.ID == "" || out.Name != "game" || out.LocalPort != testLocalRulePort0 || out.OriginHost != "203.0.113.10" || out.OriginPort != 7000 {
		t.Fatalf("response: %+v", out)
	}
	if out.NodePort < testForwardNodePortMin || out.NodePort > testForwardNodePortMax {
		t.Fatalf("nodePort: %d", out.NodePort)
	}
	if out.CreatedAt == "" {
		t.Fatalf("missing createdAt")
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore+1 {
		t.Fatalf("config_epoch: before=%d after=%d", epochBefore, epochAfter)
	}

	var storedNodePort int
	if err := pool.QueryRow(ctx, "SELECT node_port FROM forward_rules WHERE id = $1", out.ID).Scan(&storedNodePort); err != nil {
		t.Fatalf("row: %v", err)
	}
	if storedNodePort != out.NodePort {
		t.Fatalf("stored node_port: %d", storedNodePort)
	}
}
