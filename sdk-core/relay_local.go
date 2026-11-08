package sdkcore

import (
	"net"
	"sync"
)

var (
	relayLocalMu    sync.Mutex
	relayLocalConns []net.Conn
)

func trackRelayLocal(c net.Conn) {
	if c == nil {
		return
	}
	relayLocalMu.Lock()
	relayLocalConns = append(relayLocalConns, c)
	relayLocalMu.Unlock()
}

func untrackRelayLocal(c net.Conn) {
	if c == nil {
		return
	}
	relayLocalMu.Lock()
	defer relayLocalMu.Unlock()
	for i, x := range relayLocalConns {
		if x == c {
			relayLocalConns = append(relayLocalConns[:i], relayLocalConns[i+1:]...)
			return
		}
	}
}

// closeRelayLocalConns closes game-facing local TLS connections (P905).
// Called on listener rebind; bootstrap refresh alone must not close them (§12 / P832).
func closeRelayLocalConns() {
	relayLocalMu.Lock()
	conns := relayLocalConns
	relayLocalConns = nil
	relayLocalMu.Unlock()
	for _, c := range conns {
		_ = c.Close()
	}
}
