package httpapi

import (
	"context"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

// sessionQuotaAllowsNew reports whether bootstrap may issue another 150 (P907/P958).
func sessionQuotaAllowsNew(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, deviceKey string) (bool, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	d, err := loadSessionQuotaDecision(ctx, tx, instanceID, deviceKey)
	if err != nil {
		return false, err
	}
	return d.allowsInsert(), nil
}