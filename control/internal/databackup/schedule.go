package databackup

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

// Start runs scheduled backups once per minute when settings match local time.
func Start(ctx context.Context, pool *pgxpool.Pool, rdb *redis.Client, databaseURL string) {
	go func() {
		tick := time.NewTicker(time.Minute)
		defer tick.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case t := <-tick.C:
				runIfDue(ctx, pool, rdb, databaseURL, t)
			}
		}
	}()
}

func runIfDue(ctx context.Context, pool *pgxpool.Pool, rdb *redis.Client, databaseURL string, now time.Time) {
	s, err := LoadSettings(ctx, pool)
	if err != nil || !ShouldRunNow(s, now) {
		return
	}
	lockKey := "databackup:lock"
	ok, err := rdb.SetNX(ctx, lockKey, "1", 10*time.Minute).Result()
	if err != nil || !ok {
		return
	}
	defer rdb.Del(ctx, lockKey)
	_ = RunNow(ctx, pool, databaseURL)
}