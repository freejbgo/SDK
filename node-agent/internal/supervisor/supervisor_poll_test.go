package supervisor_test

import (
	"fmt"
	"net"
	"testing"
	"time"

	"shield/testwait"
)

func waitTCP(t *testing.T, port int, timeout time.Duration) {
	t.Helper()
	addr := fmt.Sprintf("127.0.0.1:%d", port)
	testwait.PollUntil(t, timeout, fmt.Sprintf("TCP listen on %s", addr), func() bool {
		conn, err := net.DialTimeout("tcp", addr, 200*time.Millisecond)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	})
}
