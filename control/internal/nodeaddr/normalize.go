// Package nodeaddr normalizes node dial addresses for storage and comparison.
package nodeaddr

import (
	"errors"
	"net/netip"
	"strings"
)

// ErrInvalid means the address failed validation.
var ErrInvalid = errors.New("invalid node inet address")

// Normalize validates and canonicalizes a node dial or egress IPv4/IPv6 address string.
func Normalize(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", ErrInvalid
	}
	addr, err := netip.ParseAddr(s)
	if err != nil {
		return "", ErrInvalid
	}
	addr = addr.Unmap()
	if addr.IsLoopback() || addr.IsUnspecified() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsMulticast() {
		return "", ErrInvalid
	}
	return addr.String(), nil
}
