package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
)

func getInstanceRules(t *testing.T, srvURL, token, instanceID string) *http.Response {
	req, err := http.NewRequest(http.MethodGet, srvURL+"/v1/instances/"+instanceID+"/rules", nil)
	if err != nil {
		t.Fatalf("request: %v", err)
	}
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := controlTestHTTPClient.Do(req)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	return resp
}

func TestGetInstanceRulesListsCanonicalIPv6Origin(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"rules-list-origin"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if _, err := pool.Exec(ctx, `
		INSERT INTO forward_rules (instance_id, name, local_port, node_port, origin_host, origin_port)
		VALUES ($1, 'seed', testListOriginSeedLocalPort, testGlobalLimitNodePortBase, '2001:db8::1', 7000)
	`, created.ID); err != nil {
		t.Fatalf("insert: %v", err)
	}

	resp := getInstanceRules(t, srvURL, token, created.ID)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status: %d", resp.StatusCode)
	}
	var out struct {
		Items []struct {
			OriginHost string `json:"originHost"`
		} `json:"items"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 1 {
		t.Fatalf("items len: %d", len(out.Items))
	}
	if out.Items[0].OriginHost != "2001:db8::1" {
		t.Fatalf("originHost: %q", out.Items[0].OriginHost)
	}
}
