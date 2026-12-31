package alertnotify

import (
	"context"
	"encoding/binary"
	"fmt"
	"net"
	"net/netip"
	"strconv"
	"strings"
)

func webhookAddrBlocked(addr netip.Addr) bool {
	return addr.IsLoopback() || addr.IsPrivate() || addr.IsLinkLocalUnicast() ||
		addr.IsLinkLocalMulticast() || addr.IsUnspecified()
}

func webhookHostBlocked(host string) bool {
	host = strings.TrimSpace(strings.ToLower(host))
	if host == "" {
		return true
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") {
		return true
	}
	if ip := net.ParseIP(host); ip != nil {
		if addr, ok := netip.AddrFromSlice(ip); ok {
			return webhookAddrBlocked(addr)
		}
		return true
	}
	if addr, err := netip.ParseAddr(host); err == nil {
		return webhookAddrBlocked(addr)
	}
	if looksLikeIPv4Literal(host) {
		if addr, ok := inetAtoIPv4(host); ok {
			return webhookAddrBlocked(addr)
		}
		return true
	}
	if dec, err := strconv.ParseUint(host, 10, 32); err == nil {
		var b [4]byte
		binary.BigEndian.PutUint32(b[:], uint32(dec))
		if addr, ok := netip.AddrFromSlice(net.IP(b[:]).To4()); ok {
			return webhookAddrBlocked(addr)
		}
	}
	return false
}

func dialWebhook(ctx context.Context, network, address string) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)
	if err != nil {
		return nil, err
	}
	if webhookHostBlocked(host) {
		return nil, fmt.Errorf("webhook host not allowed")
	}
	if ip := net.ParseIP(host); ip != nil {
		if addr, ok := netip.AddrFromSlice(ip); ok && webhookAddrBlocked(addr) {
			return nil, fmt.Errorf("webhook host not allowed")
		}
		var d net.Dialer
		return d.DialContext(ctx, network, address)
	}
	ips, err := net.DefaultResolver.LookupIPAddr(ctx, host)
	if err != nil {
		return nil, err
	}
	if len(ips) == 0 {
		return nil, fmt.Errorf("webhook host not found")
	}
	var (
		d       net.Dialer
		lastErr error
	)
	for _, ipa := range ips {
		if addr, ok := netip.AddrFromSlice(ipa.IP); ok && webhookAddrBlocked(addr) {
			return nil, fmt.Errorf("webhook host not allowed")
		}
		conn, err := d.DialContext(ctx, network, net.JoinHostPort(ipa.IP.String(), port))
		if err == nil {
			return conn, nil
		}
		lastErr = err
	}
	if lastErr != nil {
		return nil, lastErr
	}
	return nil, fmt.Errorf("webhook dial failed")
}

func looksLikeIPv4Literal(host string) bool {
	if !strings.Contains(host, ".") || strings.Contains(host, ":") {
		return false
	}
	for _, p := range strings.Split(host, ".") {
		if p == "" {
			return false
		}
		for i := 0; i < len(p); i++ {
			if p[i] < '0' || p[i] > '9' {
				return false
			}
		}
	}
	return true
}

// inetAtoIPv4 parses IPv4 forms accepted by inet_aton (e.g. 127.1 → 127.0.0.1).
func inetAtoIPv4(host string) (netip.Addr, bool) {
	parts := strings.Split(host, ".")
	switch len(parts) {
	case 4:
		var b [4]byte
		for i, p := range parts {
			v, err := strconv.ParseUint(p, 10, 8)
			if err != nil {
				return netip.Addr{}, false
			}
			b[i] = byte(v)
		}
		return netip.AddrFrom4(b), true
	case 3:
		a, e1 := strconv.ParseUint(parts[0], 10, 8)
		b, e2 := strconv.ParseUint(parts[1], 10, 8)
		c, e3 := strconv.ParseUint(parts[2], 10, 16)
		if e1 != nil || e2 != nil || e3 != nil || c > 0xffff {
			return netip.Addr{}, false
		}
		return netip.AddrFrom4([4]byte{byte(a), byte(b), byte(c >> 8), byte(c)}), true
	case 2:
		a, e1 := strconv.ParseUint(parts[0], 10, 8)
		b, e2 := strconv.ParseUint(parts[1], 10, 32)
		if e1 != nil || e2 != nil || b > 0xffffff {
			return netip.Addr{}, false
		}
		return netip.AddrFrom4([4]byte{byte(a), byte(b >> 16), byte(b >> 8), byte(b)}), true
	default:
		return netip.Addr{}, false
	}
}