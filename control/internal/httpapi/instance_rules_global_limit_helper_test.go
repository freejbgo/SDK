package httpapi_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/forwardrules"
)

func insertTestInstanceWithStatus(t *testing.T, pool *pgxpool.Pool, ctx context.Context, customerID, instanceID uuid.UUID, name, status string) {
	future := "2099-01-01T00:00:00Z"
	_, err := pool.Exec(ctx, `
		INSERT INTO instances (
			id, customer_id, name, status, expire_at,
			device_limit, concurrency_limit, bandwidth_mbps, created_at
		)
		SELECT $1, $2, $3, $4, $5::timestamptz,
			trial_device_limit, trial_concurrency, trial_bandwidth_mbps, now()
		FROM system_settings WHERE id = 1
	`, instanceID, customerID, name, status, future)
	if err != nil {
		t.Fatalf("insert instance: %v", err)
	}
}

func insertMaxGlobalForwardRules(t *testing.T, pool *pgxpool.Pool, ctx context.Context, instanceID uuid.UUID) {
	for i := 0; i < forwardrules.MaxGlobalRules; i++ {
		name := fmt.Sprintf("r%d", i)
		_, err := pool.Exec(ctx, `
			INSERT INTO forward_rules (instance_id, name, local_port, node_port, origin_host, origin_port)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, instanceID, name, testGlobalLimitLocalPortBase+i, testGlobalLimitNodePortBase+i, "203.0.113.10", 7000)
		if err != nil {
			t.Fatalf("insert rule %d: %v", i, err)
		}
	}
}
