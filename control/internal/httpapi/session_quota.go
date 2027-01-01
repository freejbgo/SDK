package httpapi

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// sessionQuotaAllowsNew is true when the instance may issue another bootstrap 150 (P907).
// Active sessions are rows with expire_at > now(). bandwidth_mbps is not enforced here.
func sessionQuotaAllowsNew(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) (bool, error) {
	var deviceLimit, concurrencyLimit int
	if err := pool.QueryRow(ctx, `
		SELECT device_limit, concurrency_limit FROM instances WHERE id = $1
	`, instanceID).Scan(&deviceLimit, &concurrencyLimit); err != nil {
		return false, err
	}
	var active int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM sessions
		WHERE instance_id = $1 AND expire_at > now()
	`, instanceID).Scan(&active); err != nil {
		return false, err
	}
	effectiveCap := deviceLimit
	if concurrencyLimit < effectiveCap {
		effectiveCap = concurrencyLimit
	}
	if active >= effectiveCap {
		return false, nil
	}
	return true, nil
}
