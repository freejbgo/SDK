package httpapi_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestPostInstanceRulesOperatorForbidden(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "rules-post-op@example.com")
	instanceID := createCustomerInstanceID(t, srvURL, custToken, "rules-post")

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}
	var rulesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&rulesBefore); err != nil {
		t.Fatalf("count: %v", err)
	}

	body := []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0))
	resp := postInstanceRule(t, srvURL, opToken, instanceID, body)
	assertAPIError(t, resp, http.StatusForbidden, "forbidden")

	var rulesAfter int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&rulesAfter); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if rulesAfter != rulesBefore {
		t.Fatalf("rules: before=%d after=%d", rulesBefore, rulesAfter)
	}
	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch changed")
	}
}
