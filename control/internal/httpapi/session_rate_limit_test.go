package httpapi

import (
	"context"
	"testing"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestSessionRateLimitLuaIncrements(t *testing.T) {
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	defer rdb.Close()
	ctx := context.Background()

	for i := 1; i <= 31; i++ {
		n, err := incrementSessionRateLimit(ctx, rdb, "203.0.113.44")
		if err != nil {
			t.Fatalf("incr %d: %v", i, err)
		}
		if n != int64(i) {
			t.Fatalf("count %d: got %d", i, n)
		}
	}
	if !mr.Exists("rl:session:203.0.113.44") {
		t.Fatal("missing rate limit key")
	}
}

func TestSessionRateLimitKeyFormat(t *testing.T) {
	if sessionRateLimitKey("127.0.0.1") != "rl:session:127.0.0.1" {
		t.Fatal("unexpected key")
	}
}
