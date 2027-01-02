package httpapi

import (
	"context"
	"errors"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var errInstanceCapReached = errors.New("instance_cap_reached")

// effectiveMaxInstances returns how many instances a customer may own (always >= 1).
func effectiveMaxInstances(ctx context.Context, pool *pgxpool.Pool, customerID uuid.UUID) (int, error) {
	var userMax *int
	var trialMax int
	err := pool.QueryRow(ctx, `
		SELECT u.max_instances, s.trial_max_instances
		FROM users u
		CROSS JOIN system_settings s
		WHERE u.id = $1 AND s.id = 1
	`, customerID).Scan(&userMax, &trialMax)
	if err != nil {
		return 0, err
	}
	if userMax != nil && *userMax > 0 {
		return *userMax, nil
	}
	if trialMax > 0 {
		return trialMax, nil
	}
	return 10, nil
}

func customerInstanceCount(ctx context.Context, pool *pgxpool.Pool, customerID uuid.UUID) (int, error) {
	var n int
	err := pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM instances WHERE customer_id = $1`, customerID).Scan(&n)
	return n, err
}

func assertCanCreateInstance(ctx context.Context, pool *pgxpool.Pool, customerID uuid.UUID) error {
	max, err := effectiveMaxInstances(ctx, pool, customerID)
	if err != nil {
		return err
	}
	n, err := customerInstanceCount(ctx, pool, customerID)
	if err != nil {
		return err
	}
	if n >= max {
		return errInstanceCapReached
	}
	return nil
}

// syncInstanceConcurrency sets concurrency_limit = device_limit (one product-facing device quota).
func syncInstanceConcurrency(ctx context.Context, tx pgx.Tx, instanceID uuid.UUID, deviceLimit int) error {
	_, err := tx.Exec(ctx, `
		UPDATE instances SET concurrency_limit = $2 WHERE id = $1
	`, instanceID, deviceLimit)
	return err
}