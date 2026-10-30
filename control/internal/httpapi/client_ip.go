package httpapi

import (
	"net"
	"net/http"
	"net/netip"
	"os"
	"strings"
)

func loadTrustedProxies() []netip.Addr {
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
			continue
		}
		out = append(out, addr.Unmap())
	}
	return out
}

func requestPeerAddr(r *http.Request) (netip.Addr, bool) {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	host = strings.TrimSpace(host)
	if host == "" {
		return netip.Addr{}, false
	}
	addr, err := netip.ParseAddr(host)
	if err != nil {
		return netip.Addr{}, false
	}
	return addr.Unmap(), true
}

func peerIsTrustedProxy(peer netip.Addr, trusted []netip.Addr) bool {
	for _, t := range trusted {
		if peer == t {
			return true
		}
	}
	return false
}

func sessionClientIP(r *http.Request) string {
	peer, ok := requestPeerAddr(r)
	if !ok {
		return ""
	}
	trusted := loadTrustedProxies()
	if len(trusted) > 0 && peerIsTrustedProxy(peer, trusted) {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			left := strings.TrimSpace(strings.Split(xff, ",")[0])
			if addr, err := netip.ParseAddr(left); err == nil {
				return addr.Unmap().String()
			}
		}
	}
	return peer.String()
}
