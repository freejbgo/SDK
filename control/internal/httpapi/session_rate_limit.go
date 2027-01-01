package httpapi

import (
	"context"

	"github.com/redis/go-redis/v9"
)

func sessionRateLimitKey(clientIP string) string {
	return redisRateLimitKey("session", clientIP)
}

func incrementSessionRateLimit(ctx context.Context, rdb *redis.Client, clientIP string) (int64, error) {
	return incrementRedisRateLimit(ctx, rdb, sessionRateLimitKey(clientIP), 60)
}
