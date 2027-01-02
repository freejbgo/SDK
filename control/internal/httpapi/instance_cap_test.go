package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/google/uuid"
)

func TestPostInstanceRespectsTrialMaxInstances(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_max_instances = 2 WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}

	for i := 1; i <= 2; i++ {
		raw, _ := json.Marshal(map[string]string{"name": fmt.Sprintf("cap-inst-%d", i)})
		resp := postInstance(t, srvURL, token, raw)
		if resp.StatusCode != http.StatusOK {
			t.Fatalf("create %d: status %d", i, resp.StatusCode)
		}
		resp.Body.Close()
	}

	raw, _ := json.Marshal(map[string]string{"name": "cap-inst-3"})
	resp := postInstance(t, srvURL, token, raw)
	assertAPIError(t, resp, http.StatusForbidden, "instance_cap_reached")
	if instanceCount(t, pool, ctx) != 2 {
		t.Fatalf("expected 2 instances")
	}
}

func TestPostInstanceCapIgnoresExpiredInstances(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_max_instances = 1 WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}
	raw, _ := json.Marshal(map[string]string{"name": "live-app"})
	resp := postInstance(t, srvURL, token, raw)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create live: %d", resp.StatusCode)
	}
	resp.Body.Close()

	var customerID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users WHERE email = 'cust@example.com'`).Scan(&customerID); err != nil {
		t.Fatalf("customer: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO instances (
			id, customer_id, name, status, expire_at,
			device_limit, concurrency_limit, bandwidth_mbps
		)
		SELECT gen_random_uuid(), $1::uuid, 'expired-app', 'expired', now() - interval '1 day',
			trial_device_limit, trial_device_limit, trial_bandwidth_mbps
		FROM system_settings WHERE id = 1
	`, customerID); err != nil {
		t.Fatalf("insert expired: %v", err)
	}

	raw2, _ := json.Marshal(map[string]string{"name": "second-live"})
	resp2 := postInstance(t, srvURL, token, raw2)
	assertAPIError(t, resp2, http.StatusForbidden, "instance_cap_reached")
}

func TestPostInstanceCapIgnoresPastDueActiveBeforeExpireScan(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_max_instances = 1 WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}
	raw, _ := json.Marshal(map[string]string{"name": "stale-active"})
	resp := postInstance(t, srvURL, token, raw)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create: %d", resp.StatusCode)
	}
	resp.Body.Close()

	var customerID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users WHERE email = 'cust@example.com'`).Scan(&customerID); err != nil {
		t.Fatalf("customer: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE instances SET expire_at = now() - interval '1 hour'
		WHERE customer_id = $1::uuid AND name = 'stale-active'
	`, customerID); err != nil {
		t.Fatalf("past due: %v", err)
	}

	raw2, _ := json.Marshal(map[string]string{"name": "replacement-app"})
	resp2 := postInstance(t, srvURL, token, raw2)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("create replacement: status %d", resp2.StatusCode)
	}
	resp2.Body.Close()
}

func TestConcurrentEnableAtMostOneExtraActive(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_max_instances = 1 WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}

	rawA, _ := json.Marshal(map[string]string{"name": "en-a"})
	respA := postInstance(t, srvURL, token, rawA)
	if respA.StatusCode != http.StatusOK {
		t.Fatalf("create en-a: %d", respA.StatusCode)
	}
	respA.Body.Close()
	var idA string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM instances WHERE name = 'en-a'`).Scan(&idA); err != nil {
		t.Fatalf("id a: %v", err)
	}
	disableA := postDisableInstance(t, srvURL, token, idA)
	if disableA.StatusCode != http.StatusNoContent {
		t.Fatalf("disable a: %d", disableA.StatusCode)
	}
	disableA.Body.Close()

	rawB, _ := json.Marshal(map[string]string{"name": "en-b"})
	respB := postInstance(t, srvURL, token, rawB)
	if respB.StatusCode != http.StatusOK {
		t.Fatalf("create en-b: %d", respB.StatusCode)
	}
	respB.Body.Close()
	var idB string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM instances WHERE name = 'en-b'`).Scan(&idB); err != nil {
		t.Fatalf("id b: %v", err)
	}
	disableB := postDisableInstance(t, srvURL, token, idB)
	if disableB.StatusCode != http.StatusNoContent {
		t.Fatalf("disable b: %d", disableB.StatusCode)
	}
	disableB.Body.Close()

	ids := []string{idA, idB}

	var wg sync.WaitGroup
	var okCount int
	var mu sync.Mutex
	wg.Add(2)
	for _, id := range ids {
		id := id
		go func() {
			defer wg.Done()
			resp := postEnableInstance(t, srvURL, token, id)
			defer resp.Body.Close()
			if resp.StatusCode == http.StatusNoContent {
				mu.Lock()
				okCount++
				mu.Unlock()
			}
		}()
	}
	wg.Wait()

	var active int
	if err := pool.QueryRow(ctx, `
		SELECT COUNT(*)::int FROM instances
		WHERE status = 'active' AND expire_at > now()
	`).Scan(&active); err != nil {
		t.Fatalf("count: %v", err)
	}
	if active > 1 {
		t.Fatalf("active=%d want <= 1", active)
	}
	if okCount > 1 {
		t.Fatalf("enable successes=%d want <= 1", okCount)
	}
}

