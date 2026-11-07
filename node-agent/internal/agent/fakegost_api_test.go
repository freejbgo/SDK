package agent_test

import (
	"context"
	"fmt"
	"sync/atomic"
	"testing"
	"time"

	"shield/node-agent/internal/gostapi"
	"shield/testwait"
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
	testwait.PollUntil(t, timeout, "fake gost API ready", func() bool {
		_, err := gostapi.GetServices(context.Background())
		return err == nil
	})
}

// waitForGostServices polls until pred reports true for the current service list (or timeout).
func waitForGostServices(t *testing.T, timeout time.Duration, pred func(raw []byte, names []gostapi.ServiceSummary) bool) []byte {
	t.Helper()
	prepareFakeGostAPITestClient(t)
	var lastRaw []byte
	testwait.PollUntil(t, timeout, "gost service list condition", func() bool {
		raw, err := gostapi.GetServices(context.Background())
		if err != nil {
			return false
		}
		names, err := gostapi.ParseServiceList(raw)
		if err != nil {
			return false
		}
		lastRaw = raw
		return pred(raw, names)
	})
	return lastRaw
}

// waitUntil polls pred until it returns true or timeout.
func waitUntil(t *testing.T, timeout time.Duration, desc string, pred func() bool) {
	t.Helper()
	testwait.PollUntil(t, timeout, desc, pred)
}

// waitForAlignSettled waits until the fake gost API is up and the control stub received minHeartbeats.
func waitForAlignSettled(t *testing.T, heartbeats *atomic.Uint32, minHeartbeats uint32, timeout time.Duration) {
	t.Helper()
	waitForGostAPIReady(t, timeout)
	if heartbeats == nil {
		return
	}
	waitUntil(t, timeout, fmt.Sprintf(">= %d control heartbeats", minHeartbeats), func() bool {
		return heartbeats.Load() >= minHeartbeats
	})
}
