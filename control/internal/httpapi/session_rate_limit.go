package httpapi

import (
	"context"
	"fmt"

	"github.com/redis/go-redis/v9"
)

const sessionRateLimitLua = `
local c = redis.call('INCR', KEYS[1])
if c == 1 then redis.call('EXPIRE', KEYS[1], 60) end
return c
`

func sessionRateLimitKey(clientIP string) string {
	return "rl:session:" + clientIP
}

func incrementSessionRateLimit(ctx context.Context, rdb *redis.Client, clientIP string) (int64, error) {
	if clientIP == "" {
		return 0, fmt.Errorf("empty client ip")
	}
	key := sessionRateLimitKey(clientIP)
	n, err := rdb.Eval(ctx, sessionRateLimitLua, []string{key}).Int64()
	if err != nil {
		return 0, err
	}
	return n, nil
}
