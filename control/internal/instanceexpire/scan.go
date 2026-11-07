// Package instanceexpire marks instances past expire_at as expired.
package instanceexpire

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const expireActiveSQL = `
	UPDATE instances
	SET status = 'expired'
	WHERE status = 'active' AND expire_at <= now()`

// RunOnce marks active instances past expire_at as expired.
func RunOnce(ctx context.Context, pool *pgxpool.Pool) error {
	_, err := pool.Exec(ctx, expireActiveSQL)
	return err
}

// Start runs an immediate scan, then repeats every minute until ctx is canceled.
func Start(ctx context.Context, pool *pgxpool.Pool) {
	_ = RunOnce(ctx, pool)
	go func() {
		ticker := time.NewTicker(time.Minute)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				_ = RunOnce(ctx, pool)
			}
		}
	}()
}
