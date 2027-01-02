package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

func TestPutRulePastDueActiveRejected(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"put-past-due"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}

	resp := postInstanceRule(t, srvURL, token, created.ID, []byte(fmt.Sprintf(`{"name":"svc","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0)))
	defer resp.Body.Close()
	var rule struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&rule); err != nil {
		t.Fatalf("decode rule: %v", err)
	}

	past := time.Now().UTC().Add(-2 * time.Hour)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'active', expire_at = $2 WHERE id = $1`, created.ID, past); err != nil {
		t.Fatalf("update: %v", err)
	}

	put := putInstanceRule(t, srvURL, token, created.ID, rule.ID, []byte(`{"name":"renamed","originHost":"203.0.113.10","originPort":7000}`))
	assertAPIError(t, put, http.StatusConflict, "instance_expired")
}