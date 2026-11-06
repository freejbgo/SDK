package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"shield/control/internal/httpapi"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestPortAllocationUnique(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"port-lock"}`))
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

	var hookCalls int
	httpapi.SetBeforeForwardRuleInsert(func(ctx context.Context, tx pgx.Tx, instID uuid.UUID, nodePort int) error {
		hookCalls++
		if instID != instanceID {
			t.Fatalf("instance id mismatch")
		}
		if hookCalls > 4 {
			return nil
		}
		localPort := 19000 + hookCalls
		_, err := tx.Exec(ctx, `
			INSERT INTO forward_rules (instance_id, name, local_port, node_port, origin_host, origin_port)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, instID, "steal", localPort, nodePort, "203.0.113.99", 7000)
		return err
	})
	t.Cleanup(func() { httpapi.SetBeforeForwardRuleInsert(nil) })

	body := []byte(fmt.Sprintf(`{"name":"game","localPort":%d,"originHost":"203.0.113.10","originPort":7000}`, testLocalRulePort0))
	resp := postInstanceRule(t, srvURL, token, created.ID, body)
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		raw, _ := io.ReadAll(resp.Body)
		t.Fatalf("status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		ID       string `json:"id"`
		NodePort int    `json:"nodePort"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if hookCalls != 5 {
		t.Fatalf("hook calls: %d want 5", hookCalls)
	}
	if out.NodePort < testForwardNodePortMin || out.NodePort > testForwardNodePortMax {
		t.Fatalf("nodePort: %d", out.NodePort)
	}

	var ruleCount int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM forward_rules WHERE instance_id = $1", instanceID).Scan(&ruleCount); err != nil {
		t.Fatalf("count: %v", err)
	}
	if ruleCount != 1 {
		t.Fatalf("rule rows for instance: %d", ruleCount)
	}
	var storedPort int
	if err := pool.QueryRow(ctx, "SELECT node_port FROM forward_rules WHERE id = $1", out.ID).Scan(&storedPort); err != nil {
		t.Fatalf("row: %v", err)
	}
	if storedPort != out.NodePort {
		t.Fatalf("stored node_port: %d response %d", storedPort, out.NodePort)
	}
}
