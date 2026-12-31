package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"shield/control/internal/forwardrules"
)

func TestInactiveBeforeRuleLimitOnDisabledInstance(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"full-disabled"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	for i := 0; i < forwardrules.MaxGlobalRules; i++ {
		body, err := json.Marshal(map[string]interface{}{
			"name":       "r",
			"localPort":  testLocalRulePort0 + i,
			"originHost": "203.0.113.10",
			"originPort": 7000,
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		resp := postInstanceRule(t, srvURL, token, created.ID, body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("create %d: status %d", i+1, resp.StatusCode)
		}
	}

	future := "2099-01-01T00:00:00Z"
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled', expire_at = $2::timestamptz WHERE id = $1", created.ID, future); err != nil {
		t.Fatalf("update: %v", err)
	}

	var maxNodePortBefore int
	if err := pool.QueryRow(ctx, "SELECT COALESCE(MAX(node_port), 0) FROM forward_rules").Scan(&maxNodePortBefore); err != nil {
		t.Fatalf("max node_port: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(`{"name":"extra","localPort":16000,"originHost":"203.0.113.10","originPort":7000}`))
	assertAPIError(t, resp, http.StatusConflict, "instance_inactive")

	var ruleCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&ruleCount); err != nil {
		t.Fatalf("count: %v", err)
	}
	if ruleCount != forwardrules.MaxGlobalRules {
		t.Fatalf("forward_rules rows: %d", ruleCount)
	}
	var maxNodePortAfter int
	if err := pool.QueryRow(ctx, "SELECT COALESCE(MAX(node_port), 0) FROM forward_rules").Scan(&maxNodePortAfter); err != nil {
		t.Fatalf("max node_port after: %v", err)
	}
	if maxNodePortAfter != maxNodePortBefore {
		t.Fatalf("node_port allocated: before=%d after=%d", maxNodePortBefore, maxNodePortAfter)
	}
}

func TestInactiveBeforeRuleLimitOnExpiredInstance(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"full-expired"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	for i := 0; i < forwardrules.MaxGlobalRules; i++ {
		body, err := json.Marshal(map[string]interface{}{
			"name":       "r",
			"localPort":  testLocalRulePort0 + i,
			"originHost": "203.0.113.10",
			"originPort": 7000,
		})
		if err != nil {
			t.Fatalf("marshal: %v", err)
		}
		resp := postInstanceRule(t, srvURL, token, created.ID, body)
		resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("create %d: status %d", i+1, resp.StatusCode)
		}
	}

	future := "2099-01-01T00:00:00Z"
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'expired', expire_at = $2::timestamptz WHERE id = $1", created.ID, future); err != nil {
		t.Fatalf("update: %v", err)
	}

	var maxNodePortBefore int
	if err := pool.QueryRow(ctx, "SELECT COALESCE(MAX(node_port), 0) FROM forward_rules").Scan(&maxNodePortBefore); err != nil {
		t.Fatalf("max node_port: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(`{"name":"extra","localPort":16000,"originHost":"203.0.113.10","originPort":7000}`))
	assertAPIError(t, resp, http.StatusConflict, "instance_inactive")

	var ruleCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&ruleCount); err != nil {
		t.Fatalf("count: %v", err)
	}
	if ruleCount != forwardrules.MaxGlobalRules {
		t.Fatalf("forward_rules rows: %d", ruleCount)
	}
	var maxNodePortAfter int
	if err := pool.QueryRow(ctx, "SELECT COALESCE(MAX(node_port), 0) FROM forward_rules").Scan(&maxNodePortAfter); err != nil {
		t.Fatalf("max node_port after: %v", err)
	}
	if maxNodePortAfter != maxNodePortBefore {
		t.Fatalf("node_port allocated: before=%d after=%d", maxNodePortBefore, maxNodePortAfter)
	}
}
