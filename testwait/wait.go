// Package testwait provides small polling helpers for integration tests.
package testwait

import (
	"testing"
	"time"
)

// PollInterval is the default backoff between predicate checks in PollUntil.
const PollInterval = 5 * time.Millisecond

// PollUntil calls pred until it returns true or timeout elapses.
func PollUntil(t *testing.T, timeout time.Duration, desc string, pred func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if pred() {
			return
		}
		time.Sleep(PollInterval)
	}
	t.Fatalf("%s not satisfied within %v", desc, timeout)
}

// SleepUntil blocks until wall time when (no-op if when is in the past).
func SleepUntil(when time.Time) {
	if d := time.Until(when); d > 0 {
		<-time.After(d)
	}
}

// WaitForStarted blocks until started is closed or timeout elapses.
func WaitForStarted(t *testing.T, started <-chan struct{}, timeout time.Duration, desc string) {
	t.Helper()
	select {
	case <-started:
	case <-time.After(timeout):
		t.Fatalf("%s not satisfied within %v", desc, timeout)
	}
}
