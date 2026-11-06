package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/google/uuid"
)

func TestDeleteInstanceRuleMissingNotFound(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"two-rules"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"keep","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer resp.Body.Close()
	var kept struct {
		ID       string `json:"id"`
		NodePort int    `json:"nodePort"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&kept); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp2 := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"other","localPort":%d,"originHost":"203.0.113.11","originPort":7000}`, testLocalRulePort1)))
	resp2.Body.Close()

	missing := uuid.New().String()
	del := deleteInstanceRule(t, srvURL, token, created.ID, missing)
	assertAPINotFound(t, del)

	var storedPort int
	if err := pool.QueryRow(ctx, "SELECT node_port FROM forward_rules WHERE id = $1", kept.ID).Scan(&storedPort); err != nil {
		t.Fatalf("row: %v", err)
	}
	if storedPort != kept.NodePort {
		t.Fatalf("node_port changed: was %d now %d", kept.NodePort, storedPort)
	}
}
