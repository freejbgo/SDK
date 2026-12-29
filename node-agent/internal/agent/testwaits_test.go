package agent_test

import (
	"fmt"
	"net"
	"testing"
	"time"

	"shield/testwait"
)

const (
	agentShutdownTimeout        = 5 * time.Second
	agentShutdownHangGetTimeout = 15 * time.Second
	agentExitTimeout            = 10 * time.Second
	// Slow-align P655 under -race on CI can exceed 30s before OnAlignAttempt fires.
	agentAlignSlowTimeout       = 90 * time.Second
	agentAlignAttemptTimeout    = 7 * time.Second
)

func waitElapsedSince(t *testing.T, anchor time.Time, d time.Duration, desc string) {
	t.Helper()
	testwait.WaitElapsedSince(t, anchor, d, desc)
}

func waitAgentExitZero(t *testing.T, done <-chan int, timeout time.Duration) {
	t.Helper()
	testwait.WaitChan(t, done, timeout, "timeout waiting for agent shutdown", func(code int) {
		if code != 0 {
			t.Fatalf("shutdown exit code: %d want 0", code)
		}
	})
}

func waitAgentShutdownDone(t *testing.T, done <-chan int, timeout time.Duration) {
	t.Helper()
	testwait.WaitChan(t, done, timeout, "timeout waiting for agent shutdown", nil)
}

func waitAgentExitWant(t *testing.T, done <-chan int, want int, timeout time.Duration, timeoutMsg string) {
	t.Helper()
	testwait.WaitChan(t, done, timeout, timeoutMsg, func(code int) {
		if code != want {
			t.Fatalf("exit code: %d want %d", code, want)
		}
	})
}

func waitTCPReady(t *testing.T, port int, timeout time.Duration) {
	t.Helper()
	addr := net.JoinHostPort("127.0.0.1", itoa(port))
	testwait.PollUntil(t, timeout, fmt.Sprintf("TCP listen on %s", addr), func() bool {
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
	testwait.PollUntil(t, timeout, fmt.Sprintf("TCP port %d closed", port), func() bool {
		conn, err := net.DialTimeout("tcp", addr, 100*time.Millisecond)
		if err != nil {
			return true
		}
		_ = conn.Close()
		return false
	})
}