func TestOperatorPatchRenewExpiredBlockedAtCap(t *testing.T) {
	pool, srvURL, opToken := setupOperatorHTTPServer(t)
	ctx := context.Background()
	enableRegistration(t, pool, ctx)
	custToken := registerCustomer(t, srvURL, "cap-patch-renew@example.com")

	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_max_instances = 2 WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}
	idA := createCustomerInstanceID(t, srvURL, custToken, "patch-cap-a")
	idB := createCustomerInstanceID(t, srvURL, custToken, "patch-cap-b")

	past := time.Now().UTC().Add(-48 * time.Hour)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'expired', expire_at = $2 WHERE id = $1`, uuid.MustParse(idB), past); err != nil {
		t.Fatalf("expire b: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_max_instances = 1 WHERE id = 1`); err != nil {
		t.Fatalf("cap to 1: %v", err)
	}

	future := time.Now().UTC().Add(30 * 24 * time.Hour)
	body, _ := json.Marshal(map[string]any{"expireAt": future.Format(time.RFC3339Nano)})
	resp, _ := patchOperatorInstance(t, srvURL, opToken, idB, body)
	assertAPIError(t, resp, http.StatusForbidden, "instance_cap_reached")

	var statusB string
	if err := pool.QueryRow(ctx, `SELECT status FROM instances WHERE id = $1`, uuid.MustParse(idB)).Scan(&statusB); err != nil {
		t.Fatalf("status b: %v", err)
	}
	if statusB != "expired" {
		t.Fatalf("status b should stay expired, got %q", statusB)
	}
	_ = idA
}

func TestEnableExpiredStatusBlockedAtCap(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_max_instances = 1 WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}
	raw, _ := json.Marshal(map[string]string{"name": "expired-candidate"})
	resp := postInstance(t, srvURL, token, raw)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create first: %d", resp.StatusCode)
	}
	resp.Body.Close()

	var renewedID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM instances WHERE name = 'expired-candidate'`).Scan(&renewedID); err != nil {
		t.Fatalf("id: %v", err)
	}
	future := time.Date(2099, 1, 1, 0, 0, 0, 0, time.UTC)
	if _, err := pool.Exec(ctx, `UPDATE instances SET status = 'expired', expire_at = $2 WHERE id = $1`, renewedID, future); err != nil {
		t.Fatalf("mark expired: %v", err)
	}

	raw2, _ := json.Marshal(map[string]string{"name": "active-one"})
	resp2 := postInstance(t, srvURL, token, raw2)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("create second: %d", resp2.StatusCode)
	}
	resp2.Body.Close()

	enableResp := postEnableInstance(t, srvURL, token, renewedID)
	assertAPIError(t, enableResp, http.StatusForbidden, "instance_cap_reached")
}

func TestEnableInstanceBlockedAtCap(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_max_instances = 1 WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}
	raw, _ := json.Marshal(map[string]string{"name": "disabled-one"})
	resp := postInstance(t, srvURL, token, raw)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create first: %d", resp.StatusCode)
	}
	resp.Body.Close()

	var disabledID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM instances WHERE name = 'disabled-one'`).Scan(&disabledID); err != nil {
		t.Fatalf("id: %v", err)
	}
	disableResp := postDisableInstance(t, srvURL, token, disabledID)
	if disableResp.StatusCode != http.StatusNoContent {
		t.Fatalf("disable: %d", disableResp.StatusCode)
	}
	disableResp.Body.Close()

	raw2, _ := json.Marshal(map[string]string{"name": "active-one"})
	resp2 := postInstance(t, srvURL, token, raw2)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("create second: %d", resp2.StatusCode)
	}
	resp2.Body.Close()

	enableResp := postEnableInstance(t, srvURL, token, disabledID)
	assertAPIError(t, enableResp, http.StatusForbidden, "instance_cap_reached")
}

func TestPostInstanceCapAllowsCreateAfterDisable(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_max_instances = 1 WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}
	raw, _ := json.Marshal(map[string]string{"name": "only-slot"})
	resp := postInstance(t, srvURL, token, raw)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create: %d", resp.StatusCode)
	}
	resp.Body.Close()

	var instID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM instances WHERE name = 'only-slot'`).Scan(&instID); err != nil {
		t.Fatalf("instance id: %v", err)
	}
	disableResp := postDisableInstance(t, srvURL, token, instID)
	if disableResp.StatusCode != http.StatusNoContent {
		t.Fatalf("disable: %d", disableResp.StatusCode)
	}
	disableResp.Body.Close()

	raw2, _ := json.Marshal(map[string]string{"name": "replacement"})
	resp2 := postInstance(t, srvURL, token, raw2)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("create after disable: status %d", resp2.StatusCode)
	}
	resp2.Body.Close()
}

func TestPostInstanceCapIgnoresDisabledPastDue(t *testing.T) {
	pool, srvURL, token, _ := setupCustomerHTTPServer(t)
	ctx := context.Background()

	if _, err := pool.Exec(ctx, `UPDATE system_settings SET trial_max_instances = 1 WHERE id = 1`); err != nil {
		t.Fatalf("settings: %v", err)
	}
	raw, _ := json.Marshal(map[string]string{"name": "slot-holder"})
	resp := postInstance(t, srvURL, token, raw)
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("create: %d", resp.StatusCode)
	}
	resp.Body.Close()

	var customerID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users WHERE email = 'cust@example.com'`).Scan(&customerID); err != nil {
		t.Fatalf("customer: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		UPDATE instances
		SET status = 'disabled', expire_at = now() - interval '1 day'
		WHERE customer_id = $1::uuid AND name = 'slot-holder'
	`, customerID); err != nil {
		t.Fatalf("disable past due: %v", err)
	}

	raw2, _ := json.Marshal(map[string]string{"name": "after-disabled-expired"})
	resp2 := postInstance(t, srvURL, token, raw2)
	if resp2.StatusCode != http.StatusOK {
		t.Fatalf("create after disabled expired: status %d", resp2.StatusCode)
	}
	resp2.Body.Close()
}