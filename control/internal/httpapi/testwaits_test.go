package httpapi_test

import (
	"testing"
	"time"
)

func waitForStarted(t *testing.T, started <-chan struct{}, timeout time.Duration, desc string) {
	t.Helper()
	select {
	case <-started:
	case <-time.After(timeout):
		t.Fatalf("%s not satisfied within %v", desc, timeout)
	}
}
