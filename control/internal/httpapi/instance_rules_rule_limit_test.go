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

func TestRuleLimit(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"limit-cap"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	limit := forwardrules.MaxGlobalRules
	instanceID, err := uuid.Parse(created.ID)
	if err != nil {
		t.Fatalf("parse instance id: %v", err)
	}
	insertMaxGlobalForwardRules(t, pool, ctx, instanceID)

	var ruleCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&ruleCount); err != nil {
		t.Fatalf("count: %v", err)
	}
	if ruleCount != limit {
		t.Fatalf("forward_rules rows: %d", ruleCount)
	}

	var maxNodePortBefore int
	if err := pool.QueryRow(ctx, "SELECT COALESCE(MAX(node_port), 0) FROM forward_rules").Scan(&maxNodePortBefore); err != nil {
		t.Fatalf("max node_port: %v", err)
	}

	body := []byte(fmt.Sprintf(`{"name":"one-too-many","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testGlobalLimitLocalPortBase+limit))
	resp := postInstanceRule(t, srvURL, token, created.ID, body)
	assertAPIError(t, resp, http.StatusConflict, "rule_limit")

	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&ruleCount); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if ruleCount != limit {
		t.Fatalf("forward_rules rows after reject: %d", ruleCount)
	}
	var maxNodePortAfter int
	if err := pool.QueryRow(ctx, "SELECT COALESCE(MAX(node_port), 0) FROM forward_rules").Scan(&maxNodePortAfter); err != nil {
		t.Fatalf("max node_port after: %v", err)
	}
	if maxNodePortAfter != maxNodePortBefore {
		t.Fatalf("node_port allocated on reject: before=%d after=%d", maxNodePortBefore, maxNodePortAfter)
	}
}