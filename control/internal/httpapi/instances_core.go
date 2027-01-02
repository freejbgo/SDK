package httpapi

import (
	"context"
	"errors"
	"log"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"shield/control/internal/ca"
)

var errInstanceNameTaken = errors.New("name_taken")

func insertInstanceForCustomer(ctx context.Context, pool *pgxpool.Pool, customerID uuid.UUID, name string) (instanceJSON, error) {
	caBase, err := ca.Dir()
	if err != nil {
		return instanceJSON{}, err
	}

	instanceID := uuid.New()
	if err := ca.WriteInstanceClientCA(caBase, instanceID); err != nil {
		return instanceJSON{}, err
	}
	if beforeInstanceInsert != nil {
		beforeInstanceInsert(instanceID, caBase)
	}

	tx, err := pool.Begin(ctx)
	if err != nil {
		_ = ca.RemoveInstanceClientCA(caBase, instanceID)
		return instanceJSON{}, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := assertCanCreateInstanceTx(ctx, tx, customerID); err != nil {
		_ = ca.RemoveInstanceClientCA(caBase, instanceID)
		if errors.Is(err, errInstanceCapReached) {
			return instanceJSON{}, errInstanceCapReached
		}
		return instanceJSON{}, err
	}

	var (
		deviceLimit      int
		concurrencyLimit int
		bandwidthMbps    int
		createdAt        time.Time
		expireAt         time.Time
	)
	err = tx.QueryRow(ctx, `
			INSERT INTO instances (
				id, customer_id, name, status, expire_at,
				device_limit, concurrency_limit, bandwidth_mbps
			)
			SELECT
				$1, $2, $3, 'active',
				now() + (COALESCE(u.default_trial_days, s.trial_days) || ' days')::interval,
				COALESCE(u.default_device_limit, s.trial_device_limit),
				COALESCE(u.default_device_limit, s.trial_device_limit),
				COALESCE(u.default_bandwidth_mbps, s.trial_bandwidth_mbps)
			FROM system_settings s
			CROSS JOIN users u
			WHERE s.id = 1 AND u.id = $2
			RETURNING device_limit, concurrency_limit, bandwidth_mbps, created_at, expire_at
		`, instanceID, customerID, name).Scan(
		&deviceLimit, &concurrencyLimit, &bandwidthMbps, &createdAt, &expireAt,
	)
	if err != nil {
		_ = ca.RemoveInstanceClientCA(caBase, instanceID)
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return instanceJSON{}, errInstanceNameTaken
		}
		return instanceJSON{}, err
	}
	if err := tx.Commit(ctx); err != nil {
		_ = ca.RemoveInstanceClientCA(caBase, instanceID)
		return instanceJSON{}, err
	}
	return instanceFromRow(instanceID, name, "active", deviceLimit, concurrencyLimit, bandwidthMbps, createdAt, expireAt), nil
}

func deleteInstanceRecord(ctx context.Context, pool *pgxpool.Pool, instanceID, customerID uuid.UUID) (bool, error) {
	var deletedID uuid.UUID
	var err error
	if customerID == uuid.Nil {
		err = pool.QueryRow(ctx,
			`DELETE FROM instances WHERE id = $1 RETURNING id`,
			instanceID,
		).Scan(&deletedID)
	} else {
		err = pool.QueryRow(ctx,
			`DELETE FROM instances WHERE id = $1 AND customer_id = $2 RETURNING id`,
			instanceID, customerID,
		).Scan(&deletedID)
	}
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	if caBase, caErr := ca.Dir(); caErr == nil {
		if rmErr := ca.RemoveInstanceClientCA(caBase, deletedID); rmErr != nil {
			log.Printf("instance %s: client CA file removal failed: %v", deletedID, rmErr)
		}
	}
	return true, nil
}

func operatorLookupInstance(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID) (customerID uuid.UUID, status string, ok bool, err error) {
	err = pool.QueryRow(ctx, `
		SELECT customer_id, status FROM instances WHERE id = $1
	`, instanceID).Scan(&customerID, &status)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, "", false, nil
		}
		return uuid.Nil, "", false, err
	}
	return customerID, status, true, nil
}