package sdkcore

import (
	"encoding/binary"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

// parseProxyV1TCP4Source parses a HAProxy PROXY protocol v1 TCP4 line and returns the
// source IPv4 in big-endian uint32 form (金盾 dunGetClientIP). ok is false for
// non-TCP4 lines, UNKNOWN, or malformed input.
func parseProxyV1TCP4Source(line string) (uint32, bool) {
	addr, ok := parseProxyV1ClientAddr(line)
	if !ok || !addr.Is4() {
		return 0, false
	}
	v4 := addr.As4()
	return binary.BigEndian.Uint32(v4[:]), true
}

// parseProxyV1ClientAddr parses PROXY v1 TCP4 or TCP6 and returns the client (source) address.
func parseProxyV1ClientAddr(line string) (netip.Addr, bool) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "PROXY ") {
		return netip.Addr{}, false
	}
	fields := strings.Fields(line)
	if len(fields) < 6 {
		return netip.Addr{}, false
	}
	client := fields[2]
	switch fields[1] {
	case "TCP4":
		ip := net.ParseIP(client)
		if ip == nil {
			return netip.Addr{}, false
		}
		ip4 := ip.To4()
		if ip4 == nil {
			return netip.Addr{}, false
		}
		if _, err := strconv.Atoi(fields[4]); err != nil {
			return netip.Addr{}, false
		}
		if _, err := strconv.Atoi(fields[5]); err != nil {
			return netip.Addr{}, false
		}
		return netip.AddrFrom4([4]byte(ip4)), true
	case "TCP6":
		ip := net.ParseIP(client)
		if ip == nil {
			return netip.Addr{}, false
		}
		ip = ip.To16()
		if ip == nil {
			return netip.Addr{}, false
		}
		if ip.To4() != nil && !strings.Contains(client, ":") {
			// TCP6 line must not carry a bare IPv4 literal (PROXY v1 semantics).
			return netip.Addr{}, false
		}
		if _, err := strconv.Atoi(fields[4]); err != nil {
			return netip.Addr{}, false
		}
		if _, err := strconv.Atoi(fields[5]); err != nil {
			return netip.Addr{}, false
		}
		addr, ok := netip.AddrFromSlice(ip)
		if !ok {
			return netip.Addr{}, false
		}
		return addr, true
	default:
		return netip.Addr{}, false
	}
}
