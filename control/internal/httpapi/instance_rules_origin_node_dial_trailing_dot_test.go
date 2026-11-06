package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"testing"
)

func TestPostInstanceRuleRejectsTrailingDotOriginMatchingNodeDialAddr(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	insertTestAccessNode(t, pool, ctx, "node-dot-p236", "dot-node.example", "203.0.113.10", "203.0.113.11")

	create := postInstance(t, srvURL, token, []byte(`{"name":"dot-dial-conflict"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10.","originPort":7000}`, testLocalRulePort0)))
	assertInvalidBody(t, resp)

	var ruleCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&ruleCount); err != nil {
		t.Fatalf("count: %v", err)
	}
	if ruleCount != 0 {
		t.Fatalf("forward_rules rows: %d", ruleCount)
	}

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed: %d -> %d", epochBefore, epochAfter)
	}
}
