package httpapi_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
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
		if resp.StatusCode != http.StatusCreated {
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