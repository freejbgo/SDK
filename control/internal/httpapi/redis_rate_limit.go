package httpapi

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"strings"

	"github.com/redis/go-redis/v9"
)

const (
	rateLimitMaxSessionPOST            = 30
	rateLimitMaxLoginPOST              = 30
	rateLimitMaxRegisterPOST           = 30
	rateLimitMaxLoginNamePOST          = 15
	rateLimitMaxForgotPasswordPOST     = 10
	rateLimitMaxForgotPasswordPerEmail = 3
	forgotPasswordEmailWindowSec       = 3600
)

const redisRateLimitLua = `
local c = redis.call('INCR', KEYS[1])
if c == 1 then redis.call('EXPIRE', KEYS[1], ARGV[1]) end
return c
`

func redisRateLimitKey(parts ...string) string {
	return "rl:" + strings.Join(parts, ":")
}

func incrementRedisRateLimit(ctx context.Context, rdb *redis.Client, key string, windowSec int) (int64, error) {
	if key == "" {
		return 0, fmt.Errorf("empty rate limit key")
	}
	n, err := rdb.Eval(ctx, redisRateLimitLua, []string{key}, windowSec).Int64()
	if err != nil {
		return 0, err
	}
	return n, nil
}

func writeRateLimited(w http.ResponseWriter) {
	writeJSONError(w, http.StatusTooManyRequests, "rate_limited", "rate limited")
}

func enforceRedisRateLimit(ctx context.Context, w http.ResponseWriter, rdb *redis.Client, key string, max int64, windowSec int) bool {
	count, err := incrementRedisRateLimit(ctx, rdb, key, windowSec)
	if err != nil {
		writeJSONError(w, http.StatusServiceUnavailable, "unavailable", "unavailable")
		return false
	}
	if count > max {
		writeRateLimited(w)
		return false
	}
	return true
}

func enforceIPRateLimit(w http.ResponseWriter, r *http.Request, rdb *redis.Client, scope string, max int64) bool {
	return enforceRedisRateLimit(r.Context(), w, rdb, redisRateLimitKey(scope, sessionClientIP(r)), max, 60)
}

func forgotPasswordEmailRateKey(normalizedEmail string) string {
	sum := sha256.Sum256([]byte(strings.ToLower(strings.TrimSpace(normalizedEmail))))
	return redisRateLimitKey("forgot_password_email", hex.EncodeToString(sum[:8]))
}

func loginNameRateKey(loginName string) string {
	return redisRateLimitKey("login_name", strings.ToLower(strings.TrimSpace(loginName)))
}