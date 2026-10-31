package config

import (
	"fmt"
	"net/netip"
	"os"
	"strings"
)

// TrustedProxies parses TRUSTED_PROXIES for startup and request handling.
// When the variable is unset, the default is 127.0.0.1.
// When set to an empty string, no proxies are trusted.
// Any non-empty segment that netip.ParseAddr rejects makes the whole configuration invalid.
func TrustedProxies() ([]netip.Addr, error) {
	raw, ok := os.LookupEnv("TRUSTED_PROXIES")
	if !ok {
		raw = "127.0.0.1"
	}
	out := make([]netip.Addr, 0)
	for _, part := range strings.Split(raw, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		addr, err := netip.ParseAddr(part)
		if err != nil {
			return nil, fmt.Errorf("TRUSTED_PROXIES: invalid address %q", part)
		}
		out = append(out, addr.Unmap())
	}
	return out, nil
}
