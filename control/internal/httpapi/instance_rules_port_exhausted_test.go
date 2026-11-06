package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"shield/control/internal/httpapi"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestPortExhaustedAfterFiveNodePortConflicts(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"port-out"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	instanceID, err := uuid.Parse(created.ID)
	if err != nil {
		t.Fatalf("instance id: %v", err)
	}

	var stealLocal int
	httpapi.SetBeforeForwardRuleInsert(func(ctx context.Context, tx pgx.Tx, instID uuid.UUID, nodePort int) error {
		if instID != instanceID {
			t.Fatalf("instance id mismatch")
		}
		stealLocal++
		_, err := tx.Exec(ctx, `
			INSERT INTO forward_rules (instance_id, name, local_port, node_port, origin_host, origin_port)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, instID, "steal", 18000+stealLocal, nodePort, "203.0.113.99", 7000)
		return err
	})
	t.Cleanup(func() { httpapi.SetBeforeForwardRuleInsert(nil) })

	var rulesBefore int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&rulesBefore); err != nil {
		t.Fatalf("count before: %v", err)
	}

	body := []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0))
	resp := postInstanceRule(t, srvURL, token, created.ID, body)
	assertAPIError(t, resp, http.StatusConflict, "port_exhausted")

	var rulesAfter int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules").Scan(&rulesAfter); err != nil {
		t.Fatalf("count after: %v", err)
	}
	if rulesAfter != rulesBefore {
		t.Fatalf("forward_rules count: before=%d after=%d", rulesBefore, rulesAfter)
	}
	if stealLocal != 5 {
		t.Fatalf("hook calls: %d want 5", stealLocal)
	}
}
