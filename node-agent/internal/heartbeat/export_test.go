package heartbeat

import (
	"context"
	"net"
)

// SetDialContextForTest redirects heartbeat dials (tests only).
func SetDialContextForTest(fn func(context.Context, string, string) (net.Conn, error)) {
	setDialContextForTest(fn)
}
