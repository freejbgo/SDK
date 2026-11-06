package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func TestPutInstanceRuleDisabledInstanceInactive(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"put-disabled"}`))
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

	future := "2099-01-01T00:00:00Z"
	if _, err := pool.Exec(ctx, "UPDATE instances SET status = 'disabled', expire_at = $2::timestamptz WHERE id = $1", created.ID, future); err != nil {
		t.Fatalf("update: %v", err)
	}

	var status, expire string
	if err := pool.QueryRow(ctx, "SELECT status, expire_at::text FROM instances WHERE id = $1", created.ID).Scan(&status, &expire); err != nil {
		t.Fatalf("row: %v", err)
	}
	if status != "disabled" {
		t.Fatalf("status: %q", status)
	}

	var epochBefore int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochBefore); err != nil {
		t.Fatalf("epoch: %v", err)
	}

	put := putInstanceRule(t, srvURL, token, created.ID, rule.ID, []byte(`{"name":"svc2","originHost":"203.0.113.11","originPort":7000}`))
	assertAPIError(t, put, http.StatusConflict, "instance_inactive")

	var epochAfter int64
	if err := pool.QueryRow(ctx, "SELECT config_epoch FROM system_settings WHERE id = 1").Scan(&epochAfter); err != nil {
		t.Fatalf("epoch after: %v", err)
	}
	if epochAfter != epochBefore {
		t.Fatalf("config_epoch: before=%d after=%d", epochBefore, epochAfter)
	}
}
