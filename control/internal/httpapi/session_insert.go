package httpapi

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

// insertSessionRowWithQuota inserts a session row if quota allows (device_limit).
// Active distinct device_key and active row counts share the same product cap when limits are synced.
// Same device_key replaces prior active row(s) for that instance.
func insertSessionRowWithQuota(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, serial, platform, deviceKey string, expireAt time.Time) (inserted bool, retrySerial bool, err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	d, err := applySessionQuotaInsert(ctx, tx, instanceID, deviceKey)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, false, nil
		}
		return false, false, err
	}
	if !d.allowsInsert() {
		return false, false, nil
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO sessions (instance_id, cert_serial, expire_at, platform, device_key)
		VALUES ($1, $2, $3, $4, $5)
	`, instanceID, serial, expireAt, platform, deviceKey)
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return false, true, nil
		}
		return false, false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, false, err
	}
	return true, false, nil
}