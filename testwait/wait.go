// Package testwait provides polling and channel-wait helpers for integration tests.
//
// Use PollUntil / WaitChan / WaitForStarted / WaitElapsedSince instead of fixed
// time.Sleep or select+time.After in test bodies. Multi-second blocking belongs
// only in fixtures that model product timeouts (probe TLS hang, handshake delay).
//
// Module-local helpers (e.g. sdk-core waitElapsedSince, node-agent waitAgentShutdownDone)
// should delegate here. PollInterval is 5ms between predicate checks.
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
	PollUntilInterval(t, timeout, PollInterval, desc, pred)
}

// PollUntilInterval is PollUntil with a custom sleep between attempts.
func PollUntilInterval(t *testing.T, timeout, interval time.Duration, desc string, pred func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if pred() {
			return
		}
		time.Sleep(interval)
	}
	t.Fatalf("%s not satisfied within %v", desc, timeout)
}

// WaitChan receives one value from ch before timeout or fatals with timeoutMsg.
// fn may validate the value; pass nil to ignore it.
func WaitChan[T any](t *testing.T, ch <-chan T, timeout time.Duration, timeoutMsg string, fn func(T)) {
	t.Helper()
	select {
	case v := <-ch:
		if fn != nil {
			fn(v)
		}
	case <-time.After(timeout):
		t.Fatal(timeoutMsg)
	}
}

// SleepUntil blocks until wall time when (no-op if when is in the past).
func SleepUntil(when time.Time) {
	if d := time.Until(when); d > 0 {
		<-time.After(d)
	}
}

// WaitElapsedSince polls until at least d has passed since anchor (or timeout).
func WaitElapsedSince(t *testing.T, anchor time.Time, d time.Duration, desc string) {
	t.Helper()
	if anchor.IsZero() {
		t.Fatalf("%s: anchor time is zero", desc)
	}
	PollUntil(t, d+3*time.Second, desc, func() bool {
		return time.Since(anchor) >= d
	})
}

// WaitForStarted blocks until started is closed or timeout elapses.
func WaitForStarted(t *testing.T, started <-chan struct{}, timeout time.Duration, desc string) {
	t.Helper()
	WaitSignalOrAfter(t, started, timeout, nil, func() {
		t.Fatalf("%s not satisfied within %v", desc, timeout)
	})
}

// PollUntilUnlessRecv polls pred until true, fatals if abortCh delivers first, or times out.
func PollUntilUnlessRecv[T any](t *testing.T, timeout time.Duration, desc string, pred func() bool, abortCh <-chan T, onAbort func(T)) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if pred() {
			return
		}
		select {
		case v := <-abortCh:
			if onAbort != nil {
				onAbort(v)
			}
			return
		default:
		}
		time.Sleep(PollInterval)
	}
	t.Fatalf("%s not satisfied within %v", desc, timeout)
}

// WaitSignalOrAfter invokes onSignal if ch is ready before timeout, else onTimeout.
// Either callback may be nil.
func WaitSignalOrAfter(t *testing.T, ch <-chan struct{}, timeout time.Duration, onSignal, onTimeout func()) {
	t.Helper()
	select {
	case <-ch:
		if onSignal != nil {
			onSignal()
		}
	case <-time.After(timeout):
		if onTimeout != nil {
			onTimeout()
		}
	}
}
