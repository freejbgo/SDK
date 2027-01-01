// Package ipaccess implements IP allow/deny evaluation for control and node ingress scopes.
package ipaccess

import (
	"fmt"
	"net/netip"
	"strings"

	"shield/control/internal/config"
)

// Scope names two enforcement surfaces.
const (
	ScopeControl      = "control"       // 主控 HTTP（后台、登录、运营 API 等）
	ScopeSession      = "session"       // 玩家引导 POST /v1/session、/v1/session/release
	ScopeNodeIngress  = "node_ingress"  // 节点公网 TLS 入站（玩家连节点端口）
)

// Mode for a scope.
const (
	ModeOpen       = "open"
	ModeBlacklist  = "blacklist"
	ModeWhitelist  = "whitelist"
)

// Policy is the effective policy for one scope.
type Policy struct {
	Mode     string
	Prefixes []netip.Prefix
}

// Allowed reports whether clientAddr may access under mode and prefix list.
func Allowed(mode string, prefixes []netip.Prefix, clientAddr string) (bool, error) {
	if mode == "" || mode == ModeOpen {
		return true, nil
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(clientAddr))
	if err != nil || !addr.IsValid() {
		return false, fmt.Errorf("invalid client address")
	}
	addr = addr.Unmap()
	match := false
	for _, p := range prefixes {
		if p.Contains(addr) {
			match = true
			break
		}
	}
	switch mode {
	case ModeBlacklist:
		return !match, nil
	case ModeWhitelist:
		return match, nil
	default:
		return false, fmt.Errorf("unknown ip access mode %q", mode)
	}
}

// NormalizeCIDR accepts IPv4/IPv6 with optional prefix length; bare IP becomes host route.
func NormalizeCIDR(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("empty cidr")
	}
	if p, err := netip.ParsePrefix(s); err == nil && p.IsValid() {
		return p.String(), nil
	}
	if a, err := netip.ParseAddr(s); err == nil && a.IsValid() {
		bits := 32
		if a.Is6() {
			bits = 128
		}
		return netip.PrefixFrom(a.Unmap(), bits).String(), nil
	}
	return "", fmt.Errorf("invalid cidr")
}

// TrustedProxies re-exports control trusted proxy config for tests.
func TrustedProxies() ([]netip.Addr, error) {
	return config.TrustedProxies()
}