package main_test

import (
	"testing"
	"time"

	"shield/testwait"
)

func pollUntil(t *testing.T, timeout time.Duration, desc string, pred func() bool) {
	t.Helper()
	testwait.PollUntil(t, timeout, desc, pred)
}
