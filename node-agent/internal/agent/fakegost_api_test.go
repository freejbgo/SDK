package agent_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"shield/node-agent/internal/gostapi"
)

func configureFakeGostAPI(t *testing.T) {
	t.Helper()
	apiPort := freePort(t)
	t.Setenv("SHIELD_GOST_API_PORT", itoa(apiPort))
	base := fmt.Sprintf("http://127.0.0.1:%d", apiPort)
	gostapi.SetAPIBaseURLForTest(base)
	gostapi.SetServicesURLForTest(base + "/config/services")
	t.Cleanup(func() {
		gostapi.SetAPIBaseURLForTest("")
		gostapi.SetServicesURLForTest("")
	})
}

// prepareFakeGostAPITestClient enables test API access with the fake gost password.
func prepareFakeGostAPITestClient(t *testing.T) {
	t.Helper()
	gostapi.AllowMutatingAPI()
	t.Setenv("GOST_API_PASSWORD", "0123456789abcdef0123456789abcdef")
}

// waitForGostAPIReady polls GET /config/services until the fake gost API accepts connections.
func waitForGostAPIReady(t *testing.T, timeout time.Duration) {
	t.Helper()
	prepareFakeGostAPITestClient(t)
	deadline := time.Now().Add(timeout)
	var lastErr error
	for time.Now().Before(deadline) {
		_, err := gostapi.GetServices(context.Background())
		if err == nil {
			return
		}
		lastErr = err
		time.Sleep(25 * time.Millisecond)
	}
	t.Fatalf("fake gost API not ready within %v: %v", timeout, lastErr)
}

// waitForGostServices polls until pred reports true for the current service list (or timeout).
func waitForGostServices(t *testing.T, timeout time.Duration, pred func(raw []byte, names []gostapi.ServiceSummary) bool) []byte {
	t.Helper()
	prepareFakeGostAPITestClient(t)
	deadline := time.Now().Add(timeout)
	var lastRaw []byte
	for time.Now().Before(deadline) {
		raw, err := gostapi.GetServices(context.Background())
		if err != nil {
			time.Sleep(25 * time.Millisecond)
			continue
		}
		names, err := gostapi.ParseServiceList(raw)
		if err != nil {
			time.Sleep(25 * time.Millisecond)
			continue
		}
		lastRaw = raw
		if pred(raw, names) {
			return raw
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("gost service list condition not met within %v (last list %q)", timeout, string(lastRaw))
	return nil
}
