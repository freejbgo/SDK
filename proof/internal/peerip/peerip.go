// Package peerip normalizes net.Conn remote addresses for proof logging.
package peerip

import (
	"net"
	"net/netip"
	"strings"
	"time"
)

// ConnDeadline bounds proof TCP handlers so a peer cannot hold goroutines indefinitely.
const ConnDeadline = 60 * time.Second

// FromAddr returns the unmapped IP string for a dial/accept peer address.
func FromAddr(addr net.Addr) string {
	if addr == nil {
		return ""
	}
	host, _, err := net.SplitHostPort(addr.String())
	if err != nil {
		return ""
	}
	a, err := netip.ParseAddr(strings.Trim(host, "[]"))
	if err != nil {
		return ""
	}
	return a.Unmap().String()
}
