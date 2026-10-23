package httpapi_test

import (
	"context"
	"encoding/json"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

func insertTestInstanceRule(t *testing.T, pool *pgxpool.Pool, ctx context.Context, instanceID, ruleID uuid.UUID, localPort, nodePort int, createdAt time.Time) {
	_, err := pool.Exec(ctx, `
		INSERT INTO forward_rules (id, instance_id, name, local_port, node_port, origin_host, origin_port, created_at)
		VALUES ($1, $2, 'rule', $3, $4, '203.0.113.10', 7000, $5)
	`, ruleID, instanceID, localPort, nodePort, createdAt)
	if err != nil {
		t.Fatalf("insert rule: %v", err)
	}
}

func TestListInstanceRulesOrdersByCreatedAtDespiteSmallerLaterID(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	create := postInstance(t, srvURL, token, []byte(`{"name":"rule-order"}`))
	defer create.Body.Close()
	var created struct {
		ID string `json:"id"`
	}
	if err := json.NewDecoder(create.Body).Decode(&created); err != nil {
		t.Fatalf("decode: %v", err)
	}
	instanceID := uuid.MustParse(created.ID)

	firstID := uuid.MustParse("22222222-2222-4222-8222-222222222222")
	secondID := uuid.MustParse("11111111-1111-4111-8111-111111111111")
	t1 := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC)
	t2 := t1.Add(time.Second)
	insertTestInstanceRule(t, pool, ctx, instanceID, firstID, 15001, 20001, t1)
	insertTestInstanceRule(t, pool, ctx, instanceID, secondID, 15002, 20002, t2)

	list := getInstanceRules(t, srvURL, token, created.ID)
	defer list.Body.Close()
	var out struct {
		Items []struct {
			ID string `json:"id"`
		} `json:"items"`
	}
	if err := json.NewDecoder(list.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(out.Items) != 2 {
		t.Fatalf("items: %d", len(out.Items))
	}
	if out.Items[0].ID != firstID.String() {
		t.Fatalf("first id: %s", out.Items[0].ID)
	}
}
