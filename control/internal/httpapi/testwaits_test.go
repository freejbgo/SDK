package httpapi_test

import (
	"testing"
	"time"

	"shield/testwait"
)

func waitForStarted(t *testing.T, started <-chan struct{}, timeout time.Duration, desc string) {
	t.Helper()
	testwait.WaitForStarted(t, started, timeout, desc)
}
