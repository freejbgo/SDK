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
	ScopeControl     = "control"      // 主控 HTTP（后台、登录、运营 API 等）
	ScopeSession     = "session"      // 玩家引导 POST /v1/session、/v1/session/release
	ScopeNodeIngress = "node_ingress" // 节点公网 TLS 入站（玩家连节点端口）
)

// Mode for a scope.
const (
	ModeOpen      = "open"
	ModeBlacklist = "blacklist"
	ModeWhitelist = "whitelist"
	// ModeInherit means use the platform session policy (instances only).
	ModeInherit = "inherit"
)

// AddrRange is a closed interval [Start, End] (same IP family).
type AddrRange struct {
	Start netip.Addr
	End   netip.Addr
}

// Contains reports whether addr lies in the range.
func (r AddrRange) Contains(addr netip.Addr) bool {
	addr = addr.Unmap()
	start := r.Start.Unmap()
	end := r.End.Unmap()
	return start.Compare(addr) <= 0 && addr.Compare(end) <= 0
}

// Policy is the effective policy for one scope.
type Policy struct {
	Mode        string
	Entries     []string // canonical stored form (for API round-trip)
	GeoRegions  []string // cont:AS or ct:HK
	Prefixes    []netip.Prefix
	Ranges      []AddrRange
}

// Allowed reports whether clientAddr may access under pol. countryISO is optional (GeoIP).
func Allowed(pol Policy, clientAddr, countryISO string) (bool, error) {
	mode := pol.Mode
	if mode == "" || mode == ModeOpen {
		return true, nil
	}
	addr, err := netip.ParseAddr(strings.TrimSpace(clientAddr))
	if err != nil || !addr.IsValid() {
		return false, fmt.Errorf("invalid client address")
	}
	addr = addr.Unmap()
	match := addrMatchesPolicy(addr, pol) || MatchGeoRegion(pol.GeoRegions, countryISO)
	switch mode {
	case ModeBlacklist:
		return !match, nil
	case ModeWhitelist:
		return match, nil
	default:
		return false, fmt.Errorf("unknown ip access mode %q", mode)
	}
}

func addrMatchesPolicy(addr netip.Addr, pol Policy) bool {
	for _, p := range pol.Prefixes {
		if p.Contains(addr) {
			return true
		}
	}
	for _, r := range pol.Ranges {
		if r.Contains(addr) {
			return true
		}
	}
	return false
}

// NormalizeEntry accepts IPv4/IPv6 host, CIDR, or inclusive range start-end.
func NormalizeEntry(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("empty entry")
	}
	if strings.Contains(s, "/") {
		return normalizePrefix(s)
	}
	if i := strings.Index(s, "-"); i > 0 && i < len(s)-1 {
		if strings.Count(s, "-") == 1 {
			if canon, err := normalizeRange(s[:i], s[i+1:]); err == nil {
				return canon, nil
			}
		}
	}
	return normalizeHost(s)
}

func normalizePrefix(s string) (string, error) {
	p, err := netip.ParsePrefix(s)
	if err != nil || !p.IsValid() {
		return "", fmt.Errorf("invalid cidr")
	}
	return p.String(), nil
}

func normalizeHost(s string) (string, error) {
	a, err := netip.ParseAddr(s)
	if err != nil || !a.IsValid() {
		return "", fmt.Errorf("invalid address")
	}
	a = a.Unmap()
	bits := 32
	if a.Is6() {
		bits = 128
	}
	return netip.PrefixFrom(a, bits).String(), nil
}

func normalizeRange(startRaw, endRaw string) (string, error) {
	start, err := netip.ParseAddr(strings.TrimSpace(startRaw))
	if err != nil || !start.IsValid() {
		return "", fmt.Errorf("invalid range start")
	}
	end, err := netip.ParseAddr(strings.TrimSpace(endRaw))
	if err != nil || !end.IsValid() {
		return "", fmt.Errorf("invalid range end")
	}
	start = start.Unmap()
	end = end.Unmap()
	if start.Is4() != end.Is4() {
		return "", fmt.Errorf("range family mismatch")
	}
	if start.Compare(end) > 0 {
		return "", fmt.Errorf("range start after end")
	}
	return start.String() + "-" + end.String(), nil
}

// AppendEntry parses a stored entry into pol (prefix or range).
func AppendEntry(pol *Policy, canonical string) error {
	if strings.Contains(canonical, "/") {
		p, err := netip.ParsePrefix(canonical)
		if err != nil || !p.IsValid() {
			return err
		}
		pol.Prefixes = append(pol.Prefixes, p)
		return nil
	}
	if i := strings.Index(canonical, "-"); i > 0 {
		start, err := netip.ParseAddr(canonical[:i])
		if err != nil {
			return err
		}
		end, err := netip.ParseAddr(canonical[i+1:])
		if err != nil {
			return err
		}
		pol.Ranges = append(pol.Ranges, AddrRange{Start: start.Unmap(), End: end.Unmap()})
		return nil
	}
	return fmt.Errorf("invalid stored entry %q", canonical)
}

// BuildPolicy assembles a policy from mode and stored canonical entry strings.
func BuildPolicy(mode string, entries, geoRegions []string) (Policy, error) {
	pol := Policy{
		Mode:       mode,
		Entries:    append([]string(nil), entries...),
		GeoRegions: append([]string(nil), geoRegions...),
	}
	for _, e := range entries {
		if err := AppendEntry(&pol, e); err != nil {
			return Policy{}, err
		}
	}
	return pol, nil
}

// NormalizeCIDR is an alias for host/CIDR normalization (no ranges).
func NormalizeCIDR(raw string) (string, error) {
	s := strings.TrimSpace(raw)
	if s == "" {
		return "", fmt.Errorf("empty cidr")
	}
	if strings.Contains(s, "-") {
		return "", fmt.Errorf("invalid cidr")
	}
	if strings.Contains(s, "/") {
		return normalizePrefix(s)
	}
	return normalizeHost(s)
}

// TrustedProxies re-exports control trusted proxy config for tests.
func TrustedProxies() ([]netip.Addr, error) {
	return config.TrustedProxies()
}