package httpapi_test

import (
	"context"
	"encoding/json"
	"sync"
	"sync/atomic"
	"testing"
)

func TestSessionQuotaConcurrentSingleWinnerP945(t *testing.T) {
	pool, srvURL, instanceID, keyPlain := setupSessionBootstrap150Fixtures(t)
	ctx := context.Background()
	if _, err := pool.Exec(ctx, `UPDATE instances SET device_limit = 1, concurrency_limit = 1 WHERE id = $1`, instanceID); err != nil {
		t.Fatalf("update: %v", err)
	}
	before := sessionCount(t, pool, ctx)
	body := sessionBody(instanceID, keyPlain, "windows", "0.1.0")

	const workers = 16
	var wg sync.WaitGroup
	var code150 int32
	var codeOther int32
	wg.Add(workers)
	for i := 0; i < workers; i++ {
		go func() {
			defer wg.Done()
			_, raw := postSession(t, srvURL, body)
			var out struct {
				Code int `json:"code"`
			}
			if err := json.Unmarshal(raw, &out); err != nil {
				t.Errorf("json: %v", err)
				return
			}
			switch out.Code {
			case 150:
				atomic.AddInt32(&code150, 1)
			case 0:
				atomic.AddInt32(&codeOther, 1)
			default:
				t.Errorf("unexpected code %d", out.Code)
			}
		}()
	}
	wg.Wait()

	after := sessionCount(t, pool, ctx)
	if after != before+1 {
		t.Fatalf("sessions=%d want %d", after, before+1)
	}
	if code150 != 1 {
		t.Fatalf("code 150 count=%d want 1", code150)
	}
	if codeOther != workers-1 {
		t.Fatalf("code 0 count=%d want %d", codeOther, workers-1)
	}
}
