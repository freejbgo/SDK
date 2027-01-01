package httpapi

import (
	"context"
	"fmt"
	"net/http"

	"github.com/redis/go-redis/v9"
)

const (
	rateLimitMaxSessionPOST      = 30
	rateLimitMaxLoginPOST        = 30
	rateLimitMaxForgotPasswordPOST = 10
)

const ipRateLimitLua = `
local c = redis.call('INCR', KEYS[1])
if c == 1 then redis.call('EXPIRE', KEYS[1], 60) end
return c
`

func ipRateLimitKey(scope, clientIP string) string {
	return "rl:" + scope + ":" + clientIP
}

func incrementIPRateLimit(ctx context.Context, rdb *redis.Client, scope, clientIP string) (int64, error) {
	if clientIP == "" {
		return 0, fmt.Errorf("empty client ip")
	}
	key := ipRateLimitKey(scope, clientIP)
	n, err := rdb.Eval(ctx, ipRateLimitLua, []string{key}).Int64()
	if err != nil {
		return 0, err
	}
	return n, nil
}

func writeIPRateLimited(w http.ResponseWriter) {
	writeJSONError(w, http.StatusTooManyRequests, "rate_limited", "rate limited")
}

func enforceIPRateLimit(w http.ResponseWriter, r *http.Request, rdb *redis.Client, scope string, max int64) bool {
	count, err := incrementIPRateLimit(r.Context(), rdb, scope, sessionClientIP(r))
	if err != nil {
		writeJSONError(w, http.StatusServiceUnavailable, "unavailable", "unavailable")
		return false
	}
	if count > max {
		writeIPRateLimited(w)
		return false
	}
	return true
}