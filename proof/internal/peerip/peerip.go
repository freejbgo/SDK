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

// MaxOriginLineBytes caps the origin request line (exact "ping\n" is 5 bytes).
const MaxOriginLineBytes = 16

// MaxHoneypotDrainBytes caps inbound read on honeypot after logging.
const MaxHoneypotDrainBytes = 4096

// HoneypotDrainDeadline shortens idle read after the accept log line.
const HoneypotDrainDeadline = 5 * time.Second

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
