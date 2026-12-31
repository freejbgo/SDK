package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"github.com/google/uuid"
	"shield/control/internal/forwardrules"
)

func TestGlobalRuleLimitWhenOtherInstanceDisabled(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	customerID := customerUserID(t, pool, ctx)

	otherID := uuid.New()
	insertTestInstanceWithStatus(t, pool, ctx, customerID, otherID, "full-disabled", "disabled")
	insertMaxGlobalForwardRules(t, pool, ctx, otherID)

	create := postInstance(t, srvURL, token, []byte(`{"name":"active-empty"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	var maxNodePortBefore int
	if err := pool.QueryRow(ctx, "SELECT COALESCE(MAX(node_port), 0) FROM forward_rules").Scan(&maxNodePortBefore); err != nil {
		t.Fatalf("max node_port: %v", err)
	}

	body := []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0))
	resp := postInstanceRule(t, srvURL, token, created.ID, body)
	assertAPIError(t, resp, http.StatusConflict, "rule_limit")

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

func TestGlobalRuleLimitWhenOtherInstanceExpired(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()
	customerID := customerUserID(t, pool, ctx)

	otherID := uuid.New()
	insertTestInstanceWithStatus(t, pool, ctx, customerID, otherID, "full-expired", "expired")
	insertMaxGlobalForwardRules(t, pool, ctx, otherID)

	create := postInstance(t, srvURL, token, []byte(`{"name":"active-empty"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	var maxNodePortBefore int
	if err := pool.QueryRow(ctx, "SELECT COALESCE(MAX(node_port), 0) FROM forward_rules").Scan(&maxNodePortBefore); err != nil {
		t.Fatalf("max node_port: %v", err)
	}

	body := []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0))
	resp := postInstanceRule(t, srvURL, token, created.ID, body)
	assertAPIError(t, resp, http.StatusConflict, "rule_limit")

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
