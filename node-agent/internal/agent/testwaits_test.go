package agent_test

import (
	"fmt"
	"net"
	"testing"
	"time"

	"shield/testwait"
)

func sleepUntil(when time.Time) {
	testwait.SleepUntil(when)
}

func waitTCPReady(t *testing.T, port int, timeout time.Duration) {
	t.Helper()
	addr := net.JoinHostPort("127.0.0.1", itoa(port))
	waitUntil(t, timeout, fmt.Sprintf("TCP listen on %s", addr), func() bool {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	})
}

func waitPortClosed(t *testing.T, port int, timeout time.Duration) {
	t.Helper()
	addr := net.JoinHostPort("127.0.0.1", itoa(port))
	waitUntil(t, timeout, fmt.Sprintf("TCP port %d closed", port), func() bool {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err != nil {
			return true
		}
		_ = conn.Close()
		return false
	})
}
