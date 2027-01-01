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

// insertSessionRowWithQuota inserts a session row if quota allows (P907); serializes per instance.
// Both device_limit and concurrency_limit apply to the same active session row count; effective cap is min of the two.
// retrySerial means cert_serial collided; caller may re-issue cert. Quota full returns both false.
func insertSessionRowWithQuota(ctx context.Context, pool *pgxpool.Pool, instanceID uuid.UUID, serial string, expireAt time.Time) (inserted bool, retrySerial bool, err error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var deviceLimit, concurrencyLimit int
	if err := tx.QueryRow(ctx, `
		SELECT device_limit, concurrency_limit FROM instances WHERE id = $1 FOR UPDATE
	`, instanceID).Scan(&deviceLimit, &concurrencyLimit); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, false, nil
		}
		return false, false, err
	}
	var active int
	if err := tx.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM sessions
		WHERE instance_id = $1 AND expire_at > now()
	`, instanceID).Scan(&active); err != nil {
		return false, false, err
	}
	effectiveCap := deviceLimit
	if concurrencyLimit < effectiveCap {
		effectiveCap = concurrencyLimit
	}
	if active >= effectiveCap {
		return false, false, nil
	}

	_, err = tx.Exec(ctx, `
		INSERT INTO sessions (instance_id, cert_serial, expire_at)
		VALUES ($1, $2, $3)
	`, instanceID, serial, expireAt)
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
