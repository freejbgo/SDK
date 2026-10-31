package httpapi_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func wrongSessionKey67(t *testing.T) string {
	t.Helper()
	return "sk_" + strings.Repeat("0", 64)
}

func setupSessionTestWithMiniredis(t *testing.T) (*miniredis.Miniredis, *redis.Client, string, string, string) {
	t.Helper()
	mr := miniredis.RunT(t)
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() { _ = rdb.Close() })

	pool, srvURL := setupSessionHTTPServerWithRedis(t, rdb)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "session-rate-"+t.Name()+"@example.com")
	instanceID, keyPlain := createInstanceWithKey(t, srvURL, custToken)
	_ = pool
	return mr, rdb, srvURL, instanceID, keyPlain
}

func TestSessionRateLimit31stNot170P613(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	before := sessionCount(t, pool, ctx)

	mismatch := wrongSessionKey67(t)
	body := sessionBody(instanceID, mismatch, "windows", "0.1.0")
	for i := 0; i < 30; i++ {
		resp, raw := postSession(t, srvURL, body)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("request %d status: %d body=%s", i+1, resp.StatusCode, raw)
		}
		var out struct {
			Code int `json:"code"`
		}
		if err := json.Unmarshal(raw, &out); err != nil || out.Code != 170 {
			t.Fatalf("request %d: %s", i+1, raw)
		}
	}
	resp, raw := postSession(t, srvURL, body)
	assertHTTPJSONCode(t, resp, raw, http.StatusTooManyRequests, "rate_limited")
	assertSessionCountUnchanged(t, pool, ctx, before)
	_ = keyPlain
}

func TestSessionRateLimitKeyMappedClientIPP614(t *testing.T) {
	mr, _, srvURL, instanceID, keyPlain := setupSessionTestWithMiniredis(t)
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	postSessionFlexible(t, srvURL, body, "application/json", func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "::ffff:203.0.113.8")
	})
	wantKey := "rl:session:203.0.113.8"
	if !mr.Exists(wantKey) {
		t.Fatalf("missing redis key %q", wantKey)
	}
}

func TestSessionRateLimitKeyNativeIPv6P615(t *testing.T) {
	mr, _, srvURL, instanceID, keyPlain := setupSessionTestWithMiniredis(t)
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")
	postSessionFlexible(t, srvURL, body, "application/json", func(req *http.Request) {
		req.Header.Set("X-Forwarded-For", "2001:0DB8::8")
	})
	wantKey := "rl:session:2001:db8::8"
	if !mr.Exists(wantKey) {
		t.Fatalf("missing redis key %q", wantKey)
	}
	if strings.Contains(wantKey, "[") || strings.Contains(wantKey, "DB8") {
		t.Fatalf("bad key form: %q", wantKey)
	}
}

func TestSessionRateLimitWindowTTLP616(t *testing.T) {
	mr, rdb, srvURL, instanceID, keyPlain := setupSessionTestWithMiniredis(t)
	ctx := context.Background()
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")

	resp, raw := postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("first status: %d body=%s", resp.StatusCode, raw)
	}

	redisKey := "rl:session:127.0.0.1"
	ttl := mr.TTL(redisKey)
	if ttl < time.Second || ttl > 60*time.Second {
		t.Fatalf("ttl after first: %v want 1s..60s", ttl)
	}

	if err := rdb.Expire(ctx, redisKey, 10*time.Second).Err(); err != nil {
		t.Fatalf("expire: %v", err)
	}

	resp, raw = postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("second status: %d body=%s", resp.StatusCode, raw)
	}
	ttl2 := mr.TTL(redisKey)
	if ttl2 <= 0 || ttl2 > 10*time.Second {
		t.Fatalf("ttl after second: %v want (0,10s]", ttl2)
	}
}

func TestSessionRateLimitResetsAfterKeyDeleteP617(t *testing.T) {
	mr, rdb, srvURL, instanceID, _ := setupSessionTestWithMiniredis(t)
	mismatch := wrongSessionKey67(t)
	body := sessionBody(instanceID, mismatch, "windows", "0.1.0")

	for i := 0; i < 31; i++ {
		resp, raw := postSession(t, srvURL, body)
		if i < 30 {
			if resp.StatusCode != http.StatusOK {
				t.Fatalf("request %d status: %d", i+1, resp.StatusCode)
			}
			continue
		}
		assertHTTPJSONCode(t, resp, raw, http.StatusTooManyRequests, "rate_limited")
	}

	redisKey := "rl:session:127.0.0.1"
	mr.Del(redisKey)
	if mr.Exists(redisKey) {
		t.Fatal("key still exists")
	}

	resp, raw := postSession(t, srvURL, body)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("after delete status: %d body=%s", resp.StatusCode, raw)
	}
	var out struct {
		Code int `json:"code"`
	}
	if err := json.Unmarshal(raw, &out); err != nil || out.Code != 170 {
		t.Fatalf("after delete: %s", raw)
	}
	if got, err := rdb.Get(context.Background(), redisKey).Result(); err != nil || got != "1" {
		t.Fatalf("counter after reset: %q err=%v want 1", got, err)
	}
}
