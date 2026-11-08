package sdkcore

import (
	"encoding/binary"
	"net"
	"strconv"
	"strings"
)

// parseProxyV1TCP4Source parses a HAProxy PROXY protocol v1 line and returns the
// source IPv4 in big-endian uint32 form (金盾 dunGetClientIP). ok is false for
// non-TCP4 lines, UNKNOWN, or malformed input.
func parseProxyV1TCP4Source(line string) (uint32, bool) {
	line = strings.TrimSpace(line)
	if !strings.HasPrefix(line, "PROXY ") {
		return 0, false
	}
	fields := strings.Fields(line)
	if len(fields) < 6 {
		return 0, false
	}
	if fields[1] != "TCP4" {
		return 0, false
	}
	ip := net.ParseIP(fields[2])
	if ip == nil {
		return 0, false
	}
	ip4 := ip.To4()
	if ip4 == nil {
		return 0, false
	}
	if _, err := strconv.Atoi(fields[4]); err != nil {
		return 0, false
	}
	if _, err := strconv.Atoi(fields[5]); err != nil {
		return 0, false
	}
	return binary.BigEndian.Uint32(ip4), true
}
