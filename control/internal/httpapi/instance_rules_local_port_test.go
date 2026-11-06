package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestPostInstanceRuleLocalPortTaken(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"port-conflict"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	first := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"a","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer first.Body.Close()
	if first.StatusCode != http.StatusOK {
		t.Fatalf("first rule status: %d", first.StatusCode)
	}
	var firstOut struct {
		NodePort int `json:"nodePort"`
	}
	if err := json.NewDecoder(first.Body).Decode(&firstOut); err != nil {
		t.Fatalf("decode first: %v", err)
	}

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	second := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"b","localPort":%d,"originHost":"203.0.113.11","originPort":7001}`, testLocalRulePort0)))
	assertAPIError(t, second, http.StatusConflict, "local_port_taken")

	var ruleCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules WHERE instance_id = $1", created.ID).Scan(&ruleCount); err != nil {
		t.Fatalf("count: %v", err)
	}
	if ruleCount != 1 {
		t.Fatalf("rule count: %d", ruleCount)
	}

	var nodePorts int
	if err := pool.QueryRow(ctx, "SELECT COUNT(DISTINCT node_port) FROM forward_rules WHERE instance_id = $1", created.ID).Scan(&nodePorts); err != nil {
		t.Fatalf("node ports: %v", err)
	}
	if nodePorts != 1 {
		t.Fatalf("distinct node_port count: %d", nodePorts)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed after conflict: %d -> %d", epochBefore, epochAfter)
	}

	var storedNodePort int
	if err := pool.QueryRow(ctx, "SELECT node_port FROM forward_rules WHERE instance_id = $1", created.ID).Scan(&storedNodePort); err != nil {
		t.Fatalf("row: %v", err)
	}
	if storedNodePort != firstOut.NodePort {
		t.Fatalf("node_port changed: was %d now %d", firstOut.NodePort, storedNodePort)
	}
}
