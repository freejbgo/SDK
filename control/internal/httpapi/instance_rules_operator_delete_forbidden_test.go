package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestDeleteInstanceRulesOperatorForbidden(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "rules-del-op@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "rules-del")

	resp := postInstanceRule(t, srvURL, custToken, instanceID, []byte(fmt.Sprintf(`{"name":"svc","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer resp.Body.Close()
	var rule struct {
		ID       string `json:"id"`
		NodePort int    `json:"nodePort"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rule); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	del := deleteInstanceRule(t, srvURL, opToken, instanceID, rule.ID)
	assertAPIError(t, del, http.StatusForbidden, "forbidden")

	var nodePort int
	if err := pool.QueryRow(ctx, "SELECT node_port FROM forward_rules WHERE id = $1", rule.ID).Scan(&nodePort); err != nil {
		t.Fatalf("row: %v", err)
	}
	if nodePort != rule.NodePort {
		t.Fatalf("node_port changed: %d -> %d", rule.NodePort, nodePort)
	}
}
